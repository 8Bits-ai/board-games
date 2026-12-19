import type { GameMeta, User } from './types'

export class ApiError extends Error {
  constructor(public status: number, public code: string, message: string) {
    super(message)
  }
}

type TokenFn = () => Promise<string | null>

async function call<T>(getToken: TokenFn, method: string, path: string, body?: unknown): Promise<T> {
  const token = await getToken()
  const res = await fetch(path, {
    method,
    headers: {
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
      ...(body ? { 'Content-Type': 'application/json' } : {}),
    },
    body: body ? JSON.stringify(body) : undefined,
  })
  if (res.status === 204) return undefined as T
  const data = await res.json().catch(() => ({}))
  if (!res.ok) throw new ApiError(res.status, data.code ?? 'INTERNAL', data.message ?? 'Hata')
  return data as T
}

export function createApi(getToken: TokenFn) {
  return {
    me: () => call<User>(getToken, 'GET', '/api/me'),
    register: (displayName: string, consent: string) =>
      call<User>(getToken, 'POST', '/api/me', { displayName, consent }),
    rename: (displayName: string) => call<User>(getToken, 'PATCH', '/api/me', { displayName }),
    deleteMe: () => call<void>(getToken, 'DELETE', '/api/me'),
    exportMe: () => call<unknown>(getToken, 'GET', '/api/me/export'),
    consent: () => call<{ version: string }>(getToken, 'GET', '/api/consent'),
    games: () => call<GameMeta[]>(getToken, 'GET', '/api/games'),
  }
}

export type Api = ReturnType<typeof createApi>
