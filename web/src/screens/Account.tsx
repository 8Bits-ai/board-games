import { useState } from 'react'
import { ApiError, type Api } from '../lib/api'
import { useStore } from '../store'
import { Button, Card, Input, Screen } from '../components/ui'
import { PrivacyText } from './Privacy'

export function Account({ api, onBack, onSignOut }: { api: Api; onBack: () => void; onSignOut: () => void }) {
  const me = useStore((s) => s.me)!
  const set = useStore((s) => s.set)
  const [name, setName] = useState(me.displayName)
  const [msg, setMsg] = useState<string | null>(null)
  const [confirmDelete, setConfirmDelete] = useState(false)

  const guard = async (fn: () => Promise<void>) => {
    setMsg(null)
    try {
      await fn()
    } catch (e) {
      setMsg(e instanceof ApiError ? e.message : 'İşlem başarısız')
    }
  }

  return (
    <Screen title="Hesabım" right={<button className="text-accent" onClick={onBack}>Geri</button>}>
      <div className="space-y-4">
        <Card className="space-y-3">
          <span className="block text-mute">Görünen ad</span>
          <Input maxLength={24} value={name} onChange={(e) => setName(e.target.value)} />
          <Button
            variant="ghost"
            disabled={name.trim() === me.displayName || name.trim().length < 2}
            onClick={() => guard(async () => set({ me: await api.rename(name) }))}
          >
            Kaydet
          </Button>
        </Card>

        <Card className="space-y-3">
          <Button
            variant="ghost"
            onClick={() =>
              guard(async () => {
                const data = await api.exportMe()
                const url = URL.createObjectURL(new Blob([JSON.stringify(data, null, 2)], { type: 'application/json' }))
                const a = Object.assign(document.createElement('a'), { href: url, download: 'verilerim.json' })
                a.click()
                URL.revokeObjectURL(url)
              })
            }
          >
            Verilerimi indir
          </Button>
          <Button variant="ghost" onClick={onSignOut}>
            Çıkış yap
          </Button>
          {!confirmDelete ? (
            <Button variant="bad" onClick={() => setConfirmDelete(true)}>
              Hesabımı sil
            </Button>
          ) : (
            <div className="space-y-2 rounded-2xl border border-bad p-3">
              <p className="text-sm">Hesabın ve tüm verilerin kalıcı olarak silinecek. Emin misin?</p>
              <Button
                variant="bad"
                onClick={() =>
                  guard(async () => {
                    await api.deleteMe()
                    onSignOut()
                  })
                }
              >
                Evet, kalıcı olarak sil
              </Button>
              <Button variant="ghost" onClick={() => setConfirmDelete(false)}>
                Vazgeç
              </Button>
            </div>
          )}
        </Card>
        {msg && <p className="text-center font-semibold text-bad">{msg}</p>}
        <Card>
          <PrivacyText />
        </Card>
      </div>
    </Screen>
  )
}
