import { useState } from 'react'
import { Clock, Hand, Lock, ShieldBan, Wifi } from 'lucide-react'
import { Card, Logo, Segmented, SectionTitle, cn } from '../components/ui'
import { fmt } from '../data'
import { useStore } from '../store'
import type { SectionProps } from './types'

type View = 'tray' | 'blocked' | 'timeup' | 'bedtime'

export default function ChildPcSection({ child }: SectionProps) {
  const [view, setView] = useState<View>('tray')
  return (
    <div className="mx-auto max-w-6xl">
      <SectionTitle
        title="Bola kompyuterida qanday ko'rinadi"
        subtitle="Shaffoflik — ishonch kaliti: bola qoidalarni va qolgan vaqtini doim ko'radi, kerak bo'lsa so'rov yuboradi"
        action={
          <Segmented
            value={view}
            onChange={setView}
            options={[
              { value: 'tray', label: 'Tray vidjeti' },
              { value: 'blocked', label: 'Bloklangan sayt' },
              { value: 'timeup', label: 'Vaqt tugadi' },
              { value: 'bedtime', label: 'Uyqu rejimi' },
            ]}
          />
        }
      />
      <Card className="overflow-hidden">
        <div className="relative h-[560px] bg-[radial-gradient(circle_at_20%_20%,#818cf8_0,#1e1b4b_55%,#0f172a_100%)]">
          {view === 'tray' && <Tray child={child} />}
          {view === 'blocked' && <Blocked child={child} />}
          {view === 'timeup' && <TimeUp child={child} />}
          {view === 'bedtime' && <Bedtime />}
          {/* Taskbar */}
          <div className="absolute inset-x-0 bottom-0 flex h-11 items-center justify-center gap-2 bg-slate-900/70 backdrop-blur">
            {['🪟', '🌐', '📁', '🎮', '📝'].map((i) => (
              <span key={i} className="grid h-8 w-8 place-items-center rounded-md text-lg hover:bg-white/10">
                {i}
              </span>
            ))}
            <div className="absolute right-3 flex items-center gap-3 text-xs text-white/80">
              <Wifi size={14} />
              <span className={cn('grid h-7 w-7 place-items-center rounded-md', view === 'tray' && 'bg-white/15')}>
                <Logo size={16} withText={false} />
              </span>
              <span>15:42</span>
            </div>
          </div>
        </div>
      </Card>
    </div>
  )
}

function Tray({ child }: { child: SectionProps['child'] }) {
  const { addRequest, notify } = useStore()
  const left = Math.max(0, child.dailyLimitMin - child.usedTodayMin)
  return (
    <div className="absolute bottom-14 right-3 w-80 animate-fade-up rounded-2xl bg-white p-4 shadow-2xl">
      <div className="flex items-center justify-between">
        <Logo size={22} />
        <span className="text-xs text-slate-400">{child.name}</span>
      </div>
      <div className="mt-4 rounded-xl bg-gradient-to-br from-brand-600 to-teal-500 p-4 text-white">
        <div className="text-xs opacity-80">Bugun qolgan vaqt</div>
        <div className="text-3xl font-extrabold">{fmt(left)}</div>
        <div className="mt-2 h-1.5 overflow-hidden rounded-full bg-white/30">
          <div className="h-full bg-white" style={{ width: `${(left / child.dailyLimitMin) * 100}%` }} />
        </div>
      </div>
      <div className="mt-3 space-y-2 text-sm">
        <div className="flex justify-between"><span className="text-slate-500">🎮 Brawl Stars</span><b>8 daq qoldi</b></div>
        <div className="flex justify-between"><span className="text-slate-500">📚 Uy vazifasi rejimi</span><b>16:00 da</b></div>
        <div className="flex justify-between"><span className="text-slate-500">⭐ Yulduzlar</span><b>{child.stars}</b></div>
      </div>
      <button
        onClick={() => {
          addRequest(child.id, 'Kompyuter', 20, 'Loyiha ishini tugatishim kerak')
          notify('📨 So\'rov ota-onaga yuborildi')
        }}
        className="mt-4 w-full rounded-xl bg-slate-900 py-2.5 text-sm font-semibold text-white"
      >
        <Hand size={15} className="mr-1 inline" /> Qo'shimcha vaqt so'rash
      </button>
    </div>
  )
}

function Blocked({ child }: { child: SectionProps['child'] }) {
  const { notify } = useStore()
  return (
    <div className="absolute inset-x-6 top-6 bottom-16 overflow-hidden rounded-xl bg-white shadow-2xl">
      <div className="flex items-center gap-2 border-b border-slate-200 bg-slate-100 px-3 py-2">
        <span className="h-2.5 w-2.5 rounded-full bg-rose-400" />
        <span className="h-2.5 w-2.5 rounded-full bg-amber-400" />
        <span className="h-2.5 w-2.5 rounded-full bg-emerald-400" />
        <div className="ml-3 flex-1 rounded-md bg-white px-3 py-1 font-mono text-xs text-slate-500">https://free-gold-standoff.ru/claim</div>
      </div>
      <div className="grid h-full place-items-center pb-10 text-center">
        <div className="max-w-md px-6">
          <div className="mx-auto grid h-16 w-16 place-items-center rounded-2xl bg-rose-100 text-rose-600">
            <ShieldBan size={32} />
          </div>
          <h2 className="mt-4 text-2xl font-bold text-slate-900">Bu sahifa xavfli deb topildi</h2>
          <p className="mt-2 text-slate-500">
            “Bepul gold” va'da qiladigan saytlar ko'pincha akkauntingizni o'g'irlaydi. Qalqon seni himoya qildi, {child.name} 🛡️
          </p>
          <div className="mt-5 flex justify-center gap-2">
            <button className="rounded-xl bg-slate-900 px-4 py-2.5 text-sm font-semibold text-white">Orqaga qaytish</button>
            <button onClick={() => notify('📨 Ota-onaga ruxsat so\'rovi yuborildi')} className="rounded-xl border border-slate-200 px-4 py-2.5 text-sm font-semibold text-slate-600">
              Bu xato — ruxsat so'rash
            </button>
          </div>
          <p className="mt-4 text-xs text-slate-400">Toifa: Firibgarlik / fishing</p>
        </div>
      </div>
    </div>
  )
}

function TimeUp({ child }: { child: SectionProps['child'] }) {
  const { notify } = useStore()
  return (
    <div className="absolute inset-0 bottom-11 grid place-items-center bg-slate-950/70 backdrop-blur-md">
      <div className="max-w-md animate-fade-up px-6 text-center text-white">
        <div className="mx-auto grid h-20 w-20 place-items-center rounded-full bg-white/10">
          <Clock size={40} />
        </div>
        <h2 className="mt-5 text-3xl font-bold">Bugungi vaqt tugadi</h2>
        <p className="mt-2 text-white/70">Ajoyib kun bo'ldi, {child.name}! O'yin avtomatik saqlandi. Ertaga 07:00 da yana davom etasan.</p>
        <div className="mt-6 grid grid-cols-2 gap-2 text-sm">
          <button onClick={() => notify('📨 So\'rov yuborildi')} className="rounded-xl bg-white py-3 font-semibold text-slate-900">
            +15 daq so'rash
          </button>
          <button onClick={() => notify('📖 Vazifa boshlandi: kitob o\'qish (+20 daq)')} className="rounded-xl bg-white/10 py-3 font-semibold">
            Vazifa bajarib vaqt topish
          </button>
        </div>
        <p className="mt-5 text-xs text-white/50">Ta'lim ilovalari (Kundalik, Word, Duolingo) ochiq qoladi</p>
      </div>
    </div>
  )
}

function Bedtime() {
  return (
    <div className="absolute inset-0 bottom-11 grid place-items-center bg-[radial-gradient(circle_at_50%_30%,#312e81,#020617)]">
      <div className="text-center text-white">
        <div className="text-6xl">🌙</div>
        <h2 className="mt-4 text-3xl font-bold">Xayrli tun!</h2>
        <p className="mt-2 text-white/60">Uyqu rejimi 21:30 – 07:00. Yaxshi dam olish — ertangi g'alabalar kaliti.</p>
        <div className="mt-6 inline-flex items-center gap-2 rounded-full bg-white/10 px-4 py-2 text-sm">
          <Lock size={14} /> Kompyuter qulflangan · ota-ona PIN bilan ochiladi
        </div>
      </div>
    </div>
  )
}
