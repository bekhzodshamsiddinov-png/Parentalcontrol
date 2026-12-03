import { CheckCircle2, Circle, Plus, Star } from 'lucide-react'
import { Badge, Card, SectionTitle, cn } from '../components/ui'
import { useStore } from '../store'
import type { SectionProps } from './types'

const shop = [
  { t: '+30 daqiqa o\'yin vaqti', cost: 100, i: '🎮' },
  { t: 'Dam olish kuni kechroq yotish', cost: 250, i: '🌙' },
  { t: 'Kino kechasi — film tanlash', cost: 300, i: '🍿' },
  { t: 'Brawl Stars Pass (oilaviy kelishuv)', cost: 900, i: '⭐' },
]

export default function RewardsSection({ child }: SectionProps) {
  const { s, toggleTask, addBonus, notify } = useStore()
  const done = s.tasks.filter((t) => t.done)
  const earned = done.reduce((a, t) => a + t.reward, 0)
  return (
    <div className="mx-auto max-w-6xl">
      <SectionTitle
        title="Vazifa va mukofotlar"
        subtitle="Bloklash emas — kelishuv. Bola foydali ish qilib ekran vaqti va yulduzlar yig'adi"
        action={
          <div className="flex items-center gap-2 rounded-xl bg-amber-50 px-4 py-2 text-amber-800 ring-1 ring-amber-200">
            <Star size={18} className="fill-amber-400 text-amber-400" />
            <span className="text-lg font-extrabold">{child.stars}</span>
            <span className="text-sm">yulduz</span>
          </div>
        }
      />
      <div className="grid gap-5 lg:grid-cols-3">
        <Card className="p-5 lg:col-span-2">
          <div className="flex items-center justify-between">
            <h3 className="font-semibold text-slate-900">Bugungi vazifalar</h3>
            <button className="flex items-center gap-1 rounded-lg border border-slate-200 px-3 py-1.5 text-sm font-semibold text-slate-600 hover:bg-slate-50">
              <Plus size={15} /> Vazifa qo'shish
            </button>
          </div>
          <div className="mt-4 space-y-2">
            {s.tasks.map((t) => (
              <div key={t.id} className={cn('flex items-center gap-3 rounded-xl border p-3.5', t.done ? 'border-emerald-200 bg-emerald-50/50' : 'border-slate-200')}>
                <button onClick={() => toggleTask(t.id)} className={t.done ? 'text-emerald-500' : 'text-slate-300 hover:text-slate-500'}>
                  {t.done ? <CheckCircle2 size={22} /> : <Circle size={22} />}
                </button>
                <span className="text-xl">{t.icon}</span>
                <div className="flex-1">
                  <div className={cn('text-sm font-semibold', t.done ? 'text-slate-500 line-through' : 'text-slate-800')}>{t.title}</div>
                  {t.needsApproval && <div className="text-xs text-slate-400">Ota-ona tasdig'i kerak · foto-dalil</div>}
                </div>
                <Badge tone="brand">+{t.reward} daq</Badge>
                {t.done && t.needsApproval && (
                  <button onClick={() => addBonus(child.id, t.reward)} className="rounded-lg bg-emerald-500 px-3 py-1.5 text-xs font-bold text-white hover:bg-emerald-600">
                    Tasdiqlash
                  </button>
                )}
              </div>
            ))}
          </div>
          <div className="mt-4 flex items-center justify-between rounded-xl bg-brand-50 p-4 text-sm">
            <span className="text-brand-800">
              Bugun ishlab topilgan: <b>{earned} daqiqa</b>
            </span>
            <span className="text-brand-600">{done.length}/{s.tasks.length} bajarildi</span>
          </div>
        </Card>
        <div className="space-y-5">
          <Card className="p-5">
            <h3 className="font-semibold text-slate-900">Mukofotlar do'koni</h3>
            <div className="mt-3 space-y-2">
              {shop.map((x) => (
                <div key={x.t} className="flex items-center gap-3 rounded-xl bg-slate-50 p-3">
                  <span className="text-xl">{x.i}</span>
                  <span className="flex-1 text-sm font-medium text-slate-700">{x.t}</span>
                  <button
                    onClick={() => notify(child.stars >= x.cost ? `🎉 ${child.name} “${x.t}” ni oldi` : '⭐ Yulduzlar yetarli emas')}
                    className="flex items-center gap-1 rounded-lg bg-white px-2 py-1 text-xs font-bold text-amber-700 ring-1 ring-amber-200"
                  >
                    <Star size={12} className="fill-amber-400 text-amber-400" />
                    {x.cost}
                  </button>
                </div>
              ))}
            </div>
          </Card>
          <Card className="p-5">
            <h3 className="font-semibold text-slate-900">🔥 Seriya</h3>
            <div className="mt-3 flex gap-1.5">
              {['Du', 'Se', 'Ch', 'Pa', 'Ju', 'Sh', 'Ya'].map((d, i) => (
                <div key={d} className={cn('flex flex-1 flex-col items-center rounded-lg py-2 text-[11px] font-semibold', i < 4 ? 'bg-orange-100 text-orange-700' : 'bg-slate-100 text-slate-400')}>
                  {i < 4 ? '🔥' : '·'}
                  <span>{d}</span>
                </div>
              ))}
            </div>
            <p className="mt-3 text-xs text-slate-500">4 kun ketma-ket limitdan oshmadi. 7 kunlik seriya = +100 ⭐</p>
          </Card>
        </div>
      </div>
    </div>
  )
}
