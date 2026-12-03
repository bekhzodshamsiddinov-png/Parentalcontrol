import { useState } from 'react'
import { Plus } from 'lucide-react'
import { Card, SectionTitle, Toggle, cn } from '../components/ui'
import { fmt } from '../data'
import { useStore } from '../store'
import type { SectionProps } from './types'

const days = ['Du', 'Se', 'Ch', 'Pa', 'Ju', 'Sh', 'Ya']

// 0 = ruxsat, 1 = maktab, 2 = uy vazifasi, 3 = uyqu
function cell(d: number, h: number) {
  if (h < 7 || h >= 22 || (h === 21 && d < 5)) return 3
  if (d < 6 && h >= 8 && h < 14) return 1
  if (d < 5 && h >= 16 && h < 18) return 2
  return 0
}
const colors = ['bg-emerald-200', 'bg-sky-300', 'bg-amber-300', 'bg-indigo-400']

export default function ScheduleSection({ child }: SectionProps) {
  const { s, toggleSchedule, notify } = useStore()
  const [weekday, setWeekday] = useState(child.dailyLimitMin)
  const [weekend, setWeekend] = useState(child.dailyLimitMin + 60)

  return (
    <div className="mx-auto max-w-6xl">
      <SectionTitle title="Jadval va limitlar" subtitle="Kunlik umumiy vaqt, rejimlar va haftalik jadval" />
      <div className="grid gap-5 lg:grid-cols-3">
        <Card className="p-5">
          <h3 className="font-semibold text-slate-900">Kunlik ekran vaqti</h3>
          <p className="text-xs text-slate-400">Barcha qurilmalar uchun umumiy</p>
          <Slider label="Ish kunlari" value={weekday} onChange={setWeekday} />
          <Slider label="Dam olish kunlari" value={weekend} onChange={setWeekend} />
          <div className="mt-4 rounded-xl bg-slate-50 p-3 text-xs text-slate-500">
            ⏳ Tugashiga <b>10 va 5 daqiqa</b> qolganda bola ogohlantiriladi — o'yinni saqlab olishga ulguradi.
          </div>
          <button onClick={() => notify('✅ Limitlar saqlandi va qurilmalarga yuborildi')} className="mt-4 w-full rounded-xl bg-brand-600 py-2.5 text-sm font-semibold text-white hover:bg-brand-700">
            Saqlash
          </button>
        </Card>

        <Card className="p-5 lg:col-span-2">
          <div className="flex items-center justify-between">
            <h3 className="font-semibold text-slate-900">Rejimlar</h3>
            <button className="flex items-center gap-1 rounded-lg border border-slate-200 px-3 py-1.5 text-sm font-semibold text-slate-600 hover:bg-slate-50">
              <Plus size={15} /> Yangi rejim
            </button>
          </div>
          <div className="mt-4 grid gap-3 sm:grid-cols-2">
            {s.schedules.map((sc) => (
              <div key={sc.id} className={cn('rounded-xl border p-4 transition', sc.enabled ? 'border-brand-200 bg-brand-50/40' : 'border-slate-200 opacity-70')}>
                <div className="flex items-center gap-3">
                  <span className="text-2xl">{sc.icon}</span>
                  <div className="flex-1">
                    <div className="font-semibold text-slate-800">{sc.name}</div>
                    <div className="text-xs text-slate-500">
                      {sc.days} · {sc.from}–{sc.to}
                    </div>
                  </div>
                  <Toggle on={sc.enabled} onChange={() => toggleSchedule(sc.id)} label={sc.name} />
                </div>
                <div className="mt-3 rounded-lg bg-white px-3 py-1.5 text-xs text-slate-600 ring-1 ring-slate-100">{sc.mode}</div>
              </div>
            ))}
          </div>
        </Card>
      </div>

      <Card className="mt-5 p-5">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <h3 className="font-semibold text-slate-900">Haftalik ko'rinish</h3>
          <div className="flex flex-wrap gap-3 text-xs text-slate-500">
            {['Erkin vaqt', 'Maktab', 'Uy vazifasi', 'Uyqu'].map((l, i) => (
              <span key={l} className="flex items-center gap-1.5">
                <i className={cn('h-3 w-3 rounded', colors[i])} /> {l}
              </span>
            ))}
          </div>
        </div>
        <div className="mt-4 overflow-x-auto">
          <div className="min-w-[720px]">
            <div className="ml-10 grid grid-cols-24 text-[10px] text-slate-400" style={{ gridTemplateColumns: 'repeat(24, minmax(0,1fr))' }}>
              {Array.from({ length: 24 }, (_, h) => (
                <span key={h}>{h % 3 === 0 ? `${h}:00` : ''}</span>
              ))}
            </div>
            {days.map((d, di) => (
              <div key={d} className="mt-1 flex items-center gap-2">
                <span className="w-8 text-xs font-semibold text-slate-500">{d}</span>
                <div className="grid flex-1 gap-[2px]" style={{ gridTemplateColumns: 'repeat(24, minmax(0,1fr))' }}>
                  {Array.from({ length: 24 }, (_, h) => (
                    <div key={h} className={cn('h-7 rounded-[4px]', colors[cell(di, h)])} />
                  ))}
                </div>
              </div>
            ))}
          </div>
        </div>
      </Card>
    </div>
  )
}

function Slider({ label, value, onChange }: { label: string; value: number; onChange: (v: number) => void }) {
  return (
    <div className="mt-5">
      <div className="flex justify-between text-sm">
        <span className="text-slate-600">{label}</span>
        <span className="font-bold text-slate-900">{fmt(value)}</span>
      </div>
      <input type="range" min={30} max={360} step={15} value={value} onChange={(e) => onChange(Number(e.target.value))} className="mt-2 w-full accent-indigo-500" />
    </div>
  )
}
