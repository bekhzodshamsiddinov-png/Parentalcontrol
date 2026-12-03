import { useState } from 'react'
import { Link } from 'react-router-dom'
import {
  Bell,
  CalendarClock,
  ChartColumn,
  Gamepad2,
  Gift,
  Globe,
  LayoutDashboard,
  MapPin,
  Monitor,
  Search,
  Settings,
  ShieldCheck,
  Smartphone,
} from 'lucide-react'
import { Avatar, Logo, Toast, cn } from '../components/ui'
import { useStore } from '../store'
import Dashboard from './Dashboard'
import AppsSection from './AppsSection'
import WebSection from './WebSection'
import ScheduleSection from './ScheduleSection'
import LocationSection from './LocationSection'
import RewardsSection from './RewardsSection'
import ReportsSection from './ReportsSection'
import AlertsSection from './AlertsSection'
import DevicesSection from './DevicesSection'
import SettingsSection from './SettingsSection'
import ChildPcSection from './ChildPcSection'

export type SectionId =
  | 'dashboard'
  | 'apps'
  | 'web'
  | 'schedule'
  | 'location'
  | 'rewards'
  | 'reports'
  | 'alerts'
  | 'devices'
  | 'settings'
  | 'childpc'

const nav: { id: SectionId; label: string; icon: typeof Bell; group?: string }[] = [
  { id: 'dashboard', label: 'Bosh sahifa', icon: LayoutDashboard },
  { id: 'apps', label: 'Ilovalar va o\'yinlar', icon: Gamepad2, group: 'Nazorat' },
  { id: 'web', label: 'Veb-filtr', icon: Globe },
  { id: 'schedule', label: 'Jadval va limitlar', icon: CalendarClock },
  { id: 'location', label: 'Joylashuv', icon: MapPin },
  { id: 'rewards', label: 'Vazifa va mukofotlar', icon: Gift, group: 'Oila' },
  { id: 'reports', label: 'Hisobotlar', icon: ChartColumn },
  { id: 'alerts', label: 'Ogohlantirishlar', icon: Bell },
  { id: 'devices', label: 'Qurilmalar va himoya', icon: ShieldCheck, group: 'Tizim' },
  { id: 'settings', label: 'Sozlamalar', icon: Settings },
  { id: 'childpc', label: 'Bola kompyuterida', icon: Monitor, group: 'Demo' },
]

export default function DesktopApp() {
  const { s } = useStore()
  const [section, setSection] = useState<SectionId>('dashboard')
  const [childId, setChildId] = useState(s.childrenList[0].id)
  const child = s.childrenList.find((c) => c.id === childId) ?? s.childrenList[0]
  const alertCount = s.alerts.filter((a) => a.level !== 'info').length + s.requests.length

  const props = { child, childId, setChildId, go: setSection }

  return (
    <div className="flex h-full min-h-[640px] flex-col bg-slate-100">
      {/* OS oyna sarlavhasi (desktop ilova taassuroti) */}
      <div className="flex h-9 shrink-0 items-center justify-between border-b border-slate-200 bg-white/80 px-3 backdrop-blur">
        <div className="flex items-center gap-2">
          <span className="h-3 w-3 rounded-full bg-rose-400" />
          <span className="h-3 w-3 rounded-full bg-amber-400" />
          <span className="h-3 w-3 rounded-full bg-emerald-400" />
          <span className="ml-3 text-xs font-medium text-slate-500">Qalqon — Ota-ona paneli · Windows / macOS</span>
        </div>
        <div className="flex items-center gap-3 text-xs">
          <Link to="/mobile" className="flex items-center gap-1 font-medium text-slate-500 hover:text-brand-600">
            <Smartphone size={13} /> Mobil versiya
          </Link>
          <Link to="/" className="font-medium text-slate-500 hover:text-brand-600">
            Bosh sahifa ↗
          </Link>
        </div>
      </div>

      <div className="flex min-h-0 flex-1">
        {/* Sidebar */}
        <aside className="hidden w-64 shrink-0 flex-col border-r border-slate-200 bg-white md:flex">
          <div className="px-5 pb-3 pt-5">
            <Logo />
          </div>
          <nav className="scroll-thin flex-1 overflow-y-auto px-3 pb-4">
            {nav.map((n) => {
              const Icon = n.icon
              const active = section === n.id
              return (
                <div key={n.id}>
                  {n.group && <div className="mb-1 mt-4 px-3 text-[10px] font-bold uppercase tracking-wider text-slate-400">{n.group}</div>}
                  <button
                    onClick={() => setSection(n.id)}
                    className={cn(
                      'group flex w-full items-center gap-3 rounded-xl px-3 py-2 text-sm font-medium transition',
                      active ? 'bg-brand-50 text-brand-700' : 'text-slate-600 hover:bg-slate-50 hover:text-slate-900',
                    )}
                  >
                    <Icon size={18} className={active ? 'text-brand-600' : 'text-slate-400 group-hover:text-slate-600'} />
                    <span className="flex-1 text-left">{n.label}</span>
                    {n.id === 'alerts' && alertCount > 0 && <span className="rounded-full bg-rose-500 px-1.5 text-[10px] font-bold text-white">{alertCount}</span>}
                  </button>
                </div>
              )
            })}
          </nav>
          <div className="m-3 rounded-2xl bg-gradient-to-br from-brand-600 to-teal-500 p-4 text-white">
            <div className="text-xs font-semibold opacity-80">Oila tarifi · Premium</div>
            <div className="mt-1 text-sm font-bold">5 tagacha bola, cheksiz qurilma</div>
            <div className="mt-2 text-[11px] opacity-80">Keyingi to'lov: 03.01.2027 · Click</div>
          </div>
        </aside>

        {/* Main */}
        <div className="flex min-w-0 flex-1 flex-col">
          <header className="flex h-16 shrink-0 items-center gap-4 border-b border-slate-200 bg-white px-4 lg:px-8">
            <div className="flex items-center gap-1.5 overflow-x-auto no-scrollbar">
              {s.childrenList.map((c) => (
                <button
                  key={c.id}
                  onClick={() => setChildId(c.id)}
                  className={cn(
                    'flex shrink-0 items-center gap-2 rounded-full border py-1 pl-1 pr-3 text-sm font-semibold transition',
                    c.id === childId ? 'border-brand-300 bg-brand-50 text-brand-800' : 'border-transparent text-slate-500 hover:bg-slate-50',
                  )}
                >
                  <Avatar emoji={c.avatar} gradient={c.color} size={28} />
                  {c.name}
                  {s.paused[c.id] && <span className="text-[10px] text-amber-600">⏸</span>}
                </button>
              ))}
              <button onClick={() => setSection('devices')} className="ml-1 shrink-0 rounded-full border border-dashed border-slate-300 px-3 py-1 text-sm font-medium text-slate-500 hover:border-brand-400 hover:text-brand-600">
                + Bola qo'shish
              </button>
            </div>
            <div className="ml-auto hidden items-center gap-2 rounded-xl bg-slate-100 px-3 py-2 text-sm text-slate-400 lg:flex lg:w-72">
              <Search size={16} className="shrink-0" /> <span className="truncate">Qidirish…</span>
              <kbd className="ml-auto whitespace-nowrap rounded bg-white px-1.5 text-[10px] font-semibold text-slate-400 shadow-sm">Ctrl K</kbd>
            </div>
            <button onClick={() => setSection('alerts')} className="relative grid h-10 w-10 shrink-0 place-items-center rounded-xl text-slate-500 hover:bg-slate-100">
              <Bell size={20} />
              {alertCount > 0 && <span className="absolute right-2 top-2 h-2 w-2 rounded-full bg-rose-500" />}
            </button>
            <div className="hidden shrink-0 items-center gap-2 sm:flex">
              <div className="grid h-9 w-9 place-items-center rounded-full bg-slate-900 text-sm font-bold text-white">D</div>
              <div className="text-xs leading-tight">
                <div className="font-semibold text-slate-800">Dilnoza (ona)</div>
                <div className="text-slate-400">Administrator</div>
              </div>
            </div>
          </header>

          {/* Mobil uchun gorizontal nav */}
          <div className="flex gap-1 overflow-x-auto border-b border-slate-200 bg-white px-3 py-2 no-scrollbar md:hidden">
            {nav.map((n) => (
              <button key={n.id} onClick={() => setSection(n.id)} className={cn('shrink-0 rounded-lg px-3 py-1.5 text-xs font-semibold', section === n.id ? 'bg-brand-50 text-brand-700' : 'text-slate-500')}>
                {n.label}
              </button>
            ))}
          </div>

          <main key={section + childId} className="scroll-thin min-h-0 flex-1 overflow-y-auto px-4 py-6 lg:px-8 animate-fade-up">
            {section === 'dashboard' && <Dashboard {...props} />}
            {section === 'apps' && <AppsSection {...props} />}
            {section === 'web' && <WebSection {...props} />}
            {section === 'schedule' && <ScheduleSection {...props} />}
            {section === 'location' && <LocationSection {...props} />}
            {section === 'rewards' && <RewardsSection {...props} />}
            {section === 'reports' && <ReportsSection {...props} />}
            {section === 'alerts' && <AlertsSection {...props} />}
            {section === 'devices' && <DevicesSection {...props} />}
            {section === 'settings' && <SettingsSection {...props} />}
            {section === 'childpc' && <ChildPcSection {...props} />}
          </main>
        </div>
      </div>
      <Toast />
    </div>
  )
}
