import { useState } from 'react'
import { BellOff, Clock, Eye, MapPin, MessageSquareWarning, PackagePlus, ShieldAlert, Timer, X } from 'lucide-react'
import { Avatar, Badge, Card, Segmented, SectionTitle, cn } from '../components/ui'
import type { Alert } from '../data'
import { useStore } from '../store'
import type { SectionProps } from './types'

const kindIcon: Record<Alert['kind'], typeof Clock> = {
  tamper: ShieldAlert,
  content: Eye,
  location: MapPin,
  limit: Timer,
  contact: MessageSquareWarning,
  install: PackagePlus,
}

export default function AlertsSection(_: SectionProps) {
  const { s, dismissAlert, answerRequest } = useStore()
  const [f, setF] = useState<'all' | 'critical' | 'warning' | 'info'>('all')
  const list = s.alerts.filter((a) => f === 'all' || a.level === f)
  const childOf = (id: string) => s.childrenList.find((c) => c.id === id)!

  return (
    <div className="mx-auto max-w-4xl">
      <SectionTitle
        title="Ogohlantirishlar"
        subtitle="Faqat muhim narsalar — shovqinsiz. Har bir turini alohida sozlash mumkin"
        action={
          <Segmented
            value={f}
            onChange={setF}
            options={[
              { value: 'all', label: 'Hammasi' },
              { value: 'critical', label: '🔴 Jiddiy' },
              { value: 'warning', label: '🟠 Diqqat' },
              { value: 'info', label: '🔵 Ma\'lumot' },
            ]}
          />
        }
      />

      {s.requests.length > 0 && (
        <div className="mb-6">
          <h3 className="mb-2 text-sm font-bold uppercase tracking-wider text-slate-400">So'rovlar</h3>
          <div className="space-y-2">
            {s.requests.map((r) => {
              const c = childOf(r.childId)
              return (
                <Card key={r.id} className="flex flex-wrap items-center gap-4 p-4">
                  <Avatar emoji={c.avatar} gradient={c.color} />
                  <div className="min-w-0 flex-1">
                    <div className="text-sm font-semibold text-slate-900">
                      {c.name}: {r.app} uchun +{r.minutes} daqiqa
                    </div>
                    <div className="text-sm text-slate-500">"{r.reason}" · {r.time}</div>
                  </div>
                  <button onClick={() => answerRequest(r.id, true)} className="rounded-lg bg-brand-600 px-4 py-2 text-sm font-semibold text-white">
                    Ruxsat
                  </button>
                  <button onClick={() => answerRequest(r.id, false)} className="rounded-lg border border-slate-200 px-4 py-2 text-sm font-semibold text-slate-600">
                    Rad
                  </button>
                </Card>
              )
            })}
          </div>
        </div>
      )}

      <h3 className="mb-2 text-sm font-bold uppercase tracking-wider text-slate-400">Hodisalar</h3>
      {list.length === 0 && (
        <Card className="grid place-items-center p-10 text-center text-slate-400">
          <BellOff className="mb-2" /> Yangi ogohlantirish yo'q
        </Card>
      )}
      <div className="space-y-2">
        {list.map((a) => {
          const c = childOf(a.childId)
          const Icon = kindIcon[a.kind]
          return (
            <Card key={a.id} className={cn('flex gap-4 p-4', a.level === 'critical' && 'ring-1 ring-rose-200')}>
              <div className={cn('grid h-11 w-11 shrink-0 place-items-center rounded-xl', a.level === 'critical' ? 'bg-rose-100 text-rose-600' : a.level === 'warning' ? 'bg-amber-100 text-amber-600' : 'bg-sky-100 text-sky-600')}>
                <Icon size={20} />
              </div>
              <div className="min-w-0 flex-1">
                <div className="flex flex-wrap items-center gap-2">
                  <span className="font-semibold text-slate-900">{a.title}</span>
                  <Badge>
                    {c.avatar} {c.name}
                  </Badge>
                  <span className="text-xs text-slate-400">{a.time}</span>
                </div>
                <p className="mt-1 text-sm text-slate-600">{a.detail}</p>
                {a.kind === 'install' && (
                  <div className="mt-2 flex gap-2">
                    <button onClick={() => dismissAlert(a.id)} className="rounded-lg bg-brand-600 px-3 py-1.5 text-xs font-semibold text-white">
                      Ruxsat berish
                    </button>
                    <button onClick={() => dismissAlert(a.id)} className="rounded-lg border border-slate-200 px-3 py-1.5 text-xs font-semibold text-slate-600">
                      Rad etish
                    </button>
                  </div>
                )}
              </div>
              <button onClick={() => dismissAlert(a.id)} className="self-start text-slate-300 hover:text-slate-600" aria-label="Yopish">
                <X size={18} />
              </button>
            </Card>
          )
        })}
      </div>
    </div>
  )
}
