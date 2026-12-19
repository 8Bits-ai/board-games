import { useState } from 'react'
import type { RoomSocket } from '../lib/socket'
import { useStore } from '../store'
import { Button, IconButton, Input, Screen } from '../components/ui'
import { Icon } from '../components/icons'
import { gameUIs } from '../games/registry'
import { promo } from '../lib/promo'

export function Home({ socket, onAccount }: { socket: RoomSocket; onAccount: () => void }) {
  const me = useStore((s) => s.me)
  const games = useStore((s) => s.games)
  const [code, setCode] = useState('')

  return (
    <Screen
      title={`Merhaba, ${me?.displayName ?? ''}`}
      right={
        <IconButton label="Hesabım" onClick={onAccount} className="!px-0">
          <Icon name="user" size={18} />
        </IconButton>
      }
    >
      <section className="mb-8">
        <h2 className="label mb-2">Odaya katıl</h2>
        <form
          className="flex gap-2"
          onSubmit={(e) => {
            e.preventDefault()
            if (code.trim().length === 5) socket.join(code.trim().toUpperCase())
          }}
        >
          <Input
            value={code}
            onChange={(e) => setCode(e.target.value.toUpperCase().replace(/[^A-Z0-9]/g, '').slice(0, 5))}
            placeholder="KOD"
            autoCapitalize="characters"
            className="text-center font-mono text-xl tracking-[.4em]"
          />
          <Button className="!w-auto px-6" disabled={code.length !== 5}>
            Gir
          </Button>
        </form>
      </section>

      <h2 className="label mb-2">Oda kur</h2>
      <div className="space-y-3">
        {games.map((g) => (
          <button
            key={g.id}
            onClick={() => socket.create(g.id)}
            className="w-full overflow-hidden rounded-2xl border border-line bg-panel text-left transition hover:border-mute active:scale-[.99]"
          >
            {gameUIs[g.id]?.art && (
              <div className="relative aspect-[16/7] overflow-hidden">
                <img src={promo(gameUIs[g.id].art!)} alt="" className="h-full w-full object-cover" loading="lazy" />
                <div className="absolute inset-0 bg-gradient-to-t from-panel to-transparent" />
              </div>
            )}
            <div className={`p-4 ${gameUIs[g.id]?.art ? '-mt-10 relative' : ''}`}>
              <div className="font-display text-2xl">{g.name}</div>
              <div className="mt-0.5 text-xs text-accent">{g.playersHint ?? `${g.minPlayers}–${g.maxPlayers} kişi`}</div>
              <p className="mt-2 text-sm leading-relaxed text-mute">{g.description}</p>
            </div>
          </button>
        ))}
        {games.length === 0 && <p className="text-mute">Oyunlar yükleniyor…</p>}
      </div>
    </Screen>
  )
}
