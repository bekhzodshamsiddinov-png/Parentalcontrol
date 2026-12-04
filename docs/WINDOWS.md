# Qalqon — Windows uchun o'rnatish yo'riqnomasi (beta)

## Yuklab olish
**[Qalqon-Setup.exe](https://github.com/bekhzodshamsiddinov-png/Parentalcontrol/releases/download/agent-latest/Qalqon-Setup.exe)** — bitta fayl, ~8 MB, Windows 10/11 (64-bit).

Har bir versiya avtomatik ravishda haqiqiy Windows kompyuterida 60 ga yaqin test orqali tekshiriladi.

## Kerakli tayyorgarlik (muhim!)
1. **Bola uchun alohida, oddiy (standart) Windows hisobi** bo'lishi kerak. Agar bola administrator hisobida ishlasa, u himoyani o'chira oladi.
   *Sozlamalar → Hisoblar → Oila va boshqa foydalanuvchilar → Hisob qo'shish → turini "Standart foydalanuvchi" qoldiring.*
2. Ota-onaning hisobi administrator bo'lishi kerak (o'rnatish uchun).

## O'rnatish (3 daqiqa)
1. `Qalqon-Setup.exe` ni ishga tushiring. Windows "Noma'lum nashriyotchi" deb ogohlantirsa: **Batafsil → Baribir ishga tushirish** (dastur hali raqamli imzolanmagan — beta).
2. Administrator ruxsatini tasdiqlang.
3. Farzandingiz ismini va **ota-ona PIN kodini** kiriting (kamida 6 belgi, bola bilmasin).
4. Brauzerda ota-ona paneli ochiladi: `http://127.0.0.1:47800` (Start menyusida: *Qalqon — ota-ona paneli*).

## Nima qiladi
| Imkoniyat | Qanday ishlaydi |
|---|---|
| Saytlarni bloklash | 18+, qimor/bukmeker (1xBet, Mostbet…), VPN/proksi — standart yoqilgan; o'yin saytlari, ijtimoiy tarmoqlar, video, messenjerlar — bir tugma bilan. Barcha brauzer va ilovalarda ishlaydi. |
| Xavfsiz qidiruv | Google, Bing, Yandex, DuckDuckGo va YouTube cheklangan rejimi majburiy. |
| O'yinlarni yopish | 60+ mashhur o'yin (Steam, Roblox, Minecraft, CS2, Valorant, PUBG, BlueStacks…) — nomini o'zgartirsa ham papka bo'yicha aniqlanadi. Har qanday ilovaga kunlik limit qo'yish mumkin. |
| Ekran vaqti | Hafta kunlari bo'yicha kunlik limit, uxlash vaqti, tugashidan 5 daqiqa oldin ogohlantirish. Vaqt tugasa — butun ekranni qoplovchi qulf oynasi. |
| Vaqt so'rash | Bola qulf oynasidan +15/30/60 daqiqa so'raydi, siz panelda "Ruxsat" yoki "Rad" bosasiz. |
| Aylanib o'tishdan himoya | Boshqa DNS serverlar, DNS-over-HTTPS, inkognito rejimi, Opera VPN, Tor, Psiphon, v2rayN, GoodbyeDPI bloklanadi; Safe Mode'da ham ishlaydi; dastur o'chirilsa yoki to'xtatilsa avtomatik qayta ishga tushadi. |

## O'chirish
*Sozlamalar → Ilovalar → Qalqon → O'chirish* yoki panelda *Sozlamalar → Dasturni o'chirish*. **PIN kodi so'raladi.** O'chirilgach, internet sozlamalari avvalgi holiga qaytariladi.

## PIN unutildi yoki panel bloklandi
Administrator hisobida buyruq qatorida:
```
"C:\Program Files\Qalqon\qalqon.exe" reset-pin
```

## Cheklovlar (beta)
- Faqat Windows; Android/iOS — keyingi bosqich.
- Bola administrator bo'lsa, himoyani o'chira oladi — bu har qanday nazorat dasturi uchun to'g'ri.
- Sozlamalar faqat shu kompyuterning o'zidan boshqariladi; telefondan masofadan boshqarish — keyingi bosqich.
