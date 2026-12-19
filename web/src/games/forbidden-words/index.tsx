import { useEffect, useRef, useState } from 'react'
import type { BoardProps, GameUI, SettingsProps } from '../registry'
import type { Member } from '../../lib/types'
import { Button, Input } from '../../components/ui'
import { useStore } from '../../store'

type Mode = 'personal' | 'teams' | 'single'
type Player = { id: string; name: string }
type LogEntry = { word: string; result: 'correct' | 'pass' | 'foul' }
type View = {
  phase: 'ready' | 'active' | 'finished'
  mode: Mode
  teams: [Player[], Player[]]
  scores: [number, number]
  turn: number
  totalTurns: number
  currentTeam: 0 | 1
  narrator: Player
  narratorPhone: string
  myTeam: -1 | 0 | 1
  // narrator/guesser/watcher: per player or per team phone; table: one phone for everyone
  role: 'narrator' | 'guesser' | 'watcher' | 'table' | 'spectator'
  card?: { word: string; forbidden: string[] }
  endsAt?: string
  passesLeft: number
  turnPoints: number
  log: LogEntry[] | null
  last?: { team: number; narrator: string; points: number; log: LogEntry[] | null }
  winner?: number
}

const TEAM = ['A', 'B']
const teamText = ['text-team-a', 'text-team-b']
const teamBg = ['bg-team-a', 'bg-team-b']

function useCountdown(endsAt?: string) {
  const offset = useStore((s) => s.clockOffset)
  const [now, setNow] = useState(() => Date.now() + offset)
  useEffect(() => {
    if (!endsAt) return
    const id = setInterval(() => setNow(Date.now() + offset), 200)
    return () => clearInterval(id)
  }, [endsAt, offset])
  if (!endsAt) return 0
  return Math.max(0, Math.ceil((new Date(endsAt).getTime() - now) / 1000))
}

function buzz(ms: number | number[]) {
  try {
    navigator.vibrate?.(ms)
  } catch {
    /* unsupported */
  }
}

function Scoreboard({ v }: { v: View }) {
  return (
    <div className="mb-4 grid grid-cols-[1fr_auto_1fr] items-center gap-2 rounded-2xl border border-line bg-panel p-4">
      {[0, 1].map((t) => (
        <div key={t} className={`text-center ${t === 1 ? 'order-3' : ''}`}>
          <div className={`text-sm font-bold ${teamText[t]}`}>
            Takım {TEAM[t]} {v.myTeam === t && '(sen)'}
          </div>
          <div className="font-display text-4xl tabular-nums">{v.scores[t]}</div>
        </div>
      ))}
      <div className="order-2 text-center text-xs text-mute">
        Tur
        <div className="text-lg font-bold text-ink">
          {v.turn}/{v.totalTurns}
        </div>
      </div>
    </div>
  )
}

function Teams({ v }: { v: View }) {
  return (
    <div className="grid grid-cols-2 gap-3">
      {[0, 1].map((t) => (
        <div key={t} className="rounded-2xl bg-panel p-3">
          <div className={`mb-1 text-sm font-bold ${teamText[t]}`}>Takım {TEAM[t]}</div>
          {v.teams[t].map((p) => (
            <div key={p.id} className="truncate text-sm">
              {p.id === v.narrator.id && v.currentTeam === t ? '● ' : ''}
              {p.name}
            </div>
          ))}
        </div>
      ))}
    </div>
  )
}

function TurnLog({ log }: { log: LogEntry[] | null }) {
  if (!log?.length) return null
  const icon = { correct: '+', pass: '→', foul: '−' }
  return (
    <div className="flex flex-wrap gap-2">
      {log.map((l, i) => (
        <span key={i} className="rounded-full bg-panel-2 px-3 py-1 text-sm">
          {icon[l.result]} {l.word}
        </span>
      ))}
    </div>
  )
}

function WordCard({ card }: { card: NonNullable<View['card']> }) {
  return (
    <div className="rounded-2xl bg-ink p-6 text-center text-bg shadow-xl">
      <div className="mb-4 font-display text-4xl break-words">{card.word}</div>
      <div className="space-y-1.5 border-t-2 border-dashed border-bg/20 pt-4">
        {card.forbidden.map((f) => (
          <div key={f} className="text-xl font-bold text-bad">
            {f}
          </div>
        ))}
      </div>
    </div>
  )
}

function readyHint(v: View): string {
  const n = v.narrator.name
  if (v.role === 'table') return `Telefonu ${n} alsın. Takım ${TEAM[1 - v.currentTeam]}'den biri omzundan baksın (faul için).`
  if (v.role === 'narrator' && v.mode === 'teams') return `Bu telefonu ${n} alsın, takım arkadaşları ekranı görmesin.`
  if (v.role === 'watcher' && v.mode === 'teams') return `Bu telefonda kartı göreceksiniz. Yasaklı kelime söylenirse FAUL'e basın.`
  return `${n} başlatınca süre işlemeye başlar.`
}

function Board({ room, game: v, act }: BoardProps<View>) {
  const left = useCountdown(v.phase === 'active' ? v.endsAt : undefined)
  const prevFouls = useRef(0)
  const fouls = v.log?.filter((l) => l.result === 'foul').length ?? 0
  useEffect(() => {
    if (fouls > prevFouls.current) buzz([80, 60, 80])
    prevFouls.current = fouls
  }, [fouls])

  const t = v.currentTeam
  const narrates = v.role === 'narrator' || v.role === 'table'
  const canFoul = v.role === 'watcher' || v.role === 'table'

  if (v.phase === 'finished') {
    return (
      <div className="space-y-4">
        <Scoreboard v={v} />
        <div className="rounded-2xl border border-line bg-panel p-6 text-center">
          <div className="font-display mt-2 text-3xl">
            {v.winner === -1 ? 'Berabere!' : <span className={teamText[v.winner!]}>Takım {TEAM[v.winner!]} kazandı!</span>}
          </div>
        </div>
        <Teams v={v} />
      </div>
    )
  }

  if (v.phase === 'ready') {
    const phoneOnline = room.members.find((m) => m.id === v.narratorPhone)?.online ?? false
    const isHost = room.hostId === room.me
    // Server rule: the narrator's phone, the host, or anyone when that phone is offline.
    const canSkip = !narrates && (isHost || !phoneOnline)
    return (
      <div className="space-y-4">
        <Scoreboard v={v} />
        <div className="rounded-2xl border border-line bg-panel p-6 text-center">
          <div className="text-mute">Sıradaki anlatıcı</div>
          <div className={`font-display text-3xl ${teamText[t]}`}>{v.narrator.name}</div>
          <div className="mt-1 text-sm text-mute">Takım {TEAM[t]} tahmin edecek</div>
          {phoneOnline || narrates ? (
            <p className="mt-4 text-mute">{readyHint(v)}</p>
          ) : (
            <p className="mt-4 font-semibold text-accent">{v.narrator.name} için telefon şu an bağlı değil.</p>
          )}
          {narrates && (
            <>
              <Button big className="mt-5" variant={t === 0 ? 'team-a' : 'team-b'} onClick={() => act({ type: 'start' })}>
                Hazırım, başlat!
              </Button>
              <button className="mt-3 text-sm text-mute underline" onClick={() => act({ type: 'skip' })}>
                {v.mode === 'personal' ? 'Bu tur anlatmak istemiyorum' : 'Takımdan başkası anlatsın'}
              </button>
            </>
          )}
          {canSkip && (
            <Button variant="ghost" className="mt-4" onClick={() => act({ type: 'skip' })}>
              Anlatıcıyı atla ⏭️
            </Button>
          )}
        </div>
        {v.last && (
          <div className="space-y-2 rounded-2xl border border-line bg-panel p-4">
            <div className="text-sm text-mute">
              Önceki tur: Takım {TEAM[v.last.team]} → <b className="text-ink">{v.last.points} puan</b>
            </div>
            <TurnLog log={v.last.log} />
          </div>
        )}
        <Teams v={v} />
      </div>
    )
  }

  // active
  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between rounded-2xl border border-line bg-panel p-4">
        <div>
          <div className={`text-sm font-bold ${teamText[t]}`}>Takım {TEAM[t]} anlatıyor</div>
          <div className="text-sm text-mute">
            {v.narrator.name} · <span className="text-good">+{v.turnPoints}</span>
          </div>
        </div>
        <div
          className={`flex h-16 w-16 items-center justify-center rounded-full text-2xl font-semibold tabular-nums text-bg ${left <= 10 ? 'bg-bad text-white' : teamBg[t]}`}
        >
          {left}
        </div>
      </div>

      {v.card && <WordCard card={v.card} />}

      {v.role === 'guesser' && (
        <div className="rounded-2xl border border-line bg-panel p-8 text-center">
          <div className="font-display text-3xl">Tahmin et!</div>
          <div className="mt-1 text-mute">{v.narrator.name} anlatıyor, yüksek sesle tahmin edin.</div>
          <div className="font-display mt-4 text-4xl text-good">+{v.turnPoints}</div>
        </div>
      )}

      {narrates && (
        <div className="grid grid-cols-2 gap-3">
          <Button big variant="good" className="col-span-2" onClick={() => act({ type: 'correct' })}>
            Doğru
          </Button>
          <Button variant="ghost" disabled={v.passesLeft <= 0} onClick={() => act({ type: 'pass' })}>
            Pas ({v.passesLeft})
          </Button>
          {v.role === 'narrator' ? (
            <Button variant="bad" onClick={() => act({ type: 'foul' })}>
              Yasaklıyı söyledim
            </Button>
          ) : (
            <Button variant="bad" onClick={() => act({ type: 'foul' })}>
              Faul (−1)
            </Button>
          )}
        </div>
      )}

      {canFoul && v.role !== 'table' && (
        <Button big variant="bad" onClick={() => act({ type: 'foul' })}>
          FAUL
        </Button>
      )}

      <TurnLog log={v.log} />
    </div>
  )
}

// ---------- lobby settings ----------

const MODES: { id: Mode; icon: string; title: string; desc: string }[] = [
  { id: 'personal', icon: '3+', title: 'Herkes kendi telefonuyla', desc: 'Herkes odaya katılır, takımlar rastgele kurulur. En az 4 kişi.' },
  { id: 'teams', icon: '2', title: 'Takım başına bir telefon', desc: 'İki telefon yeter: anlatan takımınki anlatıcıda, diğeri rakipte (faul için).' },
  { id: 'single', icon: '1', title: 'Tek telefon', desc: 'Telefon anlatıcıdan anlatıcıya dolaşır, rakipten biri omuzdan bakar.' },
]

function NumberField({ label, value, min, max, step = 1, onChange, disabled, suffix }: {
  label: string; value: number; min: number; max: number; step?: number; onChange: (n: number) => void; disabled: boolean; suffix?: string
}) {
  return (
    <div className="flex items-center justify-between py-2">
      <span>{label}</span>
      <div className="flex items-center gap-2">
        <button disabled={disabled || value <= min} onClick={() => onChange(value - step)} className="h-9 w-9 rounded-full bg-panel-2 text-xl font-bold">−</button>
        <span className="w-16 text-center font-bold tabular-nums">{value}{suffix}</span>
        <button disabled={disabled || value >= max} onClick={() => onChange(value + step)} className="h-9 w-9 rounded-full bg-panel-2 text-xl font-bold">+</button>
      </div>
    </div>
  )
}

function RosterEditor({ team, names, onChange, disabled }: { team: number; names: string[]; onChange: (n: string[]) => void; disabled: boolean }) {
  const [draft, setDraft] = useState('')
  const add = () => {
    const n = draft.trim().replace(/\s+/g, ' ')
    if (!n || names.some((x) => x.toLocaleLowerCase('tr') === n.toLocaleLowerCase('tr')) || names.length >= 10) return
    onChange([...names, n])
    setDraft('')
  }
  return (
    <div className="rounded-2xl bg-panel-2 p-3">
      <div className={`mb-2 text-sm font-bold ${teamText[team]}`}>
        Takım {TEAM[team]} <span className="font-normal text-mute">({names.length} kişi, en az 2)</span>
      </div>
      <div className="mb-2 flex flex-wrap gap-2">
        {names.map((n) => (
          <span key={n} className="flex items-center gap-1 rounded-full bg-panel px-3 py-1 text-sm">
            {n}
            {!disabled && (
              <button aria-label={`${n} sil`} className="ml-1 text-mute" onClick={() => onChange(names.filter((x) => x !== n))}>
                ×
              </button>
            )}
          </span>
        ))}
        {names.length === 0 && <span className="text-sm text-mute">Henüz kimse yok</span>}
      </div>
      {!disabled && (
        <form
          className="flex gap-2"
          onSubmit={(e) => {
            e.preventDefault()
            add()
          }}
        >
          <Input value={draft} maxLength={24} onChange={(e) => setDraft(e.target.value)} placeholder="İsim ekle" className="!py-2.5 !text-base" />
          <Button className="!w-auto px-5 !py-2.5" variant={team === 0 ? 'team-a' : 'team-b'} disabled={!draft.trim()}>
            Ekle
          </Button>
        </form>
      )}
    </div>
  )
}

function DevicePicker({ devices, members, hostId, onChange, disabled }: {
  devices: [string, string]; members: Member[]; hostId: string; onChange: (d: [string, string]) => void; disabled: boolean
}) {
  // Mirrors the server fallback: host holds A, the next member holds B.
  const valid = (id: string) => members.some((m) => m.id === id)
  const resolved: [string, string] =
    valid(devices[0]) && valid(devices[1]) && devices[0] !== devices[1]
      ? devices
      : [hostId, members.find((m) => m.id !== hostId)?.id ?? '']
  if (members.length < 2) {
    return (
      <p className="rounded-2xl bg-panel-2 p-3 text-sm text-accent">
        İkinci telefon da bu oda koduyla katılmalı. O telefonda birinin hesabıyla giriş yapması yeterli.
      </p>
    )
  }
  return (
    <div className="space-y-2">
      {[0, 1].map((t) => (
        <label key={t} className="flex items-center justify-between gap-3 rounded-2xl bg-panel-2 p-3">
          <span className={`text-sm font-bold ${teamText[t]}`}>Takım {TEAM[t]} telefonu</span>
          <select
            disabled={disabled}
            value={resolved[t]}
            onChange={(e) => {
              const next: [string, string] = [...resolved]
              next[t] = e.target.value
              if (next[0] === next[1]) next[1 - t] = resolved[t] // swap instead of duplicating
              onChange(next)
            }}
            className="rounded-xl border border-line bg-panel px-3 py-2 text-ink"
          >
            {members.map((m) => (
              <option key={m.id} value={m.id}>
                {m.name}
              </option>
            ))}
          </select>
        </label>
      ))}
    </div>
  )
}

function Settings({ settings, onChange, disabled, members, hostId }: SettingsProps) {
  const s = {
    turnSeconds: 60,
    rounds: 3,
    passLimit: 3,
    mode: 'personal' as Mode,
    rosters: [[], []] as [string[], string[]],
    teamDevices: ['', ''] as [string, string],
    ...settings,
  }
  const set = (p: Partial<typeof s>) => onChange({ ...s, ...p })
  const modes = disabled ? MODES.filter((m) => m.id === s.mode) : MODES

  return (
    <div className="space-y-4">
      <div className="space-y-2">
        {modes.map((m) => (
          <button
            key={m.id}
            onClick={() => !disabled && set({ mode: m.id })}
            className={`w-full rounded-xl border p-3 text-left transition ${s.mode === m.id ? 'border-accent bg-accent/5' : 'border-line'}`}
          >
            <div className="flex items-center gap-2 font-semibold">
              <span className="flex h-6 min-w-6 items-center justify-center rounded-md bg-panel-2 px-1 text-xs text-mute">{m.icon}</span> {m.title}
            </div>
            <div className="mt-0.5 text-sm text-mute">{m.desc}</div>
          </button>
        ))}
      </div>

      {s.mode === 'teams' && (
        <DevicePicker devices={s.teamDevices} members={members} hostId={hostId} disabled={disabled} onChange={(d) => set({ teamDevices: d })} />
      )}

      {s.mode !== 'personal' && (
        <div className="space-y-2">
          {[0, 1].map((t) => (
            <RosterEditor
              key={t}
              team={t}
              names={s.rosters[t] ?? []}
              disabled={disabled}
              onChange={(names) => {
                const r: [string[], string[]] = [s.rosters[0] ?? [], s.rosters[1] ?? []]
                r[t] = names
                set({ rosters: r })
              }}
            />
          ))}
        </div>
      )}

      <div className="divide-y divide-line">
        <NumberField label="Tur süresi" suffix="sn" value={s.turnSeconds} min={30} max={180} step={15} disabled={disabled} onChange={(n) => set({ turnSeconds: n })} />
        <NumberField label="Raund sayısı" value={s.rounds} min={1} max={10} disabled={disabled} onChange={(n) => set({ rounds: n })} />
        <NumberField label="Pas hakkı" value={s.passLimit} min={0} max={10} disabled={disabled} onChange={(n) => set({ passLimit: n })} />
      </div>
    </div>
  )
}

export const forbiddenWords: GameUI = {
  id: 'yasakli-kelime',
  art: 'yk-hero',
  Board,
  Settings,
  guide: [
    {
      title: 'İki takım, bir anlatıcı',
      art: 'yk-hero',
      text: 'İki takım olun. Sırası gelen anlatıcı kartı görür ve kelimeyi, kartta yazan yasaklı kelimeleri kullanmadan takımına anlatır. Süre başlatınca işler.',
    },
    {
      title: 'Takım tahmin eder',
      text: 'Takım arkadaşları kartı görmez, yüksek sesle tahmin eder. Bilinince anlatıcı “Doğru”ya basar ve takım 1 puan alır. Zor gelirse pas geçilebilir; pas hakkı sınırlıdır.',
    },
    {
      title: 'Rakip izler',
      text: 'Rakip takım da kartı görür. Anlatıcı yasaklı kelimelerden birini söylerse ya da el kol hareketiyle kelimeyi gösterirse “Faul”e basar: 1 puan düşer.',
    },
    {
      title: 'Kaç telefon?',
      text: 'Herkes kendi telefonuyla oynayabilir, takım başına bir telefon yeter ya da tek telefon elden ele dolaşır. Ayarlardan seçin. Her raundda iki takım birer kez anlatır; en çok puan alan kazanır.',
    },
  ],
  rules: [
    'İki takım olun. Anlatıcı kartı görür ve kelimeyi yasaklı kelimeleri kullanmadan takımına anlatır.',
    'Takım arkadaşları kartı görmez, yüksek sesle tahmin eder. Bilinince anlatıcı "Doğru"ya basar (+1).',
    'Rakip takım da kartı görür; yasaklı kelime söylenirse FAUL’e basar (−1).',
    'Her raundda iki takım birer kez anlatır. En çok puan alan kazanır.',
    'Telefon sayısı size kalmış: herkes kendi telefonuyla, takım başına bir telefon ya da tek telefon elden ele.',
  ],
}
