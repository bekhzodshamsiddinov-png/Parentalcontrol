import { Download, Send, Sparkles } from 'lucide-react'
import { Bars, Card, SectionTitle } from '../components/ui'
import { weekUsage } from '../data'
import { useStore } from '../store'
import type { SectionProps } from './types'

const cats = [
  { l: 'O\'yinlar', v: 38, c: '#6366f1' },
  { l: 'Ijtimoiy tarmoqlar', v: 22, c: '#ec4899' },
  { l: 'Video', v: 17, c: '#f59e0b' },
  { l: 'Ta\'lim', v: 15, c: '#14b8a6' },
  { l: 'Boshqa', v: 8, c: '#94a3b8' },
]

export default function ReportsSection({ child }: SectionProps) {
  const { notify } = useStore()
  let acc = 0
  const stops = cats.map((c) => {
    const from = acc
    acc += c.v
    return `${c.c} ${from}% ${acc}%`
  })
  return (
    <div className="mx-auto max-w-6xl">
      <SectionTitle
        title="Hisobotlar"
        subtitle={`${child.name} · 27-noyabr – 3-dekabr`}
        action={
          <div className="flex gap-2">
            <button onClick={() => notify('📄 PDF hisobot tayyorlandi')} className="flex items-center gap-2 rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm font-semibold text-slate-600">
              <Download size={15} /> PDF
            </button>
            <button onClick={() => notify('✈️ Hisobot Telegram botga yuborildi')} className="flex items-center gap-2 rounded-xl bg-sky-500 px-3 py-2 text-sm font-semibold text-white">
              <Send size={15} /> Telegramga
            </button>
          </div>
        }
      />
      <div className="grid gap-4 sm:grid-cols-4">
        {[
          { l: 'Jami ekran vaqti', v: '19 s 55 daq', d: '↓ 12%', g: true },
          { l: 'Ta\'limga sarflangan', v: '4 s 11 daq', d: '↑ 18%', g: true },
          { l: 'Bloklangan urinishlar', v: '27', d: '↑ 5', g: false },
          { l: 'Uyqu rejimi buzilishi', v: '1', d: '↓ 3', g: true },
        ].map((x) => (
          <Card key={x.l} className="p-4">
            <div className="text-xs text-slate-400">{x.l}</div>
            <div className="mt-1 text-xl font-extrabold text-slate-900">{x.v}</div>
            <div className={x.g ? 'text-xs font-semibold text-emerald-600' : 'text-xs font-semibold text-rose-600'}>{x.d}</div>
          </Card>
        ))}
      </div>
      <div className="mt-5 grid gap-5 lg:grid-cols-3">
        <Card className="p-5 lg:col-span-2">
          <h3 className="font-semibold text-slate-900">Kunlar bo'yicha</h3>
          <div className="mt-5">
            <Bars data={weekUsage.map((d) => ({ label: d.day, a: d.min, b: d.edu }))} max={260} height={220} />
          </div>
        </Card>
        <Card className="p-5">
          <h3 className="font-semibold text-slate-900">Toifalar</h3>
          <div className="mx-auto mt-4 h-40 w-40 rounded-full" style={{ background: `conic-gradient(${stops.join(',')})` }}>
            <div className="m-auto grid h-full w-full scale-[.62] place-items-center rounded-full bg-white text-center">
              <div>
                <div className="text-xl font-extrabold">19.9s</div>
                <div className="text-[10px] text-slate-400">hafta</div>
              </div>
            </div>
          </div>
          <div className="mt-4 space-y-2">
            {cats.map((c) => (
              <div key={c.l} className="flex items-center gap-2 text-sm">
                <i className="h-2.5 w-2.5 rounded-full" style={{ background: c.c }} />
                <span className="flex-1 text-slate-600">{c.l}</span>
                <b className="text-slate-800">{c.v}%</b>
              </div>
            ))}
          </div>
        </Card>
      </div>
      <Card className="mt-5 p-5">
        <div className="flex items-center gap-2 font-semibold text-brand-700">
          <Sparkles size={18} /> Haftalik AI xulosa
        </div>
        <ul className="mt-3 grid gap-3 text-sm text-slate-600 md:grid-cols-3">
          <li className="rounded-xl bg-emerald-50 p-4">✅ Ta'lim ilovalari vaqti 18% oshdi — vazifa-mukofot tizimi ishlayapti.</li>
          <li className="rounded-xl bg-amber-50 p-4">⚠️ Shanba kuni o'yin vaqti eng yuqori (3 s 56 daq). Dam olish kuniga alohida limit qo'yish tavsiya etiladi.</li>
          <li className="rounded-xl bg-rose-50 p-4">🚩 “Bepul gold/skin” fishing saytlariga 4 marta urinish — bola bilan firibgarlik haqida suhbat qiling. <a className="font-semibold underline">Suhbat bo'yicha qo'llanma</a></li>
        </ul>
      </Card>
    </div>
  )
}
