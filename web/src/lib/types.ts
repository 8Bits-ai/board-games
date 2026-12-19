export type User = {
  id: string
  displayName: string
  createdAt: string
  consentVersion: string
}

export type GameMeta = {
  id: string
  name: string
  description: string
  playersHint?: string
  minPlayers: number
  maxPlayers: number
  defaultSettings: Record<string, unknown>
}

export type Member = { id: string; name: string; online: boolean }

export type RoomView<G = unknown> = {
  code: string
  version: number
  gameNo: number
  gameId: string
  phase: 'lobby' | 'playing' | 'finished'
  hostId: string
  me: string
  members: Member[]
  settings?: Record<string, unknown>
  game: G | null
}

export type ServerError = { code: string; message: string; actionId?: string }
