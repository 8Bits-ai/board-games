// Illustrated "how to play": numbered steps, each with a picture and a short
// paragraph. Used in the room menu and the lobby.
import type { GuideStep } from '../games/registry'
import { promo } from '../lib/promo'
import { Icon } from './icons'

export function Guide({ steps }: { steps: GuideStep[] }) {
  return (
    <ol className="space-y-7">
      {steps.map((s, i) => (
        <li key={s.title}>
          <div className="mb-2 flex items-baseline gap-3">
            <span className="font-display text-xl text-accent">{i + 1}</span>
            <h3 className="font-display text-xl leading-tight">{s.title}</h3>
          </div>
          {typeof s.art === 'string' && (
            <img src={promo(s.art)} alt="" loading="lazy" className="mb-3 aspect-[16/9] w-full rounded-xl border border-line object-cover" />
          )}
          {Array.isArray(s.art) && (
            <div className="mb-3 flex gap-2">
              {s.art.map((a, k) => (
                <figure key={a} className="min-w-0 flex-1">
                  <img src={promo(a)} alt="" loading="lazy" className="w-full rounded-xl border border-line object-cover" />
                  {s.captions?.[k] && <figcaption className="mt-1 text-center text-xs text-mute">{s.captions[k]}</figcaption>}
                </figure>
              ))}
            </div>
          )}
          <p className="text-sm leading-relaxed text-ink/85">{s.text}</p>
          {s.tables?.map((tb) => (
            <div key={tb.title ?? tb.head.join()} className="mt-3 overflow-hidden rounded-xl border border-line">
              {tb.title && <div className="label border-b border-line px-3 py-2">{tb.title}</div>}
              <table className="w-full text-left text-sm">
                <thead>
                  <tr className="text-mute">
                    {tb.head.map((h) => (
                      <th key={h} className="px-2 py-2 font-normal">{h}</th>
                    ))}
                  </tr>
                </thead>
                <tbody>
                  {tb.rows.map((r) => (
                    <tr key={r.join()} className="border-t border-line">
                      {r.map((c, k) => (
                        <td key={k} className={`px-2 py-2 ${k === 0 ? 'font-semibold' : ''}`}>{c}</td>
                      ))}
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          ))}
          {s.icons && (
            <ul className="mt-3 space-y-2">
              {s.icons.map((it) => (
                <li key={it.label} className="flex gap-3 rounded-xl border border-line p-3">
                  <Icon name={it.icon} size={20} className="mt-0.5 shrink-0 text-accent" />
                  <div>
                    <div className="text-sm font-semibold">{it.label}</div>
                    <div className="text-sm text-mute">{it.text}</div>
                  </div>
                </li>
              ))}
            </ul>
          )}
        </li>
      ))}
    </ol>
  )
}
