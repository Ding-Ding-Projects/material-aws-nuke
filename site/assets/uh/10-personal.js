/* Material aws-nuke website: personal, language-extra and focus features.
   School mode, focus modes, the narrator, scheduled settings, personal wording and the dim sum surprise.
   Everything here stays in this browser. Nothing is sent anywhere except the optional settings URL
   that the visitor types in themselves, and the public dim sum photos. */
(() => {
  'use strict';
  const Site = window.Site;
  if (!Site) return;
  const { h, ic, $, $$, S } = Site;
  const root = document.documentElement;
  const page = Site.page || document.body.dataset.page || '';
  const M = (id, en, yue) => Site.message(id, { en, yue });
  const rawSetItem = Storage.prototype.setItem;
  const store = {
    get(k) { try { return localStorage.getItem(k); } catch { return null; } },
    set(k, v) { try { rawSetItem.call(localStorage, k, v); return true; } catch { return false; } },
    del(k) { try { localStorage.removeItem(k); return true; } catch { return false; } },
  };
  const storageOk = (() => { try { rawSetItem.call(localStorage, '__uh_probe', '1'); localStorage.removeItem('__uh_probe'); return true; } catch { return false; } })();
  const readJSON = (k) => { const raw = store.get(k); if (raw == null) return { ok: true, v: null }; try { return { ok: true, v: JSON.parse(raw) }; } catch { return { ok: false, v: null }; } };
  const clamp = (v, a, b) => Math.max(a, Math.min(b, Number.isFinite(Number(v)) ? Number(v) : a));
  const reducedMotion = () => root.classList.contains('still') || root.classList.contains('uh-lowstim') || matchMedia('(prefers-reduced-motion: reduce)').matches;
  const zone = () => { try { return Intl.DateTimeFormat().resolvedOptions().timeZone || 'the time zone of this device'; } catch { return 'the time zone of this device'; } };
  const clock = (d) => d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
  const dur = (ms) => { const s = Math.max(0, Math.floor(ms / 1000)); const hh = Math.floor(s / 3600); const mm = Math.floor((s % 3600) / 60); const ss = s % 60; return hh ? `${hh}:${String(mm).padStart(2, '0')}:${String(ss).padStart(2, '0')}` : `${mm}:${String(ss).padStart(2, '0')}`; };
  const textOf = (el) => (el ? (el.textContent || '').replace(/\s+/g, ' ').trim() : '');

  // Messages that carry extra variables keep them here, so the narrator can speak the other language exactly.
  const lastVars = new Map();
  const notify = (id, vars = {}, kind) => { lastVars.set(id, vars); return Site.notify(id, vars, kind); };

  // ---------- Defaults for the settings this module keeps in the shared settings record ----------
  const MY_DEFAULTS = { adhdFocus: false, adhdLowStim: false, adhdTime: false, adhdOne: false, adhdMomentum: false, adhdOnePos: {}, adhdNext: '', adhdSnooze: 0,
    narrate: false, narrLang: 'en', voiceEn: '', voiceEnName: '', voiceYue: '', voiceYueName: '', narrRate: 1, narrPitch: 1 };
  for (const [k, v] of Object.entries(MY_DEFAULTS)) { Site.DEFAULTS[k] = v; if (!(k in S)) S[k] = JSON.parse(JSON.stringify(v)); }

  // ---------- Small hardware controls ----------
  function segs(opts, val, change, label) {
    return h('div.segs.uh-c', { role: 'radiogroup', 'aria-label': label }, opts.map(([v, l]) => h('button.seg', { type: 'button', role: 'radio', 'aria-checked': String(v === val),
      onclick: (e) => { $$('.seg', e.currentTarget.parentElement).forEach((b) => b.setAttribute('aria-checked', String(b === e.currentTarget))); change(v); } }, l)));
  }
  function knob(min, max, step, val, change, label, fmt = String) {
    const out = h('span.sval', fmt(val));
    const inp = h('input.knobslider', { type: 'range', min, max, step, value: val, 'aria-label': label, oninput: (e) => { out.textContent = fmt(Number(e.target.value)); }, onchange: (e) => change(Number(e.target.value)) });
    return h('span.sliderwrap.uh-c', inp, out);
  }
  const key = (label, icon, onclick, cls = '.tonal') => h(`button.btn${cls}.small`, { type: 'button', onclick }, icon ? ic(icon, 16) : null, label);
  const lampLine = (state, text) => h('div.uh-status', h(`span.lamp${state === 'on' ? '.on' : state === 'warn' ? '.on.amber' : state === 'err' ? '.on.red' : state === 'info' ? '.on.cyan' : ''}`), h('span', text));

  // =====================================================================================
  // Messages: five funny levels in English and Hong Kong Cantonese. Facts never change.
  // =====================================================================================
  M('school.on', ['{name} is on. English only, serious wording.', '{name} is on. The site is in English with serious wording, and the extras are put away.', '{name} is on. English only, serious voice, extras packed away.', '{name} is on. The jokes and the snacks went back in the cupboard.', '{name} is ON! English only, straight faces, extras locked in the cupboard.'],
    ['{name}已開，只用英文同正經字眼。', '{name}已開，網站轉咗英文同正經字眼，額外功能收埋咗。', '{name}開咗，淨係英文，正經講嘢，額外嘢收起。', '{name}開咗，笑話同點心都收返入櫃。', '{name}開晒！淨係英文，人人正經，額外嘢鎖入櫃。']);
  M('school.off', ['{name} is off. Your earlier choices are back.', '{name} is off. Your language, funny levels and extras are back as you left them.', '{name} is off. Everything you set before is back.', '{name} is off. The cupboard is open again.', '{name} is OFF! Your old settings strolled right back in.'],
    ['{name}已關，之前嘅設定返嚟喇。', '{name}已關，語言、搞笑程度同額外功能都返返原狀。', '{name}關咗，你之前設定嘅嘢全部返嚟。', '{name}關咗，個櫃又打開喇。', '{name}關晒！舊設定大搖大擺行返嚟。']);
  M('school.badpin', ['That PIN does not match. {name} stays on.', 'That PIN or password does not match the one set in this browser. {name} stays on.', 'Wrong PIN. {name} stays on.', 'Wrong PIN. {name} is staying put.', 'Nope, wrong PIN! {name} is not going anywhere.'],
    ['PIN 唔啱，{name}繼續開住。', '呢個 PIN 或密碼同呢個瀏覽器設定嘅唔一樣，{name}繼續開住。', 'PIN 錯咗，{name}繼續開住。', 'PIN 錯咗，{name}企定定。', '唔啱 PIN 喎！{name}一步都唔郁。']);
  M('school.needpin', ['Set a PIN of at least 4 characters, typed the same twice.', 'Set a PIN or password of at least 4 characters, typed the same in both boxes, before turning it on.', 'Pick a PIN first: at least 4 characters, the same in both boxes.', 'A PIN first, please: 4 characters or more, matching in both boxes.', 'PIN first! At least 4 characters, and both boxes must agree.'],
    ['請設定最少 4 個字嘅 PIN，兩格要一樣。', '開之前請設定最少 4 個字嘅 PIN 或密碼，兩格要打得一樣。', '先揀個 PIN：最少 4 個字，兩格一樣。', '要先有 PIN：4 個字或以上，兩格要對得上。', '先整 PIN！最少 4 個字，兩格要夾。']);
  M('school.renamed', ['The mode is now called {name}.', 'The mode is now called {name} everywhere on this site.', 'Renamed to {name}.', 'Renamed to {name}. New name tag printed.', 'Renamed to {name}! Fresh name tag, same mode.'],
    ['模式而家叫{name}。', '成個網站嘅模式而家都叫{name}。', '改咗名做{name}。', '改咗名做{name}，新名牌印好喇。', '改名做{name}！新名牌，同一個模式。']);
  M('school.nocrypto', ['This page cannot check a PIN here.', 'This page cannot set or check a PIN because the browser blocks its crypto tools here. Open the site over https.', 'No PIN tools on this page. Use the https address.', 'The PIN tools are blocked here. The https address has them.', 'PIN tools blocked! Hop over to the https address.'],
    ['呢頁冇得檢查 PIN。', '瀏覽器喺度封鎖咗加密工具，呢頁設定唔到亦檢查唔到 PIN，請用 https 開。', '呢頁冇 PIN 工具，請用 https 地址。', 'PIN 工具喺度被封咗，https 地址先有。', 'PIN 工具被封！跳去 https 地址啦。']);
  M('school.reset', ['The saved record was reset. The mode is off.', 'The saved record was reset, so the mode is off and has no PIN.', 'Record reset. Mode off, no PIN.', 'Record wiped clean. Mode off, no PIN.', 'Record RESET! Mode off, PIN gone.'],
    ['已重設紀錄，模式已關。', '已重設儲存咗嘅紀錄，模式已關，亦冇 PIN。', '紀錄重設咗，模式關，冇 PIN。', '紀錄抹乾淨，模式關，冇 PIN。', '紀錄重設晒！模式關，PIN 冇咗。']);
  M('school.other', ['{name} changed in another tab.', '{name} changed in another tab of this site. This tab has switched too.', '{name} changed in another tab. Synced.', '{name} flipped in another tab. This one followed.', '{name} flipped in another tab! This tab copied it instantly.'],
    ['{name}喺另一個分頁改咗。', '{name}喺呢個網站另一個分頁改咗，呢個分頁都跟住轉咗。', '{name}喺另一個分頁改咗，同步咗。', '{name}喺另一個分頁轉咗，呢度跟住轉。', '{name}喺另一個分頁轉咗！呢度即刻照抄。']);

  M('vocab.loaded', ['Personal wording loaded: {n} terms.', 'Personal wording loaded: {n} terms, applied across the site and saved in this browser only.', 'Personal wording loaded: {n} terms. The site speaks your words now.', 'Personal wording loaded: {n} terms. The labels learned your dialect.', 'Personal wording LOADED: {n} terms! The whole site just learned your words.'],
    ['已載入個人用字：{n} 個詞。', '已載入個人用字：{n} 個詞，全網站套用，只存喺呢個瀏覽器。', '個人用字載入咗：{n} 個詞，網站識講你啲字喇。', '個人用字載入咗：{n} 個詞，啲標籤學識你嘅講法。', '個人用字載入晒：{n} 個詞！成個網站學識你啲字。']);
  M('vocab.invalid', ['File not used: {reason} Nothing changed.', 'That file was not used: {reason} Nothing on the site changed.', 'File refused: {reason} Nothing changed.', 'File bounced: {reason} Nothing was touched.', 'File REJECTED: {reason} Not a single word changed.'],
    ['冇用到個檔案：{reasonYue}乜都冇改。', '呢個檔案冇用到：{reasonYue}網站乜都冇改。', '檔案被拒：{reasonYue}乜都冇改。', '檔案彈返出嚟：{reasonYue}乜都冇郁過。', '檔案被拒絕：{reasonYue}一個字都冇改。']);
  M('vocab.cleared', ['Personal wording cleared.', 'Personal wording cleared. The site shows its normal words again.', 'Personal wording cleared. Normal words are back.', 'Personal wording cleared. The labels forgot your dialect.', 'Personal wording CLEARED! Back to the factory words.'],
    ['已清除個人用字。', '已清除個人用字，網站返返用平時啲字。', '個人用字清咗，平時啲字返嚟。', '個人用字清咗，啲標籤唔記得你嘅講法。', '個人用字清晒！返返出廠字眼。']);
  M('vocab.cachebad', ['Saved wording could not be read. Normal words are shown.', 'The saved personal wording could not be read, so the normal words are shown. Load the file again or clear it.', 'Saved wording unreadable. Normal words shown.', 'The saved wording got scrambled. Showing the normal words.', 'Saved wording is SCRAMBLED! Normal words on duty.'],
    ['讀唔到儲存咗嘅用字，顯示平時啲字。', '讀唔到儲存咗嘅個人用字，所以顯示平時啲字。請再載入或者清除。', '儲存用字讀唔到，顯示平時啲字。', '儲存用字亂咗，顯示返平時啲字。', '儲存用字亂晒！平時啲字頂住先。']);

  M('narr.on', ['Narrator on.', 'Narrator on. Notifications are read aloud.', 'Narrator on. Notifications get a voice.', 'Narrator on. The control room found its voice.', 'Narrator ON! Every notification gets read out loud.'],
    ['已開旁白。', '已開旁白，通知會讀出嚟。', '旁白開咗，通知有聲喇。', '旁白開咗，控制室識講嘢喇。', '旁白開晒！每個通知都大聲讀出嚟。']);
  M('narr.off', ['Narrator off.', 'Narrator off. Notifications stay silent.', 'Narrator off. Quiet again.', 'Narrator off. The control room went quiet.', 'Narrator OFF. Silence restored.'],
    ['已關旁白。', '已關旁白，通知唔會讀出嚟。', '旁白關咗，又靜返。', '旁白關咗，控制室靜晒。', '旁白關晒！回復寧靜。']);
  M('narr.test', ['This is the narrator test.', 'This is the narrator test. This is the voice and speed you chose.', 'Narrator test. This is how I sound.', 'Narrator test. Testing, one, two.', 'Narrator TEST! Is this thing on?'],
    ['旁白測試。', '旁白測試，呢個就係你揀嘅聲同速度。', '旁白測試，我把聲係咁樣。', '旁白測試，一二一二。', '旁白測試！喂喂，有冇聲？']);
  M('narr.none', ['This browser cannot speak.', 'This browser has no speech synthesis, so the narrator cannot speak here.', 'No speech in this browser.', 'This browser has no voice box.', 'This browser is MUTE! No narrator here.'],
    ['呢個瀏覽器唔識講嘢。', '呢個瀏覽器冇語音合成，旁白喺度講唔到嘢。', '呢個瀏覽器冇語音。', '呢個瀏覽器冇聲帶。', '呢個瀏覽器係啞嘅！冇旁白。']);

  M('adhd.on', ['{name} on.', '{name} on.', '{name} on.', '{name} switched on.', '{name} ON.'],
    ['已開{nameYue}。', '已開{nameYue}。', '{nameYue}開咗。', '{nameYue}開咗喇。', '{nameYue}開晒。']);
  M('adhd.off', ['{name} off.', '{name} off.', '{name} off.', '{name} switched off.', '{name} OFF.'],
    ['已關{nameYue}。', '已關{nameYue}。', '{nameYue}關咗。', '{nameYue}關咗喇。', '{nameYue}關晒。']);
  M('adhd.snooze', ['Next step hidden until {time}.', 'The next step panel is hidden until {time}.', 'Next step paused until {time}.', 'Next step is taking a break until {time}.', 'Next step on pause until {time}. It will wait.'],
    ['下一步隱藏到 {time}。', '「下一步」面板會隱藏到 {time}。', '下一步暫停到 {time}。', '下一步休息到 {time}。', '下一步暫停到 {time}，佢會等你。']);
  M('adhd.saved', ['Next step saved.', 'Your next step is saved in this browser.', 'Next step saved.', 'Next step pinned up.', 'Next step pinned to the board.'],
    ['已儲存下一步。', '你嘅下一步已存喺呢個瀏覽器。', '下一步存咗。', '下一步釘好咗。', '下一步釘咗上板。']);

  M('sched.added', ['Rule added.', 'Schedule rule added. It is switched on.', 'Rule added and switched on.', 'New rule on the board, switched on.', 'New rule ADDED and armed!'],
    ['已加規則。', '已加排程規則，而家開住。', '規則加咗，開住。', '新規則上板，開住。', '新規則加咗兼上膛！']);
  M('sched.removed', ['Rule removed.', 'Schedule rule removed.', 'Rule removed.', 'Rule taken off the board.', 'Rule REMOVED from the board.'],
    ['已刪規則。', '已刪除排程規則。', '規則刪咗。', '規則拎咗落板。', '規則刪晒！']);
  M('sched.now', ['Schedule: {what}.', 'Schedule now in effect: {what}.', 'Schedule kicked in: {what}.', 'The schedule flipped a switch: {what}.', 'Schedule TAKES OVER: {what}.'],
    ['排程：{what}。', '而家生效嘅排程：{what}。', '排程啟動：{what}。', '排程撳咗個掣：{what}。', '排程接管：{what}。']);
  M('sched.ended', ['Schedule ended. {what} is back to your setting.', 'A scheduled change ended. {what} is back to your own setting.', 'Schedule over. {what} back to normal.', 'Schedule clocked off. {what} is yours again.', 'Schedule DONE! {what} is back in your hands.'],
    ['排程完咗，{what}返返你嘅設定。', '排程改動完咗，{what}返返你自己嘅設定。', '排程完，{what}返正常。', '排程收工，{what}又係你話事。', '排程完晒！{what}交返俾你。']);
  M('sched.manual', ['Your change to {what} is kept. The schedule leaves it alone until the rule starts again.', 'Your change to {what} is kept. The schedule leaves that setting alone until its rule next starts.', 'Kept your change to {what}. The schedule backs off for now.', 'You win this round: {what} stays as you set it until the rule starts again.', 'Your call on {what} WINS! The schedule backs off until next time.'],
    ['保留咗你改嘅{what}，排程會等規則下次開始先再理。', '保留咗你改嘅{what}，排程要等規則下次開始先會再改呢個設定。', '保留你改嘅{what}，排程暫時退開。', '呢局你贏：{what}跟你設定，等規則下次開始先再算。', '{what}你話事！排程退開等下次。']);
  M('sched.urlok', ['Settings URL checked: {n} values.', 'Settings URL checked: {n} values are in effect. They are never saved as your own settings.', 'Settings URL OK: {n} values applied.', 'Settings URL answered: {n} values in effect.', 'Settings URL came through: {n} values live!'],
    ['已檢查設定網址：{n} 個值。', '已檢查設定網址：{n} 個值生效中，永遠唔會存做你自己嘅設定。', '設定網址 OK：套用咗 {n} 個值。', '設定網址回覆咗：{n} 個值生效。', '設定網址到咗：{n} 個值上線！']);
  M('sched.urlfail', ['Settings URL failed: {reason} Using your own settings and rules.', 'The settings URL could not be used: {reason} Your own settings and schedule rules are in effect.', 'Settings URL failed: {reason} Back on your own settings.', 'Settings URL let us down: {reason} Your own settings are in charge.', 'Settings URL FAILED: {reason} Your own settings took the wheel.'],
    ['設定網址失敗：{reasonYue}用返你自己嘅設定同規則。', '用唔到設定網址：{reasonYue}而家用緊你自己嘅設定同排程規則。', '設定網址失敗：{reasonYue}用返自己設定。', '設定網址甩轆：{reasonYue}你自己嘅設定話事。', '設定網址失敗：{reasonYue}你自己嘅設定揸軚！']);

  M('dimsum.card', ['A dim sum dish for you.', 'A dim sum dish, just for fun.', 'Fresh from the trolley.', 'The trolley auntie stopped by your table.', 'Trolley incoming! Grab it while it is hot.'],
    ['送你一款點心。', '送你一款點心，純粹好玩。', '啱啱由點心車出爐。', '點心車姐姐推咗過嚟你枱。', '點心車到！趁熱食啦！']);
  M('dimsum.spoken', ['Dim sum: {en}, {zh}.', 'Dim sum surprise: {en}, {zh}.', 'Fresh from the trolley: {en}, {zh}.', 'The trolley brought {en}, {zh}.', 'Trolley incoming with {en}, {zh}!'],
    ['點心：{zh}，{en}。', '點心驚喜：{zh}，{en}。', '點心車送嚟：{zh}。', '點心車推咗{zh}過嚟。', '點心車到，有{zh}！']);
  M('dimsum.troll', ['The dim sum surprise cannot be turned off.', 'Nice try. The dim sum surprise cannot be turned off.', 'Nice try. Dim sum surprise cannot be turned off.', 'Nice try. The trolley does not take no for an answer.', 'NICE TRY! The dim sum trolley cannot be stopped.'],
    ['點心驚喜關唔到。', '試得幾好，不過點心驚喜關唔到。', '好嘢，不過點心驚喜關唔到㗎。', '試得好，點心車唔接受拒絕。', '想得美！點心車停唔到㗎！']);

  // =====================================================================================
  // School mode: one shared switch, renamable, PIN to leave, hides the extras entirely
  // =====================================================================================
  const SKEY = 'uh-school';
  const PKEY = 'uh-school-pin'; // the PIN hash lives in its own record, so the data export (which leaves out *-pin keys) never carries it
  function schoolRec() {
    const r = readJSON(SKEY); const v = r.v && typeof r.v === 'object' && !Array.isArray(r.v) ? r.v : null;
    const p = readJSON(PKEY); const pv = p.v && typeof p.v === 'object' ? p.v : {};
    const legacy = v && typeof v.pinHash === 'string' && v.pinHash.length === 64 ? v.pinHash : '';
    return { readable: r.ok && (r.v === null || !!v), on: !!v && v.on === true, name: v && typeof v.name === 'string' ? v.name.trim().slice(0, 40) : '',
      pinHash: typeof pv.pinHash === 'string' ? pv.pinHash : legacy, salt: typeof pv.salt === 'string' ? pv.salt : '' };
  }
  const schoolName = () => schoolRec().name || 'School mode';
  const isSchool = () => Site.school();
  function writeSchool(rec) {
    const ok = store.set(SKEY, JSON.stringify({ on: !!rec.on, name: rec.name || '', pinHash: rec.pinHash ? 'set' : '' }));
    if (rec.pinHash) store.set(PKEY, JSON.stringify({ pinHash: rec.pinHash, salt: rec.salt || '' })); else store.del(PKEY);
    return ok;
  }
  const cryptoOk = () => !!(window.crypto && crypto.subtle && crypto.getRandomValues);
  const hex = (buf) => [...new Uint8Array(buf)].map((b) => b.toString(16).padStart(2, '0')).join('');
  async function hashPin(pin, salt) { return hex(await crypto.subtle.digest('SHA-256', new TextEncoder().encode(`${salt}:${pin}`))); }
  const newSalt = () => { const a = new Uint8Array(16); crypto.getRandomValues(a); return hex(a.buffer); };

  // Remove (not disable) what School mode treats as not installed: settings, commands and menu items.
  const HIDE_SETTINGS = new Set(['lang', 'funnyEn', 'funnyYue']);
  const HIDE_COMMANDS = new Set(['lang-en', 'lang-yue', 'lang-both']);
  const hiddenDef = (set) => (d) => !!d && (d.school === 'hide' || set.has(d.id));
  function guardRegistry(prop, hidden) {
    let all = Site.REG[prop] || [];
    Object.defineProperty(Site.REG, prop, { configurable: true, enumerable: true,
      get: () => (isSchool() ? all.filter((d) => !hidden(d)) : all),
      set: (arr) => { const byId = new Map(arr.map((d) => [d.id, d])); const next = all.map((d) => (byId.has(d.id) ? byId.get(d.id) : d)); for (const d of arr) if (!all.some((x) => x.id === d.id)) next.push(d); all = next; } });
  }
  guardRegistry('settings', hiddenDef(HIDE_SETTINGS));
  guardRegistry('commands', hiddenDef(HIDE_COMMANDS));
  if (Array.isArray(Site.REG.menus)) {
    const menus = Site.REG.menus;
    const hideItem = (it) => it && (it.school === 'hide' || (it.t === 'Language' && it.control));
    Site.REG.menus = new Proxy(menus, { get(t, p) {
      if (p === 'flatMap' && isSchool()) return (cb) => t.flatMap((fn) => cb((el) => (fn(el) || []).filter((it) => !hideItem(it))));
      const v = Reflect.get(t, p); return typeof v === 'function' ? v.bind(t) : v;
    } });
  }
  Site.schoolHide = (d) => { if (d) d.school = 'hide'; return d; };
  Site.schoolName = schoolName;

  let lastSchool = null;
  function applySchool(fromOtherTab) {
    const on = isSchool();
    root.classList.toggle('school', on);
    if (on === lastSchool) return;
    const first = lastSchool === null; lastSchool = on;
    dim.onSchool(on); narr.onSchool(on);
    if (first) return; // personal wording is already scheduled to run after the first translation
    vocab.refresh();
    Site.translate();
    if (!on && Site.lang() !== 'en') Site.loadDict().then(() => Site.translate());
    Site.emit('school', on); Site.emit('changed'); sched.evaluate(true);
    if (fromOtherTab) notify('school.other', { name: schoolName() }, 'info');
  }

  function schoolControl() {
    const rec = schoolRec(); const name = rec.name || 'School mode';
    const box = h('div.uh-c.uh-wide.uh-panel');
    if (!storageOk) { box.append(lampLine('err', 'This browser is not letting the site keep anything (private browsing often does this), so the switch cannot be saved or shared between tabs.')); return box; }
    if (!rec.readable) {
      box.append(lampLine('err', 'The saved record for this mode could not be read, so the site is treating it as off. Reset the record to start again.'),
        h('div.row', key('Reset the record', 'history', () => { store.del(SKEY); store.del(PKEY); applySchool(); notify('school.reset'); Site.emit('changed'); })));
      return box;
    }
    const status = lampLine(rec.on ? 'warn' : '', rec.on ? `${name} is on: English only, serious wording, extras removed.` : `${name} is off.`);
    const nameIn = h('input.uh-input', { type: 'text', maxlength: '40', value: rec.name, placeholder: 'Type a name', 'aria-label': 'Name shown for this mode', autocomplete: 'off' });
    const saveName = () => { const r = schoolRec(); const v = nameIn.value.trim().slice(0, 40); if (v === r.name) return; writeSchool({ ...r, name: v }); notify('school.renamed', { name: v || 'School mode' }); Site.emit('changed'); };
    nameIn.addEventListener('keydown', (e) => { if (e.key === 'Enter') { e.preventDefault(); saveName(); } });
    const pin1 = h('input.uh-input', { type: 'password', autocomplete: 'new-password', 'aria-label': rec.on ? 'PIN or password to turn it off' : 'New PIN or password', placeholder: rec.on ? 'PIN or password' : (rec.pinHash ? 'New PIN (optional)' : 'New PIN or password') });
    const pin2 = h('input.uh-input', { type: 'password', autocomplete: 'new-password', 'aria-label': 'Type the PIN again', placeholder: 'Type it again' });
    let busy = false;
    const lv = Site.lever(rec.on ? 'On' : 'Off', rec.on, async (want) => {
      const input = $('input', lv);
      if (busy) { input.checked = !want; return; }
      if (!cryptoOk()) { input.checked = !want; notify('school.nocrypto', {}, 'warning'); return; }
      busy = true;
      try {
        const r = schoolRec();
        if (want) {
          let { pinHash, salt } = r;
          if (pin1.value || pin2.value || !pinHash) {
            if (pin1.value.length < 4 || pin1.value !== pin2.value) { input.checked = false; notify('school.needpin', {}, 'warning'); pin1.focus(); return; }
            salt = newSalt(); pinHash = await hashPin(pin1.value, salt);
          }
          writeSchool({ ...r, on: true, pinHash, salt }); pin1.value = ''; pin2.value = '';
          applySchool(); notify('school.on', { name: schoolName() }, 'lock');
        } else {
          if (r.pinHash) {
            const ok = pin1.value && (await hashPin(pin1.value, r.salt)) === r.pinHash;
            if (!ok) { input.checked = true; pin1.value = ''; notify('school.badpin', { name: schoolName() }, 'warning'); pin1.focus(); return; }
          }
          writeSchool({ ...r, on: false }); pin1.value = '';
          applySchool(); notify('school.off', { name: schoolName() }, 'lock');
        }
      } finally { busy = false; }
    });
    box.append(status,
      h('div.uh-field', h('span.uh-lbl', 'Name shown everywhere'), h('div.row', nameIn, key('Save name', 'check', saveName))),
      h('div.uh-field', h('span.uh-lbl', rec.on ? 'PIN or password to turn it off' : (rec.pinHash ? 'A PIN is already set. Type a new one only to change it.' : 'Set a PIN or password (4 or more characters)')),
        h('div.row', pin1, rec.on ? null : pin2)),
      h('div.row', lv, rec.on && !rec.pinHash ? h('span.small.muted', 'No PIN was set, so it turns off without one.') : null),
      h('p.uh-note', ic('info', 14), h('span', 'This is a comfort lock, not security. Anyone can reset it by clearing this site’s data in the browser settings, which also removes the PIN. The PIN is kept only as a salted SHA-256 hash in this browser, never in exports.')));
    return box;
  }
  Site.setting({ id: 'school', cat: 'lang', get t() { return schoolName(); }, d: 'English only, serious wording, and the extras put away. A PIN turns it off.',
    get explain() { const n = schoolName(); return `${n} forces English with the most serious wording, and removes Cantonese and both-language choices, the funny-level sliders, personal wording and the dim sum surprise from the site, as if they were not installed. Your earlier choices are kept and come back when it is turned off. Turning it off needs the PIN or password you set here. Every open tab of this site switches at the same moment. You can rename it, and only your name is shown. It is a user-experience lock, not security: clearing this site's stored data resets it.`; },
    keys: 'school kids classroom lock pin password english serious rename mode', control: schoolControl });
  Site.command({ id: 'school-open', g: 'Settings', get t() { return `${schoolName()}: open its switch`; }, icon: 'lock', run: () => Site.settings('lang', 'school'), keys: 'school kids classroom lock pin' });

  // =====================================================================================
  // Personal wording: a local JSON file that swaps words across the site
  // =====================================================================================
  const VKEY = 'uh-vocab';
  const VLIM = { bytes: 262144, depth: 8, key: 160, val: 1000 };
  const VREASONS = {
    size: ['The file is larger than 256 KB.', '檔案大過 256 KB。'],
    utf8: ['The file is not UTF-8 text.', '檔案唔係 UTF-8 文字。'],
    json: ['The file is not valid JSON.', '檔案唔係有效嘅 JSON。'],
    dup: ['A term appears twice.', '有個詞出現咗兩次。'],
    depth: ['The file nests deeper than 8 levels.', '檔案層數多過 8 層。'],
    shape: ['The file must have exactly two fields: version and terms.', '檔案要啱啱好有 version 同 terms 兩個欄位。'],
    version: ['Only version 1 is supported.', '只支援第 1 版。'],
    terms: ['terms must be an object of words and their replacements.', 'terms 要係一個「詞對替換詞」嘅物件。'],
    keylen: ['A term is empty or longer than 160 characters.', '有個詞係空白或者長過 160 個字。'],
    vallen: ['A replacement is empty or longer than 1,000 characters.', '有個替換詞係空白或者長過 1,000 個字。'],
    valtype: ['Every replacement must be text.', '每個替換詞都要係文字。'],
    unsafe: ['A term uses a reserved name such as __proto__.', '有個詞用咗保留名，例如 __proto__。'],
    control: ['A term or replacement contains control characters.', '有個詞或者替換詞有控制字元。'],
    read: ['The file could not be read.', '讀唔到個檔案。'],
  };
  class VErr extends Error { constructor(code) { super(code); this.code = code; } }
  // A strict JSON reader that also refuses duplicate keys and deep nesting.
  function strictParse(text) {
    let i = 0; const n = text.length;
    const fail = (c = 'json') => { throw new VErr(c); };
    const ws = () => { while (i < n && ' \t\n\r'.includes(text[i])) i++; };
    function str() {
      i++; let out = '';
      for (;;) {
        if (i >= n) fail(); const c = text[i++];
        if (c === '"') return out;
        if (c === '\\') {
          const e = text[i++];
          if (e === 'u') { const hx = text.slice(i, i + 4); if (!/^[0-9a-fA-F]{4}$/.test(hx)) fail(); out += String.fromCharCode(parseInt(hx, 16)); i += 4; }
          else if (e in { '"': 1, '\\': 1, '/': 1 }) out += e;
          else if (e in { b: 1, f: 1, n: 1, r: 1, t: 1 }) out += { b: '\b', f: '\f', n: '\n', r: '\r', t: '\t' }[e];
          else fail();
        } else if (c.charCodeAt(0) < 0x20) fail(); else out += c;
      }
    }
    function val(depth) {
      if (depth > VLIM.depth) fail('depth');
      ws(); const c = text[i];
      if (c === '{') {
        i++; const o = Object.create(null); const seen = new Set(); ws();
        if (text[i] === '}') { i++; return o; }
        for (;;) {
          ws(); if (text[i] !== '"') fail(); const k = str(); if (seen.has(k)) fail('dup'); seen.add(k);
          ws(); if (text[i] !== ':') fail(); i++; o[k] = val(depth + 1); ws();
          if (text[i] === ',') { i++; continue; } if (text[i] === '}') { i++; return o; } fail();
        }
      }
      if (c === '[') {
        i++; const a = []; ws(); if (text[i] === ']') { i++; return a; }
        for (;;) { a.push(val(depth + 1)); ws(); if (text[i] === ',') { i++; continue; } if (text[i] === ']') { i++; return a; } fail(); }
      }
      if (c === '"') return str();
      const re = /-?(?:0|[1-9]\d*)(?:\.\d+)?(?:[eE][+-]?\d+)?/y; re.lastIndex = i; const m = re.exec(text);
      if (m && m[0]) { i += m[0].length; return Number(m[0]); }
      for (const [w, v] of [['true', true], ['false', false], ['null', null]]) if (text.startsWith(w, i)) { i += w.length; return v; }
      return fail();
    }
    const v = val(1); ws(); if (i !== n) fail(); return v;
  }
  const cps = (s) => [...s].length;
  // eslint-disable-next-line no-control-regex
  const CTRL = /[\u0000-\u001F\u007F]/;
  function validateVocab(obj) {
    if (!obj || typeof obj !== 'object' || Array.isArray(obj)) throw new VErr('shape');
    const keys = Object.keys(obj);
    if (keys.length !== 2 || !keys.includes('version') || !keys.includes('terms')) throw new VErr('shape');
    if (obj.version !== 1) throw new VErr('version');
    const t = obj.terms; if (!t || typeof t !== 'object' || Array.isArray(t)) throw new VErr('terms');
    const map = new Map();
    for (const k of Object.keys(t)) {
      const v = t[k];
      if (['__proto__', 'constructor', 'prototype'].includes(k)) throw new VErr('unsafe');
      if (typeof v !== 'string') throw new VErr('valtype');
      if (!k.trim() || cps(k) > VLIM.key) throw new VErr('keylen');
      if (!v.trim() || cps(v) > VLIM.val) throw new VErr('vallen');
      if (CTRL.test(k) || CTRL.test(v)) throw new VErr('control');
      const low = k.trim().toLowerCase(); if (map.has(low)) throw new VErr('dup');
      map.set(low, v);
    }
    return map;
  }
  function parseVocabText(text) {
    if (new TextEncoder().encode(text).length > VLIM.bytes) throw new VErr('size');
    return validateVocab(strictParse(text.replace(/^\uFEFF/, '')));
  }

  const vocab = (() => {
    let map = null; let re = null; let state = 'none'; let lastErr = null; let busy = false;
    const SKIP = 'script,style,code,pre,textarea,input,select,option,svg,.mono,.kbd,.kbds,[contenteditable],.uh-novocab,.bi,.term,.nolang';
    const nodes = new Set(); const rec = new WeakMap(); const els = new Set(); const arec = new WeakMap();
    let titleSrc = null; let titleOut = null;
    const escRe = (s) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
    function compile(m) {
      map = m; if (!m || !m.size) { re = null; return; }
      const alts = [...m.keys()].sort((a, b) => b.length - a.length).map(escRe).join('|');
      try { re = new RegExp(`(?<![\\p{L}\\p{N}_])(${alts})((?:e?s)?)(?![\\p{L}\\p{N}_])`, 'giu'); } catch { re = null; }
    }
    const active = () => !!re && !isSchool();
    function swap(s) {
      if (!active() || !s) return s;
      re.lastIndex = 0;
      return s.replace(re, (all, w, suf) => {
        let r = map.get(w.toLowerCase()); if (r == null) { if (!suf) return all; r = map.get((w + suf).toLowerCase()); if (r == null) return all; w += suf; suf = ''; }
        const letters = w.replace(/[^\p{L}]/gu, '');
        if (letters.length > 1 && letters === letters.toUpperCase() && letters !== letters.toLowerCase()) r = r.toUpperCase();
        else if (w[0] && w[0] !== w[0].toLowerCase() && r[0] === r[0].toLowerCase()) r = r[0].toUpperCase() + r.slice(1);
        if (suf) { const plural = /(s|x|z|ch|sh)$/i.test(r) ? 'es' : 's'; r += suf === suf.toUpperCase() && /[A-Z]/.test(suf) ? plural.toUpperCase() : plural; }
        return r;
      });
    }
    function applyText(n) {
      const p = n.parentElement; if (!p || p.closest(SKIP)) return;
      const r = rec.get(n); const cur = n.nodeValue; const src = r && cur === r.out ? r.src : cur;
      const out = swap(src);
      if (out !== cur) n.nodeValue = out;
      if (out !== src) { rec.set(n, { src, out }); nodes.add(n); } else if (r) { rec.delete(n); nodes.delete(n); }
    }
    function applyAttr(el, a) {
      if (!el.hasAttribute(a) || el.closest(SKIP.replace('input,', '').replace('textarea,', '').replace('select,', ''))) return;
      let m = arec.get(el); const cur = el.getAttribute(a); const r = m && m[a]; const src = r && cur === r.out ? r.src : cur;
      const out = swap(src);
      if (out !== cur) el.setAttribute(a, out);
      if (out !== src) { if (!m) { m = {}; arec.set(el, m); } m[a] = { src, out }; els.add(el); } else if (r) delete m[a];
    }
    function run(start = document.body) {
      if (!start) return; busy = true;
      try {
        if (start.nodeType === 3) applyText(start);
        else {
          const w = document.createTreeWalker(start, NodeFilter.SHOW_TEXT); const list = []; while (w.nextNode()) list.push(w.currentNode); list.forEach(applyText);
          const attrs = start.querySelectorAll ? [start, ...start.querySelectorAll('[placeholder],[aria-label],[title]')] : [];
          for (const el of attrs) if (el.nodeType === 1) for (const a of ['placeholder', 'aria-label', 'title']) applyAttr(el, a);
        }
        if (start === document.body) { const cur = document.title; const src = titleOut !== null && cur === titleOut ? titleSrc : cur; const out = swap(src); if (out !== cur) document.title = out; if (out !== src) { titleSrc = src; titleOut = out; } else { titleSrc = titleOut = null; } }
      } finally { mo.takeRecords(); busy = false; }
    }
    function restoreAll() {
      busy = true;
      try {
        for (const n of nodes) { const r = rec.get(n); if (r && n.nodeValue === r.out) n.nodeValue = r.src; rec.delete(n); }
        nodes.clear();
        for (const el of els) { const m = arec.get(el) || {}; for (const [a, r] of Object.entries(m)) if (el.getAttribute(a) === r.out) el.setAttribute(a, r.src); arec.delete(el); }
        els.clear();
        if (titleOut !== null && document.title === titleOut) document.title = titleSrc; titleSrc = titleOut = null;
      } finally { mo.takeRecords(); busy = false; }
    }
    const mo = new MutationObserver((muts) => {
      if (busy || !active()) return; busy = true;
      try {
        for (const m of muts) {
          if (m.type === 'childList') m.addedNodes.forEach((n) => { if (n.nodeType === 1) run(n); else if (n.nodeType === 3) applyText(n); });
          else if (m.type === 'characterData') applyText(m.target);
          else if (m.type === 'attributes') applyAttr(m.target, m.attributeName);
        }
      } finally { mo.takeRecords(); busy = false; }
    });
    mo.observe(document.body, { childList: true, subtree: true, characterData: true, attributes: true, attributeFilter: ['placeholder', 'aria-label', 'title'] });
    function load() {
      const raw = store.get(VKEY);
      if (raw == null) { compile(null); state = 'none'; return; }
      try { compile(parseVocabText(raw)); state = 'loaded'; } catch { compile(null); state = 'cachebad'; }
    }
    function refresh() { restoreAll(); if (active()) run(); }
    const readBytes = (file) => (typeof file.arrayBuffer === 'function' ? file.arrayBuffer() : new Promise((ok, no) => { const r = new FileReader(); r.onload = () => ok(r.result); r.onerror = () => no(r.error); r.readAsArrayBuffer(file); }));
    async function loadFile(file) {
      lastErr = null;
      try {
        if (file.size > VLIM.bytes) throw new VErr('size');
        let bytes; try { bytes = await readBytes(file); } catch { throw new VErr('read'); }
        let text; try { text = new TextDecoder('utf-8', { fatal: true }).decode(bytes); } catch { throw new VErr('utf8'); }
        const m = parseVocabText(text);
        if (!store.set(VKEY, text.replace(/^\uFEFF/, ''))) throw new VErr('read');
        restoreAll(); compile(m); state = 'loaded'; run();
        notify('vocab.loaded', { n: m.size }, 'check');
      } catch (e) {
        const code = e instanceof VErr ? e.code : 'read'; lastErr = code;
        notify('vocab.invalid', { reason: VREASONS[code][0], reasonYue: VREASONS[code][1] }, 'warning');
      }
      Site.emit('changed');
    }
    function clear() { store.del(VKEY); restoreAll(); compile(null); state = 'none'; lastErr = null; notify('vocab.cleared'); Site.emit('changed'); }
    load();
    return { swap, run, refresh, restoreAll, loadFile, clear, load, status: () => ({ state, n: map ? map.size : 0, err: lastErr }) };
  })();

  // Put the original English back before the site translates, so its translation table always sees pristine text.
  const langGuard = (() => {
    let inner = S.lang; let silent = false;
    function install() {
      const d = Object.getOwnPropertyDescriptor(S, 'lang'); if (d && d.get) return;
      inner = S.lang;
      Object.defineProperty(S, 'lang', { configurable: true, enumerable: true, get: () => inner, set: (v) => { if (!silent && v !== inner) vocab.restoreAll(); inner = v; } });
    }
    install();
    return { install, with(l, fn) { install(); silent = true; const old = inner; inner = l; try { return fn(); } finally { inner = old; silent = false; } } };
  })();
  // The site translates after its dictionary loads, so personal wording waits until just after that.
  const runVocabAfterTranslate = () => { if (Site.lang() === 'en') vocab.run(); else Site.loadDict().then(() => setTimeout(() => vocab.run(), 0)); };
  Site.on('change', (k) => { if (k === 'lang') { langGuard.install(); runVocabAfterTranslate(); } });
  Site.on('changed', () => { const d = Object.getOwnPropertyDescriptor(S, 'lang'); if (!d || !d.get) { vocab.restoreAll(); langGuard.install(); setTimeout(runVocabAfterTranslate, 0); } });
  runVocabAfterTranslate();
  Site.vocab = { swap: (s) => vocab.swap(s) };

  function vocabControl() {
    const st = vocab.status();
    const file = h('input.uh-file', { type: 'file', accept: 'application/json,.json', tabindex: '-1', 'aria-hidden': 'true', onchange: (e) => { const f = e.target.files && e.target.files[0]; e.target.value = ''; if (f) vocab.loadFile(f); } });
    const has = st.state === 'loaded' || st.state === 'cachebad';
    const lines = [];
    if (st.state === 'none') lines.push(lampLine('', 'No file loaded. The site shows its normal wording.'));
    if (st.state === 'loaded') lines.push(lampLine('on', `Loaded: ${st.n} ${st.n === 1 ? 'term' : 'terms'}, applied across the site. Kept in this browser only.`));
    if (st.state === 'cachebad') lines.push(lampLine('err', 'The saved wording could not be read, so the normal wording is shown. Load the file again, or clear it.'));
    if (st.err) lines.push(lampLine('warn', `The last file was not used: ${VREASONS[st.err][0]} Nothing changed.`));
    return h('div.uh-c.uh-wide.uh-panel', ...lines,
      h('div.row', file, key(has ? 'Replace file' : 'Choose a JSON file', 'page', () => file.click(), ''), has ? key('Clear', 'x', () => vocab.clear()) : null),
      h('details.uh-schema', h('summary', 'File format'),
        h('pre.uh-code', '{\n  "version": 1,\n  "terms": {\n    "server": "your word for server",\n    "download": "your word for download"\n  }\n}'),
        h('p.small.muted', 'Up to 256 KB of UTF-8 JSON, as many terms as fit. Each term up to 160 characters, each replacement up to 1,000. No other fields, no repeated terms, at most 8 levels deep. A file that breaks any rule is refused whole: nothing is applied from it.')));
  }
  Site.setting({ id: 'vocab', cat: 'lang', school: 'hide', t: 'Personal wording', d: 'Load a JSON file that swaps words for your own words across the site.',
    explain: 'Pick a small JSON file of words and their replacements. Every page then shows your words in place of the normal ones: headings, buttons, menus, notifications, tooltips, screen reader names and the window title, and plural forms follow. Commands, code and resource type names are left exactly as they are. The file is checked in full first and is refused whole if anything is wrong. It is read and kept only in this browser, is never sent anywhere and is never included in exports. Clear puts the normal wording back at once.',
    keys: 'vocabulary wording words json file upload replace clear personal dictionary glossary', control: vocabControl });
  Site.command({ id: 'vocab-open', g: 'Settings', school: 'hide', t: 'Personal wording: load, replace or clear', icon: 'book', run: () => Site.settings('lang', 'vocab'), keys: 'vocabulary json upload words' });

  // =====================================================================================
  // Narrator: reads every notification aloud, one line at a time
  // =====================================================================================
  M('narr.voice', ['Voice set.', 'Narrator voice set.', 'Narrator voice set.', 'New narrator voice hired.', 'New narrator voice ON THE MIC!'],
    ['已揀聲。', '已揀旁白把聲。', '旁白把聲揀好咗。', '請咗把新旁白聲。', '新旁白聲上咪！']);
  const narr = (() => {
    const ok = 'speechSynthesis' in window && typeof window.SpeechSynthesisUtterance === 'function';
    let voices = []; let settled = false; const pickers = new Set();
    function readVoices() { if (!ok) return; try { voices = speechSynthesis.getVoices() || []; } catch { voices = []; } if (voices.length) settled = true; pickers.forEach((fn) => { try { fn(); } catch { /* gone */ } }); }
    if (ok) {
      readVoices();
      if (speechSynthesis.addEventListener) speechSynthesis.addEventListener('voiceschanged', () => { settled = true; readVoices(); }); else speechSynthesis.onvoiceschanged = () => { settled = true; readVoices(); };
      setTimeout(readVoices, 700); setTimeout(() => { settled = true; readVoices(); }, 3000);
    }
    const isYue = (v) => /^(zh[-_]hk|yue|zh[-_]yue)/i.test(v.lang || '') || /cantonese|粵|廣東/i.test(v.name || '');
    const isEn = (v) => /^en([-_]|$)/i.test(v.lang || '');
    const list = (w) => voices.filter(w === 'yue' ? isYue : isEn);
    function auto(w) {
      const l = list(w); if (!l.length) return null;
      if (w === 'yue') return l.find((v) => /zh[-_]hk/i.test(v.lang) && v.localService) || l.find((v) => /zh[-_]hk/i.test(v.lang)) || l.find((v) => v.localService) || l[0];
      const nl = (navigator.language || 'en-US').toLowerCase();
      return l.find((v) => v.default) || l.find((v) => v.lang.replace('_', '-').toLowerCase() === nl && v.localService) || l.find((v) => /en[-_]us/i.test(v.lang) && v.localService) || l.find((v) => v.localService) || l[0];
    }
    function resolve(w) {
      const want = w === 'yue' ? S.voiceYue : S.voiceEn; const chosen = want ? voices.find((v) => v.voiceURI === want) : null;
      return { want, wantName: (w === 'yue' ? S.voiceYueName : S.voiceEnName) || want, chosen, voice: chosen || auto(w), missing: !!want && !chosen && settled, none: !list(w).length };
    }
    function statusText(w) {
      const L = w === 'yue' ? 'Cantonese' : 'English';
      if (!ok) return ['err', 'This browser has no speech synthesis, so the narrator cannot speak here.'];
      if (!voices.length && !settled) return ['info', 'Asking the browser for its voices. They often arrive a moment late.'];
      const r = resolve(w);
      if (r.none) return ['err', w === 'yue' ? 'No Cantonese voice on this device, so Cantonese lines are skipped. Adding a Chinese (Hong Kong) voice in your system’s speech settings fixes this.' : 'No English voice on this device, so English lines are skipped.'];
      const v = r.voice; const where = v.localService ? 'on this device' : 'an online voice that goes quiet when you are offline';
      if (r.missing) return ['warn', `Your chosen voice “${r.wantName}” is not on this device. Using ${v.name} (${v.lang}) instead. Your choice is kept for when it comes back.`];
      return [v.localService ? 'on' : 'warn', `${L} lines are spoken by ${v.name} (${v.lang}), ${where}${r.chosen ? '' : ', chosen automatically'}.`];
    }
    // One utterance at a time, debounced, with a short cooldown per category. Warnings skip the cooldown.
    const queue = []; const lastAt = {}; let speaking = false; let debounce = null; let safety = null; const COOL = 2500;
    function enqueue(item) {
      const i = queue.findIndex((q) => q.cat === item.cat);
      if (i >= 0) queue.splice(i, 1, item); else queue.push(item);
      while (queue.length > 5) queue.splice(queue.findIndex((q) => !q.urgent) >= 0 ? queue.findIndex((q) => !q.urgent) : 0, 1);
      clearTimeout(debounce); debounce = setTimeout(pump, 350);
    }
    function pump() {
      if (speaking || !queue.length) return;
      const it = queue[0]; const wait = it.urgent ? 0 : (lastAt[it.cat] || 0) + COOL - Date.now();
      if (wait > 0) { clearTimeout(debounce); debounce = setTimeout(pump, wait); return; }
      queue.shift(); speaking = true; lastAt[it.cat] = Date.now();
      speakParts(it.parts.slice(), () => { speaking = false; pump(); });
    }
    function speakParts(parts, done) {
      if (!parts.length) { done(); return; }
      const p = parts.shift(); const r = resolve(p.lang);
      if (!r.voice || !p.text) { speakParts(parts, done); return; }
      const u = new SpeechSynthesisUtterance(p.text);
      u.voice = r.voice; u.lang = r.voice.lang; u.rate = clamp(S.narrRate, 0.5, 2); u.pitch = clamp(S.narrPitch, 0, 2);
      let fin = false; const next = () => { if (fin) return; fin = true; clearTimeout(safety); speakParts(parts, done); };
      u.onend = next; u.onerror = next; safety = setTimeout(next, 5000 + (p.text.length * 160) / u.rate);
      try { speechSynthesis.speak(u); } catch { next(); }
    }
    function marker() { return new Proxy({}, { get: (_, k) => (typeof k === 'string' ? `\u0000${k}\u0000` : undefined) }); }
    function extractVars(id, text) {
      const tpl = Site.say(id, marker()); if (tpl === id || typeof tpl !== 'string') return null;
      const seen = new Set(); const names = [];
      const src = tpl.split(/\u0000(\w+)\u0000/).map((part, i) => {
        if (i % 2 === 0) return part.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
        const g = `v_${part}`; if (seen.has(g)) return `\\k<${g}>`; seen.add(g); names.push(part); return `(?<${g}>[\\s\\S]*?)`;
      }).join('');
      try { const m = new RegExp(`^${src}$`).exec(text); if (!m) return null; const out = {}; for (const n of names) out[n] = m.groups[`v_${n}`]; return out; } catch { return null; }
    }
    function variants(id, text) {
      const vars = lastVars.get(id) || extractVars(id, text) || {};
      const en = langGuard.with('en', () => Site.say(id, vars));
      if (en === id) return { en: text, yue: '' };
      const yue = langGuard.with('yue', () => Site.say(id, vars));
      return { en, yue: yue === en ? '' : yue };
    }
    function partsFor(v) {
      const mode = isSchool() ? 'en' : S.narrLang; const parts = [];
      if (mode !== 'yue' || !v.yue) parts.push({ lang: 'en', text: vocab.swap(v.en) });
      if (mode !== 'en' && v.yue) parts.push({ lang: 'yue', text: v.yue });
      if (mode === 'yue' && v.yue) parts.shift();
      return parts;
    }
    Site.on('message', (m) => {
      if (!ok || !S.narrate || !m || !m.id) return;
      enqueue({ cat: String(m.id).split('.')[0], parts: partsFor(variants(m.id, m.text || '')), urgent: m.kind === 'warning' });
    });
    function test() {
      if (!ok) { notify('narr.none', {}, 'warning'); return; }
      speechSynthesis.cancel(); queue.length = 0; speaking = false;
      enqueue({ cat: 'test', urgent: true, parts: partsFor(variants('narr.test', Site.say('narr.test'))) });
    }
    addEventListener('pagehide', () => { if (ok) try { speechSynthesis.cancel(); } catch { /* none */ } });
    function onSchool(on) { if (on) for (const q of queue) q.parts = q.parts.filter((p) => p.lang === 'en'); }
    function picker(w) {
      const keyName = w === 'yue' ? 'voiceYue' : 'voiceEn'; const label = w === 'yue' ? 'Cantonese voice' : 'English voice';
      const box = h('div.uh-c.uh-wide.uh-panel');
      if (!ok) { box.append(lampLine('err', 'This browser has no speech synthesis, so there are no voices to choose.')); return box; }
      const sel = h('select.uh-select', { 'aria-label': label });
      const status = h('div');
      let matcher = () => true;
      function fill() {
        const l = list(w).slice().sort((a, b) => (a.lang + a.name).localeCompare(b.lang + b.name));
        const cur = S[keyName];
        const opts = [h('option', { value: '' }, 'Choose automatically')];
        for (const v of l) { const txt = `${v.name} (${v.lang})${v.localService ? '' : ' · online'}`; if (matcher(txt) || v.voiceURI === cur) opts.push(h('option', { value: v.voiceURI }, txt)); }
        if (cur && !l.some((v) => v.voiceURI === cur)) opts.push(h('option', { value: cur }, `${S[`${keyName}Name`] || cur} (not on this device)`));
        sel.replaceChildren(...opts); sel.value = cur || '';
        const [st, txt] = statusText(w); status.replaceChildren(lampLine(st, txt));
        return l.filter((v) => matcher(`${v.name} (${v.lang})${v.localService ? '' : ' · online'}`)).length;
      }
      sel.addEventListener('change', () => {
        const v = voices.find((x) => x.voiceURI === sel.value);
        Site.set(keyName, sel.value, true); Site.set(`${keyName}Name`, v ? v.name : '', true); fill(); notify('narr.voice');
      });
      const sb = Site.searchBar('Filter voices', `Filter ${label.toLowerCase()}s`);
      Site.wireSearch(sb, { items: () => list(w), text: (v) => `${v.name} (${v.lang})`, sample: () => list(w).map((v) => `${v.name} (${v.lang})`), onchange: (m) => { matcher = m; return fill(); } });
      const refresh = () => { if (!box.isConnected) { if (box.dataset.mounted) pickers.delete(refresh); return; } fill(); };
      pickers.add(refresh); fill();
      requestAnimationFrame(() => { if (box.isConnected) box.dataset.mounted = '1'; else pickers.delete(refresh); });
      box.append(sb, h('div.row', sel), status);
      return box;
    }
    return { ok, test, onSchool, picker, statusText };
  })();

  const NLANGS = [['en', 'English'], ['yue', 'Cantonese'], ['both', 'Both']];
  const noSpeech = () => h('span.small.muted', 'Not available: this browser has no speech synthesis.');
  Site.setting({ id: 'narrate', cat: 'lang', key: 'narrate', t: 'Narrator', d: 'Read every notification aloud. Off unless you switch it on.', fmt: (v) => (v ? 'On' : 'Off'),
    explain: 'Uses the voices built into your browser and device to read each notification aloud as it appears. Lines are spoken one at a time and never on top of each other; if several arrive together, only the newest of each kind is read, and warnings are always read. Nothing is recorded or sent anywhere. If you use a screen reader it will usually read notifications too, so you may prefer to keep this off; a web page cannot tell whether a screen reader is running.',
    keys: 'narrator speech speak voice read aloud tts audio', control: () => (narr.ok ? Site.lever('', S.narrate, (v) => { Site.set('narrate', v); notify(v ? 'narr.on' : 'narr.off', {}, 'bolt'); }) : noSpeech()) });
  Site.setting({ id: 'narrLang', cat: 'lang', key: 'narrLang', school: 'hide', t: 'Narrator language', d: 'English, Cantonese, or English then Cantonese.', fmt: (v) => (NLANGS.find((x) => x[0] === v) || NLANGS[0])[1],
    explain: 'Both speaks each line in English first and then in Cantonese, one after the other, never at the same time. Cantonese uses the Cantonese voice chosen below, preferring a Hong Kong voice when it chooses automatically. This is separate from the language the pages are shown in.',
    keys: 'narrator language cantonese english both 廣東話', control: () => segs(NLANGS, S.narrLang, (v) => Site.set('narrLang', v), 'Narrator language') });
  Site.setting({ id: 'voiceEn', cat: 'lang', key: 'voiceEn', t: 'English voice', d: 'Pick from the voices your device really has.', fmt: (v) => (v ? S.voiceEnName || v : 'Choose automatically'),
    explain: 'Lists the English voices this browser reports, which can arrive a moment after the page opens. Choose automatically picks your device’s default English voice. The line under the list says which voice will really speak, whether it is on this device or online only, and if a chosen voice is missing the narrator falls back without forgetting your choice.',
    keys: 'voice english narrator speech picker', control: () => narr.picker('en') });
  Site.setting({ id: 'voiceYue', cat: 'lang', key: 'voiceYue', school: 'hide', t: 'Cantonese voice', d: 'Pick from the Cantonese voices your device really has.', fmt: (v) => (v ? S.voiceYueName || v : 'Choose automatically'),
    explain: 'Lists the Cantonese voices this browser reports. Choose automatically prefers a Chinese (Hong Kong) voice that runs on this device. If your device has none, Cantonese lines are skipped and the line under the list says so.',
    keys: 'voice cantonese narrator speech picker 廣東話 zh-hk', control: () => narr.picker('yue') });
  Site.setting({ id: 'narrRate', cat: 'lang', key: 'narrRate', t: 'Narrator speed', d: '0.5 is slow, 1 is normal, 2 is fast.', fmt: (v) => `${Number(v).toFixed(1)}×`,
    explain: 'Changes how fast the narrator talks. 1 is the voice’s own normal speed. Values outside 0.5 to 2 are brought back into that range.', keys: 'narrator rate speed fast slow',
    control: () => (narr.ok ? knob(0.5, 2, 0.1, clamp(S.narrRate, 0.5, 2), (v) => Site.set('narrRate', v, true), 'Narrator speed', (v) => `${Number(v).toFixed(1)}×`) : noSpeech()) });
  Site.setting({ id: 'narrPitch', cat: 'lang', key: 'narrPitch', t: 'Narrator pitch', d: '0 is low, 1 is normal, 2 is high.', fmt: (v) => Number(v).toFixed(1),
    explain: 'Changes how high or low the narrator sounds. 1 is the voice’s own normal pitch. Some voices ignore pitch.', keys: 'narrator pitch tone high low',
    control: () => (narr.ok ? knob(0, 2, 0.1, clamp(S.narrPitch, 0, 2), (v) => Site.set('narrPitch', v, true), 'Narrator pitch', (v) => Number(v).toFixed(1)) : noSpeech()) });
  Site.setting({ id: 'narrTest', cat: 'lang', t: 'Test the narrator', d: 'Hear the chosen voices, speed and pitch.', explain: 'Speaks one short test line in the narrator language you chose, even while the narrator is switched off.', keys: 'narrator test voice try listen',
    control: () => (narr.ok ? key('Test', 'bolt', () => narr.test()) : noSpeech()) });
  Site.command({ id: 'narr-toggle', g: 'Settings', t: 'Narrator on or off', icon: 'globe', keys: 'narrator speech read aloud voice', run: () => { const v = !S.narrate; Site.set('narrate', v); notify(v ? 'narr.on' : 'narr.off', {}, 'bolt'); } });
  Site.command({ id: 'narr-test', g: 'Settings', t: 'Test the narrator', icon: 'globe', keys: 'narrator test voice', run: () => narr.test() });

  // =====================================================================================
  // Focus modes: five separate switches, each changes the page in its own way
  // =====================================================================================
  const MODES = [
    { key: 'adhdFocus', cls: 'uh-focus', t: 'Focus', yue: '專注', d: 'Dim everything but the part you are on, and hide the decorative effects.',
      explain: 'The part of the page under your pointer or keyboard focus stays bright, and the rest is dimmed, never hidden: move the pointer or press Tab to bring another part forward. The moving background and the scrolling ticker are hidden while it is on.' },
    { key: 'adhdLowStim', cls: 'uh-lowstim', t: 'Low stimulation', yue: '低刺激', d: 'Stop animations, soften colours and glow, quieten notifications.',
      explain: 'Stops every animation, lowers colour saturation and glow, and makes everyday notifications smaller and shorter. Warnings still show in full. It adds to your system’s reduced motion setting and never undoes it.' },
    { key: 'adhdTime', cls: 'uh-time', t: 'Time awareness', yue: '時間感', d: 'A small panel with the time, time on this page and time since your last change.',
      explain: 'Shows the current time, how long this page has been open, and how long since you last changed a setting or typed something. It only states the numbers. It does not count streaks, set goals or remind you of anything.' },
    { key: 'adhdOne', cls: 'uh-one', t: 'One thing at a time', yue: '一次一樣', d: 'Show one part of the page at a time, with Next and Back keys.',
      explain: 'Each page is split into its main parts and only one is shown. Next and Back keys under it move between them (Alt and Page Down or Page Up from the keyboard), and the part you were on is remembered for each page. Show everything turns it off in one press, and a link or search result inside another part jumps straight to that part.' },
    { key: 'adhdMomentum', cls: 'uh-momentum', t: 'Momentum', yue: '保持動力', d: 'A small next-step panel that suggests where to go next.',
      explain: 'A small panel suggests the next part of this page and a sensible next page, and has a box for your own next step, which is kept for next time. After 10 minutes with nothing changed it says so, plainly. Not now hides it for 30 minutes.' },
  ];
  Site.strings(Object.fromEntries(MODES.map((m) => [m.t, m.yue])));
  const dock = h('div.uh-dock', { role: 'region', 'aria-label': 'Focus helpers' });
  const ensureDock = () => { if (!dock.isConnected) document.body.append(dock); dock.hidden = !dock.children.length; };
  const unitsOf = () => { const main = $('main'); return main ? [...main.children].filter((el) => !el.matches('.ticker,[aria-hidden="true"],.uh-onebar,script,template,style')) : []; };
  const headingOf = (u, i) => textOf(u && u.querySelector('h1,h2,.h2,h3,.eyebrow')).slice(0, 70) || `Part ${i + 1}`;
  let lastActivity = Date.now(); let lastChange = Date.now();
  ['pointerdown', 'keydown', 'wheel', 'touchstart'].forEach((ev) => addEventListener(ev, () => { lastActivity = Date.now(); }, { passive: true, capture: true }));
  ['input', 'change'].forEach((ev) => addEventListener(ev, () => { lastActivity = lastChange = Date.now(); }, { passive: true, capture: true }));
  Site.on('change', () => { lastChange = lastActivity = Date.now(); });

  const focusMode = (() => {
    let lastPointer = 0; let raf = 0;
    const unitOf = (el) => { const main = $('main'); if (!main || !el || !el.closest) return null; let x = el; while (x && x.parentElement !== main) x = x.parentElement; return x && unitsOf().includes(x) ? x : null; };
    function setActive(u) { if (!u || u.classList.contains('uh-active')) return; unitsOf().forEach((x) => x.classList.toggle('uh-active', x === u)); }
    function byScroll() {
      const y = innerHeight * 0.4; let best = null;
      for (const u of unitsOf()) { if (u.classList.contains('uh-off')) continue; const r = u.getBoundingClientRect(); if (r.height === 0) continue; if (r.top <= y && r.bottom >= y) { best = u; break; } if (!best && r.top > y) best = u; }
      setActive(best || unitsOf().find((u) => !u.classList.contains('uh-off')));
    }
    const pick = (e) => { if (!S.adhdFocus) return; lastPointer = Date.now(); const u = unitOf(e.target); if (u) setActive(u); };
    document.addEventListener('pointerover', pick, { passive: true });
    document.addEventListener('focusin', pick);
    addEventListener('scroll', () => { if (!S.adhdFocus || Date.now() - lastPointer < 1200 || raf) return; raf = requestAnimationFrame(() => { raf = 0; byScroll(); }); }, { passive: true });
    function sync() { if (S.adhdFocus) byScroll(); else $$('main > .uh-active').forEach((x) => x.classList.remove('uh-active')); }
    return { sync, byScroll };
  })();

  const timePanel = (() => {
    let el = null; let timer = null; const opened = Date.now();
    const out = {};
    function draw() {
      if (!el) return; const now = new Date();
      out.clock.textContent = clock(now); out.page.textContent = dur(now - opened);
      const since = Math.floor((now - lastChange) / 60000);
      out.change.textContent = since < 1 ? 'under 1 min' : `${since} min`;
    }
    function sync() {
      if (S.adhdTime && !el) {
        out.clock = h('span.uh-led'); out.page = h('span.uh-led'); out.change = h('span.uh-led.amber');
        el = h('section.uh-dockcard.uh-timecard', { 'aria-label': 'Time awareness' },
          h('div.uh-dockhead', h('span.lamp.on.cyan'), h('b', 'Time'), h('span.grow'), h('button.iconkey.small', { type: 'button', 'aria-label': 'Turn off time awareness', title: 'Turn off time awareness', onclick: () => setMode('adhdTime', false) }, ic('x', 16))),
          h('div.uh-readouts', h('div', h('span.uh-lbl', 'Now'), out.clock), h('div', h('span.uh-lbl', 'On this page'), out.page), h('div', h('span.uh-lbl', 'Since your last change'), out.change)),
          h('div.small.muted.uh-zone', `Times use ${zone()}.`));
        dock.prepend(el); ensureDock(); draw(); timer = setInterval(draw, 1000);
      } else if (!S.adhdTime && el) { clearInterval(timer); el.remove(); el = null; ensureDock(); }
    }
    return { sync };
  })();

  const oneThing = (() => {
    let bar = null; let title = null; let count = null;
    const pos = () => clamp((S.adhdOnePos || {})[page] || 0, 0, Math.max(0, unitsOf().length - 1));
    function go(i, scroll = true) {
      const n = unitsOf().length; i = clamp(i, 0, Math.max(0, n - 1));
      Site.set('adhdOnePos', { ...(S.adhdOnePos || {}), [page]: i }, true); render();
      if (scroll) { const main = $('main'); if (main) scrollTo({ top: Math.max(0, main.getBoundingClientRect().top + scrollY - 90), behavior: reducedMotion() ? 'instant' : 'smooth' }); }
      if (S.adhdFocus) focusMode.byScroll(); momentum.draw();
    }
    function render() {
      const us = unitsOf();
      if (!S.adhdOne || us.length < 2) { us.forEach((u) => u.classList.remove('uh-off')); if (bar) { bar.remove(); bar = null; } return; }
      const i = pos(); us.forEach((u, j) => u.classList.toggle('uh-off', j !== i));
      if (!bar) {
        title = h('span.uh-onetitle', { 'aria-live': 'polite' }); count = h('span.uh-led');
        bar = h('div.uh-onebar', { role: 'navigation', 'aria-label': 'One part at a time' },
          h('button.btn.tonal.small', { type: 'button', 'data-one': 'back', onclick: () => go(pos() - 1) }, ic('history', 16), 'Back'),
          h('div.uh-onemid', count, title),
          h('button.btn.small', { type: 'button', 'data-one': 'next', onclick: () => go(pos() + 1) }, 'Next', ic('bolt', 16)),
          h('button.btn.tonal.small.uh-oneall', { type: 'button', onclick: () => setMode('adhdOne', false) }, ic('list', 16), 'Show everything'));
      }
      const main = $('main'); if (main && bar.parentElement !== main) main.append(bar);
      count.textContent = `${String(i + 1).padStart(2, '0')}/${String(us.length).padStart(2, '0')}`;
      title.textContent = headingOf(us[i], i);
      $('[data-one="back"]', bar).disabled = i === 0; $('[data-one="next"]', bar).disabled = i === us.length - 1;
    }
    function reveal(el) {
      if (!S.adhdOne || !el) return; const us = unitsOf(); const i = us.findIndex((u) => u.contains(el));
      if (i >= 0 && i !== pos()) { go(i, false); requestAnimationFrame(() => el.scrollIntoView({ block: 'center' })); }
    }
    new MutationObserver((muts) => { if (!S.adhdOne) return; for (const m of muts) if (m.target.classList && m.target.classList.contains('teleported')) reveal(m.target); })
      .observe(document.body, { subtree: true, attributes: true, attributeFilter: ['class'] });
    addEventListener('hashchange', () => { try { reveal(document.getElementById(decodeURIComponent(location.hash.slice(1)))); } catch { /* bad hash */ } });
    if (location.hash) setTimeout(() => { try { reveal(document.getElementById(decodeURIComponent(location.hash.slice(1)))); } catch { /* bad hash */ } }, 50);
    return { sync: render, next: () => go(pos() + 1), back: () => go(pos() - 1), pos };
  })();

  const NEXT_PAGE = {
    home: ['demo.html', 'Open the live demo'], features: ['demo.html', 'Try it in the live demo'], demo: ['types.html', 'See every resource type'],
    types: ['download.html', 'Download the app'], download: ['docs.html', 'Read the setup guide'], safety: ['demo.html', 'Try a safe dry run in the demo'],
    docs: ['download.html', 'Download the app'],
  };
  const momentum = (() => {
    let el = null; let timer = null;
    function currentIndex() {
      if (S.adhdOne) return oneThing.pos();
      const y = innerHeight * 0.4; const us = unitsOf(); let idx = 0;
      us.forEach((u, i) => { const r = u.getBoundingClientRect(); if (r.top <= y) idx = i; });
      return idx;
    }
    function suggestions() {
      const out = [];
      if (page === 'demo' && !$('#units .unit') && $('[data-scan]')) out.push({ t: 'Press Scan to run the fake dry run', go: () => { const b = $('[data-scan]'); oneThing.sync(); Site.flash(b); b.focus({ preventScroll: true }); } });
      const us = unitsOf(); const i = currentIndex();
      if (i + 1 < us.length) out.push({ t: `Next on this page: ${headingOf(us[i + 1], i + 1)}`, go: () => { if (S.adhdOne) oneThing.next(); else { us[i + 1].scrollIntoView({ block: 'start', behavior: reducedMotion() ? 'instant' : 'smooth' }); } } });
      const [href, label] = NEXT_PAGE[page] || ['index.html', 'Go to the home page'];
      out.push({ t: label, href });
      return out;
    }
    function draw() {
      if (!el) return;
      const snoozed = (S.adhdSnooze || 0) > Date.now();
      const body = $('.uh-mombody', el);
      if (snoozed) {
        body.replaceChildren(h('div.row', h('span.small.muted', `Hidden until ${clock(new Date(S.adhdSnooze))}.`), key('Show now', 'eye', () => { Site.set('adhdSnooze', 0, true); draw(); })));
        return;
      }
      const mine = h('input.uh-input', { type: 'text', maxlength: '120', value: S.adhdNext || '', placeholder: 'Your next step', 'aria-label': 'Your own next step' });
      const saveMine = () => { const v = mine.value.trim().slice(0, 120); if (v === (S.adhdNext || '')) return; Site.set('adhdNext', v, true); notify('adhd.saved'); };
      mine.addEventListener('change', saveMine); mine.addEventListener('keydown', (e) => { if (e.key === 'Enter') { e.preventDefault(); saveMine(); } });
      const idle = Math.floor((Date.now() - lastChange) / 60000);
      body.replaceChildren(
        h('div.uh-field', h('span.uh-lbl', 'Your next step'), h('div.row', mine, S.adhdNext ? h('button.iconkey.small', { type: 'button', 'aria-label': 'Clear your next step', title: 'Clear your next step', onclick: () => { Site.set('adhdNext', '', true); draw(); } }, ic('x', 14)) : null)),
        h('div.uh-sugs', suggestions().map((s) => (s.href
          ? h('a.uh-sug', { href: s.href }, ic('page', 16), h('span', s.t), h('span.kbd', 'GO'))
          : h('button.uh-sug', { type: 'button', onclick: s.go }, ic('target', 16), h('span', s.t), h('span.kbd', 'GO'))))),
        idle >= 10 ? h('p.small.uh-idle', `Nothing has changed on this page for ${idle} minutes.`) : null,
        h('div.row', key('Not now', 'history', () => { const until = Date.now() + 30 * 60000; Site.set('adhdSnooze', until, true); draw(); notify('adhd.snooze', { time: clock(new Date(until)) }, 'history'); })));
    }
    let scrollT = null;
    addEventListener('scroll', () => { if (!el || el.contains(document.activeElement)) return; clearTimeout(scrollT); scrollT = setTimeout(draw, 400); }, { passive: true });
    function sync() {
      if (S.adhdMomentum && !el) {
        el = h('section.uh-dockcard.uh-momcard', { 'aria-label': 'Next step' },
          h('div.uh-dockhead', h('span.lamp.on.amber'), h('b', 'Next step'), h('span.grow'), h('button.iconkey.small', { type: 'button', 'aria-label': 'Turn off momentum', title: 'Turn off momentum', onclick: () => setMode('adhdMomentum', false) }, ic('x', 16))),
          h('div.uh-mombody'));
        dock.append(el); ensureDock(); draw();
        timer = setInterval(() => { if (!el.contains(document.activeElement)) draw(); }, 30000);
      } else if (!S.adhdMomentum && el) { clearInterval(timer); el.remove(); el = null; ensureDock(); }
    }
    return { sync, draw: () => { if (el && !el.contains(document.activeElement)) draw(); } };
  })();

  function applyModes() {
    for (const m of MODES) root.classList.toggle(m.cls, !!S[m.key]);
    focusMode.sync(); timePanel.sync(); oneThing.sync(); momentum.sync();
  }
  function setMode(k, v) { const m = MODES.find((x) => x.key === k); Site.set(k, v); applyModes(); notify(v ? 'adhd.on' : 'adhd.off', { name: m.t, nameYue: m.yue }, 'target'); }
  for (const m of MODES) {
    Site.setting({ id: m.key, cat: 'focus', key: m.key, t: m.t, d: m.d, explain: `${m.explain} Off unless you switch it on, and it works on its own or together with the other focus modes. These are comfort settings for how the page looks and behaves, not a health tool.`,
      keys: `focus attention adhd calm ${m.t.toLowerCase()} mode`, fmt: (v) => (v ? 'On' : 'Off'), control: () => Site.lever('', S[m.key], (v) => setMode(m.key, v)) });
    Site.command({ id: `mode-${m.key}`, g: 'Settings', t: `${m.t}: on or off`, s: m.d, icon: 'target', keys: `focus mode ${m.t.toLowerCase()}`, run: () => setMode(m.key, !S[m.key]) });
  }
  Site.command({ id: 'one-next', g: 'Commands', t: 'Next part of the page', s: 'While One thing at a time is on', icon: 'bolt', shortcut: ['Alt', 'PageDown'], keys: 'one thing next part', run: () => { if (S.adhdOne) oneThing.next(); } });
  Site.command({ id: 'one-back', g: 'Commands', t: 'Previous part of the page', s: 'While One thing at a time is on', icon: 'history', shortcut: ['Alt', 'PageUp'], keys: 'one thing back previous part', run: () => { if (S.adhdOne) oneThing.back(); } });
  // Low stimulation: everyday notifications go small and short. Warnings stay as they are.
  Site.on('message', (m) => {
    if (!S.adhdLowStim || !m || m.kind === 'warning') return;
    const ts = $$('.toasts .toast'); const t = ts[ts.length - 1]; if (t) t.classList.add('uh-quiet');
  });

  // =====================================================================================
  // Schedules: local rules by day and time, plus an optional settings URL
  // =====================================================================================
  const ONOFF = [[true, 'On'], [false, 'Off']];
  const SKEYS = {
    theme: { t: 'Theme', opts: [['dark', 'Dark'], ['light', 'Light']] },
    lang: { t: 'Language', opts: [['en', 'English'], ['yue', 'Cantonese'], ['both', 'English and Cantonese']], schoolHide: true },
    density: { t: 'Layout density', opts: [['comfortable', 'Comfortable'], ['compact', 'Compact']] },
    accent: { t: 'Accent colour', opts: [['', 'Amber'], ['#FF3D00', 'Red'], ['#39FF88', 'Green'], ['#00E5FF', 'Cyan'], ['#D0BCFF', 'Violet']] },
    motion: { t: 'Animations', opts: ONOFF },
    sound: { t: 'Sound effects', opts: ONOFF },
    dialogEmoji: { t: 'Emojis in dialogs', opts: ONOFF },
    funnyEn: { t: 'English funny level', opts: [1, 2, 3, 4, 5].map((n) => [n, String(n)]), schoolHide: true },
    funnyYue: { t: 'Cantonese funny level', opts: [1, 2, 3, 4, 5].map((n) => [n, String(n)]), schoolHide: true },
    ...Object.fromEntries(MODES.map((m) => [m.key, { t: m.t, opts: ONOFF }])),
  };
  const valOk = (k, v) => !!SKEYS[k] && SKEYS[k].opts.some(([x]) => x === v);
  const valLabel = (k, v) => ((SKEYS[k] && SKEYS[k].opts.find(([x]) => x === v)) || [0, String(v)])[1];
  const DAYS = [[1, 'Mon'], [2, 'Tue'], [3, 'Wed'], [4, 'Thu'], [5, 'Fri'], [6, 'Sat'], [0, 'Sun']];
  const SCHED_KEY = 'uh-schedules'; const REMOTE_KEY = 'uh-sched-remote';
  const MAX_RULES = 40;
  const mins = (s) => { const m = /^(\d{2}):(\d{2})$/.exec(s || ''); if (!m) return null; const v = Number(m[1]) * 60 + Number(m[2]); return Number(m[1]) < 24 && Number(m[2]) < 60 ? v : null; };
  const newId = () => `r${Date.now().toString(36)}${Math.random().toString(36).slice(2, 6)}`;
  function cleanRule(r) {
    if (!r || typeof r !== 'object' || !SKEYS[r.key]) return null;
    const days = Array.isArray(r.days) ? [...new Set(r.days.filter((d) => Number.isInteger(d) && d >= 0 && d <= 6))].sort() : [];
    return { id: typeof r.id === 'string' && /^[\w-]{1,40}$/.test(r.id) ? r.id : newId(), label: typeof r.label === 'string' ? r.label.slice(0, 60) : '', on: r.on !== false,
      days, start: mins(r.start) != null ? r.start : '18:00', end: mins(r.end) != null ? r.end : '07:00', key: r.key, value: valOk(r.key, r.value) ? r.value : SKEYS[r.key].opts[0][0] };
  }
  const sched = (() => {
    let data = { version: 1, rules: [], source: { url: '', every: 15, on: false } }; let loadState = 'ok';
    function load() {
      const r = readJSON(SCHED_KEY); loadState = 'ok';
      if (!r.ok) { loadState = 'bad'; data = { version: 1, rules: [], source: { url: '', every: 15, on: false } }; return; }
      const v = r.v; if (!v) { data = { version: 1, rules: [], source: { url: '', every: 15, on: false } }; return; }
      if (typeof v !== 'object' || (v.version != null && v.version !== 1)) { loadState = v && v.version > 1 ? 'newer' : 'bad'; data = { version: 1, rules: [], source: { url: '', every: 15, on: false } }; return; }
      // version 1 (or an unversioned list from an early build, migrated forward)
      const rules = (Array.isArray(v) ? v : v.rules || []).map(cleanRule).filter(Boolean).slice(0, MAX_RULES);
      const src = v.source && typeof v.source === 'object' ? v.source : {};
      data = { version: 1, rules, source: { url: typeof src.url === 'string' ? src.url.slice(0, 500) : '', every: [5, 15, 30, 60].includes(src.every) ? src.every : 15, on: src.on === true } };
    }
    function save() { store.set(SCHED_KEY, JSON.stringify(data)); loadState = 'ok'; }
    load();
    // ----- matching -----
    function matches(r, now) {
      const s = mins(r.start); const e = mins(r.end); if (!r.on || s == null || e == null || !r.days.length) return false;
      if (isSchool() && SKEYS[r.key].schoolHide) return false;
      const t = now.getHours() * 60 + now.getMinutes(); const d = now.getDay(); const prev = (d + 6) % 7;
      if (s === e) return r.days.includes(d);
      if (s < e) return r.days.includes(d) && t >= s && t < e;
      return (r.days.includes(d) && t >= s) || (r.days.includes(prev) && t < e);
    }
    // ----- remote source -----
    const remote = { values: null, lastGood: 0, err: '', gen: 0, timer: null, checking: false };
    const RREASONS = {
      url: ['The address must start with https:// and have no name or password in it.', '網址要用 https:// 開頭，入面唔可以有用戶名或者密碼。'],
      net: ['The address could not be reached, or it does not allow other sites to read it (CORS).', '連唔到個網址，或者佢唔俾其他網站讀（CORS）。'],
      http: ['The server answered with an error.', '伺服器回覆咗錯誤。'],
      size: ['The answer is larger than 16 KB.', '回覆大過 16 KB。'],
      json: ['The answer is not valid JSON.', '回覆唔係有效嘅 JSON。'],
      shape: ['The answer must be {"version":1,"values":{...}} and nothing else.', '回覆一定要係 {"version":1,"values":{...}}，唔可以有其他嘢。'],
      key: ['The answer names a setting that cannot be scheduled.', '回覆入面有個設定唔可以排程。'],
      value: ['The answer has a value that setting does not take.', '回覆入面有個值，嗰個設定唔接受。'],
      timeout: ['The address took longer than 8 seconds to answer.', '個網址超過 8 秒都未回覆。'],
    };
    class RErr extends Error { constructor(c) { super(c); this.code = c; } }
    function validateRemote(v, valuesOnly) {
      const vals = valuesOnly ? v : (() => {
        if (!v || typeof v !== 'object' || Array.isArray(v)) throw new RErr('shape');
        const ks = Object.keys(v); if (ks.length !== 2 || v.version !== 1 || !v.values || typeof v.values !== 'object' || Array.isArray(v.values)) throw new RErr('shape');
        return v.values;
      })();
      const out = {}; const ks = Object.keys(vals || {}); if (ks.length > 20) throw new RErr('shape');
      for (const k of ks) { if (!SKEYS[k]) throw new RErr('key'); if (!valOk(k, vals[k])) throw new RErr('value'); out[k] = vals[k]; }
      return out;
    }
    const cache = readJSON(REMOTE_KEY).v;
    if (cache && cache.url === data.source.url && data.source.on && Date.now() - (cache.at || 0) < data.source.every * 2 * 60000) {
      try { remote.values = validateRemote(cache.values, true); remote.lastGood = cache.at; } catch { remote.values = null; }
    } else if (cache && cache.at) remote.lastGood = cache.url === data.source.url ? cache.at : 0;
    function urlProblem(u) { try { const x = new URL(u); if (x.protocol !== 'https:' || x.username || x.password) return 'url'; return ''; } catch { return 'url'; } }
    async function readCapped(res, cap) {
      if (!res.body || !res.body.getReader) { const t = await res.text(); if (t.length > cap) throw new RErr('size'); return t; }
      const rd = res.body.getReader(); const chunks = []; let n = 0;
      for (;;) { const { done, value } = await rd.read(); if (done) break; n += value.length; if (n > cap) { try { rd.cancel(); } catch { /* gone */ } throw new RErr('size'); } chunks.push(value); }
      const all = new Uint8Array(n); let o = 0; for (const c of chunks) { all.set(c, o); o += c.length; }
      return new TextDecoder().decode(all);
    }
    async function refresh(manual) {
      const src = data.source;
      if (!src.on || !src.url) { remote.values = null; remote.err = ''; evaluate(); return; }
      const gen = ++remote.gen; remote.checking = true; editorPing();
      const ctl = new AbortController(); const to = setTimeout(() => ctl.abort(), 8000);
      const wasOk = !remote.err;
      try {
        if (urlProblem(src.url)) throw new RErr('url');
        let res;
        try { res = await fetch(src.url, { signal: ctl.signal, redirect: 'error', credentials: 'omit', cache: 'no-store', referrerPolicy: 'no-referrer', mode: 'cors' }); } catch (e) { throw new RErr(ctl.signal.aborted ? 'timeout' : 'net'); }
        if (!res.ok) throw new RErr('http');
        if (Number(res.headers.get('content-length') || 0) > 16384) throw new RErr('size');
        const text = await readCapped(res, 16384);
        let json; try { json = JSON.parse(text); } catch { throw new RErr('json'); }
        const vals = validateRemote(json);
        if (gen !== remote.gen) return;
        remote.values = vals; remote.err = ''; remote.lastGood = Date.now();
        store.set(REMOTE_KEY, JSON.stringify({ url: src.url, at: remote.lastGood, values: vals, source: 'settings URL typed by the visitor' }));
        evaluate();
        if (manual) notify('sched.urlok', { n: Object.keys(vals).length }, 'check');
      } catch (e) {
        if (gen !== remote.gen) return;
        const code = e instanceof RErr ? e.code : 'net';
        remote.values = null; remote.err = code; evaluate();
        if (manual || wasOk) notify('sched.urlfail', { reason: RREASONS[code][0], reasonYue: RREASONS[code][1] }, 'warning');
      } finally { clearTimeout(to); if (gen === remote.gen) { remote.checking = false; editorPing(); } }
    }
    function restartTimer() {
      clearInterval(remote.timer); remote.timer = null;
      if (data.source.on && data.source.url) remote.timer = setInterval(() => { if (!document.hidden) refresh(false); }, clamp(data.source.every, 5, 60) * 60000);
    }
    document.addEventListener('visibilitychange', () => { if (!document.hidden) { evaluate(); if (data.source.on && data.source.url && Date.now() - remote.lastGood > data.source.every * 60000) refresh(false); } });
    // ----- applying overrides without ever saving them as your own settings -----
    const applied = {}; const suspended = {}; let selfApplying = false; let firstEval = true; let current = {};
    const readBase = () => { try { return JSON.parse(store.get('man-site') || '{}'); } catch { return {}; } };
    const baseOf = (k) => { const b = readBase(); return k in b ? b[k] : Site.DEFAULTS[k]; };
    Storage.prototype.setItem = function setItem(k, v) {
      if (this === window.localStorage && k === 'man-site' && Object.keys(applied).length) {
        try { const o = JSON.parse(v); const b = readBase(); for (const key2 of Object.keys(applied)) { if (key2 in b) o[key2] = b[key2]; else delete o[key2]; } v = JSON.stringify(o); } catch { /* leave it */ }
      }
      return rawSetItem.call(this, k, v);
    };
    function writeBase(k, v) { const b = readBase(); b[k] = v; store.set('man-site', JSON.stringify(b)); }
    const sig = (w) => (w ? `${w.type}:${w.id || ''}:${JSON.stringify(w.val)}` : '');
    function compute(now = new Date()) {
      const win = {}; const also = {};
      data.rules.forEach((r, i) => { if (matches(r, now)) { if (win[r.key]) (also[r.key] = also[r.key] || []).push(win[r.key]); win[r.key] = { type: 'rule', id: r.id, i, label: r.label || `Rule ${i + 1}`, val: r.value }; } });
      if (remote.values) for (const [k, v] of Object.entries(remote.values)) { if (isSchool() && SKEYS[k].schoolHide) continue; if (win[k]) (also[k] = also[k] || []).push(win[k]); win[k] = { type: 'url', label: 'settings URL', val: v }; }
      return { win, also };
    }
    function evaluate(quiet) {
      const { win } = compute(); current = win;
      const changed = []; const started = []; const ended = [];
      for (const k of Object.keys(suspended)) if (sig(win[k]) !== suspended[k]) delete suspended[k];
      for (const k of Object.keys(applied)) {
        if (!win[k] || suspended[k]) { const b = baseOf(k); delete applied[k]; if (S[k] !== b) { setS(k, b); changed.push(k); } ended.push(k); }
      }
      for (const [k, w] of Object.entries(win)) {
        if (suspended[k]) continue;
        const had = k in applied; applied[k] = w.val;
        if (S[k] !== w.val) { setS(k, w.val); changed.push(k); if (!had) started.push(k); } else if (!had) started.push(k);
      }
      if (changed.length) {
        selfApplying = true;
        try { Site.apply(); for (const k of changed) Site.emit('change', k, S[k]); if (changed.includes('lang')) Site.loadDict().then(() => { vocab.restoreAll(); Site.translate(); vocab.run(); }); Site.emit('changed'); }
        finally { selfApplying = false; }
        applyModes();
      }
      if (!firstEval && !quiet) {
        const what = (ks, useWin) => ks.map((k) => (useWin ? `${SKEYS[k].t}: ${valLabel(k, win[k].val)} (${win[k].label})` : SKEYS[k].t)).join(', ');
        const st = started.filter((k) => changed.includes(k)); const en = ended.filter((k) => changed.includes(k));
        if (st.length) notify('sched.now', { what: what(st, true) }, 'history');
        if (en.length) notify('sched.ended', { what: what(en, false) }, 'history');
      }
      firstEval = false; editorPing();
    }
    function setS(k, v) { if (k === 'lang') { S.lang = v; } else S[k] = v; }
    // Your own change while a schedule holds that setting: keep yours and leave it alone until the rule next starts.
    function detectManual() {
      if (selfApplying) return;
      for (const k of Object.keys(applied)) {
        if (S[k] !== applied[k]) { writeBase(k, S[k]); suspended[k] = sig(current[k]); delete applied[k]; notify('sched.manual', { what: SKEYS[k].t }, 'history'); editorPing(); }
      }
    }
    Site.on('change', () => detectManual()); Site.on('changed', () => detectManual());
    // Re-check at the start of every minute.
    const tick = () => { evaluate(); setTimeout(tick, 60000 - (Date.now() % 60000) + 50); };
    setTimeout(tick, 60000 - (Date.now() % 60000) + 50);
    addEventListener('storage', (e) => { if (e.key === SCHED_KEY) { load(); restartTimer(); evaluate(); Site.emit('changed'); } });
    let editorPing = () => {};
    const setPing = (fn) => { editorPing = fn; };
    return { data: () => data, loadState: () => loadState, save, load, evaluate, refresh, restartTimer, compute, remote, RREASONS, urlProblem, matches, applied: () => ({ ...applied }), suspended: () => ({ ...suspended }), setPing };
  })();
  evaluateLater();
  function evaluateLater() { sched.evaluate(true); sched.restartTimer(); if (sched.data().source.on && sched.data().source.url) setTimeout(() => sched.refresh(false), 1500); }
  Site.scheduled = { overridden: () => sched.applied() };

  // ----- the rule editor -----
  function ruleSearchText(r, i) { return `${r.label || `Rule ${i + 1}`} ${SKEYS[r.key].t} ${valLabel(r.key, r.value)} ${r.days.map((d) => DAYS.find((x) => x[0] === d)[1]).join(' ')} ${r.start} ${r.end} ${r.on ? 'on' : 'off'}`; }
  function ruleNote(r) {
    const s = mins(r.start); const e = mins(r.end);
    if (!r.days.length) return ['err', 'Pick at least one day, or this rule never runs.'];
    if (s == null || e == null) return ['err', 'Fill in both times.'];
    if (s === e) return ['info', 'Same start and end: runs all day on the chosen days.'];
    if (e < s) return ['info', `Crosses midnight: from ${r.start} on the chosen days until ${r.end} the next morning.`];
    return ['', `From ${r.start} until ${r.end} on the chosen days.`];
  }
  function scheduleEditor() {
    const wrap = h('div.uh-c.uh-wide.uh-panel.uh-sched');
    const st = sched.loadState();
    if (!storageOk) { wrap.append(lampLine('err', 'This browser is not letting the site keep anything, so schedules cannot be saved.')); return wrap; }
    const live = h('div.uh-live', { 'aria-live': 'polite' });
    const list = h('div.uh-rules');
    const sb = Site.searchBar('Filter rules', 'Filter schedule rules');
    const keyOpts = () => Object.entries(SKEYS).filter(([, v]) => !(isSchool() && v.schoolHide));
    function drawLive() {
      const now = new Date(); const { win, also } = sched.compute(now); const susp = sched.suspended();
      const day = now.toLocaleDateString([], { weekday: 'short' });
      const rows = Object.entries(win).map(([k, w]) => h('div.uh-liverow', h('span.lamp.on'), h('span', `${SKEYS[k].t} is ${valLabel(k, w.val)}, from ${w.type === 'url' ? 'the settings URL' : `rule ${w.i + 1} “${w.label}”`}${susp[k] ? ' — paused because you changed it yourself' : ''}.`,
        also[k] ? h('span.muted', ` ${also[k].map((a) => (a.type === 'url' ? 'the settings URL' : `rule ${a.i + 1}`)).join(' and ')} also ${also[k].length > 1 ? 'match' : 'matches'}, but the later one wins.`) : null)));
      live.replaceChildren(h('div.row', h('span.uh-led', `${day} ${clock(now)}`), h('span.small.muted', zone())),
        ...(rows.length ? rows : [h('div.small.muted', 'No rule is active right now. Your own settings are in effect.')]));
      $$('.uh-rule', list).forEach((card) => { const r = sched.data().rules.find((x) => x.id === card.dataset.id); if (r) $('.uh-rulelamp', card).className = `lamp uh-rulelamp${sched.matches(r, now) ? ' on' : ''}`; });
    }
    function persist(what) { sched.save(what); sched.evaluate(); drawLive(); }
    function ruleCard(r, i, total) {
      const note = h('div.uh-rulenote');
      const refreshNote = () => { const [s, t] = ruleNote(r); note.replaceChildren(lampLine(s, t)); card.dataset.search = ruleSearchText(r, i); };
      const dayKeys = DAYS.map(([d, name]) => h('button.chip', { type: 'button', 'aria-pressed': String(r.days.includes(d)), onclick: (e) => {
        r.days = r.days.includes(d) ? r.days.filter((x) => x !== d) : [...r.days, d].sort(); e.currentTarget.setAttribute('aria-pressed', String(r.days.includes(d))); e.currentTarget.classList.toggle('on', r.days.includes(d)); everyKey.setAttribute('aria-pressed', String(r.days.length === 7)); everyKey.classList.toggle('on', r.days.length === 7); refreshNote(); persist('Rule days changed');
      }, class: `chip${r.days.includes(d) ? ' on' : ''}` }, name));
      const everyKey = h('button.chip', { type: 'button', 'aria-pressed': String(r.days.length === 7), class: `chip${r.days.length === 7 ? ' on' : ''}`, onclick: () => { r.days = r.days.length === 7 ? [] : [0, 1, 2, 3, 4, 5, 6]; draw(); persist('Rule days changed'); } }, 'Every day');
      const t1 = h('input.uh-input.uh-time', { type: 'time', value: r.start, 'aria-label': `Start time for rule ${i + 1}`, onchange: (e) => { if (mins(e.target.value) == null) return; r.start = e.target.value; refreshNote(); persist('Rule time changed'); } });
      const t2 = h('input.uh-input.uh-time', { type: 'time', value: r.end, 'aria-label': `End time for rule ${i + 1}`, onchange: (e) => { if (mins(e.target.value) == null) return; r.end = e.target.value; refreshNote(); persist('Rule time changed'); } });
      const keySel = h('select.uh-select', { 'aria-label': `Setting for rule ${i + 1}`, onchange: (e) => { r.key = e.target.value; r.value = SKEYS[r.key].opts[0][0]; draw(); persist('Rule setting changed'); } },
        keyOpts().map(([k, v]) => h('option', { value: k, selected: k === r.key || null }, v.t)));
      const valSel = h('select.uh-select', { 'aria-label': `Value for rule ${i + 1}`, onchange: (e) => { r.value = JSON.parse(e.target.value); refreshNote(); persist('Rule value changed'); } },
        SKEYS[r.key].opts.map(([v, l]) => h('option', { value: JSON.stringify(v), selected: v === r.value || null }, l)));
      const label = h('input.uh-input', { type: 'text', maxlength: '60', value: r.label, placeholder: `Rule ${i + 1}`, 'aria-label': `Name of rule ${i + 1}`, onchange: (e) => { r.label = e.target.value.slice(0, 60); refreshNote(); persist('Rule renamed'); } });
      const move = (d) => { const rs = sched.data().rules; const j = i + d; if (j < 0 || j >= rs.length) return; [rs[i], rs[j]] = [rs[j], rs[i]]; draw(); persist('Rule order changed'); };
      const card = h('div.uh-rule', { 'data-id': r.id, 'data-search': '' },
        h('div.uh-rulehead', h('span.lamp.uh-rulelamp'), h('span.uh-led.small', String(i + 1).padStart(2, '0')), label,
          Site.lever('', r.on, (v) => { r.on = v; refreshNote(); persist(v ? 'Rule switched on' : 'Rule switched off'); }),
          h('span.uh-rulekeys',
            h('button.iconkey.small', { type: 'button', 'aria-label': `Move rule ${i + 1} up`, title: 'Move up (earlier, lower priority)', disabled: i === 0 || null, onclick: () => move(-1) }, h('span.uh-arrow', '▲')),
            h('button.iconkey.small', { type: 'button', 'aria-label': `Move rule ${i + 1} down`, title: 'Move down (later, higher priority)', disabled: i === total - 1 || null, onclick: () => move(1) }, h('span.uh-arrow', '▼')),
            h('button.iconkey.small.uh-del', { type: 'button', 'aria-label': `Remove rule ${i + 1}`, title: 'Remove this rule', onclick: () => { sched.data().rules.splice(i, 1); draw(); persist('Rule removed'); notify('sched.removed'); } }, ic('x', 16)))),
        h('div.uh-field', h('span.uh-lbl', 'Days'), h('div.chips', ...dayKeys, everyKey)),
        h('div.uh-field', h('span.uh-lbl', 'Time'), h('div.row', h('span.small', 'From'), t1, h('span.small', 'to'), t2)),
        h('div.uh-field', h('span.uh-lbl', 'Change'), h('div.row', keySel, h('span.small', 'to'), valSel)),
        note);
      refreshNote();
      return card;
    }
    function draw() {
      const rs = sched.data().rules;
      const top = [];
      if (st === 'bad') top.push(lampLine('err', 'The saved schedule could not be read, so no rules are running. Adding a rule starts a fresh schedule.'));
      if (st === 'newer') top.push(lampLine('warn', 'The saved schedule comes from a newer version of this site, so it is not used here. Adding a rule replaces it.'));
      list.replaceChildren(...top, ...(rs.length ? rs.map((r, i) => ruleCard(r, i, rs.length)) : [h('div.small.muted.uh-empty', 'No rules yet. Add one to change a setting at certain times, like a light theme during the day.')]));
      if (sb._search) sb._search.refresh();
      drawLive();
    }
    const add = key('Add rule', 'plus', () => {
      const rs = sched.data().rules; if (rs.length >= MAX_RULES) return;
      rs.push(cleanRule({ key: 'theme', value: 'light', days: [1, 2, 3, 4, 5], start: '08:00', end: '18:00', label: '' }));
      draw(); persist('Rule added'); notify('sched.added');
      const last = $$('.uh-rule', list).pop(); if (last) { Site.flash(last); $('input', last).focus({ preventScroll: true }); }
    }, '');
    Site.wireSearch(sb, { items: () => $$('.uh-rule', list), text: (el) => el.dataset.search, sample: () => sched.data().rules.map(ruleSearchText) });
    wrap.append(live, sb, list, h('div.row', add, h('span.small.muted', `Up to ${MAX_RULES} rules.`)),
      h('p.uh-note', ic('info', 14), h('span', `Times are in ${zone()}, the time zone of this device. Daylight saving follows your device clock, so a rule at 18:00 stays at 18:00 on the wall clock. When two rules change the same setting at the same time, the later rule in the list wins. A rule that ends earlier than it starts runs past midnight; equal times mean all day. When a rule ends, your own setting comes back, because schedules never overwrite what you saved.`)));
    draw();
    sched.setPing(() => { if (wrap.isConnected) drawLive(); });
    return wrap;
  }
  Site.setting({ id: 'schedRules', cat: 'schedule', t: 'Scheduled settings', d: 'Change the theme, language, layout, accent, motion, funny levels or focus modes at set times.',
    explain: 'Each rule picks days of the week, a start and end time, one setting and the value it should have during that time. The lamp on a rule lights while it is active, and the panel at the top says what is in effect right now and why. Rules are checked every minute. Your own saved settings are never overwritten: when a rule ends, your value comes back, and if you change a setting yourself while a rule holds it, your change is kept until that rule next starts. Rules are saved in this browser only, in a versioned format.',
    keys: 'schedule rules time day night timer automatic theme language weekday', control: scheduleEditor });

  function sourceControl() {
    const src = sched.data().source; const rem = sched.remote;
    const box = h('div.uh-c.uh-wide.uh-panel');
    const url = h('input.uh-input.uh-url', { type: 'url', value: src.url, placeholder: 'https://example.com/settings.json', 'aria-label': 'Settings URL', spellcheck: 'false', autocomplete: 'off' });
    const status = h('div');
    const draw = () => {
      const lines = [];
      if (!src.url) lines.push(lampLine('', 'No URL set.'));
      else if (sched.urlProblem(src.url)) lines.push(lampLine('err', sched.RREASONS.url[0]));
      else if (!src.on) lines.push(lampLine('', 'Switched off. The URL is kept but not checked.'));
      else if (rem.checking) lines.push(lampLine('info', 'Checking now…'));
      else if (rem.values) lines.push(lampLine('on', `In effect: ${Object.entries(rem.values).map(([k, v]) => `${SKEYS[k].t} ${valLabel(k, v)}`).join(', ') || 'no values'}. Checked ${clock(new Date(rem.lastGood))}.`));
      else if (rem.err) lines.push(lampLine('err', `Not in effect: ${sched.RREASONS[rem.err][0]} Your own settings and rules apply.${rem.lastGood ? ` Last good answer at ${clock(new Date(rem.lastGood))}.` : ''}`));
      else lines.push(lampLine('info', 'Waiting for the first check.'));
      status.replaceChildren(...lines);
    };
    const commit = () => { const v = url.value.trim().slice(0, 500); if (v === src.url) return; src.url = v; sched.save('Settings URL changed'); sched.restartTimer(); sched.refresh(true); draw(); };
    url.addEventListener('change', commit); url.addEventListener('keydown', (e) => { if (e.key === 'Enter') { e.preventDefault(); commit(); } });
    box.append(h('div.row', url),
      h('div.row', Site.lever('Use it', src.on, (v) => { src.on = v; sched.save(v ? 'Settings URL on' : 'Settings URL off'); sched.restartTimer(); if (v) sched.refresh(true); else sched.refresh(false); draw(); }),
        segs([[5, '5 min'], [15, '15 min'], [30, '30 min'], [60, '1 hour']], src.every, (v) => { src.every = v; sched.save('Settings URL interval changed'); sched.restartTimer(); }, 'Check every'),
        key('Check now', 'history', () => { commit(); sched.refresh(true); draw(); })),
      status);
    draw();
    const iv = setInterval(() => { if (!box.isConnected) clearInterval(iv); else draw(); }, 2000);
    return box;
  }
  Site.setting({ id: 'schedUrl', cat: 'schedule', t: 'Settings from a URL', d: 'Read setting values from an https JSON address you control.',
    explain: 'The address must use https and answer with exactly {"version":1,"values":{"theme":"light"}} using the same setting names and values as the rules above, at most 16 KB, within 8 seconds, without redirects, and it must allow other sites to read it (CORS). It is checked when you switch it on and then every 5 to 60 minutes while the page is open. Values from the URL win over rules. If a check fails, the URL’s values stop applying, your own settings and rules take over, and a notification says why. URL values are never saved as your own settings. Nothing about you is sent: no cookies, no referrer.',
    keys: 'schedule url api remote json https external source', control: sourceControl });
  Site.setting({ id: 'schedHa', cat: 'schedule', t: 'Home Assistant and saved logins', d: 'Need the desktop app.',
    explain: 'The desktop app can link a rule to a Home Assistant switch or sensor, turning the rule on while that entity is on, and keeps the access token in your operating system’s credential vault. A website has no safe place to keep a token like that and cannot reach a Home Assistant server on your home network, so this page offers only time rules and a public https URL.',
    keys: 'home assistant entity token credential vault desktop', control: () => h('span.uh-c', lampLine('', 'Desktop app only')) });
  Site.command({ id: 'sched-open', g: 'Settings', t: 'Scheduled settings: edit rules', icon: 'history', keys: 'schedule rules time', run: () => Site.settings('schedule', 'schedRules') });

  // =====================================================================================
  // Dim sum surprise: one in ten page loads, from the public photo catalogue
  // =====================================================================================
  // Source: https://raw.githubusercontent.com/Ding-Ding-Projects/dim-sum-photos/main/catalog/index.json
  // (schemaVersion 1.0.0, 2,866 dishes, read 2026-12-15). Only these fields of 120 dishes are kept here.
  // Photos: the public catalog-v1 release assets of Ding-Ding-Projects/dim-sum-photos. A dish whose photo was missing there was left out.
  const DIM_SUM_PHOTOS = 'https://github.com/Ding-Ding-Projects/dim-sum-photos/releases/download/catalog-v1/';
  // [id, English name, Cantonese name, catalogue image path, English alt text, Cantonese alt text]
  const DISHES = [
    ["hk-dish-0001", "Classic Har Gow", "蝦餃", "images/hk-dish-0001-classic-har-gow.png", "Warm tea-house photograph of Classic Har Gow", "港式茶樓木枱上嘅蝦餃"],
    ["hk-dish-0002", "Scallop Har Gow", "帶子蝦餃", "images/hk-dish-0002-scallop-har-gow.png", "Warm tea-house photograph of Scallop Har Gow", "港式茶樓木枱上嘅帶子蝦餃"],
    ["hk-dish-0003", "Bamboo Shoot Har Gow", "筍尖蝦餃", "images/hk-dish-0003-bamboo-shoot-har-gow.png", "Warm tea-house photograph of Bamboo Shoot Har Gow", "港式茶樓木枱上嘅筍尖蝦餃"],
    ["hk-dish-0004", "Crab Roe Har Gow", "蟹籽蝦餃", "images/hk-dish-0004-crab-roe-har-gow.png", "Warm tea-house photograph of Crab Roe Har Gow", "港式茶樓木枱上嘅蟹籽蝦餃"],
    ["hk-dish-0006", "Spinach Shrimp Dumpling", "菠菜蝦餃", "images/hk-dish-0006-spinach-shrimp-dumpling.png", "Warm tea-house photograph of Spinach Shrimp Dumpling", "港式茶樓木枱上嘅菠菜蝦餃"],
    ["hk-dish-0007", "Pea Shoot Shrimp Dumpling", "豆苗蝦餃", "images/hk-dish-0007-pea-shoot-shrimp-dumpling.png", "Warm tea-house photograph of Pea Shoot Shrimp Dumpling", "港式茶樓木枱上嘅豆苗蝦餃"],
    ["hk-dish-0008", "Lobster Dumpling", "龍蝦餃", "images/hk-dish-0008-lobster-dumpling.png", "Warm tea-house photograph of Lobster Dumpling", "港式茶樓木枱上嘅龍蝦餃"],
    ["hk-dish-0009", "Dried Scallop Shrimp Dumpling", "瑤柱蝦餃", "images/hk-dish-0009-dried-scallop-shrimp-dumpling.png", "Warm tea-house photograph of Dried Scallop Shrimp Dumpling", "港式茶樓木枱上嘅瑤柱蝦餃"],
    ["hk-dish-0011", "Classic Siu Mai", "燒賣", "images/hk-dish-0011-classic-siu-mai.png", "Warm tea-house photograph of Classic Siu Mai", "港式茶樓木枱上嘅燒賣"],
    ["hk-dish-0012", "Crab Roe Siu Mai", "蟹籽燒賣", "images/hk-dish-0012-crab-roe-siu-mai.png", "Warm tea-house photograph of Crab Roe Siu Mai", "港式茶樓木枱上嘅蟹籽燒賣"],
    ["hk-dish-0013", "Quail Egg Siu Mai", "鵪鶉蛋燒賣", "images/hk-dish-0013-quail-egg-siu-mai.png", "Warm tea-house photograph of Quail Egg Siu Mai", "港式茶樓木枱上嘅鵪鶉蛋燒賣"],
    ["hk-dish-0015", "Beef Siu Mai", "牛肉燒賣", "images/hk-dish-0015-beef-siu-mai.png", "Warm tea-house photograph of Beef Siu Mai", "港式茶樓木枱上嘅牛肉燒賣"],
    ["hk-dish-0016", "Chicken Siu Mai", "雞肉燒賣", "images/hk-dish-0016-chicken-siu-mai.png", "Warm tea-house photograph of Chicken Siu Mai", "港式茶樓木枱上嘅雞肉燒賣"],
    ["hk-dish-0017", "Mushroom Siu Mai", "北菇燒賣", "images/hk-dish-0017-mushroom-siu-mai.png", "Warm tea-house photograph of Mushroom Siu Mai", "港式茶樓木枱上嘅北菇燒賣"],
    ["hk-dish-0018", "Fish Maw Siu Mai", "花膠燒賣", "images/hk-dish-0018-fish-maw-siu-mai.png", "Warm tea-house photograph of Fish Maw Siu Mai", "港式茶樓木枱上嘅花膠燒賣"],
    ["hk-dish-0020", "Dark Chocolate Crystal Dumpling", "黑朱古力水晶餃", "images/hk-dish-0020-dark-chocolate-crystal-dumpling.png", "Warm tea-house photograph of Dark Chocolate Crystal Dumpling", "港式茶樓木枱上嘅黑朱古力水晶餃"],
    ["hk-dish-0021", "Steamed Beef Balls", "山竹牛肉", "images/hk-dish-0021-steamed-beef-balls.png", "Warm tea-house photograph of Steamed Beef Balls", "港式茶樓木枱上嘅山竹牛肉"],
    ["hk-dish-0022", "Dried Tangerine Peel Beef Balls", "陳皮牛肉球", "images/hk-dish-0022-tangerine-peel-beef-balls.png", "Warm tea-house photograph of Dried Tangerine Peel Beef Balls", "港式茶樓木枱上嘅陳皮牛肉球"],
    ["hk-dish-0024", "Steamed Pork Ribs with Black Bean", "豉汁蒸排骨", "images/hk-dish-0024-black-bean-pork-ribs.png", "Warm tea-house photograph of Steamed Pork Ribs with Black Bean", "港式茶樓木枱上嘅豉汁蒸排骨"],
    ["hk-dish-0025", "Steamed Pork Ribs with Garlic", "蒜香蒸排骨", "images/hk-dish-0025-garlic-pork-ribs.png", "Warm tea-house photograph of Steamed Pork Ribs with Garlic", "港式茶樓木枱上嘅蒜香蒸排骨"],
    ["hk-dish-0026", "Steamed Pork Ribs with Plum Sauce", "梅子蒸排骨", "images/hk-dish-0026-plum-sauce-pork-ribs.png", "Warm tea-house photograph of Steamed Pork Ribs with Plum Sauce", "港式茶樓木枱上嘅梅子蒸排骨"],
    ["hk-dish-0027", "Steamed Chicken Feet in Black Bean Sauce", "豉汁蒸鳳爪", "images/hk-dish-0027-black-bean-chicken-feet.png", "Warm tea-house photograph of Steamed Chicken Feet in Black Bean Sauce", "港式茶樓木枱上嘅豉汁蒸鳳爪"],
    ["hk-dish-0029", "Steamed Beef Tripe with Ginger and Scallion", "薑蔥牛柏葉", "images/hk-dish-0029-ginger-scallion-beef-tripe.png", "Warm tea-house photograph of Steamed Beef Tripe with Ginger and Scallion", "港式茶樓木枱上嘅薑蔥牛柏葉"],
    ["hk-dish-0030", "Steamed Beef Tripe with Chu Hou Sauce", "柱侯金錢肚", "images/hk-dish-0030-chu-hou-beef-tripe.png", "Warm tea-house photograph of Steamed Beef Tripe with Chu Hou Sauce", "港式茶樓木枱上嘅柱侯金錢肚"],
    ["hk-dish-0051", "Classic Char Siu Bao", "叉燒包", "images/hk-dish-0051-classic-char-siu-bao.png", "Warm tea-house photograph of Classic Char Siu Bao", "港式茶樓木枱上嘅叉燒包"],
    ["hk-dish-0055", "Traditional Big Bun", "大包", "images/hk-dish-0055-traditional-big-bun.png", "Warm tea-house photograph of Traditional Big Bun", "港式茶樓木枱上嘅大包"],
    ["hk-dish-0057", "Salted Egg Yolk Custard Bao", "流沙包", "images/hk-dish-0057-salted-egg-custard-bao.png", "Warm tea-house photograph of Salted Egg Yolk Custard Bao", "港式茶樓木枱上嘅流沙包"],
    ["hk-dish-0059", "Black Sesame Bao", "芝麻包", "images/hk-dish-0059-black-sesame-bao.png", "Warm tea-house photograph of Black Sesame Bao", "港式茶樓木枱上嘅芝麻包"],
    ["hk-dish-0061", "Purple Sweet Potato Bao", "紫薯包", "images/hk-dish-0061-purple-sweet-potato-bao.png", "Warm tea-house photograph of Purple Sweet Potato Bao", "港式茶樓木枱上嘅紫薯包"],
    ["hk-dish-0065", "Silver Thread Roll", "銀絲卷", "images/hk-dish-0065-silver-thread-roll.png", "Warm tea-house photograph of Silver Thread Roll", "港式茶樓木枱上嘅銀絲卷"],
    ["hk-dish-0067", "Scallion Flower Roll", "蔥花卷", "images/hk-dish-0067-scallion-flower-roll.png", "Warm tea-house photograph of Scallion Flower Roll", "港式茶樓木枱上嘅蔥花卷"],
    ["hk-dish-0069", "Hedgehog Red Bean Bao", "刺蝟豆沙包", "images/hk-dish-0069-hedgehog-red-bean-bao.png", "Warm tea-house photograph of Hedgehog Red Bean Bao", "港式茶樓木枱上嘅刺蝟豆沙包"],
    ["hk-dish-0073", "Steamed Beef Bao", "牛肉包", "images/hk-dish-0073-steamed-beef-bao.png", "Warm tea-house photograph of Steamed Beef Bao", "港式茶樓木枱上嘅牛肉包"],
    ["hk-dish-0075", "Lamb and Scallion Bao", "蔥香羊肉包", "images/hk-dish-0075-lamb-scallion-bao.png", "Warm tea-house photograph of Lamb and Scallion Bao", "港式茶樓木枱上嘅蔥香羊肉包"],
    ["hk-dish-0077", "Crab Roe Soup Dumplings", "蟹粉小籠包", "images/hk-dish-0077-crab-roe-soup-dumplings.png", "Warm tea-house photograph of Crab Roe Soup Dumplings", "港式茶樓木枱上嘅蟹粉小籠包"],
    ["hk-dish-0079", "Chicken Soup Dumplings", "雞湯小籠包", "images/hk-dish-0079-chicken-soup-dumplings.png", "Warm tea-house photograph of Chicken Soup Dumplings", "港式茶樓木枱上嘅雞湯小籠包"],
    ["hk-dish-0083", "Water Chestnut Cake", "馬蹄糕", "images/hk-dish-0083-water-chestnut-cake.png", "Warm tea-house photograph of Water Chestnut Cake", "港式茶樓木枱上嘅馬蹄糕"],
    ["hk-dish-0085", "Coconut Layer Cake", "椰汁千層糕", "images/hk-dish-0085-coconut-layer-cake.png", "Warm tea-house photograph of Coconut Layer Cake", "港式茶樓木枱上嘅椰汁千層糕"],
    ["hk-dish-0087", "Osmanthus Water Chestnut Cake", "桂花馬蹄糕", "images/hk-dish-0087-osmanthus-water-chestnut-cake.png", "Warm tea-house photograph of Osmanthus Water Chestnut Cake", "港式茶樓木枱上嘅桂花馬蹄糕"],
    ["hk-dish-0101", "Classic Spring Rolls", "炸春卷", "images/hk-dish-0101-classic-spring-rolls.png", "Warm tea-house photograph of Classic Spring Rolls", "港式茶樓木枱上嘅炸春卷"],
    ["hk-dish-0103", "Taro Spring Rolls", "芋絲春卷", "images/hk-dish-0103-taro-spring-rolls.png", "Warm tea-house photograph of Taro Spring Rolls", "港式茶樓木枱上嘅芋絲春卷"],
    ["hk-dish-0105", "Crispy Taro Dumplings", "蜂巢芋角", "images/hk-dish-0105-crispy-taro-dumplings.png", "Warm tea-house photograph of Crispy Taro Dumplings", "港式茶樓木枱上嘅蜂巢芋角"],
    ["hk-dish-0107", "Taro Duck Dumplings", "香芋鴨角", "images/hk-dish-0107-taro-duck-dumplings.png", "Warm tea-house photograph of Taro Duck Dumplings", "港式茶樓木枱上嘅香芋鴨角"],
    ["hk-dish-0111", "Sesame Balls", "煎堆", "images/hk-dish-0111-sesame-balls.png", "Warm tea-house photograph of Sesame Balls", "港式茶樓木枱上嘅煎堆"],
    ["hk-dish-0113", "Black Sesame Balls", "黑芝麻煎堆", "images/hk-dish-0113-black-sesame-balls.png", "Warm tea-house photograph of Black Sesame Balls", "港式茶樓木枱上嘅黑芝麻煎堆"],
    ["hk-dish-0115", "Deep-Fried Pork Wontons", "炸雲吞", "images/hk-dish-0115-deep-fried-wontons.png", "Warm tea-house photograph of Deep-Fried Pork Wontons", "港式茶樓木枱上嘅炸雲吞"],
    ["hk-dish-0119", "Deep-Fried Bean Curd Skin Rolls", "炸腐皮卷", "images/hk-dish-0119-deep-fried-bean-curd-rolls.png", "Warm tea-house photograph of Deep-Fried Bean Curd Skin Rolls", "港式茶樓木枱上嘅炸腐皮卷"],
    ["hk-dish-0122", "Mango Shrimp Rolls", "芒果蝦卷", "images/hk-dish-0122-mango-shrimp-rolls.png", "Warm tea-house photograph of Mango Shrimp Rolls", "港式茶樓木枱上嘅芒果蝦卷"],
    ["hk-dish-0124", "Salt and Pepper Whitebait", "椒鹽白飯魚", "images/hk-dish-0124-salt-pepper-whitebait.png", "Warm tea-house photograph of Salt and Pepper Whitebait", "港式茶樓木枱上嘅椒鹽白飯魚"],
    ["hk-dish-0126", "Pan-Fried Radish Cake", "香煎蘿蔔糕", "images/hk-dish-0126-pan-fried-radish-cake.png", "Warm tea-house photograph of Pan-Fried Radish Cake", "港式茶樓木枱上嘅香煎蘿蔔糕"],
    ["hk-dish-0130", "Pan-Fried Chive Dumplings", "香煎韭菜餃", "images/hk-dish-0130-pan-fried-chive-dumplings.png", "Warm tea-house photograph of Pan-Fried Chive Dumplings", "港式茶樓木枱上嘅香煎韭菜餃"],
    ["hk-dish-0132", "Pan-Fried Soup Buns", "生煎包", "images/hk-dish-0132-pan-fried-soup-buns.png", "Warm tea-house photograph of Pan-Fried Soup Buns", "港式茶樓木枱上嘅生煎包"],
    ["hk-dish-0134", "Pan-Fried Shrimp Cakes", "香煎蝦餅", "images/hk-dish-0134-pan-fried-shrimp-cakes.png", "Warm tea-house photograph of Pan-Fried Shrimp Cakes", "港式茶樓木枱上嘅香煎蝦餅"],
    ["hk-dish-0138", "Pan-Fried Stuffed Tofu", "煎釀豆腐", "images/hk-dish-0138-pan-fried-stuffed-tofu.png", "Warm tea-house photograph of Pan-Fried Stuffed Tofu", "港式茶樓木枱上嘅煎釀豆腐"],
    ["hk-dish-0141", "Portuguese Egg Tarts", "葡撻", "images/hk-dish-0141-portuguese-egg-tarts.png", "Warm tea-house photograph of Portuguese Egg Tarts", "港式茶樓木枱上嘅葡撻"],
    ["hk-dish-0151", "Plain Rice Noodle Rolls", "齋腸粉", "images/hk-dish-0151-plain-rice-noodle-rolls.png", "Warm tea-house photograph of Plain Rice Noodle Rolls", "港式茶樓木枱上嘅齋腸粉"],
    ["hk-dish-0153", "Beef Rice Noodle Rolls", "牛肉腸粉", "images/hk-dish-0153-beef-rice-noodle-rolls.png", "Warm tea-house photograph of Beef Rice Noodle Rolls", "港式茶樓木枱上嘅牛肉腸粉"],
    ["hk-dish-0157", "Fish Slice Rice Noodle Rolls", "魚片腸粉", "images/hk-dish-0157-fish-slice-rice-noodle-rolls.png", "Warm tea-house photograph of Fish Slice Rice Noodle Rolls", "港式茶樓木枱上嘅魚片腸粉"],
    ["hk-dish-0159", "Scallop Rice Noodle Rolls", "帶子腸粉", "images/hk-dish-0159-scallop-rice-noodle-rolls.png", "Warm tea-house photograph of Scallop Rice Noodle Rolls", "港式茶樓木枱上嘅帶子腸粉"],
    ["hk-dish-0162", "Fried Dough Stick Rice Noodle Rolls", "炸兩", "images/hk-dish-0162-fried-dough-rice-rolls.png", "Warm tea-house photograph of Fried Dough Stick Rice Noodle Rolls", "港式茶樓木枱上嘅炸兩"],
    ["hk-dish-0166", "Coriander Rice Noodle Rolls", "芫茜腸粉", "images/hk-dish-0166-coriander-rice-noodle-rolls.png", "Warm tea-house photograph of Coriander Rice Noodle Rolls", "港式茶樓木枱上嘅芫茜腸粉"],
    ["hk-dish-0168", "Sesame-Hoisin Rice Noodle Rolls", "混醬腸粉", "images/hk-dish-0168-mixed-sauce-rice-rolls.png", "Warm tea-house photograph of Sesame-Hoisin Rice Noodle Rolls", "港式茶樓木枱上嘅混醬腸粉"],
    ["hk-dish-0170", "Pork Kidney Rice Noodle Rolls", "豬腰腸粉", "images/hk-dish-0170-pork-kidney-rice-noodle-rolls.png", "Warm tea-house photograph of Pork Kidney Rice Noodle Rolls", "港式茶樓木枱上嘅豬腰腸粉"],
    ["hk-dish-0172", "Shrimp and Pork Wontons", "蝦子鮮肉雲吞", "images/hk-dish-0172-shrimp-pork-wontons.png", "Warm tea-house photograph of Shrimp and Pork Wontons", "港式茶樓木枱上嘅蝦子鮮肉雲吞"],
    ["hk-dish-0176", "Chive and Shrimp Crystal Dumplings", "韭菜鮮蝦餃", "images/hk-dish-0176-chive-shrimp-crystal-dumplings.png", "Warm tea-house photograph of Chive and Shrimp Crystal Dumplings", "港式茶樓木枱上嘅韭菜鮮蝦餃"],
    ["hk-dish-0178", "Pumpkin Seafood Dumplings", "南瓜海鮮餃", "images/hk-dish-0178-pumpkin-seafood-dumplings.png", "Warm tea-house photograph of Pumpkin Seafood Dumplings", "港式茶樓木枱上嘅南瓜海鮮餃"],
    ["hk-dish-0181", "Steamed Pork Dumplings", "蒸豬肉餃", "images/hk-dish-0181-steamed-pork-dumplings.png", "Warm tea-house photograph of Steamed Pork Dumplings", "港式茶樓木枱上嘅蒸豬肉餃"],
    ["hk-dish-0183", "Steamed Chicken Dumplings", "蒸雞肉餃", "images/hk-dish-0183-steamed-chicken-dumplings.png", "Warm tea-house photograph of Steamed Chicken Dumplings", "港式茶樓木枱上嘅蒸雞肉餃"],
    ["hk-dish-0187", "Steamed Taro Dumplings", "香芋素餃", "images/hk-dish-0187-steamed-taro-dumplings.png", "Warm tea-house photograph of Steamed Taro Dumplings", "港式茶樓木枱上嘅香芋素餃"],
    ["hk-dish-0189", "Steamed Watercress Dumplings", "西洋菜餃", "images/hk-dish-0189-steamed-watercress-dumplings.png", "Warm tea-house photograph of Steamed Watercress Dumplings", "港式茶樓木枱上嘅西洋菜餃"],
    ["hk-dish-0191", "Dried Scallop Sticky Rice Dumplings", "瑤柱糯米餃", "images/hk-dish-0191-dried-scallop-sticky-rice-dumplings.png", "Warm tea-house photograph of Dried Scallop Sticky Rice Dumplings", "港式茶樓木枱上嘅瑤柱糯米餃"],
    ["hk-dish-0232", "Almond Sweet Soup", "杏仁茶", "images/hk-dish-0232-almond-sweet-soup.png", "Warm tea-house photograph of Almond Sweet Soup", "港式茶樓木枱上嘅杏仁茶"],
    ["hk-dish-0233", "Black Sesame Sweet Soup", "芝麻糊", "images/hk-dish-0233-black-sesame-sweet-soup.png", "Warm tea-house photograph of Black Sesame Sweet Soup", "港式茶樓木枱上嘅芝麻糊"],
    ["hk-dish-0234", "Walnut Sweet Soup", "合桃糊", "images/hk-dish-0234-walnut-sweet-soup.png", "Warm tea-house photograph of Walnut Sweet Soup", "港式茶樓木枱上嘅合桃糊"],
    ["hk-dish-0235", "Red Bean Sweet Soup", "紅豆沙", "images/hk-dish-0235-red-bean-sweet-soup.png", "Warm tea-house photograph of Red Bean Sweet Soup", "港式茶樓木枱上嘅紅豆沙"],
    ["hk-dish-0237", "Sweet Tofu Pudding", "豆腐花", "images/hk-dish-0237-sweet-tofu-pudding.png", "Warm tea-house photograph of Sweet Tofu Pudding", "港式茶樓木枱上嘅豆腐花"],
    ["hk-dish-0238", "Ginger Milk Curd", "薑汁撞奶", "images/hk-dish-0238-ginger-milk-curd.png", "Warm tea-house photograph of Ginger Milk Curd", "港式茶樓木枱上嘅薑汁撞奶"],
    ["hk-dish-0239", "Steamed Milk Pudding", "燉奶", "images/hk-dish-0239-steamed-milk-pudding.png", "Warm tea-house photograph of Steamed Milk Pudding", "港式茶樓木枱上嘅燉奶"],
    ["hk-dish-0751", "Classic Crystal Chive and Water Chestnut Dumpling", "水晶韭菜馬蹄餃", "images/hk-dish-0751-classic-crystal-chive-and-water-chestnut-dumpling.png", "Classic Crystal Chive and Water Chestnut Dumpling presented as one freshly prepared Hong Kong dish on a ceramic plate.", "一碟新鮮整好嘅水晶韭菜馬蹄餃，用陶瓷碟上枱。"],
    ["hk-dish-0756", "Classic Crystal Spinach and Bamboo Shoot Dumpling", "水晶菠菜竹筍餃", "images/hk-dish-0756-classic-crystal-spinach-and-bamboo-shoot-dumpling.png", "Classic Crystal Spinach and Bamboo Shoot Dumpling presented as one freshly prepared Hong Kong dish on a ceramic plate.", "一碟新鮮整好嘅水晶菠菜竹筍餃，用陶瓷碟上枱。"],
    ["hk-dish-0762", "Black Truffle Crystal Pumpkin and Pine Nut Dumpling", "黑松露水晶南瓜松子餃", "images/hk-dish-0762-black-truffle-crystal-pumpkin-and-pine-nut-dumpling.png", "Black Truffle Crystal Pumpkin and Pine Nut Dumpling presented as one freshly prepared Hong Kong dish on a ceramic plate.", "一碟新鮮整好嘅黑松露水晶南瓜松子餃，用陶瓷碟上枱。"],
    ["hk-dish-0767", "Black Truffle Crystal Beetroot and Lotus Root Dumpling", "黑松露水晶紅菜頭蓮藕餃", "images/hk-dish-0767-black-truffle-crystal-beetroot-and-lotus-root-dumpling.png", "Black Truffle Crystal Beetroot and Lotus Root Dumpling presented as one freshly prepared Hong Kong dish on a ceramic plate.", "一碟新鮮整好嘅黑松露水晶紅菜頭蓮藕餃，用陶瓷碟上枱。"],
    ["hk-dish-0777", "Whole-Wheat Barbecue King Oyster Mushroom Steamed Bun", "全麥素叉燒杏鮑菇包", "images/hk-dish-0777-whole-wheat-barbecue-king-oyster-mushroom-steamed-bun.png", "Whole-Wheat Barbecue King Oyster Mushroom Steamed Bun presented as one freshly prepared Hong Kong dish on a ceramic plate.", "一碟新鮮整好嘅全麥素叉燒杏鮑菇包，用陶瓷碟上枱。"],
    ["hk-dish-0783", "Pumpkin Curry Potato Steamed Bun", "南瓜皮咖喱薯仔包", "images/hk-dish-0783-pumpkin-curry-potato-steamed-bun.png", "Pumpkin Curry Potato Steamed Bun presented as one freshly prepared Hong Kong dish on a ceramic plate.", "一碟新鮮整好嘅南瓜皮咖喱薯仔包，用陶瓷碟上枱。"],
    ["hk-dish-0788", "Pumpkin Ginger Sesame Tofu Steamed Bun", "南瓜皮薑香芝麻豆腐包", "images/hk-dish-0788-pumpkin-ginger-sesame-tofu-steamed-bun.png", "Pumpkin Ginger Sesame Tofu Steamed Bun presented as one freshly prepared Hong Kong dish on a ceramic plate.", "一碟新鮮整好嘅南瓜皮薑香芝麻豆腐包，用陶瓷碟上枱。"],
    ["hk-dish-0798", "Pumpkin Taro and Ginkgo Steamed Bun", "南瓜皮芋頭白果包", "images/hk-dish-0798-pumpkin-taro-and-ginkgo-steamed-bun.png", "Pumpkin Taro and Ginkgo Steamed Bun presented as one freshly prepared Hong Kong dish on a ceramic plate.", "一碟新鮮整好嘅南瓜皮芋頭白果包，用陶瓷碟上枱。"],
    ["hk-dish-0804", "Sesame Pastry with Mixed Mushroom Filling", "雜菌芝麻酥", "images/hk-dish-0804-sesame-pastry-with-mixed-mushroom-filling.png", "Sesame Pastry with Mixed Mushroom Filling presented as one freshly prepared Hong Kong dish on a ceramic plate.", "一碟新鮮整好嘅雜菌芝麻酥，用陶瓷碟上枱。"],
    ["hk-dish-0809", "Sesame Pastry with Chive and Tofu Filling", "韭菜豆腐芝麻酥", "images/hk-dish-0809-sesame-pastry-with-chive-and-tofu-filling.png", "Sesame Pastry with Chive and Tofu Filling presented as one freshly prepared Hong Kong dish on a ceramic plate.", "一碟新鮮整好嘅韭菜豆腐芝麻酥，用陶瓷碟上枱。"],
    ["hk-dish-0260", "Chocolate Lava Egg Tart", "朱古力流心蛋撻", "images/hk-dish-0260-chocolate-lava-egg-tart.png", "Close catalog photograph of chocolate-filled Chocolate Lava Egg Tart served on Hong Kong restaurant tableware.", "朱古力餡「朱古力流心蛋撻」用港式餐廳器皿上枱嘅近鏡點心相。"],
    ["hk-dish-0380", "Orange Chocolate Fried Parcel", "香橙朱古力炸角", "images/hk-dish-0380-orange-chocolate-fried-parcel.png", "Close catalog photograph of chocolate-filled Orange Chocolate Fried Parcel served on Hong Kong restaurant tableware.", "朱古力餡「香橙朱古力炸角」用港式餐廳器皿上枱嘅近鏡點心相。"],
    ["hk-dish-0440", "Coffee Chocolate Crispy Pillow", "咖啡朱古力脆枕", "images/hk-dish-0440-coffee-chocolate-crispy-pillow.png", "Close catalog photograph of chocolate-filled Coffee Chocolate Crispy Pillow served on Hong Kong restaurant tableware.", "朱古力餡「咖啡朱古力脆枕」用港式餐廳器皿上枱嘅近鏡點心相。"],
    ["hk-dish-0760", "Dark Chocolate Black Sesame Xiao Long Bao", "黑巧克力黑芝麻小籠包", "images/hk-dish-0760-dark-chocolate-black-sesame-xiao-long-bao.png", "Dark Chocolate Black Sesame Xiao Long Bao with one piece opened to show its chocolate filling.", "黑巧克力黑芝麻小籠包切開一件，清楚見到入面嘅巧克力餡。"],
    ["hk-dish-0880", "Espresso Chocolate Rice Roll", "特濃咖啡巧克力腸粉", "images/hk-dish-0880-espresso-chocolate-rice-roll.png", "Espresso Chocolate Rice Roll with one piece opened to show its chocolate filling.", "特濃咖啡巧克力腸粉切開一件，清楚見到入面嘅巧克力餡。"],
    ["hk-dish-0940", "Coconut Chocolate Custard Sponge Cake", "椰香巧克力流心馬拉糕", "images/hk-dish-0940-coconut-chocolate-custard-sponge-cake.png", "Coconut Chocolate Custard Sponge Cake with one piece opened to show its chocolate filling.", "椰香巧克力流心馬拉糕切開一件，清楚見到入面嘅巧克力餡。"],
    ["hk-dish-0196", "Clay Pot Rice with Chinese Sausage", "臘味煲仔飯", "images/hk-dish-0196-sausage-clay-pot-rice.png", "Warm tea-house photograph of Clay Pot Rice with Chinese Sausage", "港式茶樓木枱上嘅臘味煲仔飯"],
    ["hk-dish-0202", "Sampan Congee", "艇仔粥", "images/hk-dish-0202-sampan-congee.png", "Warm tea-house photograph of Sampan Congee", "港式茶樓木枱上嘅艇仔粥"],
    ["hk-dish-0212", "Abalone and Chicken Congee", "鮑魚雞粥", "images/hk-dish-0212-abalone-chicken-congee.png", "Warm tea-house photograph of Abalone and Chicken Congee", "港式茶樓木枱上嘅鮑魚雞粥"],
    ["hk-dish-0217", "Fish Belly Congee", "魚腩粥", "images/hk-dish-0217-fish-belly-congee.png", "Warm tea-house photograph of Fish Belly Congee", "港式茶樓木枱上嘅魚腩粥"],
    ["hk-dish-0223", "Seaweed and Minced Pork Congee", "紫菜肉碎粥", "images/hk-dish-0223-seaweed-pork-congee.png", "Warm tea-house photograph of Seaweed and Minced Pork Congee", "港式茶樓木枱上嘅紫菜肉碎粥"],
    ["hk-dish-0630", "Hong Kong Dessert-Shop Red Bean Sweet Soup", "香港糖水舖陳皮紅豆沙", "images/hk-dish-0630-hong-kong-dessert-shop-red-bean-sweet-soup.png", "A single serving of Hong Kong Dessert-Shop Red Bean Sweet Soup, a thick burgundy red-bean soup with softened beans and a curl of tangerine peel.", "一份喺溫暖嘅香港糖水舖大理石枱上擺好嘅香港糖水舖陳皮紅豆沙。"],
    ["hk-dish-0634", "Papaya Snow Fungus Sweet Soup", "木瓜雪耳糖水", "images/hk-dish-0634-papaya-snow-fungus-sweet-soup.png", "A single serving of Papaya Snow Fungus Sweet Soup, orange papaya cubes and ruffled translucent snow fungus in a clear syrup.", "一份喺溫暖嘅香港糖水舖大理石枱上擺好嘅木瓜雪耳糖水。"],
    ["hk-dish-0638", "Hong Kong Dessert-Shop Ginger Milk Curd", "香港糖水舖薑汁撞奶", "images/hk-dish-0638-hong-kong-dessert-shop-ginger-milk-curd.png", "A single serving of Hong Kong Dessert-Shop Ginger Milk Curd, a pristine bowl of softly set white milk curd with a delicate skin.", "一份喺溫暖嘅香港糖水舖大理石枱上擺好嘅香港糖水舖薑汁撞奶。"],
    ["hk-dish-0642", "Mixed Fruit Grass Jelly", "什果涼粉", "images/hk-dish-0642-mixed-fruit-grass-jelly.png", "A single serving of Mixed Fruit Grass Jelly, black grass-jelly cubes surrounded by colourful fresh fruit pieces and crushed ice.", "一份喺溫暖嘅香港糖水舖大理石枱上擺好嘅什果涼粉。"],
    ["hk-dish-0600", "Chocolate Lava Ma Lai Go", "巧克力流心馬拉糕", "images/hk-dish-0600-chocolate-lava-ma-lai-go.png", "A single serving of Chocolate Lava Ma Lai Go, a tall steamed brown-sugar sponge cake cut open around a warm dark-chocolate core.", "一份擺喺傳統香港餅店入面嘅玻璃面陳列盤嘅巧克力流心馬拉糕。"],
    ["hk-dish-0604", "Hong Kong Bakery Sausage Bun", "港式餅店腸仔包", "images/hk-dish-0604-hong-kong-bakery-sausage-bun.png", "A single serving of Hong Kong Bakery Sausage Bun, a shiny soft dough braid wrapped neatly around a pink sausage.", "一份擺喺傳統香港餅店入面嘅玻璃面陳列盤嘅港式餅店腸仔包。"],
    ["hk-dish-0608", "Hong Kong Bakery Puff Pastry Egg Tart", "港式餅店酥皮蛋撻", "images/hk-dish-0608-hong-kong-bakery-puff-pastry-egg-tart.png", "A single serving of Hong Kong Bakery Puff Pastry Egg Tart, a glossy yellow custard set inside many crisp flaky pastry layers.", "一份擺喺傳統香港餅店入面嘅玻璃面陳列盤嘅港式餅店酥皮蛋撻。"],
    ["hk-dish-0616", "Husband Cake", "老公餅", "images/hk-dish-0616-husband-cake.png", "A single serving of Husband Cake, a savoury flat flaky pastry with a peppery pork and sesame filling.", "一份擺喺傳統香港餅店入面嘅玻璃面陳列盤嘅老公餅。"],
    ["hk-dish-0620", "Chocolate Lava Egg Yolk Pastry", "巧克力流心蛋黃酥", "images/hk-dish-0620-chocolate-lava-egg-yolk-pastry.png", "A single serving of Chocolate Lava Egg Yolk Pastry, a flaky round pastry halved to show salted egg yolk surrounded by molten dark chocolate.", "一份擺喺傳統香港餅店入面嘅玻璃面陳列盤嘅巧克力流心蛋黃酥。"],
    ["hk-dish-0551", "Cha Chaan Teng Baked Pork Chop Rice", "茶記焗豬扒飯", "images/hk-dish-0551-cha-chaan-teng-baked-pork-chop-rice.png", "A single serving of Cha Chaan Teng Baked Pork Chop Rice, a pork chop over rice under tangy tomato sauce and browned melted cheese.", "一份擺喺懷舊香港茶餐廳入面嘅綠邊枱嘅茶記焗豬扒飯。"],
    ["hk-dish-0558", "Black Pepper Pork Chop Rice", "黑椒豬扒飯", "images/hk-dish-0558-black-pepper-pork-chop-rice.png", "A single serving of Black Pepper Pork Chop Rice, pan-fried pork chop and rice drenched with onion-rich black-pepper gravy.", "一份擺喺懷舊香港茶餐廳入面嘅綠邊枱嘅黑椒豬扒飯。"],
    ["hk-dish-0573", "Borscht Beef Macaroni", "羅宋湯牛肉通粉", "images/hk-dish-0573-borscht-beef-macaroni.png", "A single serving of Borscht Beef Macaroni, macaroni and sliced beef in Hong Kong-style red borscht with cabbage and carrot.", "一份擺喺懷舊香港茶餐廳入面嘅綠邊枱嘅羅宋湯牛肉通粉。"],
    ["hk-dish-0581", "Luncheon Meat and Egg Sandwich", "餐肉蛋治", "images/hk-dish-0581-luncheon-meat-and-egg-sandwich.png", "A single serving of Luncheon Meat and Egg Sandwich, triangular soft-bread sandwich with seared luncheon meat and folded egg.", "一份擺喺懷舊香港茶餐廳入面嘅綠邊枱嘅餐肉蛋治。"],
    ["hk-dish-0588", "Butter and Condensed Milk Toast", "奶油多士", "images/hk-dish-0588-butter-and-condensed-milk-toast.png", "A single serving of Butter and Condensed Milk Toast, golden toast spread with melting butter and a glossy condensed-milk drizzle.", "一份擺喺懷舊香港茶餐廳入面嘅綠邊枱嘅奶油多士。"],
    ["hk-dish-0682", "Black Cow Ice Cream Cola", "黑牛", "images/hk-dish-0682-black-cow-ice-cream-cola.png", "A single serving of Black Cow Ice Cream Cola, dark fizzy cola crowned with a round scoop of vanilla ice cream in a tall glass.", "一份擺喺懷舊香港茶餐廳入面嘅綠邊枱嘅黑牛。"],
    ["hk-dish-0687", "Malted Milk Drink", "好立克", "images/hk-dish-0687-malted-milk-drink.png", "A single serving of Malted Milk Drink, a creamy beige malted drink in a plain thick ceramic mug.", "一份擺喺懷舊香港茶餐廳入面嘅綠邊枱嘅好立克。"],
    ["hk-dish-0692", "Fresh Sugarcane Juice", "鮮榨蔗汁", "images/hk-dish-0692-fresh-sugarcane-juice.png", "A single serving of Fresh Sugarcane Juice, cloudy pale-green freshly pressed sugarcane juice in a tall unlabelled glass.", "一份擺喺傳統香港果汁檔嘅不鏽鋼櫃枱嘅鮮榨蔗汁。"],
    ["hk-dish-0251", "Roast Goose", "燒鵝", "images/hk-dish-0251-roast-goose.png", "Close catalog photograph of Roast Goose served on Hong Kong restaurant tableware.", "港式「燒鵝」用餐廳器皿上枱嘅近鏡菜式相。"],
    ["hk-dish-0257", "Suckling Pig Platter", "乳豬拼盤", "images/hk-dish-0257-suckling-pig-platter.png", "Close catalog photograph of Suckling Pig Platter served on Hong Kong restaurant tableware.", "港式「乳豬拼盤」用餐廳器皿上枱嘅近鏡菜式相。"],
    ["hk-dish-0261", "Red Fermented Bean Curd Roast Duck", "南乳燒鴨", "images/hk-dish-0261-red-fermented-bean-curd-roast-duck.png", "Close catalog photograph of Red Fermented Bean Curd Roast Duck served on Hong Kong restaurant tableware.", "港式「南乳燒鴨」用餐廳器皿上枱嘅近鏡菜式相。"],
    ["hk-dish-0264", "Five-Spice Beef Shin", "五香牛𦟌", "images/hk-dish-0264-five-spice-beef-shin.png", "Close catalog photograph of Five-Spice Beef Shin served on Hong Kong restaurant tableware.", "港式「五香牛𦟌」用餐廳器皿上枱嘅近鏡菜式相。"],
  ];
  const dim = (() => {
    const fires = Math.random() < 0.1; // drawn once per page load
    const firstVisit = !(S.toured || {})[page];
    let done = false; let card = null; let timer = null;
    const busy = () => $('.tourtip,.tourring,.scrim,.drawer,.ctxmenu,[aria-modal="true"],dialog[open]') || document.body.classList.contains('red-alert') || $('[data-lamp="scan"].on');
    function show(d, force) {
      if (!force && (isSchool() || done)) return; done = true;
      const [id, en, zh, path, altEn, altYue] = d;
      const img = new Image(); img.decoding = 'async'; img.referrerPolicy = 'no-referrer'; img.width = 112; img.height = 112;
      img.alt = Site.lang() === 'yue' ? `${zh}（${en}）：${altYue}` : `${en} (${zh}): ${altEn}`;
      img.onerror = () => { console.info(`Dim sum photo not available for ${id}; the surprise was skipped.`); };
      img.onload = () => {
        if (isSchool() && !force) return;
        const line = Site.say('dimsum.card');
        card = h('aside.uh-dimsum', { role: 'status', 'aria-live': 'polite', 'aria-label': 'Dim sum surprise', 'data-school-hide': '' },
          h('div.uh-dimimg', img),
          h('div.uh-dimtext', h('div.eyebrow', 'Dim sum surprise'), h('b.uh-dimname.nolang.uh-novocab', `${en} · ${zh}`), h('span.small', line)),
          h('button.iconkey.small', { type: 'button', 'aria-label': 'Close the dim sum card', title: 'Close', onclick: () => close() }, ic('x', 16)));
        document.body.append(card);
        lastVars.set('dimsum.spoken', { en, zh });
        Site.emit('message', { id: 'dimsum.spoken', text: Site.say('dimsum.spoken', { en, zh }), kind: 'info', at: Date.now() });
        let left = 9000; let t0 = Date.now();
        const arm = () => { t0 = Date.now(); timer = setTimeout(close, left); };
        card.addEventListener('pointerenter', () => { clearTimeout(timer); left -= Date.now() - t0; });
        card.addEventListener('pointerleave', () => { left = Math.max(2500, left); arm(); });
        arm();
      };
      img.src = DIM_SUM_PHOTOS + path.split('/').pop();
    }
    function close() { clearTimeout(timer); if (!card) return; const c = card; card = null; if (reducedMotion()) c.remove(); else { c.classList.add('out'); setTimeout(() => c.remove(), 400); } }
    function attempt(tries) {
      if (done) return; if (isSchool()) { done = true; return; }
      if (busy()) { if (tries < 10) setTimeout(() => attempt(tries + 1), 4000); else done = true; return; }
      show(DISHES[Math.floor(Math.random() * DISHES.length)]);
    }
    if (fires && !firstVisit) setTimeout(() => attempt(0), 3500);
    return { onSchool: (on) => { if (on) close(); }, preview: () => show(DISHES[Math.floor(Math.random() * DISHES.length)], true), count: DISHES.length, fired: fires && !firstVisit };
  })();
  Site.dimsum = { preview: dim.preview, dishes: dim.count, firesThisLoad: dim.fired };
  Site.setting({ id: 'dimsum', cat: 'lang', school: 'hide', t: 'Dim sum surprise', d: 'A 1 in 10 chance of a dim sum dish when a page opens.',
    explain: 'Each time a page opens there is a 1 in 10 chance that a small card shows one dim sum dish, with its English and Cantonese names and a photo from the public dim sum photo collection. It never covers the page, never takes focus, waits while a tour, dialog or demo is running, and leaves by itself after a few seconds. This switch is here for honesty: the surprise cannot be turned off.',
    keys: 'dim sum surprise food dish 點心 trolley', control: () => {
      const lv = Site.lever('', true, (v) => { if (v) return; const inp = $('input', lv); setTimeout(() => { inp.checked = true; }, reducedMotion() ? 0 : 450); notify('dimsum.troll', {}, 'info'); });
      return lv;
    } });

  // ---------- Every open tab follows School mode, personal wording and schedules ----------
  addEventListener('storage', (e) => {
    if (e.key === SKEY || e.key === PKEY || e.key === null) applySchool(true);
    if (e.key === VKEY || e.key === null) { vocab.restoreAll(); vocab.load(); vocab.run(); Site.emit('changed'); }
  });
  Site.on('change', (k) => { if (MODES.some((m) => m.key === k)) applyModes(); });
  Site.on('changed', () => applyModes());

  // ---------- Cantonese for the labels this module draws ----------
  Site.strings({
    'Personal wording': '個人用字', 'Choose a JSON file': '揀 JSON 檔案', 'Replace file': '換檔案', 'Clear': '清除', 'File format': '檔案格式',
    'No file loaded. The site shows its normal wording.': '未載入檔案，網站用平時啲字。',
    'Narrator': '旁白', 'Narrator language': '旁白語言', 'English voice': '英文聲', 'Cantonese voice': '廣東話聲', 'Narrator speed': '旁白速度', 'Narrator pitch': '旁白音調',
    'Test the narrator': '試旁白', 'Test': '試', 'Choose automatically': '自動揀', 'English': '英文', 'Cantonese': '廣東話', 'Both': '兩樣都要',
    'Time': '時間', 'Now': '而家', 'On this page': '喺呢頁', 'Since your last change': '上次改動至今', 'Next step': '下一步', 'Your next step': '你嘅下一步',
    'Not now': '遲啲先', 'Show now': '而家顯示', 'Back': '返轉頭', 'Next': '下一個', 'Show everything': '全部顯示',
    'Scheduled settings': '排程設定', 'Settings from a URL': '由網址讀設定', 'Home Assistant and saved logins': 'Home Assistant 同儲存登入',
    'Add rule': '加規則', 'Days': '日子', 'Change': '改', 'From': '由', 'to': '到', 'Every day': '每日', 'Use it': '使用', 'Check now': '而家檢查',
    'Mon': '一', 'Tue': '二', 'Wed': '三', 'Thu': '四', 'Fri': '五', 'Sat': '六', 'Sun': '日',
    'Dim sum surprise': '點心驚喜', 'Name shown everywhere': '到處顯示嘅名', 'Save name': '儲存名稱', 'Desktop app only': '只限桌面版',
    'No rule is active right now. Your own settings are in effect.': '而家冇規則生效，用緊你自己嘅設定。',
  });

  applySchool();
  applyModes();
  Site.on('school', () => { oneThing.sync(); momentum.draw(); });
})();
