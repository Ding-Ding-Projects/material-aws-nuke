/* Material aws-nuke website: navigation and controls.
   - All pages: a More key at the end of the top bar opens a control-room menu of every page, grouped, with
     search and the regex builder, full keyboard use and a lamp on the page you are on. A "where am I" strip
     above each page and previous and next keys below it.
   - Rich controls: Site.knob(), Site.stepper() and Site.segmented(). Number boxes gain a dial and step keys,
     the demo dials turn by hand, settings sliders gain step keys and short lists become segmented keys.
   - Guided forms: window.SiteForms. Step lamps, a message under the exact field that says how to fix it,
     a review before sending, a clear key in every text box. Typed input is never wiped.
   - Presets for empty editors: a Presets key beside every editor that starts blank. Inserting is always a
     press of its own, with Undo preset, and it is written to the local history.
   - Quick add: a "+ Quick add" key beside settings pointers for lists you add to (scheduled rules,
     authenticator entries, element locks, notes, saved API requests), writing the same stored value.
   Everything stays in this browser. No libraries, nothing sent anywhere. */
(() => {
  'use strict';
  const Site = window.Site;
  if (!Site) return;
  const { h, ic, $, $$, S } = Site;
  const root = document.documentElement;
  const page = Site.page || document.body.dataset.page || '';
  const M = (id, en, yue) => Site.message(id, { en, yue });
  const T = (s) => Site.t(s);
  const say = (id, vars) => Site.say(id, vars || {});
  const notify = (id, vars, icon) => Site.notify(id, vars || {}, icon);
  const still = () => root.classList.contains('still') || matchMedia('(prefers-reduced-motion: reduce)').matches;
  const phone = matchMedia('(max-width: 760px)');
  const rec = (label) => { try { if (window.SiteRecords && window.SiteRecords.record) window.SiteRecords.record({ kind: 'data', label }); } catch { /* history is optional */ } };
  const clip = (s, n = 40) => { const t = String(s || '').replace(/\s+/g, ' ').trim(); return t.length > n ? `${t.slice(0, n - 1)}…` : t; };
  const uid = () => Math.random().toString(36).slice(2, 10);

  // ---------- Defaults (declared before anything reads them) ----------
  const DEF = { ctlCrumbs: true, ctlPrevNext: true, ctlClear: true, ctlKnobs: true, ctlSegs: true, ctlPresets: true, ctlQuick: true, ctlGuides: true };
  for (const [k, v] of Object.entries(DEF)) { Site.DEFAULTS[k] = v; if (!(k in S)) S[k] = v; }

  // ---------- Cantonese labels for everything this module draws ----------
  Site.strings({
    More: '更多', 'All pages': '所有頁面', 'Search every page': '搜尋所有頁面', 'Search pages': '搜尋頁面', 'Use it': '使用', Learn: '學習', Project: '項目',
    'You are here': '你喺呢度', 'Also in the top bar': '頂部都有', 'Where you are': '你而家喺邊', Previous: '上一頁', Next: '下一頁', 'Previous and next page': '上一頁同下一頁',
    Home: '主頁', 'Live demo': '即場示範', Download: '下載', Toolbox: '工具箱', Support: '支援', Features: '功能', 'Resource types': '資源類型', Safety: '安全', Docs: '文件',
    Guides: '指南', 'Print edition': '列印版', 'Feature list': '功能清單', Changelog: '更新紀錄', Status: '狀態', Gallery: '圖庫', 'Free forever': '永久免費', 'Page not found': '搵唔到頁面',
    'The control room and the big red button.': '控制室同埋個大紅掣。',
    'A dry run on a fake account, right in this page.': '喺呢頁用假帳戶試行一次。',
    'Desktop builds, the server image and checksums.': '桌面版、伺服器映像同校驗碼。',
    'Converters, Base64, API requests, server setup and notes.': '轉換器、Base64、API 請求、伺服器設定同筆記。',
    'Write a ticket, the authenticator and help with forgotten locks.': '寫支援單、驗證器，同埋唔記得鎖嘅幫手。',
    'Everything the app does, and what is ready.': 'App 做到嘅所有嘢，同邊啲已經完成。',
    'Every AWS resource type aws-nuke can remove, searchable.': 'aws-nuke 可以刪除嘅每種 AWS 資源類型，可以搜尋。',
    'Every guard between you and a real deletion.': '你同真刪除之間嘅每一道防線。',
    'The manual, setup commands and the one-command setup.': '使用手冊、設定指令同一句指令設定。',
    'A short article for each feature.': '每個功能一篇短文。',
    'The whole website as one printable page or PDF.': '成個網站變做一頁可列印嘅版本或 PDF。',
    'Every promised feature and where it stands.': '每個承諾嘅功能同佢嘅進度。',
    'Every change, live from GitHub.': '每次改動，直接由 GitHub 讀取。',
    'Builds, checks and releases right now.': '而家嘅建置、檢查同發佈。',
    'Screenshots of the real app and website.': '真 App 同網站嘅截圖。',
    'What it costs (nothing) and what this site stores.': '要幾多錢（免費）同呢個網站儲存咗啲乜。',
    'Page {n} of {total}': '第 {n} 頁，共 {total} 頁', 'No page matches. Try fewer letters, or turn off the regex key.': '冇頁面符合，試吓少打幾個字，或者關咗正則掣。',
    Presets: '預設', 'Undo preset': '復原預設', Insert: '插入', 'Close presets': '關閉預設', 'Search presets': '搜尋預設',
    'Quick add': '快速新增', Save: '儲存', Cancel: '取消', Done: '完成', Lock: '上鎖', Locked: '已上鎖', 'Open in Settings': '喺設定打開', 'Open the Toolbox': '打開工具箱',
    'Paste a link': '貼上連結', 'Type the secret': '輸入密鑰', Issuer: '發行者', Account: '帳戶', Secret: '密鑰', Group: '群組', 'otpauth link': 'otpauth 連結',
    'Note title': '筆記標題', 'Note text': '筆記內容', 'Collection name': '集合名稱', 'Request name': '請求名稱', Method: '方法', Address: '地址',
    'Looks right': '冇問題', 'Back to editing': '返去修改', 'Check before you send': '送出之前檢查吓', 'Guided help': '引導說明', 'Try it here': '喺度試吓', Reset: '重設',
    'Worked example': '示範例子', 'Clear this box': '清除呢格', Lower: '減', Raise: '加',
    'All pages menu': '所有頁面選單', 'Where am I strip': '「我喺邊」橫條', 'Previous and next page keys': '上一頁同下一頁掣', 'Clear key in text boxes': '文字格清除掣',
    'Dials beside number boxes': '數字格旁邊嘅旋鈕', 'Segmented keys for short lists': '短清單用分段掣', 'Presets for empty editors': '空白編輯器嘅預設',
    'Quick add keys': '快速新增掣', 'Guided form help': '表格引導', 'Open it': '打開', 'Controls on this page': '呢頁嘅控制',
  });

  // ---------- Messages: five funny levels in English and Cantonese, the facts identical at every level ----------
  M('ctl.on', ['{name} on.', '{name} switched on.', '{name} on. Fresh hardware installed.', '{name} on. The crew bolted it to the panel.', '{name} ON! Brand-new hardware, still smells of solder.'],
    ['已開{name}。', '已開啟{name}。', '{name}開咗，新硬件裝好。', '{name}開咗，師傅已經鎖實落控制台。', '{name}開晒！新硬件仲有陣焊錫味。']);
  M('ctl.off', ['{name} off.', '{name} switched off.', '{name} off. Unbolted and put away.', '{name} off. The crew wheeled it back to storage.', '{name} OFF! Back in the cupboard with the spare fuses.'],
    ['已關{name}。', '已關閉{name}。', '{name}關咗，拆咗收好。', '{name}關咗，師傅推返入貨倉。', '{name}關晒！同後備保險絲一齊入櫃。']);
  M('ctl.nav.edge', ['This is the {which} page. There is no page {dir} it.', 'This is the {which} page, so there is no page {dir} it.', 'This is the {which} page. Nothing {dir} it.', 'This is the {which} page. {dir} it is just the void.', 'End of the line! This is the {which} page, nothing {dir} it.'],
    ['呢個係{which}一頁，{dir}冇其他頁。', '呢個係{which}一頁，所以{dir}冇頁喇。', '呢個係{which}一頁，{dir}乜都冇。', '呢個係{which}一頁，{dir}係一片虛空。', '到尾站喇！呢個係{which}一頁，{dir}乜都冇。']);
  M('ctl.px.in', ['Preset inserted: {name}. Undo preset or Ctrl Z takes it out.', 'Preset inserted: {name}. Undo preset or Ctrl Z takes it out again.', 'Preset {name} is in. Undo preset or Ctrl Z takes it out.', 'Preset {name} landed. Changed your mind? Undo preset or Ctrl Z.', 'Preset {name} DEPLOYED! Undo preset or Ctrl Z if it was a mistake.'],
    ['已插入預設：{name}。撳復原預設或者 Ctrl Z 可以拎走。', '已插入預設：{name}。撳復原預設或者 Ctrl Z 可以再拎走。', '預設{name}放咗入去，復原預設或者 Ctrl Z 可以拎走。', '預設{name}降落咗，改變主意就撳復原預設或者 Ctrl Z。', '預設{name}部署完成！撳錯就用復原預設或者 Ctrl Z。']);
  M('ctl.px.undo', ['Preset removed: {name}. The editor is empty again.', 'Preset removed: {name}. The editor is empty again.', 'Preset {name} taken out. Blank again.', 'Preset {name} taken back. Clean slate.', 'Preset {name} UNDONE! Blank page, fresh start.'],
    ['已移除預設：{name}，編輯器又係空白。', '已移除預設：{name}，編輯器又係空白。', '預設{name}拎走咗，又係空白。', '預設{name}收返，乾乾淨淨。', '預設{name}復原晒！空白一頁，重新開始。']);
  M('ctl.px.full', ['Presets fill an empty editor. Clear it first, or keep your text.', 'Presets only fill an empty editor. Clear it first with its clear key, or keep your text.', 'Presets need an empty editor. Clear it first, or keep what you wrote.', 'Presets only go into an empty editor. Your words stay safe; clear them first if you really want a preset.', 'No room! Presets only fill an EMPTY editor. Clear it first, or keep your masterpiece.'],
    ['預設只會填入空白編輯器。請先清除，或者保留你嘅文字。', '預設只會填入空白嘅編輯器，請先用清除掣清除，或者保留你嘅文字。', '預設要空白編輯器先用得，請先清除，或者保留你寫咗嘅嘢。', '預設只會入空白編輯器，你啲字好安全，真係想用預設就先清除。', '冇位喇！預設只會填入空白編輯器，請先清除，或者保留你嘅傑作。']);
  M('ctl.px.edited', ['You changed the text since the preset went in. Use Ctrl Z to step back through your edits.', 'You changed the text after inserting the preset, so Undo preset would lose your edits. Use Ctrl Z to step back instead.', 'You have edited it since. Ctrl Z steps back through your edits without losing anything.', 'You edited it after the preset landed. Undo preset stays out of the way; Ctrl Z steps back safely.', 'Your edits are precious! Undo preset will not wipe them. Ctrl Z steps back one edit at a time.'],
    ['插入預設之後你改過文字，請用 Ctrl Z 逐步復原。', '插入預設之後你改過文字，復原預設會冇咗你嘅修改，請改用 Ctrl Z 逐步復原。', '你之後改過，Ctrl Z 可以逐步復原，乜都唔會唔見。', '預設入咗之後你改過，復原預設唔會亂嚟，Ctrl Z 可以安全咁逐步復原。', '你嘅修改好珍貴！復原預設唔會洗走佢，Ctrl Z 一步一步咁復原。']);
  M('ctl.form.fix', ['{field}: {how}', '{field}: {how}', 'Check {field}: {how}', 'One thing to fix in {field}: {how}', 'Hold on! {field}: {how}'],
    ['{field}：{how}', '{field}：{how}', '檢查吓{field}：{how}', '{field}有一樣要改：{how}', '等陣先！{field}：{how}']);
  M('ctl.qa.saved', ['Added: {what}.', 'Added: {what}. Settings shows it too.', 'Added {what}. It is in Settings as well.', '{what} added. Settings already knows about it.', '{what} ADDED! Settings got the memo instantly.'],
    ['已新增：{what}。', '已新增：{what}，設定入面都見到。', '加咗{what}，設定入面都有。', '加咗{what}，設定已經知道。', '{what}加晒！設定即刻收到通知。']);
  M('ctl.qa.api.here', ['The Toolbox is open here, so add the request in its Collections tab. The name box has focus.', 'The Toolbox is open on this page, so add the request in its Collections tab. The name box has focus.', 'You are on the Toolbox already: Collections tab, name box ready.', 'Toolbox is right here. Collections tab open, cursor waiting in the name box.', 'You are IN the Toolbox! Collections tab open, name box blinking at you.'],
    ['工具箱就喺呢頁，請喺集合分頁新增請求，名稱格已經準備好。', '工具箱就喺呢頁，請喺集合分頁新增請求，名稱格已經有焦點。', '你已經喺工具箱：集合分頁，名稱格準備好。', '工具箱就喺度，集合分頁開咗，游標喺名稱格等緊。', '你已經喺工具箱入面！集合分頁開咗，名稱格向你眨眼。']);
  M('ctl.qa.nolocks', ['Nothing on this page can take a lock yet.', 'Nothing on this page can take a lock yet. Try a page with panels, such as Features.', 'No panels to lock here. Features has plenty.', 'No lockable panels on this page. Features is full of them.', 'Nothing to lock here! Head to Features, it is panel city.'],
    ['呢頁暫時冇嘢可以上鎖。', '呢頁暫時冇嘢可以上鎖，試吓有面板嘅頁，例如功能頁。', '呢度冇面板可以鎖，功能頁有好多。', '呢頁冇可以鎖嘅面板，功能頁成版都係。', '呢度冇嘢鎖！去功能頁啦，嗰度係面板城。']);
  M('ctl.knob.off', ['{field} cannot change right now: it is switched off.', '{field} cannot change right now because it is switched off.', '{field} is switched off, so the dial stays put.', '{field} is switched off. The dial is not budging.', '{field} is OFF! The dial is glued in place.'],
    ['{field}而家改唔到：佢關咗。', '{field}而家改唔到，因為佢關咗。', '{field}關咗，旋鈕郁唔到。', '{field}關咗，旋鈕紋風不動。', '{field}關晒！旋鈕好似黐咗膠水。']);
  // Inline field messages (shown under the exact field, re-worded when the language or funny level changes)
  M('ctl.f.required', ['Fill this in. {hint}', 'This one is needed. {hint}', 'This box is empty. {hint}', 'This box is feeling lonely. {hint}', 'Empty box alert! {hint}'],
    ['請填呢格。{hint}', '呢格要填。{hint}', '呢格係空嘅。{hint}', '呢格好孤單。{hint}', '空格警報！{hint}']);
  M('ctl.f.range', ['Use a whole number from {min} to {max}.', 'Use a number from {min} to {max}. Step {step}.', 'Keep it between {min} and {max}, in steps of {step}.', 'Only {min} to {max} fit here, in steps of {step}.', 'Out of range! Pick {min} to {max}, steps of {step}.'],
    ['請用 {min} 至 {max} 嘅整數。', '請用 {min} 至 {max} 嘅數字，每步 {step}。', '保持喺 {min} 至 {max} 之間，每步 {step}。', '呢度只啱 {min} 至 {max}，每步 {step}。', '超出範圍！揀 {min} 至 {max}，每步 {step}。']);
  M('ctl.f.long', ['Use at most {max} characters. You have {n}.', 'Use at most {max} characters. You have {n}.', 'Too long: {n} of {max} characters. Shorten it.', 'That is {n} characters; only {max} fit. Trim it a little.', 'Too wordy! {n} characters, only {max} fit.'],
    ['最多用 {max} 個字元，你用咗 {n} 個。', '最多用 {max} 個字元，你用咗 {n} 個。', '太長：{n}／{max} 個字元，請縮短。', '你用咗 {n} 個字元，只容得 {max} 個，剪短少少。', '太長氣喇！{n} 個字元，只容得 {max} 個。']);
  M('ctl.f.short', ['Use at least {min} characters. You have {n}.', 'Use at least {min} characters. You have {n}.', 'A bit short: {n} of at least {min} characters.', 'Only {n} characters. Give it at least {min}.', 'Too short! {n} characters, need {min}.'],
    ['最少用 {min} 個字元，你用咗 {n} 個。', '最少用 {min} 個字元，你用咗 {n} 個。', '短咗少少：{n} 個，最少要 {min} 個。', '得 {n} 個字元，最少要 {min} 個。', '太短喇！{n} 個字元，要 {min} 個。']);
  M('ctl.f.format', ['This does not match the expected form. {hint}', 'This does not match the expected form. {hint}', 'Not quite the right shape. {hint}', 'The shape is off. {hint}', 'Wrong shape! {hint}'],
    ['格式唔啱。{hint}', '格式唔符合。{hint}', '形狀唔係幾啱。{hint}', '形狀有啲唔對。{hint}', '形狀錯咗！{hint}']);
  M('ctl.f.title', ['Write one line of at least 8 characters that says what is wrong.', 'Write one line of at least 8 characters that says what is wrong, for example: Dry run shows no resources in eu-west-2.', 'Give it a title of 8 characters or more, such as: Dry run shows no resources in eu-west-2.', 'A title of 8 characters or more helps a stranger understand it, such as: Dry run shows no resources in eu-west-2.', 'Title time! 8 characters or more, like: Dry run shows no resources in eu-west-2.'],
    ['寫一行最少 8 個字元，講清楚邊度有問題。', '寫一行最少 8 個字元，講清楚邊度有問題，例如：Dry run shows no resources in eu-west-2。', '標題要 8 個字元或以上，例如：Dry run shows no resources in eu-west-2。', '8 個字元或以上嘅標題幫陌生人明白，例如：Dry run shows no resources in eu-west-2。', '標題時間！8 個字元或以上，例如：Dry run shows no resources in eu-west-2。']);
  M('ctl.f.actual', ['For a bug, say what really happened. Copy any error text exactly.', 'For a bug report, say what really happened. Copy any error text exactly.', 'Bugs need the what-happened part. Copy error text exactly.', 'A bug report without what happened is a mystery novel. Copy the error text exactly.', 'What HAPPENED? Bugs need it. Copy the error text word for word.'],
    ['報告錯誤要講發生咗乜，錯誤文字照抄。', '錯誤報告要講清楚實際發生咗乜，錯誤文字照抄。', '錯誤報告要有「發生咗乜」，錯誤文字照抄。', '冇講發生咗乜嘅錯誤報告好似推理小說，錯誤文字照抄。', '發生咗乜？錯誤報告一定要有，錯誤文字逐隻字抄。']);
  M('ctl.f.secret', ['Remove the {what} before sending. GitHub issues are public.', 'Remove the {what} before sending: GitHub issues are public.', 'That looks like {what}. Take it out: GitHub issues are public.', 'Spotted {what}. Delete it first, because GitHub issues are public.', 'SECRET SPOTTED: {what}! Delete it, GitHub issues are public.'],
    ['送出之前請刪除{what}，GitHub issue 係公開嘅。', '送出之前請刪除{what}：GitHub issue 係公開嘅。', '睇落似{what}，請拎走：GitHub issue 係公開嘅。', '見到{what}，請先刪除，因為 GitHub issue 係公開嘅。', '發現機密：{what}！請刪除，GitHub issue 係公開嘅。']);
  M('ctl.f.version', ['Use a version number such as 1.4.0, or leave it empty.', 'Use a version number such as 1.4.0, or leave it empty for the website.', 'A version looks like 1.4.0. Or leave it empty.', 'Versions look like 1.4.0. Empty is fine too.', 'Version-shaped please! Like 1.4.0, or nothing.'],
    ['請用版本號例如 1.4.0，或者留空。', '請用版本號例如 1.4.0，網站嘅話留空。', '版本號似 1.4.0，或者留空。', '版本號長得似 1.4.0，留空都得。', '要版本號形狀！例如 1.4.0，或者乜都唔填。']);
  M('ctl.f.otp', ['Paste the whole link. It starts with otpauth://totp/ and has secret= in it.', 'Paste the whole link: it starts with otpauth://totp/ and contains secret=.', 'That is not a full otpauth link. It starts with otpauth://totp/ and has secret=.', 'Half a link! The whole thing starts with otpauth://totp/ and carries secret=.', 'Link incomplete! It must start otpauth://totp/ and carry secret=.'],
    ['請貼上完整連結，佢以 otpauth://totp/ 開頭，入面有 secret=。', '請貼上完整連結：以 otpauth://totp/ 開頭，包含 secret=。', '呢個唔係完整嘅 otpauth 連結，佢以 otpauth://totp/ 開頭，有 secret=。', '得半條連結！完整嘅以 otpauth://totp/ 開頭，有 secret=。', '連結唔完整！一定要以 otpauth://totp/ 開頭，有 secret=。']);
  M('ctl.f.b32', ['Use letters A to Z and digits 2 to 7 only. Spaces and dashes are fine.', 'Use letters A to Z and digits 2 to 7 only; spaces and dashes are ignored. It is usually 16 or 32 characters.', 'Only A to Z and 2 to 7 belong in a secret. Usually 16 or 32 of them.', 'Secrets speak only A to Z and 2 to 7, usually 16 or 32 characters long.', 'A to Z and 2 to 7 ONLY! Usually 16 or 32 of them.'],
    ['只可以用 A 至 Z 同 2 至 7，空格同破折號冇問題。', '只可以用 A 至 Z 同 2 至 7，空格同破折號會略過，通常係 16 或 32 個字元。', '密鑰只會有 A 至 Z 同 2 至 7，通常 16 或 32 個。', '密鑰只識講 A 至 Z 同 2 至 7，通常 16 或 32 個字元長。', '只准 A 至 Z 同 2 至 7！通常 16 或 32 個。']);
  M('ctl.f.group', ['Give the group a name of 1 to 30 characters, for example General.', 'Give the group a name of 1 to 30 characters, for example General or Work.', 'The group needs a name, 1 to 30 characters, like General.', 'Name the group, 1 to 30 characters. General works.', 'Name that group! 1 to 30 characters, General is a classic.'],
    ['請幫群組改名，1 至 30 個字元，例如 General。', '請幫群組改名，1 至 30 個字元，例如 General 或 Work。', '群組要有名，1 至 30 個字元，例如 General。', '幫群組改個名，1 至 30 個字元，General 都得。', '幫群組改名！1 至 30 個字元，General 係經典。']);
  M('ctl.f.url', ['Type the full address, starting with https:// or http://.', 'Type the full address, starting with https:// or http://. {{variables}} are fine.', 'Addresses start with https:// or http://. {{variables}} are fine.', 'This address needs its https:// or http:// at the front. {{variables}} are welcome.', 'Missing https://! Full address please. {{variables}} allowed.'],
    ['請輸入完整地址，以 https:// 或 http:// 開頭。', '請輸入完整地址，以 https:// 或 http:// 開頭，{{variables}} 冇問題。', '地址以 https:// 或 http:// 開頭，{{variables}} 冇問題。', '呢個地址前面要有 https:// 或 http://，{{variables}} 歡迎。', '漏咗 https://！請輸入完整地址，{{variables}} 可以用。']);
  M('ctl.f.note', ['Write a title or some text first.', 'Write a title or some text first. Empty notes are not saved.', 'A note needs a title or some text.', 'An empty note is just paper. Add a title or some text.', 'Blank note! Give it a title or some words first.'],
    ['請先寫標題或者內容。', '請先寫標題或者內容，空白筆記唔會儲存。', '筆記要有標題或者內容。', '空白筆記只係一張紙，加個標題或者內容。', '空白筆記！先寫個標題或者幾隻字。']);
  M('ctl.f.port', ['Use a whole number from 1 to 65535. 8740 is the default.', 'Use a whole number from 1 to 65535. 8740 is the default.', 'Ports run from 1 to 65535. 8740 is the default.', 'Ports live between 1 and 65535. 8740 is the usual one.', 'Port out of range! 1 to 65535, and 8740 is the classic.'],
    ['請用 1 至 65535 嘅整數，預設係 8740。', '請用 1 至 65535 嘅整數，預設係 8740。', '連接埠由 1 至 65535，預設係 8740。', '連接埠住喺 1 至 65535 之間，平時用 8740。', '連接埠超出範圍！1 至 65535，8740 係經典。']);
  M('ctl.f.volume', ['Use 2 to 64 letters, digits, dots, dashes and underscores, starting with a letter or digit.', 'Use 2 to 64 letters, digits, dots, dashes and underscores, starting with a letter or digit.', 'A volume name is 2 to 64 letters, digits, dots, dashes or underscores.', 'Volume names like letters, digits, dots, dashes and underscores, 2 to 64 of them.', 'Volume names: 2 to 64 letters, digits, dots, dashes, underscores. No spaces!'],
    ['請用 2 至 64 個字母、數字、點、破折號同底線，以字母或數字開頭。', '請用 2 至 64 個字母、數字、點、破折號同底線，以字母或數字開頭。', '儲存卷名稱係 2 至 64 個字母、數字、點、破折號或底線。', '儲存卷名稱鍾意字母、數字、點、破折號同底線，2 至 64 個。', '儲存卷名稱：2 至 64 個字母、數字、點、破折號、底線，唔准有空格！']);
  M('ctl.f.ver2', ['Type latest, or a version number such as 1.2.0.', 'Type latest, or a version number such as 1.2.0.', 'latest, or a number like 1.2.0.', 'Either latest or a number like 1.2.0.', 'latest or 1.2.0 style, nothing else!'],
    ['請輸入 latest，或者版本號例如 1.2.0。', '請輸入 latest，或者版本號例如 1.2.0。', 'latest，或者似 1.2.0 嘅數字。', '一係 latest，一係似 1.2.0 嘅數字。', '只可以 latest 或者 1.2.0 咁樣！']);
  M('ctl.f.disk', ['Type a whole disk, such as /dev/sdb or /dev/disk4, not a partition.', 'Type the whole disk, such as /dev/sdb or /dev/disk4, not a partition.', 'A whole disk please, like /dev/sdb or /dev/disk4. No partition numbers.', 'Whole disks only, like /dev/sdb or /dev/disk4. Partitions stay out.', 'WHOLE disk! /dev/sdb or /dev/disk4 style, no partitions.'],
    ['請輸入成隻磁碟，例如 /dev/sdb 或 /dev/disk4，唔係分割區。', '請輸入成隻磁碟，例如 /dev/sdb 或 /dev/disk4，唔好輸入分割區。', '要成隻磁碟，例如 /dev/sdb 或 /dev/disk4，唔要分割區編號。', '只接受成隻磁碟，例如 /dev/sdb 或 /dev/disk4，分割區唔得。', '成隻磁碟！/dev/sdb 或 /dev/disk4 咁樣，唔要分割區。']);

  // ---------- Small helpers ----------
  function info(label, ...body) {
    const box = h('div.explain.ctl-explain', { hidden: true }, ...body);
    const key = h('button.infokey.ctl-info', { type: 'button', 'aria-label': `What ${label} does`, title: `What ${label} does`, 'aria-expanded': 'false',
      onclick: (e) => { e.preventDefault(); e.stopPropagation(); box.hidden = !box.hidden; key.setAttribute('aria-expanded', String(!box.hidden)); } }, ic('info', 14));
    return [key, box];
  }
  const keybtn = (label, icon, onclick, cls = '.tonal.small', attrs = {}) => h(`button.btn${cls}`, Object.assign({ type: 'button', onclick }, attrs), icon ? ic(icon, 16) : null, label);
  function protoDesc(el, prop) { let p = Object.getPrototypeOf(el); while (p) { const d = Object.getOwnPropertyDescriptor(p, prop); if (d) return d; p = Object.getPrototypeOf(p); } return null; }
  function nativeSet(el, v) { const d = protoDesc(el, 'value'); if (d && d.set) d.set.call(el, v); else el.value = v; }
  const fire = (el, ...types) => types.forEach((t) => el.dispatchEvent(new Event(t, { bubbles: true })));
  // watch(el, fn): fn runs whenever the value changes, by typing or by code setting .value. Undone with the returned function.
  const watchers = new WeakMap();
  function watch(el, fn) {
    let set = watchers.get(el);
    if (!set) {
      set = new Set(); watchers.set(el, set);
      const run = () => set.forEach((f) => { try { f(); } catch (e) { console.error(e); } });
      for (const prop of el.tagName === 'SELECT' ? ['value', 'selectedIndex'] : ['value']) {
        const d = protoDesc(el, prop); if (!d || !d.set) continue;
        try { Object.defineProperty(el, prop, { configurable: true, enumerable: d.enumerable, get() { return d.get.call(this); }, set(v) { d.set.call(this, v); run(); } }); } catch { /* frozen */ }
      }
      el.addEventListener('input', run); el.addEventListener('change', run);
    }
    set.add(fn);
    return () => set.delete(fn);
  }
  // The visible name of a field: aria-label, its label's own words, or the placeholder.
  function nameOf(el) {
    const own = el.getAttribute('data-en-aria-label') || el.getAttribute('aria-label');
    if (own) return own.trim();
    const lab = (el.id && $(`label[for="${CSS.escape(el.id)}"]`)) || el.closest('label');
    if (lab) {
      const span = $('span:not(.bi):not(.track):not(.knob)', lab);
      const t = (span && span.firstChild && span.firstChild.nodeType === 3 ? span.firstChild.nodeValue : '') || Array.from(lab.childNodes).filter((n) => n.nodeType === 3).map((n) => n.nodeValue).join(' ');
      if (t.trim()) return clip(t, 40);
    }
    const by = el.getAttribute('aria-labelledby'); if (by) { const t = by.split(/\s+/).map((id) => document.getElementById(id)?.textContent || '').join(' '); if (t.trim()) return clip(t, 40); }
    return clip(el.getAttribute('placeholder') || el.getAttribute('title') || 'this box', 40);
  }
  const isEditable = (el) => !el.disabled && !el.readOnly && el.getAttribute('aria-disabled') !== 'true' && (el.isContentEditable || el.tagName !== 'DIV');
  const textOf = (el) => (el.isContentEditable || el.getAttribute('contenteditable') != null ? (el.innerText || el.textContent || '') : (el.value || ''));
  // A small registry of everything this module added, so switching a setting off takes it away again.
  const added = { clear: new Set(), knob: new Set(), seg: new Set(), slider: new Set(), dial: new Set(), preset: new Set(), quick: new Set(), guide: new Set() };
  const teardown = (kind) => { added[kind].forEach((f) => { try { f(); } catch { /* gone */ } }); added[kind].clear(); };

  // =====================================================================================
  // 1. All pages: the More key, the where-am-I strip and previous and next keys
  // =====================================================================================
  const GROUPS = [['use', 'Use it', 'bolt'], ['learn', 'Learn', 'book'], ['project', 'Project', 'history']];
  const PAGES = [
    { id: 'home', u: 'index.html', t: 'Home', g: 'use', icon: 'target', d: 'The control room and the big red button.' },
    { id: 'features', u: 'features.html', t: 'Features', g: 'learn', icon: 'bolt', d: 'Everything the app does, and what is ready.' },
    { id: 'demo', u: 'demo.html', t: 'Live demo', g: 'use', icon: 'warning', d: 'A dry run on a fake account, right in this page.' },
    { id: 'types', u: 'types.html', t: 'Resource types', g: 'learn', icon: 'list', d: 'Every AWS resource type aws-nuke can remove, searchable.' },
    { id: 'download', u: 'download.html', t: 'Download', g: 'use', icon: 'box', d: 'Desktop builds, the server image and checksums.' },
    { id: 'safety', u: 'safety.html', t: 'Safety', g: 'learn', icon: 'shield', d: 'Every guard between you and a real deletion.' },
    { id: 'docs', u: 'docs.html', t: 'Docs', g: 'learn', icon: 'book', d: 'The manual, setup commands and the one-command setup.' },
    { id: 'toolbox', u: 'toolbox.html', t: 'Toolbox', g: 'use', icon: 'gear', d: 'Converters, Base64, API requests, server setup and notes.' },
    { id: 'articles', u: 'articles.html', t: 'Guides', g: 'learn', icon: 'page', d: 'A short article for each feature.' },
    { id: 'completeness', u: 'completeness.html', t: 'Feature list', g: 'project', icon: 'check', d: 'Every promised feature and where it stands.' },
    { id: 'gallery', u: 'gallery.html', t: 'Gallery', g: 'project', icon: 'eye', d: 'Screenshots of the real app and website.' },
    { id: 'status', u: 'status.html', t: 'Status', g: 'project', icon: 'target', d: 'Builds, checks and releases right now.' },
    { id: 'changelog', u: 'changelog.html', t: 'Changelog', g: 'project', icon: 'history', d: 'Every change, live from GitHub.' },
    { id: 'support', u: 'support.html', t: 'Support', g: 'use', icon: 'help', d: 'Write a ticket, the authenticator and help with forgotten locks.' },
    { id: 'pricing', u: 'pricing.html', t: 'Free forever', g: 'project', icon: 'shield', d: 'What it costs (nothing) and what this site stores.' },
    { id: 'print', u: 'print.html', t: 'Print edition', g: 'learn', icon: 'print', d: 'The whole website as one printable page or PDF.' },
  ];
  const here = PAGES.findIndex((p) => p.id === page);
  const cur = here >= 0 ? PAGES[here] : null;
  const topNav = $('.top nav.navs');
  const inTop = new Set(topNav ? $$('a.nav', topNav).map((a) => (a.getAttribute('href') || '').split(/[?#]/)[0]) : []);
  let moreKey = null;

  function openPages(opts = {}) {
    if ($('.ctl-navpanel')) { closePages(); return; }
    Site.closeLayer();
    const opener = opts.opener || document.activeElement;
    const sb = Site.searchBar('Search every page', 'Search pages');
    const groupsBox = h('div.ctl-navgroups');
    const [ik, ib] = info('the All pages menu', 'Every page of this website, grouped by what you would do there. The lamp marks the page you are on. Type to filter, or press the Regex key to build a pattern from blocks. Arrow keys move between pages, Left and Right jump between groups, Enter opens one, Escape closes the menu and puts you back on the More key. Alt M opens this menu from anywhere.');
    const panel = h('div.ctl-navpanel', { role: 'dialog', 'aria-modal': 'true', 'aria-label': T('All pages'), id: 'ctl-navpanel' },
      h('div.ctl-navhead', Site.dialogTitle('🧭', T('All pages')), ik, h('span.grow'), h('span.seg.small.amber.ctl-navcount', { 'aria-hidden': 'true' }, String(PAGES.length).padStart(2, '0')),
        h('button.iconkey.small', { type: 'button', 'aria-label': 'Close the page menu', onclick: () => closePages(true) }, ic('x', 18))),
      ib, sb, groupsBox, h('div.hazard.ctl-navhazard', { 'aria-hidden': 'true' }));
    for (const [gid, gname, gicon] of GROUPS) {
      const items = PAGES.filter((p) => p.g === gid).map((p) => {
        const on = p === cur;
        return h('a.ctl-navitem', { href: p.u, 'data-search': `${p.t} ${T(p.t)} ${p.d} ${gname}`, 'data-page': p.id, 'aria-current': on ? 'page' : null },
          h(`span.lamp${on ? '.on.amber' : ''}`, { 'aria-hidden': 'true' }), h('span.ctl-navic', ic(p.icon, 18)),
          h('span.ctl-navtx', h('b', p.t), h('small', p.d), inTop.has(p.u) ? h('small.ctl-navtop', 'Also in the top bar') : null),
          on ? h('span.tag.ok.ctl-navhere', 'You are here') : null);
      });
      groupsBox.append(h('section.ctl-navgroup', { 'data-g': gid, 'aria-label': T(gname) }, h('div.eyebrow.ctl-navgname', ic(gicon, 14), gname), ...items));
    }
    const empty = h('p.small.muted.ctl-navempty', { hidden: true }, 'No page matches. Try fewer letters, or turn off the regex key.');
    groupsBox.append(empty);
    const scrim = h('div.scrim.ctl-navscrim', { onclick: (e) => { if (e.target === scrim) closePages(true); } }, panel);
    document.body.append(scrim);
    panel._opener = opener;
    const api = Site.wireSearch(sb, { items: () => $$('.ctl-navitem', panel), text: (el) => el.dataset.search, sample: () => PAGES.map((p) => p.t),
      onchange: (m) => { let n = 0; $$('.ctl-navgroup', panel).forEach((g) => { let any = false; $$('.ctl-navitem', g).forEach((a) => { const ok = m(a.dataset.search); a.hidden = !ok; if (ok) { n++; any = true; } }); g.hidden = !any; }); empty.hidden = n > 0; return n; } });
    place(panel);
    if (moreKey) moreKey.setAttribute('aria-expanded', 'true');
    const vis = () => $$('.ctl-navitem', panel).filter((a) => !a.hidden);
    panel.addEventListener('keydown', (e) => {
      if (e.key === 'Escape') { e.preventDefault(); e.stopPropagation(); if (api.input.value && document.activeElement === api.input) api.set(''); else closePages(true); return; }
      if (e.key === 'Tab') { // keep focus inside the menu
        const f = $$('button,a[href],input,[tabindex="0"]', panel).filter((x) => !x.hidden && x.offsetParent !== null);
        if (!f.length) return; const i = f.indexOf(document.activeElement);
        if (e.shiftKey && i <= 0) { e.preventDefault(); f[f.length - 1].focus(); } else if (!e.shiftKey && i === f.length - 1) { e.preventDefault(); f[0].focus(); }
        return;
      }
      const list = vis(); if (!list.length) return;
      const at = list.indexOf(document.activeElement);
      const go = (i) => { e.preventDefault(); const x = list[(i + list.length) % list.length]; x.focus(); x.scrollIntoView({ block: 'nearest' }); };
      if (e.key === 'ArrowDown') go(at < 0 ? 0 : at + 1);
      else if (e.key === 'ArrowUp') go(at < 0 ? list.length - 1 : at - 1);
      else if (at >= 0 && (e.key === 'Home' || e.key === 'End')) go(e.key === 'Home' ? 0 : list.length - 1);
      else if (at >= 0 && (e.key === 'ArrowRight' || e.key === 'ArrowLeft')) {
        const gs = $$('.ctl-navgroup', panel).filter((g) => !g.hidden); const g = list[at].closest('.ctl-navgroup'); const gi = gs.indexOf(g);
        const ng = gs[(gi + (e.key === 'ArrowRight' ? 1 : -1) + gs.length) % gs.length]; const first = $$('.ctl-navitem', ng).find((a) => !a.hidden);
        if (first) { e.preventDefault(); first.focus(); }
      } else if (at >= 0 && e.key.length === 1 && !e.ctrlKey && !e.metaKey && !e.altKey && e.key !== ' ') { api.input.focus(); }
    });
    if (opts.group) { const g = $(`.ctl-navgroup[data-g="${opts.group}"] .ctl-navitem`, panel); if (g) { g.focus(); return; } }
    if (opts.focusCurrent) { const c = $('.ctl-navitem[aria-current="page"]', panel); if (c) { c.focus(); return; } }
    api.input.focus();
  }
  function place(panel) {
    if (phone.matches || !moreKey || !moreKey.offsetParent) { panel.classList.add('sheet'); panel.style.left = ''; panel.style.top = ''; return; }
    panel.classList.remove('sheet');
    const r = moreKey.getBoundingClientRect(); const w = Math.min(860, innerWidth - 24);
    panel.style.width = `${w}px`;
    panel.style.left = `${Math.max(12, Math.min(innerWidth - w - 12, r.right - w))}px`;
    panel.style.top = `${Math.min(r.bottom + 10, innerHeight - 260)}px`;
  }
  function closePages(refocus) {
    const p = $('.ctl-navpanel'); if (!p) return;
    const opener = p._opener; p.closest('.ctl-navscrim')?.remove();
    if (moreKey) moreKey.setAttribute('aria-expanded', 'false');
    if (refocus) (moreKey && moreKey.isConnected ? moreKey : opener)?.focus?.({ preventScroll: true });
  }
  addEventListener('resize', () => { const p = $('.ctl-navpanel'); if (p) place(p); });
  // The core closes every .scrim on Escape; keep the More key's state honest when that happens.
  new MutationObserver(() => { if (moreKey && moreKey.getAttribute('aria-expanded') === 'true' && !$('.ctl-navpanel')) moreKey.setAttribute('aria-expanded', 'false'); }).observe(document.body, { childList: true });

  function buildMoreKey() {
    if (!topNav || $('.ctl-morekey', topNav)) return;
    const inside = cur && !inTop.has(cur.u);
    moreKey = h(`button.nav.ctl-morekey${inside ? '.ctl-here' : ''}`, { type: 'button', 'aria-haspopup': 'dialog', 'aria-expanded': 'false', 'aria-controls': 'ctl-navpanel',
      'aria-label': inside ? `More pages. You are on ${cur.t}` : 'More pages', title: 'Every page of this website (Alt M)', onclick: () => openPages({ opener: moreKey, focusCurrent: inside }) },
    h(`span.lamp${inside ? '.on.amber' : ''}`, { 'aria-hidden': 'true' }), 'More', inside ? h('small.ctl-morehere', cur.t) : null, h('span.ctl-morechev', { 'aria-hidden': 'true' }, '▾'));
    topNav.append(moreKey);
  }
  buildMoreKey();

  // Where am I: a strip above the page, and previous / next keys below it. Outside <main>, so focus modes leave them alone.
  function drawCrumbs() {
    $('.ctl-crumbs')?.remove();
    const main = $('main'); if (!main || !S.ctlCrumbs || page === 'print') return;
    const grp = cur ? GROUPS.find((g) => g[0] === cur.g) : null;
    const [ik, ib] = info('the where-am-I strip', 'Shows where this page sits: the website, the group it belongs to and the page itself, with its place in the reading order. The group key opens the All pages menu at that group. Switch the strip off in Settings, Motion and layout.');
    const ol = h('ol.ctl-crumbol',
      h('li', h('a', { href: 'index.html' }, ic('target', 14), 'Home')),
      grp && page !== 'home' ? h('li', h('button.ctl-crumbkey', { type: 'button', onclick: (e) => openPages({ opener: e.currentTarget, group: grp[0] }) }, grp[1], h('span', { 'aria-hidden': 'true' }, ' ▾'))) : null,
      page !== 'home' ? h('li', h('span', { 'aria-current': 'page' }, h('span.lamp.on.amber', { 'aria-hidden': 'true' }), cur ? cur.t : document.title.split('|')[0].trim() || 'Page not found')) : null);
    const pos = cur ? h('span.seg.small.ctl-crumbpos', { 'aria-label': say('ctl.pos', { n: here + 1, total: PAGES.length }) || `Page ${here + 1} of ${PAGES.length}`, 'data-ghost': '88/88' }, h('span', `${String(here + 1).padStart(2, '0')}/${PAGES.length}`)) : null;
    const strip = h('nav.ctl-crumbs', { 'aria-label': T('Where you are') }, h('div.ctl-crumbin', ol, h('span.grow'), pos, ik), ib);
    main.before(strip);
  }
  M('ctl.pos', ['Page {n} of {total}', 'Page {n} of {total}', 'Page {n} of {total}', 'Page {n} of {total}', 'Page {n} of {total}'], ['第 {n} 頁，共 {total} 頁', '第 {n} 頁，共 {total} 頁', '第 {n} 頁，共 {total} 頁', '第 {n} 頁，共 {total} 頁', '第 {n} 頁，共 {total} 頁']);
  function drawPrevNext() {
    $('.ctl-pn')?.remove();
    const main = $('main'); if (!main || !S.ctlPrevNext || !cur || page === 'print') return;
    const prev = PAGES[here - 1]; const next = PAGES[here + 1];
    const card = (p, dir) => (p ? h(`a.ctl-pnkey.${dir}`, { href: p.u, rel: dir, 'aria-label': `${dir === 'prev' ? 'Previous' : 'Next'} page: ${p.t}`, 'aria-keyshortcuts': dir === 'prev' ? 'Alt+[' : 'Alt+]' },
      h('span.ctl-pnarrow', { 'aria-hidden': 'true' }, dir === 'prev' ? '◀' : '▶'), h('span.ctl-pntx', h('small', dir === 'prev' ? 'Previous' : 'Next'), h('b', p.t), h('span.small.muted', p.d)))
      : h(`span.ctl-pnkey.${dir}.off`, { 'aria-hidden': 'true' }, h('span.ctl-pntx', h('small', dir === 'prev' ? 'Previous' : 'Next'), h('b', '—'))));
    const [ik, ib] = info('the previous and next keys', 'Walks the website in reading order, one page at a time, from Home to the Print edition. Alt [ goes back a page and Alt ] goes forward. The middle key opens the All pages menu. Switch these keys off in Settings, Motion and layout.');
    const nav = h('nav.ctl-pn', { 'aria-label': T('Previous and next page') },
      h('div.ctl-pnin', card(prev, 'prev'), h('div.ctl-pnmid', h('button.btn.tonal.small', { type: 'button', onclick: (e) => openPages({ opener: e.currentTarget, focusCurrent: true }) }, ic('list', 16), 'All pages'), ik), card(next, 'next')), ib);
    main.after(nav);
  }
  drawCrumbs(); drawPrevNext();
  function stepPage(d) {
    if (!cur) { location.href = 'index.html'; return; }
    const p = PAGES[here + d];
    if (!p) { notify('ctl.nav.edge', { which: d < 0 ? (Site.lang() === 'yue' ? '第' : 'first') : (Site.lang() === 'yue' ? '最後' : 'last'), dir: d < 0 ? (Site.lang() === 'yue' ? '之前' : 'before') : (Site.lang() === 'yue' ? '之後' : 'after') }, 'info'); return; }
    location.href = p.u;
  }
  document.addEventListener('keydown', (e) => {
    if (!e.altKey || e.ctrlKey || e.metaKey || e.shiftKey) return;
    if (e.code === 'KeyM' && e.key.toLowerCase() !== 'm') { e.preventDefault(); openPages(); }
    else if (e.code === 'BracketLeft' && e.key !== '[') { e.preventDefault(); stepPage(-1); }
    else if (e.code === 'BracketRight' && e.key !== ']') { e.preventDefault(); stepPage(1); }
  });
  Site.command({ id: 'ctl-pages', g: 'Commands', t: 'All pages', s: 'Every page of this website, grouped', icon: 'list', shortcut: ['Alt', 'M'], keys: 'more menu pages navigation sitemap', run: () => openPages() });
  Site.command({ id: 'ctl-prev', g: 'Commands', t: 'Previous page', s: 'In reading order', icon: 'history', shortcut: ['Alt', '['], keys: 'back previous page', run: () => stepPage(-1) });
  Site.command({ id: 'ctl-next', g: 'Commands', t: 'Next page', s: 'In reading order', icon: 'bolt', shortcut: ['Alt', ']'], keys: 'forward next page', run: () => stepPage(1) });
  for (const p of PAGES) if (!inTop.has(p.u)) Site.command({ id: `ctl-go-${p.id}`, g: 'Pages', t: `Go to ${p.t}`, s: p.d, icon: p.icon, keys: `page open ${p.t}`, run: () => { location.href = p.u; } });

  // =====================================================================================
  // 2. Rich controls: Site.knob, Site.stepper, Site.segmented, and the upgrades that use them
  // =====================================================================================
  const decimals = (step) => { const s = String(step); return s.includes('.') ? s.split('.')[1].length : 0; };
  // knob({ min, max, step, value, label, fmt, oninput(v), onchange(v), disabled: () => bool, size })
  function knob(o) {
    const min = Number.isFinite(o.min) ? o.min : 0; const max = Number.isFinite(o.max) ? o.max : 100;
    const step = o.step > 0 ? o.step : 1; const dec = decimals(step);
    const snap = (x) => { let n = Math.round((x - min) / step) * step + min; n = Math.min(max, Math.max(min, n)); return Number(n.toFixed(dec)); };
    let v = snap(Number.isFinite(o.value) ? o.value : min);
    const el = h('span.ctl-knob', { role: 'slider', tabindex: '0', 'aria-label': o.label || 'Dial', 'aria-valuemin': String(min), 'aria-valuemax': String(max), title: o.title || 'Drag up or right to raise, wheel or arrow keys; Shift for fine steps' },
      h('span.ctl-kring', { 'aria-hidden': 'true' }), h('span.ctl-kcap', { 'aria-hidden': 'true' }, h('span.ctl-kmark')), h('span.ctl-kled', { 'aria-hidden': 'true' }));
    if (o.size) el.style.setProperty('--ks', `${o.size}px`);
    const off = () => (o.disabled ? o.disabled() : false);
    function draw() {
      const f = max > min ? (v - min) / (max - min) : 0;
      el.style.setProperty('--a', `${-135 + 270 * f}deg`); el.style.setProperty('--f', String(f));
      el.setAttribute('aria-valuenow', String(v)); el.setAttribute('aria-valuetext', o.fmt ? o.fmt(v) : String(v));
      el.classList.toggle('off', off()); el.setAttribute('aria-disabled', String(off()));
    }
    function commit(x, final) {
      if (off()) { if (final && o.onrefuse) o.onrefuse(); return; }
      const n = snap(x); const changed = n !== v; v = n; draw();
      if (changed && o.oninput) o.oninput(v);
      if (final && o.onchange) o.onchange(v);
    }
    const big = () => Math.max(step, snap(min + (max - min) / 10) - min);
    let drag = null;
    el.addEventListener('pointerdown', (e) => {
      if (e.button !== 0) return; e.preventDefault(); el.focus({ preventScroll: true });
      if (off()) { if (o.onrefuse) o.onrefuse(); return; }
      drag = { x: e.clientX, y: e.clientY, v, moved: false }; el.setPointerCapture(e.pointerId); el.classList.add('turning');
    });
    el.addEventListener('pointermove', (e) => {
      if (!drag) return;
      const d = (e.clientX - drag.x) - (e.clientY - drag.y);
      const per = e.shiftKey ? step : Math.max(step, (max - min) / 220);
      if (Math.abs(d) > 2) drag.moved = true;
      commit(drag.v + d * per, false);
    });
    const end = () => { if (!drag) return; const was = drag; drag = null; el.classList.remove('turning'); if (was.moved || was.v !== v) commit(v, true); };
    el.addEventListener('pointerup', end); el.addEventListener('pointercancel', end); el.addEventListener('lostpointercapture', end);
    el.addEventListener('wheel', (e) => { if (off()) return; e.preventDefault(); const n = e.deltaY < 0 || e.deltaX > 0 ? 1 : -1; commit(v + n * (e.shiftKey ? big() : step), true); }, { passive: false });
    el.addEventListener('keydown', (e) => {
      const k = e.key; let n = null; const s = e.shiftKey ? step * 10 : step;
      if (k === 'ArrowUp' || k === 'ArrowRight') n = v + s; else if (k === 'ArrowDown' || k === 'ArrowLeft') n = v - s;
      else if (k === 'PageUp') n = v + big(); else if (k === 'PageDown') n = v - big(); else if (k === 'Home') n = min; else if (k === 'End') n = max;
      if (n == null) return; e.preventDefault(); commit(n, true);
    });
    el.set = (x) => { if (Number.isFinite(x)) { v = snap(x); } draw(); };
    el.get = () => v;
    draw();
    return el;
  }
  // stepper(dir, label, run): a keycap that steps once per press and repeats while held.
  function stepper(dir, label, run) {
    let t1 = null; let t2 = null;
    const stop = () => { clearTimeout(t1); clearInterval(t2); t1 = t2 = null; };
    const b = h('button.ctl-step', { type: 'button', tabindex: '-1', 'aria-label': label, title: label },
      h('span', { 'aria-hidden': 'true' }, dir < 0 ? '−' : '+'));
    b.addEventListener('pointerdown', (e) => { if (e.button !== 0) return; e.preventDefault(); run(dir); t1 = setTimeout(() => { t2 = setInterval(() => run(dir), 80); }, 420); });
    ['pointerup', 'pointerleave', 'pointercancel'].forEach((ev) => b.addEventListener(ev, stop));
    b.addEventListener('click', (e) => { if (e.detail === 0) run(dir); }); // keyboard activation
    return b;
  }
  // segmented({ options: [[value, label]], value, label, onchange(v) }) with arrow keys and roving focus.
  function segmented(o) {
    const box = h('div.segs.ctl-segs', { role: 'radiogroup', 'aria-label': o.label || 'Choose one' });
    const keys = o.options.map(([v, l]) => h('button.seg', { type: 'button', role: 'radio', 'data-v': String(v), 'aria-checked': String(String(v) === String(o.value)), tabindex: String(v) === String(o.value) ? '0' : '-1', onclick: () => pick(String(v), true) }, l));
    function pick(v, user) {
      keys.forEach((k) => { const on = k.dataset.v === v; k.setAttribute('aria-checked', String(on)); k.tabIndex = on ? 0 : -1; });
      if (user && o.onchange) o.onchange(v);
    }
    box.addEventListener('keydown', (e) => {
      const i = keys.indexOf(document.activeElement); if (i < 0) return;
      let j = null; if (e.key === 'ArrowRight' || e.key === 'ArrowDown') j = i + 1; else if (e.key === 'ArrowLeft' || e.key === 'ArrowUp') j = i - 1; else if (e.key === 'Home') j = 0; else if (e.key === 'End') j = keys.length - 1;
      if (j == null) return; e.preventDefault(); j = (j + keys.length) % keys.length; keys[j].focus(); pick(keys[j].dataset.v, true);
    });
    if (!keys.some((k) => k.tabIndex === 0) && keys[0]) keys[0].tabIndex = 0;
    box.append(...keys);
    box.set = (v) => pick(String(v), false);
    return box;
  }
  Object.assign(Site, { knob, stepper, segmented });

  const KNOB_EXPLAIN = 'The dial and the box beside it hold the same value: change either one and the other follows. Drag the dial up or to the right to raise it, down or left to lower it, or use the mouse wheel. With the dial focused, the arrow keys step by one step, Page Up and Page Down by a tenth of the range, Home and End jump to the lowest and highest value, and holding Shift makes drags finer and arrow steps ten times bigger. The minus and plus keys step once and repeat while held. Anything the box would refuse, the dial refuses too.';
  function upgradeNumber(inp) {
    if (inp.dataset.ctlKnob || inp.closest('.rxb,.ctl-nok,[data-noknob]')) return;
    const host = inp.parentElement; if (!host || host.querySelector('input[type=range]') || host.parentElement?.querySelector(':scope > input[type=range], :scope > * > input[type=range]')) return; // already has a slider beside it
    inp.dataset.ctlKnob = '1';
    const min = inp.min !== '' ? Number(inp.min) : NaN; const max = inp.max !== '' ? Number(inp.max) : NaN;
    const step = inp.step && inp.step !== 'any' ? Number(inp.step) || 1 : 1;
    const name = nameOf(inp);
    const read = () => { const n = parseFloat(inp.value); return Number.isFinite(n) ? n : (Number.isFinite(min) ? min : 0); };
    const off = () => inp.disabled || inp.readOnly;
    const refuse = () => notify('ctl.knob.off', { field: name }, 'lock');
    const write = (n, final) => { if (off()) { refuse(); return; } nativeSet(inp, String(n)); fire(inp, 'input'); if (final) fire(inp, 'change'); };
    const clampStep = (d) => { let n = read() + d * step; if (Number.isFinite(min)) n = Math.max(min, n); if (Number.isFinite(max)) n = Math.min(max, n); return Number(n.toFixed(decimals(step))); };
    const k = Number.isFinite(min) && Number.isFinite(max) && max > min ? knob({ min, max, step, value: read(), label: `${name} dial`, oninput: (n) => write(n, false), onchange: (n) => write(n, true), disabled: off, onrefuse: refuse }) : null;
    const dn = stepper(-1, `${T('Lower')} ${name}`, (d) => write(clampStep(d), true));
    const up = stepper(1, `${T('Raise')} ${name}`, (d) => write(clampStep(d), true));
    const [ik, ib] = info(`the ${name} dial`, KNOB_EXPLAIN);
    const rig = h('span.ctl-rig', dn, k, up, ik);
    rig.addEventListener('click', (e) => { if (e.target.closest('.ctl-knob')) e.preventDefault(); }); // inside a label, a dial press must not jump to the box
    inp.after(rig); rig.after(ib);
    const sync = () => { if (k) k.set(read()); rig.classList.toggle('off', off()); };
    const unwatch = watch(inp, sync);
    const mo = new MutationObserver(sync); mo.observe(inp, { attributes: true, attributeFilter: ['disabled', 'readonly', 'min', 'max'] });
    sync();
    added.knob.add(() => { unwatch(); mo.disconnect(); rig.remove(); ib.remove(); delete inp.dataset.ctlKnob; });
  }
  // The demo's dials look like knobs: make the knob itself turn its range input.
  function upgradeDial(knobEl) {
    if (knobEl.dataset.ctlDial) return;
    const range = knobEl.parentElement && $('input[type=range]', knobEl.parentElement); if (!range) return;
    knobEl.dataset.ctlDial = '1'; knobEl.classList.add('ctl-turnable'); knobEl.setAttribute('aria-hidden', 'true');
    knobEl.title = 'Drag up or right to turn it up, or use the mouse wheel. The slider under it is the same control.';
    const min = Number(range.min) || 0; const max = Number(range.max) || 100; const step = Number(range.step) || 1;
    const set = (n) => { n = Math.min(max, Math.max(min, Math.round(n / step) * step)); if (String(n) === range.value) return; range.value = String(n); fire(range, 'input', 'change'); };
    let d = null;
    const down = (e) => { if (e.button !== 0) return; e.preventDefault(); d = { x: e.clientX, y: e.clientY, v: Number(range.value) }; knobEl.setPointerCapture(e.pointerId); };
    const move = (e) => { if (!d) return; set(d.v + ((e.clientX - d.x) - (e.clientY - d.y)) / Math.max(6, 160 / ((max - min) / step))); };
    const up = () => { d = null; };
    const wheel = (e) => { e.preventDefault(); set(Number(range.value) + (e.deltaY < 0 ? step : -step)); };
    knobEl.addEventListener('pointerdown', down); knobEl.addEventListener('pointermove', move); knobEl.addEventListener('pointerup', up); knobEl.addEventListener('pointercancel', up);
    knobEl.addEventListener('wheel', wheel, { passive: false });
    added.dial.add(() => { knobEl.removeEventListener('pointerdown', down); knobEl.removeEventListener('pointermove', move); knobEl.removeEventListener('pointerup', up); knobEl.removeEventListener('wheel', wheel); knobEl.classList.remove('ctl-turnable'); delete knobEl.dataset.ctlDial; });
  }
  // Settings sliders show their value as plain text: give that readout step keys.
  function upgradeSlider(wrap) {
    if (wrap.dataset.ctlSlider) return;
    const range = $('input[type=range]', wrap); if (!range) return;
    wrap.dataset.ctlSlider = '1';
    const name = nameOf(range);
    const run = (dir) => { const step = Number(range.step) || 1; const n = Math.min(Number(range.max), Math.max(Number(range.min), Number(range.value) + dir * step)); if (String(n) === range.value) return; range.value = String(n); fire(range, 'input', 'change'); };
    const dn = stepper(-1, `${T('Lower')} ${name}`, run); const up = stepper(1, `${T('Raise')} ${name}`, run);
    wrap.prepend(dn); wrap.append(up); wrap.classList.add('ctl-sliderrig');
    added.slider.add(() => { dn.remove(); up.remove(); wrap.classList.remove('ctl-sliderrig'); delete wrap.dataset.ctlSlider; });
  }
  // A select with two to four short choices reads better as segmented keys. The select stays (hidden) and in sync.
  function upgradeSelect(sel) {
    if (sel.dataset.ctlSeg || sel.multiple || sel.closest('.rxb,.ctxmenu,.palette,[data-noseg],.ctl-noseg')) return;
    const opts = Array.from(sel.options);
    if (opts.length < 2 || opts.length > 4 || opts.some((o) => o.disabled || o.text.trim().length > 28) || opts.reduce((a, o) => a + o.text.trim().length, 0) > 70) return;
    sel.dataset.ctlSeg = '1';
    const name = nameOf(sel);
    let box = null;
    const build = () => {
      const next = segmented({ options: Array.from(sel.options).map((o) => [o.value, o.text.trim()]), value: sel.value, label: name, onchange: (v) => { nativeSet(sel, v); fire(sel, 'input', 'change'); } });
      if (box) box.replaceWith(next); else sel.after(next);
      box = next; box.classList.toggle('off', sel.disabled);
      if (sel.disabled) $$('.seg', box).forEach((k) => { k.disabled = true; });
    };
    build();
    const prev = { tab: sel.getAttribute('tabindex'), hid: sel.getAttribute('aria-hidden') };
    sel.classList.add('ctl-seghidden'); sel.setAttribute('tabindex', '-1'); sel.setAttribute('aria-hidden', 'true');
    const unwatch = watch(sel, () => box && box.set(sel.value));
    const mo = new MutationObserver(build); mo.observe(sel, { childList: true, subtree: true, attributes: true, attributeFilter: ['disabled'] });
    added.seg.add(() => { unwatch(); mo.disconnect(); box && box.remove(); sel.classList.remove('ctl-seghidden'); if (prev.tab == null) sel.removeAttribute('tabindex'); else sel.setAttribute('tabindex', prev.tab); if (prev.hid == null) sel.removeAttribute('aria-hidden'); else sel.setAttribute('aria-hidden', prev.hid); delete sel.dataset.ctlSeg; });
  }

  // =====================================================================================
  // 3. Guided forms: window.SiteForms, clear keys and plain-words validation
  // =====================================================================================
  const msgs = new Set(); // every inline message, so it can be re-worded when the language or funny level changes
  function showMsg(field, id, vars, kind = 'err') {
    let m = field._ctlMsg;
    if (!id) { if (m) { m.hidden = true; field.removeAttribute('aria-invalid'); } return; }
    if (!m) {
      m = h('div.ctl-fmsg', { id: `ctl-m-${uid()}`, role: 'alert' });
      const li = field.closest('ol li,ul li');
      if (li && li.closest('form,.card,.uhs-form')) li.append(m); // inside a list, keep the message inside its own item
      else {
        let anchor = field;
        while (anchor.nextElementSibling && anchor.nextElementSibling.matches('.ctl-clear,.ctl-rig,.ctl-segs,.ctl-explain,.ctl-pxmenu')) anchor = anchor.nextElementSibling;
        anchor.after(m);
      }
      field._ctlMsg = m; msgs.add(m);
      const by = (field.getAttribute('aria-describedby') || '').split(/\s+/).filter(Boolean); by.push(m.id); field.setAttribute('aria-describedby', by.join(' '));
    }
    m._id = id; m._vars = vars; m.className = `ctl-fmsg ${kind}`; m.hidden = false;
    m.replaceChildren(h(`span.lamp.on.${kind === 'err' ? 'red' : 'amber'}`, { 'aria-hidden': 'true' }), h('span', say(id, vars)));
    if (kind === 'err') field.setAttribute('aria-invalid', 'true');
  }
  Site.on('change', (k) => { if (k === 'lang' || k === 'funnyEn' || k === 'funnyYue') msgs.forEach((m) => { if (!m.isConnected) { msgs.delete(m); return; } if (!m.hidden && m._id) m.lastChild.textContent = say(m._id, m._vars); }); });

  // Secrets that must never go into a public GitHub issue.
  function secretIn(s) {
    if (/\b(AKIA|ASIA)[0-9A-Z]{16}\b/.test(s)) return 'access key (AKIA…)';
    if (/aws_secret_access_key/i.test(s)) return 'secret key (aws_secret_access_key)';
    const k = s.match(/(?<![A-Za-z0-9/+])[A-Za-z0-9/+]{40}(?![A-Za-z0-9/+=])/);
    if (k && /[A-Z]/.test(k[0]) && /[a-z]/.test(k[0]) && /\d/.test(k[0])) return 'secret key (40 characters)';
    if (/(?<!\d)\d{12}(?!\d)/.test(s)) return 'AWS account number (12 digits)';
    if (/otpauth:\/\/|secret=[A-Z2-7]{10,}/i.test(s)) return 'authenticator secret';
    return '';
  }
  // Plain-words messages from the browser's own constraint checks, for any field no guide covers.
  function constraintMsg(el) {
    if (!el.willValidate || el.validity.valid) return null;
    const v = el.validity; const n = (el.value || '').length;
    if (v.valueMissing) return ['ctl.f.required', { hint: el.placeholder ? `${T('For example')}: ${el.placeholder}` : '' }];
    if (v.rangeUnderflow || v.rangeOverflow || v.stepMismatch || v.badInput) return ['ctl.f.range', { min: el.min || '…', max: el.max || '…', step: el.step && el.step !== 'any' ? el.step : 1 }];
    if (v.tooLong) return ['ctl.f.long', { max: el.maxLength, n }];
    if (v.tooShort) return ['ctl.f.short', { min: el.minLength, n }];
    if (v.typeMismatch || v.patternMismatch) return ['ctl.f.format', { hint: el.title || (el.placeholder ? `${T('For example')}: ${el.placeholder}` : '') }];
    return null;
  }
  Site.strings({ 'For example': '例如' });
  const guided = new WeakMap(); // field -> { check, spec }
  function checkField(el, quiet) {
    const g = guided.get(el);
    let r = null;
    if (g) { const out = g.check(el.type === 'checkbox' ? el.checked : textOf(el), el); r = out ? (Array.isArray(out) ? out : [out, {}]) : null; }
    else r = constraintMsg(el);
    if (!quiet) showMsg(el, r ? r[0] : null, r ? r[1] : null, r && r[2] ? r[2] : 'err');
    return r;
  }
  document.addEventListener('focusout', (e) => {
    const el = e.target; if (!(el instanceof Element) || !el.matches('input,textarea,select,[contenteditable]')) return;
    if (!S.ctlGuides && !guided.get(el)) return;
    if (guided.get(el) || (el.willValidate && (el.required || el.min || el.max || el.pattern || el.maxLength > 0 || el.minLength > 0 || el.type === 'url' || el.type === 'email' || el.type === 'number'))) {
      if (el.closest('.rxb,.searchx,.ctxmenu')) return;
      el._ctlTouched = true; checkField(el);
    }
  });
  document.addEventListener('input', (e) => { const el = e.target; if (el instanceof Element && el._ctlTouched && el._ctlMsg && !el._ctlMsg.hidden) checkField(el); }, true);

  // SiteForms.guide(rootEl, spec): adds a guide with step lamps, checks per field and an optional review before a send.
  // spec = { id, title, explain, steps: [{ t, fields: [selectors] }], checks: { selector: (value, el) => null | [msgId, vars] },
  //          gate: [{ sel, review: bool }], review: () => [[label, value]], example: [[label, value]], play: { label, sample, check } }
  function guide(form, spec) {
    if (!form || form.dataset.ctlGuided) return null;
    form.dataset.ctlGuided = spec.id || '1';
    const fieldsOf = (sels) => sels.flatMap((s) => $$(s, form));
    const bound = [];
    const bindChecks = () => { for (const [sel, check] of Object.entries(spec.checks || {})) for (const el of $$(sel, form)) { if (!guided.has(el)) { guided.set(el, { check, spec }); bound.push(el); } } };
    bindChecks();
    const lis = (spec.steps || []).map((s, i) => {
      const key = h('button.ctl-fstepkey', { type: 'button', onclick: () => { const f = fieldsOf(s.fields || []).find((x) => x.offsetParent !== null && !x.disabled); if (f) { f.focus(); Site.flash(f.closest('label,.uhs-field,.tbx-field') || f); } } },
        h('span.lamp', { 'aria-hidden': 'true' }), h('span.ctl-fnum', { 'aria-hidden': 'true' }, String(i + 1)), h('span', s.t), h('span.sr', ''));
      return h('li', key);
    });
    const ol = lis.length ? h('ol.ctl-fsteps', { 'aria-label': `${spec.title}: steps` }, ...lis) : null;
    // Worked example and a playground that uses the same check on a sample value of its own.
    const play = spec.play ? (() => {
      const box = h('input.ctl-playin', { type: 'text', value: spec.play.sample, 'aria-label': `${T('Try it here')}: ${spec.play.label}`, spellcheck: 'false', autocomplete: 'off' });
      const out = h('div.ctl-playout', { 'aria-live': 'polite' });
      const run = () => { const r = spec.play.check(box.value); out.replaceChildren(h(`span.lamp.on.${r ? 'red' : ''}`, { 'aria-hidden': 'true' }), h('span', r ? say(r[0], r[1]) : `${spec.play.label}: ✓ ${Site.lang() === 'yue' ? '可以' : 'ready'}`)); };
      box.addEventListener('input', run); run();
      return h('div.ctl-play', h('div.eyebrow', 'Try it here'), h('p.small.muted', spec.play.hint || 'A practice box of its own: nothing here touches the real form.'), h('div.row', box, keybtn('Reset', 'history', () => { box.value = spec.play.sample; run(); })), out);
    })() : null;
    const [ik, ib] = info(`the guided help for ${spec.title}`,
      h('p', spec.explain),
      spec.steps ? h('ol.small', ...spec.steps.map((s) => h('li', h('b', s.t), s.d ? `: ${s.d}` : ''))) : null,
      spec.example ? h('div', h('div.eyebrow', 'Worked example'), h('div.tablebox', h('table', h('tbody', ...spec.example.map(([a, b]) => h('tr', h('th', a), h('td.mono', b))))))) : null,
      play);
    const bar = h('div.ctl-fguide', { role: 'group', 'aria-label': `${T('Guided help')}: ${spec.title}` }, h('div.ctl-fguidein', ik, h('span.ctl-fgtitle', T('Guided help')), ol), ib);
    (spec.anchor ? $(spec.anchor, form) || form.firstElementChild : form.firstElementChild)?.before(bar);
    function refresh() {
      bindChecks();
      (spec.steps || []).forEach((s, i) => {
        const fs = fieldsOf(s.fields || []).filter((x) => x.offsetParent !== null);
        const bad = fs.some((x) => guided.get(x) && checkField(x, true));
        const filled = s.done ? s.done() : fs.some((x) => (x.type === 'checkbox' ? x.checked : textOf(x).trim()));
        const li = lis[i]; const state = bad ? 'bad' : filled ? 'done' : 'todo';
        li.className = state; li.querySelector('.sr').textContent = state === 'bad' ? ', needs a fix' : state === 'done' ? ', done' : ', to do';
        const lamp = li.querySelector('.lamp'); lamp.className = `lamp${state === 'bad' ? ' on red' : state === 'done' ? ' on' : ''}`;
      });
    }
    const onIn = () => requestAnimationFrame(refresh);
    form.addEventListener('input', onIn); form.addEventListener('change', onIn); form.addEventListener('click', onIn);
    refresh();
    // Gates: problems stop the press and point at the exact field; a review step shows what will be sent first.
    let pass = null;
    const gate = (e) => {
      const g = (spec.gate || []).find((x) => e.target.closest && e.target.closest(x.sel) && form.contains(e.target));
      if (!g || !S.ctlGuides) return;
      const btn = e.target.closest(g.sel);
      if (pass === btn) { pass = null; return; }
      bindChecks();
      const fields = bound.filter((x) => x.isConnected && x.offsetParent !== null && (!g.fields || g.fields.some((s) => x.matches(s))));
      const bad = fields.map((x) => [x, checkField(x)]).filter(([, r]) => r);
      if (bad.length) {
        e.preventDefault(); e.stopImmediatePropagation();
        const [x, r] = bad[0]; x._ctlTouched = true; x.focus(); Site.flash(x.closest('label,.uhs-field,.tbx-field,li') || x);
        notify('ctl.form.fix', { field: nameOf(x), how: say(r[0], r[1]) }, 'warning'); refresh(); return;
      }
      if (!g.review || !spec.review) return;
      e.preventDefault(); e.stopImmediatePropagation();
      form.querySelector('.ctl-review')?.remove();
      const label = (btn.innerText || btn.textContent || '').trim();
      const head = h('h3', { tabindex: '-1' }, T('Check before you send'));
      const box = h('div.ctl-review', { role: 'region', 'aria-label': T('Check before you send') }, head,
        h('p.small.muted', spec.reviewNote || 'This is what goes out. Nothing has been sent yet; press the key below to go ahead, or go back and change anything.'),
        h('div.tablebox', h('table', h('tbody', ...spec.review().map(([a, b]) => h('tr', h('th', a), h('td', b || '—')))))),
        h('div.row', keybtn(`${T('Looks right')}: ${label}`, 'check', () => { box.remove(); pass = btn; btn.click(); }, '.small'),
          keybtn('Back to editing', 'history', () => { box.remove(); const f = bound.find((x) => x.offsetParent !== null); f?.focus(); })));
      (btn.closest('.row') || btn).before(box); head.focus();
    };
    document.addEventListener('click', gate, true);
    const api = { refresh, check: () => bound.filter((x) => x.isConnected).map((x) => [x, checkField(x)]).filter(([, r]) => r), remove: () => { document.removeEventListener('click', gate, true); form.removeEventListener('input', onIn); form.removeEventListener('change', onIn); form.removeEventListener('click', onIn); bar.remove(); form.querySelector('.ctl-review')?.remove(); bound.forEach((x) => { guided.delete(x); showMsg(x, null); }); delete form.dataset.ctlGuided; } };
    added.guide.add(api.remove);
    return api;
  }
  window.SiteForms = { guide, check: checkField, message: showMsg, secretIn };

  // ---- The forms on this site that were not guided yet ----
  const b32ok = (s) => { const c = String(s || '').toUpperCase().replace(/[\s-]/g, '').replace(/=+$/, ''); return c.length >= 16 && /^[A-Z2-7]+$/.test(c) && (!window.SiteSafety?.core?.b32decode || !!window.SiteSafety.core.b32decode(c)); };
  const otpOk = (s) => (window.SiteSafety?.core?.parseOtpauth ? !!window.SiteSafety.core.parseOtpauth(s) : /^otpauth:\/\/totp\/.+secret=[A-Z2-7]{16,}/i.test(String(s || '').trim()));
  const secretCheck = (v) => { const w = secretIn(v || ''); return w ? ['ctl.f.secret', { what: w }] : null; };
  const kindOf = () => ($('#tk-kind [aria-checked="true"]') || {}).dataset?.kind || 'bug';
  function guideForms() {
    if (!S.ctlGuides) return;
    const tk = $('#tk-title')?.closest('.card');
    if (tk && !tk.dataset.ctlGuided) {
      const titleCheck = (v) => { const t = String(v || '').trim(); if (t.length < 8) return ['ctl.f.title', {}]; return secretCheck(t); };
      guide(tk, {
        id: 'ticket', title: 'Support ticket', anchor: '.uhs-form',
        explain: 'Writes a GitHub issue for you to open yourself. Each step lamp turns green when its part is filled in, and red when something there needs a fix; press a step to jump to it. A message under the exact field says what to change. Before Open on GitHub, a summary shows exactly what goes out. Nothing you type is ever cleared by these checks.',
        steps: [{ t: 'Kind', fields: ['#tk-kind .seg'], done: () => true, d: 'bug, question, locked out or idea' }, { t: 'Describe it', fields: ['#tk-title', '#tk-steps input', '#tk-expected', '#tk-actual'], d: 'a title of 8 or more characters, then the steps and what happened' },
          { t: 'Details', fields: ['#tk-where', '#tk-version', '#tk-sev'], d: 'where it happened and the version, if you know it' }, { t: 'Check and send', fields: ['[data-tk="github"]'], done: () => !!$('#tk-title') && !titleCheck($('#tk-title').value), d: 'read the summary, then open it on GitHub' }],
        checks: { '#tk-title': titleCheck, '#tk-expected': secretCheck, '#tk-steps input': secretCheck, '#tk-actual': (v) => (kindOf() === 'bug' && !String(v || '').trim() ? ['ctl.f.actual', {}] : secretCheck(v)), '#tk-version': (v) => (String(v || '').trim() && !/^v?\d+(\.\d+){0,3}([-+][\w.]+)?$/.test(String(v).trim()) ? ['ctl.f.version', {}] : null) },
        gate: [{ sel: '[data-tk="github"]', review: true }, { sel: '[data-tk="copy"]' }],
        review: () => {
          const st = $$('#tk-steps input').map((i) => i.value.trim()).filter(Boolean);
          return [[T('Kind'), ($('#tk-kind [aria-checked="true"]') || {}).textContent || ''], [T('Title'), $('#tk-title').value.trim()], [T('Steps'), st.length ? st.map((s, i) => `${i + 1}. ${s}`).join('  ') : '—'],
            [nameOf($('#tk-expected')), clip($('#tk-expected').value, 160)], [nameOf($('#tk-actual')), clip($('#tk-actual').value, 160)], [T('Where'), $('#tk-where').value + ($('#tk-version').value.trim() ? `, ${$('#tk-version').value.trim()}` : '')],
            [T('Browser details'), $('#tk-env')?.checked ? T('Included') : T('Left out')]];
        },
        reviewNote: 'This is what the GitHub issue will say. Nothing has been sent: the next key opens GitHub in a new tab with this text, and you press Submit there yourself.',
        example: [['Kind', 'Bug report'], ['Title', 'Dry run shows no resources in eu-west-2'], ['Steps', '1. Open the live demo  2. Pick 3 regions  3. Press Scan'], ['What happened instead', 'The list stayed empty and the lamp stayed amber.']],
        play: { label: 'Title', sample: 'Broken', check: titleCheck, hint: 'Type a title here and watch the lamp. This practice box is separate from the real form; Reset puts the sample back.' },
      });
      Site.strings({ Kind: '類型', Title: '標題', Steps: '步驟', Where: '邊度', 'Browser details': '瀏覽器資料', Included: '包括', 'Left out': '冇包括', 'Support ticket': '支援單', 'Authenticator entry': '驗證器項目', 'One-command setup': '一句指令設定' });
    }
    const au = $('#auth-group')?.closest('.card');
    if (au && !au.dataset.ctlGuided) {
      const groupCheck = (v) => { const t = String(v || '').trim(); return !t || t.length > 30 ? ['ctl.f.group', {}] : null; };
      guide(au, {
        id: 'auth', title: 'Authenticator entry', anchor: '#auth-tabs',
        explain: 'Adds a time-based code entry to the authenticator in this browser. Pick a way in, fill it in, then press Add entry. A message under the exact field says what to change before anything is added. The secret stays hidden while you type and is never shown back.',
        steps: [{ t: 'Group', fields: ['#auth-group'], d: 'any name of up to 30 characters, General to start' }, { t: 'Link or secret', fields: ['#auth-uri', '#auth-secret', '#auth-issuer', '#auth-account'], d: 'paste an otpauth link, or type the issuer, account and secret' }, { t: 'Add', fields: ['#auth-uri-add', '#auth-man-add'], done: () => false, d: 'press Add entry' }],
        checks: { '#auth-group': groupCheck, '#auth-uri': (v) => (String(v || '').trim() && !otpOk(v) ? ['ctl.f.otp', {}] : null), '#auth-secret': (v) => (String(v || '').trim() && !b32ok(v) ? ['ctl.f.b32', {}] : null), '#auth-period': (v) => (!(Number(v) >= 1 && Number(v) <= 600 && /^\d+$/.test(String(v))) ? ['ctl.f.range', { min: 1, max: 600, step: 1 }] : null) },
        gate: [{ sel: '#auth-uri-add', fields: ['#auth-group', '#auth-uri'] }, { sel: '#auth-man-add', fields: ['#auth-group', '#auth-secret', '#auth-period'] }],
        example: [['Group', 'Work'], ['otpauth link', 'otpauth://totp/Example:me?secret=JBSWY3DPEHPK3PXP&issuer=Example']],
        play: { label: 'Secret', sample: 'JBSWY3DPEHPK3PX1', check: (v) => (!b32ok(v) ? ['ctl.f.b32', {}] : null), hint: 'A practice secret of its own: the 1 at the end is not allowed. Change it to a P and the lamp goes out. Nothing is added.' },
      });
      // An empty box is fine until Add is pressed; then the link or secret is needed.
      for (const [btn, fld] of [['#auth-uri-add', '#auth-uri'], ['#auth-man-add', '#auth-secret']]) {
        const b = $(btn); const f = $(fld);
        if (b && f) b.addEventListener('click', (e) => { if (S.ctlGuides && !f.value.trim()) { e.preventDefault(); e.stopImmediatePropagation(); f.focus(); showMsg(f, 'ctl.f.required', { hint: fld === '#auth-uri' ? say('ctl.f.otp') : say('ctl.f.b32') }); notify('ctl.form.fix', { field: nameOf(f), how: fld === '#auth-uri' ? say('ctl.f.otp') : say('ctl.f.b32') }, 'warning'); } }, true);
      }
    }
    const wiz = $('[data-setup]');
    if (wiz && !wiz.dataset.ctlGuided) {
      const way = () => S.setupWay || 'docker';
      guide(wiz, {
        id: 'setup', title: 'One-command setup', anchor: '.steps',
        explain: 'Checks each option as you leave it, with the same rules the Next key uses, and says under the exact box what to change. Back keeps everything you typed. The last step shows the whole command before you copy it.',
        checks: {
          '[data-opt="port"]': (v) => (!(/^\d+$/.test(String(v).trim()) && Number(v) >= 1 && Number(v) <= 65535) ? ['ctl.f.port', {}] : null),
          '[data-opt="volume"]': (v) => (!/^[A-Za-z0-9][A-Za-z0-9_.-]{1,63}$/.test(String(v).trim()) ? ['ctl.f.volume', {}] : null),
          '[data-opt="version"]': (v) => (!/^(latest|\d+(\.\d+){0,2})$/.test(String(v).trim()) ? ['ctl.f.ver2', {}] : null),
          '[data-opt="disk"]': (v) => (way() === 'usb' && !/^\/dev\/(sd[a-z]|nvme\d+n\d+|mmcblk\d+|disk\d+|rdisk\d+)$/.test(String(v).trim()) ? ['ctl.f.disk', {}] : null),
        },
        example: [['Where', 'Server with Docker'], ['Port', '8740'], ['Where to keep its data', 'material-aws-nuke-data'], ['Version', 'latest']],
        play: { label: 'Port', sample: '99999', check: (v) => (!(/^\d+$/.test(String(v).trim()) && Number(v) >= 1 && Number(v) <= 65535) ? ['ctl.f.port', {}] : null), hint: 'A practice port box: 99999 is too high. Try 8740. The real form is not touched.' },
      });
    }
  }

  // ---- Clear keys in every editable text box ----
  const CLEARABLE = 'input:not([type]),input[type=text],input[type=search],input[type=url],input[type=email],input[type=tel],input[type=password],input[type=number],textarea,[contenteditable="true"],[contenteditable=""]';
  function clearField(el) {
    if (!isEditable(el)) return;
    el.focus({ preventScroll: true });
    let done = false;
    try {
      if (el.isContentEditable) { document.execCommand('selectAll'); done = document.execCommand('delete'); }
      else { el.select(); done = document.execCommand('delete') && el.value === ''; }
    } catch { done = false; }
    if (!done || textOf(el) !== '') {
      if (el.isContentEditable) el.textContent = ''; else nativeSet(el, '');
      fire(el, 'input');
    }
    fire(el, 'change');
  }
  function placeClear(btn) {
    const el = btn._for;
    if (!el || !el.isConnected) { btn.remove(); return; }
    const show = S.ctlClear && isEditable(el) && el.offsetParent !== null && el.getBoundingClientRect().width > 0 && textOf(el) !== '';
    btn.hidden = !show; if (!show) return;
    btn.style.left = '0px'; btn.style.top = '0px';
    const o = btn.getBoundingClientRect(); const r = el.getBoundingClientRect();
    const multi = el.tagName === 'TEXTAREA' || el.isContentEditable;
    const bw = btn.offsetWidth || 30; const bh = btn.offsetHeight || 30;
    btn.style.left = `${r.right - o.left - bw - 6}px`;
    btn.style.top = `${(multi ? r.top + 6 : r.top + (r.height - bh) / 2) - o.top}px`;
  }
  function addClear(el) {
    if (el._ctlClear || el.closest('.rxb,.blk,[data-noclear]') || el.type === 'hidden' || el.type === 'number' || el.style.opacity === '0' || el.parentElement === document.body) return; // number boxes: Alt Backspace, and the dial's keys
    const w = el.getBoundingClientRect().width; if (el.tagName === 'INPUT' && w && w < 110) return; // tiny boxes: Alt Backspace still clears them
    const name = nameOf(el);
    const btn = h('button.ctl-clear', { type: 'button', 'aria-label': `${T('Clear this box')}: ${name}`, title: `${T('Clear this box')} (Alt Backspace)`, hidden: true, onmousedown: (e) => e.preventDefault(), onclick: (e) => { e.preventDefault(); e.stopPropagation(); clearField(el); } }, ic('x', 14));
    btn._for = el; el._ctlClear = btn; el.classList.add('ctl-hasclear');
    el.after(btn);
    const unwatch = el.isContentEditable ? (() => { const f = () => placeClear(btn); el.addEventListener('input', f); return () => el.removeEventListener('input', f); })() : watch(el, () => placeClear(btn));
    const ro = new ResizeObserver(() => placeClear(btn)); ro.observe(el);
    placeClear(btn);
    added.clear.add(() => { unwatch(); ro.disconnect(); btn.remove(); el.classList.remove('ctl-hasclear'); delete el._ctlClear; });
  }
  const placeAllClears = () => added.clear.size && $$('.ctl-clear').forEach(placeClear);
  addEventListener('resize', placeAllClears);
  let scrollQ = false;
  addEventListener('scroll', () => { if (scrollQ || !added.clear.size) return; scrollQ = true; requestAnimationFrame(() => { scrollQ = false; placeAllClears(); }); }, true);
  document.addEventListener('focusin', (e) => { if (e.target._ctlClear) placeClear(e.target._ctlClear); });
  document.addEventListener('keydown', (e) => {
    if (e.altKey && !e.ctrlKey && !e.metaKey && e.key === 'Backspace' && e.target instanceof Element && e.target.matches(CLEARABLE) && S.ctlClear) { e.preventDefault(); clearField(e.target); }
  });

  // =====================================================================================
  // 4. Presets for empty editors
  // =====================================================================================
  const NUKE_YAML = 'regions:\n  - global\n  - us-east-1\n\nblocklist:\n  - "999999999999" # an account that must never be touched\n\naccounts:\n  "000000000000": # the sandbox account to clean\n    filters:\n      IAMUser:\n        - "my-user"\n';
  const NUKE_JSON = '{\n  "regions": ["global", "us-east-1"],\n  "blocklist": ["999999999999"],\n  "accounts": {\n    "000000000000": {\n      "filters": { "IAMUser": ["my-user"] }\n    }\n  }\n}\n';
  const PRESETS = [
    { sel: '#tk-expected', name: 'What you expected', items: [
      { t: 'What I did and expected', d: 'Two lines to finish: what you did, then what you expected to happen.', text: 'When I …\nI expected …' },
      { t: 'Expected dry-run result', d: 'A frame for dry-run tickets: the region, the filter and the list you expected.', text: 'In a dry run of region …, with the filter …,\nI expected to see … in the list.' }] },
    { sel: '#tk-actual', name: 'What happened instead', items: [
      { t: 'What happened, with the error', d: 'What really happened, then a place for the exact error text.', text: 'Instead, …\nThe error text was:\n…' },
      { t: 'Nothing happened', d: 'For a key or page that did not respond.', text: 'Nothing happened when I pressed …\nThe page stayed on …' }] },
    { sel: 'textarea[data-en-aria-label="Text to convert"],textarea[aria-label="Text to convert"]', name: 'Text to convert', items: [
      { t: 'aws-nuke config (YAML)', d: 'The shape of an aws-nuke config: regions, a blocklist and one account with a filter. The account numbers are placeholders.', text: NUKE_YAML },
      { t: 'aws-nuke config (JSON)', d: 'The same config written as JSON, to convert the other way.', text: NUKE_JSON },
      { t: 'Resource list (CSV)', d: 'Three rows of resource type, region and ID, with a header row.', text: 'type,region,id\nEC2Instance,us-east-1,i-0abc123\nS3Bucket,global,demo-bucket\nLambdaFunction,eu-west-1,cleanup-fn\n' }] },
    { sel: 'textarea[data-en-aria-label="Input"],textarea.tbx-ta[aria-label="Input"]', name: 'Base64 input', items: [
      { t: 'One line of text', d: 'A short sentence to encode.', text: 'Hello from the control room.' },
      { t: 'aws-nuke config (YAML)', d: 'A whole config, the kind of file people often encode.', text: NUKE_YAML }] },
    { sel: 'textarea[data-en-aria-label="JSON sample"],textarea[aria-label="JSON sample"]', name: 'JSON sample', items: [
      { t: 'Resource list', d: 'A list of resources like the app shows after a dry run, with an optional tags field.', text: '[\n  { "type": "EC2Instance", "region": "us-east-1", "id": "i-0abc123", "action": "remove", "tags": { "keep": "false" } },\n  { "type": "S3Bucket", "region": "global", "id": "demo-bucket", "action": "keep" }\n]\n' },
      { t: 'aws-nuke config', d: 'The config shape as JSON, to get types for it.', text: NUKE_JSON }] },
    { sel: 'textarea[data-en-aria-label="Request body"],textarea[aria-label="Request body"]', name: 'Request body', items: [
      { t: 'Empty JSON object', d: 'Just {} to start a JSON body.', text: '{}' },
      { t: 'JSON with a variable', d: 'A JSON body that uses an environment variable called name.', text: '{\n  "name": "{{name}}"\n}' },
      { t: 'Form fields', d: 'Two form fields in key=value form.', text: 'name=demo&size=2' }] },
    { sel: 'textarea[data-en-aria-label="curl command"],textarea[aria-label="curl command"]', name: 'curl command', items: [
      { t: 'This project on GitHub', d: 'Reads this project\'s public details from the GitHub API. Read-only, no sign-in.', text: 'curl -H "Accept: application/vnd.github+json" https://api.github.com/repos/Ding-Ding-Projects/material-aws-nuke' }] },
    { sel: '.ctl-qanotetext', name: 'Note text', items: [
      { t: 'To-do list', d: 'Three empty to-do lines.', text: '- [ ] …\n- [ ] …\n- [ ] …' },
      { t: 'Meeting notes', d: 'Three headings: Who, Decided, Next steps.', text: 'Who:\n\nDecided:\n\nNext steps:\n' }] },
  ];
  // Editors that start empty but get no Presets key, and why (the hand-written inventory).
  const NO_PRESETS = [['#tool-notes *', 'the Notes tool has its own presets'], ['.rectext-in', 'an import box for a file you exported; a preset would be made-up data'], ['[readonly]', 'read-only result boxes'], ['.ctl-playin', 'practice boxes']];
  function insertText(el, text) {
    el.focus({ preventScroll: true });
    let ok = false;
    try { if (el.isContentEditable) document.execCommand('selectAll'); else el.select(); ok = document.execCommand('insertText', false, text); } catch { ok = false; }
    if (!ok || textOf(el).replace(/\r/g, '') !== text) { if (el.isContentEditable) el.innerText = text; else nativeSet(el, text); fire(el, 'input'); }
    fire(el, 'change');
  }
  function addPresets(el) {
    if (el._ctlPx) return;
    if (NO_PRESETS.some(([s]) => el.matches(s))) return;
    const def = PRESETS.find((p) => el.matches(p.sel)); if (!def) return;
    let last = null; // { t, text }
    const menu = h('div.ctl-pxmenu', { hidden: true, role: 'group', 'aria-label': `${T('Presets')}: ${def.name}` });
    const status = h('span.small.ctl-pxstatus', { 'aria-live': 'polite' });
    const pxKey = h('button.chip.ctl-pxkey', { type: 'button', 'aria-expanded': 'false', onclick: () => {
      if (textOf(el).trim()) { notify('ctl.px.full', {}, 'info'); return; }
      menu.hidden = !menu.hidden; pxKey.setAttribute('aria-expanded', String(!menu.hidden)); if (!menu.hidden) drawMenu(); } }, ic('list', 14), 'Presets');
    const undoKey = h('button.chip.ctl-pxundo', { type: 'button', hidden: true, onclick: () => {
      if (!last) return;
      if (textOf(el).replace(/\r/g, '').trim() !== last.text.trim()) { notify('ctl.px.edited', {}, 'info'); return; }
      clearField(el); notify('ctl.px.undo', { name: last.t }, 'history'); rec(`Took the preset "${last.t}" out of ${def.name}`); last = null; state();
    } }, ic('history', 14), 'Undo preset');
    const [ik, ib] = info(`the presets for ${def.name}`, `Starting texts for an empty ${def.name} box. Each one says exactly what it puts in before you insert it. Nothing is ever filled in for you: the box stays empty until you press Insert. Undo preset takes it out again while you have not changed it, and Ctrl Z works as usual. Every insert and undo is written to the local history. The key is greyed out while the box has text, so a preset can never replace what you wrote.`);
    function drawMenu() {
      const sb = Site.searchBar('Search presets', 'Search presets');
      const list = h('div.ctl-pxlist');
      list.append(...def.items.map((p) => h('div.ctl-pxitem', { 'data-search': `${p.t} ${p.d}` },
        h('div.ctl-pxtx', h('b', p.t), h('span.small.muted', p.d), h('pre.ctl-pxpre.nolang', clip(p.text.replace(/\n/g, ' ⏎ '), 90))),
        keybtn('Insert', 'plus', () => { if (textOf(el).trim()) { notify('ctl.px.full', {}, 'info'); return; } insertText(el, p.text); last = { t: p.t, text: p.text }; menu.hidden = true; pxKey.setAttribute('aria-expanded', 'false'); notify('ctl.px.in', { name: p.t }, 'check'); rec(`Inserted the preset "${p.t}" into ${def.name}`); state(); }, '.small'))));
      menu.replaceChildren(h('div.row', h('b.small', `${T('Presets')}: ${def.name}`), h('span.grow'), h('button.iconkey.small', { type: 'button', 'aria-label': T('Close presets'), onclick: () => { menu.hidden = true; pxKey.setAttribute('aria-expanded', 'false'); pxKey.focus(); } }, ic('x', 16))), sb, list);
      Site.wireSearch(sb, { items: () => $$('.ctl-pxitem', list), text: (x) => x.dataset.search, sample: () => def.items.map((p) => p.t) });
      menu.addEventListener('keydown', (e) => { if (e.key === 'Escape') { e.stopPropagation(); menu.hidden = true; pxKey.setAttribute('aria-expanded', 'false'); pxKey.focus(); } });
      $('input', sb).focus();
    }
    function state() {
      const full = !!textOf(el).trim();
      pxKey.setAttribute('aria-disabled', String(full)); pxKey.classList.toggle('off', full);
      pxKey.title = full ? say('ctl.px.full') : `${T('Presets')}: ${def.items.length}`;
      const canUndo = !!last && textOf(el).replace(/\r/g, '').trim() === last.text.trim();
      undoKey.hidden = !last; undoKey.setAttribute('aria-disabled', String(!canUndo)); undoKey.classList.toggle('off', !canUndo);
      status.textContent = full && !last ? T('Presets fill an empty editor') : last ? `${last.t}` : '';
      if (full && !menu.hidden) { menu.hidden = true; pxKey.setAttribute('aria-expanded', 'false'); }
    }
    Site.strings({ 'Presets fill an empty editor': '預設只填空白編輯器' });
    const bar = h('div.ctl-pxbar', pxKey, undoKey, ik, status);
    el.before(bar); bar.after(ib); el.after(menu);
    // keep the menu after the clear key if one follows the editor
    if (el._ctlClear) el._ctlClear.after(menu);
    el._ctlPx = bar;
    const unwatch = el.isContentEditable ? (() => { el.addEventListener('input', state); return () => el.removeEventListener('input', state); })() : watch(el, state);
    state();
    added.preset.add(() => { unwatch(); bar.remove(); ib.remove(); menu.remove(); delete el._ctlPx; });
  }

  // =====================================================================================
  // 5. Quick add beside settings pointers
  // =====================================================================================
  const toolboxRaw = () => { try { return JSON.parse(localStorage.getItem('man-toolbox') || '{}') || {}; } catch { return {}; } };
  const toolboxSave = (d) => { try { localStorage.setItem('man-toolbox', JSON.stringify(d)); return true; } catch { return false; } };
  const escHtml = (s) => String(s).replace(/[&<>"]/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }[c]));
  function field(label, control, hint) { return h('label.ctl-qafield', h('span', label), control, hint ? h('small.muted', hint) : null); }
  const qin = (attrs) => h('input.ctl-qain', Object.assign({ type: 'text', autocomplete: 'off', spellcheck: 'false' }, attrs));
  const QUICK = {
    sched: {
      t: 'Scheduled rule', where: 'Settings, Schedules, Scheduled settings', set: ['schedule', 'schedRules'],
      explain: 'This is the very same rule editor as in Settings, so a rule added here is the same rule there. Press Add rule, then pick the days, the times, the setting and its value. Every change is saved as you make it.',
      build(box) {
        const def = (Site.REG.settings || []).find((x) => x.id === 'schedRules');
        if (!def || !def.control) { box.append(h('p.small.muted', 'The rule editor is not available on this page.')); return null; }
        const ed = def.control(); box.append(ed);
        requestAnimationFrame(() => { const add = $$('button', ed).find((b) => /Add rule|新增規則/.test(b.textContent)); if (add) { add.focus({ preventScroll: true }); Site.flash(add); } });
        return null; // saves as you go: no Save key
      },
    },
    auth: {
      t: 'Authenticator entry', where: 'the authenticator on the support page', set: ['data', 'authenticator'],
      explain: 'Adds a time-based code entry to the same authenticator list as the support page, in this browser only. Paste an otpauth link, or type an issuer and the secret. The secret box stays hidden and the secret is never shown back. The entry is checked before anything is saved; a bad link or secret saves nothing and says why.',
      build(box) {
        let mode = 'uri';
        const uri = qin({ type: 'url', placeholder: 'otpauth://totp/Issuer:account?secret=…', 'aria-label': 'otpauth link' });
        const issuer = qin({ maxlength: '60', 'aria-label': 'Issuer' }); const account = qin({ maxlength: '80', 'aria-label': 'Account' });
        const secret = qin({ type: 'password', 'aria-label': 'Secret' }); const group = qin({ maxlength: '30', value: 'General', 'aria-label': 'Group' });
        const paneU = h('div.ctl-qagrid', field('otpauth link', uri));
        const paneM = h('div.ctl-qagrid', { hidden: true }, field('Issuer', issuer), field('Account', account), field('Secret', secret, 'Letters A to Z and digits 2 to 7. Hidden while you type.'));
        const way = segmented({ options: [['uri', T('Paste a link')], ['manual', T('Type the secret')]], value: 'uri', label: 'How to add the entry', onchange: (v) => { mode = v; paneU.hidden = v !== 'uri'; paneM.hidden = v === 'uri'; } });
        box.append(way, paneU, paneM, h('div.ctl-qagrid', field('Group', group)));
        return () => {
          const g = group.value.trim();
          if (!g || g.length > 30) return [group, 'ctl.f.group', {}];
          let e = null;
          if (mode === 'uri') { const p = window.SiteSafety?.core?.parseOtpauth?.(uri.value); if (!p) return [uri, uri.value.trim() ? 'ctl.f.otp' : 'ctl.f.required', { hint: say('ctl.f.otp') }]; e = p; }
          else { if (!b32ok(secret.value)) return [secret, secret.value.trim() ? 'ctl.f.b32' : 'ctl.f.required', { hint: say('ctl.f.b32') }]; e = { issuer: issuer.value.trim(), account: account.value.trim(), secret: secret.value.toUpperCase().replace(/[\s-]/g, '').replace(/=+$/, ''), algo: 'SHA1', digits: 6, period: 30 }; }
          e.group = g;
          if (window.SiteSafety && typeof window.SiteSafety.addAuthEntry === 'function') window.SiteSafety.addAuthEntry(e);
          else {
            let a; try { a = JSON.parse(localStorage.getItem('uh-auth') || '{"entries":[]}'); } catch { a = { entries: [] }; }
            if (!Array.isArray(a.entries)) a.entries = [];
            a.entries.push({ id: `A${Array.from(crypto.getRandomValues(new Uint8Array(6)), (b) => b.toString(16).padStart(2, '0')).join('')}`, issuer: clip(e.issuer || '', 60), account: clip(e.account || '', 80), secret: e.secret, algo: e.algo || 'SHA1', digits: e.digits || 6, period: e.period || 30, group: clip(g, 30), added: Date.now() });
            try { localStorage.setItem('uh-auth', JSON.stringify(a)); } catch { /* full */ }
            Site.emit('uh-auth');
          }
          nativeSet(secret, ''); nativeSet(uri, '');
          return { what: e.issuer || e.account || T('Authenticator entry') };
        };
      },
    },
    lock: {
      t: 'Element lock', where: 'Settings, Data, Element locks', set: ['data', 'locks'],
      explain: 'Lists the panels on this page that can take a toy lock. Press Lock beside one and the same lock wizard as the right-click menu opens for it, with its own PIN, password or code. The lock appears in Settings, Data, Element locks straight away. Toy locks are for fun, not security.',
      build(box) {
        const cands = $$('main section.section, main article.card, main details.card').filter((el) => el.offsetParent !== null && !el.closest('.ctl-qa')).slice(0, 60);
        if (!cands.length || !window.SiteSafety?.lockElement) { box.append(h('p.small.muted', say('ctl.qa.nolocks'))); return null; }
        const sb = Site.searchBar('Search the panels on this page', 'Search panels');
        const list = h('div.ctl-qalist');
        list.append(...cands.map((el) => {
          const ttl = clip(($('h1,h2,h3,summary,.eyebrow', el) || el).textContent, 60) || T('Panel');
          const locked = window.SiteSafety.isLocked?.(el);
          return h('div.ctl-qarow', { 'data-search': ttl }, h(`span.lamp${locked ? '.on.red' : ''}`, { 'aria-hidden': 'true' }), h('span.grow', ttl),
            locked ? h('span.tag.err', T('Locked')) : keybtn('Lock', 'lock', () => { closeQuick(); Site.flash(el); setTimeout(() => window.SiteSafety.lockElement(el), still() ? 0 : 350); }, '.tonal.small', { 'aria-label': `${T('Lock')}: ${ttl}` }));
        }));
        box.append(sb, list);
        Site.wireSearch(sb, { items: () => $$('.ctl-qarow', list), text: (x) => x.dataset.search, sample: () => cands.map((c) => clip(($('h1,h2,h3,summary', c) || c).textContent, 40)) });
        return null;
      },
    },
    note: {
      t: 'Note', where: 'the Notes tool in the Toolbox', open: 'toolbox.html',
      explain: 'Adds a note to the same notebook as the Toolbox Notes tool, kept in this browser only. Give it a title, some text or both. The text keeps its lines; you can format it later in the Toolbox.',
      build(box) {
        const title = qin({ maxlength: '120', 'aria-label': 'Note title' });
        const text = h('textarea.ctl-qain.ctl-qanotetext', { rows: '5', 'aria-label': 'Note text', spellcheck: 'true' });
        box.append(h('div.ctl-qagrid', field('Note title', title), field('Note text', text)));
        return () => {
          const tt = title.value.trim(); const tx = text.value;
          if (!tt && !tx.trim()) return [title, 'ctl.f.note', {}];
          const tool = $('#tool-notes');
          if (tool && typeof tool._menu === 'function') { // on the Toolbox page: use the tool itself, so nothing drifts
            const item = tool._menu().find((x) => x.t === 'New note'); if (item) item.run();
            const ti = $('input.tbx-in', tool); const ed = $('.tbx-ed', tool);
            if (ti) { nativeSet(ti, tt); fire(ti, 'input'); }
            if (ed && tx) insertText(ed, tx);
          } else {
            const d = toolboxRaw(); const notes = Array.isArray(d.notes) ? d.notes : []; const id = uid();
            notes.unshift({ id, title: tt, html: tx.split('\n').map((l) => `<p>${l ? escHtml(l) : '<br>'}</p>`).join(''), at: new Date().toISOString() });
            d.notes = notes; d.noteCur = id; if (!toolboxSave(d)) return [title, 'ctl.f.long', { max: '—', n: tx.length }];
          }
          return { what: tt || clip(tx, 30) };
        };
      },
    },
    api: {
      t: 'Saved API request', where: 'the API requests tool in the Toolbox, Collections', open: 'toolbox.html',
      explain: 'Saves a request into a collection of the Toolbox API requests tool, kept in this browser only. It saves the method and address; add headers and a body later in the Toolbox. Never put a password or token in the address: use a {{variable}} instead.',
      build(box) {
        if ($('#tool-api')) { // on the Toolbox page the request editor is open: point at it instead of writing behind its back
          box.append(h('p.small', say('ctl.qa.api.here')));
          requestAnimationFrame(() => {
            const tab = $('#tool-api .tbx-mtab[data-id="collections"]'); if (tab) tab.click();
            const nm = $$('#tool-api input').find((i) => (i.getAttribute('data-en-aria-label') || i.getAttribute('aria-label')) === 'Request name');
            if (nm) { closeQuick(); nm.focus(); Site.flash(nm); notify('ctl.qa.api.here', {}, 'info'); }
          });
          return null;
        }
        const col = qin({ maxlength: '60', value: 'My requests', 'aria-label': 'Collection name' }); const nm = qin({ maxlength: '80', 'aria-label': 'Request name', placeholder: 'List items' });
        const url = qin({ type: 'url', 'aria-label': 'Address', placeholder: 'https://api.example.com/items' });
        let method = 'GET';
        const ms = segmented({ options: [['GET', 'GET'], ['POST', 'POST'], ['PUT', 'PUT'], ['DELETE', 'DELETE']], value: 'GET', label: 'Method', onchange: (v) => { method = v; } });
        box.append(h('div.ctl-qagrid', field('Collection name', col), field('Request name', nm)), h('div.ctl-qafield', h('span', 'Method'), ms), h('div.ctl-qagrid', field('Address', url)));
        return () => {
          const u = url.value.trim();
          if (!/^https?:\/\/[^\s]+$/i.test(u) && !/^\{\{\w+\}\}/.test(u)) return [url, 'ctl.f.url', {}];
          if (secretIn(u)) return [url, 'ctl.f.secret', { what: secretIn(u) }];
          const d = toolboxRaw(); const cols = Array.isArray(d.apicols) ? d.apicols : [];
          const cn = col.value.trim() || 'My requests'; let c = cols.find((x) => x.name === cn); if (!c) { c = { id: uid(), name: cn, items: [] }; cols.push(c); }
          c.items.push({ id: uid(), name: nm.value.trim() || `${method} ${u}`.slice(0, 80), req: { method, url: u, headers: [], bodyType: 'none', body: '', form: [{ k: '', v: '', on: true }], authType: 'none', timeout: 30 } });
          d.apicols = cols; toolboxSave(d);
          return { what: `${method} ${clip(u, 40)}` };
        };
      },
    },
  };
  Site.strings({ 'Scheduled rule': '定時規則', 'Element lock': '元素鎖', Note: '筆記', 'Saved API request': '已儲存嘅 API 請求', Panel: '面板', 'Search the panels on this page': '搜尋呢頁嘅面板', 'Search panels': '搜尋面板' });
  function quickPanel(kind, onClose) {
    const q = QUICK[kind];
    const body = h('div.ctl-qabody');
    const [ik, ib] = info(`Quick add: ${q.t}`, q.explain);
    const panel = h('div.ctl-qa', { role: 'group', 'aria-label': `${T('Quick add')}: ${T(q.t)}` },
      h('div.ctl-qahead', h('span.lamp.on.amber', { 'aria-hidden': 'true' }), h('b', `${T('Quick add')}: ${T(q.t)}`), ik, h('span.grow'), h('button.iconkey.small', { type: 'button', 'aria-label': T('Cancel'), onclick: () => onClose(true) }, ic('x', 16))),
      ib, h('p.small.muted', `Saved to the same place as ${q.where}.`), body);
    const save = q.build(body);
    const result = h('div.ctl-qaresult', { 'aria-live': 'polite' });
    const row = h('div.row');
    if (save) {
      row.append(keybtn('Save', 'check', () => {
        const r = save();
        if (Array.isArray(r)) { const [f, id, vars] = r; showMsg(f, id, vars); f.focus(); notify('ctl.form.fix', { field: nameOf(f), how: say(id, vars) }, 'warning'); return; }
        $$('.ctl-fmsg', panel).forEach((m) => { m.hidden = true; });
        notify('ctl.qa.saved', { what: r.what }, 'check'); rec(`Quick add: ${q.t} (${r.what})`);
        result.replaceChildren(h('span.lamp.on', { 'aria-hidden': 'true' }), h('span', say('ctl.qa.saved', { what: r.what })));
      }, '.small'), keybtn('Cancel', 'x', () => onClose(true)));
    } else row.append(keybtn('Done', 'check', () => onClose(true), '.small'));
    row.append(h('span.grow'), q.open ? (page === 'toolbox' ? null : h('a.linkish.small', { href: q.open }, 'Open the Toolbox'))
      : h('button.linkish.small', { type: 'button', onclick: () => { onClose(false); Site.settings(q.set[0], q.set[1]); } }, 'Open in Settings'));
    panel.append(result, row);
    panel.addEventListener('keydown', (e) => { if (e.key === 'Escape' && !e.defaultPrevented) { e.stopPropagation(); onClose(true); } });
    return panel;
  }
  function closeQuick() { $('.ctl-qascrim')?.remove(); }
  function quickDialog(kind) {
    Site.closeLayer();
    const opener = document.activeElement;
    const close = (refocus) => { scrim.remove(); if (refocus) opener?.focus?.({ preventScroll: true }); };
    const scrim = h('div.scrim.ctl-qascrim', { onclick: (e) => { if (e.target === scrim) close(true); } });
    const dlg = h('div.ctl-qadlg', { role: 'dialog', 'aria-modal': 'true', 'aria-label': `${T('Quick add')}: ${T(QUICK[kind].t)}` }, Site.dialogTitle('➕', `${T('Quick add')}: ${T(QUICK[kind].t)}`), quickPanel(kind, close));
    scrim.append(dlg); document.body.append(scrim);
    const f = $('input:not([type=hidden]),textarea,button.btn', dlg); if (f) f.focus();
  }
  // A "+ Quick add" key opens the form inline, right where the pointer is.
  function quickKey(kind, host, after) {
    if (host.querySelector(`:scope .ctl-qakey[data-kind="${kind}"]`)) return;
    let open = null;
    const key = h('button.chip.ctl-qakey', { type: 'button', 'data-kind': kind, 'aria-expanded': 'false', title: `${T('Quick add')}: ${T(QUICK[kind].t)}`, onclick: (e) => {
      e.preventDefault(); e.stopPropagation();
      const shut = () => { if (!open) return; (open._wrap || open).remove(); open = null; key.setAttribute('aria-expanded', 'false'); };
      if (open) { shut(); return; }
      open = quickPanel(kind, (refocus) => { shut(); if (refocus) key.focus(); });
      const tr = key.closest('tr');
      if (tr) { open._wrap = h('tr.ctl-qatr', h('td', { colSpan: tr.children.length }, open)); tr.after(open._wrap); } // a row of its own under a table row
      else (key.closest('.st,.setrow') || host).append(open);
      key.setAttribute('aria-expanded', 'true');
      const f = $('input:not([type=hidden]),textarea', open); if (f) f.focus();
    } }, ic('plus', 14), 'Quick add');
    (after || host.lastChild)?.after ? (after || host.lastChild).after(key) : host.append(key);
    added.quick.add(() => { key.remove(); if (open) (open._wrap || open).remove(); });
  }
  // The hand-written list of settings pointers for lists you add to, and which quick add each one gets.
  const POINTERS = [
    ['#cp-scheduled-settings', 'sched'], ['#cp-authenticator', 'auth'], ['#cp-element-locks', 'lock'], ['#cp-rich-text', 'note'], ['#cp-api-runner', 'api'],
    ['#set-authenticator', 'auth'], ['#set-locks', 'lock'],
  ];
  function placeQuickKeys() {
    if (!S.ctlQuick) return;
    for (const [sel, kind] of POINTERS) {
      const row = $(sel); if (!row) continue;
      if (row.matches('tr')) { const td = row.lastElementChild; if (td) quickKey(kind, td, td.querySelector('a,button.linkish')); }
      else { const t = $('.st .t', row); if (t) quickKey(kind, t, $('.infokey', t)); }
    }
  }
  for (const [kind, q] of Object.entries(QUICK)) Site.command({ id: `ctl-qa-${kind}`, g: 'Settings', t: `Quick add: ${q.t}`, s: `Saved to the same place as ${q.where}`, icon: 'plus', keys: `quick add new ${q.t}`, run: () => quickDialog(kind) });

  // =====================================================================================
  // Scanning: upgrade new elements as other parts of the site draw them
  // =====================================================================================
  let queued = false;
  function scan() {
    queued = false;
    if (S.ctlKnobs) { $$('input[type=number]').forEach(upgradeNumber); $$('.dial [data-dialknob]').forEach(upgradeDial); $$('.sliderwrap').forEach(upgradeSlider); }
    if (S.ctlSegs) $$('select').forEach(upgradeSelect);
    if (S.ctlClear) $$(CLEARABLE).forEach((el) => { if (isEditable(el) && !el.closest('.ctl-play')) addClear(el); });
    if (S.ctlPresets) $$('textarea,[contenteditable="true"],[contenteditable=""]').forEach(addPresets);
    guideForms(); placeQuickKeys();
    placeAllClears();
  }
  const queue = () => { if (!queued) { queued = true; requestAnimationFrame(scan); } };
  new MutationObserver((muts) => { for (const m of muts) for (const n of m.addedNodes) if (n.nodeType === 1 && !(n.classList && (n.classList.contains('ctl-clear') || n.classList.contains('bi') || n.classList.contains('toast')))) { queue(); return; } }).observe(document.body, { childList: true, subtree: true });
  scan();

  // =====================================================================================
  // Settings, commands and the right-click menu
  // =====================================================================================
  const TOGGLES = [
    { id: 'ctlCrumbs', cat: 'motion', t: 'Where am I strip', d: 'A strip above each page: Home, its group and the page, with its place in the order.', explain: 'Shows the path to the page you are on, so you always know where you are. The group key opens the All pages menu at that group. Hidden on the Print edition.', after: drawCrumbs },
    { id: 'ctlPrevNext', cat: 'motion', t: 'Previous and next page keys', d: 'Two big keys under each page that walk the site in reading order.', explain: 'The keys go from Home to the Print edition, one page at a time. Alt [ and Alt ] work whether the keys are shown or not.', after: drawPrevNext },
    { id: 'ctlKnobs', cat: 'look', t: 'Dials beside number boxes', d: 'A turnable dial and step keys next to every number box, and step keys on sliders.', explain: 'Every number box keeps working as before; the dial beside it holds the same value. Drag, use the wheel, or the arrow keys on the dial. The live demo dials also turn by hand. Off removes the dials straight away.', kinds: ['knob', 'dial', 'slider'] },
    { id: 'ctlSegs', cat: 'look', t: 'Segmented keys for short lists', d: 'A drop-down with two to four short choices shows them as a row of keys.', explain: 'The choices are the same as the drop-down\'s, in the same order, and choosing one changes the same value. Arrow keys move between them. Off brings the drop-downs back straight away.', kinds: ['seg'] },
    { id: 'ctlClear', cat: 'access', t: 'Clear key in text boxes', d: 'An x key inside every text box that has text in it. Alt Backspace does the same.', explain: 'Clears the box the same way as deleting the text yourself, so the page reacts as usual, and Ctrl Z brings the text back. It never sends a form. Boxes that cannot be edited get no clear key.', kinds: ['clear'] },
    { id: 'ctlPresets', cat: 'focus', t: 'Presets for empty editors', d: 'A Presets key above editors that start empty, with starting texts.', explain: 'Each preset says what it puts in. Nothing is filled in until you press Insert, and only into an empty editor. Undo preset or Ctrl Z takes it out again. Editors without presets, and why: the Notes tool has its own; the import box takes a file you exported; result boxes are read-only.', kinds: ['preset'] },
    { id: 'ctlQuick', cat: 'help', t: 'Quick add keys', d: 'Quick add beside settings pointers for lists you add to.', explain: 'Scheduled rules, authenticator entries, element locks, notes and saved API requests can be added right where a page points at them. Each one saves to the same place as its Settings row. They are also in Search everything as Quick add commands.', kinds: ['quick'] },
    { id: 'ctlGuides', cat: 'help', t: 'Guided form help', d: 'Step lamps, a message under the exact field to fix, and a summary before sending.', explain: 'Applies to the support ticket, the authenticator form and the one-command setup, and to any box with limits such as a number range. Checks never clear what you typed. The guided help key above each form has a worked example and a practice box.', kinds: ['guide'] },
  ];
  for (const x of TOGGLES) {
    Site.setting({ id: x.id, cat: x.cat, key: x.id, t: x.t, d: x.d, explain: x.explain, keys: `${x.t} controls navigation`, fmt: (v) => (v === false ? 'Off' : 'On'),
      control: () => Site.lever('', S[x.id] !== false, (v) => {
        Site.set(x.id, v); notify(v ? 'ctl.on' : 'ctl.off', { name: T(x.t) }, v ? 'check' : 'x');
        if (!v && x.kinds) x.kinds.forEach(teardown);
        if (x.after) x.after(); scan();
      }) });
  }
  Site.setting({ id: 'ctlNav', cat: 'motion', t: 'All pages menu', d: 'The More key at the end of the top bar lists every page of the website.', explain: 'Opens a menu of all 16 pages in three groups, Use it, Learn and Project, with a search and the regex builder. The lamp marks the page you are on, and the More key lights up when that page is not in the top bar. Alt M opens it from anywhere. It is always there, because it is the only way to every page from the top bar.', keys: 'more pages menu navigation sitemap', control: () => keybtn('Open it', 'list', () => openPages()) });
  Site.menu((el) => {
    const out = [{ group: 'nav', t: 'All pages', icon: 'list', shortcut: ['Alt', 'M'], run: () => openPages() }];
    const tb = el.closest && el.closest(CLEARABLE);
    if (tb && isEditable(tb) && textOf(tb)) out.push({ group: 'nav', t: 'Clear this box', icon: 'x', shortcut: ['Alt', 'Backspace'], run: () => clearField(tb) });
    return out;
  });

  // Print: none of the navigation keys belong on paper.
  Site.on('change', (k) => { if (k === 'lang') { drawCrumbs(); drawPrevNext(); } });
})();
