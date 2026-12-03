import type { ReactNode } from 'react'
import { useStore } from '../store'

export function cn(...c: (string | false | null | undefined)[]) {
  return c.filter(Boolean).join(' ')
}

export function Logo({ size = 32, withText = true, light = false }: { size?: number; withText?: boolean; light?: boolean }) {
  return (
    <div className="flex items-center gap-2.5">
      <svg width={size} height={size} viewBox="0 0 64 64" aria-hidden>
        <defs>
          <linearGradient id="qg" x1="0" y1="0" x2="1" y2="1">
            <stop offset="0" stopColor="#6366f1" />
            <stop offset="1" stopColor="#14b8a6" />
          </linearGradient>
        </defs>
        <path d="M32 4 8 13v17c0 15 10 26 24 30 14-4 24-15 24-30V13L32 4z" fill="url(#qg)" />
        <path d="m22 32 7 7 13-14" stroke="#fff" strokeWidth="5" fill="none" strokeLinecap="round" strokeLinejoin="round" />
      </svg>
      {withText && (
        <span className={cn('text-lg font-extrabold tracking-tight', light ? 'text-white' : 'text-slate-900')}>
          Qalqon<span className="text-brand-500">.</span>
        </span>
      )}
    </div>
  )
}

export function Card({ children, className, ...rest }: { children: ReactNode; className?: string } & React.HTMLAttributes<HTMLDivElement>) {
  return (
    <div className={cn('rounded-2xl border border-slate-200/80 bg-white shadow-[0_1px_2px_rgba(15,23,42,.04)]', className)} {...rest}>
      {children}
    </div>
  )
}

export function Toggle({ on, onChange, label, size = 'md' }: { on: boolean; onChange: () => void; label?: string; size?: 'sm' | 'md' }) {
  const w = size === 'sm' ? 'h-5 w-9' : 'h-6 w-11'
  const k = size === 'sm' ? 'h-4 w-4' : 'h-5 w-5'
  const tx = size === 'sm' ? 'translate-x-4' : 'translate-x-5'
  return (
    <button
      type="button"
      role="switch"
      aria-checked={on}
      aria-label={label}
      onClick={onChange}
      className={cn('relative inline-flex shrink-0 items-center rounded-full p-0.5 transition-colors', w, on ? 'bg-brand-500' : 'bg-slate-300')}
    >
      <span className={cn('rounded-full bg-white shadow transition-transform', k, on ? tx : 'translate-x-0')} />
    </button>
  )
}

const badgeTones = {
  slate: 'bg-slate-100 text-slate-600',
  green: 'bg-emerald-50 text-emerald-700 ring-1 ring-emerald-200',
  red: 'bg-rose-50 text-rose-700 ring-1 ring-rose-200',
  amber: 'bg-amber-50 text-amber-700 ring-1 ring-amber-200',
  brand: 'bg-brand-50 text-brand-700 ring-1 ring-brand-200',
  teal: 'bg-teal-50 text-teal-700 ring-1 ring-teal-200',
}
export function Badge({ children, tone = 'slate', className }: { children: ReactNode; tone?: keyof typeof badgeTones; className?: string }) {
  return <span className={cn('inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-[11px] font-semibold', badgeTones[tone], className)}>{children}</span>
}

export function Progress({ value, max, className, tone }: { value: number; max: number; className?: string; tone?: string }) {
  const pct = Math.min(100, Math.round((value / Math.max(1, max)) * 100))
  const color = tone ?? (pct >= 100 ? 'bg-rose-500' : pct >= 80 ? 'bg-amber-500' : 'bg-brand-500')
  return (
    <div className={cn('h-2 w-full overflow-hidden rounded-full bg-slate-100', className)}>
      <div className={cn('h-full rounded-full transition-all', color)} style={{ width: `${pct}%` }} />
    </div>
  )
}

export function Ring({ value, max, size = 120, stroke = 12, children, color = '#6366f1' }: { value: number; max: number; size?: number; stroke?: number; children?: ReactNode; color?: string }) {
  const r = (size - stroke) / 2
  const c = 2 * Math.PI * r
  const pct = Math.min(1, value / Math.max(1, max))
  const over = value > max
  return (
    <div className="relative grid place-items-center" style={{ width: size, height: size }}>
      <svg width={size} height={size} className="-rotate-90">
        <circle cx={size / 2} cy={size / 2} r={r} stroke="#eef2ff" strokeWidth={stroke} fill="none" />
        <circle
          cx={size / 2}
          cy={size / 2}
          r={r}
          stroke={over ? '#f43f5e' : color}
          strokeWidth={stroke}
          fill="none"
          strokeLinecap="round"
          strokeDasharray={c}
          strokeDashoffset={c * (1 - pct)}
          style={{ transition: 'stroke-dashoffset .6s ease' }}
        />
      </svg>
      <div className="absolute inset-0 grid place-items-center text-center">{children}</div>
    </div>
  )
}

export function Avatar({ emoji, gradient, size = 40 }: { emoji: string; gradient: string; size?: number }) {
  return (
    <div className={cn('grid shrink-0 place-items-center rounded-full bg-gradient-to-br text-white shadow-sm', gradient)} style={{ width: size, height: size, fontSize: size * 0.5 }}>
      {emoji}
    </div>
  )
}

export function Segmented<T extends string>({ value, options, onChange, className }: { value: T; options: { value: T; label: ReactNode }[]; onChange: (v: T) => void; className?: string }) {
  return (
    <div className={cn('inline-flex rounded-xl bg-slate-100 p-1', className)}>
      {options.map((o) => (
        <button
          key={o.value}
          onClick={() => onChange(o.value)}
          className={cn('rounded-lg px-3 py-1.5 text-xs font-semibold transition', value === o.value ? 'bg-white text-slate-900 shadow-sm' : 'text-slate-500 hover:text-slate-700')}
        >
          {o.label}
        </button>
      ))}
    </div>
  )
}

export function Bars({ data, max, height = 140, highlightLast = true }: { data: { label: string; a: number; b?: number }[]; max: number; height?: number; highlightLast?: boolean }) {
  return (
    <div className="flex items-end gap-2">
      {data.map((d, i) => {
        const last = highlightLast && i === data.length - 1
        return (
          <div key={d.label} className="flex flex-1 flex-col items-center gap-1.5">
            <div className="flex w-full items-end justify-center" style={{ height: height - 22 }}>
              <div className={cn('flex w-full max-w-[28px] flex-col justify-end overflow-hidden rounded-lg', last ? 'bg-brand-500' : 'bg-brand-200')} style={{ height: ((height - 22) * d.a) / max }} title={`${d.a} daq`}>
                {d.b !== undefined && <div className="w-full bg-teal-400" style={{ height: `${(d.b / Math.max(1, d.a)) * 100}%` }} />}
              </div>
            </div>
            <span className={cn('text-[11px] font-medium', last ? 'text-slate-900' : 'text-slate-400')}>{d.label}</span>
          </div>
        )
      })}
    </div>
  )
}

export function Toast() {
  const { toast } = useStore()
  if (!toast) return null
  return (
    <div className="pointer-events-none fixed inset-x-0 bottom-6 z-[100] flex justify-center px-4">
      <div className="animate-fade-up rounded-xl bg-slate-900 px-4 py-2.5 text-sm font-medium text-white shadow-xl">{toast}</div>
    </div>
  )
}

export function SectionTitle({ title, subtitle, action }: { title: string; subtitle?: string; action?: ReactNode }) {
  return (
    <div className="mb-5 flex flex-wrap items-end justify-between gap-3">
      <div>
        <h1 className="text-2xl font-bold tracking-tight text-slate-900">{title}</h1>
        {subtitle && <p className="mt-1 text-sm text-slate-500">{subtitle}</p>}
      </div>
      {action}
    </div>
  )
}
