import { useState, type ReactNode } from 'react'
import { Link } from 'react-router-dom'
import {
  Bell,
  ChartColumn,
  ChevronRight,
  CircleCheck,
  Gamepad2,
  Gift,
  Globe,
  Hand,
  House,
  Lock,
  MapPin,
  Monitor,
  Pause,
  Play,
  Plus,
  Settings,
  ShieldCheck,
  Siren,
  Star,
} from 'lucide-react'
import { Avatar, Badge, Bars, Logo, Progress, Ring, Toast, Toggle, cn } from '../components/ui'
import { fmt, weekUsage } from '../data'
import { useStore } from '../store'
import { MapMock } from '../desktop/LocationSection'

type Mode = 'parent' | 'child'
type PTab = 'home' | 'apps' | 'map' | 'report' | 'more'
type CTab = 'home' | 'tasks' | 'help'

export default function MobileApp() {
  const [mode, setMode] = useState<Mode>('parent')
  return (
    <div className="min-h-full bg-[radial-gradient(circle_at_30%_0%,#e0e7ff,transparent_50%),radial-gradient(circle_at_100%_100%,#ccfbf1,transparent_40%)] bg-slate-50">
      <div className="mx-auto flex max-w-6xl flex-col items-center gap-8 px-4 py-6 lg:flex-row lg:items-start lg:justify-center lg:py-10">
        {/* Chap panel — tavsif */}
        <div className="hidden max-w-sm pt-10 lg:block">
          <Link to="/">
            <Logo size={36} />
          </Link>
          <h1 className="mt-6 text-4xl font-extrabold leading-tight tracking-tight text-slate-900">
            Telefon uchun <span className="bg-gradient-to-r from-brand-600 to-teal-500 bg-clip-text text-transparent">ikki ilova</span>
          </h1>
          <p className="mt-3 text-slate-500">
            Ota-ona uchun boshqaruv paneli va bola uchun do'stona “Qalqon Kids”. Android va iOS. Rejimni almashtirib ko'ring — hammasi interaktiv.
          </p>
          <ModeSwitch mode={mode} setMode={setMode} />
          <ul className="mt-8 space-y-3 text-sm text-slate-600">
            {['1 bosishda pauza yoki qulflash', 'So\'rovlarga push-bildirishnomadan javob', 'Vazifa bajarib vaqt ishlab topish', 'SOS va xavfsiz hududlar', 'Batareyani tejovchi joylashuv'].map((t) => (
              <li key={t} className="flex items-center gap-2">
                <CircleCheck size={18} className="text-teal-500" /> {t}
              </li>
            ))}
          </ul>
          <Link to="/desktop" className="mt-8 inline-flex items-center gap-2 text-sm font-semibold text-brand-600 hover:underline">
            <Monitor size={16} /> Desktop versiyani ko'rish →
          </Link>
        </div>

        <div className="lg:hidden">
          <ModeSwitch mode={mode} setMode={setMode} />
        </div>

        {/* Telefon */}
        <Phone dark={mode === 'child'}>{mode === 'parent' ? <ParentApp /> : <ChildApp />}</Phone>
      </div>
      <Toast />
    </div>
  )
}

function ModeSwitch({ mode, setMode }: { mode: Mode; setMode: (m: Mode) => void }) {
  return (
    <div className="mt-6 inline-flex rounded-2xl bg-white p-1.5 shadow-sm ring-1 ring-slate-200">
      {(
        [
          ['parent', '👩 Ota-ona ilovasi'],
          ['child', '🧒 Bola ilovasi'],
        ] as const
      ).map(([m, l]) => (
        <button key={m} onClick={() => setMode(m)} className={cn('rounded-xl px-4 py-2 text-sm font-semibold transition', mode === m ? 'bg-slate-900 text-white' : 'text-slate-500')}>
          {l}
        </button>
      ))}
    </div>
  )
}

function Phone({ children, dark }: { children: ReactNode; dark?: boolean }) {
  return (
    <div className="relative h-[844px] w-[390px] max-w-full shrink-0 rounded-[54px] bg-slate-900 p-3 shadow-[0_40px_80px_-20px_rgba(30,27,75,.45)]">
      <div className={cn('relative h-full w-full overflow-hidden rounded-[44px]', dark ? 'bg-indigo-950' : 'bg-slate-50')}>
        <div className="absolute left-1/2 top-2.5 z-30 h-7 w-28 -translate-x-1/2 rounded-full bg-slate-900" />
        <div className={cn('relative z-20 flex h-12 items-end justify-between px-8 pb-1 text-[13px] font-semibold', dark ? 'text-white' : 'text-slate-900')}>
          <span>15:42</span>
          <span className="flex items-center gap-1">📶 🔋</span>
        </div>
        <div className="absolute inset-x-0 bottom-0 top-12 flex flex-col">{children}</div>
      </div>
    </div>
  )
}

/* =========================  OTA-ONA  ========================= */

function ParentApp() {
  const [tab, setTab] = useState<PTab>('home')
  const { s } = useStore()
  const [childId, setChildId] = useState(s.childrenList[0].id)
  const child = s.childrenList.find((c) => c.id === childId)!
  const tabs: { id: PTab; icon: typeof House; l: string }[] = [
    { id: 'home', icon: House, l: 'Bosh' },
    { id: 'apps', icon: Gamepad2, l: 'Ilovalar' },
    { id: 'map', icon: MapPin, l: 'Xarita' },
    { id: 'report', icon: ChartColumn, l: 'Hisobot' },
    { id: 'more', icon: Settings, l: 'Ko\'proq' },
  ]
  return (
    <>
      <div className="flex items-center gap-2 px-5 pb-2 pt-1">
        <div className="flex flex-1 gap-1.5 overflow-x-auto no-scrollbar">
          {s.childrenList.map((c) => (
            <button key={c.id} onClick={() => setChildId(c.id)} className={cn('flex shrink-0 items-center gap-1.5 rounded-full py-1 pl-1 pr-3 text-[13px] font-semibold', c.id === childId ? 'bg-white text-slate-900 shadow-sm ring-1 ring-slate-200' : 'text-slate-400')}>
              <Avatar emoji={c.avatar} gradient={c.color} size={26} />
              {c.name}
            </button>
          ))}
        </div>
        <button className="relative grid h-9 w-9 place-items-center rounded-full bg-white text-slate-600 shadow-sm ring-1 ring-slate-200">
          <Bell size={17} />
          {s.requests.length > 0 && <span className="absolute -right-0.5 -top-0.5 grid h-4 min-w-4 place-items-center rounded-full bg-rose-500 px-1 text-[9px] font-bold text-white">{s.requests.length}</span>}
        </button>
      </div>
      <div key={tab + childId} className="no-scrollbar flex-1 overflow-y-auto px-5 pb-28 animate-fade-up">
        {tab === 'home' && <PHome childId={childId} go={setTab} />}
        {tab === 'apps' && <PApps childId={childId} />}
        {tab === 'map' && <PMap childId={childId} />}
        {tab === 'report' && <PReport childId={childId} />}
        {tab === 'more' && <PMore />}
      </div>
      <TabBar tabs={tabs} tab={tab} setTab={setTab} />
      {child && null}
    </>
  )
}

function TabBar<T extends string>({ tabs, tab, setTab, dark }: { tabs: { id: T; icon: typeof House; l: string }[]; tab: T; setTab: (t: T) => void; dark?: boolean }) {
  return (
    <div className={cn('absolute inset-x-3 bottom-3 flex justify-around rounded-[28px] px-2 py-2 shadow-lg backdrop-blur', dark ? 'bg-slate-900/90' : 'bg-white/95 ring-1 ring-slate-200')}>
      {tabs.map((t) => {
        const Icon = t.icon
        const a = t.id === tab
        return (
          <button key={t.id} onClick={() => setTab(t.id)} className={cn('flex flex-1 flex-col items-center gap-0.5 rounded-2xl py-1.5 text-[10px] font-semibold', a ? (dark ? 'text-white' : 'text-brand-600') : dark ? 'text-white/40' : 'text-slate-400')}>
            <Icon size={21} strokeWidth={a ? 2.4 : 2} />
            {t.l}
          </button>
        )
      })}
    </div>
  )
}

function PHome({ childId, go }: { childId: string; go: (t: PTab) => void }) {
  const { s, togglePause, addBonus, answerRequest, notify } = useStore()
  const child = s.childrenList.find((c) => c.id === childId)!
  const paused = !!s.paused[childId]
  const reqs = s.requests.filter((r) => r.childId === childId)
  const left = Math.max(0, child.dailyLimitMin - child.usedTodayMin)
  const apps = [...(s.apps[childId] ?? [])].sort((a, b) => b.usedMin - a.usedMin).slice(0, 3)
  return (
    <div className="space-y-4 pt-2">
      <div className={cn('relative overflow-hidden rounded-3xl p-5 text-white', paused ? 'bg-gradient-to-br from-amber-500 to-orange-500' : 'bg-gradient-to-br from-brand-600 to-violet-600')}>
        <div className="absolute -right-10 -top-10 h-40 w-40 rounded-full bg-white/10" />
        <div className="relative flex items-center gap-4">
          <Ring value={child.usedTodayMin} max={child.dailyLimitMin} size={96} stroke={10} color="#fff">
            <div className="text-white">
              <div className="text-lg font-extrabold leading-none">{fmt(left)}</div>
              <div className="text-[10px] opacity-70">qoldi</div>
            </div>
          </Ring>
          <div className="flex-1">
            <div className="text-xs opacity-80">{paused ? 'Pauzada' : 'Bugun ishlatildi'}</div>
            <div className="text-2xl font-extrabold">{fmt(child.usedTodayMin)}</div>
            <div className="text-xs opacity-80">limit: {fmt(child.dailyLimitMin)}</div>
          </div>
        </div>
        <div className="relative mt-4 grid grid-cols-3 gap-2">
          <QuickBtn onClick={() => togglePause(childId)} icon={paused ? <Play size={18} /> : <Pause size={18} />} l={paused ? 'Davom' : 'Pauza'} />
          <QuickBtn onClick={() => addBonus(childId, 15)} icon={<Plus size={18} />} l="+15 daq" />
          <QuickBtn onClick={() => notify('🔒 Qurilmalar qulflandi')} icon={<Lock size={18} />} l="Qulflash" />
        </div>
      </div>

      {reqs.map((r) => (
        <div key={r.id} className="rounded-3xl bg-white p-4 shadow-sm ring-1 ring-brand-100">
          <div className="flex items-center gap-2 text-xs font-semibold text-brand-600">
            <Hand size={14} /> So'rov · {r.time}
          </div>
          <div className="mt-1 font-semibold text-slate-900">
            {r.app}: +{r.minutes} daqiqa
          </div>
          <div className="text-sm text-slate-500">"{r.reason}"</div>
          <div className="mt-3 grid grid-cols-2 gap-2">
            <button onClick={() => answerRequest(r.id, true)} className="rounded-xl bg-brand-600 py-2.5 text-sm font-semibold text-white">
              Ruxsat
            </button>
            <button onClick={() => answerRequest(r.id, false)} className="rounded-xl bg-slate-100 py-2.5 text-sm font-semibold text-slate-600">
              Rad
            </button>
          </div>
        </div>
      ))}

      <div className="grid grid-cols-2 gap-3">
        <Tile onClick={() => go('map')} icon="📍" t="42-maktab" d="2 daq oldin" />
        <Tile onClick={() => go('more')} icon="🛡️" t="Himoya faol" d={`${child.devices.length} qurilma`} />
        <Tile onClick={() => go('report')} icon="🚫" t="7 ta blok" d="bugun" />
        <Tile onClick={() => go('more')} icon="⭐" t={`${child.stars} yulduz`} d="2 vazifa bajarildi" />
      </div>

      <div className="rounded-3xl bg-white p-4 shadow-sm ring-1 ring-slate-100">
        <div className="mb-3 flex items-center justify-between">
          <span className="font-semibold text-slate-900">Ko'p ishlatilgan</span>
          <button onClick={() => go('apps')} className="text-xs font-semibold text-brand-600">
            Hammasi
          </button>
        </div>
        <div className="space-y-3">
          {apps.map((a) => (
            <div key={a.id} className="flex items-center gap-3">
              <span className="grid h-10 w-10 place-items-center rounded-xl bg-slate-100 text-xl">{a.icon}</span>
              <div className="flex-1">
                <div className="flex justify-between text-sm">
                  <span className="font-semibold text-slate-800">{a.name}</span>
                  <span className="text-slate-400">{fmt(a.usedMin)}</span>
                </div>
                <Progress className="mt-1" value={a.usedMin} max={a.limitMin ?? 240} />
              </div>
            </div>
          ))}
        </div>
      </div>
    </div>
  )
}

function QuickBtn({ icon, l, onClick }: { icon: ReactNode; l: string; onClick: () => void }) {
  return (
    <button onClick={onClick} className="flex flex-col items-center gap-1 rounded-2xl bg-white/15 py-2.5 text-xs font-semibold backdrop-blur hover:bg-white/25">
      {icon}
      {l}
    </button>
  )
}

function Tile({ icon, t, d, onClick }: { icon: string; t: string; d: string; onClick?: () => void }) {
  return (
    <button onClick={onClick} className="rounded-3xl bg-white p-4 text-left shadow-sm ring-1 ring-slate-100">
      <div className="text-2xl">{icon}</div>
      <div className="mt-2 text-sm font-bold text-slate-900">{t}</div>
      <div className="text-xs text-slate-400">{d}</div>
    </button>
  )
}

function PApps({ childId }: { childId: string }) {
  const { s, toggleAppBlock } = useStore()
  const apps = s.apps[childId] ?? []
  return (
    <div className="pt-2">
      <h2 className="text-2xl font-bold text-slate-900">Ilovalar</h2>
      <p className="text-sm text-slate-400">Telefon + kompyuter — umumiy limit</p>
      <div className="mt-4 space-y-2">
        {apps.map((a) => (
          <div key={a.id} className="flex items-center gap-3 rounded-2xl bg-white p-3 shadow-sm ring-1 ring-slate-100">
            <span className={cn('grid h-11 w-11 place-items-center rounded-xl bg-slate-100 text-2xl', a.blocked && 'grayscale')}>{a.icon}</span>
            <div className="min-w-0 flex-1">
              <div className="text-sm font-semibold text-slate-800">{a.name}</div>
              <div className="text-xs text-slate-400">
                {a.blocked ? 'Bloklangan' : `${fmt(a.usedMin)}${a.limitMin ? ' / ' + fmt(a.limitMin) : ' · cheklovsiz'}`}
              </div>
            </div>
            <Toggle on={!a.blocked} onChange={() => toggleAppBlock(childId, a.id)} label={a.name} />
          </div>
        ))}
      </div>
    </div>
  )
}

function PMap({ childId }: { childId: string }) {
  const { s, notify } = useStore()
  const child = s.childrenList.find((c) => c.id === childId)!
  return (
    <div className="pt-2">
      <MapMock avatar={child.avatar} gradient={child.color} height={330} />
      <div className="mt-3 rounded-3xl bg-white p-4 shadow-sm ring-1 ring-slate-100">
        <div className="font-semibold text-slate-900">{child.name} · 42-maktab</div>
        <div className="text-xs text-slate-400">07:58 dan beri shu yerda · batareya {child.devices[0]?.battery ?? 60}%</div>
        <div className="mt-3 grid grid-cols-2 gap-2">
          <button onClick={() => notify('📞 Qo\'ng\'iroq…')} className="rounded-xl bg-brand-600 py-2.5 text-sm font-semibold text-white">
            Qo'ng'iroq
          </button>
          <button onClick={() => notify('🔊 Ovozli signal yuborildi')} className="rounded-xl bg-slate-100 py-2.5 text-sm font-semibold text-slate-700">
            Signal berish
          </button>
        </div>
      </div>
      <div className="mt-3 space-y-2">
        {['🏠 Uy — 19:10 da kirdi (kecha)', '🏫 42-maktab — 07:58 da kirdi', '⚽ Futbol — Se, Pa 16:00'].map((x) => (
          <div key={x} className="rounded-2xl bg-white px-4 py-3 text-sm text-slate-600 shadow-sm ring-1 ring-slate-100">
            {x}
          </div>
        ))}
      </div>
    </div>
  )
}

function PReport({ childId }: { childId: string }) {
  const { s } = useStore()
  const child = s.childrenList.find((c) => c.id === childId)!
  return (
    <div className="pt-2">
      <h2 className="text-2xl font-bold text-slate-900">Hafta</h2>
      <p className="text-sm text-slate-400">{child.name} · o'rtacha 2 s 50 daq / kun</p>
      <div className="mt-4 rounded-3xl bg-white p-4 shadow-sm ring-1 ring-slate-100">
        <Bars data={weekUsage.map((d) => ({ label: d.day, a: d.min, b: d.edu }))} max={260} height={160} />
      </div>
      <div className="mt-3 grid grid-cols-2 gap-3">
        <Tile icon="📉" t="−12%" d="ekran vaqti" />
        <Tile icon="📚" t="+18%" d="ta'lim" />
        <Tile icon="🚫" t="27" d="bloklangan urinish" />
        <Tile icon="🌙" t="1" d="uyqu buzilishi" />
      </div>
      <div className="mt-3 rounded-3xl bg-brand-50 p-4 text-sm text-brand-900">
        ✨ <b>AI xulosa:</b> Shanba kuni o'yin vaqti eng yuqori. Dam olish kunlari uchun alohida limit qo'yish tavsiya etiladi.
      </div>
    </div>
  )
}

function PMore() {
  const { s, setSetting } = useStore()
  const rows: { i: typeof Globe; l: string; d: string }[] = [
    { i: Globe, l: 'Veb-filtr', d: '9 toifa yopiq · SafeSearch' },
    { i: Gift, l: 'Vazifa va mukofotlar', d: '5 vazifa · do\'kon' },
    { i: ShieldCheck, l: 'Qurilmalar va himoya', d: 'Anti-tamper yoqilgan' },
    { i: Bell, l: 'Bildirishnomalar', d: 'Push · Telegram bot' },
  ]
  return (
    <div className="pt-2">
      <h2 className="text-2xl font-bold text-slate-900">Ko'proq</h2>
      <div className="mt-4 overflow-hidden rounded-3xl bg-white shadow-sm ring-1 ring-slate-100">
        {rows.map((r) => {
          const I = r.i
          return (
            <div key={r.l} className="flex items-center gap-3 border-b border-slate-100 px-4 py-3.5 last:border-0">
              <span className="grid h-9 w-9 place-items-center rounded-xl bg-brand-50 text-brand-600">
                <I size={18} />
              </span>
              <div className="flex-1">
                <div className="text-sm font-semibold text-slate-800">{r.l}</div>
                <div className="text-xs text-slate-400">{r.d}</div>
              </div>
              <ChevronRight size={18} className="text-slate-300" />
            </div>
          )
        })}
      </div>
      <div className="mt-4 space-y-3 rounded-3xl bg-white p-4 shadow-sm ring-1 ring-slate-100">
        {(
          [
            ['blockVpn', 'VPN/proxy bloklash'],
            ['youtubeRestricted', 'YouTube cheklangan rejim'],
            ['blockNewApps', 'Yangi ilovalar ruxsat bilan'],
            ['antiTamper', 'O\'chirishdan himoya'],
          ] as const
        ).map(([k, l]) => (
          <div key={k} className="flex items-center justify-between text-sm">
            <span className="font-medium text-slate-700">{l}</span>
            <Toggle on={s.settings[k]} onChange={() => setSetting(k, !s.settings[k])} label={l} />
          </div>
        ))}
      </div>
      <div className="mt-4 rounded-3xl bg-gradient-to-br from-brand-600 to-teal-500 p-4 text-white">
        <div className="text-xs opacity-80">Premium · 49 000 so'm/oy</div>
        <div className="font-semibold">Click orqali avtomatik to'lov</div>
      </div>
    </div>
  )
}

/* =========================  BOLA  ========================= */

function ChildApp() {
  const [tab, setTab] = useState<CTab>('home')
  const tabs: { id: CTab; icon: typeof House; l: string }[] = [
    { id: 'home', icon: House, l: 'Mening kunim' },
    { id: 'tasks', icon: Star, l: 'Vazifalar' },
    { id: 'help', icon: Siren, l: 'Yordam' },
  ]
  return (
    <div className="absolute inset-0 -top-12 flex flex-col bg-gradient-to-b from-indigo-950 via-indigo-900 to-violet-900 pt-12 text-white">
      <div key={tab} className="no-scrollbar flex-1 overflow-y-auto px-5 pb-28 animate-fade-up">
        {tab === 'home' && <CHome />}
        {tab === 'tasks' && <CTasks />}
        {tab === 'help' && <CHelp />}
      </div>
      <TabBar tabs={tabs} tab={tab} setTab={setTab} dark />
    </div>
  )
}

function CHome() {
  const { s, addRequest, notify } = useStore()
  const c = s.childrenList[0]
  const left = Math.max(0, c.dailyLimitMin - c.usedTodayMin)
  const apps = (s.apps[c.id] ?? []).filter((a) => a.limitMin && !a.blocked).slice(0, 4)
  return (
    <div className="pt-2">
      <div className="flex items-center gap-3">
        <Avatar emoji={c.avatar} gradient={c.color} size={44} />
        <div>
          <div className="text-xs text-white/60">Salom,</div>
          <div className="text-lg font-bold">{c.name}! 👋</div>
        </div>
        <div className="ml-auto flex items-center gap-1 rounded-full bg-amber-400/20 px-3 py-1.5 text-sm font-bold text-amber-300">
          <Star size={14} className="fill-amber-300" /> {c.stars}
        </div>
      </div>
      <div className="mt-6 grid place-items-center">
        <Ring value={c.usedTodayMin} max={c.dailyLimitMin} size={200} stroke={16} color="#5eead4">
          <div>
            <div className="text-xs text-white/60">Qolgan vaqt</div>
            <div className="text-4xl font-extrabold">{fmt(left)}</div>
            <div className="text-xs text-white/50">bugun</div>
          </div>
        </Ring>
      </div>
      <div className="mt-6 space-y-2">
        {apps.map((a) => (
          <div key={a.id} className="flex items-center gap-3 rounded-2xl bg-white/10 p-3">
            <span className="text-2xl">{a.icon}</span>
            <div className="flex-1">
              <div className="flex justify-between text-sm">
                <span className="font-semibold">{a.name}</span>
                <span className="text-white/60">{fmt(Math.max(0, (a.limitMin ?? 0) - a.usedMin))} qoldi</span>
              </div>
              <div className="mt-1.5 h-1.5 overflow-hidden rounded-full bg-white/15">
                <div className="h-full rounded-full bg-teal-300" style={{ width: `${Math.min(100, (a.usedMin / (a.limitMin ?? 1)) * 100)}%` }} />
              </div>
            </div>
          </div>
        ))}
      </div>
      <button
        onClick={() => {
          addRequest(c.id, 'Brawl Stars', 15, 'Turnirni tugatishim kerak')
          notify('📨 So\'rov onangga yuborildi')
        }}
        className="mt-4 w-full rounded-2xl bg-white py-3.5 font-bold text-indigo-950"
      >
        <Hand size={17} className="mr-1 inline" /> Qo'shimcha vaqt so'rash
      </button>
      <div className="mt-4 rounded-2xl bg-white/5 p-4 text-sm text-white/70 ring-1 ring-white/10">
        <div className="mb-2 font-semibold text-white">📋 Mening qoidalarim</div>
        <ul className="space-y-1.5">
          <li>🌙 Uyqu: 21:30 – 07:00</li>
          <li>✏️ Uy vazifasi: 16:00 – 18:00 (o'yinlar yopiq)</li>
          <li>📚 Ta'lim ilovalari — doim ochiq</li>
        </ul>
      </div>
    </div>
  )
}

function CTasks() {
  const { s, toggleTask, notify } = useStore()
  return (
    <div className="pt-2">
      <h2 className="text-2xl font-bold">Vazifalar</h2>
      <p className="text-sm text-white/60">Bajar — vaqt va yulduz yig'!</p>
      <div className="mt-4 space-y-2">
        {s.tasks.map((t) => (
          <button
            key={t.id}
            onClick={() => {
              toggleTask(t.id)
              if (!t.done) notify(t.needsApproval ? '📸 Rasm yuborildi, ota-ona tasdiqlaydi' : `🎉 +${t.reward} daqiqa!`)
            }}
            className={cn('flex w-full items-center gap-3 rounded-2xl p-3.5 text-left', t.done ? 'bg-teal-400/20 ring-1 ring-teal-300/40' : 'bg-white/10')}
          >
            <span className="text-2xl">{t.icon}</span>
            <span className={cn('flex-1 text-sm font-semibold', t.done && 'line-through opacity-70')}>{t.title}</span>
            <Badge className="bg-amber-300/20 text-amber-200">+{t.reward} daq</Badge>
          </button>
        ))}
      </div>
      <div className="mt-5 rounded-2xl bg-gradient-to-r from-orange-500 to-pink-500 p-4">
        <div className="text-sm font-bold">🔥 4 kunlik seriya!</div>
        <div className="text-xs opacity-90">Yana 3 kun limitdan oshmasang — +100 ⭐</div>
      </div>
    </div>
  )
}

function CHelp() {
  const { notify } = useStore()
  return (
    <div className="pt-2">
      <h2 className="text-2xl font-bold">Yordam</h2>
      <p className="text-sm text-white/60">Qo'rqqan yoki muammoga duch kelgan bo'lsang</p>
      <button onClick={() => notify('🚨 SOS yuborildi! Ota-onangga joylashuving va xabar ketdi')} className="mx-auto mt-8 grid h-44 w-44 place-items-center rounded-full bg-rose-500 shadow-[0_0_0_14px_rgba(244,63,94,.2),0_0_0_28px_rgba(244,63,94,.1)]">
        <div className="text-center">
          <Siren size={42} className="mx-auto" />
          <div className="mt-1 text-2xl font-extrabold">SOS</div>
          <div className="text-[11px] opacity-80">3 soniya bosib turing</div>
        </div>
      </button>
      <div className="mt-10 space-y-2">
        {[
          ['📞', 'Onamga qo\'ng\'iroq'],
          ['📞', 'Otamga qo\'ng\'iroq'],
          ['💬', 'Kimdir meni bezovta qilyapti'],
          ['🆘', 'Favqulodda xizmat: 112'],
        ].map(([i, l]) => (
          <button key={l} onClick={() => notify(`${i} ${l}`)} className="flex w-full items-center gap-3 rounded-2xl bg-white/10 p-3.5 text-left text-sm font-semibold">
            <span className="text-xl">{i}</span>
            {l}
          </button>
        ))}
      </div>
    </div>
  )
}
