// Qalqon — demo ma'lumotlari (prototip uchun). Haqiqiy ilovada bular API/agentdan keladi.

export type DeviceKind = 'android' | 'iphone' | 'windows' | 'mac' | 'tablet'

export interface Device {
  id: string
  name: string
  kind: DeviceKind
  online: boolean
  battery?: number
  protection: 'full' | 'partial' | 'off'
  lastSeen: string
  agentVersion: string
}

export interface Child {
  id: string
  name: string
  age: number
  avatar: string // emoji
  color: string // tailwind gradient classes
  profile: 'kichik' | 'maktab' | 'osmir' // yosh profili
  dailyLimitMin: number
  usedTodayMin: number
  stars: number // mukofot ballari
  devices: Device[]
  focusScore: number
}

export type AppCategory = 'game' | 'social' | 'video' | 'education' | 'messenger' | 'browser' | 'other'

export interface AppRule {
  id: string
  name: string
  icon: string // emoji
  category: AppCategory
  usedMin: number
  limitMin: number | null // null = cheklovsiz
  blocked: boolean
  risk: 'low' | 'medium' | 'high'
  age: string
}

export interface WebCategory {
  id: string
  name: string
  desc: string
  blocked: boolean
  icon: string
  attempts: number
}

export interface Alert {
  id: string
  childId: string
  level: 'critical' | 'warning' | 'info'
  title: string
  detail: string
  time: string
  kind: 'tamper' | 'content' | 'location' | 'limit' | 'contact' | 'install'
}

export interface TimeRequest {
  id: string
  childId: string
  app: string
  minutes: number
  reason: string
  time: string
}

export interface Task {
  id: string
  title: string
  reward: number // daqiqa
  done: boolean
  icon: string
  needsApproval?: boolean
}

export const children: Child[] = [
  {
    id: 'aziz',
    name: 'Aziz',
    age: 12,
    avatar: '🧑‍🚀',
    color: 'from-indigo-500 to-violet-500',
    profile: 'maktab',
    dailyLimitMin: 180,
    usedTodayMin: 134,
    stars: 340,
    focusScore: 72,
    devices: [
      { id: 'd1', name: 'Samsung Galaxy A35', kind: 'android', online: true, battery: 64, protection: 'full', lastSeen: 'hozir', agentVersion: '2.4.1' },
      { id: 'd2', name: 'Uy kompyuteri (Windows 11)', kind: 'windows', online: true, protection: 'full', lastSeen: 'hozir', agentVersion: '2.4.0' },
    ],
  },
  {
    id: 'madina',
    name: 'Madina',
    age: 9,
    avatar: '👧',
    color: 'from-pink-500 to-rose-500',
    profile: 'kichik',
    dailyLimitMin: 90,
    usedTodayMin: 41,
    stars: 515,
    focusScore: 88,
    devices: [
      { id: 'd3', name: 'iPad (10-avlod)', kind: 'tablet', online: false, battery: 22, protection: 'full', lastSeen: '35 daq oldin', agentVersion: '2.4.1' },
    ],
  },
  {
    id: 'jasur',
    name: 'Jasur',
    age: 15,
    avatar: '🧑‍💻',
    color: 'from-teal-500 to-emerald-500',
    profile: 'osmir',
    dailyLimitMin: 240,
    usedTodayMin: 251,
    stars: 120,
    focusScore: 54,
    devices: [
      { id: 'd4', name: 'iPhone 13', kind: 'iphone', online: true, battery: 81, protection: 'partial', lastSeen: 'hozir', agentVersion: '2.3.8' },
      { id: 'd5', name: 'MacBook Air', kind: 'mac', online: false, protection: 'full', lastSeen: 'kecha 23:10', agentVersion: '2.4.0' },
    ],
  },
]

export const appsByChild: Record<string, AppRule[]> = {
  aziz: [
    { id: 'a1', name: 'Standoff 2', icon: '🔫', category: 'game', usedMin: 48, limitMin: 60, blocked: false, risk: 'high', age: '16+' },
    { id: 'a2', name: 'Brawl Stars', icon: '⭐', category: 'game', usedMin: 22, limitMin: 30, blocked: false, risk: 'medium', age: '9+' },
    { id: 'a3', name: 'TikTok', icon: '🎵', category: 'social', usedMin: 31, limitMin: 30, blocked: false, risk: 'high', age: '13+' },
    { id: 'a4', name: 'YouTube', icon: '▶️', category: 'video', usedMin: 19, limitMin: 45, blocked: false, risk: 'medium', age: '13+' },
    { id: 'a5', name: 'Telegram', icon: '✈️', category: 'messenger', usedMin: 9, limitMin: null, blocked: false, risk: 'medium', age: '12+' },
    { id: 'a6', name: 'PUBG Mobile', icon: '🪖', category: 'game', usedMin: 0, limitMin: null, blocked: true, risk: 'high', age: '16+' },
    { id: 'a7', name: 'Roblox', icon: '🧱', category: 'game', usedMin: 0, limitMin: 40, blocked: false, risk: 'medium', age: '12+' },
    { id: 'a8', name: 'Duolingo', icon: '🦉', category: 'education', usedMin: 15, limitMin: null, blocked: false, risk: 'low', age: '3+' },
    { id: 'a9', name: 'Kundalik.com', icon: '📘', category: 'education', usedMin: 6, limitMin: null, blocked: false, risk: 'low', age: '3+' },
    { id: 'a10', name: 'Chrome', icon: '🌐', category: 'browser', usedMin: 12, limitMin: 60, blocked: false, risk: 'medium', age: '—' },
  ],
  madina: [
    { id: 'b1', name: 'YouTube Kids', icon: '🎈', category: 'video', usedMin: 25, limitMin: 40, blocked: false, risk: 'low', age: '4+' },
    { id: 'b2', name: 'Toca Boca World', icon: '🏠', category: 'game', usedMin: 10, limitMin: 30, blocked: false, risk: 'low', age: '6+' },
    { id: 'b3', name: 'Khan Academy Kids', icon: '🐻', category: 'education', usedMin: 6, limitMin: null, blocked: false, risk: 'low', age: '3+' },
    { id: 'b4', name: 'Roblox', icon: '🧱', category: 'game', usedMin: 0, limitMin: null, blocked: true, risk: 'medium', age: '12+' },
    { id: 'b5', name: 'TikTok', icon: '🎵', category: 'social', usedMin: 0, limitMin: null, blocked: true, risk: 'high', age: '13+' },
  ],
  jasur: [
    { id: 'c1', name: 'PUBG Mobile', icon: '🪖', category: 'game', usedMin: 96, limitMin: 60, blocked: false, risk: 'high', age: '16+' },
    { id: 'c2', name: 'Instagram', icon: '📸', category: 'social', usedMin: 54, limitMin: 60, blocked: false, risk: 'high', age: '13+' },
    { id: 'c3', name: 'Telegram', icon: '✈️', category: 'messenger', usedMin: 40, limitMin: null, blocked: false, risk: 'medium', age: '12+' },
    { id: 'c4', name: 'Discord', icon: '🎧', category: 'messenger', usedMin: 22, limitMin: 30, blocked: false, risk: 'high', age: '13+' },
    { id: 'c5', name: 'CS2 (Steam)', icon: '🎯', category: 'game', usedMin: 39, limitMin: 60, blocked: false, risk: 'high', age: '16+' },
    { id: 'c6', name: 'Visual Studio Code', icon: '🧩', category: 'education', usedMin: 0, limitMin: null, blocked: false, risk: 'low', age: '—' },
  ],
}

export const webCategories: WebCategory[] = [
  { id: 'adult', name: 'Kattalar uchun (18+)', desc: 'Pornografiya, erotika, tanishuv saytlari', blocked: true, icon: '🔞', attempts: 3 },
  { id: 'gambling', name: 'Qimor va bukmekerlar', desc: 'Kazino, stavkalar, 1xBet, lotereyalar', blocked: true, icon: '🎰', attempts: 1 },
  { id: 'violence', name: 'Zo\'ravonlik va qurollar', desc: 'Shafqatsiz kontent, qurol-yarog\'', blocked: true, icon: '⚔️', attempts: 0 },
  { id: 'drugs', name: 'Giyohvandlik, alkogol, vape', desc: 'Narkotik, spirtli ichimlik, tamaki', blocked: true, icon: '🚭', attempts: 0 },
  { id: 'proxy', name: 'VPN va proxy (aylanib o\'tish)', desc: 'Filtrni chetlab o\'tish vositalari', blocked: true, icon: '🕳️', attempts: 2 },
  { id: 'extremism', name: 'Ekstremizm va nafrat', desc: 'Radikal, nafrat uyg\'otuvchi kontent', blocked: true, icon: '🚫', attempts: 0 },
  { id: 'games', name: 'Onlayn o\'yinlar saytlari', desc: 'Brauzer o\'yinlari, cheat va mod saytlari', blocked: false, icon: '🎮', attempts: 6 },
  { id: 'social', name: 'Ijtimoiy tarmoqlar', desc: 'TikTok, Instagram, VK, X web-versiyalari', blocked: false, icon: '💬', attempts: 0 },
  { id: 'streaming', name: 'Video va striming', desc: 'YouTube, Twitch, Kick, filmlar saytlari', blocked: false, icon: '📺', attempts: 0 },
  { id: 'piracy', name: 'Piratlik va torrentlar', desc: 'Torrent trekerlar, buzilgan dasturlar', blocked: true, icon: '🏴‍☠️', attempts: 0 },
  { id: 'scam', name: 'Firibgarlik va fishing', desc: 'Soxta sovg\'alar, "bepul skin", phishing', blocked: true, icon: '🎣', attempts: 4 },
  { id: 'ai', name: 'AI chatbotlar (nazoratsiz)', desc: 'Yoshga mos bo\'lmagan AI-kompanyonlar', blocked: false, icon: '🤖', attempts: 0 },
]

export const alerts: Alert[] = [
  { id: 'al1', childId: 'jasur', level: 'critical', kind: 'tamper', title: 'VPN o\'rnatishga urinish', detail: 'iPhone 13 da "Turbo VPN" yuklab olinmoqchi edi — bloklandi va sizga xabar berildi.', time: '12 daq oldin' },
  { id: 'al2', childId: 'aziz', level: 'warning', kind: 'content', title: 'Xavfli qidiruv so\'rovi', detail: 'Chrome: "standoff 2 cheat yuklab olish bepul" — fishing sayti bloklandi.', time: '38 daq oldin' },
  { id: 'al3', childId: 'aziz', level: 'warning', kind: 'contact', title: 'Notanish kontakt', detail: 'Telegram\'da notanish foydalanuvchi "bepul gold" taklif qildi. AI xabarni firibgarlik deb baholadi.', time: '1 soat oldin' },
  { id: 'al4', childId: 'madina', level: 'info', kind: 'location', title: 'Maktabga yetib keldi', detail: '"42-maktab" hududiga kirdi — 07:58.', time: '07:58' },
  { id: 'al5', childId: 'jasur', level: 'warning', kind: 'limit', title: 'Kunlik limit oshdi', detail: 'PUBG Mobile limiti 60 daq, 96 daq o\'ynaldi (mukofot vaqti ishlatildi).', time: '2 soat oldin' },
  { id: 'al6', childId: 'aziz', level: 'info', kind: 'install', title: 'Yangi ilova so\'rovi', detail: '"Minecraft" ni o\'rnatishga ruxsat so\'radi.', time: '3 soat oldin' },
]

export const timeRequests: TimeRequest[] = [
  { id: 'r1', childId: 'aziz', app: 'Brawl Stars', minutes: 15, reason: 'Do\'stlar bilan turnirni tugatishim kerak 🙏', time: '5 daq oldin' },
  { id: 'r2', childId: 'jasur', app: 'Telegram', minutes: 30, reason: 'Sinf guruhida uy vazifasi muhokama qilinyapti', time: '20 daq oldin' },
]

export const tasks: Task[] = [
  { id: 't1', title: 'Uy vazifasini bajarish', reward: 30, done: true, icon: '📚', needsApproval: true },
  { id: 't2', title: '20 daqiqa kitob o\'qish', reward: 20, done: false, icon: '📖' },
  { id: 't3', title: 'Xonani yig\'ishtirish', reward: 15, done: false, icon: '🧹', needsApproval: true },
  { id: 't4', title: 'Duolingo — 1 dars', reward: 10, done: true, icon: '🦉' },
  { id: 't5', title: '30 daqiqa sport / yurish', reward: 25, done: false, icon: '⚽' },
]

export const weekUsage = [
  { day: 'Du', min: 165, edu: 40 },
  { day: 'Se', min: 142, edu: 55 },
  { day: 'Ch', min: 188, edu: 30 },
  { day: 'Pa', min: 120, edu: 60 },
  { day: 'Ju', min: 210, edu: 25 },
  { day: 'Sh', min: 236, edu: 20 },
  { day: 'Ya', min: 134, edu: 21 },
]

export const hourly = [0, 0, 0, 0, 0, 0, 0, 6, 4, 0, 0, 0, 0, 0, 12, 18, 22, 25, 14, 10, 16, 7, 0, 0]

export const schedules = [
  { id: 's1', name: 'Uyqu vaqti', icon: '🌙', days: 'Har kuni', from: '21:30', to: '07:00', mode: 'Faqat qo\'ng\'iroq va favqulodda', enabled: true },
  { id: 's2', name: 'Maktab vaqti', icon: '🏫', days: 'Du–Sh', from: '08:00', to: '13:30', mode: 'Faqat ta\'lim ilovalari', enabled: true },
  { id: 's3', name: 'Uy vazifasi', icon: '✏️', days: 'Du–Ju', from: '16:00', to: '18:00', mode: 'O\'yinlar va ijtimoiy tarmoqlar yopiq', enabled: true },
  { id: 's4', name: 'Oilaviy kechki ovqat', icon: '🍲', days: 'Har kuni', from: '19:00', to: '19:45', mode: 'Barcha qurilmalar pauza', enabled: false },
]

export const places = [
  { id: 'p1', name: 'Uy', icon: '🏠', addr: 'Yunusobod 4-kvartal', radius: 150 },
  { id: 'p2', name: '42-maktab', icon: '🏫', addr: 'Amir Temur ko\'chasi', radius: 200 },
  { id: 'p3', name: 'Futbol to\'garagi', icon: '⚽', addr: 'Bunyodkor stadioni', radius: 250 },
]

export const blockedLog = [
  { site: '1xbet-uz.mobi', cat: 'Qimor', child: 'Jasur', time: '14:02' },
  { site: 'free-gold-standoff.ru', cat: 'Firibgarlik', child: 'Aziz', time: '13:41' },
  { site: 'proxysite.com', cat: 'VPN/proxy', child: 'Jasur', time: '12:18' },
  { site: 'poki.com', cat: 'Onlayn o\'yinlar', child: 'Aziz', time: '11:05' },
  { site: 'hentai…(yashirilgan)', cat: 'Kattalar uchun', child: 'Jasur', time: 'kecha' },
]

export const fmt = (min: number) => {
  const h = Math.floor(min / 60)
  const m = min % 60
  if (h === 0) return `${m} daq`
  if (m === 0) return `${h} soat`
  return `${h} s ${m} daq`
}

export const categoryLabel: Record<AppCategory, string> = {
  game: 'O\'yin',
  social: 'Ijtimoiy tarmoq',
  video: 'Video',
  education: 'Ta\'lim',
  messenger: 'Messenjer',
  browser: 'Brauzer',
  other: 'Boshqa',
}
