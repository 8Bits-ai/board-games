import { useEffect, useMemo, useState } from 'react'
import type { AuthClient, AuthUser } from './lib/auth'
import { ApiError, createApi } from './lib/api'
import { RoomSocket } from './lib/socket'
import { useStore } from './store'
import { ConnBadge, Spinner, Toast } from './components/ui'
import { Login } from './screens/Login'
import { Register } from './screens/Register'
import { Home } from './screens/Home'
import { Room } from './screens/Room'
import { Account } from './screens/Account'

type Phase = 'loading' | 'signed-out' | 'needs-profile' | 'ready'

// Deep link: /r/ABCDE joins that room after sign-in.
function roomFromUrl(): string | null {
  const m = location.pathname.match(/^\/r\/([A-Za-z0-9]{5})$/)
  return m ? m[1].toUpperCase() : null
}

export function App({ auth }: { auth: AuthClient }) {
  const api = useMemo(() => createApi(() => auth.getToken()), [auth])
  const [phase, setPhase] = useState<Phase>('loading')
  const [authUser, setAuthUser] = useState<AuthUser | null>(null)
  const [screen, setScreen] = useState<'main' | 'account'>('main')
  const [socket, setSocket] = useState<RoomSocket | null>(null)
  const { me, room, set, toast } = useStore()

  // 1. auth state → profile
  useEffect(
    () =>
      auth.onChange(async (u) => {
        setAuthUser(u)
        if (!u) {
          set({ me: null, room: null })
          return setPhase('signed-out')
        }
        try {
          set({ me: await api.me() })
          setPhase('ready')
        } catch (e) {
          if (e instanceof ApiError && e.code === 'PROFILE_REQUIRED') setPhase('needs-profile')
          else {
            toast({ code: 'API', message: e instanceof Error ? e.message : 'Sunucuya ulaşılamadı' })
            setPhase('signed-out')
          }
        }
      }),
    [auth, api, set, toast],
  )

  // 2. ready → games list + websocket
  useEffect(() => {
    if (phase !== 'ready') return
    api.games().then((games) => set({ games })).catch(() => {})
    const s = new RoomSocket(() => auth.getToken(), {
      onState: (conn) => set({ conn }),
      onHello: (u) => set({ me: u }),
      onRoom: (r, serverNow) => {
        set({ room: r, clockOffset: serverNow - Date.now() })
        if (location.pathname !== `/r/${r.code}`) history.replaceState(null, '', `/r/${r.code}`)
      },
      onLeft: () => {
        set({ room: null })
        history.replaceState(null, '', '/')
      },
      onError: (e) => toast(e),
      onAuthFailed: (code) => setPhase(code === 'PROFILE_REQUIRED' ? 'needs-profile' : 'signed-out'),
    })
    setSocket(s)
    const deep = roomFromUrl()
    if (deep) s.join(deep)
    s.connect()
    return () => {
      s.close()
      setSocket(null)
    }
  }, [phase, api, auth, set, toast])

  const signOut = async () => {
    socket?.leave()
    await auth.signOut()
    setScreen('main')
  }

  let body
  if (phase === 'loading') body = <Spinner />
  else if (phase === 'signed-out') body = <Login auth={auth} />
  else if (phase === 'needs-profile')
    body = (
      <Register
        api={api}
        suggestedName={authUser?.name}
        onSignOut={signOut}
        onDone={(u) => {
          set({ me: u })
          setPhase('ready')
        }}
      />
    )
  else if (!me || !socket) body = <Spinner />
  else if (screen === 'account') body = <Account api={api} onBack={() => setScreen('main')} onSignOut={signOut} />
  else if (room) body = <Room room={room} socket={socket} />
  else body = <Home socket={socket} onAccount={() => setScreen('account')} />

  return (
    <>
      {phase === 'ready' && <ConnBadge />}
      {body}
      <Toast />
    </>
  )
}
