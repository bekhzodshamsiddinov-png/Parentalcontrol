'use strict';
// Qalqon ota-ona paneli. Xavfsizlik: innerHTML ishlatilmaydi — barcha matn textContent orqali.
(function () {
  const $app = document.getElementById('app');
  let D = null;            // /api/status javobi
  let page = 'home';
  let timer = null;

  const DAYS = ['Yak', 'Du', 'Se', 'Chor', 'Pay', 'Ju', 'Shan'];
  const DAY_ORDER = [1, 2, 3, 4, 5, 6, 0];
  const CATS = {
    adult: ['Kattalar uchun (18+)', 'Pornografiya va shunga o\'xshash saytlar'],
    gambling: ['Qimor va bukmekerlar', '1xBet, Mostbet, Melbet, kazinolar'],
    vpn: ['VPN, proksi, yashirin DNS', 'Filtrni aylanib o\'tish vositalari'],
    games: ['O\'yin saytlari', 'Steam, Roblox, Epic, onlayn o\'yinlar'],
    social: ['Ijtimoiy tarmoqlar', 'TikTok, Instagram, Facebook, VK'],
    video: ['Video saytlar', 'YouTube, Twitch, kinolar'],
    chat: ['Messenjer va chatlar', 'Telegram, Discord, anonim chatlar'],
  };
  const PRESETS = [
    ['Roblox', 'robloxplayerbeta.exe'], ['Minecraft', 'minecraft.exe'], ['Steam', 'steam.exe'],
    ['Steam o\'yinlari', '\\steamapps\\common\\'], ['Epic Games', 'epicgameslauncher.exe'], ['Telegram', 'telegram.exe'],
    ['Discord', 'discord.exe'], ['TikTok', 'tiktok.exe'], ['BlueStacks (Android emulyator)', 'hd-player.exe'],
    ['CS2', 'cs2.exe'], ['Dota 2', 'dota2.exe'], ['Valorant', 'valorant.exe'],
  ];

  function h(tag, attrs, ...kids) {
    const el = document.createElement(tag);
    if (attrs) for (const [k, v] of Object.entries(attrs)) {
      if (v === undefined || v === null || v === false) continue;
      if (k.startsWith('on')) el.addEventListener(k.slice(2), v);
      else if (k === 'class') el.className = v;
      else if (k === 'value') el.value = v;
      else if (k === 'checked') el.checked = !!v;
      else el.setAttribute(k, v === true ? '' : String(v));
    }
    for (const c of kids.flat()) {
      if (c === null || c === undefined || c === false) continue;
      el.append(c instanceof Node ? c : document.createTextNode(String(c)));
    }
    return el;
  }

  async function api(method, path, body) {
    const opt = { method, headers: { 'X-Qalqon': '1' }, credentials: 'same-origin' };
    if (body !== undefined) { opt.headers['Content-Type'] = 'application/json'; opt.body = JSON.stringify(body); }
    const r = await fetch(path, opt);
    let j = {};
    try { j = await r.json(); } catch (e) { /* bo'sh */ }
    if (r.status === 401 && path !== '/api/login') { D = null; renderLogin(); throw new Error('Sessiya tugadi'); }
    if (!r.ok) { const e = new Error(j.error || ('Xato ' + r.status)); e.data = j; throw e; }
    return j;
  }

  let toastT = null;
  function toast(msg, bad) {
    document.querySelectorAll('.toast').forEach((t) => t.remove());
    const t = h('div', { class: 'toast' + (bad ? ' bad' : '') }, msg);
    document.body.append(t);
    clearTimeout(toastT);
    toastT = setTimeout(() => t.remove(), 2600);
  }

  function logo() {
    const ns = 'http://www.w3.org/2000/svg';
    const svg = document.createElementNS(ns, 'svg');
    svg.setAttribute('viewBox', '0 0 64 64');
    const p1 = document.createElementNS(ns, 'path');
    p1.setAttribute('d', 'M32 4 8 13v17c0 15 10 26 24 30 14-4 24-15 24-30V13L32 4z');
    p1.setAttribute('fill', '#6366f1');
    const p2 = document.createElementNS(ns, 'path');
    p2.setAttribute('d', 'm22 32 7 7 13-14');
    p2.setAttribute('stroke', '#fff'); p2.setAttribute('stroke-width', '5'); p2.setAttribute('fill', 'none');
    p2.setAttribute('stroke-linecap', 'round'); p2.setAttribute('stroke-linejoin', 'round');
    svg.append(p1, p2);
    return h('div', { class: 'logo' }, svg, 'Qalqon');
  }

  const fmt = (m) => (m < 0 ? 'Cheksiz' : m >= 60 ? Math.floor(m / 60) + ' soat ' + (m % 60 ? (m % 60) + ' daq' : '') : m + ' daq');
  const fmtTime = (s) => { const d = new Date(s); return d.toLocaleString('uz-UZ', { day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit' }); };

  // ---------- Kirish ----------
  async function renderLogin() {
    clearInterval(timer);
    let s = {};
    try { s = await api('GET', '/api/session'); } catch (e) { /* */ }
    if (s.authed) { return start(); }
    const err = h('div', { class: 'err' });
    const inp = h('input', { class: 'pin', type: 'password', inputmode: 'numeric', autocomplete: 'off', maxlength: '64', placeholder: '••••••', 'aria-label': 'PIN kod' });
    const btn = h('button', { class: 'btn block', type: 'submit' }, 'Kirish');
    const lockMsg = (sec) => { err.textContent = 'Juda ko\'p noto\'g\'ri urinish. ' + Math.ceil(sec / 60) + ' daqiqadan so\'ng qayta urinib ko\'ring.'; };
    if (s.lockedOut) lockMsg(s.retryIn);
    const form = h('form', { onsubmit: async (e) => {
      e.preventDefault();
      btn.disabled = true; err.textContent = '';
      try { await api('POST', '/api/login', { pin: inp.value }); inp.value = ''; start(); }
      catch (ex) {
        if (ex.data && ex.data.retryIn > 0) lockMsg(ex.data.retryIn); else err.textContent = ex.message;
        inp.value = ''; inp.focus();
      } finally { btn.disabled = false; }
    } }, inp, err, btn);
    $app.replaceChildren(h('div', { class: 'login' }, logo(), h('h1', null, 'Ota-ona paneli'),
      h('p', { class: 'muted' }, 'Davom etish uchun o\'rnatishda tanlagan PIN kodingizni kiriting.'), form,
      h('p', { class: 'muted small' }, 'PIN 5 marta xato kiritilsa, panel vaqtincha bloklanadi.')));
    inp.focus();
  }

  async function start() {
    await refresh();
    clearInterval(timer);
    timer = setInterval(() => { if (!document.hidden) refresh(true); }, 15000);
  }

  async function refresh(quiet) {
    try { D = await api('GET', '/api/status'); render(); }
    catch (e) { if (!quiet) toast(e.message, true); }
  }

  async function saveCfg(mut, okMsg) {
    const c = structuredClone(D.config);
    mut(c);
    try {
      const r = await api('PUT', '/api/config', c);
      D.config = r.config; render(); toast(okMsg || 'Saqlandi ✓');
    } catch (e) { toast(e.message, true); render(); }
  }

  async function act(body, msg) {
    try { await api('POST', '/api/action', body); await refresh(); toast(msg); } catch (e) { toast(e.message, true); }
  }

  // ---------- Qobiq ----------
  const NAV = [['home', 'Bosh sahifa'], ['time', 'Vaqt va jadval'], ['web', 'Saytlar'], ['apps', 'Ilovalar va o\'yinlar'], ['log', 'Jurnal va hisobot'], ['settings', 'Sozlamalar']];

  function render() {
    if (!D) return;
    const pending = D.requests.filter((r) => r.status === 'pending').length;
    const side = h('nav', { class: 'side' }, logo(),
      NAV.map(([id, label]) => h('button', { class: 'nav' + (page === id ? ' on' : ''), onclick: () => { page = id; render(); } }, label,
        id === 'home' && pending ? h('span', { class: 'cnt' }, pending) : null)),
      h('div', { class: 'foot muted small' }, 'Farzand: ', h('b', null, D.config.childName)));
    const main = h('main', null, PAGES[page]());
    const y = window.scrollY;
    $app.replaceChildren(h('div', { class: 'shell' }, side, main));
    window.scrollTo(0, y);
  }

  function sw(on, onchange, label) {
    return h('button', { class: 'sw' + (on ? ' on' : ''), role: 'switch', 'aria-checked': on ? 'true' : 'false', 'aria-label': label || '', onclick: onchange });
  }

  function bar(v, max) {
    const pct = max > 0 ? Math.min(100, Math.round((v / max) * 100)) : 0;
    const inner = h('div'); inner.style.width = pct + '%';
    return h('div', { class: 'bar' + (pct >= 100 ? ' over' : pct >= 80 ? ' warn' : '') }, inner);
  }

  // ---------- Sahifalar ----------
  const PAGES = {
    home() {
      const s = D.status, u = D.usage;
      const reasonTxt = { paused: 'Siz qulfladingiz', bedtime: 'Uxlash vaqti', limit: 'Kunlik limit tugadi' };
      const pend = D.requests.filter((r) => r.status === 'pending');
      return [
        h('h2', null, 'Salom! 👋'), h('p', { class: 'sub' }, D.config.childName + ' — bugungi holat'),
        D.warnings.length ? h('div', { class: 'warnbox' }, h('b', null, 'Diqqat: '), D.warnings.join(' • ')) : null,
        s.locked ? h('div', { class: 'lockbox' }, h('div', { class: 'grow' }, h('div', { class: 'small' }, 'KOMPYUTER QULFLANGAN'), h('div', { class: 'stat' }, reasonTxt[s.reason] || 'Qulflangan'), s.until ? h('div', null, 'Ochilish vaqti: ' + s.until) : null),
          s.reason === 'paused' ? h('button', { class: 'btn ghost', onclick: () => act({ action: 'unlock' }, 'Qulf ochildi') }, 'Qulfni ochish') : h('button', { class: 'btn ghost', onclick: () => act({ action: 'bonus', minutes: 30 }, '+30 daqiqa berildi') }, '+30 daqiqa berish')) : null,
        h('div', { class: 'grid g3' },
          h('div', { class: 'card' }, h('div', { class: 'muted small' }, 'Bugun ishlatildi'), h('div', { class: 'stat' }, fmt(s.used)), s.limit >= 0 ? bar(s.used, s.limit) : null, h('div', { class: 'muted small' }, s.limit >= 0 ? 'Limit: ' + fmt(s.limit) + (u.bonus ? ' (bonus ' + (u.bonus > 0 ? '+' : '') + u.bonus + ')' : '') : 'Bugun limit yo\'q')),
          h('div', { class: 'card' }, h('div', { class: 'muted small' }, 'Qolgan vaqt'), h('div', { class: 'stat' }, s.remaining < 0 ? '∞' : fmt(s.remaining)),
            h('div', null, s.locked ? h('span', { class: 'pill bad' }, '● Qulflangan') : s.warn ? h('span', { class: 'pill wn' }, '● Tez orada tugaydi') : h('span', { class: 'pill ok' }, '● Faol'))),
          h('div', { class: 'card' }, h('div', { class: 'muted small' }, 'Bugun bloklandi'), h('div', { class: 'stat' }, u.blocked || 0), h('div', { class: 'muted small' }, 'sayt va ilova urinishlari'))),
        h('div', { class: 'grid g2', style: null },
          h('div', { class: 'card' }, h('h3', null, 'Tezkor amallar'),
            h('div', { class: 'chips' },
              s.reason === 'paused' ? h('button', { class: 'btn green', onclick: () => act({ action: 'unlock' }, 'Qulf ochildi') }, '🔓 Qulfni ochish')
                : h('button', { class: 'btn red', onclick: () => act({ action: 'lock' }, 'Kompyuter qulflandi') }, '🔒 Hozir qulflash'),
              [15, 30, 60].map((m) => h('button', { class: 'btn ghost', onclick: () => act({ action: 'bonus', minutes: m }, '+' + m + ' daqiqa berildi') }, '+' + m + ' daq')),
              h('button', { class: 'btn ghost', onclick: () => act({ action: 'bonus', minutes: -15 }, '15 daqiqa ayirildi') }, '−15 daq'))),
          h('div', { class: 'card' }, h('h3', null, 'Vaqt so\'rovlari ' + (pend.length ? '(' + pend.length + ')' : '')),
            pend.length ? pend.map((r) => h('div', { class: 'row' }, h('div', { class: 'grow' }, h('div', { class: 't' }, '+' + r.minutes + ' daqiqa'), h('div', { class: 'muted small trunc' }, (r.reason || 'Sabab ko\'rsatilmagan') + ' · ' + fmtTime(r.time))),
              h('button', { class: 'btn green', onclick: () => answer(r.id, true) }, 'Ruxsat'), h('button', { class: 'btn ghost', onclick: () => answer(r.id, false) }, 'Rad')))
              : h('div', { class: 'muted' }, 'Yangi so\'rov yo\'q. Bola qulf oynasidan qo\'shimcha vaqt so\'rashi mumkin.'))),
        h('div', { class: 'card', style: null }, h('h3', null, 'So\'nggi hodisalar'), events(D.events.slice(0, 8)), h('button', { class: 'btn ghost', onclick: () => { page = 'log'; render(); } }, 'Hammasini ko\'rish →')),
      ];
    },

    time() {
      const L = D.config.limits;
      const dayInputs = DAY_ORDER.map((d) => {
        const v = L.daily[d];
        const inp = h('input', { class: 'inp', type: 'number', min: 0, max: 1440, step: 15, value: v >= 1440 ? '' : v, placeholder: '∞', 'aria-label': DAYS[d] + ' daqiqa' });
        inp.addEventListener('change', () => {
          const n = inp.value === '' ? 1440 : Math.max(0, Math.min(1440, parseInt(inp.value, 10) || 0));
          saveCfg((c) => { c.limits.daily[d] = n; });
        });
        return h('label', null, DAYS[d], inp);
      });
      const tStart = h('input', { class: 'inp', type: 'time', value: L.bedtime.start });
      const tEnd = h('input', { class: 'inp', type: 'time', value: L.bedtime.end });
      const saveBed = () => saveCfg((c) => { c.limits.bedtime.start = tStart.value; c.limits.bedtime.end = tEnd.value; });
      tStart.addEventListener('change', saveBed); tEnd.addEventListener('change', saveBed);
      const warn = h('input', { class: 'inp num', type: 'number', min: 0, max: 60, value: L.warnMinutes });
      warn.addEventListener('change', () => saveCfg((c) => { c.limits.warnMinutes = Math.max(0, Math.min(60, parseInt(warn.value, 10) || 0)); }));
      return [
        h('h2', null, 'Vaqt va jadval'), h('p', { class: 'sub' }, 'Kompyuterdan kunlik foydalanish vaqti va uxlash vaqti'),
        h('div', { class: 'card' }, h('div', { class: 'row' }, h('div', { class: 'grow' }, h('div', { class: 't' }, 'Vaqt cheklovlari'), h('div', { class: 'muted small' }, 'O\'chirilsa, kunlik limit va uxlash vaqti ishlamaydi')),
          sw(L.enabled, () => saveCfg((c) => { c.limits.enabled = !c.limits.enabled; }), 'Vaqt cheklovlari'))),
        h('div', { class: 'card', style: null }, h('h3', null, 'Kunlik limit (daqiqa)'), h('p', { class: 'muted small' }, 'Bo\'sh qoldirilsa — cheksiz. 0 — o\'sha kuni kompyuter ishlatilmaydi. Masalan: 120 = 2 soat.'), h('div', { class: 'days' }, dayInputs)),
        h('div', { class: 'card' }, h('div', { class: 'row' }, h('div', { class: 'grow' }, h('div', { class: 't' }, 'Uxlash vaqti'), h('div', { class: 'muted small' }, 'Bu oraliqda kompyuter qulflanadi')),
          sw(L.bedtime.enabled, () => saveCfg((c) => { c.limits.bedtime.enabled = !c.limits.bedtime.enabled; }), 'Uxlash vaqti')),
          h('div', { class: 'addrow' }, h('span', { class: 'muted' }, 'Boshlanishi'), tStart, h('span', { class: 'muted' }, 'Tugashi'), tEnd)),
        h('div', { class: 'card' }, h('div', { class: 'row' }, h('div', { class: 'grow' }, h('div', { class: 't' }, 'Oldindan ogohlantirish'), h('div', { class: 'muted small' }, 'Qulflanishdan necha daqiqa oldin bolaga xabar chiqadi')), warn)),
      ];
    },

    web() {
      const W = D.config.web;
      const list = (key, title, hint, ph) => {
        const inp = h('input', { class: 'inp', placeholder: ph, maxlength: 255 });
        const add = () => {
          const v = inp.value.trim(); if (!v) return;
          saveCfg((c) => { c.web[key] = [...c.web[key], v]; }, 'Qo\'shildi ✓');
        };
        inp.addEventListener('keydown', (e) => { if (e.key === 'Enter') add(); });
        return h('div', { class: 'card' }, h('h3', null, title), h('p', { class: 'muted small' }, hint),
          h('div', { class: 'addrow' }, inp, h('button', { class: 'btn', onclick: add }, 'Qo\'shish')),
          h('div', { class: 'chips' }, W[key].map((d) => h('span', { class: 'chip' }, d, h('button', { 'aria-label': 'O\'chirish ' + d, onclick: () => saveCfg((c) => { c.web[key] = c.web[key].filter((x) => x !== d); }, 'O\'chirildi') }, '×')))));
      };
      const yt = h('select', { class: 'inp' }, [['off', 'O\'chiq'], ['moderate', 'O\'rtacha cheklov'], ['strict', 'Qat\'iy cheklov']].map(([v, l]) => h('option', { value: v }, l)));
      yt.value = W.youtube;
      yt.addEventListener('change', () => saveCfg((c) => { c.web.youtube = yt.value; }));
      const up = h('select', { class: 'inp' }, [['cloudflare-family', 'Cloudflare Family (tavsiya)'], ['adguard-family', 'AdGuard Family'], ['cleanbrowsing-family', 'CleanBrowsing Family']].map(([v, l]) => h('option', { value: v }, l)));
      up.value = W.upstream;
      up.addEventListener('change', () => saveCfg((c) => { c.web.upstream = up.value; }));
      return [
        h('h2', null, 'Saytlar'), h('p', { class: 'sub' }, 'Barcha brauzerlar va ilovalar uchun ishlaydi (Chrome, Edge, Yandex, Firefox, Opera, o\'yinlar)'),
        h('div', { class: 'card' }, h('h3', null, 'Kategoriyalar'), Object.keys(CATS).map((k) => h('div', { class: 'row' },
          h('div', { class: 'grow' }, h('div', { class: 't' }, CATS[k][0]), h('div', { class: 'muted small' }, CATS[k][1] + ' · ro\'yxatda ' + (D.categories[k] || 0) + ' domen' + (k === 'adult' ? ' + oilaviy DNS filtri' : ''))),
          sw(!!W.categories[k], () => saveCfg((c) => { c.web.categories[k] = !c.web.categories[k]; }), CATS[k][0])))),
        h('div', { class: 'grid g2', style: null },
          h('div', { class: 'card' }, h('div', { class: 'row' }, h('div', { class: 'grow' }, h('div', { class: 't' }, 'Xavfsiz qidiruv (SafeSearch)'), h('div', { class: 'muted small' }, 'Google, Bing, Yandex, DuckDuckGo')),
            sw(W.safeSearch, () => saveCfg((c) => { c.web.safeSearch = !c.web.safeSearch; }), 'SafeSearch')),
            h('div', { class: 'row' }, h('div', { class: 'grow' }, h('div', { class: 't' }, 'YouTube cheklangan rejimi')), yt)),
          h('div', { class: 'card' }, h('div', { class: 'row' }, h('div', { class: 'grow' }, h('div', { class: 't' }, 'Oilaviy DNS provayder'), h('div', { class: 'muted small' }, 'Zararli va 18+ saytlarni qo\'shimcha bloklaydi. Biri ishlamasa, avtomatik boshqasiga o\'tadi.')), up))),
        h('div', { class: 'grid g2', style: null },
          list('block', 'Qo\'shimcha bloklash', 'Har qanday saytni qo\'shing — barcha subdomenlari ham bloklanadi.', 'masalan: tiktok.com'),
          list('allow', 'Har doim ruxsat', 'Bu saytlar hech qachon bloklanmaydi (masalan, maktab platformasi).', 'masalan: kundalik.com')),
      ];
    },

    apps() {
      const A = D.config.apps;
      const name = h('input', { class: 'inp', placeholder: 'Nomi (masalan: Roblox)', maxlength: 60 });
      const match = h('input', { class: 'inp', placeholder: 'Fayl nomi: roblox.exe', maxlength: 120 });
      const lim = h('input', { class: 'inp num', type: 'number', min: 0, max: 1440, value: 0, title: '0 = butunlay bloklash' });
      const add = (n, m, l) => saveCfg((c) => { c.apps.rules = [...c.apps.rules.filter((r) => r.match !== m.toLowerCase()), { name: n || m, match: m, limit: l }]; }, 'Qoida qo\'shildi ✓');
      return [
        h('h2', null, 'Ilovalar va o\'yinlar'), h('p', { class: 'sub' }, 'Bloklangan ilova ochilishi bilan yopiladi va bolaga sababi ko\'rsatiladi'),
        h('div', { class: 'card' }, h('div', { class: 'row' }, h('div', { class: 'grow' }, h('div', { class: 't' }, 'Barcha mashhur o\'yinlarni bloklash'),
          h('div', { class: 'muted small' }, 'Steam, Epic, Roblox, Minecraft, Valorant, CS2, Dota 2, PUBG, Genshin, BlueStacks/LDPlayer va boshqa 60+ o\'yin. Nomi o\'zgartirilsa ham papka bo\'yicha aniqlanadi. Qulf vaqtida o\'yinlar har doim yopiladi.')),
          sw(A.blockGames, () => saveCfg((c) => { c.apps.blockGames = !c.apps.blockGames; }), 'O\'yinlarni bloklash'))),
        h('div', { class: 'card' }, h('h3', null, 'Ilova qoidalari'),
          A.rules.length ? A.rules.map((r) => {
            const used = (D.usage.apps || {})[r.match] || 0;
            return h('div', { class: 'row' }, h('div', { class: 'grow' }, h('div', { class: 't' }, r.name), h('div', { class: 'muted small trunc' }, r.match + ' · ' + (r.limit === 0 ? 'butunlay bloklangan' : 'kuniga ' + fmt(r.limit) + ', bugun ' + fmt(used)))),
              r.limit > 0 ? h('span', { class: used >= r.limit ? 'pill bad' : 'pill ok' }, used >= r.limit ? 'Tugadi' : 'Ruxsat') : h('span', { class: 'pill bad' }, 'Blok'),
              h('button', { class: 'btn ghost', onclick: () => saveCfg((c) => { c.apps.rules = c.apps.rules.filter((x) => x.match !== r.match); }, 'O\'chirildi') }, 'O\'chirish'));
          }) : h('div', { class: 'muted' }, 'Hali qoida yo\'q.'),
          h('div', { class: 'addrow' }, name, match, lim, h('span', { class: 'muted small' }, 'daq'), h('button', { class: 'btn', onclick: () => { if (match.value.trim()) add(name.value.trim(), match.value.trim(), Math.max(0, parseInt(lim.value, 10) || 0)); } }, 'Qo\'shish')),
          h('p', { class: 'muted small' }, 'Limit 0 — butunlay bloklash. Papka bo\'yicha bloklash uchun yo\'l bo\'lagini yozing, masalan \\steamapps\\common\\')),
        h('div', { class: 'card' }, h('h3', null, 'Tez qo\'shish'), h('div', { class: 'chips' }, PRESETS.map(([n, m]) => h('button', { class: 'btn ghost', onclick: () => add(n, m, 0) }, '+ ' + n)))),
      ];
    },

    log() {
      const hist = [...D.history.slice(-13), D.usage];
      const maxM = Math.max(60, ...hist.map((x) => x.minutes));
      return [
        h('h2', null, 'Jurnal va hisobot'), h('p', { class: 'sub' }, 'So\'nggi kunlardagi ekran vaqti va bloklangan urinishlar'),
        h('div', { class: 'card' }, h('h3', null, 'Ekran vaqti (daqiqa)'), h('div', { class: 'hist' }, hist.map((x) => {
          const i = h('i'); i.style.height = Math.max(3, Math.round((x.minutes / maxM) * 90)) + 'px'; i.title = x.minutes + ' daq';
          return h('div', null, h('span', null, x.minutes), i, (x.date || '').slice(5));
        }))),
        h('div', { class: 'card' }, h('h3', null, 'Hodisalar'), events(D.events)),
      ];
    },

    settings() {
      const P = D.config.protection;
      const nm = h('input', { class: 'inp', value: D.config.childName, maxlength: 40 });
      nm.addEventListener('change', () => saveCfg((c) => { c.childName = nm.value; }));
      const oldP = h('input', { class: 'inp', type: 'password', placeholder: 'Joriy PIN', autocomplete: 'off' });
      const newP = h('input', { class: 'inp', type: 'password', placeholder: 'Yangi PIN (kamida 6 belgi)', autocomplete: 'off' });
      const newP2 = h('input', { class: 'inp', type: 'password', placeholder: 'Yangi PIN takror', autocomplete: 'off' });
      const unP = h('input', { class: 'inp', type: 'password', placeholder: 'PIN', autocomplete: 'off' });
      const prot = (k, t, d) => h('div', { class: 'row' }, h('div', { class: 'grow' }, h('div', { class: 't' }, t), h('div', { class: 'muted small' }, d)), sw(P[k], () => saveCfg((c) => { c.protection[k] = !c.protection[k]; }), t));
      return [
        h('h2', null, 'Sozlamalar'), h('p', { class: 'sub' }, 'Himoya, PIN va dastur'),
        h('div', { class: 'card' }, h('h3', null, 'Farzand'), h('div', { class: 'addrow' }, nm)),
        h('div', { class: 'card' }, h('h3', null, 'Aylanib o\'tishdan himoya'),
          prot('blockUnmanagedBrowsers', 'Nazoratsiz brauzer va VPN ilovalarini yopish', 'Opera, Vivaldi, Tor, Psiphon, v2rayN, GoodbyeDPI kabi filtrni chetlab o\'tadigan dasturlar ochilishi bilan yopiladi'),
          prot('blockDnsBypass', 'Boshqa DNS serverlarni bloklash', 'Brauzer yoki ilova o\'z DNS serveridan foydalana olmaydi (53/853 portlar yopiladi)'),
          prot('browserPolicies', 'Brauzer siyosatlari', 'Inkognito rejimi, “Secure DNS” va mehmon rejimi o\'chiriladi (Chrome, Edge, Yandex, Firefox)'),
          prot('enforceAdmins', 'Administrator hisoblariga ham qo\'llash', 'Odatda ota-onaning administrator hisobida vaqt limiti va ilova bloklash ishlamaydi. Bola administrator hisobidan foydalansa, yoqing.'),
          prot('safeBoot', 'Xavfsiz rejimda ham ishlash', 'Kompyuter Safe Mode\'da yuklansa ham himoya ishlaydi')),
        h('div', { class: 'card' }, h('h3', null, 'PIN kodni almashtirish'), h('div', { class: 'addrow' }, oldP, newP, newP2,
          h('button', { class: 'btn', onclick: async () => {
            if (newP.value !== newP2.value) return toast('Yangi PINlar mos emas', true);
            try { await api('POST', '/api/pin', { old: oldP.value, new: newP.value }); toast('PIN almashtirildi. Qayta kiring.'); renderLogin(); }
            catch (e) { toast(e.message, true); }
          } }, 'Saqlash'))),
        h('div', { class: 'card' }, h('h3', null, 'Dasturni o\'chirish'), h('p', { class: 'muted small' }, 'Barcha himoya o\'chiriladi, DNS sozlamalari asl holiga qaytariladi.'),
          h('div', { class: 'addrow' }, unP, h('button', { class: 'btn red', onclick: async () => {
            if (!confirm('Qalqon butunlay o\'chirilsinmi?')) return;
            try { await api('POST', '/api/uninstall', { pin: unP.value }); clearInterval(timer); $app.replaceChildren(h('div', { class: 'login' }, logo(), h('h1', null, 'Dastur o\'chirilmoqda…'), h('p', { class: 'muted' }, 'Bir necha soniyadan so\'ng bu oynani yopishingiz mumkin.'))); }
            catch (e) { toast(e.message, true); }
          } }, 'O\'chirish'))),
        h('div', { class: 'card' }, h('h3', null, 'Tizim'), h('div', { class: 'muted small' }, 'DNS so\'rovlar: ' + D.dnsServed + ' · O\'rnatilgan: ' + (D.installed ? fmtTime(D.installed) : '—')),
          h('div', { class: 'addrow' }, h('button', { class: 'btn ghost', onclick: async () => { try { await api('POST', '/api/logout', {}); } catch (e) { /* */ } renderLogin(); } }, 'Chiqish'))),
      ];
    },
  };

  async function answer(id, approve) {
    try { await api('POST', '/api/requests/' + encodeURIComponent(id), { approve }); await refresh(); toast(approve ? 'Ruxsat berildi ✓' : 'Rad etildi'); }
    catch (e) { toast(e.message, true); }
  }

  function events(list) {
    if (!list.length) return h('div', { class: 'muted' }, 'Hozircha hodisa yo\'q.');
    const kind = { web: 'Sayt', app: 'Ilova', request: 'So\'rov', auth: 'PIN', tamper: 'Himoya', system: 'Tizim' };
    return h('div', null, list.map((e) => h('div', { class: 'row ev' }, h('span', { class: 'k ' + e.kind }, kind[e.kind] || e.kind),
      h('div', { class: 'grow trunc' }, e.detail + (e.category ? ' · ' + (CATS[e.category] ? CATS[e.category][0] : e.category) : '')), h('span', { class: 'muted small' }, fmtTime(e.time)))));
  }

  // Ota-ona paneli bolaning brauzerida ochiq qolib ketmasligi uchun: 5 daqiqa yashirin tursa — chiqish.
  let hiddenAt = 0;
  document.addEventListener('visibilitychange', () => {
    if (document.hidden) { hiddenAt = Date.now(); return; }
    if (D && hiddenAt && Date.now() - hiddenAt > 5 * 60 * 1000) {
      api('POST', '/api/logout', {}).catch(() => {}).finally(() => { D = null; renderLogin(); });
    }
  });

  renderLogin();
})();
