import { useState } from 'react'
import { CheckCircle2, Download, KeyRound, Lock, ShieldCheck, TriangleAlert } from 'lucide-react'
import { Badge, Card, SectionTitle, Toggle, cn } from '../components/ui'
import { useStore } from '../store'
import type { SectionProps } from './types'
import { DeviceIcon, deviceLabel } from './shared'

const tamper = [
  { t: 'O\'chirib tashlashdan himoya', d: 'Android: Device Admin/Device Owner · Windows: tizim xizmati + PIN · macOS: MDM profil · iOS: Screen Time paroli' },
  { t: 'VPN / proxy / DNS almashtirish', d: 'Mahalliy filtr har doim ustun; begona VPN ulanishi bloklanadi va sizga xabar keladi' },
  { t: 'Soat/sanani o\'zgartirish', d: 'Vaqt serverdan olinadi — soatni orqaga surish limitni tiklamaydi' },
  { t: 'Xavfsiz rejim / Safe Mode', d: 'Windows Safe Mode va Android Safe Mode da ham agent ishga tushadi' },
  { t: 'Yangi foydalanuvchi / mehmon hisob', d: 'Windows\'da yangi akkaunt yaratish va Guest rejim yopiq' },
  { t: 'Inkognito va boshqa brauzerlar', d: 'Filtr tarmoq darajasida — barcha brauzerlar va ilova ichidagi brauzerlar uchun ishlaydi' },
  { t: 'Agent o\'chsa — signal', d: 'Agent 10 daqiqa jim bo\'lsa yoki internet uzilsa — offline qoidalar ishlayveradi' },
]

const steps = [
  { t: 'Bola qurilmasiga Qalqon Kids ni o\'rnating', d: 'qalqon.uz/kids yoki QR kod orqali' },
  { t: '6 xonali kodni kiriting', d: 'Qurilma oilangizga avtomatik bog\'lanadi' },
  { t: 'Ruxsatlarni bering (2 daqiqa)', d: 'Ilova har bir qadamni rasm bilan ko\'rsatadi' },
  { t: 'Tayyor! Profil yoshga qarab avtomatik sozlanadi', d: 'Keyinchalik istalgan qoidani o\'zgartirasiz' },
]

export default function DevicesSection({ child }: SectionProps) {
  const { s, setSetting, notify } = useStore()
  const [code] = useState('482 913')
  return (
    <div className="mx-auto max-w-6xl">
      <SectionTitle title="Qurilmalar va himoya" subtitle="Bolalar chetlab o'tolmaydigan himoya — bozordagi eng katta muammoni hal qilamiz" />
      <div className="grid gap-5 lg:grid-cols-3">
        <Card className="p-5 lg:col-span-2">
          <h3 className="font-semibold text-slate-900">{child.name}ning qurilmalari</h3>
          <div className="mt-4 grid gap-3 sm:grid-cols-2">
            {child.devices.map((d) => (
              <div key={d.id} className="rounded-xl border border-slate-200 p-4">
                <div className="flex items-center gap-3">
                  <div className="grid h-11 w-11 place-items-center rounded-xl bg-slate-100 text-slate-600">
                    <DeviceIcon kind={d.kind} size={20} />
                  </div>
                  <div className="flex-1">
                    <div className="text-sm font-semibold text-slate-800">{d.name}</div>
                    <div className="text-xs text-slate-400">
                      {deviceLabel[d.kind]} · agent v{d.agentVersion}
                    </div>
                  </div>
                </div>
                <div className="mt-3 flex items-center justify-between">
                  {d.protection === 'full' ? (
                    <Badge tone="green">
                      <ShieldCheck size={12} /> To'liq himoya
                    </Badge>
                  ) : (
                    <Badge tone="amber">
                      <TriangleAlert size={12} /> Screen Time paroli o'rnatilmagan
                    </Badge>
                  )}
                  <span className={cn('text-xs', d.online ? 'text-emerald-600' : 'text-slate-400')}>{d.online ? '● onlayn' : d.lastSeen}</span>
                </div>
                {d.protection !== 'full' && (
                  <button onClick={() => notify('📲 Qo\'llanma iPhone\'ga yuborildi')} className="mt-3 w-full rounded-lg bg-amber-500 py-2 text-xs font-bold text-white">
                    1 daqiqada tuzatish
                  </button>
                )}
              </div>
            ))}
          </div>

          <h3 className="mt-6 font-semibold text-slate-900">Chetlab o'tishdan himoya</h3>
          <div className="mt-3 flex items-center gap-3 rounded-xl bg-brand-50 p-4">
            <Lock className="text-brand-600" />
            <div className="flex-1 text-sm">
              <div className="font-semibold text-slate-900">Anti-tamper rejimi</div>
              <div className="text-slate-500">Quyidagi barcha himoyalarni yoqadi</div>
            </div>
            <Toggle on={s.settings.antiTamper} onChange={() => setSetting('antiTamper', !s.settings.antiTamper)} />
          </div>
          <div className="mt-3 grid gap-2 sm:grid-cols-2">
            {tamper.map((t) => (
              <div key={t.t} className="flex gap-2.5 rounded-xl border border-slate-100 p-3">
                <CheckCircle2 size={18} className={s.settings.antiTamper ? 'shrink-0 text-emerald-500' : 'shrink-0 text-slate-300'} />
                <div>
                  <div className="text-sm font-semibold text-slate-800">{t.t}</div>
                  <div className="text-xs text-slate-500">{t.d}</div>
                </div>
              </div>
            ))}
          </div>
        </Card>

        <Card className="p-5">
          <h3 className="font-semibold text-slate-900">Yangi qurilma qo'shish</h3>
          <div className="mt-4 grid place-items-center rounded-2xl bg-slate-50 p-5">
            <QrMock />
            <div className="mt-3 text-xs text-slate-400">yoki kodni kiriting</div>
            <div className="mt-1 font-mono text-3xl font-extrabold tracking-widest text-slate-900">{code}</div>
            <div className="text-[11px] text-slate-400">10 daqiqa amal qiladi</div>
          </div>
          <ol className="mt-4 space-y-3">
            {steps.map((st, i) => (
              <li key={i} className="flex gap-3">
                <span className="grid h-6 w-6 shrink-0 place-items-center rounded-full bg-brand-600 text-xs font-bold text-white">{i + 1}</span>
                <div>
                  <div className="text-sm font-semibold text-slate-800">{st.t}</div>
                  <div className="text-xs text-slate-500">{st.d}</div>
                </div>
              </li>
            ))}
          </ol>
          <div className="mt-4 grid grid-cols-2 gap-2 text-xs font-semibold">
            {['Windows', 'macOS', 'Android', 'iOS / iPadOS'].map((p) => (
              <button key={p} onClick={() => notify(`⬇️ ${p} uchun o'rnatuvchi (demo)`)} className="flex items-center justify-center gap-1 rounded-lg border border-slate-200 py-2 text-slate-600 hover:bg-slate-50">
                <Download size={13} /> {p}
              </button>
            ))}
          </div>
          <div className="mt-4 flex gap-2 rounded-xl bg-slate-50 p-3 text-xs text-slate-500">
            <KeyRound size={16} className="shrink-0" />
            Ota-ona PIN-kodi bilan bola qurilmasida ham vaqtincha sozlamalarni ochish mumkin (offline ham).
          </div>
        </Card>
      </div>
    </div>
  )
}

function QrMock() {
  // deterministik "QR" naqsh
  const n = 21
  const cells: boolean[] = []
  let x = 7
  for (let i = 0; i < n * n; i++) {
    x = (x * 1103515245 + 12345) & 0x7fffffff
    cells.push(x % 3 === 0)
  }
  const finder = (r: number, c: number) => {
    const inBox = (r0: number, c0: number) => r >= r0 && r < r0 + 7 && c >= c0 && c < c0 + 7
    const box = inBox(0, 0) ? [0, 0] : inBox(0, n - 7) ? [0, n - 7] : inBox(n - 7, 0) ? [n - 7, 0] : null
    if (!box) return null
    const rr = r - box[0]
    const cc = c - box[1]
    return rr === 0 || rr === 6 || cc === 0 || cc === 6 || (rr >= 2 && rr <= 4 && cc >= 2 && cc <= 4)
  }
  return (
    <div className="grid rounded-xl bg-white p-3 shadow-sm" style={{ gridTemplateColumns: `repeat(${n}, 7px)` }}>
      {cells.map((v, i) => {
        const r = Math.floor(i / n)
        const c = i % n
        const f = finder(r, c)
        const on = f === null ? v : f
        return <div key={i} className={on ? 'h-[7px] w-[7px] bg-slate-900' : 'h-[7px] w-[7px]'} />
      })}
    </div>
  )
}
