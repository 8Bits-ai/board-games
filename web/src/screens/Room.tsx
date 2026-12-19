import { useState } from 'react'
import type { RoomSocket } from '../lib/socket'
import type { RoomView } from '../lib/types'
import { useStore } from '../store'
import { gameUIs } from '../games/registry'
import { Button, Card, IconButton, Screen, Sheet } from '../components/ui'
import { Icon } from '../components/icons'
import { Guide } from '../components/Guide'
import { promo } from '../lib/promo'

export function Room({ room, socket }: { room: RoomView; socket: RoomSocket }) {
  const games = useStore((s) => s.games)
  const toast = useStore((s) => s.toast)
  const meta = games.find((g) => g.id === room.gameId)
  const ui = gameUIs[room.gameId]
  const isHost = room.hostId === room.me
  const [menu, setMenu] = useState(false)
  const [rules, setRules] = useState(false)
  const [confirmEnd, setConfirmEnd] = useState(false)
  const [confirmRestart, setConfirmRestart] = useState(false)

  const share = async () => {
    const url = `${location.origin}/r/${room.code}`
    // share/clipboard need HTTPS; on plain-http LAN testing just show the code.
    if (navigator.share) {
      try {
        await navigator.share({ title: meta?.name, text: `Oda kodu: ${room.code}`, url })
      } catch {
        /* user cancelled */
      }
      return
    }
    try {
      await navigator.clipboard.writeText(url)
      toast({ code: 'COPIED', message: 'Bağlantı kopyalandı' })
    } catch {
      toast({ code: 'CODE', message: `Oda kodu: ${room.code}` })
    }
  }

  const playing = room.phase !== 'lobby' && room.game && ui
  const header = (
    <div className="flex items-center gap-2">
      <IconButton label="Oda kodunu paylaş" onClick={share} className="font-mono tracking-widest">
        {room.code}
      </IconButton>
      <IconButton label="Menü" onClick={() => setMenu(true)} className="relative z-[55] bg-bg !px-0">
        <Icon name="more" />
      </IconButton>
    </div>
  )

  const menuSheet = (
    <Sheet top open={menu} onClose={() => setMenu(false)} kicker={meta?.name} title="Menü">
      <div className="space-y-2">
        {ui && (
          <Button variant="ghost" onClick={() => (setMenu(false), setRules(true))}>
            Nasıl oynanır?
          </Button>
        )}
        <Button variant="ghost" onClick={() => (setMenu(false), share())}>
          Davet bağlantısını paylaş
        </Button>
        {isHost && room.phase === 'playing' && (
          <Button variant="ghost" onClick={() => (setMenu(false), setConfirmRestart(true))}>
            Yeniden dağıt
          </Button>
        )}
        {isHost && room.phase === 'playing' && (
          <Button variant="ghost" onClick={() => (setMenu(false), setConfirmEnd(true))}>
            Oyunu bitir, lobiye dön
          </Button>
        )}
        <Button variant="quiet" className="!text-bad" onClick={() => socket.leave()}>
          Odadan çık
        </Button>
      </div>
    </Sheet>
  )

  const rulesSheet = ui && (
    <Sheet top open={rules} onClose={() => setRules(false)} kicker={meta?.name} title="Nasıl oynanır?">
      {ui.guide ? (
        <Guide steps={ui.guide} />
      ) : (
        <ol className="space-y-3">
          {ui.rules.map((r, i) => (
            <li key={r} className="flex gap-3 text-sm leading-relaxed">
              <span className="font-display w-4 shrink-0 text-accent">{i + 1}</span>
              <span className="text-ink/90">{r}</span>
            </li>
          ))}
        </ol>
      )}
    </Sheet>
  )

  const restartSheet = (
    <Sheet top open={confirmRestart} onClose={() => setConfirmRestart(false)} kicker="Moderatör" title="Yeniden dağıtılsın mı?">
      <p className="mb-5 text-mute">
        Bu oyun iptal edilir; aynı oyuncular ve ayarlarla roller ve kartlar baştan dağıtılır. Biri rolünü yanlışlıkla
        belli ettiyse kullanın.
      </p>
      <Button onClick={() => (setConfirmRestart(false), socket.restart())}>Yeniden dağıt</Button>
      <Button variant="quiet" className="mt-1" onClick={() => setConfirmRestart(false)}>
        Vazgeç
      </Button>
    </Sheet>
  )

  const endSheet = (
    <Sheet top open={confirmEnd} onClose={() => setConfirmEnd(false)} title="Oyun bitirilsin mi?">
      <p className="mb-5 text-mute">Herkes lobiye döner, bu oyunun ilerlemesi kaybolur.</p>
      <Button variant="bad" onClick={() => (setConfirmEnd(false), socket.lobby())}>
        Bitir
      </Button>
      <Button variant="quiet" className="mt-1" onClick={() => setConfirmEnd(false)}>
        Vazgeç
      </Button>
    </Sheet>
  )

  if (playing) {
    return (
      <Screen title={meta?.name} right={header}>
        <div className="flex flex-1 flex-col">
          <ui.Board key={room.gameNo} room={room} game={room.game} act={(d) => socket.action(d)} />
          {room.phase === 'finished' && (
            <div className="mt-6 space-y-2">
              {isHost ? (
                <>
                  <Button onClick={() => socket.start()}>Tekrar oyna</Button>
                  <Button variant="ghost" onClick={() => socket.lobby()}>
                    Lobiye dön
                  </Button>
                </>
              ) : (
                <p className="text-center text-sm text-mute">Oda sahibi yeni oyunu başlatabilir.</p>
              )}
            </div>
          )}
        </div>
        {menuSheet}
        {rulesSheet}
        {endSheet}
        {restartSheet}
      </Screen>
    )
  }

  const count = room.members.length
  const enough = meta ? count >= meta.minPlayers : false

  return (
    <Screen title={meta?.name ?? 'Lobi'} right={header}>
      <button onClick={share} className="mb-6 rounded-2xl border border-dashed border-line py-5 text-center transition hover:bg-panel">
        <div className="label">Oda kodu</div>
        <div className="my-1 font-mono text-4xl font-semibold tracking-[.3em] text-accent">{room.code}</div>
        <div className="flex items-center justify-center gap-1.5 text-sm text-mute">
          <Icon name="share" size={14} /> Arkadaşlarına gönder
        </div>
      </button>

      <section className="mb-6">
        <div className="mb-2 flex items-baseline justify-between">
          <h2 className="label">Oyuncular</h2>
          <span className="text-xs text-mute">
            {count}
            {meta && ` · en az ${meta.minPlayers}`}
          </span>
        </div>
        <ul className="divide-y divide-line/60 rounded-2xl border border-line">
          {room.members.map((m) => (
            <li key={m.id} className="flex items-center gap-3 px-4 py-3">
              <span className={`h-2 w-2 shrink-0 rounded-full ${m.online ? 'bg-good' : 'bg-line'}`} />
              <span className="flex-1 truncate">
                {m.name}
                {m.id === room.me && <span className="text-mute"> · sen</span>}
              </span>
              {m.id === room.hostId && <span className="text-xs text-mute">oda sahibi</span>}
            </li>
          ))}
        </ul>
      </section>

      {ui?.Settings && (
        <section className="mb-6">
          <h2 className="label mb-2">Ayarlar{!isHost && ' · oda sahibi değiştirir'}</h2>
          <Card>
            <ui.Settings
              settings={room.settings ?? {}}
              disabled={!isHost}
              onChange={(s) => socket.settings(s)}
              members={room.members}
              hostId={room.hostId}
              me={room.me}
            />
          </Card>
        </section>
      )}

      {ui && (
        <button
          className="mb-6 flex items-center gap-4 rounded-2xl border border-line p-3 text-left transition hover:bg-panel"
          onClick={() => setRules(true)}
        >
          {ui.art ? (
            <img src={promo(ui.art)} alt="" className="h-14 w-20 shrink-0 rounded-lg object-cover" />
          ) : (
            <Icon name="book" size={22} className="text-accent" />
          )}
          <span className="flex-1">
            <span className="block font-semibold">Nasıl oynanır?</span>
            <span className="text-sm text-mute">{ui.guide ? `${ui.guide.length} adımda resimli anlatım` : 'Kurallar'}</span>
          </span>
          <span className="text-mute">›</span>
        </button>
      )}

      <div className="sticky bottom-0 mt-auto bg-bg pt-3 pb-1 shadow-[0_-24px_24px_-4px_var(--color-bg)]">
        {isHost ? (
          <Button big disabled={!enough} onClick={() => socket.start()}>
            {enough ? 'Oyunu başlat' : `En az ${meta?.minPlayers} kişi gerekli`}
          </Button>
        ) : (
          <p className="py-3 text-center text-mute">Oda sahibinin başlatması bekleniyor…</p>
        )}
      </div>
      {menuSheet}
      {rulesSheet}
    </Screen>
  )
}
