# Qalqon — Ota-ona nazorati (Parental Control)

Telefon (Android/iOS) va kompyuter (Windows/macOS) uchun ota-ona nazorati dasturining **UI/UX prototipi** va bozor tadqiqoti.

## Havolalar

- 🌐 **Jonli demo:** https://qalqon-parental-control.vercel.app
  - Desktop: https://qalqon-parental-control.vercel.app/desktop
  - Mobil: https://qalqon-parental-control.vercel.app/mobile
  - Tadqiqot: https://qalqon-parental-control.vercel.app/research
- 🎨 **Magic Patterns dizayn:** https://www.magicpatterns.com/os/ivTbwvjyc2gvbVK9z9F8Dx

## Tarkib

| Yo'l | Nima |
|---|---|
| `/` | Mahsulot landing sahifasi (muammo → yechim, taqqoslash, narxlar) |
| `/desktop` | Ota-ona desktop paneli (Windows/macOS): bosh sahifa, ilovalar va o'yinlar, veb-filtr, jadval, joylashuv, vazifa-mukofot, hisobotlar, ogohlantirishlar, qurilmalar va anti-tamper himoya, sozlamalar/obuna, bola kompyuterida ko'rinish (tray, bloklangan sayt, vaqt tugadi, uyqu rejimi) |
| `/mobile` | Telefon ilovalari: **Ota-ona ilovasi** (5 tab) va **Qalqon Kids** bola ilovasi (qolgan vaqt, vazifalar, SOS) |
| `/research` | To'liq tadqiqot hisoboti — [`docs/RESEARCH.md`](docs/RESEARCH.md) |

Prototip to'liq interaktiv: pauza, bonus vaqt, so'rovlarni tasdiqlash, ilova bloklash/limit, sayt qo'shish, rejimlar — holat brauzerda (localStorage) saqlanadi. Sozlamalar → "Demo ma'lumotlarini tiklash".

## Ishga tushirish

```bash
npm install
npm run dev
```

Build: `npm run build` → `dist/`. Vercel'da SPA sifatida joylashadi (`vercel.json`).

## Texnologiya
React 19 · TypeScript · Vite · Tailwind CSS v4 · lucide-react

## Keyingi qadamlar (haqiqiy mahsulot)
Arxitektura va MVP/v2 rejasi tadqiqot hisobotining 5–6-bo'limlarida. Qisqacha:
- **Android agent** — Device Owner (to'liq himoya) yoki Accessibility + VpnService (tez sozlash), mahalliy DNS filtr.
- **iOS** — FamilyControls / ManagedSettings / DeviceActivity API.
- **Windows** — tizim xizmati + WFP/DNS filtr + tamper himoya; **macOS** — Network Extension + MDM profil.
- **Backend** — qoidalar sinxroni (push), hisobotlar, Telegram bot, Click/Payme obuna.
