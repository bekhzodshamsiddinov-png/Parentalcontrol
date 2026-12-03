import { useState } from 'react'
import { Check, Plus, ShieldBan, X } from 'lucide-react'
import { Badge, Card, Segmented, SectionTitle, Toggle, cn } from '../components/ui'
import { blockedLog } from '../data'
import { useStore } from '../store'
import type { SectionProps } from './types'

export default function WebSection({ child }: SectionProps) {
  const { s, toggleWeb, addBlockedSite, addAllowedSite, removeSite, setSetting, notify } = useStore()
  const [mode, setMode] = useState<'filter' | 'whitelist'>(child.profile === 'kichik' ? 'whitelist' : 'filter')
  const [site, setSite] = useState('')
  const [list, setList] = useState<'block' | 'allow'>('block')

  const submit = () => {
    const v = site.trim().replace(/^https?:\/\//, '').replace(/\/.*$/, '')
    if (!v) return
    if (list === 'block') addBlockedSite(v)
    else addAllowedSite(v)
    notify(list === 'block' ? `🚫 ${v} bloklandi` : `✅ ${v} ruxsat etildi`)
    setSite('')
  }

  return (
    <div className="mx-auto max-w-6xl">
      <SectionTitle
        title="Veb-filtr"
        subtitle="Barcha brauzerlar va ilovalar ichidagi havolalar uchun ishlaydi — inkognito, VPN va DNS almashtirish ham yopilgan"
        action={
          <Segmented
            value={mode}
            onChange={setMode}
            options={[
              { value: 'filter', label: 'Toifalar bo\'yicha filtr' },
              { value: 'whitelist', label: 'Faqat ruxsat etilganlar' },
            ]}
          />
        }
      />

      {mode === 'whitelist' && (
        <div className="mb-5 rounded-2xl border border-teal-200 bg-teal-50 px-4 py-3 text-sm text-teal-800">
          🧸 <b>Kichik bola rejimi:</b> faqat quyidagi “Ruxsat etilgan” ro'yxatdagi saytlar ochiladi. 6–9 yosh uchun tavsiya qilinadi.
        </div>
      )}

      <div className="grid gap-5 lg:grid-cols-3">
        <Card className={cn('p-5 lg:col-span-2', mode === 'whitelist' && 'opacity-50')}>
          <div className="mb-4 flex items-center justify-between">
            <h3 className="font-semibold text-slate-900">Kontent toifalari</h3>
            <span className="text-xs text-slate-400">{s.web.filter((w) => w.blocked).length} / {s.web.length} yopiq</span>
          </div>
          <div className="grid gap-3 sm:grid-cols-2">
            {s.web.map((c) => (
              <div key={c.id} className={cn('flex items-start gap-3 rounded-xl border p-3.5 transition', c.blocked ? 'border-rose-100 bg-rose-50/40' : 'border-slate-200')}>
                <div className="text-2xl">{c.icon}</div>
                <div className="min-w-0 flex-1">
                  <div className="flex items-center gap-2 text-sm font-semibold text-slate-800">
                    {c.name}
                    {c.attempts > 0 && <Badge tone="amber">{c.attempts} urinish</Badge>}
                  </div>
                  <div className="mt-0.5 text-xs text-slate-500">{c.desc}</div>
                </div>
                <Toggle size="sm" on={c.blocked} onChange={() => toggleWeb(c.id)} label={c.name} />
              </div>
            ))}
          </div>
        </Card>

        <div className="space-y-5">
          <Card className="p-5">
            <h3 className="font-semibold text-slate-900">Xavfsiz qidiruv</h3>
            <div className="mt-4 space-y-4">
              <Row label="Google / Yandex / Bing SafeSearch" desc="Majburiy, o'chirib bo'lmaydi" on={s.settings.safeSearch} onChange={() => setSetting('safeSearch', !s.settings.safeSearch)} />
              <Row label="YouTube cheklangan rejim" desc="18+ va zararli videolar yashiriladi" on={s.settings.youtubeRestricted} onChange={() => setSetting('youtubeRestricted', !s.settings.youtubeRestricted)} />
              <Row label="VPN / proxy / Tor blok" desc="Filtrni chetlab o'tishni to'xtatadi" on={s.settings.blockVpn} onChange={() => setSetting('blockVpn', !s.settings.blockVpn)} />
              <Row label="AI kontent tahlili" desc="Sahifa matni qurilmada tahlil qilinadi" on={s.settings.aiContentScan} onChange={() => setSetting('aiContentScan', !s.settings.aiContentScan)} />
            </div>
          </Card>

          <Card className="p-5">
            <div className="flex items-center justify-between">
              <h3 className="font-semibold text-slate-900">Shaxsiy ro'yxatlar</h3>
              <Segmented
                value={list}
                onChange={setList}
                options={[
                  { value: 'block', label: 'Bloklash' },
                  { value: 'allow', label: 'Ruxsat' },
                ]}
              />
            </div>
            <div className="mt-3 flex gap-2">
              <input
                value={site}
                onChange={(e) => setSite(e.target.value)}
                onKeyDown={(e) => e.key === 'Enter' && submit()}
                placeholder="masalan: tiktok.com"
                className="min-w-0 flex-1 rounded-lg border border-slate-200 px-3 py-2 text-sm outline-none focus:border-brand-400"
              />
              <button onClick={submit} className="grid h-9 w-9 place-items-center rounded-lg bg-brand-600 text-white hover:bg-brand-700">
                <Plus size={18} />
              </button>
            </div>
            <div className="mt-3 max-h-48 space-y-1.5 overflow-y-auto scroll-thin">
              {(list === 'block' ? s.blockedSites : s.allowedSites).map((x) => (
                <div key={x} className="flex items-center gap-2 rounded-lg bg-slate-50 px-3 py-1.5 text-sm">
                  {list === 'block' ? <ShieldBan size={14} className="text-rose-500" /> : <Check size={14} className="text-emerald-500" />}
                  <span className="flex-1 truncate text-slate-700">{x}</span>
                  <button onClick={() => removeSite(x)} className="text-slate-400 hover:text-slate-700">
                    <X size={14} />
                  </button>
                </div>
              ))}
            </div>
          </Card>
        </div>
      </div>

      <Card className="mt-5">
        <div className="flex items-center justify-between border-b border-slate-100 px-5 py-4">
          <h3 className="font-semibold text-slate-900">Bugun bloklangan urinishlar</h3>
          <Badge tone="red">{blockedLog.length} ta</Badge>
        </div>
        <div className="divide-y divide-slate-100">
          {blockedLog.map((b, i) => (
            <div key={i} className="flex items-center gap-4 px-5 py-3 text-sm">
              <ShieldBan size={16} className="text-rose-500" />
              <span className="flex-1 font-mono text-slate-700">{b.site}</span>
              <Badge>{b.cat}</Badge>
              <span className="w-16 text-slate-500">{b.child}</span>
              <span className="w-14 text-right text-slate-400">{b.time}</span>
            </div>
          ))}
        </div>
      </Card>
    </div>
  )
}

function Row({ label, desc, on, onChange }: { label: string; desc: string; on: boolean; onChange: () => void }) {
  return (
    <div className="flex items-center gap-3">
      <div className="flex-1">
        <div className="text-sm font-medium text-slate-800">{label}</div>
        <div className="text-xs text-slate-400">{desc}</div>
      </div>
      <Toggle on={on} onChange={onChange} label={label} />
    </div>
  )
}
