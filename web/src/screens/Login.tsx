import { useState } from 'react'
import { authErrorMessage, type AuthClient } from '../lib/auth'
import { APP_NAME, Button, Card, Input, Screen } from '../components/ui'

export function Login({ auth }: { auth: AuthClient }) {
  const [mode, setMode] = useState<'in' | 'up'>('in')
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [name, setName] = useState('')
  const [busy, setBusy] = useState(false)
  const [msg, setMsg] = useState<string | null>(null)

  const run = async (fn: () => Promise<void>) => {
    setBusy(true)
    setMsg(null)
    try {
      await fn()
    } catch (e) {
      setMsg(authErrorMessage(e))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Screen>
      <div className="mt-10 mb-8 text-center">
        <img src="/icon.svg" alt="" className="mx-auto mb-4 h-20 w-20" />
        <h1 className="font-display text-5xl">{APP_NAME}</h1>
        <p className="mt-2 text-mute">Masa yok, kart yok. Telefonlar yeter.</p>
      </div>

      {auth.mode === 'dev' ? (
        <Card className="space-y-3">
          <p className="text-sm text-mute">Geliştirme modu: sadece bir isim gir.</p>
          <Input placeholder="İsmin" value={name} onChange={(e) => setName(e.target.value)} />
          <Button disabled={busy || !name.trim()} onClick={() => run(() => auth.signInDev!(name))}>
            Giriş yap
          </Button>
        </Card>
      ) : (
        <Card className="space-y-3">
          <Button variant="ghost" disabled={busy} onClick={() => run(() => auth.signInGoogle!())}>
            Google ile devam et
          </Button>
          <div className="py-1 text-center text-sm text-mute">veya e-posta ile</div>
          <form
            className="space-y-3"
            onSubmit={(e) => {
              e.preventDefault()
              run(() => (mode === 'in' ? auth.signInEmail! : auth.signUpEmail!)(email.trim(), password))
            }}
          >
            <Input type="email" autoComplete="email" placeholder="E-posta" value={email} onChange={(e) => setEmail(e.target.value)} />
            <Input
              type="password"
              autoComplete={mode === 'in' ? 'current-password' : 'new-password'}
              placeholder="Şifre"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
            />
            <Button disabled={busy || !email || password.length < 6}>{mode === 'in' ? 'Giriş yap' : 'Kayıt ol'}</Button>
          </form>
          <div className="flex justify-between text-sm">
            <button className="text-accent" onClick={() => setMode(mode === 'in' ? 'up' : 'in')}>
              {mode === 'in' ? 'Hesabın yok mu? Kayıt ol' : 'Hesabın var mı? Giriş yap'}
            </button>
            {mode === 'in' && (
              <button
                className="text-mute"
                onClick={() =>
                  email
                    ? run(async () => {
                        await auth.resetPassword!(email.trim())
                        setMsg('Şifre sıfırlama e-postası gönderildi')
                      })
                    : setMsg('Önce e-postanı yaz')
                }
              >
                Şifremi unuttum
              </button>
            )}
          </div>
        </Card>
      )}
      {msg && <p className="mt-4 text-center font-semibold text-accent">{msg}</p>}
    </Screen>
  )
}
