import { create } from 'zustand'
import type { ConnState } from './lib/socket'
import type { GameMeta, RoomView, ServerError, User } from './lib/types'

type State = {
  me: User | null
  room: RoomView | null
  clockOffset: number // serverNow - clientNow (ms)
  conn: ConnState
  error: ServerError | null
  games: GameMeta[]
  set: (p: Partial<State>) => void
  toast: (e: ServerError | null) => void
}

export const useStore = create<State>((set) => ({
  me: null,
  room: null,
  clockOffset: 0,
  conn: 'connecting',
  error: null,
  games: [],
  set: (p) => set(p),
  toast: (e) => {
    set({ error: e })
    if (e) setTimeout(() => set((s) => (s.error === e ? { error: null } : s)), 3500)
  },
}))
