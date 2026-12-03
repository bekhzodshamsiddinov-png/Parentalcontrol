import { Navigation, Phone, Plus, Siren } from 'lucide-react'
import { Avatar, Badge, Card, SectionTitle } from '../components/ui'
import { places } from '../data'
import { useStore } from '../store'
import type { SectionProps } from './types'

export function MapMock({ avatar, gradient, height = 380 }: { avatar: string; gradient: string; height?: number }) {
  return (
    <div className="relative overflow-hidden rounded-2xl bg-[#e8eef3]" style={{ height }}>
      <svg className="absolute inset-0 h-full w-full" preserveAspectRatio="xMidYMid slice" viewBox="0 0 800 400">
        <rect width="800" height="400" fill="#eaf0ec" />
        <path d="M0 260 C 200 220, 300 320, 520 260 S 760 200, 800 220 L800 400 L0 400Z" fill="#dbe8f5" />
        <rect x="560" y="40" width="160" height="110" rx="16" fill="#d5ecd8" />
        <rect x="60" y="60" width="120" height="80" rx="14" fill="#d5ecd8" />
        {[90, 190, 300, 420].map((y) => (
          <line key={y} x1="0" x2="800" y1={y} y2={y - 30} stroke="#fff" strokeWidth="10" />
        ))}
        {[120, 260, 420, 600].map((x) => (
          <line key={x} x1={x} x2={x + 40} y1="0" y2="400" stroke="#fff" strokeWidth="10" />
        ))}
        <path d="M150 330 L 280 250 L 430 210 L 470 140" stroke="#6366f1" strokeWidth="5" fill="none" strokeDasharray="10 8" strokeLinecap="round" />
        <circle cx="150" cy="330" r="60" fill="#14b8a6" opacity=".12" stroke="#14b8a6" strokeDasharray="6 6" />
        <circle cx="470" cy="140" r="70" fill="#6366f1" opacity=".12" stroke="#6366f1" strokeDasharray="6 6" />
        <text x="150" y="335" textAnchor="middle" fontSize="26">🏠</text>
        <text x="650" y="105" textAnchor="middle" fontSize="26">⚽</text>
      </svg>
      <div className="absolute" style={{ left: '58.75%', top: '35%', transform: 'translate(-50%,-50%)' }}>
        <span className="pulse-ring absolute inset-0 rounded-full bg-brand-500" />
        <div className="relative rounded-full ring-4 ring-white">
          <Avatar emoji={avatar} gradient={gradient} size={44} />
        </div>
      </div>
    </div>
  )
}

export default function LocationSection({ child }: SectionProps) {
  const { notify } = useStore()
  return (
    <div className="mx-auto max-w-6xl">
      <SectionTitle title="Joylashuv" subtitle="Real vaqtli joylashuv, xavfsiz hududlar va SOS" />
      <div className="grid gap-5 lg:grid-cols-3">
        <Card className="overflow-hidden p-2 lg:col-span-2">
          <MapMock avatar={child.avatar} gradient={child.color} />
          <div className="flex flex-wrap items-center gap-3 p-3">
            <div className="flex-1">
              <div className="font-semibold text-slate-900">{child.name} · 42-maktab</div>
              <div className="text-xs text-slate-400">Amir Temur ko'chasi · 2 daqiqa oldin yangilandi · aniqlik 12 m</div>
            </div>
            <button onClick={() => notify('📍 Joylashuv yangilandi')} className="flex items-center gap-1.5 rounded-lg border border-slate-200 px-3 py-2 text-sm font-semibold text-slate-600 hover:bg-slate-50">
              <Navigation size={15} /> Yangilash
            </button>
            <button onClick={() => notify(`📞 ${child.name}ga qo'ng'iroq…`)} className="flex items-center gap-1.5 rounded-lg bg-brand-600 px-3 py-2 text-sm font-semibold text-white">
              <Phone size={15} /> Qo'ng'iroq
            </button>
          </div>
        </Card>
        <div className="space-y-5">
          <Card className="p-5">
            <div className="flex items-center justify-between">
              <h3 className="font-semibold text-slate-900">Xavfsiz hududlar</h3>
              <button className="grid h-8 w-8 place-items-center rounded-lg bg-slate-100 text-slate-600">
                <Plus size={16} />
              </button>
            </div>
            <div className="mt-3 space-y-2">
              {places.map((p) => (
                <div key={p.id} className="flex items-center gap-3 rounded-xl bg-slate-50 p-3">
                  <span className="text-xl">{p.icon}</span>
                  <div className="flex-1">
                    <div className="text-sm font-semibold text-slate-800">{p.name}</div>
                    <div className="text-xs text-slate-400">
                      {p.addr} · {p.radius} m
                    </div>
                  </div>
                  <Badge tone="teal">Kirish/chiqish</Badge>
                </div>
              ))}
            </div>
          </Card>
          <Card className="p-5">
            <h3 className="font-semibold text-slate-900">Bugungi yo'l</h3>
            <ol className="mt-3 space-y-3 border-l-2 border-dashed border-slate-200 pl-4 text-sm">
              <li><b className="text-slate-800">07:41</b> <span className="text-slate-500">Uydan chiqdi</span></li>
              <li><b className="text-slate-800">07:58</b> <span className="text-slate-500">42-maktabga yetib keldi</span></li>
              <li><b className="text-slate-800">13:35</b> <span className="text-slate-400">Kutilmoqda: maktabdan chiqish</span></li>
            </ol>
          </Card>
          <div className="flex items-center gap-3 rounded-2xl bg-rose-50 p-4 text-sm text-rose-800 ring-1 ring-rose-200">
            <Siren size={22} />
            <div>
              <b>SOS tugmasi faol.</b> Bola 3 marta yon tugmani bossa — joylashuv, audio yozuv va xabar darhol sizga keladi.
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}
