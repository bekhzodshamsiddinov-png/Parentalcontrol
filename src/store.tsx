import { createContext, useContext, useEffect, useMemo, useState, type ReactNode } from 'react'
import {
  alerts as alerts0,
  appsByChild as apps0,
  children as children0,
  schedules as schedules0,
  tasks as tasks0,
  timeRequests as requests0,
  webCategories as web0,
  type AppRule,
  type Child,
} from './data'

export type Lang = 'uz' | 'ru' | 'en'

interface Settings {
  safeSearch: boolean
  youtubeRestricted: boolean
  antiTamper: boolean
  blockVpn: boolean
  blockNewApps: boolean
  aiContentScan: boolean
  weeklyReportTelegram: boolean
  lang: Lang
}

interface State {
  childrenList: Child[]
  apps: Record<string, AppRule[]>
  web: typeof web0
  alerts: typeof alerts0
  requests: typeof requests0
  tasks: typeof tasks0
  schedules: typeof schedules0
  paused: Record<string, boolean>
  blockedSites: string[]
  allowedSites: string[]
  settings: Settings
}

const initial: State = {
  childrenList: children0,
  apps: apps0,
  web: web0,
  alerts: alerts0,
  requests: requests0,
  tasks: tasks0,
  schedules: schedules0,
  paused: {},
  blockedSites: ['standoff2-cheats.net', 'freefire-diamond.top'],
  allowedSites: ['kundalik.com', 'edu.uz', 'khanacademy.org', 'ziyonet.uz'],
  settings: {
    safeSearch: true,
    youtubeRestricted: true,
    antiTamper: true,
    blockVpn: true,
    blockNewApps: true,
    aiContentScan: true,
    weeklyReportTelegram: true,
    lang: 'uz',
  },
}

const KEY = 'qalqon-demo-v1'

function useStoreValue() {
  const [s, setS] = useState<State>(() => {
    try {
      const raw = localStorage.getItem(KEY)
      if (raw) return { ...initial, ...JSON.parse(raw) }
    } catch {
      /* ignore */
    }
    return initial
  })
  const [toast, setToast] = useState<string | null>(null)

  useEffect(() => {
    localStorage.setItem(KEY, JSON.stringify(s))
  }, [s])

  useEffect(() => {
    if (!toast) return
    const t = setTimeout(() => setToast(null), 2600)
    return () => clearTimeout(t)
  }, [toast])

  const actions = useMemo(
    () => ({
      notify: (m: string) => setToast(m),
      reset: () => {
        setS(initial)
        setToast('Demo ma\'lumotlari tiklandi')
      },
      togglePause: (childId: string) =>
        setS((p) => {
          const v = !p.paused[childId]
          setToast(v ? 'Barcha qurilmalar pauzaga qo\'yildi ⏸' : 'Pauza olib tashlandi ▶️')
          return { ...p, paused: { ...p.paused, [childId]: v } }
        }),
      toggleAppBlock: (childId: string, appId: string) =>
        setS((p) => ({
          ...p,
          apps: { ...p.apps, [childId]: p.apps[childId].map((a) => (a.id === appId ? { ...a, blocked: !a.blocked } : a)) },
        })),
      setAppLimit: (childId: string, appId: string, limit: number | null) =>
        setS((p) => ({
          ...p,
          apps: { ...p.apps, [childId]: p.apps[childId].map((a) => (a.id === appId ? { ...a, limitMin: limit } : a)) },
        })),
      toggleWeb: (id: string) => setS((p) => ({ ...p, web: p.web.map((c) => (c.id === id ? { ...c, blocked: !c.blocked } : c)) })),
      addBlockedSite: (site: string) =>
        setS((p) => (p.blockedSites.includes(site) ? p : { ...p, blockedSites: [site, ...p.blockedSites], allowedSites: p.allowedSites.filter((x) => x !== site) })),
      addAllowedSite: (site: string) =>
        setS((p) => (p.allowedSites.includes(site) ? p : { ...p, allowedSites: [site, ...p.allowedSites], blockedSites: p.blockedSites.filter((x) => x !== site) })),
      removeSite: (site: string) =>
        setS((p) => ({ ...p, blockedSites: p.blockedSites.filter((x) => x !== site), allowedSites: p.allowedSites.filter((x) => x !== site) })),
      answerRequest: (id: string, approve: boolean) =>
        setS((p) => {
          const r = p.requests.find((x) => x.id === id)
          setToast(approve ? `✅ ${r?.minutes} daqiqa qo'shildi` : '❌ So\'rov rad etildi — farzandingizga xabar yuborildi')
          return {
            ...p,
            requests: p.requests.filter((x) => x.id !== id),
            childrenList: approve && r ? p.childrenList.map((c) => (c.id === r.childId ? { ...c, dailyLimitMin: c.dailyLimitMin + r.minutes } : c)) : p.childrenList,
          }
        }),
      addRequest: (childId: string, app: string, minutes: number, reason: string) =>
        setS((p) => ({ ...p, requests: [{ id: 'r' + Date.now(), childId, app, minutes, reason, time: 'hozir' }, ...p.requests] })),
      dismissAlert: (id: string) => setS((p) => ({ ...p, alerts: p.alerts.filter((a) => a.id !== id) })),
      toggleTask: (id: string) => setS((p) => ({ ...p, tasks: p.tasks.map((t) => (t.id === id ? { ...t, done: !t.done } : t)) })),
      toggleSchedule: (id: string) => setS((p) => ({ ...p, schedules: p.schedules.map((t) => (t.id === id ? { ...t, enabled: !t.enabled } : t)) })),
      setSetting: <K extends keyof Settings>(k: K, v: Settings[K]) => setS((p) => ({ ...p, settings: { ...p.settings, [k]: v } })),
      addBonus: (childId: string, minutes: number) =>
        setS((p) => {
          setToast(`🎁 +${minutes} daqiqa bonus berildi`)
          return { ...p, childrenList: p.childrenList.map((c) => (c.id === childId ? { ...c, dailyLimitMin: c.dailyLimitMin + minutes } : c)) }
        }),
    }),
    [],
  )

  return { s, toast, ...actions }
}

type Store = ReturnType<typeof useStoreValue>
const Ctx = createContext<Store | null>(null)

export function StoreProvider({ children }: { children: ReactNode }) {
  const v = useStoreValue()
  return <Ctx.Provider value={v}>{children}</Ctx.Provider>
}

export function useStore() {
  const v = useContext(Ctx)
  if (!v) throw new Error('StoreProvider yo\'q')
  return v
}
