import { Check, Users } from 'lucide-react'
import { Badge, Card, SectionTitle, Segmented, Toggle, cn } from '../components/ui'
import { useStore, type Lang } from '../store'
import type { SectionProps } from './types'

const plans = [
  { n: 'Bepul', p: '0', per: 'so\'m', f: ['1 bola, 1 qurilma', 'Veb-filtr (asosiy toifalar)', 'Kunlik limit', 'Haftalik hisobot'], cur: false },
  { n: 'Oila', p: '29 000', per: 'so\'m / oy', f: ['3 bola, 10 qurilma', 'Ilova va o\'yin limitlari', 'Joylashuv + SOS', 'Vazifa-mukofot tizimi', 'Anti-tamper himoya'], cur: false },
  { n: 'Premium', p: '49 000', per: 'so\'m / oy', f: ['5 bola, cheksiz qurilma', 'AI kontent va chat xavfi tahlili', 'Telegram bot hisobotlari', '24/7 o\'zbek tilida yordam', 'Uy routeri (DNS) himoyasi'], cur: true },
]

export default function SettingsSection(_: SectionProps) {
  const { s, setSetting, reset, notify } = useStore()
  return (
    <div className="mx-auto max-w-6xl">
      <SectionTitle title="Sozlamalar" subtitle="Oila, til, obuna va maxfiylik" />
      <div className="grid gap-5 lg:grid-cols-3">
        <Card className="p-5">
          <h3 className="font-semibold text-slate-900">Til / Язык / Language</h3>
          <Segmented
            className="mt-3"
            value={s.settings.lang}
            onChange={(v: Lang) => {
              setSetting('lang', v)
              notify(v === 'uz' ? 'Til: O\'zbekcha' : v === 'ru' ? 'Язык: Русский' : 'Language: English')
            }}
            options={[
              { value: 'uz', label: 'O\'zbekcha' },
              { value: 'ru', label: 'Русский' },
              { value: 'en', label: 'English' },
            ]}
          />
          <p className="mt-2 text-xs text-slate-400">Bola ilovasi ham o'z tilida — lotin va kirill yozuvi qo'llab-quvvatlanadi.</p>
          <h3 className="mt-6 font-semibold text-slate-900">Bildirishnomalar</h3>
          <div className="mt-3 space-y-3">
            <Line label="Telegram bot orqali" on={s.settings.weeklyReportTelegram} onChange={() => setSetting('weeklyReportTelegram', !s.settings.weeklyReportTelegram)} />
            <Line label="Push (telefon)" on onChange={() => {}} />
            <Line label="SMS (faqat SOS)" on onChange={() => {}} />
          </div>
        </Card>

        <Card className="p-5">
          <div className="flex items-center justify-between">
            <h3 className="font-semibold text-slate-900">Oila a'zolari</h3>
            <Users size={18} className="text-slate-400" />
          </div>
          <div className="mt-3 space-y-2">
            {[
              { n: 'Dilnoza', r: 'Ona · Administrator', i: 'D' },
              { n: 'Sardor', r: 'Ota · Administrator', i: 'S' },
              { n: 'Buvijon', r: 'Faqat ko\'rish va joylashuv', i: 'B' },
            ].map((m) => (
              <div key={m.n} className="flex items-center gap-3 rounded-xl bg-slate-50 p-3">
                <div className="grid h-9 w-9 place-items-center rounded-full bg-slate-800 text-sm font-bold text-white">{m.i}</div>
                <div>
                  <div className="text-sm font-semibold text-slate-800">{m.n}</div>
                  <div className="text-xs text-slate-400">{m.r}</div>
                </div>
              </div>
            ))}
          </div>
          <button className="mt-3 w-full rounded-xl border border-dashed border-slate-300 py-2 text-sm font-semibold text-slate-500">+ Taklif qilish</button>
        </Card>

        <Card className="p-5">
          <h3 className="font-semibold text-slate-900">Maxfiylik va xavfsizlik</h3>
          <ul className="mt-3 space-y-2.5 text-sm text-slate-600">
            {[
              'Xabarlar matni serverga yuborilmaydi — AI tahlil qurilmada',
              'Ma\'lumotlar shifrlangan (AES-256, TLS 1.3)',
              '16+ yoshda bola o\'zi nimalar kuzatilayotganini ko\'radi',
              'Ota-ona hisobiga 2FA (SMS / Telegram)',
              'Hisobni va barcha ma\'lumotlarni 1 tugmada o\'chirish',
            ].map((t) => (
              <li key={t} className="flex gap-2">
                <Check size={16} className="mt-0.5 shrink-0 text-emerald-500" />
                {t}
              </li>
            ))}
          </ul>
          <button onClick={reset} className="mt-4 w-full rounded-xl bg-slate-100 py-2 text-sm font-semibold text-slate-600 hover:bg-slate-200">
            Demo ma'lumotlarini tiklash
          </button>
        </Card>
      </div>

      <h3 className="mb-3 mt-8 text-lg font-bold text-slate-900">Obuna</h3>
      <div className="grid gap-5 md:grid-cols-3">
        {plans.map((p) => (
          <Card key={p.n} className={cn('relative p-6', p.cur && 'ring-2 ring-brand-500')}>
            {p.cur && <Badge tone="brand" className="absolute right-4 top-4">Joriy tarif</Badge>}
            <div className="font-semibold text-slate-500">{p.n}</div>
            <div className="mt-1 text-3xl font-extrabold text-slate-900">
              {p.p} <span className="text-sm font-medium text-slate-400">{p.per}</span>
            </div>
            <ul className="mt-4 space-y-2 text-sm text-slate-600">
              {p.f.map((f) => (
                <li key={f} className="flex gap-2">
                  <Check size={16} className="mt-0.5 shrink-0 text-brand-500" /> {f}
                </li>
              ))}
            </ul>
          </Card>
        ))}
      </div>
      <div className="mt-4 flex flex-wrap items-center gap-3 text-sm text-slate-500">
        To'lov usullari:
        {['Click', 'Payme', 'Uzum', 'Humo', 'Uzcard', 'Visa'].map((x) => (
          <span key={x} className="rounded-lg bg-white px-3 py-1 font-semibold text-slate-700 ring-1 ring-slate-200">
            {x}
          </span>
        ))}
        <span className="text-xs">· Yillik to'lovda 2 oy bepul</span>
      </div>
    </div>
  )
}

function Line({ label, on, onChange }: { label: string; on: boolean; onChange: () => void }) {
  return (
    <div className="flex items-center justify-between text-sm">
      <span className="text-slate-700">{label}</span>
      <Toggle size="sm" on={on} onChange={onChange} label={label} />
    </div>
  )
}
