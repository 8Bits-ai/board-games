import { useState } from 'react'
import { ApiError, type Api } from '../lib/api'
import type { User } from '../lib/types'
import { Button, Card, Input, Screen } from '../components/ui'
import { PrivacyText } from './Privacy'

export function Register({
  api,
  suggestedName,
  onDone,
  onSignOut,
}: {
  api: Api
  suggestedName?: string | null
  onDone: (u: User) => void
  onSignOut: () => void
}) {
  const [name, setName] = useState(suggestedName ?? '')
  const [agree, setAgree] = useState(false)
  const [showText, setShowText] = useState(false)
  const [busy, setBusy] = useState(false)
  const [msg, setMsg] = useState<string | null>(null)

  const submit = async () => {
    setBusy(true)
    setMsg(null)
    try {
      const { version } = await api.consent()
      onDone(await api.register(name, version))
    } catch (e) {
      setMsg(e instanceof ApiError ? e.message : 'Kayıt başarısız')
    } finally {
      setBusy(false)
    }
  }

  return (
    <Screen title="Kaydını tamamla" right={<button className="text-sm text-mute" onClick={onSignOut}>Çıkış</button>}>
      <Card className="space-y-4">
        <label className="block">
          <span className="mb-2 block text-mute">Oyunlarda görünecek adın</span>
          <Input maxLength={24} value={name} onChange={(e) => setName(e.target.value)} placeholder="ör. Ayşe" />
        </label>
        <label className="flex items-start gap-3">
          <input type="checkbox" className="mt-1 h-5 w-5 accent-[var(--color-accent)]" checked={agree} onChange={(e) => setAgree(e.target.checked)} />
          <span className="text-sm">
            <button className="text-accent underline" onClick={() => setShowText(!showText)}>
              Aydınlatma metnini
            </button>{' '}
            okudum, anladım.
          </span>
        </label>
        {showText && <PrivacyText />}
        <Button disabled={busy || !agree || name.trim().length < 2} onClick={submit}>
          Başla
        </Button>
        {msg && <p className="text-center font-semibold text-bad">{msg}</p>}
      </Card>
    </Screen>
  )
}
