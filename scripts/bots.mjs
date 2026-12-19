#!/usr/bin/env node
// Dev-only bots: sign up fake users (server must run with AUTH_MODE=dev),
// join a room and play along so you can test alone.
//
//   node scripts/bots.mjs <ROOM_CODE> [count=3] [server=http://localhost:8080]
//
// Bots stay online, start their turn when they are the narrator and press
// "correct"/"pass" now and then. Ctrl+C to stop (they stay as offline members).

const [code, countArg = '3', base = 'http://localhost:8080'] = process.argv.slice(2)
if (!code) {
  console.error('usage: node scripts/bots.mjs <ROOM_CODE> [count] [server]')
  process.exit(1)
}
const NAMES = ['Bot Ayşe', 'Bot Mehmet', 'Bot Zeynep', 'Bot Can', 'Bot Elif', 'Bot Emre', 'Bot Deniz', 'Bot Selin']
const wsURL = base.replace(/^http/, 'ws') + '/ws'
const rnd = (a, b) => a + Math.random() * (b - a)

async function ensureUser(sub, name) {
  const headers = { Authorization: `Bearer dev:${sub}`, 'Content-Type': 'application/json' }
  const me = await fetch(`${base}/api/me`, { headers })
  if (me.ok) return
  const { version } = await (await fetch(`${base}/api/consent`)).json()
  const r = await fetch(`${base}/api/me`, { method: 'POST', headers, body: JSON.stringify({ displayName: name, consent: version }) })
  if (!r.ok) throw new Error(`register ${name}: ${r.status} ${await r.text()}`)
}

function runBot(sub, name) {
  let ws
  let pending = null // timer for the next move
  let latest = null // newest room view; moves are decided on it when the timer fires
  const send = (m) => ws?.readyState === WebSocket.OPEN && ws.send(JSON.stringify(m))
  const act = (data) => send({ t: 'action', actionId: `${sub}-${Date.now()}-${Math.random()}`, data })
  const pick = (list) => list[Math.floor(Math.random() * list.length)]

  // Returns [delayMs, actionData] if the bot has something to do.
  const decide = (room) => {
    const g = room?.game
    if (!g || room.phase !== 'playing') return null
    if (room.gameId === 'yasakli-kelime') {
      if (g.role !== 'narrator' && g.role !== 'table') return null
      if (g.phase === 'ready') return [rnd(2000, 4000), { type: 'start' }]
      if (g.phase === 'active')
        return [rnd(3000, 7000), { type: Math.random() < 0.75 || g.passesLeft <= 0 ? 'correct' : 'pass' }]
      return null
    }
    if (room.gameId === 'kara-bayrak') {
      const me = room.me
      const isMod = room.hostId === me
      const voters = g.players.filter((p) => p.alive && !p.shackled).length
      // moderator duties (a bot only moderates if it is the room host)
      if (isMod) {
        if (g.phase === 'reveal' && (g.settings.reveal === 'table' || g.ackCount >= g.playerCount))
          return [rnd(2000, 3500), { type: 'begin' }]
        if (g.phase === 'vote_ready') return [rnd(2000, 4000), { type: 'open_vote' }]
        if (g.phase === 'vote' && g.votesCast >= voters) return [rnd(1000, 2000), { type: 'close_vote' }]
        if (g.phase === 'table_vote') return [rnd(2500, 4000), { type: 'table_result', yes: Math.random() < 0.65 }]
      }
      if (!g.myRole || !g.me.alive) return null
      if (g.phase === 'reveal' && !g.acked) return [rnd(1000, 3000), { type: 'ack' }]
      if (g.phase === 'nominate' && me === g.captain && g.eligible?.length)
        return [rnd(2000, 4000), { type: 'nominate', target: pick(g.eligible) }]
      if (g.phase === 'vote' && !g.me.shackled && g.myVote === undefined)
        return [rnd(1500, 4000), { type: 'vote', yes: Math.random() < 0.65 }]
      // Play to their side: Miço wants Liman, pirates want Açık Deniz (with an
      // occasional bluff so they are not trivially readable).
      const want = g.myRole === 'mico' ? 'liman' : Math.random() < 0.8 ? 'acik-deniz' : 'liman'
      const prefer = (hand, card) => (hand.indexOf(card) >= 0 ? hand.indexOf(card) : 0)
      const avoid = (hand, card) => {
        const i = hand.findIndex((c) => c !== card)
        return i >= 0 ? i : 0
      }
      if (g.phase === 'captain' && me === g.captain && g.hand)
        return [rnd(2000, 4000), { type: 'discard', index: avoid(g.hand, want) }]
      if (g.phase === 'helm' && me === g.nominee && g.hand)
        return [rnd(2000, 4000), { type: 'play', index: prefer(g.hand, want) }]
      if (g.phase === 'power' && me === g.captain) {
        if (g.power === 'durbun') return [rnd(2000, 3000), { type: 'power' }]
        const targets = g.players.filter((p) => p.alive && p.id !== me).map((p) => p.id)
        return [rnd(2500, 4000), { type: 'power', target: pick(targets) }]
      }
    }
    return null
  }

  const schedule = () => {
    if (pending) return
    const first = decide(latest)
    if (!first) return
    pending = setTimeout(() => {
      pending = null
      const now = decide(latest) // re-check on the newest state
      if (now) act(now[1])
    }, first[0])
  }

  const connect = () => {
    ws = new WebSocket(wsURL)
    ws.onopen = () => send({ t: 'auth', token: `dev:${sub}` })
    ws.onmessage = (ev) => {
      const m = JSON.parse(ev.data)
      if (m.t === 'hello') send({ t: 'join', code })
      if (m.t === 'error') console.log(`[${name}] ${m.code}: ${m.message}`)
      if (m.t === 'left') console.log(`[${name}] left the room`)
      if (m.t !== 'room') return
      latest = m.room
      schedule()
    }
    ws.onclose = () => setTimeout(connect, 1500)
  }
  connect()
  setInterval(() => send({ t: 'ping' }), 20_000)
  return name
}

const count = Math.min(Number(countArg) || 3, NAMES.length)
for (let i = 0; i < count; i++) {
  const sub = `bot${i + 1}`
  await ensureUser(sub, NAMES[i])
  console.log(`${runBot(sub, NAMES[i])} → ${code}`)
}
