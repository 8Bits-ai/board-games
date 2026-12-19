import { useEffect, type ButtonHTMLAttributes, type ReactNode } from 'react'
import { createPortal } from 'react-dom'
import { useStore } from '../store'
import { Icon } from './icons'

export const APP_NAME = 'Oyun Gecesi' // working title, rename here

type Variant = 'primary' | 'ghost' | 'quiet' | 'good' | 'bad' | 'team-a' | 'team-b'

const variants: Record<Variant, string> = {
  primary: 'bg-accent text-bg hover:brightness-105',
  ghost: 'border border-line text-ink hover:bg-panel-2',
  quiet: 'text-mute hover:text-ink',
  good: 'bg-good text-bg',
  bad: 'bg-bad text-white',
  'team-a': 'bg-team-a text-bg',
  'team-b': 'bg-team-b text-bg',
}

export function Button({
  variant = 'primary',
  big,
  className = '',
  ...rest
}: ButtonHTMLAttributes<HTMLButtonElement> & { variant?: Variant; big?: boolean }) {
  return (
    <button
      {...rest}
      className={`w-full rounded-xl font-semibold transition active:scale-[.98] ${big ? 'py-4 text-xl' : 'py-3 text-base'} ${variants[variant]} ${className}`}
    />
  )
}

export function Screen({ children, title, right }: { children: ReactNode; title?: ReactNode; right?: ReactNode }) {
  return (
    <div className="mx-auto flex min-h-full max-w-md flex-col px-5 pt-[max(1rem,env(safe-area-inset-top))] pb-[max(1.25rem,env(safe-area-inset-bottom))]">
      {(title || right) && (
        <header className="mb-5 flex min-h-11 items-center justify-between gap-3">
          <h1 className="font-display truncate text-2xl">{title}</h1>
          {right}
        </header>
      )}
      {children}
    </div>
  )
}

export function Card({ children, className = '' }: { children: ReactNode; className?: string }) {
  return <div className={`rounded-2xl border border-line bg-panel p-4 ${className}`}>{children}</div>
}

export function Input(props: React.InputHTMLAttributes<HTMLInputElement>) {
  return (
    <input
      {...props}
      className={`w-full rounded-xl border border-line bg-panel-2 px-4 py-3 text-lg text-ink outline-none placeholder:text-mute focus:border-accent ${props.className ?? ''}`}
    />
  )
}

/** Round icon button for headers and tool bars. */
export function IconButton({ label, children, className = '', ...rest }: ButtonHTMLAttributes<HTMLButtonElement> & { label: string }) {
  return (
    <button
      aria-label={label}
      title={label}
      {...rest}
      className={`flex h-10 min-w-10 items-center justify-center gap-1.5 rounded-full border border-line px-3 text-sm text-ink transition hover:bg-panel-2 ${className}`}
    >
      {children}
    </button>
  )
}

/**
 * Bottom sheet on phones, centred dialog on wider screens. Without onClose it
 * cannot be dismissed (used for "it's your turn" prompts).
 */
export function Sheet({
  open = true,
  onClose,
  title,
  kicker,
  art,
  top,
  children,
}: {
  open?: boolean
  onClose?: () => void
  title?: ReactNode
  kicker?: ReactNode
  /** Full-bleed illustration at the top of the sheet. */
  art?: string
  /** Stack above game prompts (room menu and its dialogs). */
  top?: boolean
  children: ReactNode
}) {
  useEffect(() => {
    if (!open || !onClose) return
    const esc = (e: KeyboardEvent) => e.key === 'Escape' && onClose()
    addEventListener('keydown', esc)
    return () => removeEventListener('keydown', esc)
  }, [open, onClose])
  if (!open) return null
  return createPortal(
    <div className={`fixed inset-0 flex items-end justify-center sm:items-center ${top ? 'z-[56]' : 'z-50'}`}>
      <div className="absolute inset-0 animate-fade bg-black/65" onClick={onClose} />
      <div
        role="dialog"
        aria-modal
        className="relative max-h-[88vh] w-full max-w-md animate-rise overflow-y-auto rounded-t-2xl border border-line bg-panel px-5 pt-5 pb-[max(1.25rem,env(safe-area-inset-bottom))] shadow-2xl sm:rounded-2xl"
      >
        {art ? (
          <div className="relative -mx-5 -mt-5 mb-4 aspect-[16/8] overflow-hidden sm:rounded-t-2xl">
            <img src={art} alt="" className="h-full w-full object-cover" />
            <div className="absolute inset-0 bg-gradient-to-t from-panel via-panel/10 to-transparent" />
          </div>
        ) : (
          <div className="mx-auto -mt-2 mb-3 h-1 w-10 rounded-full bg-line sm:hidden" />
        )}
        {onClose && (
          <button
            aria-label="Kapat"
            onClick={onClose}
            className={`absolute top-3 right-3 z-10 rounded-full p-2 hover:text-ink ${art ? 'bg-black/40 text-ink' : 'text-mute'}`}
          >
            <Icon name="close" size={18} />
          </button>
        )}
        {kicker && <div className="label mb-1">{kicker}</div>}
        {title && <h2 className="font-display mb-4 pr-8 text-2xl leading-tight">{title}</h2>}
        {children}
      </div>
    </div>,
    document.body,
  )
}

/** Segmented control for 2–3 options. */
export function Segmented<T extends string>({
  value,
  options,
  onChange,
  disabled,
}: {
  value: T
  options: { id: T; label: string }[]
  onChange: (v: T) => void
  disabled?: boolean
}) {
  return (
    <div className="flex rounded-xl border border-line bg-panel-2 p-1">
      {options.map((o) => (
        <button
          key={o.id}
          disabled={disabled && o.id !== value}
          onClick={() => !disabled && onChange(o.id)}
          className={`flex-1 rounded-lg px-2 py-2 text-sm font-semibold transition ${o.id === value ? 'bg-ink text-bg' : 'text-mute'} disabled:opacity-40`}
        >
          {o.label}
        </button>
      ))}
    </div>
  )
}

export function Toggle({ checked, onChange, disabled }: { checked: boolean; onChange: (v: boolean) => void; disabled?: boolean }) {
  return (
    <button
      role="switch"
      aria-checked={checked}
      disabled={disabled}
      onClick={() => onChange(!checked)}
      className={`relative h-7 w-12 shrink-0 rounded-full transition ${checked ? 'bg-accent' : 'bg-line'}`}
    >
      <span className={`absolute top-1 h-5 w-5 rounded-full bg-ink transition-all ${checked ? 'left-6' : 'left-1'}`} />
    </button>
  )
}

export function Toast() {
  const error = useStore((s) => s.error)
  if (!error) return null
  const info = error.code === 'COPIED' || error.code === 'CODE'
  return (
    <div className="pointer-events-none fixed inset-x-0 bottom-6 z-[60] flex justify-center px-4">
      <div className={`animate-rise rounded-xl px-4 py-3 text-sm font-semibold shadow-lg ${info ? 'bg-ink text-bg' : 'bg-bad text-white'}`}>
        {error.message}
      </div>
    </div>
  )
}

export function ConnBadge() {
  const conn = useStore((s) => s.conn)
  if (conn === 'open') return null
  return (
    <div className="fixed inset-x-0 top-0 z-40 bg-accent py-1 text-center text-xs font-semibold text-bg">
      {conn === 'connecting' ? 'Bağlanıyor…' : 'Bağlantı koptu, yeniden bağlanılıyor…'}
    </div>
  )
}

export function Spinner() {
  return (
    <div className="flex h-full items-center justify-center">
      <div className="h-8 w-8 animate-spin rounded-full border-2 border-line border-t-accent" />
    </div>
  )
}
