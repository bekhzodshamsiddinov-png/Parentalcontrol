import { useState } from 'react'
import { Ban, Search, ShieldAlert } from 'lucide-react'
import { Badge, Card, Progress, Segmented, SectionTitle, Toggle, cn } from '../components/ui'
import { categoryLabel, fmt, type AppCategory } from '../data'
import { useStore } from '../store'
import type { SectionProps } from './types'

const limitOptions: (number | null)[] = [null, 15, 30, 45, 60, 90, 120]

export default function AppsSection({ child }: SectionProps) {
  const { s, toggleAppBlock, setAppLimit, setSetting } = useStore()
  const [cat, setCat] = useState<'all' | AppCategory>('all')
  const [q, setQ] = useState('')
  const apps = (s.apps[child.id] ?? []).filter((a) => (cat === 'all' || a.category === cat) && a.name.toLowerCase().includes(q.toLowerCase()))

  return (
    <div className="mx-auto max-w-6xl">
      <SectionTitle
        title="Ilovalar va o'yinlar"
        subtitle={`${child.name}ning barcha qurilmalaridagi ilovalar — telefon va kompyuter bitta ro'yxatda`}
        action={
          <div className="flex items-center gap-3 rounded-xl border border-slate-200 bg-white px-4 py-2.5">
            <ShieldAlert size={18} className="text-brand-600" />
            <div className="text-sm">
              <div className="font-semibold text-slate-800">Yangi ilovalar ruxsat bilan</div>
              <div className="text-xs text-slate-400">O'rnatishdan oldin sizdan so'raladi</div>
            </div>
            <Toggle on={s.settings.blockNewApps} onChange={() => setSetting('blockNewApps', !s.settings.blockNewApps)} />
          </div>
        }
      />

      <div className="mb-4 grid gap-3 sm:grid-cols-4">
        {[
          { l: 'Kuzatilayotgan', v: (s.apps[child.id] ?? []).length, c: 'text-slate-900' },
          { l: 'Bloklangan', v: (s.apps[child.id] ?? []).filter((a) => a.blocked).length, c: 'text-rose-600' },
          { l: 'Limitli', v: (s.apps[child.id] ?? []).filter((a) => a.limitMin).length, c: 'text-brand-600' },
          { l: 'Yoshga mos emas', v: (s.apps[child.id] ?? []).filter((a) => parseInt(a.age) > child.age).length, c: 'text-amber-600' },
        ].map((x) => (
          <Card key={x.l} className="p-4">
            <div className="text-xs text-slate-400">{x.l}</div>
            <div className={cn('text-2xl font-extrabold', x.c)}>{x.v}</div>
          </Card>
        ))}
      </div>

      <Card>
        <div className="flex flex-wrap items-center gap-3 border-b border-slate-100 p-4">
          <Segmented
            value={cat}
            onChange={setCat}
            options={[
              { value: 'all', label: 'Hammasi' },
              { value: 'game', label: '🎮 O\'yinlar' },
              { value: 'social', label: '💬 Ijtimoiy' },
              { value: 'video', label: '▶️ Video' },
              { value: 'messenger', label: '✈️ Messenjer' },
              { value: 'education', label: '📚 Ta\'lim' },
            ]}
          />
          <label className="ml-auto flex items-center gap-2 rounded-xl border border-slate-200 px-3 py-2 text-sm">
            <Search size={15} className="text-slate-400" />
            <input value={q} onChange={(e) => setQ(e.target.value)} placeholder="Ilova qidirish" className="w-40 outline-none placeholder:text-slate-400" />
          </label>
        </div>
        <div className="hidden grid-cols-[2fr_1fr_1.4fr_1fr_80px] gap-4 px-5 py-2.5 text-[11px] font-bold uppercase tracking-wider text-slate-400 md:grid">
          <span>Ilova</span>
          <span>Bugun</span>
          <span>Kunlik limit</span>
          <span>Xavf / yosh</span>
          <span className="text-right">Ruxsat</span>
        </div>
        <div className="divide-y divide-slate-100">
          {apps.map((a) => {
            const ageWarn = parseInt(a.age) > child.age
            return (
              <div key={a.id} className={cn('grid grid-cols-2 items-center gap-4 px-5 py-3.5 md:grid-cols-[2fr_1fr_1.4fr_1fr_80px]', a.blocked && 'bg-slate-50/70')}>
                <div className="col-span-2 flex items-center gap-3 md:col-span-1">
                  <div className={cn('grid h-11 w-11 place-items-center rounded-xl bg-slate-100 text-2xl', a.blocked && 'grayscale')}>{a.icon}</div>
                  <div>
                    <div className="font-semibold text-slate-800">{a.name}</div>
                    <div className="text-xs text-slate-400">{categoryLabel[a.category]}</div>
                  </div>
                </div>
                <div className="text-sm">
                  <div className="font-semibold text-slate-700">{fmt(a.usedMin)}</div>
                  {a.limitMin && !a.blocked && <Progress className="mt-1 max-w-[110px]" value={a.usedMin} max={a.limitMin} />}
                </div>
                <div>
                  <select
                    disabled={a.blocked}
                    value={a.limitMin ?? ''}
                    onChange={(e) => setAppLimit(child.id, a.id, e.target.value ? Number(e.target.value) : null)}
                    className="w-full max-w-[170px] rounded-lg border border-slate-200 bg-white px-2.5 py-1.5 text-sm font-medium text-slate-700 disabled:opacity-40"
                  >
                    {limitOptions.map((l) => (
                      <option key={String(l)} value={l ?? ''}>
                        {l === null ? 'Cheklovsiz' : fmt(l) + ' / kun'}
                      </option>
                    ))}
                  </select>
                </div>
                <div className="flex flex-wrap gap-1">
                  <Badge tone={a.risk === 'high' ? 'red' : a.risk === 'medium' ? 'amber' : 'green'}>{a.risk === 'high' ? 'Yuqori' : a.risk === 'medium' ? 'O\'rta' : 'Past'}</Badge>
                  <Badge tone={ageWarn ? 'red' : 'slate'}>{a.age}</Badge>
                </div>
                <div className="flex justify-end">
                  <button
                    onClick={() => toggleAppBlock(child.id, a.id)}
                    className={cn(
                      'flex items-center gap-1 rounded-lg px-2.5 py-1.5 text-xs font-bold transition',
                      a.blocked ? 'bg-rose-500 text-white hover:bg-rose-600' : 'bg-emerald-50 text-emerald-700 hover:bg-emerald-100',
                    )}
                  >
                    {a.blocked ? (
                      <>
                        <Ban size={13} /> Yopiq
                      </>
                    ) : (
                      'Ochiq'
                    )}
                  </button>
                </div>
              </div>
            )
          })}
        </div>
      </Card>

      <div className="mt-5 grid gap-4 md:grid-cols-3">
        <Card className="p-5">
          <div className="text-2xl">🧠</div>
          <div className="mt-2 font-semibold text-slate-800">Aqlli toifalash</div>
          <p className="mt-1 text-sm text-slate-500">Har bir yangi ilova AI orqali toifalanadi va yosh reytingi (PEGI/ESRB) avtomatik qo'llanadi.</p>
        </Card>
        <Card className="p-5">
          <div className="text-2xl">🔗</div>
          <div className="mt-2 font-semibold text-slate-800">Kross-qurilma limit</div>
          <p className="mt-1 text-sm text-slate-500">Brawl Stars telefonda 20 daq o'ynalsa, kompyuterda faqat qolgan 10 daq qoladi.</p>
        </Card>
        <Card className="p-5">
          <div className="text-2xl">📚</div>
          <div className="mt-2 font-semibold text-slate-800">Ta'lim — doim ochiq</div>
          <p className="mt-1 text-sm text-slate-500">Kundalik, Duolingo kabi ilovalar limitga kirmaydi va uyqu rejimida ham ochiq qoladi.</p>
        </Card>
      </div>
    </div>
  )
}
