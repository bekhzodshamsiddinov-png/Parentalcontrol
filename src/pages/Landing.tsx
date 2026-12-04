import { Link } from 'react-router-dom'
import { ArrowRight, Check, Download, FileText, Monitor, Smartphone, X } from 'lucide-react'
import { Logo } from '../components/ui'

const pains = [
  { p: 'Bolalar VPN, inkognito yoki o\'chirish orqali aylanib o\'tadi', s: 'Anti-tamper: VPN/DoH blok, o\'chirishdan himoya, server vaqti, Safe Mode himoyasi + darhol signal' },
  { p: 'Telefon va kompyuter limitlari alohida', s: 'Yagona vaqt byudjeti: barcha qurilmalar bitta hisobdan' },
  { p: 'O\'zbek va rus tili yo\'q, chet el kartasi kerak', s: 'O\'zbek (lotin/kirill), rus, ingliz; Click, Payme, Uzum, Humo, Uzcard' },
  { p: 'Limitlar “ishlamay qoladi”, sinxron sekin', s: 'Qoidalar qurilmada saqlanadi — offline ham ishlaydi; push orqali 2 soniyada yangilanadi' },
  { p: 'Bola norozi, ishonch buziladi', s: 'Bola qoidalarni ko\'radi, so\'rov yuboradi, vazifa bajarib vaqt ishlab topadi' },
  { p: 'YouTube Shorts, Telegram, Roblox ichida nazorat yo\'q', s: 'Shorts/Reels limiti, YouTube Restricted, Telegram xavfli kanal va notanish kontakt signali' },
  { p: 'Batareya tez tugaydi', s: 'Geofence asosidagi aqlli joylashuv — GPS faqat kerak bo\'lganda' },
  { p: 'Sozlash murakkab', s: 'QR + 6 xonali kod, yoshga qarab tayyor shablonlar, 3 daqiqada tayyor' },
]

const compare = [
  ['O\'zbek / rus interfeysi', true, false, true, false],
  ['Click / Payme to\'lov', true, false, false, false],
  ['Windows + macOS + Android + iOS', true, true, true, false],
  ['Yagona kross-qurilma limit', true, false, false, false],
  ['VPN aylanib o\'tishdan himoya', true, false, false, false],
  ['Vazifa → vaqt mukofoti', true, false, false, false],
  ['Telegram signal (Telegram bot hisobot)', true, false, false, false],
  ['Bepul tarif', true, false, true, true],
] as const

export default function Landing() {
  return (
    <div className="min-h-full bg-white">
      <header className="sticky top-0 z-40 border-b border-slate-100 bg-white/80 backdrop-blur">
        <div className="mx-auto flex h-16 max-w-6xl items-center justify-between px-5">
          <Logo />
          <nav className="flex items-center gap-1 text-sm font-semibold sm:gap-4">
            <Link to="/research" className="hidden rounded-lg px-3 py-2 text-slate-600 hover:bg-slate-50 sm:block">
              Tadqiqot
            </Link>
            <Link to="/mobile" className="rounded-lg px-3 py-2 text-slate-600 hover:bg-slate-50">
              Mobil
            </Link>
            <Link to="/desktop" className="rounded-xl bg-slate-900 px-4 py-2 text-white hover:bg-slate-800">
              Demo
            </Link>
          </nav>
        </div>
      </header>

      <section className="relative overflow-hidden">
        <div className="absolute inset-0 bg-[radial-gradient(circle_at_20%_0%,#e0e7ff_0,transparent_45%),radial-gradient(circle_at_90%_30%,#ccfbf1_0,transparent_40%)]" />
        <div className="relative mx-auto grid max-w-6xl items-center gap-12 px-5 py-16 lg:grid-cols-2 lg:py-24">
          <div>
            <span className="inline-flex items-center gap-2 rounded-full bg-brand-50 px-3 py-1 text-xs font-bold text-brand-700 ring-1 ring-brand-200">🇺🇿 O'zbekiston oilalari uchun yaratilgan</span>
            <h1 className="mt-5 text-4xl font-extrabold leading-[1.05] tracking-tight text-slate-900 sm:text-6xl">
              Bolangiz raqamli dunyoda{' '}
              <span className="bg-gradient-to-r from-brand-600 to-teal-500 bg-clip-text text-transparent">xavfsiz</span>. Siz esa xotirjam.
            </h1>
            <p className="mt-5 max-w-xl text-lg text-slate-500">
              Qalqon — o'yinlar, saytlar va ekran vaqtini telefon va kompyuterda bitta ilovadan boshqaradigan ota-ona nazorati. Bloklash emas — kelishuv.
            </p>
            <div className="mt-8 flex flex-wrap gap-3">
              <Link to="/desktop" className="flex items-center gap-2 rounded-2xl bg-brand-600 px-6 py-3.5 font-semibold text-white shadow-lg shadow-brand-600/25 hover:bg-brand-700">
                <Monitor size={18} /> Desktop demo
              </Link>
              <Link to="/mobile" className="flex items-center gap-2 rounded-2xl bg-white px-6 py-3.5 font-semibold text-slate-800 ring-1 ring-slate-200 hover:bg-slate-50">
                <Smartphone size={18} /> Mobil demo
              </Link>
              <a href="https://github.com/bekhzodshamsiddinov-png/Parentalcontrol/releases/download/agent-latest/Qalqon-Setup.exe" className="flex items-center gap-2 rounded-2xl bg-emerald-600 px-6 py-3.5 font-semibold text-white shadow-lg shadow-emerald-600/25 hover:bg-emerald-700">
                <Download size={18} /> Windows uchun yuklab olish (beta)
              </a>
            </div>
            <div className="mt-6 flex flex-wrap gap-x-5 gap-y-2 text-sm text-slate-500">
              {['Windows', 'macOS', 'Android', 'iOS'].map((p) => (
                <span key={p} className="flex items-center gap-1.5">
                  <Check size={15} className="text-teal-500" /> {p}
                </span>
              ))}
            </div>
          </div>
          <div className="relative">
            <div className="rounded-3xl bg-slate-900 p-2 shadow-2xl">
              <div className="rounded-2xl bg-white p-5">
                <div className="flex items-center gap-3">
                  <div className="grid h-12 w-12 place-items-center rounded-full bg-gradient-to-br from-indigo-500 to-violet-500 text-2xl">🧑‍🚀</div>
                  <div>
                    <div className="font-bold text-slate-900">Aziz, 12 yosh</div>
                    <div className="text-xs text-slate-400">2 qurilma · himoyada</div>
                  </div>
                  <span className="ml-auto rounded-full bg-emerald-50 px-2.5 py-1 text-xs font-bold text-emerald-700">● Onlayn</span>
                </div>
                <div className="mt-5 grid grid-cols-3 gap-3 text-center">
                  {[
                    ['2s 14d', 'bugun'],
                    ['46 daq', 'qoldi'],
                    ['7', 'bloklandi'],
                  ].map(([a, b]) => (
                    <div key={b} className="rounded-xl bg-slate-50 py-3">
                      <div className="text-lg font-extrabold text-slate-900">{a}</div>
                      <div className="text-[11px] text-slate-400">{b}</div>
                    </div>
                  ))}
                </div>
                <div className="mt-4 rounded-xl bg-brand-50 p-3 text-sm">
                  <b className="text-brand-800">So'rov:</b> <span className="text-slate-600">Brawl Stars +15 daq — “Turnirni tugatishim kerak 🙏”</span>
                  <div className="mt-2 flex gap-2">
                    <span className="flex-1 rounded-lg bg-brand-600 py-1.5 text-center text-xs font-bold text-white">Ruxsat</span>
                    <span className="flex-1 rounded-lg bg-white py-1.5 text-center text-xs font-bold text-slate-600 ring-1 ring-slate-200">Rad</span>
                  </div>
                </div>
              </div>
            </div>
            <div className="absolute -bottom-14 -left-4 hidden rounded-2xl bg-white p-4 shadow-xl ring-1 ring-slate-100 sm:block">
              <div className="text-xs font-bold text-rose-600">🛡️ VPN o'rnatishga urinish bloklandi</div>
              <div className="text-[11px] text-slate-400">Jasur · iPhone 13 · 12 daq oldin</div>
            </div>
          </div>
        </div>
      </section>

      <section className="bg-slate-50 py-20">
        <div className="mx-auto max-w-6xl px-5">
          <h2 className="text-center text-3xl font-extrabold tracking-tight text-slate-900">17 ta raqobatchini o'rgandik. Mana ota-onalarning asosiy shikoyatlari va bizning yechimimiz</h2>
          <p className="mx-auto mt-3 max-w-2xl text-center text-slate-500">Qustodio, Bark, Kaspersky Safe Kids, Google Family Link, Apple Screen Time, Norton, Net Nanny va boshqalarning minglab sharhlari asosida</p>
          <div className="mt-12 grid gap-4 md:grid-cols-2">
            {pains.map((x) => (
              <div key={x.p} className="rounded-2xl bg-white p-5 ring-1 ring-slate-200">
                <div className="flex gap-2 text-sm text-rose-600">
                  <X size={18} className="shrink-0" /> <span className="font-medium">{x.p}</span>
                </div>
                <div className="mt-2 flex gap-2 text-sm text-slate-700">
                  <Check size={18} className="shrink-0 text-emerald-500" /> <span>{x.s}</span>
                </div>
              </div>
            ))}
          </div>
          <div className="mt-8 text-center">
            <Link to="/research" className="inline-flex items-center gap-2 font-semibold text-brand-600 hover:underline">
              <FileText size={16} /> To'liq tadqiqot hisobotini o'qish <ArrowRight size={16} />
            </Link>
          </div>
        </div>
      </section>

      <section className="py-20">
        <div className="mx-auto max-w-4xl px-5">
          <h2 className="text-center text-3xl font-extrabold tracking-tight text-slate-900">Taqqoslash</h2>
          <div className="mt-8 overflow-x-auto rounded-2xl ring-1 ring-slate-200">
            <table className="w-full min-w-[560px] text-sm">
              <thead className="bg-slate-50 text-left text-xs uppercase tracking-wider text-slate-500">
                <tr>
                  <th className="p-4">Imkoniyat</th>
                  <th className="p-4 text-brand-700">Qalqon</th>
                  <th className="p-4">Qustodio</th>
                  <th className="p-4">Kaspersky Safe Kids</th>
                  <th className="p-4">Family Link</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {compare.map(([f, ...v]) => (
                  <tr key={f}>
                    <td className="p-4 font-medium text-slate-700">{f}</td>
                    {v.map((b, i) => (
                      <td key={i} className={i === 0 ? 'bg-brand-50/50 p-4' : 'p-4'}>
                        {b ? <Check size={18} className="text-emerald-500" /> : <X size={18} className="text-slate-300" />}
                      </td>
                    ))}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <p className="mt-3 text-center text-xs text-slate-400">Raqobatchilar bo'yicha baholash ochiq manbalarga asoslangan (2026-yil dekabr), batafsil — tadqiqot hisobotida.</p>
        </div>
      </section>

      <section className="bg-slate-900 py-20 text-white">
        <div className="mx-auto max-w-6xl px-5 text-center">
          <h2 className="text-3xl font-extrabold">Oddiy narx. Mahalliy to'lov.</h2>
          <div className="mt-10 grid gap-4 text-left md:grid-cols-3">
            {[
              ['Bepul', '0 so\'m', '1 bola · 1 qurilma · asosiy filtr'],
              ['Oila', '29 000 so\'m/oy', '3 bola · 10 qurilma · ilova limitlari · joylashuv'],
              ['Premium', '49 000 so\'m/oy', '5 bola · cheksiz · AI signallar · Telegram bot · 24/7'],
            ].map(([n, p, d], i) => (
              <div key={n} className={i === 2 ? 'rounded-2xl bg-gradient-to-br from-brand-600 to-teal-500 p-6' : 'rounded-2xl bg-white/5 p-6 ring-1 ring-white/10'}>
                <div className="text-sm font-semibold opacity-80">{n}</div>
                <div className="mt-1 text-3xl font-extrabold">{p}</div>
                <div className="mt-2 text-sm opacity-80">{d}</div>
              </div>
            ))}
          </div>
          <p className="mt-6 text-sm text-white/60">Click · Payme · Uzum · Humo · Uzcard · Visa — 14 kun bepul sinov, yillik to'lovda 2 oy sovg'a</p>
        </div>
      </section>

      <footer className="py-10 text-center text-sm text-slate-400">
        <Logo />
        <p className="mt-3">© 2026 Qalqon · UI/UX prototip (demo ma'lumotlar)</p>
      </footer>
    </div>
  )
}
