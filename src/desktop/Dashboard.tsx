import { AlertTriangle, BatteryMedium, Check, Clock, Lock, MapPin, Pause, Play, Plus, ShieldCheck, Sparkles, X } from 'lucide-react'
import { Badge, Bars, Card, Progress, Ring, cn } from '../components/ui'
import { fmt, hourly, weekUsage } from '../data'
import { useStore } from '../store'
import type { SectionProps } from './types'
import { DeviceIcon } from './shared'

export default function Dashboard({ child, go }: SectionProps) {
  const { s, togglePause, addBonus, answerRequest, notify } = useStore()
  const apps = [...(s.apps[child.id] ?? [])].sort((a, b) => b.usedMin - a.usedMin).slice(0, 5)
  const left = Math.max(0, child.dailyLimitMin - child.usedTodayMin)
  const paused = !!s.paused[child.id]
  const reqs = s.requests.filter((r) => r.childId === child.id)
  const childAlerts = s.alerts.filter((a) => a.childId === child.id).slice(0, 3)
  const allProtected = child.devices.every((d) => d.protection === 'full')

  return (
    <div className="mx-auto max-w-7xl">
      <div className="mb-6 flex flex-wrap items-center justify-between gap-4">
        <div>
          <p className="text-sm text-slate-500">Payshanba, 3-dekabr</p>
          <h1 className="text-2xl font-bold tracking-tight text-slate-900">
            Assalomu alaykum, Dilnoza 👋 <span className="text-slate-400">· {child.name}ning kuni</span>
          </h1>
        </div>
        <div className="flex flex-wrap gap-2">
          <button
            onClick={() => togglePause(child.id)}
            className={cn('flex items-center gap-2 rounded-xl px-4 py-2.5 text-sm font-semibold shadow-sm transition', paused ? 'bg-emerald-500 text-white hover:bg-emerald-600' : 'bg-slate-900 text-white hover:bg-slate-800')}
          >
            {paused ? <Play size={16} /> : <Pause size={16} />}
            {paused ? 'Pauzani olish' : 'Hozir pauza'}
          </button>
          <button onClick={() => addBonus(child.id, 15)} className="flex items-center gap-2 rounded-xl border border-slate-200 bg-white px-4 py-2.5 text-sm font-semibold text-slate-700 hover:bg-slate-50">
            <Plus size={16} /> 15 daq bonus
          </button>
          <button onClick={() => notify(`🔒 ${child.name}ning barcha qurilmalari qulflandi`)} className="flex items-center gap-2 rounded-xl border border-slate-200 bg-white px-4 py-2.5 text-sm font-semibold text-slate-700 hover:bg-slate-50">
            <Lock size={16} /> Qulflash
          </button>
        </div>
      </div>

      {paused && (
        <div className="mb-5 flex items-center gap-3 rounded-2xl border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-800">
          <Pause size={18} /> <b>{child.name}</b> ning barcha qurilmalari pauzada. Faqat qo'ng'iroqlar, xaritalar va SOS ishlaydi.
        </div>
      )}

      <div className="grid gap-5 lg:grid-cols-3">
        {/* Bugungi vaqt */}
        <Card className="p-6 lg:col-span-1">
          <div className="flex items-center justify-between">
            <h3 className="font-semibold text-slate-900">Bugungi ekran vaqti</h3>
            <Badge tone={left === 0 ? 'red' : 'brand'}>{left === 0 ? 'Limit tugadi' : `${fmt(left)} qoldi`}</Badge>
          </div>
          <div className="mt-5 flex items-center gap-6">
            <Ring value={child.usedTodayMin} max={child.dailyLimitMin} size={140} stroke={14}>
              <div>
                <div className="text-xl font-extrabold leading-tight text-slate-900">{fmt(child.usedTodayMin)}</div>
                <div className="text-xs text-slate-400">/ {fmt(child.dailyLimitMin)}</div>
              </div>
            </Ring>
            <div className="flex-1 space-y-3 text-sm">
              <Legend color="bg-brand-500" label="O'yinlar" value="1 s 10 daq" />
              <Legend color="bg-pink-500" label="Ijtimoiy/Video" value="50 daq" />
              <Legend color="bg-teal-400" label="Ta'lim" value="21 daq" />
              <div className="rounded-xl bg-teal-50 px-3 py-2 text-xs text-teal-800">
                🎯 Ta'lim ilovalari limitga <b>kirmaydi</b>
              </div>
            </div>
          </div>
          <div className="mt-6">
            <div className="mb-2 flex justify-between text-xs text-slate-400">
              <span>00:00</span>
              <span>Faollik soatlar bo'yicha</span>
              <span>23:59</span>
            </div>
            <div className="flex h-12 items-end gap-[3px]">
              {hourly.map((h, i) => (
                <div key={i} className={cn('flex-1 rounded-sm', h ? (i >= 21 || i < 7 ? 'bg-rose-400' : 'bg-brand-400') : 'bg-slate-100')} style={{ height: `${Math.max(8, (h / 25) * 100)}%` }} />
              ))}
            </div>
          </div>
        </Card>

        {/* So'rovlar + ogohlantirishlar */}
        <Card className="flex flex-col p-6 lg:col-span-2">
          <div className="flex items-center justify-between">
            <h3 className="font-semibold text-slate-900">Javob kutayotganlar</h3>
            <button onClick={() => go('alerts')} className="text-sm font-semibold text-brand-600 hover:underline">
              Hammasi →
            </button>
          </div>
          <div className="mt-4 grid flex-1 gap-3 md:grid-cols-2">
            {reqs.length === 0 && (
              <div className="grid place-items-center rounded-xl border border-dashed border-slate-200 p-6 text-center text-sm text-slate-400">
                <div>
                  <Check className="mx-auto mb-2 text-emerald-500" /> {child.name}dan yangi so'rov yo'q
                </div>
              </div>
            )}
            {reqs.map((r) => (
              <div key={r.id} className="rounded-xl border border-brand-200 bg-brand-50/60 p-4">
                <div className="flex items-center gap-2 text-xs font-semibold text-brand-700">
                  <Clock size={14} /> Qo'shimcha vaqt so'rovi · {r.time}
                </div>
                <div className="mt-2 text-sm font-semibold text-slate-900">
                  {r.app} uchun +{r.minutes} daqiqa
                </div>
                <p className="mt-1 text-sm text-slate-600">"{r.reason}"</p>
                <div className="mt-3 flex gap-2">
                  <button onClick={() => answerRequest(r.id, true)} className="flex-1 rounded-lg bg-brand-600 py-2 text-sm font-semibold text-white hover:bg-brand-700">
                    Ruxsat berish
                  </button>
                  <button onClick={() => answerRequest(r.id, false)} className="flex-1 rounded-lg border border-slate-200 bg-white py-2 text-sm font-semibold text-slate-600 hover:bg-slate-50">
                    Rad etish
                  </button>
                </div>
              </div>
            ))}
            {childAlerts.map((a) => (
              <div key={a.id} className={cn('rounded-xl border p-4', a.level === 'critical' ? 'border-rose-200 bg-rose-50/60' : a.level === 'warning' ? 'border-amber-200 bg-amber-50/60' : 'border-slate-200 bg-slate-50')}>
                <div className={cn('flex items-center gap-2 text-xs font-semibold', a.level === 'critical' ? 'text-rose-700' : a.level === 'warning' ? 'text-amber-700' : 'text-slate-500')}>
                  <AlertTriangle size={14} /> {a.time}
                </div>
                <div className="mt-2 text-sm font-semibold text-slate-900">{a.title}</div>
                <p className="mt-1 line-clamp-2 text-sm text-slate-600">{a.detail}</p>
              </div>
            ))}
          </div>
        </Card>

        {/* Top ilovalar */}
        <Card className="p-6">
          <div className="flex items-center justify-between">
            <h3 className="font-semibold text-slate-900">Eng ko'p ishlatilgan</h3>
            <button onClick={() => go('apps')} className="text-sm font-semibold text-brand-600 hover:underline">
              Boshqarish
            </button>
          </div>
          <div className="mt-4 space-y-4">
            {apps.map((a) => (
              <div key={a.id} className="flex items-center gap-3">
                <div className="grid h-10 w-10 place-items-center rounded-xl bg-slate-100 text-xl">{a.icon}</div>
                <div className="min-w-0 flex-1">
                  <div className="flex items-center justify-between text-sm">
                    <span className="truncate font-semibold text-slate-800">{a.name}</span>
                    <span className="text-slate-500">
                      {a.blocked ? <Badge tone="red">Bloklangan</Badge> : `${fmt(a.usedMin)}${a.limitMin ? ' / ' + fmt(a.limitMin) : ''}`}
                    </span>
                  </div>
                  <Progress className="mt-1.5" value={a.usedMin} max={a.limitMin ?? 240} tone={a.limitMin ? undefined : 'bg-slate-300'} />
                </div>
              </div>
            ))}
          </div>
        </Card>

        {/* Haftalik */}
        <Card className="p-6">
          <div className="flex items-center justify-between">
            <h3 className="font-semibold text-slate-900">Shu hafta</h3>
            <div className="flex gap-3 text-[11px] text-slate-500">
              <span className="flex items-center gap-1">
                <i className="h-2 w-2 rounded-full bg-brand-400" />
                Jami
              </span>
              <span className="flex items-center gap-1">
                <i className="h-2 w-2 rounded-full bg-teal-400" />
                Ta'lim
              </span>
            </div>
          </div>
          <div className="mt-2 text-3xl font-extrabold text-slate-900">
            2 s 50 daq <span className="text-sm font-semibold text-emerald-600">↓ 12%</span>
          </div>
          <div className="text-xs text-slate-400">kunlik o'rtacha · o'tgan haftaga nisbatan</div>
          <div className="mt-5">
            <Bars data={weekUsage.map((d) => ({ label: d.day, a: d.min, b: d.edu }))} max={260} height={130} />
          </div>
        </Card>

        {/* Qurilmalar va AI */}
        <div className="space-y-5">
          <Card className="p-6">
            <div className="flex items-center justify-between">
              <h3 className="font-semibold text-slate-900">Qurilmalar</h3>
              {allProtected ? (
                <Badge tone="green">
                  <ShieldCheck size={12} /> To'liq himoyada
                </Badge>
              ) : (
                <Badge tone="amber">Diqqat talab</Badge>
              )}
            </div>
            <div className="mt-4 space-y-3">
              {child.devices.map((d) => (
                <div key={d.id} className="flex items-center gap-3">
                  <div className="grid h-10 w-10 place-items-center rounded-xl bg-slate-100 text-slate-600">
                    <DeviceIcon kind={d.kind} />
                  </div>
                  <div className="min-w-0 flex-1">
                    <div className="truncate text-sm font-semibold text-slate-800">{d.name}</div>
                    <div className="flex items-center gap-2 text-xs text-slate-400">
                      <span className={cn('h-1.5 w-1.5 rounded-full', d.online ? 'bg-emerald-500' : 'bg-slate-300')} />
                      {d.online ? 'Onlayn' : d.lastSeen}
                      {d.battery !== undefined && (
                        <span className="flex items-center gap-0.5">
                          <BatteryMedium size={12} /> {d.battery}%
                        </span>
                      )}
                    </div>
                  </div>
                  {d.protection !== 'full' && <Badge tone="amber">Qisman</Badge>}
                </div>
              ))}
            </div>
            <button onClick={() => go('location')} className="mt-4 flex w-full items-center justify-center gap-2 rounded-xl bg-slate-50 py-2 text-sm font-semibold text-slate-600 hover:bg-slate-100">
              <MapPin size={15} /> {child.name} hozir: 42-maktab
            </button>
          </Card>
          <Card className="relative overflow-hidden p-6">
            <div className="absolute -right-6 -top-6 h-24 w-24 rounded-full bg-brand-100" />
            <div className="relative">
              <div className="flex items-center gap-2 text-sm font-semibold text-brand-700">
                <Sparkles size={16} /> AI maslahatchi
              </div>
              <p className="mt-2 text-sm leading-relaxed text-slate-600">
                {child.name} kechqurun 21:00 dan keyin o'yin o'ynashga moyil. <b>Uyqu rejimini 21:00 ga</b> surish va bo'shagan vaqtga kitob vazifasini (+20 daq mukofot) qo'shishni tavsiya qilamiz.
              </p>
              <div className="mt-3 flex gap-2">
                <button onClick={() => notify('✅ Tavsiya qo\'llandi: uyqu rejimi 21:00')} className="rounded-lg bg-brand-600 px-3 py-1.5 text-xs font-semibold text-white">
                  Qo'llash
                </button>
                <button className="flex items-center gap-1 rounded-lg px-3 py-1.5 text-xs font-semibold text-slate-500 hover:bg-slate-100">
                  <X size={12} /> Keyinroq
                </button>
              </div>
            </div>
          </Card>
        </div>
      </div>
    </div>
  )
}

function Legend({ color, label, value }: { color: string; label: string; value: string }) {
  return (
    <div className="flex items-center gap-2">
      <span className={cn('h-2.5 w-2.5 rounded-full', color)} />
      <span className="flex-1 whitespace-nowrap text-slate-500">{label}</span>
      <span className="whitespace-nowrap font-semibold text-slate-800">{value}</span>
    </div>
  )
}
