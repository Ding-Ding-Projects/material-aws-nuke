/* Website content features: feature articles, completeness list, gallery with a lightbox,
   live project status, the printable (PDF) edition, server and deployment downloads,
   the verified download key on Home, the one-command setup builder and the font check.
   Plain browser JavaScript; reads only GitHub's public API, never sends anything. */
(() => {
  'use strict';
  const Site = window.Site;
  if (!Site) return;
  const { h, ic, $, $$, S } = Site;
  const page = document.body.dataset.page || '';
  const REPO = 'Ding-Ding-Projects/material-aws-nuke';
  const API = `https://api.github.com/repos/${REPO}`;
  const RELEASES = `https://github.com/${REPO}/releases`;
  const still = () => document.documentElement.classList.contains('still') || matchMedia('(prefers-reduced-motion: reduce)').matches;

  // ---------- Saved choices (this browser only) ----------
  const DEF = { printSize: 'phone', statusAuto: true, compStatus: 'all', compCat: '', galKind: 'all', setupWay: 'docker', setupShell: 'bash', setupOpts: {} };
  for (const [k, v] of Object.entries(DEF)) { Site.DEFAULTS[k] = v; if (!(k in S)) S[k] = v; }

  // ---------- Words in Cantonese for labels this module draws ----------
  Site.strings({
    'Feature articles': '功能文章', 'One article for every feature': '每個功能一篇文章', Contents: '目錄', 'Suggested articles': '延伸閱讀',
    'How to use it': '點樣用', 'Safety notes': '安全須知', 'Read the article': '睇文章', Ready: '已完成', 'In progress': '進行中', Done: '完成',
    Completeness: '完成度', 'Where to see it': '喺邊度睇', Feature: '功能', Area: '範疇', Status: '狀態', 'Every area': '所有範疇',
    Gallery: '相簿', 'Pictures of the app and this website': '程式同網站嘅圖片', 'Link preview picture': '連結預覽圖', 'App icon': '程式圖示',
    App: '程式', Website: '網站', 'Logo and preview': '標誌同預覽', 'Project status, live from GitHub': '項目狀態，即時來自 GitHub',
    Workflows: '工作流程', 'Website deployment': '網站發佈', Repository: '儲存庫', 'Latest releases': '最新版本', 'Check now': '即刻檢查',
    'Check every minute': '每分鐘檢查', 'NEXT CHECK': '下次檢查', 'Printable edition': '列印版', 'Download as PDF': '下載 PDF',
    'Phone pages': '手機頁面', 'Paper pages': '紙張頁面', 'Coming soon': '即將推出', Get: '下載', 'Release notes': '版本說明',
    'Server and appliance': '伺服器同系統映像', 'Deployment app': '部署程式', 'The builds are not signed yet': '程式仲未簽署',
    'First launch': '第一次開', Setup: '設定', 'One command to set it up': '一條指令搞掂設定', Next: '下一步', Back: '返回',
    'Copy a command': '複製指令', 'Your command': '你嘅指令', Options: '選項', 'Where will it run?': '喺邊度運行？',
    'Copy the command': '複製指令', 'Open full size': '睇原大', Close: '關閉', Previous: '上一張', 'Check the website fonts': '檢查網站字型',
  });

  // ---------- Messages: five funny levels per language, same facts at every level ----------
  const M = (id, en, yue) => Site.message(id, { en, yue });
  M('copy.ok', ['Command copied.', 'Command copied to the clipboard.', 'Copied. Paste it into your terminal.', 'Copied! Your terminal is waiting.', 'Copied! Go on, paste it, the terminal is lonely.'],
    ['已複製指令。', '指令已複製到剪貼簿。', '複製咗，貼落終端機啦。', '複製咗！終端機等緊你。', '複製咗！快啲貼，終端機好寂寞。']);
  M('copy.fail', ['Copy failed. Select the command and copy it by hand.', 'Could not copy. Select the text and copy it yourself.', 'The clipboard said no. Select the text and copy it yourself.', 'Clipboard refused. Grab the text by hand instead.', 'The clipboard is on strike. Select the text and copy it by hand.'],
    ['複製失敗，請自己揀選文字複製。', '複製唔到，請自己揀選文字。', '剪貼簿唔肯，請自己揀選文字複製。', '剪貼簿拒絕咗，自己複製啦。', '剪貼簿罷工，請自己揀選複製。']);
  M('pdf.open', ['Opening the print dialog. Choose Save as PDF.', 'Opening the print dialog. Pick Save as PDF as the printer.', 'Print dialog coming up. Pick Save as PDF to keep a copy.', 'Here comes the print dialog. Save as PDF and you are done.', 'Print dialog, assemble! Pick Save as PDF.'],
    ['打開列印視窗，請揀「另存為 PDF」。', '打開列印視窗，印表機揀「另存為 PDF」。', '列印視窗嚟緊，揀「另存為 PDF」留個副本。', '列印視窗嚟喇，另存為 PDF 就搞掂。', '列印視窗出動！揀「另存為 PDF」。']);
  M('pdf.go', ['Opening the printable edition.', 'Opening the printable edition of the whole website.', 'Taking you to the printable edition.', 'Off to the printable edition we go.', 'Warping to the printable edition.'],
    ['打開列印版。', '打開成個網站嘅列印版。', '帶你去列印版。', '去列印版喇。', '瞬間轉移去列印版。']);
  M('status.ok', ['Status updated from GitHub.', 'Status updated from GitHub at {time}.', 'Fresh status from GitHub, {time}.', 'GitHub checked in at {time}. All lamps updated.', 'Lamps refreshed at {time}. GitHub says hi.'],
    ['已從 GitHub 更新狀態。', '{time} 已從 GitHub 更新狀態。', '{time} GitHub 最新狀態。', '{time} 問過 GitHub，燈全部更新咗。', '{time} 燈已更新，GitHub 同你打招呼。']);
  M('status.fail', ['GitHub could not be reached. The last known status is shown.', 'GitHub could not be reached ({why}). Showing the last known status.', 'No answer from GitHub ({why}). These lamps show the last known status.', 'GitHub did not pick up ({why}). Last known status shown.', 'GitHub is ghosting us ({why}). Last known lamps stay on.'],
    ['連唔到 GitHub，顯示最後已知狀態。', '連唔到 GitHub（{why}），顯示最後已知狀態。', 'GitHub 冇回應（{why}），燈顯示最後已知狀態。', 'GitHub 冇聽電話（{why}），顯示最後已知狀態。', 'GitHub 唔覆我哋（{why}），燈保持最後狀態。']);
  M('status.rate', ['Checks paused until {time} to stay within GitHub limits.', 'Paused until {time}: only {left} GitHub requests are left this hour.', 'Taking a break until {time}; GitHub allows only {left} more requests this hour.', 'Pausing until {time} so GitHub does not cut us off ({left} requests left).', 'Cooling down until {time}. GitHub left us {left} requests.'],
    ['為咗唔超出 GitHub 限制，暫停到 {time}。', '暫停到 {time}：今個鐘只剩 {left} 個 GitHub 請求。', '休息到 {time}，GitHub 今個鐘只准多 {left} 個請求。', '暫停到 {time}，免得 GitHub 截斷（剩 {left} 個請求）。', '冷靜到 {time}，GitHub 只留低 {left} 個請求。']);
  M('status.auto', ['Automatic checks are {state}.', 'Checking every minute is now {state}.', 'Minute checks {state}.', 'Automatic checks: {state}.', 'Minute-by-minute watch: {state}.'],
    ['自動檢查{state}。', '每分鐘檢查而家{state}。', '每分鐘檢查{state}。', '自動檢查：{state}。', '逐分鐘監察：{state}。']);
  M('fonts.ok', ['All {n} font weights loaded from this website.', 'Fonts checked: all {n} weights loaded from this website, none from elsewhere.', 'All {n} font weights are here, served by this website.', 'Font check passed: {n} of {n} weights loaded locally.', 'Fonts all present and correct: {n} of {n}, home grown.'],
    ['全部 {n} 個字重已由本網站載入。', '字型檢查：全部 {n} 個字重由本網站載入。', '全部 {n} 個字重都喺度，由本網站提供。', '字型檢查通過：{n}/{n} 個字重喺本地載入。', '字型齊晒：{n}/{n}，自家出品。']);
  M('fonts.bad', ['Font check failed: {list} did not load.', 'Font check failed: {list} did not load, so the browser used a fallback.', 'Some fonts are missing: {list}. A fallback font is showing.', 'Font trouble: {list} did not load. You are seeing a stand-in font.', 'Fonts went missing: {list}. A stunt double is filling in.'],
    ['字型檢查失敗：{list} 冇載入。', '字型檢查失敗：{list} 冇載入，瀏覽器用咗後備字型。', '有啲字型唔見咗：{list}，而家顯示後備字型。', '字型有問題：{list} 冇載入，你見到嘅係替身字型。', '字型走失咗：{list}，替身頂住先。']);
  M('setup.invalid', ['Check the highlighted option: {what}', 'One option needs a fix: {what}', 'Almost there. Fix this first: {what}', 'Hold on, one thing to fix: {what}', 'Nearly! The setup builder needs: {what}'],
    ['請檢查標示嘅選項：{what}', '有一個選項要改：{what}', '差少少，先改呢樣：{what}', '等等，有樣嘢要改：{what}', '就嚟得！設定需要：{what}']);
  M('gallery.none', ['No picture matches.', 'No picture matches this search.', 'No picture fits that search.', 'Nothing in the gallery matches that.', 'The gallery looked everywhere. Nothing matches.'],
    ['冇圖片符合。', '冇圖片符合呢個搜尋。', '冇圖片啱呢個搜尋。', '相簿入面冇嘢符合。', '相簿搵勻晒，都冇符合嘅。']);

  // ---------- Small helpers ----------
  const fmtTime = (d) => new Date(d).toLocaleString([], { dateStyle: 'medium', timeStyle: 'short' });
  const clock = (d) => new Date(d).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', hour12: false });
  const mb = (n) => (n >= 1073741824 ? `${(n / 1073741824).toFixed(2)} GB` : `${(n / 1048576).toFixed(1)} MB`);
  const slug = (s) => s.toLowerCase().replace(/^\d+\s*/, '').replace(/[^a-z0-9]+/g, '-').replace(/^-|-$/g, '');
  function refreshSearch(filter) { const w = $(`main .searchwrap[data-filter="${filter}"]`); if (w && w._search) w._search.refresh(); }
  function pressGroup(btns, on, attr = 'aria-pressed') { btns.forEach((b) => { b.classList.toggle('on', b === on); b.setAttribute(attr, String(b === on)); }); }

  async function copyText(text) {
    try { await navigator.clipboard.writeText(text); Site.notify('copy.ok', {}, 'copy'); return true; } catch { /* fall back */ }
    const ta = h('textarea', { style: { position: 'fixed', opacity: '0' } }, text); document.body.append(ta); ta.select();
    let ok = false; try { ok = document.execCommand('copy'); } catch { ok = false; }
    ta.remove(); Site.notify(ok ? 'copy.ok' : 'copy.fail', {}, ok ? 'copy' : 'warning'); return ok;
  }
  document.addEventListener('click', (e) => {
    const k = e.target.closest('.copykey'); if (!k) return;
    const code = $('code', k.closest('.cmdline')); if (code) copyText(code.textContent.trim());
  });
  document.addEventListener('click', (e) => {
    const b = e.target.closest('[data-opensettings]'); if (!b) return;
    e.preventDefault(); Site.settings(b.dataset.opensettings || undefined);
  });

  // ---------- GitHub releases, shared by Home, Download and the printable edition ----------
  let relPromise = null;
  function releases() {
    if (relPromise) return relPromise;
    relPromise = (async () => {
      try { const c = JSON.parse(sessionStorage.getItem('man-rels') || 'null'); if (c && Date.now() - c.at < 300000) return c.data; } catch { /* no cache */ }
      const r = await fetch(`${API}/releases?per_page=50`, { headers: { Accept: 'application/vnd.github+json' } });
      if (!r.ok) throw new Error(`HTTP ${r.status}`);
      const data = (await r.json()).filter((x) => !x.draft).map((x) => ({ tag: x.tag_name, name: x.name, url: x.html_url, at: x.published_at, pre: x.prerelease,
        assets: x.assets.filter((a) => a.state === 'uploaded').map((a) => ({ name: a.name, size: a.size, url: a.browser_download_url })) }));
      try { sessionStorage.setItem('man-rels', JSON.stringify({ at: Date.now(), data })); } catch { /* private mode */ }
      return data;
    })();
    return relPromise;
  }
  const lineOf = (rels, prefix) => rels.filter((x) => x.tag.startsWith(`${prefix}-v`) && !x.pre);
  const verOf = (tag) => (tag.match(/-v(\d+(?:\.\d+)*)/) || [])[1] || '';

  // Server and deployment release lines on the Download page (and in the printable edition).
  async function fillLines() {
    const lines = $$('.relline[data-rline]'); if (!lines.length) return;
    let rels = null;
    try { rels = await releases(); } catch { rels = null; }
    for (const sec of lines) {
      const status = $('[data-rlstatus]', sec); const prefix = sec.dataset.rline;
      const list = rels ? lineOf(rels, prefix) : [];
      if (!rels) { status.className = 'tag err'; status.replaceChildren(ic('warning', 14), 'GitHub could not be reached. The files open the releases page.'); }
      if (!list.length) {
        if (rels) { status.className = 'tag'; status.replaceChildren(h('span.lamp.on.amber'), 'Coming soon'); }
        $$('.frow', sec).forEach((row) => { const a = $('.fget', row); a.setAttribute('aria-disabled', 'true'); a.removeAttribute('href'); a.tabIndex = -1; $('.fsize', row).textContent = rels ? 'Coming soon' : 'Unknown'; });
        continue;
      }
      const rel = list[0]; const ver = verOf(rel.tag);
      status.className = 'tag ok'; status.replaceChildren(h('span.lamp.on'), `Released: ${rel.name || rel.tag}`);
      $('[data-rlver]', sec).textContent = ver || rel.tag; $('[data-rldate]', sec).textContent = fmtTime(rel.at);
      const notes = $('[data-rlnotes]', sec); notes.href = rel.url; notes.hidden = false;
      const pull = $('[data-rlcmd="pull"]', sec); if (pull && ver) pull.textContent = `docker pull ghcr.io/ding-ding-projects/material-aws-nuke-server:${ver}`;
      $$('.frow', sec).forEach((row) => {
        const a = $('.fget', row); const asset = rel.assets.find((x) => x.name.endsWith(row.dataset.rf));
        if (asset) { a.href = asset.url; a.removeAttribute('aria-disabled'); a.tabIndex = 0; a.setAttribute('aria-label', `Download ${asset.name}, ${mb(asset.size)}`); $('.fsize', row).textContent = `${asset.name} (${mb(asset.size)})`; }
        else { a.href = rel.url; a.removeAttribute('aria-disabled'); a.tabIndex = 0; $('.fsize', row).textContent = 'Not in this release. The key opens the release page.'; }
      });
      const extra = $('[data-rlextra]', sec); const sums = rel.assets.find((x) => x.name === 'SHA256SUMS');
      if (extra) extra.replaceChildren(sums ? h('a.btn.tonal.small', { href: sums.url }, ic('check', 16), 'SHA256SUMS') : h('span.small.muted', 'This release has no SHA256SUMS file.'));
    }
  }
  if (page === 'download' || page === 'print') fillLines();

  // Home: a direct download key, only when a verified installer for this computer is published.
  if (page === 'home') {
    (async () => {
      let rels; try { rels = await releases(); } catch { return; }
      const desk = lineOf(rels, 'desktop'); if (!desk.length) return;
      const ua = navigator.userAgent; const arm = /arm64|aarch64/i.test(ua);
      const plat = /Windows/i.test(ua) ? 'Windows' : /Mac OS X|Macintosh/i.test(ua) && !/iPhone|iPad/i.test(ua) ? 'macOS' : /Linux/i.test(ua) && !/Android/i.test(ua) ? 'Linux' : '';
      if (!plat) return;
      const want = { Windows: [arm ? '-setup-arm64.exe' : '-setup-x64.exe'], macOS: ['.dmg'], Linux: [arm ? '-arm64.AppImage' : '.AppImage'] }[plat];
      let hit = null;
      for (const rel of desk) { const a = rel.assets.find((x) => want.some((w) => x.name.endsWith(w)) && (plat !== 'Linux' || arm || !/arm64/i.test(x.name))); if (a) { hit = { rel, a }; break; } }
      if (!hit) return;
      const ver = verOf(hit.rel.tag);
      const btn = h('a.btn.huge.homedl', { href: hit.a.url, 'aria-label': `Download Material aws-nuke ${ver} for ${plat}, ${hit.a.name}, ${mb(hit.a.size)}` },
        ic('check', 20), h('span', `Download ${ver} for ${plat}`, h('small', `${hit.a.name.split('.').pop() === 'exe' ? 'Installer' : hit.a.name.split('.').pop()} · ${mb(hit.a.size)}`)));
      const row = $('main .hero .row'); if (row) row.prepend(btn);
    })();
  }

  // ---------- Features page: a link from every card to its article ----------
  const ARTICLES = [
    ['device-code-sign-in', 'Device code sign-in'], ['access-key-form', 'Access key form'], ['aws-cli-installed-for-you', 'AWS CLI installed for you'], ['locked-until-signed-in', 'Locked until signed in'],
    ['config-studio', 'Config studio'], ['resource-types', 'Resource types'], ['filters-and-presets', 'Filters and presets'], ['account-state-profiles', 'Account state profiles'], ['dependencies-first', 'Dependencies first'],
    ['hold-to-confirm', 'Hold to confirm'], ['cut-the-wires', 'Cut the wires'], ['two-keys-and-a-slider', 'Two keys and a slider'], ['launch-code', 'Launch code'],
    ['dry-run-by-default', 'Dry run by default'], ['battlefield-view', 'Battlefield view'], ['stay-with-the-run', 'Stay with the run'], ['full-nuke-mode', 'Full nuke mode'],
    ['search-bars-everywhere', 'Search bars everywhere'], ['regex-builder', 'Regex builder'], ['command-palette', 'Command palette'], ['guided-tour', 'Guided tour'],
    ['desktop-app', 'Desktop app'], ['web-app-in-a-container', 'Web app in a container'], ['appliance-image', 'Appliance image'], ['azure-and-google-cloud', 'Azure and Google Cloud'],
  ];
  const ART = new Set(ARTICLES.map((a) => a[0]));
  if (page === 'features') {
    $$('#featurelist .card h3').forEach((t) => {
      const s = slug(t.textContent); if (!ART.has(s)) return;
      t.closest('.card').append(h('a.artlink.small', { href: `articles.html#art-${s}` }, ic('book', 14), 'Read the article'));
    });
  }

  // ---------- Commands, settings and menu items ----------
  const go = (u) => { location.href = u; };
  for (const [id, t, s, icon, u] of [
    ['open-articles', 'Feature articles', 'One article for every feature', 'book', 'articles.html'],
    ['open-completeness', 'Completeness', 'What this website carries and what is in progress', 'list', 'completeness.html'],
    ['open-gallery', 'Gallery', 'Pictures of the app and this website', 'eye', 'gallery.html'],
    ['open-status', 'Project status', 'Builds, releases and issues, live from GitHub', 'bolt', 'status.html'],
    ['open-print', 'Printable edition', 'The whole website on one printable page', 'print', 'print.html'],
    ['open-setup', 'One-command setup', 'Build the setup command for your computer', 'box', 'docs.html#setup'],
  ]) Site.command({ id, g: 'Pages', t, s, icon, run: () => go(u), keys: `${s} page open` });
  for (const [s, t] of ARTICLES) Site.command({ id: `art-${s}`, g: 'Feature articles', t, s: 'Feature article', icon: 'book', run: () => go(`articles.html#art-${s}`), keys: 'article help how to' });

  function downloadPdf() {
    if (page === 'print') { Site.notify('pdf.open', {}, 'print'); setTimeout(() => window.print(), 300); return; }
    Site.notify('pdf.go', {}, 'print'); setTimeout(() => go('print.html#print'), 250);
  }
  Site.command({ id: 'pdf-edition', g: 'Tools', t: 'Download as PDF', s: 'The printable edition of the whole website, then the print dialog', icon: 'print', run: downloadPdf, shortcut: ['Alt', 'P'], keys: 'pdf print save offline phone' });
  Site.command({ id: 'font-check', g: 'Tools', t: 'Check the website fonts', s: 'Confirms every font weight loaded from this website', icon: 'check', run: () => fontCheck(true), keys: 'font typeface inter mono grotesk' });

  const segs = (opts, cur, set) => h('div.segs', { role: 'radiogroup' }, opts.map(([v, l]) => h(`button.chip${v === cur ? '.on' : ''}`, { type: 'button', role: 'radio', 'aria-checked': String(v === cur), onclick: () => set(v) }, l)));
  Site.setting({ id: 'printSize', cat: 'look', key: 'printSize', t: 'Printable edition page size', d: 'Phone-size pages or normal paper for the PDF edition.',
    explain: 'Sets the page size used when you print the printable edition or save it as a PDF. Phone pages are about 108 by 192 millimetres, so the PDF reads well on a phone without zooming. Paper pages use the paper size chosen in your print dialog. Other pages always print on normal paper.',
    keys: 'pdf print phone paper size', fmt: (v) => (v === 'phone' ? 'Phone pages' : 'Paper pages'),
    control: () => segs([['phone', 'Phone'], ['paper', 'Paper']], S.printSize, (v) => Site.set('printSize', v)) });
  Site.setting({ id: 'statusAuto', cat: 'schedule', key: 'statusAuto', t: 'Check project status every minute', d: 'The status page asks GitHub again every 60 seconds.',
    explain: 'While the status page is open and visible, it asks GitHub for new results every 60 seconds and counts down to the next check. Turn it off to check only when you press Check now. Checks pause by themselves before GitHub\'s hourly limit for visitors runs out.',
    keys: 'status refresh github minute auto', fmt: (v) => (v ? 'On' : 'Off'), control: () => Site.lever('', S.statusAuto, (v) => Site.set('statusAuto', v)) });
  Site.setting({ id: 'fontCheck', cat: 'help', t: 'Check the website fonts', d: 'Confirms every font weight this website uses loaded from the website itself.',
    explain: 'The website carries its own copies of Inter, JetBrains Mono and Space Grotesk, so it never asks a font service for anything. This check asks your browser to load each weight the design uses and reports any that fell back to a different font.',
    keys: 'font typeface check', control: () => h('button.btn.tonal.small', { type: 'button', onclick: () => fontCheck(true) }, ic('check', 16), 'Check') });

  Site.menu((el) => {
    const out = [{ group: 'content', t: 'Download as PDF', icon: 'print', run: downloadPdf, shortcut: ['Alt', 'P'] }];
    const art = el.closest('.art');
    if (art) out.push({ group: 'content', t: 'Copy link to this article', icon: 'link', run: () => copyText(`${location.origin}${location.pathname}#${art.id}`) });
    const cmd = el.closest('.cmdline');
    if (cmd) out.push({ group: 'content', t: 'Copy the command', icon: 'copy', run: () => copyText($('code', cmd).textContent.trim()) });
    const shot = el.closest('.shot');
    if (shot) out.push({ group: 'content', t: 'Open full size', icon: 'expand', run: () => $('.shotbtn', shot).click() });
    const row = el.closest('#comptable tbody tr');
    if (row) out.push({ group: 'content', t: 'Copy link to this row', icon: 'link', run: () => copyText(`${location.origin}${location.pathname}#${row.id}`) });
    return out;
  });

  // ---------- Fonts: checked in the running page, not from configuration ----------
  async function fontCheck(loud) {
    const want = [['Inter', [400, 500, 600, 700, 800]], ['JetBrains Mono', [500, 700, 800]], ['Space Grotesk', [600, 700]]];
    const bad = []; let n = 0;
    for (const [fam, ws] of want) for (const w of ws) {
      n++;
      try { const got = await document.fonts.load(`${w} 16px "${fam}"`, 'Aa'); if (!got.length || got.some((f) => f.status !== 'loaded') || !document.fonts.check(`${w} 16px "${fam}"`)) bad.push(`${fam} ${w}`); } catch { bad.push(`${fam} ${w}`); }
    }
    if (!/^\s*"?Inter/i.test(getComputedStyle(document.body).fontFamily)) bad.push('body text family');
    document.documentElement.dataset.fonts = bad.length ? 'fallback' : 'ok';
    if (loud) Site.notify(bad.length ? 'fonts.bad' : 'fonts.ok', { n, list: bad.join(', ') }, bad.length ? 'warning' : 'check');
    return { ok: !bad.length, bad, n };
  }
  window.addEventListener('load', () => setTimeout(() => fontCheck(false), 400));

  // ---------- Feature articles ----------
  if (page === 'articles') {
    const arts = $$('#artlist .art'); const toc = $$('#arttoc a'); const none = $('[data-artnone]'); const count = $('[data-artcount]');
    const sync = () => {
      let shown = 0;
      for (const a of toc) { const t = document.getElementById(a.getAttribute('href').slice(1)); const vis = t && !t.hidden && !t.closest('.artcat').hidden; a.hidden = !vis; if (vis) shown++; }
      $$('#arttoc .tocgrp').forEach((g) => { g.hidden = !$$('a', g).some((a) => !a.hidden); });
      $$('#artlist .artcat').forEach((c) => { if (!c.dataset.chiphide) c.classList.toggle('empty', !$$('.art', c).some((a) => !a.hidden)); });
      if (count) count.textContent = String(shown).padStart(2, '0');
      if (none) none.hidden = shown > 0;
    };
    new MutationObserver(sync).observe($('#artlist'), { attributes: true, subtree: true, attributeFilter: ['hidden'] });
    sync();
    if (location.hash) { const t = document.getElementById(decodeURIComponent(location.hash.slice(1))); if (t) setTimeout(() => Site.flash(t), 500); }
    window.addEventListener('hashchange', () => { const t = document.getElementById(decodeURIComponent(location.hash.slice(1))); if (t) Site.flash(t); });
    if (arts.length !== ARTICLES.length) console.warn(`feature articles: ${arts.length} on the page, ${ARTICLES.length} expected`);
  }

  // ---------- Completeness list ----------
  if (page === 'completeness') {
    const rows = $$('#comptable tbody tr'); const filter = '#comptable tbody tr';
    const done = rows.filter((r) => r.dataset.status === 'done').length;
    const seg = (sel, v) => { const el = $(sel); if (el) el.textContent = String(v).padStart(2, '0'); };
    seg('[data-compdone]', done); seg('[data-compprog]', rows.length - done); seg('[data-comptotal]', rows.length);
    const fill = $('[data-compfill]'); if (fill) fill.style.width = `${(100 * done / Math.max(1, rows.length)).toFixed(1)}%`;
    const chips = $$('[data-compstatus]'); const sel = $('[data-compcat]'); const none = $('[data-compnone]');
    const apply = () => {
      rows.forEach((r) => { const ok = (S.compStatus === 'all' || r.dataset.status === S.compStatus) && (!S.compCat || r.dataset.cat === S.compCat); if (ok) delete r.dataset.hideBy; else r.dataset.hideBy = '1'; });
      pressGroup(chips, chips.find((c) => c.dataset.compstatus === S.compStatus) || chips[0]);
      if (sel) sel.value = S.compCat;
      refreshSearch(filter);
      if (none) none.hidden = rows.some((r) => !r.hidden);
    };
    chips.forEach((c) => c.addEventListener('click', () => { Site.set('compStatus', c.dataset.compstatus); apply(); }));
    if (sel) sel.addEventListener('change', () => { Site.set('compCat', sel.value); apply(); });
    const inp = $(`main .searchwrap[data-filter="${filter}"] input`); if (inp) inp.addEventListener('input', () => setTimeout(() => { if (none) none.hidden = rows.some((r) => !r.hidden); }));
    setTimeout(apply, 0);
    if (location.hash) { const t = document.getElementById(decodeURIComponent(location.hash.slice(1))); if (t) setTimeout(() => Site.flash(t), 500); }
  }

  // ---------- Gallery with a lightbox ----------
  if (page === 'gallery') {
    const grid = $('#gallerygrid'); const empty = $('[data-galempty]'); const none = $('[data-galnone]'); const filter = '#gallerygrid .shot';
    const chips = $$('[data-galkind]');
    const apply = () => {
      $$('.shot', grid).forEach((f) => { if (S.galKind === 'all' || f.dataset.kind === S.galKind) delete f.dataset.hideBy; else f.dataset.hideBy = '1'; });
      pressGroup(chips, chips.find((c) => c.dataset.galkind === S.galKind) || chips[0]);
      refreshSearch(filter); none.hidden = $$('.shot', grid).some((f) => !f.hidden);
    };
    chips.forEach((c) => c.addEventListener('click', () => { Site.set('galKind', c.dataset.galkind); apply(); }));
    new MutationObserver(() => { none.hidden = $$('.shot', grid).some((f) => !f.hidden); }).observe(grid, { attributes: true, subtree: true, attributeFilter: ['hidden'] });
    // Screenshots made by site/tools/capture_gallery.mjs from real builds, when published.
    fetch('assets/gallery/gallery.json', { cache: 'no-cache' }).then((r) => (r.ok ? r.json() : null)).then((d) => {
      const items = (d && Array.isArray(d.items) ? d.items : []).filter((x) => x && /^[\w./-]+\.(png|jpe?g|webp)$/i.test(x.file || ''));
      if (!items.length) return;
      empty.hidden = true;
      for (const x of items) {
        const src = `assets/gallery/${x.file}`; const cap = `${x.caption || x.file}${x.captured ? ` Captured ${fmtTime(x.captured)}` : ''}${x.build ? `, from ${x.build}` : ''}.`;
        grid.append(h('figure.card.shot', { 'data-kind': x.kind === 'website' ? 'website' : 'app', 'data-search': `${x.title || ''} ${x.caption || ''} ${x.kind || ''}` },
          h('button.shotbtn', { type: 'button', 'data-full': src, 'data-cap': cap }, h('img', { src, alt: x.alt || x.caption || '', loading: 'lazy', width: x.width || null, height: x.height || null })),
          h('figcaption', h('b', x.title || x.file), h('span.small.muted', cap))));
      }
      apply();
    }).catch(() => {});
    grid.addEventListener('click', (e) => { const b = e.target.closest('.shotbtn'); if (b) lightbox(b); });
    setTimeout(apply, 0);
  }
  function lightbox(start) {
    const opener = document.activeElement;
    const list = () => $$('#gallerygrid .shot:not([hidden]) .shotbtn');
    let i = Math.max(0, list().indexOf(start));
    const img = h('img.lbimg', { alt: '' }); const cap = h('p.lbcap'); const pos = h('span.small.mono.muted');
    const show = () => { const b = list()[i]; if (!b) return; img.src = b.dataset.full; img.alt = $('img', b).alt; cap.textContent = b.dataset.cap || ''; pos.textContent = `${i + 1} of ${list().length}`; };
    const step = (d) => { const n = list().length; i = (i + d + n) % n; show(); };
    const close = () => { scrim.remove(); document.removeEventListener('keydown', key, true); opener?.focus?.(); };
    const closeBtn = h('button.iconkey', { type: 'button', 'aria-label': 'Close', onclick: close }, ic('x', 20));
    const box = h('div.lightbox', { role: 'dialog', 'aria-modal': 'true', 'aria-label': 'Picture viewer' },
      h('div.row', Site.dialogTitle('🖼️', 'Gallery'), pos, h('span.grow'), closeBtn),
      h('div.lbstage', h('button.iconkey.lbnav', { type: 'button', 'aria-label': 'Previous', onclick: () => step(-1) }, h('span', { 'aria-hidden': 'true' }, '‹')), img,
        h('button.iconkey.lbnav', { type: 'button', 'aria-label': 'Next', onclick: () => step(1) }, h('span', { 'aria-hidden': 'true' }, '›'))), cap);
    const scrim = h('div.scrim.lbscrim', { onclick: (e) => { if (e.target === scrim) close(); } }, box);
    const key = (e) => {
      if (e.key === 'Escape') { e.preventDefault(); e.stopPropagation(); close(); }
      else if (e.key === 'ArrowLeft') step(-1); else if (e.key === 'ArrowRight') step(1);
      else if (e.key === 'Tab') { const f = $$('button', box); const first = f[0]; const last = f[f.length - 1]; if (e.shiftKey && document.activeElement === first) { e.preventDefault(); last.focus(); } else if (!e.shiftKey && document.activeElement === last) { e.preventDefault(); first.focus(); } }
    };
    document.addEventListener('keydown', key, true);
    document.body.append(scrim); show(); closeBtn.focus();
  }

  // ---------- Live status from GitHub ----------
  if (page === 'status') {
    const PERIOD = 60;
    const cache = (() => { try { return JSON.parse(sessionStorage.getItem('man-status') || '{}'); } catch { return {}; } })();
    let left = null; let resetAt = 0; let pausedUntil = 0; let busy = false; let count = PERIOD;
    const st = $('[data-ststate]'); const cnt = $('[data-stcount]'); const fill = $('[data-stfill]'); const rate = $('[data-strate]');
    async function gh(path) {
      const url = `${API}${path}`; const c = cache[url];
      const r = await fetch(url, { cache: 'no-store', headers: Object.assign({ Accept: 'application/vnd.github+json' }, c && c.etag ? { 'If-None-Match': c.etag } : {}) });
      const l = r.headers.get('x-ratelimit-remaining'); if (l != null) { left = Number(l); resetAt = Number(r.headers.get('x-ratelimit-reset') || 0) * 1000; }
      if (r.status === 304 && c) return c.data;
      const data = await r.json().catch(() => null);
      if (!r.ok) { const e = new Error((data && data.message) || `HTTP ${r.status}`); e.status = r.status; throw e; }
      cache[url] = { etag: r.headers.get('etag'), data };
      try { sessionStorage.setItem('man-status', JSON.stringify(cache)); } catch { /* full or private */ }
      return data;
    }
    const lamp = (status, conclusion) => {
      if (status && status !== 'completed') return ['amber', 'Running', true];
      return ({ success: ['', 'Passed'], failure: ['red', 'Failed'], timed_out: ['red', 'Timed out'], startup_failure: ['red', 'Could not start'], cancelled: ['off', 'Cancelled'], skipped: ['off', 'Skipped'], neutral: ['off', 'Neutral'], stale: ['off', 'Stale'], action_required: ['cyan', 'Waiting for approval'] }[conclusion] || ['off', conclusion || 'Unknown']);
    };
    const lampEl = ([c, , blink]) => h(`span.lamp${c === 'off' ? '' : '.on'}${c && c !== 'off' ? `.${c}` : ''}${blink ? '.blink' : ''}`, { 'aria-hidden': 'true' });
    async function check() {
      if (busy) return; busy = true; count = PERIOD;
      st.className = 'tag'; st.replaceChildren(h('span.lamp.on.amber.blink'), 'Asking GitHub');
      const errors = [];
      const safe = (p) => p.catch((e) => { errors.push(e); return null; });
      const [flows, runs, rels, repo, deps] = await Promise.all([safe(gh('/actions/workflows?per_page=100')), safe(gh('/actions/runs?per_page=60')), safe(gh('/releases?per_page=6')), safe(gh('')), safe(gh('/deployments?environment=github-pages&per_page=1'))]);
      let depState = null; if (deps && deps[0]) depState = await safe(gh(`/deployments/${deps[0].id}/statuses?per_page=1`));
      drawFlows(flows, runs, errors.find((e) => /disabled/i.test(e.message)));
      drawRels(rels); drawRepo(repo); drawPages(deps, depState);
      rate.textContent = left == null ? '--' : String(left).padStart(2, '0');
      const now = Date.now();
      if (errors.length && !flows && !runs && !rels && !repo) { st.className = 'tag err'; st.replaceChildren(ic('warning', 14), 'GitHub could not be reached'); Site.notify('status.fail', { why: errors[0].message }, 'warning'); }
      else { st.className = 'tag ok'; st.replaceChildren(h('span.lamp.on'), errors.length ? 'Partly updated' : 'Live'); Site.notify('status.ok', { time: clock(now) }, 'check'); }
      $('[data-stchecked]').textContent = `Last checked ${fmtTime(now)}.${errors.length ? ` ${errors.length} request${errors.length > 1 ? 's' : ''} failed: ${errors.map((e) => e.message).join('; ')}.` : ''}`;
      if (left != null && left < 10 && resetAt > now) { pausedUntil = resetAt; Site.notify('status.rate', { time: clock(resetAt), left }, 'warning'); }
      busy = false;
    }
    function drawFlows(flows, runs, disabled) {
      const box = $('#stflows'); const empty = $('[data-stflowsempty]');
      if (disabled) { box.replaceChildren(h('article.card.hot', h('h3', 'GitHub Actions is turned off'), h('p.muted', `GitHub says: ${disabled.message}`), h('p.small.muted', 'Builds, tests and website updates cannot run until it is turned back on in the repository settings.'))); return; }
      if (!runs && !flows) return;
      const latest = new Map();
      for (const r of (runs && runs.workflow_runs) || []) if (!latest.has(r.workflow_id)) latest.set(r.workflow_id, r);
      const list = ((flows && flows.workflows) || []).map((w) => ({ w, r: latest.get(w.id) }));
      for (const [id, r] of latest) if (!list.some((x) => x.w.id === id)) list.push({ w: { id, name: r.name, html_url: r.html_url, state: 'active' }, r });
      list.sort((a, b) => (b.r ? Date.parse(b.r.updated_at) : 0) - (a.r ? Date.parse(a.r.updated_at) : 0));
      let pass = 0; let fail = 0; let run = 0;
      box.replaceChildren(...list.map(({ w, r }) => {
        const l = r ? lamp(r.status, r.conclusion) : ['off', w.state === 'active' ? 'No recent runs' : 'Turned off'];
        if (r) { if (r.status !== 'completed') run++; else if (r.conclusion === 'success') pass++; else if (/failure|timed_out/.test(r.conclusion || '')) fail++; }
        return h(`article.card.stflow${l[0] === 'red' ? '.hot' : ''}`, { 'data-search': `${w.name} ${l[1]} ${r ? `${r.head_branch} ${r.event}` : ''}` },
          h('div.row', lampEl(l), h('h3', w.name)),
          h('p', h('b', l[1]), r ? ` on ${r.head_branch}, ${r.event.replace(/_/g, ' ')}` : ''),
          r ? h('p.small.muted', `${r.display_title ? `${r.display_title.slice(0, 80)} · ` : ''}${fmtTime(r.updated_at)}`) : null,
          h('a.small', { href: (r || w).html_url }, 'Open on GitHub'));
      }));
      empty.hidden = list.length > 0;
      $('[data-stsummary]').textContent = `${pass} passing · ${fail} failing · ${run} running`;
      refreshSearch('#stflows .stflow');
    }
    function drawRels(rels) {
      if (!rels) return;
      const box = $('#strels'); const list = rels.filter((x) => !x.draft);
      $('[data-strelsempty]').hidden = list.length > 0;
      box.replaceChildren(...list.map((x, i) => h('article.card', h('div.row', { style: { justifyContent: 'space-between' } }, h('h3', x.name || x.tag_name), h(`span.tag${i ? '' : '.ok'}`, x.prerelease ? 'Pre-release' : i ? 'Earlier' : 'Newest')),
        h('p.small.muted', `${x.tag_name} · ${fmtTime(x.published_at)} · ${x.assets.length} file${x.assets.length === 1 ? '' : 's'}`), h('a.btn.tonal.small', { href: x.html_url }, ic('book', 16), 'Release notes'))));
    }
    function drawRepo(repo) {
      if (!repo) return;
      $('[data-stissues]').textContent = String(repo.open_issues_count).padStart(3, '0');
      $('[data-ststars]').textContent = String(repo.stargazers_count).padStart(3, '0');
      $('[data-stpush]').textContent = `Last push ${fmtTime(repo.pushed_at)} · default branch ${repo.default_branch}`;
    }
    function drawPages(deps, sts) {
      if (!deps) return;
      const l = $('[data-stpageslamp]'); const t = $('[data-stpages]'); const d = $('[data-stpagesdetail]');
      if (!deps.length) { l.className = 'lamp'; t.textContent = 'No deployment recorded'; return; }
      const s = sts && sts[0]; const state = s ? s.state : 'unknown';
      const map = { success: ['lamp on', 'Published'], failure: ['lamp on red', 'Failed'], error: ['lamp on red', 'Error'], in_progress: ['lamp on amber blink', 'Publishing'], queued: ['lamp on amber blink', 'Queued'], pending: ['lamp on amber blink', 'Waiting'], inactive: ['lamp', 'Replaced by a newer deployment'] };
      const [cls, word] = map[state] || ['lamp', state];
      l.className = cls; t.textContent = word;
      d.textContent = `Deployment of ${deps[0].sha.slice(0, 7)} from ${deps[0].ref}, ${fmtTime((s || deps[0]).created_at)}.`;
    }
    const auto = $('[data-stauto]'); auto.checked = S.statusAuto !== false;
    auto.addEventListener('change', () => { Site.set('statusAuto', auto.checked); Site.notify('status.auto', { state: auto.checked ? 'on' : 'off' }); });
    Site.on('change', (k, v) => { if (k === 'statusAuto') auto.checked = !!v; });
    $('[data-strefresh]').addEventListener('click', () => { pausedUntil = 0; check(); });
    setInterval(() => {
      const on = S.statusAuto !== false && !document.hidden && Date.now() > pausedUntil;
      if (on && !busy) count--;
      cnt.textContent = on ? String(Math.max(0, count)).padStart(2, '0') : '--';
      fill.style.width = on ? `${(100 * (PERIOD - count) / PERIOD).toFixed(1)}%` : '0%';
      if (on && count <= 0) check();
    }, 1000);
    check();
  }

  // ---------- Printable edition ----------
  const applyPrintSize = () => { document.documentElement.classList.toggle('pp-paper', S.printSize === 'paper'); $$('[data-pagesize]').forEach((b) => { const on = b.dataset.pagesize === S.printSize; b.classList.toggle('on', on); b.setAttribute('aria-checked', String(on)); }); };
  Site.on('change', (k) => { if (k === 'printSize') applyPrintSize(); });
  if (page === 'print') {
    applyPrintSize();
    $$('[data-pagesize]').forEach((b) => b.addEventListener('click', () => Site.set('printSize', b.dataset.pagesize)));
    $$('[data-printnow]').forEach((b) => b.addEventListener('click', downloadPdf));
    const typesReady = fetch('assets/data/types.json').then((r) => r.json()).then((d) => {
      const by = {}; for (const k of Object.keys(d.types).sort()) (by[d.services[k] || 'other'] = by[d.services[k] || 'other'] || []).push(k);
      $('[data-printtypes]').replaceChildren(...Object.keys(by).sort().map((s) => h('div.typegrp', h('b', s), h('span.small.mono', by[s].join(', ')))));
    }).catch(() => { $('[data-printtypes]').replaceChildren(h('p.small.muted', 'The list of types could not be loaded. See the resource types page.')); });
    if (location.hash === '#print') {
      Promise.all([typesReady, document.fonts.ready]).then(() => setTimeout(() => { history.replaceState(null, '', location.pathname); Site.notify('pdf.open', {}, 'print'); window.print(); }, 600));
    }
  }

  // ---------- One-command setup builder (Docs) ----------
  const wiz = $('[data-setup]');
  if (wiz) {
    let step = 1;
    const opts = Object.assign({ port: 8740, volume: 'material-aws-nuke-data', version: 'latest', arch: 'amd64', disk: '', web: false, restart: true }, S.setupOpts || {});
    const field = (k) => $(`[data-opt="${k}"]`, wiz);
    for (const k of Object.keys(opts)) { const f = field(k); if (!f) continue; if (f.type === 'checkbox') f.checked = !!opts[k]; else f.value = opts[k]; }
    const NEED = { docker: ['port', 'volume', 'version', 'restart'], offline: ['port', 'volume', 'version', 'arch', 'restart'], source: ['port', 'web'], usb: ['version', 'arch', 'disk'] };
    function read() {
      for (const k of Object.keys(opts)) { const f = field(k); if (f) opts[k] = f.type === 'checkbox' ? f.checked : f.value.trim(); }
      Site.set('setupOpts', Object.assign({}, opts), true);
    }
    function problems() {
      const p = []; const need = NEED[S.setupWay];
      if (need.includes('port') && !(Number(opts.port) >= 1 && Number(opts.port) <= 65535 && /^\d+$/.test(String(opts.port)))) p.push(['port', 'The port must be a whole number from 1 to 65535.']);
      if (need.includes('volume') && !/^[A-Za-z0-9][A-Za-z0-9_.-]{1,63}$/.test(opts.volume)) p.push(['volume', 'The data name may use letters, digits, dots, dashes and underscores.']);
      if (need.includes('version') && !/^(latest|\d+(\.\d+){0,2})$/.test(opts.version)) p.push(['version', 'The version is latest or a number such as 1.2.0.']);
      if (S.setupWay === 'offline' && opts.version === 'latest') p.push(['version', 'For the offline file, type the version number shown on the download page.']);
      if (S.setupWay === 'usb' && opts.version === 'latest') p.push(['version', 'For the appliance image, type the version number shown on the download page.']);
      if (need.includes('disk') && !/^\/dev\/(sd[a-z]|nvme\d+n\d+|mmcblk\d+|disk\d+|rdisk\d+)$/.test(opts.disk)) p.push(['disk', 'Type the whole disk, such as /dev/sdb or /dev/disk4, not a partition.']);
      return p;
    }
    const ps = () => S.setupShell === 'pwsh';
    function command() {
      const port = Number(opts.port); const tag = opts.version; const img = `ghcr.io/ding-ding-projects/material-aws-nuke-server:${tag}`;
      const url = `http://localhost:${port}`;
      const wait = ps() ? `; do { Start-Sleep 2 } until ((Invoke-WebRequest -UseBasicParsing ${url}/ -ErrorAction SilentlyContinue).StatusCode -eq 200); "Ready: ${url}"`
        : ` && until curl -fsS -o /dev/null ${url}/; do sleep 2; done && echo "Ready: ${url}"`;
      const and = ps() ? '; ' : ' && ';
      const run = `docker run -d --name material-aws-nuke${opts.restart ? ' --restart unless-stopped' : ''} -p ${port}:8740 -v ${opts.volume}:/data ${img}`;
      if (S.setupWay === 'docker') return `${run}${wait}`;
      if (S.setupWay === 'offline') return `docker load -i material-aws-nuke-server-${tag}-docker-${opts.arch}.tar.gz${and}${run}${wait}`;
      if (S.setupWay === 'source') {
        const bin = ps() ? 'desktop/resources/bin/aws-nuke.exe' : 'desktop/resources/bin/aws-nuke';
        const start = opts.web ? (ps() ? `$env:PORT=${port}; npm run web` : `PORT=${port} npm run web`) : 'npm start';
        return ['git clone https://github.com/Ding-Ding-Projects/material-aws-nuke', 'cd material-aws-nuke', `go build -o ${bin} .`, 'cd desktop', 'npm install', start].join(and);
      }
      const file = `material-aws-nuke-appliance-${tag}-${opts.arch === 'arm64' ? 'arm64' : 'x86_64'}.img.xz`;
      return `xz -dc ${file} | sudo dd of=${opts.disk} bs=4M conv=fsync status=progress && sync && echo "Done. Boot the machine from ${opts.disk.replace('/dev/', '')}."`;
    }
    function review() {
      const way = { docker: 'Server with Docker', offline: 'Server from the offline file', source: 'From source on this computer', usb: 'Appliance image on a disk' }[S.setupWay];
      const items = [`Way: ${way}`, `Terminal: ${ps() ? 'Windows PowerShell' : 'Linux and macOS'}`];
      const need = NEED[S.setupWay];
      if (need.includes('port')) items.push(`Address: http://localhost:${opts.port}`);
      if (need.includes('volume')) items.push(`Data kept in the Docker volume ${opts.volume}`);
      if (need.includes('version')) items.push(`Version: ${opts.version}`);
      if (need.includes('arch')) items.push(`Processor: ${opts.arch}`);
      if (need.includes('restart')) items.push(opts.restart ? 'Starts again after a reboot' : 'Does not start after a reboot');
      if (need.includes('web')) items.push(opts.web ? 'Opens in your browser' : 'Opens in its own window');
      if (need.includes('disk')) items.push(`Erases and writes ${opts.disk}`);
      $('[data-review]', wiz).replaceChildren(...items.map((x) => h('li', x)));
      $('[data-setupcmd]', wiz).textContent = command();
      const note = {
        docker: 'Needs the server release (see the download page). When it prints Ready, open the address and create the first user. Running it again keeps your data in the same volume.',
        offline: 'Run it in the folder that holds the downloaded file. When it prints Ready, open the address and create the first user.',
        source: 'Works today. The first start can take a few minutes while it downloads what it needs.',
        usb: 'Everything on the disk is erased. Check the disk name twice; this cannot be undone. Run it in the folder that holds the downloaded image.',
      }[S.setupWay];
      $('[data-setupnote]', wiz).textContent = note;
      if (S.setupWay === 'usb' && ps()) $('[data-setupnote]', wiz).textContent = 'Writing an image needs Linux or macOS. On Windows, use a disk imaging tool such as Raspberry Pi Imager or balenaEtcher with the same file.';
    }
    function draw() {
      $$('[data-step]', wiz).forEach((s) => { s.hidden = Number(s.dataset.step) !== step; });
      $$('[data-stepdot]', wiz).forEach((d) => { const n = Number(d.dataset.stepdot); d.classList.toggle('on', n === step); d.classList.toggle('done', n < step); if (n === step) d.setAttribute('aria-current', 'step'); else d.removeAttribute('aria-current'); });
      $$('[data-way]', wiz).forEach((b) => { const on = b.dataset.way === S.setupWay; b.classList.toggle('on', on); b.setAttribute('aria-checked', String(on)); });
      $$('[data-shell]', wiz).forEach((b) => { const on = b.dataset.shell === S.setupShell; b.classList.toggle('on', on); b.setAttribute('aria-checked', String(on)); });
      $$('[data-for]', wiz).forEach((l) => { l.hidden = !NEED[S.setupWay].includes(l.dataset.for); });
      $('[data-setupback]', wiz).hidden = step === 1;
      const next = $('[data-setupnext]', wiz); next.textContent = step === 3 ? 'Copy the command' : 'Next';
      if (step === 3) review();
    }
    $$('[data-way]', wiz).forEach((b) => b.addEventListener('click', () => { Site.set('setupWay', b.dataset.way, true); draw(); }));
    $$('[data-shell]', wiz).forEach((b) => b.addEventListener('click', () => { Site.set('setupShell', b.dataset.shell, true); draw(); }));
    $$('[data-opt]', wiz).forEach((f) => f.addEventListener('input', () => { f.removeAttribute('aria-invalid'); $('[data-setuperr]', wiz).textContent = ''; }));
    $('[data-setupback]', wiz).addEventListener('click', () => { step = Math.max(1, step - 1); draw(); });
    $('[data-setupnext]', wiz).addEventListener('click', () => {
      if (step === 3) { copyText($('[data-setupcmd]', wiz).textContent); return; }
      if (step === 2) {
        read(); const p = problems();
        $$('[data-opt]', wiz).forEach((f) => f.removeAttribute('aria-invalid'));
        if (p.length) { p.forEach(([k]) => field(k).setAttribute('aria-invalid', 'true')); $('[data-setuperr]', wiz).textContent = p.map((x) => x[1]).join(' '); field(p[0][0]).focus(); Site.notify('setup.invalid', { what: p[0][1] }, 'warning'); return; }
      }
      step++; draw();
      const first = $$(`[data-step="${step}"] input, [data-step="${step}"] select`, wiz).find((f) => f.offsetParent && f.type !== 'checkbox') || $(`[data-step="${step}"] h3`, wiz);
      first?.focus?.();
    });
    $$('[data-step] h3', wiz).forEach((t) => { t.tabIndex = -1; });
    draw();
  }

  // Animations off: stop the blinking lamps this module adds.
  if (still()) document.documentElement.classList.add('nolampblink');
})();
