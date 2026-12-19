// Kara Bayrak UI. Principle: people look at each other, not at their phones.
// The screen shows only the state of the voyage; everything a player has to
// do arrives as a sheet when it is their turn, results are announced in a
// short pop-up, and the moderator is walked through the round step by step.
import { useEffect, useRef, useState, type ReactNode } from 'react'
import type { BoardProps, GameUI, SettingsProps } from '../registry'
import { Button, Segmented, Sheet, Toggle } from '../../components/ui'
import { Icon, type IconName } from '../../components/icons'
import { preload, promo } from '../../lib/promo'

type Role = 'mico' | 'korsan' | 'karasakal'
type Card = 'liman' | 'acik-deniz'
type Power = '' | 'durbun' | 'sandik' | 'pranga' | 'tahta'
type Player = { id: string; name: string; alive: boolean; shackled: boolean; voted: boolean; role?: Role }
type GameEvent = {
  kind: string
  actor?: string
  target?: string
  card?: Card
  power?: Power
  yes?: number
  no?: number
  passed?: boolean
  table?: boolean
}
type Settings = { vote: 'digital' | 'table'; reveal: 'digital' | 'table'; moderatorPlays: boolean; seatOrder?: string[] }
type Phase = 'reveal' | 'nominate' | 'vote_ready' | 'vote' | 'table_vote' | 'captain' | 'helm' | 'power' | 'over'
type View = {
  settings: Settings
  acked: boolean
  ackCount: number
  playerCount: number
  votesCast: number
  phase: Phase
  round: number
  captain: string
  nominee: string
  prevHelm: string
  me: Player
  myRole: Role | ''
  players: Player[]
  eligible?: string[]
  myVote?: boolean
  lastVote?: { captain: string; nominee: string; votes: Record<string, boolean> | null; passed: boolean; table?: boolean }
  hand?: Card[]
  ports: number
  flags: number
  storm: number
  track: Power[]
  deckCount: number
  power?: Power
  peek?: Card[]
  inspections?: { target: string; team: 'micolar' | 'korsanlar' }[]
  events: GameEvent[] | null
  eventNo: number
  winner?: 'micolar' | 'korsanlar'
  winReason?: string
  danger: boolean
  nextCaptain: string
  karasakalKnows: boolean
}
type Act = (d: Record<string, unknown>) => void
type NameFn = (id?: string) => string

// ---------- copy ----------

const POWER: Record<Exclude<Power, ''>, { icon: IconName; name: string; desc: string }> = {
  durbun: { icon: 'eye', name: 'Dürbün', desc: 'Destenin üstündeki 3 rota kartına gizlice bak.' },
  sandik: { icon: 'chest', name: 'Sandık araması', desc: 'Bir oyuncunun Miço mu Korsan mı olduğunu gizlice öğren.' },
  pranga: { icon: 'chain', name: 'Pranga', desc: 'Seçtiğin oyuncu sonraki turda oy veremez ve dümenci olamaz.' },
  tahta: { icon: 'skull', name: 'Tahtaya yürüt', desc: 'Bir oyuncuyu oyundan çıkar. Karasakal ise Miçolar kazanır.' },
}

const ROLE: Record<Role, { title: string; side: string; goal: string; tone: string; icon: IconName }> = {
  mico: {
    title: 'Miço',
    side: 'Miçolar',
    goal: 'Gemiyi 5 Liman’la Hazine Adası’na ulaştır ya da Karasakal’ı tahtaya yürüt.',
    tone: 'text-team-b',
    icon: 'anchor',
  },
  korsan: {
    title: 'Korsan',
    side: 'Korsanlar',
    goal: '6 Açık Deniz rotası çiz ya da 3 Açık Deniz’den sonra Karasakal’ı dümene geçir. Miço gibi görün.',
    tone: 'text-bad',
    icon: 'flag',
  },
  karasakal: {
    title: 'Karasakal',
    side: 'Korsanlar',
    goal: 'Korsanlar seni tanıyor. Miço gibi görün; 3 Açık Deniz’den sonra dümenci seçilirsen gemi senin.',
    tone: 'text-bad',
    icon: 'skull',
  },
}

const WIN: Record<string, string> = {
  ports: 'Gemi Hazine Adası’na ulaştı.',
  karasakal_plank: 'Karasakal tahtaya yürütüldü.',
  flags: 'Gemi açık denizlerde kayboldu.',
  karasakal_helm: 'Karasakal dümene geçti; gemi lanetlendi.',
}

const RESULT_ART: Record<string, string> = {
  ports: 'kb-hero',
  karasakal_plank: 'kb-plank',
  flags: 'kb-dutchman',
  karasakal_helm: 'kb-karasakal',
}

// Eyes-closed ritual. In 5–6 player games Karasakal opens his eyes with the
// pirates; from 7 players on he stays blind and only raises his thumb.
const ritualSteps = (karasakalKnows: boolean) =>
  karasakalKnows
    ? [
        'Herkes rolüne baksın, sonra telefonunu ters çevirsin.',
        'Herkes gözlerini kapatsın ve yumruğunu masaya koysun.',
        'Korsanlar ve Karasakal gözlerini açsın ve birbirlerine baksın.',
        'Korsanlar ve Karasakal gözlerini kapatsın.',
        'Herkes gözlerini açsın.',
      ]
    : [
        'Herkes rolüne baksın, sonra telefonunu ters çevirsin.',
        'Herkes gözlerini kapatsın ve yumruğunu masaya koysun.',
        'Korsanlar gözlerini açsın ve birbirlerine baksın.',
        'Karasakal, gözlerin kapalı kalsın; başparmağını kaldır. Korsanlar, Karasakal’ı görün.',
        'Karasakal başparmağını indirsin. Korsanlar gözlerini kapatsın.',
        'Herkes gözlerini açsın.',
      ]

const VOTE_COPY = {
  digital: 'Herkes telefonundan gizlice oy verir; moderatör kapatınca açıklanır.',
  table: 'Oylama masada yüz yüze yapılır; moderatör sonucu girer.',
}
const REVEAL_COPY = {
  digital: 'Korsanlar birbirini bir kez ekranda görür, sonra kaybolur.',
  table: 'Moderatör “herkes gözlerini kapatsın…” ritüelini yönetir.',
}

// ---------- small pieces ----------

function RouteCard({ card, onClick, size = 'md' }: { card: Card; onClick?: () => void; size?: 'sm' | 'md' | 'lg' }) {
  const port = card === 'liman'
  if (size !== 'sm') {
    // Illustrated card; the label below keeps it readable at a glance.
    const inner = (
      <>
        <img src={promo(port ? 'kb-liman' : 'kb-acikdeniz')} alt="" className="w-full rounded-lg" draggable={false} />
        <span className={`font-display mt-2 flex items-center justify-center gap-1.5 ${size === 'lg' ? 'text-lg' : 'text-sm'} ${port ? 'text-good' : 'text-bad'}`}>
          <Icon name={port ? 'anchor' : 'wave'} size={size === 'lg' ? 18 : 14} /> {port ? 'Liman' : 'Açık Deniz'}
        </span>
      </>
    )
    const cls = `${size === 'lg' ? 'flex-1' : 'w-24 shrink-0'} block rounded-xl ${onClick ? 'transition active:scale-[.97] hover:brightness-110' : ''}`
    return onClick ? (
      <button className={cls} onClick={onClick}>
        {inner}
      </button>
    ) : (
      <span className={cls}>{inner}</span>
    )
  }
  // Small inline chip (e.g. "the captain discarded: Liman").
  return (
    <span
      className={`inline-flex h-7 items-center gap-1.5 rounded-full border px-2.5 ${
        port ? 'border-good/60 bg-good/10 text-good' : 'border-bad/60 bg-bad/10 text-bad'
      }`}
    >
      <Icon name={port ? 'anchor' : 'wave'} size={14} />
      <span className="text-sm font-semibold">{port ? 'Liman' : 'Açık Deniz'}</span>
    </span>
  )
}

function Tracks({ v }: { v: View }) {
  return (
    <div className="space-y-3">
      <div>
        <div className="mb-1.5 flex items-baseline justify-between">
          <span className="label">Liman</span>
          <span className="text-xs text-mute">{v.ports} / 5 · Hazine Adası</span>
        </div>
        <div className="grid grid-cols-5 gap-1.5">
          {Array.from({ length: 5 }, (_, i) => (
            <div
              key={i}
              className={`flex h-10 items-center justify-center rounded-lg border ${
                i < v.ports ? 'border-good/50 bg-good/15 text-good' : 'border-line'
              }`}
            >
              {i < v.ports && <Icon name="anchor" size={16} />}
            </div>
          ))}
        </div>
      </div>
      <div>
        <div className="mb-1.5 flex items-baseline justify-between">
          <span className="label">Açık Deniz</span>
          <span className="text-xs text-mute">{v.flags} / 6 · korsanlar kazanır</span>
        </div>
        <div className="grid grid-cols-6 gap-1.5">
          {v.track.map((p, i) => {
            const done = i < v.flags
            const last = i === v.track.length - 1
            return (
              <div
                key={i}
                title={p ? POWER[p].name : last ? 'Korsanlar kazanır' : ''}
                className={`flex h-10 items-center justify-center rounded-lg border ${
                  done ? 'border-bad/50 bg-bad/15 text-bad' : 'border-line text-mute'
                }`}
              >
                {done ? (
                  <Icon name="wave" size={16} />
                ) : p ? (
                  <Icon name={POWER[p].icon} size={15} className="opacity-60" />
                ) : last ? (
                  <Icon name="flag" size={15} className="opacity-60" />
                ) : null}
              </div>
            )
          })}
        </div>
      </div>
      <div className="flex items-center justify-between text-xs text-mute">
        <span className="flex items-center gap-1.5">
          Fırtına
          {Array.from({ length: 3 }, (_, i) => (
            <span key={i} className={`h-2 w-2 rounded-full ${i < v.storm ? 'bg-accent' : 'bg-line'}`} />
          ))}
        </span>
        <span>Destede {v.deckCount} kart</span>
      </div>
    </div>
  )
}

function RoleBody({ v, name }: { v: View; name: NameFn }) {
  if (!v.myRole) return null
  const r = ROLE[v.myRole]
  const allies = v.players.filter((p) => p.id !== v.me.id && p.role)
  return (
    <div className="space-y-4">
      <div className="flex items-center gap-4">
        <img
          src={promo(`kb-${v.myRole}`)}
          alt=""
          className="h-32 w-24 shrink-0 rounded-xl border border-line object-cover"
          draggable={false}
        />
        <div>
          <div className={`font-display text-3xl ${r.tone}`}>{r.title}</div>
          <div className="text-sm text-mute">{r.side}</div>
        </div>
      </div>
      <p className="leading-relaxed text-ink/90">{r.goal}</p>
      {allies.length > 0 && (
        <div className="rounded-xl border border-bad/40 bg-bad/5 p-3">
          <div className="label mb-1.5 !text-bad">Gemideki adamların</div>
          {allies.map((p) => (
            <div key={p.id} className="flex justify-between py-0.5">
              <span className="font-semibold">{p.name}</span>
              <span className="text-sm text-mute">{p.role === 'karasakal' ? 'Karasakal' : 'Korsan'}</span>
            </div>
          ))}
          {v.phase === 'reveal' && v.settings.reveal === 'digital' && (
            <p className="mt-2 text-xs text-mute">Aklında tut: “Gördüm” dedikten sonra bir daha gösterilmeyecek.</p>
          )}
        </div>
      )}
      {v.inspections?.length ? (
        <div className="rounded-xl border border-line p-3">
          <div className="label mb-1.5">Sandık aramaların</div>
          {v.inspections.map((i) => (
            <div key={i.target} className="flex justify-between py-0.5">
              <span>{name(i.target)}</span>
              <span className={i.team === 'micolar' ? 'text-team-b' : 'text-bad'}>{i.team === 'micolar' ? 'Miço' : 'Korsan'}</span>
            </div>
          ))}
        </div>
      ) : null}
    </div>
  )
}

function eventText(e: GameEvent, name: NameFn): string {
  const card = e.card === 'liman' ? 'Liman' : 'Açık Deniz'
  switch (e.kind) {
    case 'nominate':
      return `Kaptan ${name(e.actor)}, ${name(e.target)} adlı oyuncuyu dümenciliğe aday gösterdi.`
    case 'vote':
      if (e.table) return e.passed ? `Masada kabul edildi: ${name(e.actor)} ve ${name(e.target)} göreve başladı.` : 'Masada reddedildi.'
      return e.passed ? `Kabul edildi (${e.yes ?? 0}–${e.no ?? 0}).` : `Reddedildi (${e.yes ?? 0}–${e.no ?? 0}).`
    case 'discard':
      return `Kaptan ${name(e.actor)} bir kartı gizlice eledi; kalan iki kart dümenciye geçti.`
    case 'enact':
      return `Dümenci ${name(e.actor)} ${card} rotası çizdi.`
    case 'dutchman':
      return `Uçan Hollandalı göründü; gemi sürüklendi: ${card}.`
    case 'power':
      if (e.power === 'durbun') return `${name(e.actor)} dürbünle ileriye baktı.`
      if (e.power === 'sandik') return `${name(e.actor)}, ${name(e.target)} adlı oyuncunun sandığını aradı.`
      if (e.power === 'pranga') return `${name(e.actor)}, ${name(e.target)} adlı oyuncuyu prangaya vurdu.`
      return `${name(e.target)} tahtaya yürütüldü.`
    case 'skip':
      return `${name(e.actor)} bağlı olmadığı için atlandı.`
    default:
      return ''
  }
}

// ---------- announcements (short pop-ups everyone sees) ----------

type Announcement = { key: number; kicker: string; title: ReactNode; body?: ReactNode; art?: string }

function announcementFor(v: View, e: GameEvent, key: number, name: NameFn): Announcement | null {
  switch (e.kind) {
    case 'vote': {
      const votes = v.lastVote?.votes ? Object.entries(v.lastVote.votes) : []
      return {
        key,
        kicker: e.table ? 'Masadaki oylama' : 'Oylama sonucu',
        title: e.passed ? 'Yo-ho! Kabul edildi' : 'Hayır! Reddedildi',
        body: (
          <div className="space-y-4">
            <p className="text-mute">
              {e.passed
                ? `${name(e.actor)} kaptan, ${name(e.target)} dümenci.`
                : v.storm > 0
                  ? `Fırtına ${v.storm}/3. Sıradaki kaptana geçiliyor.`
                  : 'Üçüncü red: Uçan Hollandalı göründü.'}
            </p>
            {votes.length > 0 && (
              <div className="grid grid-cols-2 gap-x-4 text-sm">
                {votes.map(([id, yes]) => (
                  <div key={id} className="flex justify-between border-b border-line/60 py-1.5">
                    <span className="truncate pr-2">{name(id)}</span>
                    <span className={yes ? 'text-good' : 'text-bad'}>{yes ? 'Yo-ho' : 'Hayır'}</span>
                  </div>
                ))}
              </div>
            )}
          </div>
        ),
      }
    }
    case 'enact':
    case 'dutchman':
      return {
        key,
        kicker: e.kind === 'dutchman' ? 'Uçan Hollandalı göründü' : `Dümenci ${name(e.actor)}`,
        art: e.kind === 'dutchman' ? promo('kb-dutchman') : undefined,
        title: e.card === 'liman' ? 'Rota: Liman' : 'Rota: Açık Deniz',
        body: (
          <div className="flex items-center gap-4">
            <RouteCard card={e.card!} />
            <p className="text-sm text-mute">
              {e.kind === 'dutchman' ? 'Üst üste üç red geldi; gemi destedeki ilk karta sürüklendi.' : 'Seyir defterine işlendi.'}
            </p>
          </div>
        ),
      }
    case 'power':
      if (e.power === 'tahta')
        return e.target === v.me.id
          ? { key, art: promo('kb-plank'), kicker: 'Tahtaya yürütme', title: 'Denize atıldın', body: <p className="text-mute">Artık oy veremez ve konuşamazsın. Rolünü kimseye söyleme.</p> }
          : { key, art: promo('kb-plank'), kicker: 'Tahtaya yürütme', title: `${name(e.target)} denize atıldı`, body: <p className="text-mute">Artık oy veremez ve konuşamaz.</p> }
      if (e.power === 'pranga')
        return e.target === v.me.id
          ? { key, kicker: 'Pranga', title: 'Prangadasın', body: <p className="text-mute">Sonraki turda oy veremez ve dümenci olamazsın.</p> }
          : { key, kicker: 'Pranga', title: `${name(e.target)} prangada`, body: <p className="text-mute">Sonraki turda oy veremez ve dümenci olamaz.</p> }
      if (e.power === 'sandik') return { key, kicker: 'Sandık araması', title: `${name(e.actor)}, ${name(e.target)} adlı oyuncunun sandığını aradı` }
      return null
  }
  return null
}

/** The newest important event this page hasn't shown yet. History from before
 *  the page was opened is never replayed (reload, reconnect). */
function useAnnouncement(v: View, name: NameFn) {
  const seen = useRef(v.eventNo)
  const [current, setCurrent] = useState<Announcement | null>(null)
  useEffect(() => {
    const events = v.events ?? []
    const first = v.eventNo - events.length + 1 // sequence number of events[0]
    let next: Announcement | null = null
    for (let i = events.length - 1; i >= 0 && first + i > seen.current; i--) {
      next = announcementFor(v, events[i], first + i, name)
      if (next) break
    }
    seen.current = v.eventNo
    if (next) setCurrent(next)
  }, [v.eventNo]) // eslint-disable-line react-hooks/exhaustive-deps
  useEffect(() => {
    if (!current) return
    const t = setTimeout(() => setCurrent(null), 8000)
    return () => clearTimeout(t)
  }, [current])
  return [current, () => setCurrent(null)] as const
}

// ---------- the board ----------

function Board({ room, game: v, act }: BoardProps<View>) {
  const name: NameFn = (id) => v.players.find((p) => p.id === id)?.name ?? '?'
  const online = (id: string) => room.members.find((m) => m.id === id)?.online ?? false
  const me = v.me.id
  const playing = v.myRole !== ''
  const isCaptain = playing && me === v.captain
  const isMod = room.hostId === room.me
  const [panel, setPanel] = useState<'role' | 'log' | 'nominate' | null>(null)
  const [announcement, closeAnnouncement] = useAnnouncement(v, name)
  const [modHidden, setModHidden] = useState<string | null>(null)
  const [announced, setAnnounced] = useState(0) // last round the moderator announced
  const [ritual, setRitual] = useState(0)
  const RITUAL = ritualSteps(v.karasakalKnows)
  const [confirm, setConfirm] = useState<string | null>(null)
  useEffect(() => preload(['kb-liman', 'kb-acikdeniz', 'kb-dutchman', 'kb-plank', `kb-${v.myRole || 'mico'}`]), [v.myRole])

  if (v.phase === 'over') return <Result v={v} />

  // Who the game waits for, when only that player can move it on.
  const awaiting = v.phase === 'helm' ? v.nominee : ['nominate', 'captain', 'power'].includes(v.phase) ? v.captain : ''
  const stalled = awaiting !== '' && !online(awaiting)

  // 1) Something I must do now: a sheet that cannot be dismissed.
  let action: ReactNode = null
  if (playing && v.me.alive) {
    if (v.phase === 'reveal' && !v.acked) {
      action = (
        <Sheet kicker="Gizli rolün" title="Ekranı kimse görmesin">
          <RoleBody v={v} name={name} />
          <Button className="mt-5" onClick={() => act({ type: 'ack' })}>
            Gördüm
          </Button>
        </Sheet>
      )
    } else if (v.phase === 'nominate' && isCaptain) {
      action = (
        <Sheet kicker={`Tur ${v.round} · kaptan sensin`} title="Dümenci adayını seç">
          <NomineePicker v={v} name={name} act={act} />
        </Sheet>
      )
    } else if (v.phase === 'vote' && !v.me.shackled && v.myVote === undefined) {
      action = (
        <Sheet kicker="Gizli oylama" title={`${name(v.captain)} kaptan, ${name(v.nominee)} dümenci olsun mu?`}>
          {v.danger && (
            <p className="mb-4 rounded-lg border border-bad/40 bg-bad/10 p-3 text-sm text-bad">
              3 Açık Deniz çizildi: aday Karasakal ise korsanlar kazanır.
            </p>
          )}
          <div className="grid grid-cols-2 gap-3">
            <Button big variant="good" onClick={() => act({ type: 'vote', yes: true })}>
              Yo-ho!
            </Button>
            <Button big variant="bad" onClick={() => act({ type: 'vote', yes: false })}>
              Hayır!
            </Button>
          </div>
        </Sheet>
      )
    } else if (v.phase === 'captain' && isCaptain && v.hand) {
      action = (
        <Sheet kicker="Kaptan · gizli" title="Bir kartı ele">
          <p className="mb-4 text-sm text-mute">Elediğin kartı yalnızca sen bilirsin. Kalan iki kart dümenciye gider. Masaya ne söyleyeceğin sana kalmış.</p>
          <div className="flex gap-2">
            {v.hand.map((c, i) => (
              <RouteCard key={i} card={c} size="lg" onClick={() => act({ type: 'discard', index: i })} />
            ))}
          </div>
        </Sheet>
      )
    } else if (v.phase === 'helm' && me === v.nominee && v.hand) {
      action = (
        <Sheet kicker="Dümenci" title="Rotayı çiz">
          <div className="flex gap-2">
            {v.hand.map((c, i) => (
              <RouteCard key={i} card={c} size="lg" onClick={() => act({ type: 'play', index: i })} />
            ))}
          </div>
        </Sheet>
      )
    } else if (v.phase === 'power' && isCaptain && v.power) {
      const p = POWER[v.power as Exclude<Power, ''>]
      const targets = v.players.filter((x) => x.alive && x.id !== me)
      action = (
        <Sheet kicker="Kaptanın gücü" title={p.name}>
          <p className="mb-4 text-sm text-mute">{p.desc}</p>
          {v.power === 'durbun' ? (
            <>
              <div className="mb-4 flex gap-2">
                {v.peek?.map((c, i) => (
                  <RouteCard key={i} card={c} />
                ))}
              </div>
              <p className="mb-5 rounded-xl border border-line p-3 text-sm">
                Bu kartlar sıradaki kaptana gidecek: <b>{name(v.nextCaptain)}</b>. Onun ekibi reddedilirse kartlar bir
                sonraki kaptana kayar. Masaya ne söyleyeceğin sana kalmış.
              </p>
              <Button onClick={() => act({ type: 'power' })}>Gördüm</Button>
            </>
          ) : confirm ? (
            <div className="space-y-1">
              <p className="mb-4 text-center text-lg">
                <b>{name(confirm)}</b> · emin misin?
              </p>
              <Button
                variant={v.power === 'tahta' ? 'bad' : 'primary'}
                onClick={() => {
                  act({ type: 'power', target: confirm })
                  setConfirm(null)
                }}
              >
                Evet
              </Button>
              <Button variant="quiet" onClick={() => setConfirm(null)}>
                Vazgeç
              </Button>
            </div>
          ) : (
            <PlayerGrid ids={targets.map((x) => x.id)} name={name} onPick={setConfirm} />
          )}
        </Sheet>
      )
    }
  }

  // 2) Moderator script: one step at a time; can be tucked away into a pill.
  let modStep: { key: string; label: string; sheet: ReactNode } | null = null
  if (isMod) {
    const hide = (key: string) => () => setModHidden(key)
    if (v.phase === 'reveal') {
      const key = 'reveal'
      modStep = {
        key,
        label: 'Rol dağıtımı',
        sheet:
          v.settings.reveal === 'table' ? (
            <Sheet kicker={`Moderatör · adım ${ritual + 1}/${RITUAL.length}`} title="Yüksek sesle oku" onClose={hide(key)}>
              <p className="font-display mb-6 text-2xl leading-snug">“{RITUAL[ritual]}”</p>
              {ritual < RITUAL.length - 1 ? (
                <Button onClick={() => setRitual(ritual + 1)}>Sonraki adım</Button>
              ) : (
                <Button onClick={() => act({ type: 'begin' })}>Yolculuğu başlat</Button>
              )}
              {ritual > 0 && (
                <Button variant="quiet" className="mt-1" onClick={() => setRitual(ritual - 1)}>
                  Geri
                </Button>
              )}
            </Sheet>
          ) : (
            <Sheet kicker="Moderatör" title="Herkes rolüne bakıyor" onClose={hide(key)}>
              <Progress value={v.ackCount} max={v.playerCount} label="rolünü gördü" />
              <Button className="mt-5" disabled={v.ackCount < v.playerCount} onClick={() => act({ type: 'begin' })}>
                Yolculuğu başlat
              </Button>
              {v.ackCount < v.playerCount && (
                <Button variant="quiet" className="mt-1" onClick={() => act({ type: 'begin' })}>
                  Beklemeden başlat
                </Button>
              )}
            </Sheet>
          ),
      }
    } else if (v.phase === 'nominate' && announced < v.round) {
      modStep = {
        key: `announce-${v.round}`,
        label: 'Kaptanı duyur',
        sheet: (
          <Sheet kicker={`Moderatör · tur ${v.round}`} title="Sıradaki kaptanı duyur" onClose={() => setAnnounced(v.round)}>
            <p className="font-display mb-2 text-4xl text-accent">{name(v.captain)}</p>
            <p className="mb-6 text-mute">“Bu turun kaptanı {name(v.captain)}. Dümencini seç.”</p>
            <Button onClick={() => setAnnounced(v.round)}>Duyurdum</Button>
          </Sheet>
        ),
      }
    } else if (v.phase === 'vote_ready') {
      const key = `ready-${v.round}-${v.nominee}`
      modStep = {
        key,
        label: 'Oylamayı başlat',
        sheet: (
          <Sheet kicker="Moderatör · aday belli" title={`${name(v.captain)} → ${name(v.nominee)}`} onClose={hide(key)}>
            <p className="mb-2">“Kaptan {name(v.captain)}, dümenci olarak {name(v.nominee)} adını verdi.”</p>
            <p className="mb-6 text-sm text-mute">
              Mürettebat itiraz edebilir, kaptan adayını değiştirebilir. Tartışma bitince başlat; aday o anda kilitlenir.
            </p>
            <Button onClick={() => act({ type: 'open_vote' })}>{v.settings.vote === 'table' ? 'Oylamaya geç' : 'Oylamayı başlat'}</Button>
          </Sheet>
        ),
      }
    } else if (v.phase === 'vote') {
      const key = `vote-${v.round}`
      const voters = v.players.filter((p) => p.alive && !p.shackled)
      const waiting = voters.filter((p) => !p.voted)
      modStep = {
        key,
        label: `Oylama · ${v.votesCast}/${voters.length}`,
        sheet: (
          <Sheet kicker="Moderatör · oylama açık" title={`${name(v.captain)} → ${name(v.nominee)}`} onClose={hide(key)}>
            <Progress value={v.votesCast} max={voters.length} label="oy verdi" />
            {waiting.length > 0 && <p className="mt-3 text-sm text-mute">Bekleniyor: {waiting.map((p) => p.name).join(', ')}</p>}
            <Button className="mt-5" disabled={v.votesCast === 0} onClick={() => act({ type: 'close_vote' })}>
              {waiting.length === 0 ? 'Sonucu açıkla' : 'Kapat ve açıkla'}
            </Button>
            {waiting.length > 0 && v.votesCast > 0 && <p className="mt-2 text-center text-xs text-mute">Oy vermeyenler çekimser sayılır.</p>}
          </Sheet>
        ),
      }
    } else if (v.phase === 'table_vote') {
      const key = `table-${v.round}`
      modStep = {
        key,
        label: 'Masadaki sonucu gir',
        sheet: (
          <Sheet kicker="Moderatör · masada oylama" title={`${name(v.captain)} → ${name(v.nominee)}`} onClose={hide(key)}>
            <p className="mb-5 text-mute">“Üç deyince herkes Yo-ho! ya da Hayır! desin.” Çoğunluk ne dedi?</p>
            <div className="grid grid-cols-2 gap-3">
              <Button big variant="good" onClick={() => act({ type: 'table_result', yes: true })}>
                Kabul
              </Button>
              <Button big variant="bad" onClick={() => act({ type: 'table_result', yes: false })}>
                Red
              </Button>
            </div>
          </Sheet>
        ),
      }
    } else if (stalled) {
      const key = `stall-${v.phase}-${v.round}`
      modStep = {
        key,
        label: 'Bağlantı sorunu',
        sheet: (
          <Sheet kicker="Moderatör" title={`${name(awaiting)} bağlı değil`} onClose={hide(key)}>
            <p className="mb-5 text-mute">Beklemek yerine bu adımı atlayabilirsin. Kart gerekiyorsa rastgele seçilir.</p>
            <Button onClick={() => act({ type: 'advance' })}>Adımı atla</Button>
          </Sheet>
        ),
      }
    }
  }

  // One sheet at a time: my action > opened panel > announcement > moderator step.
  let sheet: ReactNode = action
  if (!sheet && panel === 'role')
    sheet = (
      <Sheet kicker="Gizli rolün" title="Ekranı kimse görmesin" onClose={() => setPanel(null)}>
        <RoleBody v={v} name={name} />
      </Sheet>
    )
  if (!sheet && panel === 'log') sheet = <LogSheet v={v} name={name} online={online} hostId={room.hostId} onClose={() => setPanel(null)} />
  if (!sheet && panel === 'nominate' && v.phase === 'vote_ready' && isCaptain)
    sheet = (
      <Sheet kicker="Oylama başlayana kadar" title="Adayı değiştir" onClose={() => setPanel(null)}>
        <NomineePicker
          v={v}
          name={name}
          act={(d) => {
            act(d)
            setPanel(null)
          }}
        />
      </Sheet>
    )
  if (!sheet && announcement)
    sheet = (
      <Sheet kicker={announcement.kicker} title={announcement.title} art={announcement.art} onClose={closeAnnouncement}>
        {announcement.body}
        <Button variant="ghost" className="mt-5" onClick={closeAnnouncement}>
          Tamam
        </Button>
      </Sheet>
    )
  if (!sheet && modStep && modHidden !== modStep.key) sheet = modStep.sheet

  return (
    <div className="flex flex-1 flex-col gap-5">
      <Tracks v={v} />
      <Stage v={v} name={name} isCaptain={isCaptain} onChangeNominee={() => setPanel('nominate')} />
      {stalled && !isMod && playing && (
        <button className="-mt-3 text-center text-sm text-mute underline" onClick={() => act({ type: 'advance' })}>
          {name(awaiting)} bağlı değil · adımı atla
        </button>
      )}

      <div className="mt-auto space-y-2">
        {isMod && modStep && modHidden === modStep.key && (
          <button
            onClick={() => setModHidden(null)}
            className="flex w-full items-center justify-between rounded-xl border border-accent/50 bg-accent/10 px-4 py-3 text-left"
          >
            <span className="flex items-center gap-2 font-semibold text-accent">
              <Icon name="mic" size={18} /> {modStep.label}
            </span>
            <span className="text-sm text-mute">Aç</span>
          </button>
        )}
        <div className="grid grid-cols-2 gap-2">
          {playing ? (
            <Button variant="ghost" onClick={() => setPanel('role')}>
              <span className="flex items-center justify-center gap-2">
                <Icon name="user" size={18} /> Rolüm
              </span>
            </Button>
          ) : (
            <div className="flex items-center justify-center gap-2 rounded-xl border border-line/60 text-sm text-mute">
              <Icon name="mic" size={16} /> {isMod ? 'Moderatörsün' : 'İzleyicisin'}
            </div>
          )}
          <Button variant="ghost" onClick={() => setPanel('log')}>
            <span className="flex items-center justify-center gap-2">
              <Icon name="book" size={18} /> Seyir defteri
            </span>
          </Button>
        </div>
      </div>
      {sheet}
    </div>
  )
}

/** The calm centre of the screen: one sentence about what is happening. */
function Stage({ v, name, isCaptain, onChangeNominee }: { v: View; name: NameFn; isCaptain: boolean; onChangeNominee: () => void }) {
  let kicker = `Tur ${v.round}`
  let title: ReactNode = ''
  let sub: ReactNode = null
  switch (v.phase) {
    case 'reveal':
      kicker = 'Hazırlık'
      title = 'Roller dağıtılıyor'
      sub = v.settings.reveal === 'table' ? 'Moderatörü dinleyin.' : 'Rolüne bak ve “Gördüm” de.'
      break
    case 'nominate':
      title = (
        <>
          Kaptan <span className="text-accent">{name(v.captain)}</span>
        </>
      )
      sub = 'dümencisini seçiyor.'
      break
    case 'vote_ready':
      title = (
        <>
          {name(v.captain)} <span className="text-mute">→</span> <span className="text-accent">{name(v.nominee)}</span>
        </>
      )
      sub = isCaptain ? (
        <button className="underline underline-offset-4" onClick={onChangeNominee}>
          Oylama başlayana kadar adayını değiştirebilirsin
        </button>
      ) : (
        'Tartışın. Oylamayı moderatör başlatacak.'
      )
      break
    case 'vote':
      title = 'Oylama açık'
      sub =
        v.myVote !== undefined
          ? `Oyun: ${v.myVote ? 'Yo-ho!' : 'Hayır!'} · ${v.votesCast} kişi oy verdi`
          : `${name(v.captain)} → ${name(v.nominee)} · ${v.votesCast} kişi oy verdi`
      break
    case 'table_vote':
      title = 'Masada oylayın'
      sub = `${name(v.captain)} → ${name(v.nominee)} · Yo-ho! ya da Hayır!`
      break
    case 'captain':
      title = 'Kaptan kartlara bakıyor'
      sub = `${name(v.captain)} bir kartı eleyecek.`
      break
    case 'helm':
      title = (
        <>
          Dümenci <span className="text-accent">{name(v.nominee)}</span>
        </>
      )
      sub = (
        <span>rotayı çiziyor.</span>
      )
      break
    case 'power':
      title = v.power ? POWER[v.power as Exclude<Power, ''>].name : ''
      sub = `Kaptan ${name(v.captain)} gücünü kullanıyor.`
      break
  }
  return (
    <div className="flex flex-1 flex-col items-center justify-center py-8 text-center">
      <div className="label mb-3">{kicker}</div>
      <div className="font-display text-[2rem] leading-tight">{title}</div>
      {sub && <div className="mt-2 text-mute">{sub}</div>}
      {v.danger && (
        <div className="mt-6 inline-flex items-center gap-2 rounded-full border border-bad/40 px-3 py-1 text-xs text-bad">
          <Icon name="skull" size={14} /> Karasakal dümenci seçilirse korsanlar kazanır
        </div>
      )}
    </div>
  )
}

function NomineePicker({ v, name, act }: { v: View; name: NameFn; act: Act }) {
  const many = v.players.filter((p) => p.alive).length > 5
  return (
    <>
      {v.danger && (
        <p className="mb-4 rounded-lg border border-bad/40 bg-bad/10 p-3 text-sm text-bad">Karasakal’ı seçersen ve kabul edilirse korsanlar kazanır.</p>
      )}
      <PlayerGrid
        ids={v.eligible ?? []}
        name={name}
        selected={v.phase === 'vote_ready' ? v.nominee : undefined}
        onPick={(id) => act({ type: 'nominate', target: id })}
      />
      <p className="mt-4 text-xs text-mute">Son dümenci{many ? ' ve son kaptan' : ''} bu tur seçilemez.</p>
    </>
  )
}

function PlayerGrid({ ids, name, onPick, selected }: { ids: string[]; name: NameFn; onPick: (id: string) => void; selected?: string }) {
  return (
    <div className="grid grid-cols-2 gap-2">
      {ids.map((id) => (
        <button
          key={id}
          onClick={() => onPick(id)}
          className={`truncate rounded-xl border px-3 py-3.5 text-left font-semibold transition active:scale-[.98] ${
            id === selected ? 'border-accent bg-accent/10 text-accent' : 'border-line hover:bg-panel-2'
          }`}
        >
          {name(id)}
        </button>
      ))}
    </div>
  )
}

function Progress({ value, max, label }: { value: number; max: number; label: string }) {
  return (
    <div>
      <div className="mb-2 flex items-baseline justify-between">
        <span className="font-display text-3xl">
          {value}
          <span className="text-mute">/{max}</span>
        </span>
        <span className="text-sm text-mute">{label}</span>
      </div>
      <div className="h-1.5 overflow-hidden rounded-full bg-line">
        <div className="h-full rounded-full bg-accent transition-all" style={{ width: `${max ? (value / max) * 100 : 0}%` }} />
      </div>
    </div>
  )
}

function LogSheet({ v, name, online, hostId, onClose }: { v: View; name: NameFn; online: (id: string) => boolean; hostId: string; onClose: () => void }) {
  const events = [...(v.events ?? [])].reverse()
  return (
    <Sheet kicker={`Tur ${v.round}`} title="Seyir defteri" onClose={onClose}>
      <div className="label mb-2">Mürettebat</div>
      <ul className="mb-5 divide-y divide-line/60 rounded-xl border border-line">
        {v.players.map((p) => (
          <li key={p.id} className="flex items-center gap-2 px-3 py-2.5">
            <span className={`h-1.5 w-1.5 shrink-0 rounded-full ${online(p.id) ? 'bg-good' : 'bg-line'}`} />
            <span className={`flex-1 truncate ${p.alive ? '' : 'text-mute line-through'}`}>{p.name}</span>
            {p.id === hostId && <Icon name="mic" size={15} className="text-mute" />}
            {p.shackled && <Icon name="chain" size={15} className="text-accent" />}
            {p.id === v.captain && <span className="rounded bg-accent/15 px-1.5 text-xs font-semibold text-accent">Kaptan</span>}
            {p.id === v.prevHelm && p.id !== v.captain && <span className="text-xs text-mute">son dümenci</span>}
          </li>
        ))}
      </ul>
      <div className="label mb-2">Olaylar</div>
      {events.length === 0 ? (
        <p className="text-sm text-mute">Henüz bir şey olmadı.</p>
      ) : (
        <ol className="space-y-2 text-sm">
          {events.map((e, i) => (
            <li key={i} className={i === 0 ? 'text-ink' : 'text-mute'}>
              {eventText(e, name)}
            </li>
          ))}
        </ol>
      )}
    </Sheet>
  )
}

function Result({ v }: { v: View }) {
  const crew = v.winner === 'micolar'
  const sides: [string, Player[]][] = [
    ['Miçolar', v.players.filter((p) => p.role === 'mico')],
    ['Korsanlar', v.players.filter((p) => p.role !== 'mico')],
  ]
  return (
    <div className="space-y-6">
      <div className="text-center">
        <div className="relative -mx-5 mb-4 aspect-[16/9] overflow-hidden">
          <img
            src={promo(RESULT_ART[v.winReason ?? ''] ?? 'kb-hero', false)}
            alt=""
            className={`h-full w-full object-cover ${v.winReason === 'karasakal_helm' ? 'object-[center_20%]' : ''}`}
          />
          <div className="absolute inset-0 bg-gradient-to-t from-bg via-bg/20 to-transparent" />
        </div>
        <div className={`font-display text-4xl ${crew ? 'text-team-b' : 'text-bad'}`}>{crew ? 'Miçolar kazandı' : 'Korsanlar kazandı'}</div>
        <p className="mt-2 text-mute">{WIN[v.winReason ?? '']}</p>
      </div>
      <Tracks v={v} />
      <div className="grid grid-cols-2 gap-3">
        {sides.map(([title, list]) => (
          <div key={title} className="rounded-xl border border-line p-3">
            <div className={`label mb-2 ${title === 'Miçolar' ? '!text-team-b' : '!text-bad'}`}>{title}</div>
            {list.map((p) => (
              <div key={p.id} className="flex justify-between gap-2 py-0.5 text-sm">
                <span className={`truncate ${p.alive ? '' : 'text-mute line-through'}`}>{p.name}</span>
                {p.role === 'karasakal' && <span className="text-bad">Karasakal</span>}
              </div>
            ))}
          </div>
        ))}
      </div>
    </div>
  )
}

// ---------- lobby settings ----------

// Seating order around the real table; the captaincy rotates along it.
function SeatOrder({ s, set, disabled, members, hostId }: { s: Settings; set: (p: Partial<Settings>) => void; disabled: boolean; members: { id: string; name: string }[]; hostId: string }) {
  const seated = members.filter((m) => s.moderatorPlays || m.id !== hostId)
  const saved = (s.seatOrder ?? []).filter((id) => seated.some((m) => m.id === id))
  const order = [...saved, ...seated.map((m) => m.id).filter((id) => !saved.includes(id))]
  const nameOf = (id: string) => seated.find((m) => m.id === id)?.name ?? '?'
  const move = (i: number, d: -1 | 1) => {
    const next = [...order]
    ;[next[i], next[i + d]] = [next[i + d], next[i]]
    set({ seatOrder: next })
  }
  if (order.length < 2) return null
  return (
    <div>
      <div className="mb-1 font-semibold">Oturma sırası</div>
      <p className="mb-2 text-sm text-mute">Masadaki sıraya göre dizin; kaptanlık bu sırayla döner. İlk kaptan rastgele seçilir.</p>
      <ol className="overflow-hidden rounded-xl border border-line">
        {order.map((id, i) => (
          <li key={id} className="flex items-center gap-3 border-line px-3 py-2 not-first:border-t">
            <span className="font-display w-5 text-accent">{i + 1}</span>
            <span className="flex-1 truncate">{nameOf(id)}</span>
            {!disabled && (
              <span className="flex gap-1">
                <button aria-label="Yukarı" disabled={i === 0} onClick={() => move(i, -1)} className="h-8 w-8 rounded-lg border border-line text-mute disabled:opacity-30">↑</button>
                <button aria-label="Aşağı" disabled={i === order.length - 1} onClick={() => move(i, 1)} className="h-8 w-8 rounded-lg border border-line text-mute disabled:opacity-30">↓</button>
              </span>
            )}
          </li>
        ))}
      </ol>
    </div>
  )
}

function BlackFlagSettings({ settings, onChange, disabled, members, hostId }: SettingsProps) {
  const s: Settings = { vote: 'digital', reveal: 'digital', moderatorPlays: true, ...(settings as Partial<Settings>) }
  const set = (p: Partial<Settings>) => onChange({ ...s, ...p })
  return (
    <div className="space-y-5">
      <div>
        <div className="mb-2 font-semibold">Oylama</div>
        <Segmented
          value={s.vote}
          disabled={disabled}
          onChange={(vote) => set({ vote })}
          options={[
            { id: 'digital', label: 'Telefondan' },
            { id: 'table', label: 'Masada' },
          ]}
        />
        <p className="mt-1.5 text-sm text-mute">{VOTE_COPY[s.vote]}</p>
      </div>
      <div>
        <div className="mb-2 font-semibold">Korsanların tanışması</div>
        <Segmented
          value={s.reveal}
          disabled={disabled}
          onChange={(reveal) => set({ reveal })}
          options={[
            { id: 'digital', label: 'Ekranda' },
            { id: 'table', label: 'Gözler kapalı' },
          ]}
        />
        <p className="mt-1.5 text-sm text-mute">{REVEAL_COPY[s.reveal]}</p>
      </div>
      <div className="flex items-center justify-between gap-4">
        <div>
          <div className="font-semibold">Moderatör de oynuyor</div>
          <p className="text-sm text-mute">Kapalıysa oda sahibi rol almaz, sadece yönetir.</p>
        </div>
        <Toggle checked={s.moderatorPlays} disabled={disabled} onChange={(moderatorPlays) => set({ moderatorPlays })} />
      </div>
      <SeatOrder s={s} set={set} disabled={disabled} members={members} hostId={hostId} />
    </div>
  )
}

export const blackFlag: GameUI = {
  id: 'kara-bayrak',
  art: 'kb-hero',
  Board,
  Settings: BlackFlagSettings,
  guide: [
    {
      title: 'Gizli roller',
      art: ['kb-mico', 'kb-korsan', 'kb-karasakal'],
      captions: ['Miço', 'Korsan', 'Karasakal'],
      text: 'Herkes telefonundan gizli bir rol alır: Miço, Korsan ya da Karasakal. Korsanlar birbirini ve Karasakal’ı tanır. 5–6 kişilik oyunda Karasakal da korsanlarını tanır; 7 ve üstünde kimseyi tanımaz. Miçolar kimin kim olduğunu bilmez, tartışarak bulmaya çalışır.',
    },
    {
      title: 'Kaptan dümencisini seçer',
      art: 'kb-table',
      text: 'Kaptanlık masadaki oturma sırasıyla döner; sırayı oda sahibi lobide ayarlar. Kaptan bir dümenci aday gösterir. Masa tartışır, itiraz eder; kaptan fikrini değiştirebilir. Moderatör oylamayı başlatınca aday kilitlenir. Bir önceki kaptan ve dümenci bu tur dümenci olamaz.',
    },
    {
      title: 'Yo-ho! ya da Hayır!',
      text: 'Herkes oy verir: telefondan gizlice ya da masada yüz yüze. Çoğunluk “Yo-ho!” derse kaptan ve dümenci göreve başlar. Reddedilirse fırtına bir artar ve kaptanlık sıradakine geçer.',
    },
    {
      title: 'Rotayı çizmek',
      art: ['kb-liman', 'kb-acikdeniz'],
      captions: ['Liman', 'Açık Deniz'],
      text: 'Kaptan destenin üstünden 3 rota kartı çeker ve birini gizlice eler. Kalan 2 kart dümenciye gider; dümenci birini oynar. Elenen kartı kimse görmez: kaptan da dümenci de masaya istediğini söyleyebilir. Liman gemiyi Hazine Adası’na yaklaştırır, Açık Deniz korsanların işine yarar. Kim yalan söylüyor?',
    },
    {
      title: 'Fırtına ve Uçan Hollandalı',
      art: 'kb-dutchman',
      text: 'Üst üste 3 oylama reddedilirse ufukta Uçan Hollandalı görünür: destenin üstteki kartı kendiliğinden oynanır ve güç vermez. Uzun süre anlaşamayan mürettebat gemiyi kadere bırakır.',
    },
    {
      title: 'Kaptanın güçleri',
      art: 'kb-plank',
      text: 'Bazı Açık Deniz kartları oynandığında kaptan bir güç kullanır. Hangi kartta hangi güç geldiği oyuncu sayısına göre değişir ve izde simgesiyle görünür.',
      icons: [
        { icon: 'eye', label: 'Dürbün', text: 'Destenin üstündeki 3 karta gizlice bakar; bu kartlar sıradaki kaptana gidecek.' },
        { icon: 'chest', label: 'Sandık araması', text: 'Bir oyuncunun Miço mu Korsan mı olduğunu öğrenir. Masaya doğruyu da söyleyebilir, yalanı da.' },
        { icon: 'chain', label: 'Pranga', text: 'Seçilen oyuncu sonraki turda oy veremez ve dümenci olamaz.' },
        { icon: 'skull', label: 'Tahtaya yürüt', text: 'Bir oyuncu oyundan çıkar. Karasakal ise Miçolar hemen kazanır.' },
      ],
    },
    {
      title: 'Kim kazanır?',
      art: 'kb-hero',
      text: 'Miçolar 5 Liman’la Hazine Adası’na ulaşırsa ya da Karasakal’ı tahtaya yürütürse kazanır. Korsanlar 6 Açık Deniz’le ya da 3 Açık Deniz’den sonra Karasakal dümenci seçilirse kazanır: gemi lanetlenir ve korsan gemisine dönüşür.',
    },
    {
      title: 'Oyuncu sayısına göre',
      text: 'Oyun 5–10 oyuncuyla oynanır; sadece yöneten moderatör bu sayıya dahil değildir. Her oyunda bir Karasakal vardır. Kalabalık masada korsan sayısı artar ama Karasakal adamlarını tanımaz. Güçler de masaya göre değişir: hangi Açık Deniz kartında hangi gücün geldiği izde görünür.',
      tables: [
        {
          title: 'Roller',
          head: ['Oyuncu', 'Miço', 'Korsan', 'Karasakal korsanları tanır mı?'],
          rows: [
            ['5', '3', '1', 'Evet'],
            ['6', '4', '1', 'Evet'],
            ['7', '4', '2', 'Hayır'],
            ['8', '5', '2', 'Hayır'],
            ['9', '5', '3', 'Hayır'],
            ['10', '6', '3', 'Hayır'],
          ],
        },
        {
          title: 'Açık Deniz kartlarıyla gelen güçler',
          head: ['Oyuncu', '1.', '2.', '3.', '4.', '5.'],
          rows: [
            ['5–6', '–', 'Dürbün', 'Pranga', 'Tahta', 'Tahta'],
            ['7–8', '–', 'Sandık', 'Pranga', 'Tahta', 'Tahta'],
            ['9–10', 'Sandık', 'Dürbün', 'Pranga', 'Tahta', 'Tahta'],
          ],
        },
      ],
    },
  ],
  rules: [
    'Herkes gizli bir rol alır: Miço, Korsan ya da Karasakal. Korsanlar birbirini ve Karasakal’ı tanır; Karasakal korsanlarını yalnızca 5–6 kişilik oyunda tanır.',
    'Oyunu oda sahibi moderatör olarak yönetir; isterse kendisi de oynar.',
    'Kaptanlık oturma sırasıyla döner; kaptan bir dümenci aday gösterir (bir önceki kaptan ve dümenci olamaz). Masa tartışır; moderatör oylamayı başlatınca aday kilitlenir.',
    'Oylama kabul edilirse kaptan 3 rota kartından birini gizlice eler, dümenci kalan 2 karttan birini oynar: Liman ya da Açık Deniz.',
    'Üst üste 3 red gelirse Uçan Hollandalı görünür ve destenin üstteki kartı kendiliğinden oynanır.',
    'Bazı Açık Deniz kartları kaptana güç verir: Dürbün, Sandık araması, Pranga, Tahtaya yürüt.',
    'Miçolar 5 Liman’la ya da Karasakal’ı tahtaya yürüterek kazanır. Korsanlar 6 Açık Deniz’le ya da 3 Açık Deniz’den sonra Karasakal dümenci seçilirse kazanır.',
  ],
}
