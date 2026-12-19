// RoomSocket: one websocket per app, with automatic reconnect + resume.
// The server sends the full per-player room view on every change, so the
// client never has to merge diffs: it just replaces its state.
//
// Mobile browsers often kill sockets silently (screen lock, app switch,
// network change) while readyState still says OPEN. We therefore never trust
// readyState alone: a ping must be answered by a pong within a timeout,
// otherwise the socket is dropped and a new one is opened.

import { safeGet, safeSet } from './auth'
import type { RoomView, ServerError, User } from './types'

export type ConnState = 'connecting' | 'open' | 'offline'

type Handlers = {
  onState(s: ConnState): void
  onHello(u: User): void
  onRoom(r: RoomView, serverNow: number): void
  onLeft(): void
  onError(e: ServerError): void
  onAuthFailed(code: string): void
}

const ROOM_KEY = 'current-room'
const PING_EVERY_MS = 25_000
const PONG_TIMEOUT_MS = 5_000
const RESUME_PONG_TIMEOUT_MS = 3_000 // after coming back to the page
const CONNECT_TIMEOUT_MS = 10_000
// crypto.randomUUID only exists in secure contexts (HTTPS/localhost); on
// http://192.168.x.x during LAN testing it is undefined.
function newId(): string {
  if (typeof crypto.randomUUID === 'function') return crypto.randomUUID()
  const b = crypto.getRandomValues(new Uint8Array(16))
  return Array.from(b, (x) => x.toString(16).padStart(2, '0')).join('')
}

const ROOM_GONE = new Set(['ROOM_NOT_FOUND', 'NOT_MEMBER', 'GAME_IN_PROGRESS', 'ROOM_FULL'])

export class RoomSocket {
  private ws: WebSocket | null = null
  private retry = 0
  private reconnectTimer: ReturnType<typeof setTimeout> | null = null
  private connectTimer: ReturnType<typeof setTimeout> | null = null
  private pingTimer: ReturnType<typeof setInterval> | null = null
  private pongTimer: ReturnType<typeof setTimeout> | null = null
  private ready = false
  private closed = false
  private autoJoining = false // resuming a remembered room (failures are silent)
  private queue: object[] = []
  private room: string | null = safeGet(ROOM_KEY)

  constructor(private getToken: () => Promise<string | null>, private h: Handlers) {
    document.addEventListener('visibilitychange', this.onWake)
    window.addEventListener('online', this.onWake)
    window.addEventListener('pageshow', this.onWake) // back-forward cache restore
  }

  connect() {
    if (this.closed || this.ws) return
    this.clearTimer('reconnectTimer')
    this.h.onState('connecting')
    const proto = location.protocol === 'https:' ? 'wss' : 'ws'
    const ws = new WebSocket(`${proto}://${location.host}/ws`)
    this.ws = ws
    this.ready = false
    // A handshake that never completes (captive Wi-Fi, flaky 4G) must not hang forever.
    this.connectTimer = setTimeout(() => this.drop(), CONNECT_TIMEOUT_MS)

    ws.onopen = async () => {
      const token = await this.getToken().catch(() => null)
      if (this.ws !== ws) return
      if (!token) return this.drop()
      ws.send(JSON.stringify({ t: 'auth', token }))
    }
    ws.onmessage = (ev) => {
      if (this.ws === ws) this.onMessage(JSON.parse(ev.data))
    }
    ws.onclose = (ev) => {
      if (this.ws !== ws) return
      this.teardown()
      if (ev.code === 4001 || ev.code === 4003) {
        this.h.onAuthFailed(ev.code === 4003 ? 'PROFILE_REQUIRED' : 'UNAUTHENTICATED')
        return
      }
      this.scheduleReconnect()
    }
  }

  close() {
    this.closed = true
    document.removeEventListener('visibilitychange', this.onWake)
    window.removeEventListener('online', this.onWake)
    window.removeEventListener('pageshow', this.onWake)
    this.clearTimer('reconnectTimer')
    const ws = this.ws
    this.teardown()
    ws?.close()
  }

  create(gameId: string) {
    this.send({ t: 'create', gameId })
  }
  join(code: string) {
    this.setRoom(code.toUpperCase())
    this.send({ t: 'join', code })
  }
  leave() {
    this.setRoom(null)
    this.send({ t: 'leave' })
  }
  start() {
    this.send({ t: 'start' })
  }
  restart() {
    this.send({ t: 'restart' })
  }
  lobby() {
    this.send({ t: 'lobby' })
  }
  settings(settings: Record<string, unknown>) {
    this.send({ t: 'settings', settings })
  }
  action(data: Record<string, unknown>) {
    // actionId makes retries after a reconnect idempotent on the server.
    this.send({ t: 'action', actionId: newId(), data })
  }

  private send(msg: object) {
    if (this.ready && this.ws?.readyState === WebSocket.OPEN) this.ws.send(JSON.stringify(msg))
    else this.queue.push(msg)
  }

  private onMessage(m: { t: string; [k: string]: any }) {
    switch (m.t) {
      case 'hello': {
        this.clearTimer('connectTimer')
        this.ready = true
        this.retry = 0
        this.h.onState('open')
        this.h.onHello(m.user)
        this.pingTimer = setInterval(() => this.probe(PONG_TIMEOUT_MS), PING_EVERY_MS)
        // Resume the remembered room, then flush anything queued while offline.
        const queued = this.queue
        this.queue = []
        const hasRoomCmd = queued.some((q: any) => q.t === 'join' || q.t === 'create' || q.t === 'leave')
        if (this.room && !hasRoomCmd) {
          this.autoJoining = true
          this.ws!.send(JSON.stringify({ t: 'join', code: this.room }))
        }
        queued.forEach((q) => this.ws!.send(JSON.stringify(q)))
        break
      }
      case 'pong':
        this.clearTimer('pongTimer')
        break
      case 'room':
        this.autoJoining = false
        this.setRoom(m.room.code)
        this.h.onRoom(m.room, m.now ?? Date.now())
        break
      case 'left':
        this.autoJoining = false
        this.setRoom(null)
        this.h.onLeft()
        break
      case 'error':
        if (ROOM_GONE.has(m.code)) {
          const silent = this.autoJoining
          this.autoJoining = false
          this.setRoom(null)
          this.h.onLeft()
          // A remembered room that expired is not news to the user.
          if (silent) break
        }
        this.h.onError({ code: m.code, message: m.message, actionId: m.actionId })
        break
    }
  }

  /** Send a ping; if no pong arrives in time, the socket is considered dead. */
  private probe(timeoutMs: number) {
    if (!this.ready || !this.ws || this.pongTimer) return
    try {
      this.ws.send(JSON.stringify({ t: 'ping' }))
    } catch {
      return this.drop()
    }
    this.pongTimer = setTimeout(() => this.drop(), timeoutMs)
  }

  /** Abandon the current socket immediately (don't wait for the browser) and reconnect. */
  private drop() {
    const ws = this.ws
    if (!ws) return
    this.teardown()
    ws.onopen = ws.onmessage = ws.onclose = null
    try {
      ws.close()
    } catch {
      /* already dead */
    }
    this.retry = 0
    this.scheduleReconnect(0)
  }

  private teardown() {
    this.ws = null
    this.ready = false
    this.autoJoining = false
    this.clearTimer('connectTimer')
    this.clearTimer('pongTimer')
    if (this.pingTimer) clearInterval(this.pingTimer)
    this.pingTimer = null
  }

  private scheduleReconnect(delay = Math.min(10_000, 500 * 2 ** this.retry++)) {
    if (this.closed) return
    this.h.onState('offline')
    this.clearTimer('reconnectTimer')
    this.reconnectTimer = setTimeout(() => this.connect(), delay)
  }

  private clearTimer(name: 'reconnectTimer' | 'connectTimer' | 'pongTimer') {
    const t = this[name]
    if (t) clearTimeout(t)
    this[name] = null
  }

  private setRoom(code: string | null) {
    this.room = code
    safeSet(ROOM_KEY, code)
  }

  // Page visible again / network back: reconnect now, or verify the socket is alive.
  private onWake = () => {
    if (this.closed || document.visibilityState !== 'visible') return
    if (!this.ws) {
      this.retry = 0
      this.connect()
    } else if (this.ready) {
      this.clearTimer('pongTimer')
      this.probe(RESUME_PONG_TIMEOUT_MS)
    }
  }
}
