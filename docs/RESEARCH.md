# Ota-ona nazorati (Parental Control) dasturlari bozori: tadqiqot hisoboti

**Sana:** 2026-yil dekabr
**Qamrov:** telefon (Android, iOS) va kompyuter (Windows, macOS) uchun global bozor, alohida e'tibor O'zbekiston va MDH bozoriga
**Maqsad:** "Parental Control" (ishchi nomi) mahsulotini loyihalash uchun raqobatchilarni, foydalanuvchilarning asosiy shikoyatlarini va texnik yechimlarni aniqlash

> **Ma'lumotlar ishonchliligi haqida.** Narxlar mintaqa, chegirma va sanaga qarab o'zgaradi. Bir nechta manba bir-biriga zid bo'lsa, oraliq ko'rsatildi. Ko'plab "sharh" saytlari (AirDroid, FamiSafe/Wondershare, Mobicip blogi, Boomerang blogi, Kidslox blogi) o'zi ham raqobatchi, shuning uchun ularning da'volari ehtiyotkorlik bilan berildi. Reyting topilmagan joyda "aniqlanmadi" deb yozildi, reyting to'qib chiqarilmadi. Ushbu tadqiqot sessiyasida kun.uz va kursiv.media saytlarini to'g'ridan-to'g'ri ochib bo'lmadi (tarmoq cheklovi), ularning mazmuni qidiruv natijalaridagi parchalardan olindi.

---

## 0. Qisqa xulosa (Executive summary)

1. **Bozor yetakchilari:** Qustodio (kross-platforma), Bark (AI orqali kontent monitoringi), Net Nanny (veb-filtr), Norton Family (Android/Windows), Aura/Circle (AQSh), shuningdek bepul tizim vositalari: Google Family Link, Apple Screen Time, Microsoft Family Safety. MDH'da Kaspersky Safe Kids, Findmykids ("Где мои дети") va Kids360 kuchli.
2. **Eng katta og'riqlar:** bolalar cheklovni aylanib o'tishi (VPN, inkognito, o'chirish, vaqtni o'zgartirish, Private Space), iOS cheklovlari, sinxronizatsiya kechikishi va "ishlamay qolgan" limitlar, batareya sarfi, murakkab sozlash, ichki ilova kontentini (YouTube Shorts, TikTok, Telegram) filtrlay olmaslik, qimmat narx va to'lov/qo'llab-quvvatlash muammolari, bola bilan ishonch buzilishi.
3. **2026-yildagi muhim voqealar:**
   - Google 2026-yil yanvarida 13 yoshga to'layotgan bolalarga nazoratni o'chirish yo'lini xat orqali yuborgani uchun tanqidga uchradi va siyosatni o'zgartirdi (endi ota-ona roziligi kerak).
   - Apple 2026-yil sentyabrida yangilangan Screen Time (iOS 27) bilan bog'liq xatolarni tan oldi (manba: The Verge orqali BGR).
   - Microsoft 2026-yil noyabrida Windows 11 ichidagi Family Safety ilovasini "deprecated" deb e'lon qildi.
   - O'zbekistonda 16 yoshgacha bo'lgan bolalar uchun ijtimoiy tarmoqlarni cheklash taklifi muhokama qilinmoqda (2026-yil iyun), 2026-yil 17-aprelda bolalarni himoya qilish bo'yicha qonun qabul qilindi.
   - Apple Pay/Google Pay O'zbekistonda 2026-yil oktyabrida ishga tushdi, Humo/Uzcard asta-sekin ulanmoqda.
4. **O'zbekiston uchun imkoniyat:** o'zbek tilini to'liq qo'llab-quvvatlaydigan, Click/Payme orqali to'lanadigan, Telegram, YouTube, Roblox, Brawl Stars, Standoff 2 va PUBG Mobile'ga moslashtirilgan, Android'ga (bozorning taxminan 78–83%) urg'u beradigan mahsulot uchun bozorda bo'sh joy bor. Asosiy mahalliy raqobatchilar: Kaspersky Safe Kids, Kids360/Findmykids va davlat qo'llab-quvvatlayotgan "Tikoncha" pilot loyihasi.

---

## 1. O'zbekiston va MDH konteksti

### 1.1. Bolalar nima ishlatadi (O'zbekiston, 2026)
Kaspersky O'zbekistondagi Safe Kids qurilmalari ma'lumotlarini (2026-yil yanvar–oktyabr) Toshkentdagi CyberSecurity Weekend 2026 konferensiyasida e'lon qildi:

| Mobil (vaqt ulushi) | % | Kompyuter (vaqt ulushi) | % |
|---|---|---|---|
| YouTube | 44,2 | Google Chrome | 24,1 |
| Telegram | 20,3 | Telegram | 23,2 |
| Roblox | 11,0 | Roblox | 14,6 |
| Instagram | 7,3 | Steam, Discord | keyingi o'rinlarda |
| Brawl Stars | 5,1 | | |

Eslatma: bu faqat Kaspersky Safe Kids foydalanuvchilari namunasi, butun mamlakatni to'liq aks ettirmasligi mumkin.
Manbalar: https://podrobno.uz/cat/obchestvo/youtube-telegram-i-roblox-stali-samymi-populyarnymi-prilozheniyami-sredi-detey-v-uzbekistane/ , https://uz.kursiv.media/2026-11-16/populyarnye-prilozheniya-sredi-detei-uzbekistana/

**Boshqa o'yinlar:** PUBG Mobile O'zbekistondagi eng ommabop o'yinlardan biri deb qayd etilgan (https://allcorrectgames.com/?p=11490). Standoff 2 Rossiyada eng mashhur mobil shuterlardan biri (Sensor Tower, Respawn Media), O'zbekiston uchun alohida bolalar reytingi topilmadi. Minecraft ham bolalar orasida keng tarqalgan, ammo O'zbekiston bo'yicha aniq raqam topilmadi.

**Mahsulot uchun xulosa:** asosiy e'tibor **YouTube (Shorts), Telegram va Roblox**'ga qaratilishi kerak. TikTok O'zbekistonda 2021 yildan beri cheklangan holatda bo'lgan va ko'pincha VPN orqali ishlatiladi (bu tarixiy ma'lumot, 2026-yilgi holatni alohida tekshirish kerak). Shuning uchun **VPN ilovalarini aniqlash va bloklash** O'zbekiston uchun ayniqsa muhim.

### 1.2. Platformalar ulushi
StatCounter (2026, faqat mobil): Android taxminan 78–83%, iOS taxminan 17–22%.
https://gs.statcounter.com/os-market-share/mobile/uzbekistan
**Xulosa:** MVP Android-first bo'lishi kerak, iOS esa ota-ona ilovasi va asosiy cheklovlar uchun kerak.

### 1.3. Tartibga solish va davlat tashabbuslari
- 16 yoshgacha (ba'zi variantlarda 14 yoshgacha taqiq va 14–17 yoshda ota-onaning yozma roziligi) ijtimoiy tarmoqlarni cheklash taklifi muhokama qilinmoqda. Qamrab olinadigan platformalar: Instagram, Facebook, TikTok, YouTube, X, Snapchat. Qonun qabul qilingani tasdiqlanmadi.
  https://timesca.com/uzbekistan-weighs-social-media-restrictions-for-children-under-16/ , https://www.spot.uz/ru/2026/06/27/social-media-ban/
- 2026-yil 17-aprelda bolalarga qarshi Internet orqali sodir etilgan huquqbuzarliklar uchun javobgarlikni kuchaytiruvchi qonun qabul qilindi.
  https://pakistan.mfa.uz/en/news/uzbekistans-child-protection-reform-a-new-legal-response-to-digital-threats
- Raqamli texnologiyalar vazirligi ITU bilan birga ota-onalar uchun onlayn xavfsizlik qo'llanmalarini o'zbek tiliga moslashtirgan. UNICEF va IIV Kiberxavfsizlik markazi hamkorlikda Telegram bot orqali xabar berish tizimini yaratgan.
  https://www.unicef.org/uzbekistan/en/stories/making-online-spaces-safer-and-more-positive-children-and-youth , https://kun.uz/en/82050940
- **Shaxsiy ma'lumotlar:** O'zbekiston qonunchiligida fuqarolarning shaxsiy ma'lumotlarini lokalizatsiya qilish talabi bor. 2026-yil mart oyida ayrim turdagi ma'lumotlarni chet elda saqlash bo'yicha cheklovlar yumshatilgani xabar qilingan (Apple Pay ishga tushishi konteksti). **Ishga tushirishdan oldin yurist bilan tekshirish shart.**
  https://timesca.com/apple-pay-and-google-pay-uzbekistan/

### 1.4. Mahalliy va MDH raqobatchilari
- **Tikoncha** (Andijon): maktablarda pilot sifatida ishga tushirilgan. Ota-ona paneli, kunlik va haftalik ekran vaqti, ilovalar bo'yicha limit (masalan, Telegram/Instagram uchun kuniga 1 soat), kategoriya bo'yicha bloklash (ijtimoiy tarmoqlar, o'yinlar, zararli saytlar) va maktab hududida cheklovlar bor. Loyiha 200 ming dollar grant olgan, ota-onalar uchun bepul bo'lishi aytilgan. Mustaqil tekshiruv yo'q. **Bu eng xavfli raqobatchi bo'lishi mumkin (bepul va davlat qo'llab-quvvatlovi bilan).**
  https://kun.uz/news/2026/07/10/onlayn-qimor-va-raqamli-qaramlikdan-himoya-200-ming-dollarlik-tikoncha-ilovasi-osmirlarni-virtual-tuzoqdan-qanday-asraydi
- **Kaspersky Safe Kids:** MDH'da eng taniqli brend, rus tilida, arzon (AQShda yiliga taxminan $15). O'zbekistonda Kaspersky bilan hamkorlikda mahalliy antivirus ham yaratilmoqda (UNIVERSOFT IT). https://anhor.uz/ru/news/kasperskiy
- **Findmykids / "Где мои дети"** (asosan GPS, atrofdagi ovozni tinglash, SOS, ekran vaqti) va **Kids360 / Alli360** (ilovalar vaqti, o'chirishdan himoya). Kids360 App Store (RU) reytingi taxminan 4,2/5 (~17 ming baho). Narxlari oyiga 229–449 rubl, yiliga ~1790–3490 rubl (App Store'dagi holat, o'zgarishi mumkin).
  https://apps.apple.com/ru/app/%D1%80%D0%BE%D0%B4%D0%B8%D1%82%D0%B5%D0%BB%D1%8C%D1%81%D0%BA%D0%B8%D0%B9-%D0%BA%D0%BE%D0%BD%D1%82%D1%80%D0%BE%D0%BB%D1%8C-kids360/id1596059191 , https://uk.trustpilot.com/review/findmykids.org
- **Norton** 2022-yildan beri Rossiya va Belarusda yangi sotuvlarni to'xtatgan. O'zbekistondagi holati aniqlanmadi. https://support.norton.com/sp/en/us/norton-family/current/solutions/v122074377
- **Qustodio** interfeysi tillari: ingliz, ispan, fransuz, italyan, portugal, nemis, golland, xitoy, yapon. **Rus va o'zbek tillari yo'q.** https://help.qustodio.com/hc/en-us/articles/360005215597

### 1.4.1. Tikoncha — batafsil tahlil (tikoncha.uz to'g'ridan-to'g'ri o'rganildi, 2026-yil 4-dekabr)

> Manbalar: tikoncha.uz/uz (bosh sahifa, "Ilovamiz qanday ishlaydi" bo'limining 5 ta tabi), /uz/products, /uz/team, /uz/privacy-policy, /uz/terms; Google Play va App Store sahifalari; kun.uz; StartupBase. Mustaqil sharh va foydalanuvchi otzivlari topilmadi. Funksiyalar — ishlab chiquvchining o'z da'volari.

**Kompaniya:** NEW EDU MChJ, Andijon. 8 kishilik jamoa (CEO, PM, 2 Android, backend, frontend, QA, dizayner). Aloqa: +998 97 270 70 07, info@tikoncha.uz, Telegram @tikoncha_newedu, Instagram.

**Ilovalar (products sahifasi):**
- *Tikoncha – O'quvchi* (bola): Android (`uz.tikoncha.student`, 10K+, "NEW EDU beta") **va iOS** (App Store id6753625413);
- *Tikoncha – Ota-ona*: Android (`uz.tikoncha.parent`, 10K+) va iOS ("Tikoncha Parent");
- *Ustoz Tikoncha*: Android va iOS (o'qituvchi — sinf statistikasi);
- *Maktab ma'muriyati paneli*: veb (maktab.tikoncha.uz), login Telegram @tikoncha_admin orqali beriladi.
- Qiziq jihat: "Yoki o'zingiz uchun — telefondan uzila olmasangiz" — kattalar uchun self-control sifatida ham sotiladi.

**Funksiyalar (sayt + maxfiylik siyosati):**
1. **Dars rejimi** — o'yin va ijtimoiy tarmoqlar yopiladi, Wikipedia, Zoom, lug'at kabi o'quv ilovalari ochiq qoladi.
2. **Joylashuv va geozona** — xaritada kuzatish, uy/maktabga kirish-chiqish xabari; "maktab hududi" qoidasi — hudud ichida ilovalar avtomatik yopiladi.
3. **Ilovalar bo'yicha kunlik limit va jadval.**
4. **Kunlik/haftalik statistika.**
5. **Zararli sayt va ilovalar filtri** — bloklangan saytlar ro'yxati qurilmada qo'llanadi, brauzer tarixi yig'ilmaydi.
6. **Vazifalar va tangalar** (mukofot tizimi) — iOS siyosatida tilga olingan.
7. **Tikonchagram** — ilova ichidagi Telegram mijozi (Telegram'ning rasmiy kutubxonasi orqali; xabarlar Tikoncha serveriga tushmaydi).
8. **Toza** — Instagram va YouTube'ni **qisqa videolar lentasisiz** (Reels/Shorts'siz) ko'rsatadi.
9. Bola hisobdan chiqishga yoki sozlamani o'zgartirishga urinsa — ota-onaga xabar; ota-ona PIN-kodi.
10. iOS'da Apple Screen Time / Family Controls ishlatiladi; serverga faqat kunlik umumiy ekran vaqti yuboriladi (ilova bo'yicha tafsilot ota-onaga yuborilmaydi).

**Narx:** saytda narx ko'rsatilmagan. Foydalanish shartlari: Premium obuna, avtomatik yangilanadi, to'lov Google Play, App Store yoki **Payme/Click** orqali. App Store'da "Tikoncha Plus": $1.99/oy, $19.99/yil.

**Ko'lam:** kun.uz — Andijon maktablarida pilot, 20 mingdan ortiq o'quvchi; 200 ming dollar grant (StartupBase'da "talab qilinayotgan investitsiya" — mustaqil tasdiqlanmagan). Do'konlarda har bir ilova 10K+ yuklab olingan.

**Sayt va marketing:** qorong'i dizayn, tipratikan (kirpi) maskot, "Taqiq emas — to'g'ri nazorat" shiori. Sayt asosan muammoni qo'rqinchli statistika bilan ko'rsatadi (8,5 soat ekran vaqti, depressiya xavfi 3 barobar va h.k., manbalari bilan), "Xalqaro tajriba" bo'limi (Florida, Fransiya, Xitoy, Buyuk Britaniya, YI). Funksiyalar 5 ta qisqa tab bilan, narx va skrinshotlar deyarli yo'q.

**Kuchli tomonlari (+):**
1. **Ekotizim:** bola + ota-ona + o'qituvchi + maktab admin paneli. Maktab orqali ommaviy tarqatish kanali (B2G/B2B) — eng katta ustunligi.
2. **O'zbekistonga xos ilova-ichi yechimlar:** Tikonchagram (Telegram — bolalar vaqtining ~20%) va Toza (Instagram/YouTube Shorts/Reels'siz). Bu bozorda noyob.
3. **Vazifa-tanga tizimi** bor — faqat cheklov emas.
4. Android va **iOS** (bola va ota-ona) — ikkala platforma.
5. Maktab hududi geozonasi — darsda avtomatik cheklov.
6. Arzon ($1.99/oy), Payme/Click.
7. Davlat e'tibori, grant, 20K+ o'quvchi, mahalliy jamoa, ma'lumotlar O'zbekistonda.
8. Maxfiylik siyosati aniq va bolaga do'stona (xabar/media o'qilmaydi, reklama yo'q).
9. Kuchli brend: maskot, aniq shior, o'zbek/rus/ingliz tilidagi blog.

**Zaif tomonlari (−):**
1. **Kompyuter (Windows/macOS) uchun yechim yo'q** — o'yin va saytlar kompyuterda nazoratsiz.
2. Android bola ilovasi hali **beta**; Android himoya AccessibilityService'ga tayanadi — Safe Mode, majburiy to'xtatish, ikkinchi foydalanuvchi/Private Space, ilova klonlari orqali chetlab o'tish xavfi. Device Owner rejimi haqida ma'lumot yo'q.
3. **VPN/DoH bloklash haqida hech narsa yo'q** (O'zbekistonda VPN keng tarqalgan).
4. iOS'da ota-ona ilovalar bo'yicha batafsil statistika ko'rmaydi (faqat kunlik umumiy vaqt) — Apple cheklovi.
5. Tikonchagram — Telegram mijozining nusxasi; bola oddiy Telegram'ni o'rnatsa yoki veb-versiyaga kirsa, ahamiyati qoladimi — noaniq. Telegram API qoidalari bilan bog'liq risk.
6. Mustaqil sharh, reyting va otzivlar deyarli yo'q; saytda narx, skrinshot, sozlash yo'riqnomasi yo'q.
7. Maktab/o'qituvchi bolaning ekran vaqtini ko'rishi — ba'zi oilalar uchun maxfiylik xavotiri.
8. Marketing qo'rquvga asoslangan; mahsulotning o'zi saytda kam ko'rsatilgan.
9. Mintaqaviy (Andijon) — boshqa viloyatlarda qo'llab-quvvatlash va tanilganlik noma'lum.

**Qalqon uchun xulosa (yangilangan):**
- Tikoncha oldingi baholashimizdagidan **kuchliroq**: iOS bola ilovasi, mukofot tizimi va Telegram/Instagram/YouTube ichki yechimlari bor. Ular bilan "telefon + maktab" maydonida to'g'ridan-to'g'ri raqobatlashish qiyin.
- **Qalqon'ning aniq farqi:** (1) **Windows/macOS** agenti va telefon + kompyuter uchun yagona limit; (2) kuchli anti-tamper: Device Owner, VPN/DoH bloklash, Safe Mode himoyasi; (3) uy routeri/DNS himoyasi; (4) oilaviy (maktabdan mustaqil) mahsulot — maktab kuzatuvisiz; (5) Telegram bot hisobotlari va 24/7 o'zbek tilida yordam.
- Tikonchagram/Toza g'oyasini o'rganish kerak: Qalqon'ga "Shorts/Reels limiti" va "Telegram xavfli kanal" funksiyalari allaqachon rejada.
- **Variant — hamkorlik:** Tikoncha telefon/maktab, Qalqon kompyuter/uy tarmog'i. Yoki Tikoncha uchun "Desktop modul"ni taklif qilish.
- Narx: Tikoncha $1.99/oy (~25 ming so'm) — Qalqon "Oila" tarifi (29 ming) kompyuter va kuchli himoya hisobiga oqlanishi, bepul tarif esa majburiy.

Manbalar: https://tikoncha.uz/uz/ , https://tikoncha.uz/uz/products/ , https://tikoncha.uz/uz/team/ , https://tikoncha.uz/uz/privacy-policy/ , https://tikoncha.uz/uz/terms/ , https://play.google.com/store/apps/details?id=uz.tikoncha.student , https://apps.apple.com/app/id6753625413 , https://play.google.com/store/apps/details?id=uz.tikoncha.parent , https://apps.apple.com/uz/app/tikoncha-parent/id6756965935 , https://play.google.com/store/apps/details?id=uz.tikoncha.ustoz , https://apps.apple.com/uz/app/ustoz-tikoncha/id6760545820 , https://kun.uz/news/2026/07/10/onlayn-qimor-va-raqamli-qaramlikdan-himoya-200-ming-dollarlik-tikoncha-ilovasi-osmirlarni-virtual-tuzoqdan-qanday-asraydi , https://startupbase.uz/uz/startups/1425

### 1.5. To'lovlar va daromad
- O'rtacha oylik ish haqi: 2026-yil yanvar–sentyabr oylarida **7,27 mln so'm** (taxminan $606). Toshkentda 12,3 mln so'm, eng past viloyatda (Qashqadaryo) taxminan 4,86 mln so'm.
  https://zamin.uz/en/economy/225656-average-monthly-salary-in-uzbekistan-reached-7-27-million-soums.html , https://kun.uz/en/news/2026/04/28/average-monthly-salary-in-tashkent-nears-uzs-12-million-amid-national-wage-growth
- To'lov tizimlari: 2026-yil birinchi yarmida daromad bo'yicha Paynet, Payme va Click yetakchilik qilgan. Click "super app" strategiyasini, Payme esa Payme Plus obunasini rivojlantirmoqda.
  https://kun.uz/en/news/2026/05/19/how-do-people-in-uzbekistan-pay-and-who-leads-the-market , https://www.spot.uz/ru/2026/08/08/fintech-h1/
- **Payme Subscribe API** kartani tokenlashtirish va takroriy (recurring) to'lovlarni qo'llab-quvvatlaydi: https://joyida.github.io/payme/api/subscribe-protocol.html (Payme hujjatlarining norasmiy nusxasi, rasmiy hujjat bilan solishtirish kerak). **Click** uchun ochiq recurring API topilmadi. Click'da "Avtoto'lov" xizmati bor (https://click.uz/en/auto-payment), merchant sifatida ulanish uchun Click bilan bevosita gaplashish kerak. Muqobil variantlar: Octo, Payze.
- **Apple Pay** O'zbekistonda 2026-yil 27-oktyabrda ishga tushdi. 17-noyabrdan Xalq bankining Uzcard kartalari va Octobankning Humo kartalari ulangan, boshqa banklar asta-sekin qo'shilmoqda. https://cbu.uz/en/press_center/releases/4929729/ , https://www.spot.uz/en/2026/11/17/apple-pay-cards/
- Google Play O'zbekistonda pullik ilovalarni qo'llab-quvvatlaydi (https://support.google.com/googleplay/answer/143779). Humo/Uzcard bilan Google Play billing ishlashi tasdiqlanmadi.
- **Xulosa:** asosiy to'lov kanali Click va Payme (veb-checkout yoki ilova ichida), Apple/Google billing esa xorijiy kartalar uchun qo'shimcha kanal bo'ladi. Muhim: Apple va Google'ning raqamli kontent uchun o'z billing tizimidan foydalanish qoidalari bor. Tashqi to'lovni ilova ichida ko'rsatish mumkinligini har bir do'kon siyosati bo'yicha tekshirish kerak (variant: obunani veb-saytda yoki Telegram bot orqali sotish).

---

## 2. Raqobatchilar tahlili

> Har bir mahsulot bo'yicha: platformalar, asosiy funksiyalar, narx, reytinglar, asosiy shikoyatlar va kuchli tomonlar.

### 2.1. Qustodio
- **Platformalar:** Windows, macOS, Android, iOS, Chromebook, Kindle.
- **Funksiyalar:** veb-filtr, ilova bloklash va limitlar, ekran vaqti, YouTube monitoringi (Complete tarifda), qo'ng'iroq va SMS (Android), joylashuv, panika tugmasi, hisobotlar.
- **Narx:** bepul (1 qurilma), Basic taxminan $54,95/yil (5 qurilma), Complete taxminan $99,95/yil (cheksiz). https://www.security.org/parental-controls/qustodio/
- **Reytinglar:** SafetyDetectives 9,6/10 va 1-o'rin (https://www.safetydetectives.com/best-parental-control/qustodio/). Trustpilot taxminan 2,5/5 (~508 sharh). "Kids App Qustodio" (iOS bola ilovasi) App Store'da taxminan 2,2/5 (~7,4 ming baho) (https://apps.apple.com/us/app/-/id990229433).
- **Asosiy shikoyatlar:**
  - qo'llab-quvvatlash alohida pullik reja ortida, obunaning ogohlantirishsiz yangilanishi (Trustpilot);
  - vaqt limitlari ishonchsiz, panika tugmasining yolg'on signallari, bolalar ilovani o'chirib yoki aylanib o'tishi;
  - iOS'da WhatsApp kabi asosiy ilovalarni boshqarib bo'lmaydi;
  - batareya sarfi: Security.org testida taxminan 10–15% ko'proq sarf (fondagi lokatsiya sababli);
  - YouTube Shorts loglanmasligi (AirDroid testi), TikTok bo'yicha faqat vaqt va bloklash;
  - narx yuqori; rus va o'zbek tillari yo'q.
- **Kuchli tomonlari:** eng keng platforma qamrovi, intuitiv dashboard, kuchli veb-filtr, batafsil hisobotlar.

### 2.2. Bark
- **Platformalar:** Android, iOS (cheklangan, Bark Sync yoki Desktop orqali), Chromebook, Windows/Mac (cheklangan), shuningdek o'z Bark Phone telefoni.
- **Funksiyalar:** AI yordamida 30+ ilovada matn va rasmlarni tahlil qilish (bezorilik, o'z joniga qasd qilish, jinsiy kontent, giyohvandlik haqida signal), ota-onaga to'liq yozishmalarni emas, faqat xavfli parchalarni yuborish, veb-filtr, ekran vaqti, joylashuv.
- **Narx:** Premium oyiga $14 yoki yiliga $99 (vendorning o'z ma'lumoti, cheksiz bola va qurilma). Bark Jr oyiga taxminan $5–6. https://www.bark.us/blog/bark-vs-qustodio/ , https://www.security.org/parental-controls/bark/
- **Reytinglar:** SafeWise va Time "eng yaxshi" deb tanlagan. Trustpilot reytingi aniqlanmadi.
- **Asosiy shikoyatlar:**
  - signallar real vaqtda emas, ba'zan bir necha soat kechikadi;
  - yolg'on signallar ko'p (ikkilamchi manba: haftasiga 5–10 ta signaldan 1–2 tasi haqiqiy);
  - iPhone'da TikTok, Snapchat, Instagram, Discord va Roblox'ni monitoring qila olmaydi;
  - lokatsiya signallari ishlamay qolishi (AirDroid testi);
  - narx qimmat.
- **Kuchli tomonlari:** "monitoring, lekin josuslik emas" yondashuvi (ota-ona faqat xavfli holatni ko'radi), bolaning shaxsiy hayotini hurmat qiladi, ruhiy salomatlik bo'yicha signallar.

### 2.3. Net Nanny
- **Platformalar:** Windows, macOS, iOS (Cloudwards ma'lumotiga ko'ra hozir Android'da yo'q, bu boshqa manbalar bilan zid, tekshirish kerak), Kindle Fire.
- **Funksiyalar:** real vaqtli AI veb-filtr (sahifa kontentini tahlil qiladi, so'kinishlarni yashiradi), ekran vaqti, ilova bloklash, joylashuv.
- **Narx:** 1 desktop uchun yiliga taxminan $40–50, oilaviy paket yiliga ~$90 gacha. https://www.techradar.com/reviews/net-nanny-parental-control-software
- **Reytinglar:** Tom's Guide "Editor's Choice". AllAboutCookies "eskirgan" deb atagan. Do'kon reytingi aniqlanmadi.
- **Asosiy shikoyatlar:** bola ilovasining ishdan chiqishi (TechRadar testi), Android qo'llab-quvvatlashidagi bo'shliq, interfeysning eskirganligi.
- **Kuchli tomonlari:** sohadagi eng yaxshi kontekstli veb-filtrlardan biri.
  https://www.tomsguide.com/reviews/net-nanny , https://www.cloudwards.net/net-nanny-review/

### 2.4. Norton Family
- **Platformalar:** Windows, Android, iOS (cheklangan). macOS yo'q.
- **Funksiyalar:** veb-filtr, qidiruv nazorati, video nazorati, ekran vaqti, joylashuv, "maktab vaqti" rejimi.
- **Narx:** taxminan $49,99/yil, cheksiz qurilma (ba'zan Norton 360 tarkibida). 60 kunlik pulni qaytarish kafolati.
- **Shikoyatlar:** iOS'da ilova bo'yicha vaqt limiti yo'q, macOS yo'q, messenjerlar monitoringi yo'q. Rossiya va Belarusda sotuv to'xtatilgan.
- **Kuchli tomonlari:** ko'p bolali Android/Windows oilalari uchun qulay, narx/funksiya nisbati yaxshi.
  https://www.tomsguide.com/reviews/norton-family , https://www.techradar.com/reviews/norton-family-parental-control-software

### 2.5. Kaspersky Safe Kids
- **Platformalar:** Windows, macOS, Android, iOS (iOS 15+).
- **Funksiyalar:** veb-filtr, ilova nazorati, ekran vaqti, GPS va geofence, batareya monitoringi, YouTube qidiruv nazorati, VK/ijtimoiy tarmoq monitoringi (ba'zi mintaqalarda).
- **Narx:** bepul versiya bor. Premium AQShda yiliga taxminan $14,99 (cheksiz qurilma). Boshqa mintaqalarda birinchi yil uchun CA$24,99 yoki £20,99. O'zbekiston so'midagi narx topilmadi.
- **Reytinglar va testlar:** AV-Comparatives 2026 (Windows): pornografik saytlarning 96,5% bloklangan. AV-TEST 2026 hisoboti mavjud.
- **Shikoyatlar:** iOS'da kuchsiz; ijtimoiy tarmoq monitoringi cheklangan; Android'da ilovani oson o'chirish mumkinligi va limitlarning kutilmaganda ishlamay qolishi (Kaspersky forumi, bitta foydalanuvchi sharhi); iOS'da yosh reytingi yuqori ilovalar "yo'qolib qolishi" (rasmiy qo'llab-quvvatlash maqolasi). G'arbda (AQSh hukumati cheklovlari) ishonch muammosi bor, MDH'da esa brend kuchli.
  https://www.tomsguide.com/reviews/kaspersky-safe-kids , https://av-comparatives.org/tests/parental-control-review-2026-kaspersky-safe-kids-for-windows/ , https://forum.kaspersky.com/topic/9-%D0%BC%D0%B5%D1%81%D1%8F%D1%86%D0%B5%D0%B2-%D1%81-safe-kids-37038/ , https://support.kaspersky.com/safe-kids-for-ios/troubleshooting/15426

### 2.6. Google Family Link
- **Platformalar:** Android (bola), Android va iOS (ota-ona), Chromebook.
- **Funksiyalar:** ilovalarni tasdiqlash, ekran vaqti, uxlash vaqti, joylashuv, Chrome filtrlari, Play Store yosh cheklovlari. **Bepul.**
- **Asosiy shikoyatlar:**
  - bolalar aylanib o'tadi: ADB/dasturchi rejimi, yashirin brauzerlar, ilova klonlash, Secure Folder, Play Store ma'lumotlarini tozalash. Reddit'dagi xabarga ko'ra Pixel 9 / Android 16'da "System Parental Controls" komponentining usage access ruxsatini olib tashlash limitlarni to'xtatadi (tasdiqlanmagan);
  - 2026-yil yanvar: Google 13 yoshga to'layotgan bolalarga nazoratni qanday o'chirishni xat orqali yuborgani uchun keskin tanqid qilindi va siyosat o'zgartirildi (endi ota-ona roziligi kerak);
  - "Calls can't be placed by System Parental controls" xatosi;
  - bolalarning r/familylink'da "juda qattiq" degan noroziliklari (bolaning qarshiligi);
  - Sikayetvar: bola vaqt limitini olib tashlagan, nazoratni o'chirgan; hisoblar va fotosuratlar o'chib ketgani haqida shikoyat.
- **Kuchli tomonlari:** bepul, tizim darajasida integratsiya, Play Store tasdiqlash.
  https://www.bitdefender.com/en-us/blog/hotforsecurity/family-link-bypass-android-2025 , https://www.aljazeera.com/economy/2026/1/14/child-rights-org-says-google-undermines-parental-control-of-child-accounts , https://www.androidauthority.com/google-family-link-bug-3663231/ , https://www.sikayetvar.com/en/family-link-us

### 2.7. Apple Screen Time
- **Platformalar:** iOS, iPadOS, macOS (Family Sharing orqali). **Bepul.**
- **Funksiyalar:** Downtime, ilova limitlari, Communication Limits, kontent cheklovlari, Ask to Buy.
- **Asosiy shikoyatlar:**
  - 2023-yilda Apple limitlar "saqlanmasligi" xatosini tan olgan;
  - 2026-yil sentyabr (iOS 27): oiladagi barcha qurilmalar yangilanmaguncha yangi boshqaruv ishlamaydi; bolaning iPad'i hamma ilovani bloklab qo'ygan; 1 soat o'rniga 5 daqiqada bloklagan; turli qurilmalarda turlicha statistika. Apple muammolarni tan olgan;
  - iOS 26 forumlarida ilovalar vaqtining veb-sayt sifatida yozilishi, "1 daqiqa" sozlamasi barcha ilovalarga ta'sir qilishi haqida xabarlar bor.
- **Kuchli tomonlari:** tizimga chuqur integratsiya, olib tashlash qiyin, bepul.
  https://www.bgr.com/2283944/apple-parental-control-update-problems-for-users/ , https://techcrunch.com/2023/07/31/apple-confirms-a-screen-time-bug-is-causing-settings-not-to-stick , https://9to5mac.com/2024/02/01/screen-time-is-broken-2/

### 2.8. Microsoft Family Safety
- **Platformalar:** Windows, Xbox, Edge, Android/iOS (ota-ona ilovasi). **Bepul** (ba'zi funksiyalar Microsoft 365 bilan).
- **Holat (2026):** Windows 11 ichidagi Family Safety ilovasi 2026-yil noyabrida "deprecated" bo'ldi. Lokatsiya va haydash xavfsizligi funksiyalari olib tashlanmoqda. Xizmatning o'zi veb va mobil ilova orqali davom etadi. Microsoft 2026-yil 8-sentyabrda oilalar fikri asosida yaxshilanishlar e'lon qilgan.
- **Shikoyatlar:** faqat Edge'da veb-filtr (Chrome bloklanadi), oiladan chiqarilgan hisoblarda cheklovlar qolib ketishi (Microsoft Q&A).
- **Imkoniyat:** Windows uchun ishonchli uchinchi tomon yechimiga talab oshadi.
  https://www.ghacks.net/2026/11/25/microsoft-deprecates-bluetooth-file-transfers-and-the-family-safety-app-in-windows-11/ , https://blogs.windows.com/windowsexperience/2026/09/08/listening-to-families-improving-microsoft-family/ , https://learn.microsoft.com/en-us/answers/questions/5921972/family-safety-controls-to-be-deleted-for-adult-chi

### 2.9. Mobicip
- **Platformalar:** iOS, Android, Windows, macOS, Chromebook, Kindle.
- **Funksiyalar:** veb-filtr, ilova bloklash, jadval, ijtimoiy tarmoq monitoringi (cheklangan).
- **Narx:** Lite $2,99, Standard $4,99, Premium $7,99 oyiga (yillik to'lovda). 7 kunlik sinov (ikkilamchi manbalar).
- **Shikoyatlar:** qo'ng'iroq va SMS monitoringi yo'q, ijtimoiy tarmoq monitoringi cheklangan.
- **Kuchli tomoni:** arzon, ko'p qurilma, jadvallari yaxshi.
  https://www.techradar.com/reviews/mobicip-parental-control-software , https://www.positioniseverything.net/tools/mobicip/

### 2.10. FamiSafe (Wondershare)
- **Platformalar:** Android, iOS, Windows, macOS, Kindle.
- **Funksiyalar:** joylashuv va geofence, ekran vaqti, ilova bloklash, YouTube/TikTok tarixi, haydash hisoboti, shubhali rasmlarni aniqlash, AI funksiyalari (v9).
- **Narx:** taxminan oyiga $9,99–11 (5 qurilma), yiliga $59,99 (10 qurilma). Manbalar zid.
- **Shikoyatlar:** qo'llab-quvvatlash telefon menyusida FamiSafe bo'limi yo'qligi (App Store sharhi). Boshqa shikoyatlar kam topildi. Vendor sahifalari reklama xarakterida.
  https://www.techradar.com/reviews/wondershare-famisafe , https://impulsec.com/parental-control-software/famisafe-review/

### 2.11. OurPact
- **Platformalar:** iOS, Android.
- **Funksiyalar:** ilovalarni bitta tugma bilan bloklash/ruxsat berish, iMessage bloklash (kam uchraydigan imkoniyat), jadval, joylashuv, skrinshotlar (Premium+).
- **Narx:** Premium $6,99/oy yoki $69,99/yil, Premium+ $9,99/oy yoki $99,99/yil (sentyabr 2026, ikkilamchi manba).
- **Shikoyatlar:** jadvallash o'rtacha, ekran vaqti butun qurilma bo'yicha, GPS muammolari, SMS va qo'ng'iroq monitoringi yo'q, o'rnatish murakkab ("installation nightmare", AirDroid).
- **Kuchli tomoni:** iOS'da ilova bloklash bo'yicha kuchli.
  https://www.techradar.com/reviews/ourpact , https://www.safewise.com/kids-safety/gps-trackers/ourpact/

### 2.12. Aura Parental Controls va Circle
- **Aloqasi:** Circle hozir Aura tarkibida, Aura Parental Controls Circle texnologiyasi asosida ishlaydi.
- **Platformalar:** iOS, Android, Chromebook. Circle Home Plus routerga ulanadigan qurilma sifatida uydagi barcha qurilmalarni nazorat qiladi. Aura nazorati asosan mobil qurilmalarda.
- **Funksiyalar:** filtr (lokal VPN orqali), ekran vaqti, "Off-time", joylashuv, Aura'da identifikatsiya va antivirus himoyasi.
- **Narx:** Aura Parental Controls taxminan $8,25–10/oy (yillik), Ultimate Family taxminan $32/oy. Circle ilovasi $7,49/oy yoki ~$89,99/yil, Home Plus qurilmasi ~$69–129.
- **Reytinglar:** Security.org va TechRadar Aura'ni "eng yaxshi umumiy" deb tanlagan. Circle'ning Google Play reytingi taxminan 2,3/5 (~2180 sharh, raqobatchi AirDroid ma'lumoti).
- **Shikoyatlar:** o'chirishdan himoya yo'q (Aura), limitlar faqat ayrim ilovalarda ishlaydi, bola blok haqida xabar olmaydi, desktop qamrovi yo'q.
  https://www.security.org/parental-controls/aura/ , https://www.safetydetectives.com/best-parental-control/circle-parental-controls/ , https://allaboutcookies.org/aura-parental-controls-review

### 2.13. Canopy
- **Platformalar:** Android, iOS, Windows, macOS.
- **Funksiyalar:** real vaqtli AI filtr (nomaqbul rasmlarni brauzerda xiralashtiradi), "sexting prevention" (qurilmada olingan yalang'och rasmlarni saqlash va yuborishni to'sadi), o'chirishdan himoya.
- **Narx:** oyiga $7,99–9,99.
- **Shikoyatlar:** qimmat, Snapchat ichida olingan rasmlar va matnli sextingni qamramaydi, asosiy nazorat funksiyalari Qustodio va Bark'dan kuchsiz, iOS'da boshqacha ishlaydi.
- **Kuchli tomoni:** qurilmaning o'zida rasm tahlili, kichik yoshdagi bolalar uchun mos.
  https://www.safewise.com/kids-safety/parental-control-apps/canopy/ , https://www.safetydetectives.com/best-parental-control/canopy/ , https://allaboutcookies.org/canopy-parental-control-app-review

### 2.14. Kidslox
- **Platformalar:** iOS, Android, Windows, macOS, Kindle.
- **Funksiyalar:** "Lock / Parent / Child" rejimlari, jadval, ilova va veb bloklash, mukofot vaqti.
- **Narx:** taxminan $3,99/oy yoki $39,99–49,99/yil (manbalar zid).
- **Reytinglar:** App Store (AU) 4,3/5 (~39 789 baho). Trustpilot reytingi aniq tekshirilmadi (bir sharh saytida 2,1/5 deyilgan, tasdiqlanmagan).
- **Shikoyatlar:** noto'g'ri yechib olingan to'lovlar, pulni qaytarishdan bosh tortish, ilovaning ishlamay qolishi, qo'llab-quvvatlash.
  https://ca.trustpilot.com/review/kidslox.com?page=2 , https://apps.apple.com/au/app/id914825567 , https://www.techradar.com/reviews/kidslox-parental-control-software

### 2.15. Boomerang
- **Platformalar:** Android (kuchli), iOS (faqat ekran vaqti jadvali).
- **Funksiyalar:** ilova bo'yicha jadval va kunlik limit, SPIN xavfsiz brauzeri, YouTube monitoringi (Android), joylashuv.
- **Narx:** yiliga $15,99 dan (1 qurilma), oilaviy paket yiliga taxminan $40 gacha.
- **Reytinglar:** SafeWise 3/5.
- **Shikoyatlar:** push bildirishnomalar yo'q, kontent filtri har doim ishlamaydi, pulni qaytarish yo'q, qurilma soni cheklangan.
  https://www.safewise.com/kids-safety/parental-control-apps/boomerang/ , https://www.techradar.com/reviews/boomerang-parental-control-software

### 2.16. mSpy va shunga o'xshash "josuslik" ilovalari (axloqiy eslatma)
- O'zini "ota-ona nazorati" deb reklama qiladi, lekin yashirin to'liq kuzatuv qiladi: yozishmalar, klaviatura kiritishlari (keylogger), qo'ng'iroqlar.
- **mSpy 2024-yil may oyida uchinchi marta ma'lumotlar sizib chiqishiga uchradi:** 2014-yildan beri yig'ilgan millionlab qo'llab-quvvatlash murojaatlari o'g'irlangan. Kamida 21 ta stalkerware kompaniyasi buzilgan yoki ma'lumotlari ochiq qolgan. Catwatchful ilovasida (2025) 62 mingdan ortiq mijozning parollari ochiq matnda saqlangan.
- Ko'pincha kattalarni (er-xotin, xodim) kuzatish uchun ishlatiladi. Ko'p mamlakatlarda roziliksiz foydalanish noqonuniy.
- **Bizning pozitsiyamiz:** yashirin rejim yo'q, bolaning qurilmasida doimo ko'rinadigan belgi bo'ladi, keylogger va yozishmalarni to'liq o'qish funksiyasi bo'lmaydi, faqat 18 yoshgacha bo'lgan oila a'zolari uchun.
  https://www.malwarebytes.com/blog/news/2024/05/dangerous-monitoring-tool-mspy-suffers-data-breach-exposes-customer-details , https://www.malwarebytes.com/blog/news/2025/02/millions-of-stalkerware-users-exposed-again

### 2.17. DNS darajasidagi vositalar
| Vosita | Narx | Imkoniyatlar | Cheklovlar |
|---|---|---|---|
| **OpenDNS FamilyShield** | Bepul | Oldindan sozlangan, kattalar kontentini bloklaydi, hisob shart emas | Sozlab bo'lmaydi, YouTube Restricted Mode yo'q, ilovalar va vaqt nazorati yo'q |
| **CleanBrowsing** | Bepul Family filtri va pullik rejalar | Oilaviy filtr, SafeSearch va YouTube Restricted majburlash | DoH/VPN orqali aylanib o'tiladi, ilova va vaqt nazorati yo'q |
| **NextDNS** | Bepul limit (oyiga ~300 ming so'rov), keyin arzon | Maxfiylikka yo'naltirilgan, allow/deny ro'yxatlar, ota-ona nazorati bo'limi (porn, gambling, dating, piracy, social), SafeSearch/YouTube Restricted, ilova bloklash (TikTok va b.), loglar | Faqat DNS: ekran vaqti yo'q, texnik sozlash talab qiladi |

Barcha DNS vositalari uchun umumiy xulosa: ular **qatlam** sifatida yaxshi (router yoki qurilmaning Private DNS sozlamasi), lekin ekran vaqti, ilova ichidagi kontent va aylanib o'tishga qarshi himoyani bera olmaydi.
https://cleanbrowsing.org/compare/nextdns , https://alternativeto.net/software/familyshield/ , https://www.av-comparatives.org/wp-content/uploads/2025/09/avc_dns_eval_2025.pdf

---

## 3. Taqqoslash jadvali

| Mahsulot | Android | iOS | Windows | macOS | Veb-filtr | Ilova limit | Kontent/AI monitoring | GPS | Rus tili | O'zbek tili | Narx (taxm.) | Asosiy zaif tomon |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| Qustodio | ✔ | ✔ (chekl.) | ✔ | ✔ | ✔ | ✔ | Qisman | ✔ | ✘ | ✘ | $55–100/yil | Narx, limit ishonchsiz, support pullik |
| Bark | ✔ | Chekl. | Chekl. | Chekl. | ✔ | ✔ | ✔✔ (AI) | ✔ | ✘ | ✘ | $99/yil yoki $14/oy | iOS bo'shliqlari, kechikkan signallar |
| Net Nanny | ? (manbalar zid) | ✔ | ✔ | ✔ | ✔✔ | ✔ | ✘ | ✔ | ✘ | ✘ | $40–90/yil | Eskirgan, ishdan chiqishlar |
| Norton Family | ✔ | Chekl. | ✔ | ✘ | ✔ | ✔ (Android) | ✘ | ✔ | Aniqlanmadi | ✘ | ~$50/yil | macOS yo'q, MDH'da sotuv cheklangan |
| Kaspersky Safe Kids | ✔ | Chekl. | ✔ | ✔ | ✔ | ✔ | Qisman | ✔ | ✔ | Aniqlanmadi | Bepul / ~$15/yil | iOS kuchsiz, o'chirish oson (forum) |
| Google Family Link | ✔ | Faqat ota-ona | ✘ | ✘ | Chrome | ✔ | ✘ | ✔ | ✔ | ✔ (Android UI) | Bepul | Aylanib o'tish, 13 yosh mojarosi |
| Apple Screen Time | ✘ | ✔ | ✘ | ✔ | ✔ (Safari) | ✔ | ✘ | Find My | ✔ | Cheklangan | Bepul | Xatolar (iOS 27), faqat Apple |
| Microsoft Family Safety | Ota-ona ilovasi | Ota-ona ilovasi | ✔ | ✘ | Faqat Edge | ✔ | ✘ | Olib tashlanmoqda | ✔ | Aniqlanmadi | Bepul | Windows ilovasi deprecated |
| Mobicip | ✔ | ✔ | ✔ | ✔ | ✔ | ✔ | Qisman | ✔ | Aniqlanmadi | ✘ | $36–96/yil | Monitoring kam |
| FamiSafe | ✔ | ✔ | ✔ | ✔ | ✔ | ✔ | Qisman (AI) | ✔ | Aniqlanmadi | ✘ | ~$60/yil | Support |
| OurPact | ✔ | ✔ | ✘ | ✘ | ✔ | ✔ | ✘ | ✔ | Aniqlanmadi | ✘ | $70–100/yil | Murakkab o'rnatish |
| Aura / Circle | ✔ | ✔ | ✘ (Circle router bor) | ✘ | ✔ | ✔ | Qisman | ✔ | ✘ | ✘ | ~$90–120/yil | O'chirishdan himoya yo'q |
| Canopy | ✔ | ✔ | ✔ | ✔ | ✔✔ (rasm AI) | ✔ | Rasm | ✔ | Aniqlanmadi | ✘ | ~$96–120/yil | Qimmat, nazorat zaif |
| Kidslox | ✔ | ✔ | ✔ | ✔ | ✔ | ✔ | ✘ | ✔ | Aniqlanmadi | ✘ | ~$40–50/yil | Billing shikoyatlari |
| Boomerang | ✔✔ | Juda chekl. | ✘ | ✘ | ✔ (SPIN) | ✔ | YouTube (Android) | ✔ | Aniqlanmadi | ✘ | $16–40/yil | Push yo'q, refund yo'q |
| Kids360 / Findmykids | ✔ | ✔ | ✘ | ✘ | Chekl. | ✔ | ✘ | ✔✔ | ✔ | Aniqlanmadi | 229–449 RUB/oy | Kontent filtri zaif |
| Tikoncha (UZ, beta/pilot) | ✔ (Accessibility) | ✔ (Family Controls) | ✘ | ✘ | ✔ (qurilmada) | ✔ | Telegram/Instagram/YouTube ichki (Tikonchagram, Toza) | ✔ + maktab geozona | ✔ | ✔ | Bepul + Plus $1.99/oy | Kompyuter yo'q, VPN himoyasi noma'lum, beta |
| NextDNS / CleanBrowsing / FamilyShield | DNS | DNS | DNS | DNS | ✔ | ✘ | ✘ | ✘ | – | – | Bepul / arzon | Faqat DNS, aylanib o'tiladi |

✔✔ = sohadagi kuchli tomon; "Chekl." = cheklangan; "?" yoki "Aniqlanmadi" = ishonchli ma'lumot topilmadi. Bo'shliqlar odatdagi platforma qamroviga asoslangan, til ustunlari esa faqat topilgan dalillarga asoslangan.

---

## 4. Bozordagi eng keng tarqalgan 20 ta og'riq nuqtasi va bizning yechimimiz

> Har bir punktda: **Muammo**, keyin **Yechim** (texnik yondashuv bilan).

### 1. Bola ilovani o'chirib tashlaydi yoki o'chirib qo'yadi
**Muammo:** Qustodio, Kaspersky (Android), Family Link va Aura'da uchraydi.
**Yechim:**
- **Android:** ikki rejim bo'ladi.
  - *Kuchli rejim:* **Device Owner** (yangi yoki reset qilingan telefonda QR orqali provisioning). Bunda `DISALLOW_UNINSTALL_APPS`, `setUninstallBlocked()`, `DISALLOW_FACTORY_RESET`, `DISALLOW_SAFE_BOOT`, `DISALLOW_ADD_USER`, `DISALLOW_DEBUGGING_FEATURES`, `DISALLOW_CONFIG_DATE_TIME`, `DISALLOW_CONFIG_PRIVATE_DNS`, `DISALLOW_CONFIG_VPN` ishlatiladi.
  - *Oddiy rejim:* Device Admin va AccessibilityService. Settings'da ilova sahifasi yoki "Accessibility o'chirish" ekrani ochilganda PIN so'raladi.
- **Har ikki rejimda:** "heartbeat". Bola qurilmasi har N daqiqada serverga signal yuboradi. Signal kelmasa yoki ruxsat olib tashlansa, ota-onaga darhol push yuboriladi ("Himoya o'chirildi").
- **iOS:** FamilyControls `.child` avtorizatsiyasi. Family Sharing'dagi bola hisobida ilovani o'chirish ota-ona ruxsatisiz bo'lmaydi, ManagedSettings orqali `denyAppRemoval` ishlatiladi.
- **Windows:** SYSTEM huquqli Windows Service va watchdog (ikki jarayon bir-birini kuzatadi). Bola uchun standart (admin bo'lmagan) hisob yaratiladi, uninstall faqat ota-ona PIN'i bilan. Xizmat va registr kalitlari DACL orqali himoyalanadi.
- **macOS:** MDM konfiguratsiya profili (olib tashlanmaydigan qilib), System Extension.

### 2. VPN, proksi va DoH orqali filtrni aylanib o'tish (O'zbekistonda juda muhim)
**Yechim:**
- **Android:** filtrni o'z **VpnService**'imiz (lokal, trafik telefondan chiqmaydi, faqat DNS va SNI tekshiriladi) orqali qilamiz. Device Owner rejimida `setAlwaysOnVpnPackage(pkg, lockdown=true)` ishlatiladi: VPN yo'q bo'lsa internet ham yo'q, va boshqa VPN ilovasi o'rnatib bo'lmaydi.
- **VPN ilovalari ro'yxati:** Psiphon, Turbo VPN, Proton, Hotspot Shield va boshqalarni o'rnatish yoki ochishni bloklash, shuningdek ota-onaga signal yuborish. Ro'yxat serverdan yangilanadi.
- **DoH/DoT:** ma'lum DoH endpointlarini (dns.google, cloudflare-dns.com va b.) bloklash.
- **Windows:** Chrome/Edge/Firefox siyosatlari (`DnsOverHttpsMode=off`) va WFP filtrlari bilan 53/853 portlarni faqat o'z resolverimizga yo'naltirish.

### 3. Inkognito rejim va boshqa brauzerlar
**Yechim:**
- **Android:** filtr tarmoq (DNS/VPN) darajasida bo'lgani uchun brauzerdan qat'i nazar ishlaydi. Accessibility orqali URL satrini o'qish (Chrome, Samsung Internet, Yandex Browser, Opera) yo'li bilan HTTPS yo'llari bo'yicha ham filtrlash mumkin.
- **Windows:** registr orqali `IncognitoModeAvailability=1` (Chrome) va `InPrivateModeAvailability=1` (Edge). Ruxsat berilmagan brauzerlar (Tor va boshqalar) bloklanadi.
- **iOS:** ManagedSettings'da `webContent.blockedByFilter = .auto(...)`. Bu Safari va WebKit'da ishlaydi, Private Browsing'ni cheklaydi.

### 4. Vaqt yoki vaqt mintaqasini o'zgartirib limitni aldash
**Yechim:**
- Limit hisobini qurilma soatiga emas, **monoton taymer** (`SystemClock.elapsedRealtime`) va **server vaqti** (NTP yoki o'z API'miz) asosida yuritamiz.
- Device Owner rejimida `DISALLOW_CONFIG_DATE_TIME` qo'yiladi.
- Vaqt keskin o'zgarsa ota-onaga signal yuboriladi.

### 5. Private Space, Secure Folder, ikkinchi foydalanuvchi va ilova klonlash
**Yechim:**
- Device Owner: `DISALLOW_ADD_USER`, `DISALLOW_ADD_MANAGED_PROFILE`, ilova klonlovchi ilovalarni bloklash.
- Android 15+ Private Space ichidagi ilovalar asosiy profil VPN'ini chetlab o'tishi haqida xabarlar bor, shuning uchun Private Space yaratishni ham cheklash kerak.
- Oddiy rejimda Accessibility orqali Secure Folder va Private Space sozlamalari ochilganda bloklash.

### 6. Dasturchi rejimi va ADB orqali aylanib o'tish
**Yechim:** `DISALLOW_DEBUGGING_FEATURES`. Oddiy rejimda `Settings.Global.ADB_ENABLED` holatini kuzatib, yoqilganda signal yuboriladi.

### 7. iOS cheklovlari (uchinchi tomon ilovalari kam narsa qila oladi)
**Muammo:** Apple'ning rasmiy javobiga ko'ra bolaning ilovalar bo'yicha batafsil statistikasi ota-ona qurilmasiga uchinchi tomon ilovasi orqali yuborilmaydi. Bu ataylab qilingan arxitektura qarori.
**Yechim:**
- **FamilyControls** `.child` avtorizatsiyasi va **ManagedSettings** (shield, ilova va kategoriya bloklash, `denyAppRemoval`, web filtr).
- **DeviceActivity** monitor extension: jadval, limitlar va "threshold" eventlari. Threshold'ga yetganda ota-onaga "limitga yetdi" xabari yuboriladi (bu ruxsat etilgan).
- Batafsil hisobot bolaning qurilmasida **DeviceActivityReport** orqali ko'rsatiladi.
- iOS'da veb-filtr uchun ManagedSettings `webContent` va (ehtiyojga qarab) NEDNSSettings yoki DNS profili orqali NextDNS-uslubidagi o'z resolverimiz.
- **Marketingda halol bo'lish:** "iOS'da imkoniyatlar Android'dan kam" deb ochiq aytiladi. Raqobatchilar shuni yashirgani uchun foydalanuvchilar norozi.

### 8. Limitlar "ishlamay qoladi" va sinxronizatsiya sekin
**Muammo:** Apple Screen Time, Qustodio va Kaspersky'da uchraydi.
**Yechim:**
- Siyosatlar **bola qurilmasida lokal saqlanadi va lokal bajariladi** (offline-first). Serverga faqat o'zgarishlar yuboriladi.
- Ota-onaning buyrug'i (masalan, "darhol bloklash") FCM yoki APNs high-priority push orqali yuboriladi, zaxira sifatida WebSocket yoki long-poll ishlatiladi.
- Har bir buyruq uchun "Qabul qilindi" va "Qo'llanildi" tasdig'i ko'rsatiladi (ota-ona UI'da ✓✓, xuddi Telegram'dagidek).
- Avtomatik "o'z-o'zini tekshirish" funksiyasi: bola qurilmasi siyosat versiyasini serverga yuboradi, mos kelmasa ogohlantirish chiqadi.

### 9. Batareya va trafik sarfi
**Muammo:** Qustodio testida taxminan 10–15% ko'proq sarf kuzatilgan, sababi doimiy GPS.
**Yechim:**
- Lokatsiyani doimiy emas, **geofence** (`GeofencingClient`), harakat aniqlash (`ActivityRecognition`) va "talab bo'yicha" (ota-ona bosganda) rejimida olamiz.
- DNS filtrini yengil qilamiz: faqat DNS paketlari ushlanadi, butun trafik emas.
- Statistika `UsageStatsManager` orqali yig'iladi (doimiy polling yo'q). WorkManager batch yuklash ishlatiladi.
- Xiaomi/MIUI, Samsung, Tecno va Infinix (O'zbekistonda ommabop) qurilmalarida "battery optimization"dan chiqarish bo'yicha **brend bo'yicha qadam-baqadam yo'riqnoma** beriladi, chunki bu qurilmalar fon jarayonlarini o'ldiradi.

### 10. Murakkab o'rnatish
**Muammo:** OurPact'da "installation nightmare", Android'da ko'p ruxsatlar.
**Yechim:**
- Ota-ona ilovasida **QR-kod orqali ulash**: bola telefonida QR skanerlanadi va tayyor.
- Har bir ruxsat uchun animatsiyali, o'zbek va rus tilidagi qo'llanma, brendga mos (Samsung, Xiaomi va boshqalar) skrinshotlar bilan.
- "Sozlash ustasi" o'rnatishni 5 daqiqada yakunlaydi. Yosh bo'yicha tayyor shablonlar (6–9, 10–12, 13–15, 16–17) taklif qilinadi.
- **Telegram orqali yordam:** chat-bot va jonli operator.

### 11. Yolg'on bloklar va yolg'on signallar (false positives)
**Muammo:** Bark'da signallar ko'p, Qustodio'da panika signallari.
**Yechim:**
- Bola bloklangan sahifada **"Ruxsat so'rash"** tugmasini bosadi, ota-ona push orqali bitta tugma bilan "Ruxsat / Rad / 30 daqiqa" javobini beradi.
- Ota-ona noto'g'ri bloklangan saytni bir tugma bilan oq ro'yxatga qo'shadi va bu ma'lumot (anonim) kategoriyalashni yaxshilash uchun ishlatiladi.
- Signallar ahamiyati bo'yicha ajratiladi (kritik / muhim / ma'lumot uchun). Kunlik dayjest yuboriladi.

### 12. Ilova ichidagi kontent: YouTube Shorts, TikTok, Instagram Reels
**Muammo:** DNS bilan YouTube'ning faqat bir qismini to'sib bo'lmaydi. Qustodio Shorts'ni loglamaydi.
**Yechim:**
- **YouTube Restricted Mode**ni DNS orqali majburlash (`restrict.youtube.com` / `restrictmoderate.youtube.com` CNAME).
- **Android:** AccessibilityService orqali YouTube ilovasida Shorts yorlig'i yoki pleyeri aniqlanganda "Shorts bloklash" yoki "Shorts uchun alohida limit" (masalan, kuniga 20 daqiqa) qo'llanadi. Shu usul Instagram Reels uchun ham ishlaydi.
- **Google SafeSearch** majburlash (`forcesafesearch.google.com`), Bing va Yandex'da ham xavfsiz qidiruv.
- **iOS:** ilovani butunlay yoki vaqt bo'yicha cheklash. Shorts'ni alohida ajratish iOS API'larida mumkin emas, bu ota-onaga ochiq aytiladi.

### 13. Telegram (O'zbekistonda bolalar vaqtining 20% dan ko'prog'i)
**Muammo:** DNS darajasida Telegram ichidagi kanal yoki guruhlarni filtrlab bo'lmaydi. Telegram'da 18+ kanallar, qimor va "oson pul" e'lonlari ko'p.
**Yechim:**
- Telegram uchun **alohida vaqt limiti va jadval** (masalan, dars vaqtida faqat qo'ng'iroq va oilaviy chatlar).
- **Android:** Accessibility orqali ochiq chat yoki kanal nomini aniqlash va xavfli kalit so'zlar (o'zbek, rus va ingliz tillarida: qimor, stavka, 18+, narkotik va b.) ro'yxati bilan solishtirish. Mos kelsa ekran yopiladi va ota-onaga **faqat kanal nomi** yuboriladi (yozishma matni emas). Bu maxfiylikni hurmat qilgan holda nazorat.
- Ota-onaga Telegram'ning o'z sozlamalari (Sensitive content filter, "kim meni guruhga qo'sha oladi", telefon raqamini yashirish) bo'yicha yo'riqnoma beriladi.

### 14. O'yinlar: Roblox, Brawl Stars, Standoff 2, PUBG Mobile, Minecraft va ichki xaridlar
**Yechim:**
- "O'yinlar" kategoriyasi uchun umumiy limit va har bir o'yin uchun alohida limit. Dam olish kunlari uchun alohida jadval.
- **O'yin ichidagi xaridlar:** Google Play'da "Purchase approval" yoki Family Link sozlamasini yoqish bo'yicha yo'riqnoma beriladi. Android'da Accessibility orqali to'lov oynasi (Play billing sheet) chiqqanda bloklash yoki ota-onadan so'rash.
- Roblox chat sozlamalari va yosh tekshiruvi bo'yicha qo'llanma.
- **Haftalik "o'yin hisobotlari":** qaysi o'yinda qancha vaqt o'tkazilgani.

### 15. O'zbek va rus tillarining yo'qligi, mahalliy qo'llab-quvvatlash
**Muammo:** Qustodio'da rus va o'zbek tillari yo'q, Bark faqat ingliz tilida.
**Yechim:**
- Interfeys **o'zbek (lotin), o'zbek (kirill), rus va ingliz** tillarida.
- Bolaning ekranidagi barcha xabarlar ham mahalliy tilda bo'ladi.
- **Mahalliy kontent kategoriyalari:** o'zbek va rus tilidagi qimor, stavka, 18+ saytlar va tarqatilayotgan "pul ishlash" sxemalari. Ma'lumotlar bazasi O'zbekiston uchun moslab yangilanadi.
- Qo'llab-quvvatlash Telegram'da, Toshkent ish vaqtida, o'zbek va rus tillarida.

### 16. Maxfiylik va ma'lumotlar xavfsizligi (stalkerware tajribasi)
**Yechim:**
- Minimal ma'lumot yig'ish. **Yozishmalar matni saqlanmaydi**, faqat signal va metadata saqlanadi.
- Saqlanadigan ma'lumotlar shifrlanadi (at rest va in transit). Lokatsiya tarixi standart holatda 30 kun saqlanadi.
- Ma'lumotlar O'zbekistondagi serverlarda saqlanadi (lokalizatsiya talabi; yurist bilan tasdiqlash kerak).
- Shaffof maxfiylik siyosati o'zbek tilida. Mustaqil xavfsizlik auditi o'tkaziladi.
- Bola qurilmasida doimiy ko'rinadigan "Himoyalangan" belgisi bo'ladi, yashirin rejim yo'q.

### 17. Bolaning noroziligi, ishonchning buzilishi
**Muammo:** Common Sense Media va AAP tadqiqotlariga ko'ra, qattiq va yashirin nazorat bolani yashirishga undaydi, ochiq va bosqichma-bosqich avtonomiya yaxshiroq natija beradi.
**Yechim:**
- Bola ilovasida **"Mening qoidalarim"** ekrani: bola qoidalarni va qolgan vaqtni ko'radi.
- **"Oilaviy shartnoma"** (Family Agreement): qoidalar birga tuziladi va ikkalasi ham "imzolaydi".
- **Yoshga qarab avtomatik yumshatish**: masalan, 13 yoshdan "Monitoring" rejimi, 16 yoshdan faqat xavf signallari, lekin hech qachon ota-ona roziligisiz emas. Google'ning 13 yosh xatosini takrorlamaymiz.
- **"Qo'shimcha vaqt so'rash"** tugmasi, sabab yozish imkoniyati bilan.

### 18. Mukofot va motivatsiya tizimi yo'q
**Yechim:**
- **Vazifalar va mukofotlar:** ota-ona vazifa beradi (uy vazifasi, Qur'on yoki kitob o'qish, sport, uy yumushi). Bola bajaradi va rasm bilan isbot yuboradi, ota-ona tasdiqlaydi, bola qo'shimcha daqiqalar yoki "tangalar" oladi.
- **"Yaxshi odatlar" seriyasi** (streak), badge'lar.
- Ta'limiy ilovalar (Duolingo, Khan Academy, o'zbek ta'lim platformalari) **limitga kirmaydi** yoki vaqt qo'shib beradi.
- **iOS:** ManagedSettings orqali vaqtincha shield'ni olib tashlash.

### 19. Narx, billing va qo'llab-quvvatlash muammolari
**Muammo:** Qustodio'da qo'llab-quvvatlash pullik, Kidslox'da noto'g'ri to'lovlar, Boomerang'da refund yo'q.
**Yechim:**
- So'mda shaffof narx, Click/Payme orqali to'lov. Yangilanishdan 3 kun oldin SMS yoki push eslatma beriladi.
- Ilovada bir tugma bilan obunani bekor qilish. 14 kun ichida shartsiz pulni qaytarish.
- **Qo'llab-quvvatlash barcha tariflarda bepul.**
- Oilaviy tarif bitta narxda, cheksiz bola (yoki 5 tagacha) qurilmasi uchun.

### 20. Kompyuter bilan telefon alohida, yagona limit yo'q
**Muammo:** Aura faqat mobil, Norton'da macOS yo'q, Microsoft ilovasi deprecated.
**Yechim:**
- **Yagona "kunlik ekran vaqti byudjeti"** barcha qurilmalar (telefon, planshet, Windows) bo'yicha umumiy hisoblanadi, server qurilmalararo qolgan vaqtni sinxronlaydi.
- **Windows agenti:** SYSTEM servis va foydalanuvchi sessiyasidagi UI. Jarayonlar ETW yoki WMI event bilan kuzatiladi (o'yinlar: Steam, Roblox, Minecraft launcher). DNS/WFP filtr va brauzer siyosatlari (SafeSearch, `ForceYouTubeRestrict`) qo'llanadi. Limit tugaganda ekran qulflanadi (overlay va `LockWorkStation`).
- **macOS (v2):** NetworkExtension (NEFilterDataProvider yoki NEDNSProxyProvider) System Extension va EndpointSecurity orqali ilovalarni bloklash.

### Qo'shimcha og'riqlar (qisqacha)
- **Ruxsatsiz zavod sozlamalariga qaytarish (factory reset):** Device Owner'da `DISALLOW_FACTORY_RESET`, oddiy rejimda reset bo'lsa ota-onaga signal ("qurilma aloqani yo'qotdi").
- **SIM yoki boshqa telefon:** "Qurilma uzoq vaqt oflayn" signali.
- **Router darajasida himoya (uydagi barcha qurilmalar, Smart TV):** DNS profilimiz (DoH/DoT URL va IP) va router uchun yo'riqnoma, NextDNS uslubida.
- **Google Play AccessibilityService siyosati:** ilovaning asosiy funksiyasi ota-ona nazorati bo'lgani uchun aniq "prominent disclosure" va Play Console deklaratsiyasi tayyorlanadi. Rad etilish xavfi borligi sababli zaxira kanal sifatida APK (rasmiy sayt) va mahalliy do'konlar ko'rib chiqiladi.
  https://support.google.com/googleplay/android-developer/answer/10964491

---

## 5. Texnik arxitektura bo'yicha qisqa tavsiyalar

| Platforma | Asosiy API va texnologiyalar | Izoh |
|---|---|---|
| **Android (bola)** | `DevicePolicyManager` (Device Owner QR provisioning yoki Device Admin), `AccessibilityService`, `UsageStatsManager`, `VpnService` (lokal DNS va SNI filtr), `setAlwaysOnVpnPackage(lockdown)`, `UserManager` cheklovlari, FCM high-priority, WorkManager, Geofencing API | Ikki rejim: "Maksimal himoya" (Device Owner, reset talab qiladi) va "Tez o'rnatish" (Accessibility). Android Management API bilan Google'ning "personal usage" cheklovlarini o'rganish kerak. |
| **iOS (bola)** | `FamilyControls` (`.child`), `ManagedSettings` (shield, webContent, `denyAppRemoval`), `DeviceActivity` (monitor extension), `DeviceActivityReport`, ShieldConfiguration extension (o'zbek tilidagi blok ekrani), APNs | Family Controls entitlement uchun Apple'ga ariza berish kerak. Ota-ona qurilmasiga faqat eventlar yuboriladi, batafsil statistika yuborilmaydi. |
| **Windows** | Windows Service (SYSTEM), WFP (yoki boshlanishiga lokal DNS proxy va firewall qoidalari), Chrome/Edge/Firefox enterprise siyosatlari, ETW/WMI jarayon monitoringi, DACL va watchdog orqali tamper protection, bola uchun standart hisob | MVP'da kernel drayversiz (user-mode WFP API + DNS) qilish mumkin, bu sertifikatlash muammolarini kamaytiradi. |
| **macOS (v2)** | NetworkExtension (System Extension: NEFilterDataProvider / NEDNSProxyProvider), EndpointSecurity, MDM profil | Notarization va foydalanuvchi ruxsati talab qilinadi. |
| **Backend** | Siyosat xizmati (versiyalangan JSON), push gateway, DNS resolver (o'z kategoriya bazasi va NextDNS/CleanBrowsing uslubida), analitika, Click/Payme billing | Ma'lumotlar O'zbekistondagi data-markazda saqlanadi. |

---

## 6. Tavsiya etilgan funksiyalar ro'yxati (MVP va v2)

### 6.1. Brend nomi takliflari
| Nom | Ma'nosi va afzalligi |
|---|---|
| **Posbon** (asosiy tavsiya) | "Qo'riqchi, posbon". O'zbek va rus tilida talaffuz qilish oson, ishonch uyg'otadi, qisqa (posbon.uz). |
| Qalqon / Qalqon Kids | "Qalqon". Himoyani ifodalaydi. |
| Oila Qalqoni | "Oila qalqoni". Oilaviy mahsulot ekanligini bildiradi. |
| Ko'zmunchoq | Madaniy ramz (ko'z tegishidan himoya), esda qolarli, lekin xalqaro miqyosda tushunarsiz. |
| Bolajon Safe | Bolalarga yo'naltirilgan, ikki tilli nom. |

Eslatma: tanlangan nom bo'yicha domen, Telegram handle, App Store/Play nomi va Intellektual mulk agentligi bazasida tovar belgisi mavjudligini tekshirish kerak.

### 6.2. MVP (birinchi versiya, taxminan 4–6 oy)
**Ota-ona ilovasi (Android + iOS) va veb-panel:**
1. QR orqali bolaning qurilmasini ulash, yosh bo'yicha tayyor shablonlar.
2. **Dashboard:** bugungi ekran vaqti, top ilovalar, bloklangan urinishlar, qurilma holati (onlayn, batareya, himoya yoqilganmi).
3. **Ekran vaqti:** kunlik byudjet, ilova va kategoriya limitlari, jadvallar (dars vaqti, uyqu, oilaviy ovqat), "Darhol bloklash" va "Pauza" tugmalari.
4. **Ilovalar:** bloklash, ruxsat berish, yangi o'rnatilgan ilovani tasdiqlash.
5. **Veb-filtr:** kategoriyalar (18+, qimor, zo'ravonlik, VPN/proksi, ijtimoiy tarmoqlar), SafeSearch va YouTube Restricted majburlash, oq va qora ro'yxat.
6. **"Ruxsat so'rash" va "Qo'shimcha vaqt so'rash"** oqimlari, push orqali bir tugma bilan javob.
7. **Joylashuv:** talab bo'yicha va geofence (uy, maktab), batareya tejovchi rejimda. SOS tugmasi.
8. **Aylanib o'tishga qarshi signallar:** himoya o'chirildi, VPN o'rnatildi, vaqt o'zgartirildi, qurilma oflayn.
9. **Haftalik hisobot** (push va Telegram bot orqali).
10. Interfeys tillari: o'zbek (lotin va kirill), rus.
11. **Billing:** Click va Payme, bepul sinov.

**Bola ilovasi (Android, asosiy e'tibor):** Device Owner yoki Accessibility rejimi, lokal VpnService DNS filtr, uninstall himoyasi, "Mening qoidalarim" ekrani, qolgan vaqt vidjeti, o'zbek tilidagi blok sahifalari.

**Bola (iOS):** FamilyControls, ManagedSettings va DeviceActivity: ilova va kategoriya limitlari, jadvallar, veb-filtr, ilovani o'chirishni taqiqlash.

**Windows agenti (MVP oxirida yoki MVP+):** ekran vaqti, ilova va o'yin limitlari (Roblox, Steam, Minecraft), DNS filtr, brauzer siyosatlari, tamper protection.

### 6.3. v2 (6–12 oy)
1. **Vazifalar va mukofotlar** tizimi (tangalar, streak, ta'limiy ilovalarga bonus).
2. **YouTube Shorts va Instagram Reels** uchun alohida limit yoki bloklash (Android Accessibility).
3. **Telegram xavfsizlik moduli:** xavfli kanallarni kalit so'zlar asosida aniqlash, o'zbek va rus tillaridagi lug'at bilan.
4. **AI xavf signallari** (qurilmada ishlaydigan model): bezorilik, o'z joniga qasd qilish, qimor, onlayn firibgarlik. Ota-onaga faqat xulosa yuboriladi, matn yuborilmaydi (Bark yondashuvi, lekin maxfiylik bilan).
5. **Nomaqbul rasmlarni qurilmada aniqlash** (Canopy uslubida, on-device ML).
6. **macOS** agenti, Chromebook.
7. **Router va oilaviy DNS profili** (Smart TV, konsollar).
8. **Ikkinchi ota-ona** va buvi/bobo uchun cheklangan rollar.
9. **Oilaviy shartnoma** va yoshga qarab avtomatik avtonomiya.
10. **Maktab rejimi:** maktab bilan integratsiya, dars vaqtida avtomatik cheklov (Tikoncha bilan raqobat yoki hamkorlik).
11. **O'yin ichidagi xaridlarni tasdiqlash** oqimi.
12. **Telegram bot** ota-ona paneli sifatida (ko'p ota-onalar alohida ilova o'rnatishni xohlamaydi).
13. Qozog'iston, Qirg'iziston va Tojikiston bozorlari (qozoq va qirg'iz tillari).

### 6.4. O'zbekiston bozori uchun narx taklifi
Kontekst: o'rtacha ish haqi taxminan 7,27 mln so'm (Toshkentda 12,3 mln). Kaspersky Safe Kids yiliga taxminan $15, Kids360 oyiga 229–449 RUB (taxminan 30–60 ming so'm), Tikoncha esa bepul deb e'lon qilingan. Kurs taxminan 12 000 so'm = $1 deb olindi.

| Tarif | Narx | Nimalar kiradi |
|---|---|---|
| **Bepul** | 0 so'm | 1 bola, 1 qurilma: asosiy ekran vaqti, 1 ta jadval, veb-filtr (18+ va qimor), joylashuv (talab bo'yicha), haftalik hisobot |
| **Oila** (asosiy) | **29 000 so'm/oy** yoki **249 000 so'm/yil** (~$20, 28% tejash) | 5 tagacha bola va 10 tagacha qurilma (telefon va Windows), barcha limitlar va jadvallar, VPN va aylanib o'tishga qarshi himoya, geofence, so'rovlar, to'liq hisobotlar |
| **Oila Plus** (v2) | **49 000 so'm/oy** yoki **399 000 so'm/yil** | Oila tarifi + AI xavf signallari, Telegram moduli, Shorts/Reels nazorati, vazifa va mukofotlar, macOS, ustuvor qo'llab-quvvatlash |

**Qo'shimcha takliflar:**
- 14 kunlik bepul sinov (karta talab qilinmaydi).
- Click va Payme'da "avtoto'lov", yangilanishdan oldin eslatma beriladi.
- **B2B2C:** mobil operatorlar (Ucell, Beeline, Mobiuz, Uzmobile) bilan balansdan yechiladigan obuna (Rossiya va Belarusda Kaspersky shu modelda sotiladi, masalan A1 Belarus). Banklar (Click, Payme Plus, Uzum) bilan bundle. Maktablar uchun ommaviy litsenziya.
- Sentyabr ("Maktabga tayyorgarlik") va yozgi ta'til uchun mavsumiy aksiyalar.
- Narx Kids360 bilan taxminan bir darajada va Kaspersky'dan biroz yuqori, lekin o'zbek tili, mahalliy to'lov va mahalliy qo'llab-quvvatlash bilan oqlanadi. **Bepul tarif** Tikoncha bilan raqobatlashish uchun zarur.

---

## 7. Xavflar va ochiq savollar
1. **Google Play siyosati** (AccessibilityService, VpnService, Device Admin): rad etilish xavfi bor. Deklaratsiyalarni oldindan tayyorlash kerak.
2. **Apple Family Controls entitlement:** tasdiqlash jarayoni bir necha hafta davom etishi mumkin.
3. **Device Owner** zavod sozlamalariga qaytarishni talab qiladi. Ko'p ota-onalar bunga rozi bo'lmaydi, shuning uchun ikki rejim kerak.
4. **Shaxsiy ma'lumotlar lokalizatsiyasi** va bolalar ma'lumotlari bo'yicha O'zbekiston qonunchiligi: yuridik tekshiruv kerak.
5. **Tikoncha** davlat tomonidan maktablarda bepul joriy qilinsa, B2C talab kamayishi mumkin. Variant: hamkorlik yoki maktabdan tashqari va oilaviy qamrov bilan farqlanish.
6. 16 yoshgacha ijtimoiy tarmoq cheklovi qabul qilinsa, "ota-ona roziligi" va yosh tekshiruvi uchun talab oshadi. Bu imkoniyat.
7. Ushbu hisobotdagi ba'zi narx va reytinglar ikkilamchi manbalardan olingan va tez o'zgaradi. Har chorakda yangilab turish kerak.

---

## 8. Manbalar (asosiylari)
**Sharh saytlari va reytinglar**
- Tom's Guide: https://www.tomsguide.com/us/best-parental-control-apps,review-2258.html
- Security.org: https://security.org/parental-controls/best , https://www.security.org/parental-controls/qustodio/ , https://www.security.org/parental-controls/bark/ , https://www.security.org/parental-controls/aura/
- SafeWise: https://www.safewise.com/kids-safety/parental-control-apps/ , https://www.safewise.com/kids-safety/parental-control-apps/boomerang/ , https://www.safewise.com/kids-safety/parental-control-apps/canopy/
- TechRadar: https://www.techradar.com/best/parental-control
- SafetyDetectives: https://www.safetydetectives.com/best-parental-control/
- PCMag (2024, Yahoo orqali): https://tech.yahoo.com/general/articles/best-parental-control-software-2024-140000206.html
- Common Sense Media: https://www.commonsensemedia.org/articles/parents-ultimate-guide-to-parental-controls
- AAP: https://www.aap.org/en/patient-care/media-and-children/center-of-excellence-on-social-media-and-youth-mental-health/qa-portal/qa-portal-library/qa-portal-library-questions/balancing-online-safety-and-independence-parental-monitoring-by-age/
- AV-Comparatives (Kaspersky 2026): https://av-comparatives.org/tests/parental-control-review-2026-kaspersky-safe-kids-for-windows/
- Wirecutter: ushbu tadqiqotda joriy sahifa topilmadi.

**Foydalanuvchi sharhlari**
- Trustpilot Qustodio: https://ca.trustpilot.com/review/www.qustodio.com?page=2
- Trustpilot Kidslox: https://ca.trustpilot.com/review/kidslox.com?page=2
- Trustpilot Bark: https://fi.trustpilot.com/review/bark.us
- Sikayetvar (Family Link): https://www.sikayetvar.com/en/family-link-us
- Kaspersky forumi: https://forum.kaspersky.com/topic/9-%D0%BC%D0%B5%D1%81%D1%8F%D1%86%D0%B5%D0%B2-%D1%81-safe-kids-37038/
- Apple Developer Forums (Family Controls): https://developer.apple.com/forums/tags/family-controls , https://developer.apple.com/forums/thread/836341

**Yangiliklar (2026)**
- Google Family Link va 13 yosh: https://www.aljazeera.com/economy/2026/1/14/child-rights-org-says-google-undermines-parental-control-of-child-accounts , https://www.bitdefender.com/en-us/blog/hotforsecurity/google-backtracks-on-teen-parental-controls-after-public-backlash
- Apple Screen Time muammolari: https://www.bgr.com/2283944/apple-parental-control-update-problems-for-users/
- Microsoft Family Safety deprecated: https://www.ghacks.net/2026/11/25/microsoft-deprecates-bluetooth-file-transfers-and-the-family-safety-app-in-windows-11/
- mSpy ma'lumotlar sizib chiqishi: https://www.malwarebytes.com/blog/news/2024/05/dangerous-monitoring-tool-mspy-suffers-data-breach-exposes-customer-details

**Texnik hujjatlar**
- Android DPC network/VPN: https://developer.android.com/work/dpc/network-telephony
- Android VpnService: https://developer.android.com/develop/connectivity/vpn
- Google Play Accessibility siyosati: https://support.google.com/googleplay/android-developer/answer/10964491
- Apple ManagedSettings: https://developer.apple.com/documentation/managedsettings
- Windows Filtering Platform: https://learn.microsoft.com/en-us/windows/win32/fwp/about-windows-filtering-platform
- CleanBrowsing va NextDNS: https://cleanbrowsing.org/compare/nextdns

**O'zbekiston**
- Bolalar ilovalari (Kaspersky, 2026): https://podrobno.uz/cat/obchestvo/youtube-telegram-i-roblox-stali-samymi-populyarnymi-prilozheniyami-sredi-detey-v-uzbekistane/
- StatCounter: https://gs.statcounter.com/os-market-share/mobile/uzbekistan
- Ish haqi: https://zamin.uz/en/economy/225656-average-monthly-salary-in-uzbekistan-reached-7-27-million-soums.html
- To'lov bozori: https://kun.uz/en/news/2026/05/19/how-do-people-in-uzbekistan-pay-and-who-leads-the-market
- Apple Pay va Humo/Uzcard: https://cbu.uz/en/press_center/releases/4929729/ , https://www.spot.uz/en/2026/11/17/apple-pay-cards/
- Payme Subscribe API: https://joyida.github.io/payme/api/subscribe-protocol.html
- Click Avtoto'lov: https://click.uz/en/auto-payment
- Ijtimoiy tarmoqlar cheklovi: https://timesca.com/uzbekistan-weighs-social-media-restrictions-for-children-under-16/
- Tikoncha: https://kun.uz/news/2026/07/10/onlayn-qimor-va-raqamli-qaramlikdan-himoya-200-ming-dollarlik-tikoncha-ilovasi-osmirlarni-virtual-tuzoqdan-qanday-asraydi
- Kids360: https://apps.apple.com/ru/app/%D1%80%D0%BE%D0%B4%D0%B8%D1%82%D0%B5%D0%BB%D1%8C%D1%81%D0%BA%D0%B8%D0%B9-%D0%BA%D0%BE%D0%BD%D1%82%D1%80%D0%BE%D0%BB%D1%8C-kids360/id1596059191
