/* Records, history and messages for the Material aws-nuke website.
   - Notification centre: a bell in the top bar that keeps every message the site showed.
   - Local history: pages visited, settings changed (with undo), demo runs, searches, exports and imports.
   - Export and import of this browser's site data as JSON or CSV, checked before anything changes.
   - Bulk selection in every list here.
   - A job queue: a job that has to wait behind another one queues instead of greying out.
   - The changelog page, built live from the GitHub commit list, plus desktop releases.
   - The site version and last update time on the home page.
   - The GitHub Actions drumroll, dim sum code names and a safe Markdown renderer.
   Everything stays in this browser. Nothing is sent anywhere except read-only GitHub API requests. */
(() => {
  'use strict';
  const Site = window.Site;
  if (!Site) return;
  const { h, $, $$, S } = Site;
  const page = document.body.dataset.page || '';
  const root = document.documentElement;
  const REPO = 'Ding-Ding-Projects/material-aws-nuke';
  const API = `https://api.github.com/repos/${REPO}`;
  const GH = `https://github.com/${REPO}`;
  const LS = { notes: 'uh-records-notes', hist: 'uh-records-history', queue: 'uh-records-queue', running: 'uh-records-running', cl: 'uh-records-changelog', trash: 'uh-records-trash', drum: 'uh-records-drum' };
  const SS_PROV = 'uh-records-provenance';
  const NOTE_CAP = 200;

  // ---------- Small helpers ----------
  const load = (k, d) => { try { const v = JSON.parse(localStorage.getItem(k)); return v == null ? d : v; } catch { return d; } };
  const store = (k, v) => { try { localStorage.setItem(k, JSON.stringify(v)); return true; } catch { return false; } };
  const uid = () => Date.now().toString(36) + Math.random().toString(36).slice(2, 8);
  const still = () => root.classList.contains('still') || matchMedia('(prefers-reduced-motion: reduce)').matches || S.lowStim === true || root.classList.contains('lowstim');
  const T = (s) => Site.t(s);
  const notify = (id, vars, kind) => Site.notify(id, vars || {}, kind || 'check');
  const scrub = (s) => String(s || '').replace(/gh[pousr]_[A-Za-z0-9]{10,}/g, '[hidden]').replace(/github_pat_[A-Za-z0-9_]{10,}/g, '[hidden]').replace(/[\w.+-]+@[\w-]+\.[\w.-]+/g, '[email hidden]').replace(/\b\d{1,3}(?:\.\d{1,3}){3}\b/g, '[address hidden]').replace(/\b(?:[0-9a-f]{1,4}:){4,7}[0-9a-f]{1,4}\b/gi, '[address hidden]');
  const ICON = {
    bell: '<path d="M6 8a6 6 0 0 1 12 0c0 7 3 9 3 9H3s3-2 3-9"/><path d="M10.3 21a1.9 1.9 0 0 0 3.4 0"/>',
    trash: '<path d="M3 6h18M8 6V4h8v2M6 6l1 14h10l1-14"/>',
    download: '<path d="M12 3v12"/><path d="m7 10 5 5 5-5"/><path d="M5 21h14"/>',
    upload: '<path d="M12 17V5"/><path d="m7 10 5-5 5 5"/><path d="M5 21h14"/>',
    undo: '<path d="M9 14 4 9l5-5"/><path d="M4 9h11a5 5 0 0 1 0 10h-3"/>',
    queue: '<path d="M3 6h12M3 12h12M3 18h8"/><path d="m16 14 5 4-5 4z"/>',
    calendar: '<rect x="3" y="4" width="18" height="18" rx="2"/><path d="M16 2v4M8 2v4M3 10h18"/>',
    read: '<path d="M4 12l5 5L20 6"/><path d="M2 12l5 5" opacity=".5"/>',
    unread: '<circle cx="12" cy="12" r="5"/>',
    drum: '<ellipse cx="12" cy="9" rx="8" ry="3"/><path d="M4 9v7c0 1.7 3.6 3 8 3s8-1.3 8-3V9"/><path d="m4 3 7 6M20 3l-7 6"/>',
    sun: '<circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M2 12h2M20 12h2"/>',
    restore: '<path d="M3 3v5h5"/><path d="M3.1 13A9 9 0 1 0 6 5.3L3 8"/>',
    up: '<path d="m6 15 6-6 6 6"/>', down: '<path d="m6 9 6 6 6-6"/>',
  };
  function ic(name, size = 18) {
    if (!ICON[name]) return Site.ic(name, size);
    const s = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
    s.setAttribute('viewBox', '0 0 24 24'); s.setAttribute('fill', 'none'); s.setAttribute('stroke', 'currentColor');
    s.setAttribute('stroke-width', '2'); s.setAttribute('stroke-linecap', 'round'); s.setAttribute('stroke-linejoin', 'round');
    s.setAttribute('aria-hidden', 'true'); s.style.width = s.style.height = `${size}px`;
    s.innerHTML = ICON[name];
    return s;
  }
  // An info key that shows a full explanation, the same way setting rows do.
  function explain(label, text) {
    const box = h('div.explain.recexplain', { hidden: true }, text);
    const key = h('button.infokey', { type: 'button', 'aria-label': `What ${label} does`, 'aria-expanded': 'false', title: `What ${label} does`, onclick: () => { box.hidden = !box.hidden; key.setAttribute('aria-expanded', String(!box.hidden)); } }, Site.ic('info', 14));
    return { key, box };
  }
  const loc = () => (Site.lang() === 'yue' ? 'zh-HK' : undefined);
  const fmtTime = (t) => new Intl.DateTimeFormat(loc(), { hour: '2-digit', minute: '2-digit', second: '2-digit', hourCycle: 'h23' }).format(t);
  const fmtDate = (t) => new Intl.DateTimeFormat(loc(), { year: 'numeric', month: 'short', day: '2-digit' }).format(t);
  const fmtDay = (t) => new Intl.DateTimeFormat(loc(), { weekday: 'long', year: 'numeric', month: 'long', day: 'numeric' }).format(t);
  const fmtFull = (t) => `${fmtDate(t)} ${fmtTime(t)}`;
  const tzName = (() => { try { return Intl.DateTimeFormat().resolvedOptions().timeZone || ''; } catch { return ''; } })();
  function tzLabel(t = Date.now()) {
    let short = '';
    try { short = new Intl.DateTimeFormat(undefined, { timeZoneName: 'short' }).formatToParts(t).find((p) => p.type === 'timeZoneName')?.value || ''; } catch { /* old browser */ }
    if (tzName && short && short !== tzName) return `${short} (${tzName})`;
    return tzName || short || 'your local time';
  }
  const pad = (n) => String(n).padStart(2, '0');
  const isoDay = (t) => { const d = new Date(t); return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`; };
  const stamp = () => { const d = new Date(); return `${isoDay(d).replace(/-/g, '')}-${pad(d.getHours())}${pad(d.getMinutes())}${pad(d.getSeconds())}`; };
  function download(name, text, type) {
    const a = h('a', { href: URL.createObjectURL(new Blob([text], { type: `${type};charset=utf-8` })), download: name });
    document.body.append(a); a.click(); setTimeout(() => { URL.revokeObjectURL(a.href); a.remove(); }, 1000);
  }
  const copy = (s) => (navigator.clipboard ? navigator.clipboard.writeText(s) : Promise.reject(new Error('no clipboard')));
  function seg(opts, val, change, label) {
    return h('div.segs', { role: 'radiogroup', 'aria-label': label }, opts.map(([v, l]) => h('button.seg', { type: 'button', role: 'radio', 'aria-checked': String(v === val), onclick: (e) => { $$('.seg', e.currentTarget.parentElement).forEach((b) => b.setAttribute('aria-checked', String(b === e.currentTarget))); change(v); } }, l)));
  }
  const lampFor = (kind) => ({ warning: 'amber', x: 'red', err: 'red', check: '', bolt: 'cyan', history: 'cyan', info: 'cyan' }[kind] ?? 'cyan');

  // ---------- Messages: five funny levels, English and Cantonese, facts identical ----------
  const M = (id, en, yue) => Site.message(id, { en, yue });
  M('rec.notes.read', ['Marked {n} as read.', 'Marked {n} notifications as read.', 'Marked {n} as read. The bell can relax.', 'Marked {n} as read. The bell stopped glaring at you.', '{n} marked as READ! The bell lamp finally gets a nap.'],
    ['已將 {n} 個標為已讀。', '已將 {n} 個通知標為已讀。', '{n} 個標咗已讀，個鐘可以放鬆下。', '{n} 個標咗已讀，個鐘唔再瞪住你。', '{n} 個已讀晒！鐘燈終於可以瞓陣。']);
  M('rec.notes.unread', ['Marked {n} as unread.', 'Marked {n} notifications as unread.', 'Marked {n} as unread. They are back on the board.', 'Marked {n} as unread. The bell is glowing again.', '{n} back to UNREAD! The bell lamp is wide awake.'],
    ['已將 {n} 個標為未讀。', '已將 {n} 個通知標為未讀。', '{n} 個標返未讀，返返上板。', '{n} 個標返未讀，個鐘又著返燈。', '{n} 個變返未讀！鐘燈精神晒。']);
  M('rec.notes.deleted', ['Deleted {n} notifications.', 'Deleted {n} notifications. Restore brings them back.', 'Deleted {n} notifications. Restore is one press away.', '{n} notifications shredded. Restore can tape them back.', '{n} notifications into the SHREDDER! Restore still has the tape.'],
    ['已刪除 {n} 個通知。', '已刪除 {n} 個通知，還原可以攞返。', '刪咗 {n} 個通知，撳一下還原就返嚟。', '{n} 個通知碎咗，還原可以黐返。', '{n} 個通知入咗碎紙機！還原仲有膠紙。']);
  M('rec.notes.restored', ['Restored {n} notifications.', 'Restored {n} notifications to the centre.', 'Restored {n} notifications. Back where they were.', '{n} notifications climbed back out of the bin.', '{n} notifications RESCUED from the bin!'],
    ['已還原 {n} 個通知。', '已還原 {n} 個通知到通知中心。', '還原咗 {n} 個通知，返晒原位。', '{n} 個通知由垃圾桶爬返出嚟。', '{n} 個通知由垃圾桶救返出嚟！']);
  M('rec.hist.deleted', ['Deleted {n} history entries.', 'Deleted {n} history entries. Restore brings them back.', 'Deleted {n} history entries. Restore is one press away.', '{n} history entries shredded. Restore can tape them back.', '{n} history entries into the SHREDDER! Restore still has the tape.'],
    ['已刪除 {n} 項歷史。', '已刪除 {n} 項歷史，還原可以攞返。', '刪咗 {n} 項歷史，撳一下還原就返嚟。', '{n} 項歷史碎咗，還原可以黐返。', '{n} 項歷史入咗碎紙機！還原仲有膠紙。']);
  M('rec.hist.restored', ['Restored {n} history entries.', 'Restored {n} history entries.', 'Restored {n} history entries. Back where they were.', '{n} history entries climbed back out of the bin.', '{n} history entries RESCUED from the bin!'],
    ['已還原 {n} 項歷史。', '已還原 {n} 項歷史記錄。', '還原咗 {n} 項歷史，返晒原位。', '{n} 項歷史由垃圾桶爬返出嚟。', '{n} 項歷史由垃圾桶救返出嚟！']);
  M('rec.hist.undo', ['Undone: {what}.', 'Undone: {what}. The undo is in the history too.', 'Undone: {what}. You can undo the undo as well.', 'Undone: {what}. Time machine worked, no paradox.', 'UNDONE: {what}! Time machine fired, zero paradoxes.'],
    ['已復原：{what}。', '已復原：{what}。復原本身都記低咗。', '已復原：{what}。復原都可以再復原。', '已復原：{what}。時光機成功，冇時空悖論。', '復原晒：{what}！時光機發射，零悖論。']);
  M('rec.skip', ['{n} skipped: {why}', '{n} skipped: {why}', '{n} skipped: {why} Nothing else was touched.', '{n} skipped: {why} They sat this one out.', '{n} SKIPPED: {why} They are on the bench.'],
    ['略過 {n} 個：{why}', '略過咗 {n} 個：{why}', '略過咗 {n} 個：{why} 其他冇郁過。', '略過咗 {n} 個：{why} 佢哋今次坐定定。', '{n} 個略過：{why} 佢哋坐咗後備席。']);
  M('rec.hist.on', ['Local history on.', 'Local history on. Kept in this browser only.', 'Local history on. Your trail is recorded here only.', 'Local history on. The flight recorder is rolling.', 'Local history ON! The flight recorder is rolling, in this browser only.'],
    ['已開本機歷史。', '已開本機歷史，只留喺呢個瀏覽器。', '本機歷史開咗，只記喺呢度。', '本機歷史開咗，黑盒開始錄緊。', '本機歷史開晒！黑盒錄緊，只喺呢個瀏覽器。']);
  M('rec.hist.off', ['Local history off.', 'Local history off. Nothing new is recorded.', 'Local history off. Nothing new gets written down.', 'Local history off. The flight recorder is on a break.', 'Local history OFF! The flight recorder went for milk tea.'],
    ['已關本機歷史。', '已關本機歷史，唔會再記新嘢。', '本機歷史關咗，唔再寫低新嘢。', '本機歷史關咗，黑盒休息緊。', '本機歷史關晒！黑盒去咗飲奶茶。']);
  M('rec.export.done', ['Exported {n} records as {fmt}.', 'Exported {n} records as {fmt}. Check your downloads.', 'Exported {n} records as {fmt}. Saved to your downloads.', 'Exported {n} records as {fmt}. Packed and shipped to downloads.', '{n} records EXPORTED as {fmt}! Shipped straight to your downloads.'],
    ['已匯出 {n} 項做 {fmt}。', '已匯出 {n} 項做 {fmt}，睇下下載資料夾。', '匯出咗 {n} 項做 {fmt}，存咗喺下載。', '匯出咗 {n} 項做 {fmt}，打包寄咗去下載。', '{n} 項匯出晒做 {fmt}！直送下載資料夾。']);
  M('rec.export.copied', ['Copied {n} records as {fmt}.', 'Copied {n} records as {fmt} to the clipboard.', 'Copied {n} records as {fmt}. Ready to paste.', 'Copied {n} records as {fmt}. The clipboard is holding them tight.', '{n} records COPIED as {fmt}! The clipboard is guarding them.'],
    ['已複製 {n} 項做 {fmt}。', '已複製 {n} 項做 {fmt} 到剪貼簿。', '複製咗 {n} 項做 {fmt}，可以貼喇。', '複製咗 {n} 項做 {fmt}，剪貼簿揸實咗。', '{n} 項複製晒做 {fmt}！剪貼簿用生命守住。']);
  M('rec.import.done', ['Imported {n} records.', 'Imported {n} records. The import is in the history.', 'Imported {n} records. Welcome home.', 'Imported {n} records. They unpacked their bags.', '{n} records IMPORTED! They already unpacked and made tea.'],
    ['已匯入 {n} 項。', '已匯入 {n} 項，匯入都記咗喺歷史。', '匯入咗 {n} 項，歡迎返屋企。', '匯入咗 {n} 項，佢哋已經拆咗行李。', '{n} 項匯入晒！佢哋已經拆咗行李沖咗茶。']);
  M('rec.import.bad', ['Import stopped: {why}', 'Import stopped: {why} Nothing was changed.', 'Import stopped: {why} Nothing was changed.', 'Import stopped: {why} Nothing was touched, promise.', 'Import STOPPED: {why} Not a single byte was changed.'],
    ['匯入已停止：{why}', '匯入已停止：{why} 乜都冇改。', '匯入停咗：{why} 乜都冇改。', '匯入停咗：{why} 保證乜都冇掂過。', '匯入停晒：{why} 一個字節都冇改。']);
  M('rec.copy.failed', ['Copy failed. Select the text and copy it yourself.', 'Copy failed. Select the text and copy it yourself.', 'Copy failed. The clipboard said no; select and copy by hand.', 'Copy failed. The clipboard is being shy; select and copy by hand.', 'Copy FAILED! The clipboard slammed the door; select and copy by hand.'],
    ['複製失敗，請自己揀字複製。', '複製失敗，請自己揀字複製。', '複製失敗，剪貼簿唔肯，請手動複製。', '複製失敗，剪貼簿怕醜，請手動複製。', '複製失敗！剪貼簿閂咗門，請手動複製。']);
  M('rec.cl.loaded', ['Changelog loaded: {n} changes.', 'Changelog loaded from GitHub: {n} changes.', 'Changelog loaded: {n} changes, fresh from GitHub.', 'Changelog loaded: {n} changes, still warm from GitHub.', 'Changelog LOADED: {n} changes, piping hot from GitHub!'],
    ['已載入更新記錄：{n} 項。', '已由 GitHub 載入更新記錄：{n} 項。', '更新記錄載入咗：{n} 項，GitHub 新鮮出爐。', '更新記錄載入咗：{n} 項，由 GitHub 仲暖笠笠。', '更新記錄載入晒：{n} 項，GitHub 熱辣辣送到！']);
  M('rec.cl.failed', ['GitHub could not be reached: {why}', 'GitHub could not be reached: {why} Try again soon.', 'GitHub could not be reached: {why} Try again in a moment.', 'GitHub is not answering: {why} It may be on a tea break.', 'GitHub went SILENT: {why} Probably queuing for egg tarts.'],
    ['連唔到 GitHub：{why}', '連唔到 GitHub：{why} 遲啲再試。', '連唔到 GitHub：{why} 等陣再試。', 'GitHub 冇回應：{why} 可能去咗飲茶。', 'GitHub 靜晒：{why} 應該排緊隊買蛋撻。']);
  M('rec.cl.cached', ['Showing the copy saved {when}.', 'Showing the copy saved in this browser {when}.', 'Showing the copy saved {when}. Better than nothing.', 'Showing the copy saved {when}. Slightly stale, still tasty.', 'Showing the copy saved {when}! Day-old buns, still good.'],
    ['顯示 {when} 儲低嘅版本。', '顯示 {when} 喺呢個瀏覽器儲低嘅版本。', '顯示 {when} 儲低嘅版本，好過冇。', '顯示 {when} 儲低嘅版本，舊少少但仲好食。', '顯示 {when} 儲低嘅版本！隔夜包，照食得。']);
  M('rec.cl.full', ['Full history loaded: {n} changes.', 'Full history loaded: {n} changes in total.', 'Full history loaded: {n} changes, all the way back.', 'Full history loaded: {n} changes. We dug to the bottom.', 'Full history LOADED: {n} changes! Archaeology complete.'],
    ['已載入全部歷史：{n} 項。', '已載入全部歷史：合共 {n} 項。', '全部歷史載入咗：{n} 項，一直去到最早。', '全部歷史載入咗：{n} 項，掘到底喇。', '全部歷史載入晒：{n} 項！考古完成。']);
  M('rec.cl.exported', ['Exported {n} changes as {fmt}.', 'Exported {n} changes as {fmt}, with the range and full commit IDs.', 'Exported {n} changes as {fmt}. Range and commit IDs included.', 'Exported {n} changes as {fmt}. Every commit ID came along.', '{n} changes EXPORTED as {fmt}! Every commit ID packed in.'],
    ['已匯出 {n} 項改動做 {fmt}。', '已匯出 {n} 項改動做 {fmt}，連範圍同完整 commit 編號。', '匯出咗 {n} 項改動做 {fmt}，有範圍同 commit 編號。', '匯出咗 {n} 項改動做 {fmt}，每個 commit 編號都跟埋。', '{n} 項改動匯出晒做 {fmt}！commit 編號全部打包。']);
  M('rec.cl.copied', ['Copied {n} changes.', 'Copied {n} changes with their commit IDs.', 'Copied {n} changes. Ready to paste.', 'Copied {n} changes. The clipboard is full of history.', '{n} changes COPIED! The clipboard is now a history book.'],
    ['已複製 {n} 項改動。', '已複製 {n} 項改動同 commit 編號。', '複製咗 {n} 項改動，可以貼喇。', '複製咗 {n} 項改動，剪貼簿裝滿歷史。', '{n} 項改動複製晒！剪貼簿變咗歷史書。']);
  M('rec.queue.added', ['{job} queued after {after}, place {n}.', '{job} queued after {after}, place {n}. It starts by itself.', '{job} queued after {after}, place {n}. It will start on its own.', '{job} is in line after {after}, place {n}. No need to wait around.', '{job} QUEUED after {after}, place {n}! Go grab a snack, it starts itself.'],
    ['{job} 已排喺 {after} 之後，第 {n} 位。', '{job} 已排喺 {after} 之後，第 {n} 位，會自己開始。', '{job} 排咗喺 {after} 後面，第 {n} 位，到時自己開始。', '{job} 排咗喺 {after} 後面，第 {n} 位，唔使企喺度等。', '{job} 排晒隊喺 {after} 後面，第 {n} 位！去買嘢食啦，佢會自己開始。']);
  M('rec.queue.start', ['{job} started.', '{job} started.', '{job} started. It was next in line.', '{job} started. Its turn finally came.', '{job} STARTED! Its number was called.'],
    ['{job} 開始咗。', '{job} 已開始。', '{job} 開始咗，輪到佢。', '{job} 開始咗，終於輪到佢。', '{job} 開始晒！叫到佢個籌。']);
  M('rec.queue.done', ['{job} finished.', '{job} finished.', '{job} finished. All done.', '{job} finished. Mission complete.', '{job} FINISHED! Mission complete, confetti optional.'],
    ['{job} 完成咗。', '{job} 已完成。', '{job} 完成咗，搞掂。', '{job} 完成咗，任務達成。', '{job} 完成晒！任務達成，彩紙自備。']);
  M('rec.queue.paused', ['{job} is paused because {after} did not finish.', '{job} is paused because {after} did not finish. Try again, run now or cancel.', '{job} is paused because {after} did not finish. Your call: try again, run now or cancel.', '{job} is on hold because {after} tripped. Try again, run now or cancel.', '{job} on HOLD: {after} tripped over! Try again, run now or cancel.'],
    ['{job} 暫停咗，因為 {after} 未完成。', '{job} 暫停咗，因為 {after} 未完成。可以再試、即刻行或者取消。', '{job} 暫停咗，因為 {after} 冇完成。你揀：再試、即刻行定取消。', '{job} 停低咗，因為 {after} 跣咗腳。再試、即刻行或者取消。', '{job} 停晒！{after} 仆咗！再試、即刻行或者取消。']);
  M('rec.queue.cancel', ['Cancelled {job}.', 'Cancelled {job}. It will not run.', 'Cancelled {job}. It left the queue.', 'Cancelled {job}. It walked out of the line.', '{job} CANCELLED! It left the queue in a huff.'],
    ['已取消 {job}。', '已取消 {job}，佢唔會行。', '取消咗 {job}，佢離開咗隊。', '取消咗 {job}，佢行咗出條隊。', '{job} 取消晒！佢嬲嬲哋離開咗條隊。']);
  M('rec.queue.failed', ['{job} did not finish: {why}', '{job} did not finish: {why} The recovery keys are beside it.', '{job} did not finish: {why} Recovery is right beside the button.', '{job} tripped: {why} The fix-it keys are right there.', '{job} CRASHED: {why} Recovery keys are standing by!'],
    ['{job} 未完成：{why}', '{job} 未完成：{why} 補救掣就喺隔籬。', '{job} 冇完成：{why} 補救就喺個掣隔籬。', '{job} 跣咗腳：{why} 修理掣就喺度。', '{job} 撞車：{why} 補救掣隨時候命！']);
  M('rec.bulk.none', ['Select at least one item first.', 'Select at least one item first.', 'Select at least one item first. Nothing is ticked.', 'Select at least one item first. The boxes are all empty.', 'Select something first! Every box is lonely and empty.'],
    ['請先揀最少一項。', '請先揀最少一項。', '請先揀最少一項，一個剔都冇。', '請先揀最少一項，啲格全部空晒。', '請先揀啲嘢！每個格都空虛寂寞。']);
  M('rec.actions.ok', ['GitHub Actions is on. Latest run: {state}.', 'GitHub Actions is on. Latest run: {state}.', 'GitHub Actions is on. Latest run: {state}. The robots are working.', 'GitHub Actions is on. Latest run: {state}. The robots clocked in.', 'GitHub Actions is ON! Latest run: {state}. Robots are on shift.'],
    ['GitHub Actions 已開。最新一次：{state}。', 'GitHub Actions 已開。最新一次：{state}。', 'GitHub Actions 開緊。最新一次：{state}，機械人做緊嘢。', 'GitHub Actions 開緊。最新一次：{state}，機械人打咗卡。', 'GitHub Actions 開晒！最新一次：{state}，機械人當緊更。']);
  M('rec.actions.disabled', ['GitHub Actions is disabled for {name} ({scope}).', 'GitHub Actions is disabled for {name} ({scope}). Details are on the card.', 'GitHub Actions is disabled for {name} ({scope}). The card says what to do.', 'Drumroll... GitHub Actions is disabled for {name} ({scope}).', 'Drumroll please... GitHub Actions is DISABLED for {name} ({scope})!'],
    ['GitHub Actions 已為 {name}（{scope}）停用。', 'GitHub Actions 已為 {name}（{scope}）停用，詳情喺卡上面。', 'GitHub Actions 為 {name}（{scope}）停用咗，張卡話你知點做。', '打鼓……GitHub Actions 為 {name}（{scope}）停用咗。', '請打鼓……GitHub Actions 為 {name}（{scope}）停用晒！']);
  M('rec.actions.failed', ['GitHub Actions status could not be read: {why}', 'GitHub Actions status could not be read: {why}', 'GitHub Actions status could not be read: {why} Try again soon.', 'GitHub Actions is keeping quiet: {why} Try again soon.', 'GitHub Actions went MUTE: {why} Try again soon.'],
    ['讀唔到 GitHub Actions 狀態：{why}', '讀唔到 GitHub Actions 狀態：{why}', '讀唔到 GitHub Actions 狀態：{why} 等陣再試。', 'GitHub Actions 唔出聲：{why} 等陣再試。', 'GitHub Actions 靜音晒：{why} 等陣再試。']);
  M('rec.drum.takeover', ['GitHub Actions drumroll set to full screen.', 'GitHub Actions drumroll set to full screen.', 'Drumroll set to full screen. Maximum drama.', 'Drumroll set to full screen. The drummer is warming up.', 'Drumroll set to FULL SCREEN! The drummer cracked their knuckles.'],
    ['GitHub Actions 打鼓設為全畫面。', 'GitHub Actions 打鼓設為全畫面。', '打鼓設為全畫面，戲劇感十足。', '打鼓設為全畫面，鼓手熱緊身。', '打鼓設為全畫面！鼓手已經拗響晒啲手指。']);
  M('rec.drum.note', ['GitHub Actions drumroll set to a notification only.', 'GitHub Actions drumroll set to a notification only.', 'Drumroll set to a notification only. Quiet drummer.', 'Drumroll set to a notification only. The drummer is whispering.', 'Drumroll set to a notification ONLY! The drummer went on a silent retreat.'],
    ['GitHub Actions 打鼓設為只出通知。', 'GitHub Actions 打鼓設為只出通知。', '打鼓設為只出通知，鼓手靜靜哋。', '打鼓設為只出通知，鼓手細細聲。', '打鼓設為只出通知！鼓手去咗禁語營。']);
  M('rec.hist.size', ['History size set to {n} entries.', 'History size set to {n} entries. Older ones drop off first.', 'History size set to {n}. The oldest entries leave first.', 'History size set to {n}. The oldest entries get the boot first.', 'History size set to {n}! The oldest entries are first out the door.'],
    ['歷史上限設為 {n} 項。', '歷史上限設為 {n} 項，最舊嘅先刪。', '歷史上限設為 {n}，最舊嘅先走。', '歷史上限設為 {n}，最舊嘅先被踢走。', '歷史上限設為 {n}！最舊嘅第一個出門口。']);
  const TYPES = [['feat', 'Added'], ['fix', 'Fixed'], ['perf', 'Performance'], ['refactor', 'Refactored'], ['docs', 'Documentation'], ['style', 'Style'], ['test', 'Tests'], ['build', 'Build'], ['ci', 'Automation'], ['chore', 'Maintenance'], ['revert', 'Reverted'], ['other', 'Other changes']];
  M('rec.type.feat', ['Added', 'Added', 'New things', 'Shiny new things', 'Brand-new toys'], ['新增', '新增', '新嘢', '閃亮新嘢', '全新玩具']);
  M('rec.type.fix', ['Fixed', 'Fixed', 'Fixes', 'Bugs squashed', 'Bugs flattened'], ['修正', '修正', '修補', '捉咗蟲', '啲蟲全部踩扁']);
  M('rec.type.perf', ['Performance', 'Performance', 'Faster', 'Speed boosts', 'Turbo mode'], ['效能', '效能', '快咗', '加速', '渦輪模式']);
  M('rec.type.refactor', ['Refactored', 'Refactored', 'Rearranged inside', 'Furniture moved', 'Big renovation'], ['重構', '重構', '入面執過', '搬過傢俬', '大裝修']);
  M('rec.type.docs', ['Documentation', 'Documentation', 'Docs', 'Words were written', 'Fresh ink'], ['文件', '文件', '說明', '寫咗字', '新鮮墨水']);
  M('rec.type.style', ['Style', 'Style', 'Tidying', 'Polish', 'Extra shine'], ['風格', '風格', '執靚', '打磨', '加多層光']);
  M('rec.type.test', ['Tests', 'Tests', 'Checks', 'More checks', 'Quality patrol'], ['測試', '測試', '檢查', '加多啲檢查', '品質巡邏']);
  M('rec.type.build', ['Build', 'Build', 'Packaging', 'Build plumbing', 'Pipes and wrenches'], ['建置', '建置', '打包', '建置水喉', '水喉同士巴拿']);
  M('rec.type.ci', ['Automation', 'Automation', 'GitHub Actions', 'Robot workflows', 'Robots on duty'], ['自動化', '自動化', 'GitHub Actions', '機械人流程', '機械人當值']);
  M('rec.type.chore', ['Maintenance', 'Maintenance', 'Chores', 'Housekeeping', 'Sweeping the floor'], ['維護', '維護', '雜務', '執屋', '掃地']);
  M('rec.type.revert', ['Reverted', 'Reverted', 'Rolled back', 'Taken back', 'Ctrl Z, big time'], ['還原', '還原', '倒返轉', '收返', '大力 Ctrl Z']);
  M('rec.type.other', ['Other changes', 'Other changes', 'Other', 'Miscellaneous', 'Odds and ends'], ['其他改動', '其他改動', '其他', '雜項', '零零碎碎']);

  // Cantonese for the labels this module renders. Dynamic text with numbers stays as built.
  Site.strings({
    Notifications: '通知', 'Notification centre': '通知中心', History: '歷史', 'Local history': '本機歷史', Queue: '隊列', 'Export and import': '匯出同匯入', Records: '記錄',
    'Mark read': '標為已讀', 'Mark unread': '標為未讀', 'Mark all read': '全部標為已讀', Delete: '刪除', 'Clear all': '全部清除', 'Restore deleted': '還原刪除咗嘅', Export: '匯出', Import: '匯入', Undo: '復原',
    'Select none': '全部唔揀', Invert: '反選', 'Unread only': '只顯示未讀', 'Record history': '記錄歷史', 'All kinds': '所有類別', 'Page visits': '瀏覽頁面', 'Settings changed': '改咗設定', 'Undone settings': '復原咗嘅設定',
    'Demo runs': '示範執行', Searches: '搜尋', 'Data exports and imports': '資料匯出同匯入', 'Deletions and restores': '刪除同還原', 'Queued jobs': '排隊工作',
    From: '由', To: '到', 'All dates': '所有日期', Today: '今日', 'Last 7 days': '最近 7 日', 'Last 30 days': '最近 30 日', 'This month': '今個月', 'This year': '今年', 'Pick dates': '揀日期', Clear: '清除',
    'Running now': '而家行緊', Waiting: '等緊', Paused: '暫停咗', 'Cancel all': '全部取消', Cancel: '取消', 'Try again': '再試', 'Run now': '即刻行', 'Open the queue': '打開隊列', 'Move up': '上移', 'Move down': '下移',
    'What to export': '匯出乜嘢', Settings: '設定', Format: '格式', Preview: '預覽', 'Download the file': '下載檔案', 'Copy to clipboard': '複製到剪貼簿', 'Choose a file': '揀檔案', 'Check the file': '檢查檔案', 'Apply the import': '套用匯入',
    Merge: '合併', Replace: '取代', 'Emergency exit': '緊急出口', Changelog: '更新記錄', 'Desktop releases': '桌面版發佈', 'Load the full history': '載入全部歷史', 'Load the changelog': '載入更新記錄',
    'Check GitHub Actions': '檢查 GitHub Actions', 'Play a recorded answer': '播放錄低嘅回覆', Dismiss: '關閉', 'Copy the details': '複製詳情', 'Open the settings on GitHub': '喺 GitHub 打開設定',
    'Site version': '網站版本', 'Last updated': '最後更新', 'Export Markdown': '匯出 Markdown', 'Export JSON': '匯出 JSON', 'Copy the view': '複製呢個畫面', 'All types': '所有類型', 'No notes were provided.': '冇提供說明。',
    'Show the details again': '再睇詳情', 'Code name': '代號', 'Release notes': '發佈說明', 'Account unverified': '帳戶未能確認', 'Drumroll please': '請打鼓', 'GitHub Actions status': 'GitHub Actions 狀態',
    'GitHub Actions drumroll': 'GitHub Actions 打鼓', 'Full screen': '全畫面', 'Notification only': '只出通知', 'History size': '歷史上限', 'Keep a local history': '保留本機歷史', 'Export and import site data': '匯出同匯入網站資料',
  });

  // ---------- Safe Markdown renderer (one shared renderer for every provider-authored text) ----------
  const EMOJI = { tada: '🎉', rocket: '🚀', bug: '🐛', sparkles: '✨', fire: '🔥', warning: '⚠️', white_check_mark: '✅', heavy_check_mark: '✔️', x: '❌', memo: '📝', lock: '🔒', art: '🎨', zap: '⚡', boom: '💥', construction: '🚧', recycle: '♻️', package: '📦', arrow_up: '⬆️', arrow_down: '⬇️', heavy_plus_sign: '➕', heavy_minus_sign: '➖', wrench: '🔧', hammer: '🔨', books: '📚', pencil2: '✏️', lipstick: '💄', rotating_light: '🚨', green_heart: '💚', '+1': '👍', thumbsup: '👍', '-1': '👎', eyes: '👀', heart: '❤️', star: '⭐', bulb: '💡', gear: '⚙️', shield: '🛡️', mag: '🔍', globe_with_meridians: '🌐', truck: '🚚', label: '🏷️', bookmark: '🔖', test_tube: '🧪', broom: '🧹', chart_with_upwards_trend: '📈', speech_balloon: '💬', see_no_evil: '🙈', pushpin: '📌', link: '🔗', computer: '💻', iphone: '📱', bento: '🍱', dumpling: '🥟', tea: '🍵' };
  const REL_BASE = `${GH}/blob/main/`;
  function safeHref(href, base) {
    try { const u = new URL(href, base || REL_BASE); return ['http:', 'https:', 'mailto:'].includes(u.protocol) ? u.href : null; } catch { return null; }
  }
  function inline(text, base) {
    const out = [];
    const re = /(`+)([\s\S]*?)\1|!\[([^\]]*)\]\(((?:[^()\s]|\([^()\s]*\))+)(?:\s+"[^"]*")?\)|\[([^\]]+)\]\(((?:[^()\s]|\([^()\s]*\))+)(?:\s+"[^"]*")?\)|<(https?:\/\/[^>\s]+)>|(\*\*|__)([\s\S]+?)\8|(\*|_)(?=\S)([\s\S]*?\S)\10(?![\w*])|~~([\s\S]+?)~~|(https?:\/\/[^\s<>()]+[^\s<>().,;:!?'"])|:([a-z0-9_+-]+):|(^|[^\w&])#(\d+)\b/g;
    let last = 0; let m;
    while ((m = re.exec(text))) {
      if (m.index > last) out.push(document.createTextNode(text.slice(last, m.index)));
      if (m[1]) out.push(h('code', m[2]));
      else if (m[4] !== undefined && m[0].startsWith('!')) { const href = safeHref(m[4], base); out.push(href ? h('a', { href, target: '_blank', rel: 'noopener noreferrer' }, `Image: ${m[3] || 'no description'}`) : document.createTextNode(m[3] || '')); }
      else if (m[5] !== undefined) { const href = safeHref(m[6], base); out.push(href ? h('a', { href, target: '_blank', rel: 'noopener noreferrer' }, ...inline(m[5], base)) : h('span', ...inline(m[5], base))); }
      else if (m[7]) out.push(h('a', { href: m[7], target: '_blank', rel: 'noopener noreferrer' }, m[7]));
      else if (m[8]) out.push(h('strong', ...inline(m[9], base)));
      else if (m[10]) out.push(h('em', ...inline(m[11], base)));
      else if (m[12]) out.push(h('del', ...inline(m[12], base)));
      else if (m[13]) out.push(h('a', { href: m[13], target: '_blank', rel: 'noopener noreferrer' }, m[13]));
      else if (m[14]) out.push(document.createTextNode(EMOJI[m[14]] || m[0]));
      else if (m[16]) { out.push(document.createTextNode(m[15] || '')); out.push(h('a', { href: `${GH}/issues/${m[16]}`, target: '_blank', rel: 'noopener noreferrer' }, `#${m[16]}`)); }
      last = re.lastIndex;
      if (m[0] === '') re.lastIndex++;
    }
    if (last < text.length) out.push(document.createTextNode(text.slice(last)));
    return out;
  }
  // md(source, { label, base }) returns a labelled region. Nothing from the source becomes HTML: every node is built here.
  function md(src, { label = 'Rendered notes', base } = {}) {
    const region = h('div.recmd.nolang', { role: 'region', 'aria-label': label });
    const text = String(src || '').replace(/\r\n?/g, '\n').replace(/<!--[\s\S]*?-->/g, '').trim();
    if (!text) { region.append(h('p.recmd-empty', T('No notes were provided.'))); return region; }
    const lines = text.split('\n'); let i = 0;
    const isBlockStart = (l) => /^(#{1,6}\s|```|~~~|>\s?|\s*([-*+]|\d+[.)])\s+|\s*([-*_])(\s*\3){2,}\s*$)/.test(l);
    function list(indent) {
      const ordered = /^\s*\d+[.)]\s/.test(lines[i]);
      const el = h(ordered ? 'ol' : 'ul');
      while (i < lines.length) {
        const m = lines[i].match(/^(\s*)([-*+]|\d+[.)])\s+(.*)$/);
        if (!m || m[1].length < indent) break;
        if (m[1].length > indent) { const sub = list(m[1].length); (el.lastElementChild || el).append(sub); continue; }
        const li = h('li'); let body = m[3]; i++;
        while (i < lines.length && lines[i].trim() && !/^\s*([-*+]|\d+[.)])\s+/.test(lines[i]) && !isBlockStart(lines[i])) { body += ` ${lines[i].trim()}`; i++; }
        const task = body.match(/^\[([ xX])\]\s+(.*)$/);
        if (task) { li.append(h('span.recmd-task', { 'aria-hidden': 'true' }, task[1] === ' ' ? '☐ ' : '☑ ')); body = task[2]; }
        li.append(...inline(body, base)); el.append(li);
        while (i < lines.length && !lines[i].trim() && i + 1 < lines.length && /^\s*([-*+]|\d+[.)])\s+/.test(lines[i + 1])) i++;
      }
      return el;
    }
    while (i < lines.length) {
      const l = lines[i];
      if (!l.trim()) { i++; continue; }
      let m;
      if ((m = l.match(/^(```|~~~)\s*([\w+-]*)/))) {
        const fence = m[1]; const code = []; i++;
        while (i < lines.length && !lines[i].startsWith(fence)) code.push(lines[i++]);
        i++;
        region.append(h('pre', h('code', { 'data-lang': m[2] || null }, code.join('\n'))));
      } else if ((m = l.match(/^(#{1,6})\s+(.*?)\s*#*\s*$/))) {
        region.append(h(`h${Math.min(6, m[1].length + 2)}.recmd-h`, ...inline(m[2], base))); i++;
      } else if (/^\s*([-*_])(\s*\1){2,}\s*$/.test(l)) { region.append(h('hr')); i++; }
      else if (/^>\s?/.test(l)) {
        const q = []; while (i < lines.length && /^>\s?/.test(lines[i])) q.push(lines[i++].replace(/^>\s?/, ''));
        const bq = h('blockquote'); bq.append(...md(q.join('\n'), { label, base }).childNodes); region.append(bq);
      } else if (/^\s*([-*+]|\d+[.)])\s+/.test(l)) region.append(list(l.match(/^\s*/)[0].length));
      else if (/^\|.*\|\s*$/.test(l) && i + 1 < lines.length && /^\|?\s*:?-{2,}/.test(lines[i + 1])) {
        const cells = (s) => s.trim().replace(/^\||\|$/g, '').split('|').map((c) => c.trim());
        const head = cells(l); i += 2; const rows = [];
        while (i < lines.length && /^\|.*\|\s*$/.test(lines[i])) rows.push(cells(lines[i++]));
        region.append(h('div.tablebox', h('table', h('thead', h('tr', head.map((c) => h('th', ...inline(c, base))))), h('tbody', rows.map((r) => h('tr', r.map((c) => h('td', ...inline(c, base)))))))));
      } else {
        const para = [l.trim()]; i++;
        while (i < lines.length && lines[i].trim() && !isBlockStart(lines[i])) para.push(lines[i++].trim());
        const p = h('p');
        para.forEach((x, k) => { if (k) p.append(h('br')); p.append(...inline(x, base)); });
        region.append(p);
      }
    }
    return region;
  }
  Site.renderMarkdown = md;

  // ---------- Hold-to-confirm, used when no shared safety gate is loaded ----------
  function confirmDanger(anchor, { title, lines = [], verb = 'delete' }) {
    const safety = window.SiteSafety;
    if (safety && typeof safety.confirm === 'function') {
      const what = lines.length ? `${verb === 'replace' ? 'Replaces' : verb === 'clear' ? 'Clears' : 'Deletes'}: ${lines.slice(0, 3).join(' | ')}${lines.length > 3 ? ` and ${lines.length - 3} more` : ''}.` : title;
      try { return Promise.resolve(safety.confirm({ title, what, detail: 'A copy goes to the bin first, so Restore deleted can bring it back.', severity: 'medium', anchor })).then((r) => !!(r && (r === true || r.ok || r.confirmed))).catch(() => false); } catch { /* fall back to the hold key */ }
    }
    return new Promise((resolve) => {
      $$('.recconfirm').forEach((x) => x.remove());
      const MS = 1600; let raf = 0; let t0 = 0; let holding = false;
      const fill = h('span.rechfill', { 'aria-hidden': 'true' });
      const hold = h('button.btn.danger.small.rechold', { type: 'button', 'aria-describedby': 'rec-hold-help' }, fill, h('span.rechl', `Hold to ${verb}`));
      const exit = h('button.btn.tonal.small', { type: 'button', onclick: () => done(false) }, Site.ic('x', 16), 'Emergency exit');
      const more = lines.length > 8 ? h('li.muted', `and ${lines.length - 8} more`) : null;
      const box = h('div.recconfirm', { role: 'alertdialog', 'aria-label': title },
        h('div.hazard', { 'aria-hidden': 'true' }),
        h('b.recconfirm-t', title),
        h('ul.recconfirm-list', lines.slice(0, 8).map((x) => h('li', x)), more),
        h('div.row', hold, exit),
        h('p.small.muted', { id: 'rec-hold-help' }, 'Press and hold the striped key until the bar fills. Let go early and nothing happens. Space or Enter works too, and Escape cancels.'));
      function done(ok) { cancelAnimationFrame(raf); box.remove(); resolve(ok); try { anchor?.focus?.(); } catch { /* gone */ } }
      function start() {
        if (holding) return; holding = true; t0 = performance.now(); hold.classList.add('holding');
        const step = (t) => { const k = Math.min(1, (t - t0) / MS); hold.style.setProperty('--k', k); if (k >= 1) { Site.beep(180, 160, 'sawtooth'); done(true); } else raf = requestAnimationFrame(step); };
        raf = requestAnimationFrame(step);
      }
      function stop() { if (!holding) return; holding = false; cancelAnimationFrame(raf); hold.classList.remove('holding'); hold.style.setProperty('--k', 0); }
      hold.addEventListener('pointerdown', (e) => { e.preventDefault(); start(); });
      ['pointerup', 'pointerleave', 'pointercancel'].forEach((ev) => hold.addEventListener(ev, stop));
      hold.addEventListener('keydown', (e) => { if ((e.key === ' ' || e.key === 'Enter') && !e.repeat) { e.preventDefault(); start(); } });
      hold.addEventListener('keyup', (e) => { if (e.key === ' ' || e.key === 'Enter') stop(); });
      box.addEventListener('keydown', (e) => { if (e.key === 'Escape') { e.preventDefault(); e.stopPropagation(); done(false); } });
      const host = anchor && anchor.closest ? (anchor.closest('.rectoolbar,.recpanel,.section,.card') || anchor.parentElement) : null;
      if (host && anchor.closest('.rectoolbar')) host.after(box); else if (host) host.prepend(box); else document.body.append(box);
      exit.focus();
    });
  }

  // ---------- Notification store ----------
  let notes = load(LS.notes, []).filter((n) => n && n.id);
  const saveNotes = () => store(LS.notes, notes.slice(0, NOTE_CAP));
  const unread = () => notes.filter((n) => !n.read).length;
  const notesListeners = new Set();
  const notesChanged = () => { saveNotes(); badge(); notesListeners.forEach((f) => f()); };
  Site.on('message', (m) => {
    if (!m) return;
    notes.unshift({ id: uid(), mid: String(m.id || ''), text: String(m.text || ''), kind: String(m.kind || 'check'), at: Number(m.at) || Date.now(), read: false, page });
    if (notes.length > NOTE_CAP) notes.length = NOTE_CAP;
    notesChanged();
  });

  // ---------- History store ----------
  let hist = load(LS.hist, []).filter((e) => e && e.id);
  const histListeners = new Set();
  const histMax = () => Number(S.recHistMax) || 1000;
  const saveHist = () => { if (hist.length > histMax()) hist.length = histMax(); store(LS.hist, hist); };
  const histChanged = () => { saveHist(); histListeners.forEach((f) => f()); };
  // record(entry): a failed write never stops what the visitor asked for.
  function record(e, force) {
    try {
      if (S.recHistory === false && !force) return null;
      const full = Object.assign({ id: uid(), at: Date.now(), page }, e);
      hist.unshift(full); histChanged(); return full;
    } catch (err) { console.warn('History could not be written', err); return null; }
  }
  const KINDS = { page: 'Page visits', setting: 'Settings changed', undo: 'Undone settings', demo: 'Demo runs', search: 'Searches', data: 'Data exports and imports', trash: 'Deletions and restores', queue: 'Queued jobs' };
  const KINDLAMP = { page: 'cyan', setting: 'amber', undo: 'amber', demo: 'red', search: '', data: 'cyan', trash: 'red', queue: '' };

  // Settings: compare against a shadow copy so every change knows its old value.
  const DEF = { recHistory: true, recHistMax: 1000, recDrum: 'takeover' };
  for (const [k, v] of Object.entries(DEF)) { Site.DEFAULTS[k] = v; if (!(k in S)) S[k] = v; }
  const clone = (v) => (v === undefined ? undefined : JSON.parse(JSON.stringify(v)));
  let shadow = clone(S);
  let tagNext = null; // 'undo' or 'import' labels the next change
  const SKIP_KEYS = new Set(['toured']);
  function settingDef(key) { return (Site.REG?.settings || []).find((x) => x.key === key); }
  function words(key, v) {
    const d = settingDef(key);
    if (d && d.fmt) { try { return String(d.fmt(v)); } catch { /* fall through */ } }
    if (typeof v === 'boolean') return v ? 'On' : 'Off';
    if (v === '' || v == null) return 'default';
    return typeof v === 'object' ? JSON.stringify(v) : String(v);
  }
  const settingName = (key) => settingDef(key)?.t || key;
  function noteChange(key, val) {
    if (SKIP_KEYS.has(key)) { shadow[key] = clone(val); return; }
    if (Site.scheduled && typeof Site.scheduled.overridden === 'function' && key in (Site.scheduled.overridden() || {})) { shadow[key] = clone(val); return; }
    const old = shadow[key];
    if (JSON.stringify(old) === JSON.stringify(val)) return;
    shadow[key] = clone(val);
    if (old === undefined) return; // a feature installing its default value, not a visitor's change
    const tag = tagNext; const name = settingName(key);
    const label = tag && tag.kind === 'undo' ? `Undid ${name}: back to ${words(key, val)} (was ${words(key, old)})`
      : tag && tag.kind === 'import' ? `Imported ${name}: ${words(key, old)} to ${words(key, val)}`
        : `Changed ${name} from ${words(key, old)} to ${words(key, val)}`;
    record({ kind: tag && tag.kind === 'undo' ? 'undo' : 'setting', key, old: clone(old), val: clone(val), label, undoOf: tag && tag.of });
  }
  Site.on('change', (k, v) => noteChange(k, v));
  Site.on('changed', () => { for (const k of new Set([...Object.keys(S), ...Object.keys(shadow)])) noteChange(k, S[k]); });

  // Page visits, demo runs and searches.
  (() => {
    const last = hist.find((e) => e.kind === 'page');
    const title = page === 'home' ? 'the home page' : `the ${(document.title || page).split('|')[0].trim()} page`;
    if (!(last && last.page === page && Date.now() - last.at < 10000)) record({ kind: 'page', label: `Visited ${title}`, url: location.pathname.split('/').pop() || 'index.html' });
  })();
  Site.on('message', (m) => {
    if (!m) return;
    if (m.id === 'demo.plan') record({ kind: 'demo', label: `Ran the live demo: ${m.text}` });
    else if (m.id === 'demo.reset') record({ kind: 'demo', label: 'Reset the live demo' });
    else if (m.id === 'demo.needgroup') record({ kind: 'demo', label: 'Pressed Scan with no group switched on' });
  });
  let searchTimer = 0; const lastSearch = new WeakMap();
  document.addEventListener('input', (e) => {
    const inp = e.target;
    if (!(inp instanceof HTMLInputElement) || !inp.closest('.searchx') || inp.closest('.recdrawer,.recconfirm')) return;
    clearTimeout(searchTimer);
    searchTimer = setTimeout(() => {
      const q = inp.value.trim(); if (q.length < 2 || lastSearch.get(inp) === q) return;
      lastSearch.set(inp, q);
      const where = inp.getAttribute('data-en-aria-label') || inp.getAttribute('aria-label') || 'Search';
      const rx = inp.closest('.searchx')?.querySelector('[data-k="rx"]')?.getAttribute('aria-pressed') === 'true';
      record({ kind: 'search', q, where, regex: rx, label: `Searched ${where} for ${rx ? 'the pattern' : ''} "${q}"`.replace('  ', ' ') });
    }, 1400);
  }, true);

  // ---------- Job queue: a job that waits behind another queues instead of greying out ----------
  const LANES = { github: 'GitHub requests', data: 'Saved data', demo: 'Live demo' };
  const JOBS = {};
  const running = {};
  let queue = load(LS.queue, []).filter((q) => q && q.id && q.kind);
  const failed = {};
  const qListeners = new Set();
  function qChanged() {
    store(LS.queue, queue.filter((q) => !q.volatile));
    store(LS.running, Object.fromEntries(Object.entries(running).filter(([, j]) => !j.external).map(([l, j]) => [l, { kind: j.kind, t: j.t }])));
    for (const f of [...qListeners]) f();
  }
  // A job that was running when the page closed did not finish: pause what waited behind it.
  (() => {
    const was = load(LS.running, {});
    for (const [lane, j] of Object.entries(was)) {
      failed[lane] = { kind: j.kind, t: j.t, why: 'it was interrupted when the page closed or reloaded' };
      queue.filter((q) => q.lane === lane && q.state === 'waiting').forEach((q) => { q.state = 'paused'; q.reason = `${j.t} was interrupted when the page closed or reloaded.`; });
    }
    store(LS.running, {});
  })();
  const placeOf = (item) => queue.filter((q) => q.lane === item.lane).indexOf(item) + 1;
  const jobTitle = (kind) => (JOBS[kind] ? JOBS[kind].t : kind);
  function job(kind, def) { JOBS[kind] = def; }
  // request(kind, params, { anchor, silent }): runs now, or queues behind the job it has to wait for.
  async function request(kind, params = {}, opts = {}) {
    const def = JOBS[kind]; if (!def) return null;
    const lane = def.lane; const busy = running[lane];
    const ahead = queue.filter((q) => q.lane === lane);
    const runnableHere = !def.page || def.page === page;
    if (!busy && !ahead.length && runnableHere) {
      if (def.confirm) { const c = def.confirm(params); if (c && !(await confirmDanger(opts.anchor, c))) return null; }
      return run(kind, params);
    }
    if (def.confirm) { const c = def.confirm(params); if (c && !(await confirmDanger(opts.anchor, { ...c, title: `${c.title} It runs after ${busy ? busy.t : ahead[ahead.length - 1]?.t || 'the job ahead'}.` }))) return null; }
    const after = busy ? busy.t : ahead.length ? ahead[ahead.length - 1].t : `opening the ${def.pageName || def.page} page`;
    const item = { id: uid(), kind, t: def.t, lane, params, after, at: Date.now(), state: 'waiting', confirmed: !!def.confirm, from: page };
    if (JSON.stringify(params || {}).length > 400000) item.volatile = true;
    queue.push(item); qChanged();
    if (!opts.silent) notify('rec.queue.added', { job: T(def.t), after: T(after), n: placeOf(item) }, 'history');
    record({ kind: 'queue', label: `Queued ${def.t} after ${after}` });
    pump();
    return item;
  }
  async function run(kind, params, viaQueue) {
    const def = JOBS[kind]; const lane = def.lane;
    if (running[lane]) return false; // the handler refuses re-entry even if a disabled key was bypassed
    const ctl = { cancelled: false, progress(f, text) { j.f = f; j.text = text || ''; qChanged(); } };
    const j = running[lane] = { id: uid(), kind, t: def.t, at: Date.now(), ctl, f: 0, text: 'Starting' };
    qChanged();
    if (viaQueue) notify('rec.queue.start', { job: T(def.t) }, 'history');
    let ok = true; let why = '';
    try { await def.run(params || {}, ctl); } catch (e) { ok = false; why = (e && e.message) || String(e); }
    if (running[lane] === j) delete running[lane];
    if (ok) { delete failed[lane]; if (viaQueue && !def.quietDone) notify('rec.queue.done', { job: T(def.t) }, 'check'); }
    else {
      failed[lane] = { kind, t: def.t, why, params };
      if (!ctl.cancelled && !def.quietFail) notify('rec.queue.failed', { job: T(def.t), why }, 'warning');
      const waiting = queue.filter((q) => q.lane === lane && q.state === 'waiting');
      waiting.forEach((q) => { q.state = 'paused'; q.reason = `${def.t} did not finish: ${why}`; });
      if (waiting[0]) notify('rec.queue.paused', { job: T(waiting[0].t), after: T(def.t) }, 'warning');
    }
    qChanged(); pump();
    return ok;
  }
  function pump() {
    for (const lane of Object.keys(LANES)) {
      if (running[lane]) continue;
      const head = queue.find((q) => q.lane === lane && q.state !== 'cancelled');
      if (!head || head.state !== 'waiting') continue;
      const def = JOBS[head.kind];
      if (!def || (def.page && def.page !== page)) continue;
      queue = queue.filter((q) => q !== head); qChanged();
      run(head.kind, head.params, true);
    }
  }
  function cancelItem(item, quiet) { queue = queue.filter((q) => q !== item); qChanged(); if (!quiet) notify('rec.queue.cancel', { job: T(item.t) }, 'x'); pump(); }
  async function retryBlocker(item) {
    const f = failed[item.lane];
    queue.filter((q) => q.lane === item.lane && q.state === 'paused').forEach((q) => { q.state = 'waiting'; q.reason = ''; });
    qChanged();
    if (f && JOBS[f.kind] && (!JOBS[f.kind].page || JOBS[f.kind].page === page)) { const ok = await run(f.kind, f.params); if (!ok) return; }
    pump();
  }
  async function runNow(item, anchor) {
    const def = JOBS[item.kind];
    if (def.page && def.page !== page) { notify('rec.skip', { n: 1, why: T(`It can only run on the ${def.pageName || def.page} page.`) }, 'warning'); return; }
    if (def.confirm) { const c = def.confirm(item.params); if (c && !(await confirmDanger(anchor, { ...c, title: `${c.title} It runs now instead of waiting.` }))) return; }
    queue = queue.filter((q) => q !== item); qChanged();
    if (running[item.lane]) { item.state = 'waiting'; item.reason = ''; queue.unshift(item); qChanged(); return; }
    run(item.kind, item.params, true);
  }
  function moveItem(item, dir) {
    const lane = queue.filter((q) => q.lane === item.lane); const i = lane.indexOf(item); const j = i + dir;
    if (j < 0 || j >= lane.length) return;
    const a = queue.indexOf(lane[i]); const b = queue.indexOf(lane[j]); [queue[a], queue[b]] = [queue[b], queue[a]]; qChanged();
  }
  // jobButton: a key that runs a job, or offers "Queue after <job>" while its lane is busy, and shows where a queued run stands.
  function jobButton(kind, label, icon, params = () => ({}), cls = 'btn.tonal.small', help = '') {
    const btn = h(`button.${cls}`, { type: 'button', title: help || null });
    const status = h('span.recjobstatus.small', { 'aria-live': 'polite' });
    const wrap = h('span.recjob', btn, status);
    btn.addEventListener('click', async () => {
      if (btn.disabled || btn.dataset.wait) return;
      btn.dataset.wait = '1';
      try { await request(kind, params(), { anchor: btn }); } finally { delete btn.dataset.wait; sync(); }
    });
    let seen = false;
    function sync() {
      if (wrap.isConnected) seen = true; else if (seen) { qListeners.delete(sync); return; }
      const def = JOBS[kind];
      if (!def) { btn.replaceChildren(ic(icon, 18), label); return; }
      const r = running[def.lane];
      const mine = queue.filter((q) => q.kind === kind);
      btn.replaceChildren(ic(icon, 18));
      if (r && r.kind === kind) { btn.disabled = true; btn.append(`${label}: ${r.text || 'running'}`); btn.setAttribute('aria-busy', 'true'); }
      else { btn.disabled = false; btn.removeAttribute('aria-busy'); btn.append(r ? `Queue after ${r.t}` : label); }
      const kids = [];
      if (r && r.kind === kind) kids.push(h('span.muted', 'Already running. This key comes back when it ends.'));
      for (const q of mine) {
        if (q.state === 'paused') kids.push(h('span.recqline', h('span.lamp.on.amber'), `${q.reason || 'Paused'} `, h('button.chip', { type: 'button', onclick: () => retryBlocker(q) }, 'Try again'), h('button.chip', { type: 'button', onclick: (e) => runNow(q, e.currentTarget) }, 'Run now'), h('button.chip', { type: 'button', onclick: () => cancelItem(q) }, 'Cancel')));
        else kids.push(h('span.recqline', h('span.lamp.on.cyan'), `Runs after ${q.after}, place ${placeOf(q)} `, h('button.chip', { type: 'button', onclick: () => cancelItem(q) }, 'Cancel'), h('button.chip', { type: 'button', onclick: () => openRecords('queue') }, 'Open the queue')));
      }
      status.replaceChildren(...kids);
    }
    qListeners.add(sync); sync();
    return wrap;
  }

  // ---------- Bulk list: search with the regex builder, multi-select, select-all with honest scope ----------
  function bulkList(o) {
    const sel = new Set(); let anchor = -1; let focusIdx = 0; let limit = o.pageSize || 150; let matcher = () => true; let vis = [];
    const sb = Site.searchBar(o.placeholder, o.label);
    const list = h('div.reclist', { role: 'listbox', 'aria-multiselectable': 'true', 'aria-label': o.label });
    const selInfo = h('span.recselinfo.mono', { 'aria-live': 'polite' });
    const more = h('button.btn.tonal.small', { type: 'button', hidden: true, onclick: () => { limit += o.pageSize || 150; draw(); } });
    const bShown = h('button.chip', { type: 'button', title: 'Tick every row that is drawn on screen right now.', onclick: () => { vis.slice(0, limit).forEach((it) => sel.add(o.id(it))); updateSel(); } });
    const bAll = h('button.chip', { type: 'button', title: 'Tick every row that matches the search and filters, including rows not drawn yet.', onclick: () => { vis.forEach((it) => sel.add(o.id(it))); updateSel(); } });
    const bNone = h('button.chip', { type: 'button', title: 'Untick everything, including ticked rows hidden by the search.', onclick: () => { sel.clear(); updateSel(); } }, 'Select none');
    const bInv = h('button.chip', { type: 'button', title: 'Tick the unticked matching rows and untick the ticked ones.', onclick: () => { vis.forEach((it) => { const id = o.id(it); if (sel.has(id)) sel.delete(id); else sel.add(id); }); updateSel(); } }, 'Invert');
    const actBtns = o.actions.map((a) => {
      const b = h(`button.btn.small${a.danger ? '.danger' : '.tonal'}`, { type: 'button', title: a.title, onclick: () => { const items = selected(); if (!items.length) { notify('rec.bulk.none', {}, 'warning'); return; } a.run(items, b); } }, ic(a.icon, 16), a.t);
      return b;
    });
    const ex = explain('selecting several', 'Tick the box on a row, or move to it with the arrow keys and press Space. Shift-click, or Shift and an arrow key, ticks a range. Ctrl+A ticks every row that matches the search. The select keys say exactly what they cover: the rows shown on screen, or every match. The action keys then work on the ticked rows only, and say which rows they skipped and why.');
    const bar = h('div.rectoolbar', h('div.row.chips', bShown, bAll, bNone, bInv, selInfo, ex.key), h('div.row.recacts', ...actBtns), ex.box);
    const wrap = h('div.recbulk', sb, o.filters || null, bar, list, more);
    const selected = () => o.items().filter((it) => sel.has(o.id(it)));
    function rowEl(it, i) {
      const id = o.id(it); const on = sel.has(id);
      const cb = h('input.reccheck', { type: 'checkbox', tabindex: '-1', 'aria-label': `Select: ${o.text(it).slice(0, 80)}` }); cb.checked = on;
      const row = h('div.recrow', { role: 'option', 'aria-selected': String(on), tabindex: i === focusIdx ? '0' : '-1', 'data-i': String(i) },
        h('label.reccheckwrap', { title: 'Select this row' }, cb, h('span.recbox', { 'aria-hidden': 'true' })), o.row(it, api));
      cb.addEventListener('click', (e) => { e.stopPropagation(); toggle(i, e.shiftKey); });
      row.addEventListener('click', (e) => { if (e.target.closest('button,a,input,summary,details,select,textarea,label')) return; toggle(i, e.shiftKey); });
      row.addEventListener('focus', () => { focusIdx = i; });
      row._rec = { it, api };
      return row;
    }
    function toggle(i, range) {
      const it = vis[i]; if (!it) return; const id = o.id(it);
      if (range && anchor >= 0) { const [a, b] = [Math.min(anchor, i), Math.max(anchor, i)]; vis.slice(a, b + 1).forEach((x) => sel.add(o.id(x))); }
      else { if (sel.has(id)) sel.delete(id); else sel.add(id); anchor = i; }
      updateSel();
    }
    function updateSel() {
      $$('.recrow', list).forEach((r) => { const it = vis[Number(r.dataset.i)]; const on = !!it && sel.has(o.id(it)); r.setAttribute('aria-selected', String(on)); const c = $('.reccheck', r); if (c) c.checked = on; });
      const visIds = new Set(vis.map(o.id)); const hidden = [...sel].filter((id) => !visIds.has(id)).length;
      selInfo.textContent = sel.size ? `${sel.size} selected${hidden ? `, ${hidden} of them hidden by the search or filters` : ''}` : 'None selected';
      actBtns.forEach((b) => { b.disabled = !sel.size; });
    }
    function draw() {
      const all = o.items(); const ids = new Set(all.map(o.id));
      for (const id of [...sel]) if (!ids.has(id)) sel.delete(id);
      vis = all.filter((it) => (!o.filter || o.filter(it)) && matcher(o.text(it)));
      const shown = vis.slice(0, limit);
      if (focusIdx >= shown.length) focusIdx = Math.max(0, shown.length - 1);
      list.replaceChildren(...(shown.length ? shown.map(rowEl) : [h('div.recempty', o.empty(all.length, vis.length))]));
      more.hidden = vis.length <= limit; more.textContent = `Show ${Math.min(o.pageSize || 150, vis.length - limit)} more (${vis.length - limit} not drawn yet)`;
      bShown.textContent = `Select the ${shown.length} shown`; bShown.hidden = !shown.length;
      bAll.textContent = `Select every match (${vis.length})`; bAll.hidden = vis.length <= shown.length;
      updateSel();
      return vis.length;
    }
    list.addEventListener('keydown', (e) => {
      const rows = $$('.recrow', list); if (!rows.length) return;
      const cur = Math.max(0, rows.indexOf(document.activeElement));
      const go = (n) => { const k = Math.max(0, Math.min(rows.length - 1, n)); rows.forEach((r, i) => r.setAttribute('tabindex', i === k ? '0' : '-1')); rows[k].focus(); focusIdx = k; if (e.shiftKey) { sel.add(o.id(vis[k])); if (anchor < 0) anchor = cur; updateSel(); } };
      if (e.target.closest('button,a,input:not(.reccheck)')) return;
      if (e.key === 'ArrowDown') { e.preventDefault(); go(cur + 1); }
      else if (e.key === 'ArrowUp') { e.preventDefault(); go(cur - 1); }
      else if (e.key === 'Home') { e.preventDefault(); go(0); }
      else if (e.key === 'End') { e.preventDefault(); go(rows.length - 1); }
      else if (e.key === ' ') { e.preventDefault(); toggle(cur, e.shiftKey); }
      else if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'a') { e.preventDefault(); vis.forEach((it) => sel.add(o.id(it))); updateSel(); }
      else if (e.key === 'Escape' && sel.size) { e.preventDefault(); e.stopPropagation(); sel.clear(); updateSel(); }
    });
    const search = Site.wireSearch(sb, { items: o.items, text: o.text, sample: () => o.items().slice(0, 40).map(o.text), onchange: (m) => { matcher = m; return draw(); } });
    const api = { el: wrap, refresh: () => search.refresh(), selected, visible: () => vis, clear: () => { sel.clear(); updateSel(); }, query: () => search.input.value, select: (id) => { sel.add(id); updateSel(); } };
    search.refresh();
    return api;
  }

  // ---------- Date range: typed dates (locale or ISO), calendar with month and year jump, presets ----------
  const ORDER = (() => { try { return new Intl.DateTimeFormat(undefined, { year: 'numeric', month: '2-digit', day: '2-digit' }).formatToParts(new Date(2006, 10, 22)).filter((p) => ['day', 'month', 'year'].includes(p.type)).map((p) => p.type); } catch { return ['month', 'day', 'year']; } })();
  const EXAMPLE = (() => { try { return new Intl.DateTimeFormat(undefined, { year: 'numeric', month: '2-digit', day: '2-digit' }).format(new Date(2026, 11, 15)); } catch { return '12/15/2026'; } })();
  function parseDate(s) {
    s = String(s || '').trim(); if (!s) return { empty: true };
    let y; let m; let d;
    const iso = s.match(/^(\d{4})[-/.](\d{1,2})(?:[-/.](\d{1,2}))?$/);
    if (iso) { if (!iso[3]) return { err: `Partial date: add the day, for example ${iso[1]}-${pad(iso[2])}-01.` }; [y, m, d] = [+iso[1], +iso[2], +iso[3]]; }
    else {
      const parts = s.split(/[\s/.\-,]+/).filter(Boolean);
      if (parts.some((p) => !/^\d+$/.test(p))) return { err: `Use numbers, like ${EXAMPLE} or 2026-12-15.` };
      if (parts.length < 3) return { err: `Partial date: it needs a day, a month and a year, like ${EXAMPLE}.` };
      if (parts.length > 3) return { err: 'Too many numbers for one date.' };
      const o = {}; ORDER.forEach((k, i) => { o[k] = +parts[i]; }); y = o.year; m = o.month; d = o.day; if (y < 100) y += 2000;
    }
    const dt = new Date(y, m - 1, d);
    if (dt.getFullYear() !== y || dt.getMonth() !== m - 1 || dt.getDate() !== d) return { err: 'That date does not exist on the calendar.' };
    return { date: dt };
  }
  function dateRange(onchange, label = 'Date range') {
    const st = { from: null, to: null, view: new Date() };
    const mk = (which) => {
      const inp = h('input.recdate', { type: 'text', inputmode: 'numeric', placeholder: `${EXAMPLE} or 2026-12-15`, 'aria-label': `${label}: ${which}`, autocomplete: 'off' });
      const err = h('span.recerr.small', { 'aria-live': 'polite' });
      inp.addEventListener('input', () => {
        const r = parseDate(inp.value);
        err.textContent = r.err || ''; inp.setAttribute('aria-invalid', r.err ? 'true' : 'false');
        if (r.err) return; // keep what was typed, keep the old filter until the date is whole
        st[which] = r.date || null; if (r.date) st.view = new Date(r.date);
        changed(false);
      });
      return { inp, err };
    };
    const f = mk('from'); const t = mk('to');
    const pop = h('div.reccal', { role: 'dialog', 'aria-label': 'Calendar', hidden: true });
    const calKey = h('button.iconkey.small', { type: 'button', 'aria-label': 'Open the calendar', 'aria-expanded': 'false', title: 'Open the calendar to pick a range: click the first day, then the last day.' }, ic('calendar', 18));
    calKey.addEventListener('click', () => { pop.hidden = !pop.hidden; calKey.setAttribute('aria-expanded', String(!pop.hidden)); if (!pop.hidden) { drawCal(); $('.recday[tabindex="0"]', pop)?.focus(); } });
    const day0 = (x) => new Date(x.getFullYear(), x.getMonth(), x.getDate());
    const now = () => day0(new Date());
    const PRESETS = [['All dates', () => [null, null]], ['Today', () => [now(), now()]], ['Last 7 days', () => [new Date(+now() - 6 * 864e5), now()]], ['Last 30 days', () => [new Date(+now() - 29 * 864e5), now()]], ['This month', () => [new Date(now().getFullYear(), now().getMonth(), 1), now()]], ['This year', () => [new Date(now().getFullYear(), 0, 1), now()]]];
    const presets = h('div.row.chips.recpresets', PRESETS.map(([l, fn]) => h('button.chip', { type: 'button', 'aria-pressed': 'false', 'data-p': l, onclick: () => { const [a, b] = fn(); st.from = a; st.to = b; changed(true, l); } }, l)));
    function changed(writeText, preset) {
      if (writeText) { f.inp.value = st.from ? isoDay(st.from) : ''; t.inp.value = st.to ? isoDay(st.to) : ''; f.err.textContent = ''; t.err.textContent = ''; }
      $$('.chip', presets).forEach((c) => c.setAttribute('aria-pressed', String(c.dataset.p === preset)));
      if (!pop.hidden) drawCal();
      onchange();
    }
    let pick = 0;
    function drawCal() {
      const v = st.view; const y = v.getFullYear(); const mo = v.getMonth();
      const months = Array.from({ length: 12 }, (_, i) => new Intl.DateTimeFormat(loc(), { month: 'long' }).format(new Date(2000, i, 1)));
      const mSel = h('select.recsel', { 'aria-label': 'Month', onchange: (e) => { st.view = new Date(y, +e.target.value, 1); drawCal(); } }, months.map((n, i) => { const o = h('option', { value: i }, n); if (i === mo) o.selected = true; return o; }));
      const years = []; for (let k = new Date().getFullYear() + 1; k >= 2015; k--) years.push(k);
      const ySel = h('select.recsel', { 'aria-label': 'Year', onchange: (e) => { st.view = new Date(+e.target.value, mo, 1); drawCal(); } }, years.map((k) => { const o = h('option', { value: k }, String(k)); if (k === y) o.selected = true; return o; }));
      const first = new Date(y, mo, 1); const startPad = (first.getDay() + 6) % 7; const days = new Date(y, mo + 1, 0).getDate();
      const head = Array.from({ length: 7 }, (_, i) => h('span.recdow', new Intl.DateTimeFormat(loc(), { weekday: 'narrow' }).format(new Date(2024, 0, 1 + i))));
      const focusDay = st.from && st.from.getMonth() === mo && st.from.getFullYear() === y ? st.from.getDate() : 1;
      const cells = [];
      for (let i = 0; i < startPad; i++) cells.push(h('span'));
      for (let dd = 1; dd <= days; dd++) {
        const dt = new Date(y, mo, dd);
        const inR = st.from && st.to && dt >= st.from && dt <= st.to; const edge = (st.from && +dt === +st.from) || (st.to && +dt === +st.to);
        cells.push(h(`button.recday${inR ? '.inrange' : ''}${edge ? '.edge' : ''}${+dt === +now() ? '.today' : ''}`, { type: 'button', tabindex: dd === focusDay ? '0' : '-1', 'aria-pressed': String(!!edge), 'aria-label': fmtDay(dt), 'data-d': dd,
          onclick: () => { if (pick === 0 || !st.from) { st.from = dt; st.to = dt; pick = 1; } else { if (dt < st.from) { st.to = st.from; st.from = dt; } else st.to = dt; pick = 0; } changed(true); } }, String(dd)));
      }
      const grid = h('div.recgrid', { role: 'group', 'aria-label': `${months[mo]} ${y}` }, ...head, ...cells);
      grid.addEventListener('keydown', (e) => {
        const b = e.target.closest('.recday'); if (!b) return; const dd = +b.dataset.d;
        const mv = { ArrowLeft: -1, ArrowRight: 1, ArrowUp: -7, ArrowDown: 7 }[e.key]; if (!mv) return;
        e.preventDefault(); const nd = new Date(y, mo, dd + mv);
        if (nd.getMonth() !== mo) { st.view = nd; drawCal(); }
        const target = $(`.recday[data-d="${nd.getDate()}"]`, pop); if (target) { $$('.recday', pop).forEach((x) => x.setAttribute('tabindex', '-1')); target.setAttribute('tabindex', '0'); target.focus(); }
      });
      pop.replaceChildren(
        h('div.row.reccalhead', h('button.iconkey.small', { type: 'button', 'aria-label': 'Previous month', onclick: () => { st.view = new Date(y, mo - 1, 1); drawCal(); } }, ic('up', 16)), mSel, ySel, h('button.iconkey.small', { type: 'button', 'aria-label': 'Next month', onclick: () => { st.view = new Date(y, mo + 1, 1); drawCal(); } }, ic('down', 16))),
        grid,
        h('div.row', h('span.small.muted.grow', pick ? 'Now click the last day of the range.' : 'Click the first day, then the last day.'), h('button.btn.tonal.small', { type: 'button', onclick: () => { pop.hidden = true; calKey.setAttribute('aria-expanded', 'false'); calKey.focus(); } }, 'Done')));
    }
    pop.addEventListener('keydown', (e) => { if (e.key === 'Escape') { e.stopPropagation(); pop.hidden = true; calKey.setAttribute('aria-expanded', 'false'); calKey.focus(); } });
    const ex = explain('the date range', `Type a start and end date in your own format (${EXAMPLE}) or as 2026-12-15, or open the calendar and click the first and last day. Month and year lists jump straight there. A date that is not finished or not real is pointed out under the box, and what you typed stays put. Leave a box empty for no limit on that side.`);
    const el = h('div.recrange', h('div.row', h('label.recfield', h('span.lbl', 'From'), f.inp), h('label.recfield', h('span.lbl', 'To'), t.inp), calKey, ex.key), h('div.row', f.err, t.err), pop, presets, ex.box);
    return {
      el,
      test: (ts) => (!st.from || ts >= +st.from) && (!st.to || ts < +st.to + 864e5),
      active: () => !!(st.from || st.to),
      describe: () => (st.from || st.to ? `${st.from ? isoDay(st.from) : 'the beginning'} to ${st.to ? isoDay(st.to) : 'today'}` : 'all dates'),
    };
  }

  // ---------- The records drawer: notifications, history, queue, export and import ----------
  let tab = 'notes'; let opener = null;
  const TABS = [['notes', 'Notifications', 'bell'], ['hist', 'History', 'history'], ['queue', 'Queue', 'queue'], ['data', 'Export and import', 'download']];
  function openRecords(which) {
    tab = which || tab;
    const existing = $('.recdrawer.open');
    if (existing) { drawTabs(existing); return; }
    opener = document.activeElement;
    Site.closeLayer();
    const scrim = h('div.scrim', { onclick: () => Site.closeLayer() });
    const d = h('aside.drawer.recdrawer', { role: 'dialog', 'aria-modal': 'true', 'aria-label': 'Records' });
    document.body.append(scrim, d);
    drawTabs(d);
    requestAnimationFrame(() => d.classList.add('open'));
    const mo = new MutationObserver(() => { if (!d.isConnected) { mo.disconnect(); notesListeners.clear(); histListeners.clear(); try { opener?.focus?.({ preventScroll: true }); } catch { /* gone */ } } });
    mo.observe(document.body, { childList: true });
  }
  function drawTabs(d) {
    notesListeners.clear(); histListeners.clear();
    const rail = h('div.recrail', { role: 'tablist', 'aria-label': 'Records' }, TABS.map(([id, label, icon]) =>
      h('button.railkey', { type: 'button', role: 'tab', id: `rec-tab-${id}`, 'aria-selected': String(id === tab), 'aria-controls': 'rec-panel', onclick: () => { tab = id; drawTabs(d); $(`#rec-tab-${id}`)?.focus(); } },
        h(`span.lamp${id === tab ? '.on' : ''}`), ic(icon, 16), label, id === 'notes' && unread() ? h('span.recpill', String(unread())) : null)));
    rail.addEventListener('keydown', (e) => {
      const i = TABS.findIndex(([id]) => id === tab); const k = { ArrowRight: 1, ArrowDown: 1, ArrowLeft: -1, ArrowUp: -1 }[e.key];
      if (!k) return; e.preventDefault(); tab = TABS[(i + k + TABS.length) % TABS.length][0]; drawTabs(d); $(`#rec-tab-${tab}`)?.focus();
    });
    const panel = h('div.recpanel', { id: 'rec-panel', role: 'tabpanel', 'aria-labelledby': `rec-tab-${tab}` });
    d.replaceChildren(
      h('div.row', Site.dialogTitle('🗂️', 'Records'), h('span.grow'), h('a.btn.tonal.small', { href: 'changelog.html', title: 'Open the changelog page: every change to this project, live from GitHub.' }, Site.ic('book', 16), 'Changelog'), h('button.iconkey', { type: 'button', 'aria-label': 'Close records', onclick: () => Site.closeLayer() }, Site.ic('x', 20))),
      h('p.small.muted.recnote', 'Kept in this browser only. Nothing here is sent anywhere.'),
      rail, panel);
    ({ notes: notesTab, hist: histTab, queue: queueTab, data: dataTab })[tab](panel);
  }

  // Bin: the last deleted batch for each list, so a bulk delete can be undone.
  const trash = () => load(LS.trash, {});
  function toTrash(where, items) { const t = trash(); t[where] = { at: Date.now(), items }; store(LS.trash, t); }
  function fromTrash(where) { const t = trash(); const got = t[where]; delete t[where]; store(LS.trash, t); return got ? got.items : []; }

  function notesTab(panel) {
    let unreadOnly = false; const kinds = new Set();
    const kindChips = h('div.row.chips.reckinds');
    const drawKinds = () => {
      const counts = {}; notes.forEach((n) => { const k = lampFor(n.kind) === 'amber' || lampFor(n.kind) === 'red' ? 'Warnings' : n.kind === 'check' ? 'Done' : 'Information'; counts[k] = (counts[k] || 0) + 1; });
      kindChips.replaceChildren(...['Warnings', 'Done', 'Information'].map((k) => h('button.chip', { type: 'button', 'aria-pressed': String(kinds.has(k)), title: `Show only ${k.toLowerCase()}. Pick more than one to combine them.`, onclick: () => { if (kinds.has(k)) kinds.delete(k); else kinds.add(k); drawKinds(); api.refresh(); } }, `${k} ${counts[k] || 0}`)));
    };
    const kindOf = (n) => (lampFor(n.kind) === 'amber' || lampFor(n.kind) === 'red' ? 'Warnings' : n.kind === 'check' ? 'Done' : 'Information');
    const filters = h('div.recfilters', h('div.row', Site.lever('Unread only', false, (v) => { unreadOnly = v; api.refresh(); }), kindChips));
    const api = bulkList({
      label: 'Search notifications', placeholder: 'Search notifications, for example demo or theme',
      items: () => notes, id: (n) => n.id, text: (n) => n.text, filters,
      filter: (n) => (!unreadOnly || !n.read) && (!kinds.size || kinds.has(kindOf(n))),
      empty: (all) => (all ? 'No notification matches the search and filters. Clear the search or switch off the filters to see them all.' : 'No notifications yet. Messages this site shows you, like theme changes and demo results, are kept here.'),
      row: (n) => h('div.recitem' + (n.read ? '' : '.unread'),
        h(`span.lamp.on.${lampFor(n.kind) || 'g'}`, { title: kindOf(n) }),
        h('div.recmain', h('div.rectext', n.text), h('div.recmeta.mono', h('time', { datetime: new Date(n.at).toISOString() }, fmtFull(n.at)), ` · ${n.page || 'site'}`, n.read ? '' : h('span.tag', 'New'))),
        h('button.iconkey.small', { type: 'button', 'aria-label': n.read ? 'Mark as unread' : 'Mark as read', title: n.read ? 'Mark as unread' : 'Mark as read', onclick: () => { n.read = !n.read; notesChanged(); } }, ic(n.read ? 'unread' : 'read', 16))),
      actions: [
        { t: 'Mark read', icon: 'read', title: 'Mark the ticked notifications as read.', run: (items) => { const k = items.filter((n) => !n.read); k.forEach((n) => { n.read = true; }); notesChanged(); notify('rec.notes.read', { n: k.length }); if (items.length > k.length) notify('rec.skip', { n: items.length - k.length, why: T('they were already read.') }, 'info'); } },
        { t: 'Mark unread', icon: 'unread', title: 'Mark the ticked notifications as unread.', run: (items) => { const k = items.filter((n) => n.read); k.forEach((n) => { n.read = false; }); notesChanged(); notify('rec.notes.unread', { n: k.length }); if (items.length > k.length) notify('rec.skip', { n: items.length - k.length, why: T('they were already unread.') }, 'info'); } },
        { t: 'Export', icon: 'download', title: 'Download the ticked notifications as JSON or CSV. Only ticked rows are included.', run: (items, b) => exportPicker(b, { notifications: items }) },
        { t: 'Delete', icon: 'trash', danger: true, title: 'Delete the ticked notifications. They go to a bin you can restore from.', run: async (items, b) => {
          if (!(await confirmDanger(b, { title: `Delete ${items.length} notification${items.length === 1 ? '' : 's'}?`, lines: items.map((n) => `${fmtFull(n.at)}: ${n.text}`), verb: 'delete' }))) return;
          const ids = new Set(items.map((n) => n.id)); toTrash('notes', items); notes = notes.filter((n) => !ids.has(n.id)); notesChanged();
          record({ kind: 'trash', label: `Deleted ${items.length} notifications` }); notify('rec.notes.deleted', { n: items.length }, 'x'); drawTop();
        } },
      ],
    });
    const top = h('div.row.rectop');
    function drawTop() {
      const binned = (trash().notes || {}).items || [];
      top.replaceChildren(
        h('button.btn.tonal.small', { type: 'button', title: 'Mark every notification as read. The bell lamp goes dark.', onclick: () => { const k = notes.filter((n) => !n.read); k.forEach((n) => { n.read = true; }); notesChanged(); notify('rec.notes.read', { n: k.length }); } }, ic('read', 16), 'Mark all read'),
        jobButton('notes-clear', 'Clear all', 'trash', () => ({}), 'btn.tonal.small', 'Delete every notification. They go to a bin you can restore from.'),
        ...(binned.length ? [h('button.btn.tonal.small', { type: 'button', title: 'Bring back the notifications from the last delete.', onclick: () => { const back = fromTrash('notes'); const have = new Set(notes.map((n) => n.id)); const add = back.filter((n) => !have.has(n.id)); notes = notes.concat(add).sort((a, b) => b.at - a.at).slice(0, NOTE_CAP); notesChanged(); record({ kind: 'trash', label: `Restored ${add.length} notifications` }); notify('rec.notes.restored', { n: add.length }, 'check'); drawTop(); } }, ic('restore', 16), `Restore deleted (${binned.length})`)] : []));
    }
    drawTop(); drawKinds();
    const ex = explain('the notification centre', `Every message this site shows, kept here after the pop-up fades, newest first, up to ${NOTE_CAP}. Times are in your own time zone, ${tzLabel()}, on a 24-hour clock. The lamp shows the kind: red or amber for warnings, green for done, cyan for information. The round key on each row marks it read or unread. Clear all and Delete ask you to hold a key first and keep a copy in a bin, so Restore deleted can bring them back.`);
    panel.append(h('div.row', h('h3.rech', 'Notification centre'), ex.key), ex.box, top, api.el);
    notesListeners.add(() => { drawKinds(); api.refresh(); });
  }

  function histTab(panel) {
    const kinds = new Set();
    const chips = h('div.row.chips.reckinds');
    const range = dateRange(() => api.refresh(), 'History dates');
    function drawChips() {
      const counts = {}; hist.forEach((e) => { counts[e.kind] = (counts[e.kind] || 0) + 1; });
      const present = Object.keys(KINDS).filter((k) => counts[k] || kinds.has(k)).concat(Object.keys(counts).filter((k) => !KINDS[k]));
      chips.replaceChildren(h('button.chip', { type: 'button', 'aria-pressed': String(!kinds.size), onclick: () => { kinds.clear(); drawChips(); api.refresh(); } }, `All kinds ${hist.length}`),
        ...present.map((k) => h('button.chip', { type: 'button', 'aria-pressed': String(kinds.has(k)), title: 'Pick more than one kind to combine them.', onclick: () => { if (kinds.has(k)) kinds.delete(k); else kinds.add(k); drawChips(); api.refresh(); } }, `${KINDS[k] || k} ${counts[k] || 0}`)));
    }
    const undoable = (e) => (e.kind === 'setting' || e.kind === 'undo') && e.key && e.key in S && JSON.stringify(S[e.key]) === JSON.stringify(e.val);
    const whyNot = (e) => (!(e.kind === 'setting' || e.kind === 'undo') ? 'only setting changes can be undone' : !(e.key in S) ? 'that setting no longer exists' : 'that setting was changed again later; undo the newer change first');
    function undo(entries) {
      const ok = entries.filter(undoable); const skipped = entries.filter((e) => !undoable(e));
      // One undo per setting: the newest change wins, older ones of the same setting are skipped.
      const seen = new Set(); const run = [];
      for (const e of ok.sort((a, b) => b.at - a.at)) { if (seen.has(e.key)) { skipped.push(e); continue; } seen.add(e.key); run.push(e); }
      for (const e of run) {
        tagNext = { kind: 'undo', of: e.id };
        try { Site.set(e.key, clone(e.old)); } finally { tagNext = null; }
        notify('rec.hist.undo', { what: e.label }, 'history');
      }
      if (run.length && run.some((e) => e.key === 'lang')) { Site.loadDict().then(() => Site.translate()); }
      if (skipped.length) notify('rec.skip', { n: skipped.length, why: T([...new Set(skipped.map(whyNot))].join('; ') + '.') }, 'info');
    }
    const api = bulkList({
      label: 'Search history', placeholder: 'Search history, for example theme or demo',
      items: () => hist, id: (e) => e.id, text: (e) => `${e.label} ${KINDS[e.kind] || e.kind} ${e.page || ''}`,
      filters: h('div.recfilters', chips, range.el),
      filter: (e) => (!kinds.size || kinds.has(e.kind)) && range.test(e.at),
      empty: (all) => (all ? `Nothing matches${kinds.size ? ` the kinds ${[...kinds].map((k) => KINDS[k] || k).join(', ')},` : ''} ${range.active() ? `the dates ${range.describe()},` : ''} and the search. Loosen one of them to see more.` : S.recHistory === false ? 'History is off, so nothing is being recorded. Switch Record history on to start.' : 'Nothing recorded yet. Pages you open, settings you change, demo runs and searches will show up here.'),
      row: (e) => h('div.recitem',
        h(`span.lamp.on.${KINDLAMP[e.kind] || 'g'}`, { title: KINDS[e.kind] || e.kind }),
        h('div.recmain', h('div.rectext', e.label), h('div.recmeta.mono', h('time', { datetime: new Date(e.at).toISOString() }, fmtFull(e.at)), ` · ${KINDS[e.kind] || e.kind} · ${e.page || 'site'}`)),
        undoable(e) ? h('button.btn.tonal.small', { type: 'button', title: `Put ${settingName(e.key)} back to ${words(e.key, e.old)}. The undo is recorded too, so it can be undone.`, onclick: () => undo([e]) }, ic('undo', 16), 'Undo') : null),
      actions: [
        { t: 'Undo', icon: 'undo', title: 'Undo the ticked setting changes. Other kinds are skipped and listed.', run: (items) => undo(items) },
        { t: 'Export', icon: 'download', title: 'Download the ticked entries as JSON or CSV.', run: (items, b) => exportPicker(b, { history: items }) },
        { t: 'Delete', icon: 'trash', danger: true, title: 'Delete the ticked entries. They go to a bin you can restore from.', run: async (items, b) => {
          if (!(await confirmDanger(b, { title: `Delete ${items.length} history entr${items.length === 1 ? 'y' : 'ies'}?`, lines: items.map((e) => `${fmtFull(e.at)}: ${e.label}`), verb: 'delete' }))) return;
          const ids = new Set(items.map((e) => e.id)); toTrash('hist', items); hist = hist.filter((e) => !ids.has(e.id)); histChanged();
          record({ kind: 'trash', label: `Deleted ${items.length} history entries` }); notify('rec.hist.deleted', { n: items.length }, 'x'); drawTop();
        } },
      ],
    });
    const top = h('div.row.rectop');
    function drawTop() {
      const binned = (trash().hist || {}).items || [];
      top.replaceChildren(
        Site.lever('Record history', S.recHistory !== false, (v) => { Site.set('recHistory', v); notify(v ? 'rec.hist.on' : 'rec.hist.off', {}, 'history'); }),
        jobButton('hist-clear', 'Clear all', 'trash', () => ({}), 'btn.tonal.small', 'Delete every history entry. They go to a bin you can restore from.'),
        ...(binned.length ? [h('button.btn.tonal.small', { type: 'button', title: 'Bring back the entries from the last delete.', onclick: () => { const back = fromTrash('hist'); const have = new Set(hist.map((e) => e.id)); const add = back.filter((e) => !have.has(e.id)); hist = hist.concat(add).sort((a, b) => b.at - a.at); histChanged(); record({ kind: 'trash', label: `Restored ${add.length} history entries` }); notify('rec.hist.restored', { n: add.length }, 'check'); drawTop(); } }, ic('restore', 16), `Restore deleted (${binned.length})`)] : []));
    }
    drawTop(); drawChips();
    const ex = explain('local history', `A record of what you did on this site in this browser: pages you opened, settings you changed with the old and new value, live demo runs, searches, exports, imports and deletions. Setting changes have an Undo key; an undo is recorded as a new entry, so it can be undone in turn. Filter by kind (more than one at once), by dates and by text, and they combine. It keeps the newest ${histMax()} entries and is never sent anywhere. Record history switches recording off without deleting what is already here.`);
    panel.append(h('div.row', h('h3.rech', 'Local history'), ex.key), ex.box, top, api.el);
    histListeners.add(() => { drawChips(); api.refresh(); });
  }

  function queueTab(panel) {
    const runBox = h('div.recrunning');
    const api = bulkList({
      label: 'Search the queue', placeholder: 'Search queued jobs',
      items: () => queue, id: (q) => q.id, text: (q) => `${q.t} ${q.after} ${LANES[q.lane]} ${q.state}`,
      empty: (all) => (all ? 'No queued job matches the search.' : 'Nothing is waiting. When a job has to wait for another one, its key offers Queue after, and it shows up here.'),
      row: (q) => {
        const def = JOBS[q.kind]; const wrongPage = def && def.page && def.page !== page;
        return h('div.recitem',
          h(`span.lamp.on.${q.state === 'paused' ? 'amber' : 'cyan'}`, { title: q.state === 'paused' ? 'Paused' : 'Waiting' }),
          h('div.recmain', h('div.rectext', `${placeOf(q)}. ${q.t}`),
            h('div.recmeta.mono', q.state === 'paused' ? q.reason : wrongPage ? `Runs when you open the ${def.pageName || def.page} page` : `Waits for ${q.after}`, ` · queued ${fmtFull(q.at)} · ${LANES[q.lane]}${q.volatile ? ' · too big to keep across a reload' : ''}${q.confirmed ? ' · confirmed when queued' : ''}`),
            q.state === 'paused' ? h('div.row.chips', h('button.chip', { type: 'button', onclick: () => retryBlocker(q) }, 'Try again'), h('button.chip', { type: 'button', onclick: (e) => runNow(q, e.currentTarget) }, 'Run now'), h('button.chip', { type: 'button', onclick: () => cancelItem(q) }, 'Cancel')) : null),
          h('div.record',
            h('button.iconkey.small', { type: 'button', 'aria-label': 'Move up', title: 'Move up', onclick: () => moveItem(q, -1) }, ic('up', 16)),
            h('button.iconkey.small', { type: 'button', 'aria-label': 'Move down', title: 'Move down', onclick: () => moveItem(q, 1) }, ic('down', 16)),
            h('button.iconkey.small', { type: 'button', 'aria-label': `Cancel ${q.t}`, title: 'Cancel', onclick: () => cancelItem(q) }, Site.ic('x', 16))));
      },
      actions: [{ t: 'Cancel', icon: 'x', title: 'Cancel the ticked queued jobs. They will not run.', run: (items) => { items.forEach((q) => cancelItem(q, true)); notify('rec.queue.cancel', { job: `${items.length} queued job${items.length === 1 ? '' : 's'}` }, 'x'); } }],
    });
    function drawRun() {
      const lanes = Object.entries(running);
      runBox.replaceChildren(...[h('div.eyebrow', 'Running now'), ...(lanes.length ? lanes.map(([lane, j]) => h('div.recrun', h('span.lamp.on'), h('div.recmain', h('div.rectext', j.t), h('div.recmeta.mono', `${LANES[lane]} · started ${fmtTime(j.at)} · ${j.text || ''}`), progressBar(j.f, j.t)),
        j.ctl && j.ctl.cancel ? h('button.btn.tonal.small', { type: 'button', onclick: () => j.ctl.cancel() }, 'Cancel') : null)) : [h('p.small.muted', 'No job is running.')]),
      Object.keys(failed).length ? h('div.small.recwarn', ...Object.values(failed).map((f) => h('div', h('span.lamp.on.amber'), ` ${f.t} did not finish: ${f.why}`))) : null,
      queue.length ? h('button.btn.tonal.small', { type: 'button', onclick: () => { const n = queue.length; queue = []; qChanged(); notify('rec.queue.cancel', { job: `${n} queued job${n === 1 ? '' : 's'}` }, 'x'); } }, Site.ic('x', 16), 'Cancel all') : null].filter(Boolean));
    }
    const ex = explain('the queue', 'When a job has to wait for another one, like loading the changelog while it is already loading, or a demo scan while one is running, its key says Queue after and the job waits here instead of being greyed out. Each waiting job starts by itself as soon as the one ahead ends. Reorder with the arrows, cancel one or all. If the job ahead fails, the waiting job pauses with Try again, Run now and Cancel. Anything that needs a confirmation asks when you queue it, never later. The queue survives a page reload in this browser.');
    panel.append(h('div.row', h('h3.rech', 'Queue'), ex.key), ex.box, runBox, api.el);
    const f = () => { if (!panel.isConnected) { qListeners.delete(f); return; } drawRun(); api.refresh(); };
    qListeners.add(f); drawRun();
  }
  function progressBar(f, label) {
    const known = typeof f === 'number' && f > 0;
    return h(`div.recbar${known ? '' : '.indet'}`, { role: 'progressbar', 'aria-label': label, 'aria-valuemin': '0', 'aria-valuemax': '100', 'aria-valuenow': known ? String(Math.round(f * 100)) : null },
      h('span', { style: { width: known ? `${Math.round(f * 100)}%` : '35%' } }));
  }

  // ---------- Export and import ----------
  const SCHEMA = 'material-aws-nuke-site-data';
  const VERSION = 1;
  const OWN = new Set(Object.values(LS));
  const isVocab = (k) => /^uh-?vocab/i.test(k);
  const looksSecret = (k) => /(pass(word)?|secret|token|cred|auth|otp|launch-?code|\bpin\b|-pin|pin-|^uh-school$|^uh-locks?\b|^uh-ladder$)/i.test(k);
  function moduleKeys() {
    const out = { keep: [], vocab: [], secret: [] };
    for (let i = 0; i < localStorage.length; i++) {
      const k = localStorage.key(i);
      if (!k || k === 'man-site' || OWN.has(k)) continue;
      if (isVocab(k)) out.vocab.push(k); else if (!/^uh-/.test(k)) continue; else if (looksSecret(k)) out.secret.push(k); else out.keep.push(k);
    }
    return out;
  }
  function settingsForExport() { const o = {}; for (const [k, v] of Object.entries(S)) if (!isVocab(k) && !looksSecret(k)) o[k] = clone(v); return o; }
  function buildData(sel) {
    const data = { schema: SCHEMA, version: VERSION, exported: new Date().toISOString(), encoding: 'UTF-8', lineEndings: 'LF', source: location.origin + location.pathname.replace(/[^/]*$/, ''), timeZone: tzName,
      excluded: ['Anything the personal vocabulary module keeps (keys starting uh-vocab).'] };
    if (sel.settings) data.settings = settingsForExport();
    if (sel.modules) { data.modules = {}; for (const k of moduleKeys().keep) data.modules[k] = localStorage.getItem(k); }
    if (sel.history) data.history = clone(sel.history === true ? hist : sel.history);
    if (sel.notifications) data.notifications = clone(sel.notifications === true ? notes : sel.notifications);
    const sk = moduleKeys().secret; if (sk.length) data.excluded.push(`Left out because the name suggests a secret: ${sk.join(', ')}.`);
    return data;
  }
  const countData = (d) => (d.settings ? Object.keys(d.settings).length : 0) + (d.modules ? Object.keys(d.modules).length : 0) + (d.history || []).length + (d.notifications || []).length;
  const csvCell = (v) => { const s = v == null ? '' : String(v); return /[",\n\r]/.test(s) ? `"${s.replace(/"/g, '""')}"` : s; };
  const CSV_COLS = ['section', 'id', 'time', 'kind', 'label', 'key', 'value', 'extra'];
  function toCSV(d) {
    const rows = [CSV_COLS];
    rows.push(['meta', '', d.exported, '', `${d.schema} version ${d.version}`, 'schema', JSON.stringify({ schema: d.schema, version: d.version, encoding: d.encoding, lineEndings: d.lineEndings, source: d.source, timeZone: d.timeZone, excluded: d.excluded }), '']);
    for (const [k, v] of Object.entries(d.settings || {})) rows.push(['setting', '', '', typeof v, settingName(k), k, JSON.stringify(v), '']);
    for (const [k, v] of Object.entries(d.modules || {})) rows.push(['module', '', '', '', '', k, v, '']);
    for (const e of d.history || []) { const { id, at, kind, label, ...rest } = e; rows.push(['history', id, new Date(at).toISOString(), kind, label, e.key || '', '', JSON.stringify(rest)]); }
    for (const n of d.notifications || []) { const { id, at, kind, text, ...rest } = n; rows.push(['notification', id, new Date(at).toISOString(), kind, text, n.mid || '', '', JSON.stringify(rest)]); }
    return rows.map((r) => r.map(csvCell).join(',')).join('\n') + '\n';
  }
  function parseCSV(text) {
    const rows = []; let row = []; let cell = ''; let q = false;
    for (let i = 0; i < text.length; i++) {
      const c = text[i];
      if (q) { if (c === '"') { if (text[i + 1] === '"') { cell += '"'; i++; } else q = false; } else cell += c; }
      else if (c === '"') q = true; else if (c === ',') { row.push(cell); cell = ''; }
      else if (c === '\n' || c === '\r') { if (c === '\r' && text[i + 1] === '\n') i++; row.push(cell); rows.push(row); row = []; cell = ''; }
      else cell += c;
    }
    if (q) throw new Error('A quoted cell is never closed.');
    if (cell || row.length) { row.push(cell); rows.push(row); }
    return rows.filter((r) => r.length > 1 || r[0]);
  }
  function fromCSV(text) {
    const rows = parseCSV(text.replace(/^﻿/, ''));
    if (!rows.length || rows[0].join(',') !== CSV_COLS.join(',')) throw new Error(`The first row must be the column names: ${CSV_COLS.join(',')}.`);
    const d = {}; let line = 1;
    for (const r of rows.slice(1)) {
      line++;
      const [section, id, time, kind, label, key, value, extra] = r;
      const parse = (s, what) => { try { return s ? JSON.parse(s) : {}; } catch { throw new Error(`Row ${line}: the ${what} column is not valid JSON.`); } };
      if (section === 'meta') Object.assign(d, parse(value, 'value'));
      else if (section === 'setting') { (d.settings = d.settings || {})[key] = parse(value, 'value'); }
      else if (section === 'module') { (d.modules = d.modules || {})[key] = value; }
      else if (section === 'history') { (d.history = d.history || []).push({ ...parse(extra, 'extra'), id, at: Date.parse(time), kind, label }); }
      else if (section === 'notification') { (d.notifications = d.notifications || []).push({ ...parse(extra, 'extra'), id, at: Date.parse(time), kind, text: label, mid: key }); }
      else throw new Error(`Row ${line}: unknown section "${section}".`);
    }
    return d;
  }
  // validate(data) returns { errors, warnings, plan }. Nothing is changed here.
  function validate(d) {
    const errors = []; const warnings = []; const plan = { settings: {}, modules: {}, history: [], notifications: [], skippedSettings: [] };
    if (!d || typeof d !== 'object' || Array.isArray(d)) { errors.push('The file does not hold a data object.'); return { errors, warnings, plan }; }
    if (d.schema !== SCHEMA) errors.push(`The schema is "${d.schema || 'missing'}", expected "${SCHEMA}".`);
    if (!Number.isInteger(d.version)) errors.push('The schema version is missing.');
    else if (d.version > VERSION) errors.push(`The file uses schema version ${d.version}, newer than this site understands (${VERSION}).`);
    if (d.settings != null && (typeof d.settings !== 'object' || Array.isArray(d.settings))) errors.push('settings must be an object.');
    if (d.history != null && !Array.isArray(d.history)) errors.push('history must be a list.');
    if (d.notifications != null && !Array.isArray(d.notifications)) errors.push('notifications must be a list.');
    if (d.modules != null && (typeof d.modules !== 'object' || Array.isArray(d.modules))) errors.push('modules must be an object.');
    if (errors.length) return { errors, warnings, plan };
    for (const [k, v] of Object.entries(d.settings || {})) {
      if (isVocab(k) || looksSecret(k)) { plan.skippedSettings.push(`${k} (never imported)`); continue; }
      const def = Site.DEFAULTS[k];
      if (def !== undefined && def !== null && v !== null && typeof def !== typeof v && !(typeof def === 'object' && typeof v === 'object')) { plan.skippedSettings.push(`${settingName(k)}: expected ${typeof def}, got ${typeof v}`); continue; }
      if (JSON.stringify(S[k]) !== JSON.stringify(v)) plan.settings[k] = v;
    }
    for (const [k, v] of Object.entries(d.modules || {})) {
      if (isVocab(k)) { warnings.push(`${k} is personal vocabulary and is never imported.`); continue; }
      if (!/^uh-/.test(k) || OWN.has(k) || looksSecret(k)) { warnings.push(`${k} is not a module setting this import may write, so it is skipped.`); continue; }
      if (typeof v !== 'string') { warnings.push(`${k} must be text, so it is skipped.`); continue; }
      if (localStorage.getItem(k) !== v) plan.modules[k] = v;
    }
    const haveH = new Set(hist.map((e) => e.id)); const haveN = new Set(notes.map((n) => n.id));
    (d.history || []).forEach((e, i) => {
      if (!e || typeof e.id !== 'string' || !Number.isFinite(e.at) || typeof e.kind !== 'string' || typeof e.label !== 'string') { errors.push(`History entry ${i + 1} is missing its id, time, kind or label.`); return; }
      if (!haveH.has(e.id)) plan.history.push(e);
    });
    (d.notifications || []).forEach((n, i) => {
      if (!n || typeof n.id !== 'string' || !Number.isFinite(n.at) || typeof n.text !== 'string') { errors.push(`Notification ${i + 1} is missing its id, time or text.`); return; }
      if (!haveN.has(n.id)) plan.notifications.push({ id: n.id, at: n.at, text: n.text, kind: String(n.kind || 'info'), read: !!n.read, mid: String(n.mid || ''), page: String(n.page || '') });
    });
    const dupH = (d.history || []).length - plan.history.length; const dupN = (d.notifications || []).length - plan.notifications.length;
    if (dupH > 0 && !errors.length) warnings.push(`${dupH} history entr${dupH === 1 ? 'y is' : 'ies are'} already here and will be left as they are.`);
    if (dupN > 0 && !errors.length) warnings.push(`${dupN} notification${dupN === 1 ? ' is' : 's are'} already here and will be left as they are.`);
    return { errors, warnings, plan };
  }
  function exportPicker(anchor, data) {
    $$('.recexpick').forEach((x) => x.remove());
    const d = buildData(data);
    const n = countData(d);
    const box = h('div.recexpick.recconfirm', { role: 'dialog', 'aria-label': 'Export the ticked rows' },
      h('b', `Export ${n} ticked row${n === 1 ? '' : 's'}`),
      h('p.small.muted', 'Only the ticked rows go into the file. UTF-8, LF line endings, schema material-aws-nuke-site-data version 1.'),
      h('div.row',
        h('button.btn.small', { type: 'button', onclick: () => { download(`material-aws-nuke-selection-${stamp()}.json`, `${JSON.stringify(d, null, 2)}\n`, 'application/json'); notify('rec.export.done', { n, fmt: 'JSON' }, 'download'); record({ kind: 'data', label: `Exported ${n} ticked rows as JSON` }); box.remove(); } }, 'JSON'),
        h('button.btn.small', { type: 'button', onclick: () => { download(`material-aws-nuke-selection-${stamp()}.csv`, toCSV(d), 'text/csv'); notify('rec.export.done', { n, fmt: 'CSV' }, 'download'); record({ kind: 'data', label: `Exported ${n} ticked rows as CSV` }); box.remove(); } }, 'CSV'),
        h('button.btn.tonal.small', { type: 'button', onclick: () => box.remove() }, 'Cancel')));
    box.addEventListener('keydown', (e) => { if (e.key === 'Escape') { e.stopPropagation(); box.remove(); anchor.focus(); } });
    (anchor.closest('.rectoolbar') || anchor.parentElement).after(box);
    $('button', box).focus();
  }
  function dataTab(panel) {
    const sel = { settings: true, modules: true, history: true, notifications: true };
    let fmt = 'json';
    const mk = moduleKeys();
    const preview = h('pre.recpre.nolang', { tabindex: '0', 'aria-label': 'Preview of the export' });
    const facts = h('div.small.muted');
    function current() { return buildData({ settings: sel.settings, modules: sel.modules && mk.keep.length > 0, history: sel.history, notifications: sel.notifications }); }
    function drawPreview() {
      const d = current(); const text = fmt === 'json' ? JSON.stringify(d, null, 2) : toCSV(d);
      const lines = text.split('\n'); preview.textContent = lines.slice(0, 60).join('\n') + (lines.length > 60 ? `\n… ${lines.length - 60} more lines` : '');
      facts.replaceChildren(`${countData(d)} records, about ${(new Blob([text]).size / 1024).toFixed(1)} KB, UTF-8, LF line endings, schema ${SCHEMA} version ${VERSION}. `,
        fmt === 'csv' ? 'CSV loses nothing here: one row per record, and values that are lists or objects are written as JSON text in the value and extra columns, so the file imports back exactly. ' : 'JSON keeps every field as it is. ',
        `Never included: anything the personal vocabulary module keeps (uh-vocab keys${mk.vocab.length ? `: ${mk.vocab.length} found here` : ''}).`, mk.secret.length ? ` Also left out because the name suggests a secret: ${mk.secret.join(', ')}.` : '');
    }
    const box = (key, label, count, explainText) => { const l = Site.lever(`${label} (${count})`, sel[key], (v) => { sel[key] = v; drawPreview(); }); l.title = explainText; return l; };
    const what = h('div.recwhat',
      box('settings', 'Settings', Object.keys(settingsForExport()).length, 'Every site setting saved in this browser: theme, accent, language, funny levels and the rest.'),
      box('modules', 'Other site features', mk.keep.length, `Settings other parts of this site keep under their own names${mk.keep.length ? `: ${mk.keep.join(', ')}` : ''}.`),
      box('history', 'History', hist.length, 'Every local history entry.'),
      box('notifications', 'Notifications', notes.length, 'Every notification in the centre.'));
    const fmtSeg = seg([['json', 'JSON'], ['csv', 'CSV']], fmt, (v) => { fmt = v; drawPreview(); }, 'Format');
    const exBtn = jobButton('export', 'Download the file', 'download', () => ({ sel: { ...sel }, fmt }), 'btn.small', 'Build the file from what is switched on above and save it to your downloads.');
    const cpBtn = h('button.btn.tonal.small', { type: 'button', title: 'Copy the same text to the clipboard instead of downloading.', onclick: () => { const d = current(); const text = fmt === 'json' ? JSON.stringify(d, null, 2) : toCSV(d); copy(text).then(() => notify('rec.export.copied', { n: countData(d), fmt: fmt.toUpperCase() }, 'copy')).catch(() => notify('rec.copy.failed', {}, 'warning')); } }, Site.ic('copy', 16), 'Copy to clipboard');
    const exE = explain('export', 'Takes your site data out of this browser as a file. Switch on what to include, pick JSON or CSV, check the preview, then download or copy. The file states its schema and version so it can be imported back here, or read by anything else. Nothing is uploaded.');

    // Import: read, check, preview, then apply with real progress in place.
    let parsed = null; let checked = null; let mode = 'merge';
    const file = h('input', { type: 'file', accept: '.json,.csv,application/json,text/csv', 'aria-label': 'Choose a file to import', class: 'recfile' });
    const paste = h('textarea.rectext-in.nolang', { rows: '4', placeholder: 'Or paste the JSON or CSV text here', 'aria-label': 'Paste the data to import' });
    const report = h('div.recreport', { 'aria-live': 'polite' });
    const modeSeg = seg([['merge', 'Merge'], ['replace', 'Replace']], mode, (v) => { mode = v; if (checked) drawReport(); }, 'Import mode');
    const applyWrap = h('span');
    file.addEventListener('change', async () => { const f = file.files && file.files[0]; if (!f) return; if (f.size > 5 * 1048576) { report.replaceChildren(h('p.err-text', 'That file is over 5 MB, which is far bigger than any export from this site.')); return; } paste.value = await f.text(); check(); });
    function check() {
      const text = paste.value.trim(); checked = null; parsed = null;
      if (!text) { report.replaceChildren(h('p.small.muted', 'Choose a file or paste text first.')); applyWrap.replaceChildren(); return; }
      try { parsed = text.startsWith('{') ? JSON.parse(text) : fromCSV(text); } catch (e) { report.replaceChildren(h('p.err-text', `This is not a readable JSON or CSV export: ${e.message}`)); applyWrap.replaceChildren(); notify('rec.import.bad', { why: T('the file could not be read.') }, 'warning'); return; }
      checked = validate(parsed); drawReport();
    }
    function drawReport() {
      const { errors, warnings, plan } = checked;
      if (errors.length) { report.replaceChildren(h('p.err-text', 'This file cannot be imported. Nothing was changed.'), h('ul.recerrs', errors.slice(0, 12).map((x) => h('li', x)))); applyWrap.replaceChildren(); return; }
      const sk = Object.keys(plan.settings);
      report.replaceChildren(
        h('p', h('span.lamp.on'), ` The file checks out: schema ${parsed.schema} version ${parsed.version}${parsed.exported ? `, exported ${fmtFull(Date.parse(parsed.exported))}` : ''}.`),
        h('ul.recplan',
          h('li', sk.length ? `Settings: ${sk.length} will change (${sk.slice(0, 6).map((k) => `${settingName(k)} to ${words(k, plan.settings[k])}`).join('; ')}${sk.length > 6 ? '; …' : ''}).` : 'Settings: nothing changes.'),
          plan.skippedSettings.length ? h('li', `Settings skipped: ${plan.skippedSettings.join('; ')}.`) : null,
          h('li', `Other site features: ${Object.keys(plan.modules).length} will be written. Reload the page afterwards so they take effect.`),
          h('li', mode === 'replace' ? `History: replaced by the ${(parsed.history || []).length} entries in the file. The current ${hist.length} go to the bin.` : `History: ${plan.history.length} new entries added.`),
          h('li', mode === 'replace' ? `Notifications: replaced by the ${(parsed.notifications || []).length} in the file. The current ${notes.length} go to the bin.` : `Notifications: ${plan.notifications.length} new added.`),
          ...warnings.map((w) => h('li.muted', w))));
      applyWrap.replaceChildren(jobButton('import', 'Apply the import', 'upload', () => ({ data: parsed, mode }), 'btn.small', 'Apply the checked file. Replace asks you to hold a key first.'));
    }
    const imE = explain('import', 'Brings a file exported from this site back in. Check the file first: it is read and validated, and the preview says exactly what will change. Nothing is touched until you press Apply. Merge adds entries you do not have yet and changes the listed settings. Replace swaps your history and notifications for the file\'s, and keeps the current ones in the bin. Personal vocabulary is never imported.');
    panel.append(
      h('div.row', h('h3.rech', 'Export'), exE.key), exE.box,
      h('div.recsub', h('div.lbl', 'What to export'), what, h('div.row', h('span.lbl', 'Format'), fmtSeg), h('div.lbl', 'Preview'), preview, facts, h('div.row', exBtn, cpBtn)),
      h('div.row', h('h3.rech', 'Import'), imE.key), imE.box,
      h('div.recsub', h('div.row', h('label.btn.tonal.small.recfilekey', Site.ic('page', 16), 'Choose a file', file), h('button.btn.tonal.small', { type: 'button', onclick: check, title: 'Read and validate the file or pasted text. Nothing changes yet.' }, Site.ic('check', 16), 'Check the file')),
        paste, h('div.row', h('span.lbl', 'Mode'), modeSeg), report, applyWrap));
    drawPreview();
  }
  job('export', { t: 'Export', lane: 'data', run: async ({ sel, fmt }, ctl) => {
    ctl.progress(0.3, 'Building the file');
    const d = buildData({ settings: sel.settings, modules: sel.modules && moduleKeys().keep.length > 0, history: sel.history, notifications: sel.notifications });
    const text = fmt === 'json' ? `${JSON.stringify(d, null, 2)}\n` : toCSV(d);
    ctl.progress(0.8, 'Saving');
    download(`material-aws-nuke-site-data-${stamp()}.${fmt}`, text, fmt === 'json' ? 'application/json' : 'text/csv');
    record({ kind: 'data', label: `Exported ${countData(d)} records as ${fmt.toUpperCase()}` });
    notify('rec.export.done', { n: countData(d), fmt: fmt.toUpperCase() }, 'download');
  } });
  job('import', { t: 'Import', lane: 'data',
    confirm: (p) => (p.mode === 'replace' ? { title: `Replace your history and notifications with the file's?`, lines: [`History now: ${hist.length} entries, file: ${(p.data.history || []).length}.`, `Notifications now: ${notes.length}, file: ${(p.data.notifications || []).length}.`, 'The current ones go to the bin and can be restored.'], verb: 'replace' } : null),
    run: async ({ data, mode }, ctl) => {
      const steps = 5; let k = 0; const step = (t) => ctl.progress(++k / steps, t);
      step('Checking the file again');
      const { errors, plan } = validate(data);
      if (errors.length) { notify('rec.import.bad', { why: errors[0] }, 'warning'); throw new Error(errors[0]); }
      step('Applying settings');
      for (const [key, v] of Object.entries(plan.settings)) { tagNext = { kind: 'import' }; try { Site.set(key, clone(v), true); } finally { tagNext = null; } }
      if (Object.keys(plan.settings).length) { Site.emit('changed'); if ('lang' in plan.settings) Site.loadDict().then(() => Site.translate()); }
      step('Writing other site features');
      for (const [key, v] of Object.entries(plan.modules)) { try { localStorage.setItem(key, v); } catch { /* full */ } }
      step('Merging history and notifications');
      if (mode === 'replace') {
        toTrash('hist', hist); toTrash('notes', notes);
        hist = (data.history || []).slice().sort((a, b) => b.at - a.at);
        notes = (data.notifications || []).map((n) => ({ id: n.id, at: n.at, text: n.text, kind: n.kind || 'info', read: !!n.read, mid: n.mid || '', page: n.page || '' })).sort((a, b) => b.at - a.at).slice(0, NOTE_CAP);
      } else {
        hist = hist.concat(plan.history).sort((a, b) => b.at - a.at);
        notes = notes.concat(plan.notifications).sort((a, b) => b.at - a.at).slice(0, NOTE_CAP);
      }
      step('Saving');
      histChanged(); notesChanged();
      const n = Object.keys(plan.settings).length + Object.keys(plan.modules).length + (mode === 'replace' ? (data.history || []).length + (data.notifications || []).length : plan.history.length + plan.notifications.length);
      record({ kind: 'data', label: `Imported ${n} records (${mode})` }, true);
      notify('rec.import.done', { n }, 'check');
    } });
  job('hist-clear', { t: 'Clear history', lane: 'data', confirm: () => ({ title: `Clear all ${hist.length} history entries?`, lines: hist.slice(0, 8).map((e) => `${fmtFull(e.at)}: ${e.label}`).concat(hist.length > 8 ? [`and ${hist.length - 8} more`] : []), verb: 'clear' }),
    run: async () => { const n = hist.length; toTrash('hist', hist); hist = []; histChanged(); record({ kind: 'trash', label: `Cleared the history (${n} entries)` }, true); notify('rec.hist.deleted', { n }, 'x'); } });
  job('notes-clear', { t: 'Clear notifications', lane: 'data', confirm: () => ({ title: `Clear all ${notes.length} notifications?`, lines: notes.slice(0, 8).map((n) => `${fmtFull(n.at)}: ${n.text}`).concat(notes.length > 8 ? [`and ${notes.length - 8} more`] : []), verb: 'clear' }),
    run: async () => { const n = notes.length; toTrash('notes', notes); notes = []; notesChanged(); record({ kind: 'trash', label: `Cleared the notification centre (${n})` }); notify('rec.notes.deleted', { n }, 'x'); } });

  // ---------- Bell in the top bar ----------
  let bell = null;
  function badge() {
    if (!bell) return;
    const n = unread(); const b = $('.recbadge', bell);
    b.textContent = n > 99 ? '99+' : String(n); b.hidden = !n;
    bell.setAttribute('aria-label', n ? `Notification centre, ${n} unread` : 'Notification centre');
    bell.classList.toggle('lit', n > 0);
  }
  function mountBell() {
    const tools = $('.top .tools'); if (!tools || $('.recbell', tools)) return;
    bell = h('button.iconkey.recbell', { type: 'button', title: 'Notification centre: every message this site showed you, with search, history and export', onclick: () => openRecords('notes') }, ic('bell', 20), h('span.recbadge', { 'aria-hidden': 'true', hidden: true }));
    tools.insertBefore(bell, $('[data-open="settings"]', tools));
    badge();
  }
  mountBell();

  // ---------- Settings, commands and menus ----------
  Site.setting({ id: 'recHistory', cat: 'data', key: 'recHistory', t: 'Keep a local history', d: 'Record pages, setting changes, demo runs and searches in this browser.', explain: 'When on, the History panel lists what you did on this site: pages you opened, every setting change with its old and new value (with Undo), live demo runs, searches, exports and imports. It stays in this browser and is never sent anywhere. Switching it off stops new entries; what is already recorded stays until you clear it.', keys: 'history undo record trail local', fmt: (v) => (v === false ? 'Off' : 'On'),
    control: () => Site.lever('', S.recHistory !== false, (v) => { Site.set('recHistory', v); notify(v ? 'rec.hist.on' : 'rec.hist.off', {}, 'history'); }) });
  Site.setting({ id: 'recHistMax', cat: 'data', key: 'recHistMax', t: 'History size', d: 'How many history entries to keep before the oldest drop off.', explain: 'Local history keeps this many entries. When it is full, the oldest entry is removed each time a new one arrives. Lowering it trims the oldest entries straight away.', keys: 'history limit size cap', fmt: (v) => `${v} entries`,
    control: () => seg([[200, '200'], [500, '500'], [1000, '1000'], [2000, '2000']], Number(S.recHistMax) || 1000, (v) => { Site.set('recHistMax', v); histChanged(); notify('rec.hist.size', { n: v }, 'history'); }, 'History size') });
  Site.setting({ id: 'recCentre', cat: 'data', t: 'Notification centre', d: 'Every message the site showed you, with search, bulk actions and export.', explain: 'Opens the notification centre. The same panel holds local history, the job queue, and export and import. The bell in the top bar opens it too, and shows how many messages you have not read.', keys: 'notifications bell messages centre center',
    control: () => h('button.btn.tonal.small', { type: 'button', onclick: () => openRecords('notes') }, ic('bell', 16), 'Open') });
  Site.setting({ id: 'recData', cat: 'data', t: 'Export and import site data', d: 'Take your settings, history and notifications away as JSON or CSV, or bring them back.', explain: 'Exports what this site keeps in your browser, with a preview and a schema version, and imports it back after checking the file. Personal vocabulary is never included.', keys: 'export import backup json csv download upload',
    control: () => h('button.btn.tonal.small', { type: 'button', onclick: () => openRecords('data') }, ic('download', 16), 'Open') });
  Site.setting({ id: 'recDrum', cat: 'motion', key: 'recDrum', t: 'GitHub Actions drumroll', d: 'How the site tells you GitHub Actions is disabled.', explain: 'When GitHub says its Actions are disabled for this project, its owner or a user, the site plays a full-screen drumroll and then reveals which account it is. Notification only skips the takeover and just adds a message; the details are still one press away. With animations off or reduced motion, the drumroll is skipped and the details appear at once.', keys: 'drumroll actions github disabled animation', fmt: (v) => (v === 'note' ? 'Notification only' : 'Full screen'),
    control: () => seg([['takeover', 'Full screen'], ['note', 'Notification only']], S.recDrum || 'takeover', (v) => { Site.set('recDrum', v); notify(v === 'note' ? 'rec.drum.note' : 'rec.drum.takeover', {}, 'bolt'); }, 'GitHub Actions drumroll') });
  Site.setting({ id: 'recChangelog', cat: 'help', t: 'Changelog', d: 'Every change to this project, live from GitHub, and every desktop release.', explain: 'Opens the changelog page. It reads the commit list and the releases from GitHub each time, groups changes by day and type, and can be searched, filtered by date, copied and exported.', keys: 'changelog changes releases commits what is new',
    control: () => h('a.btn.tonal.small', { href: 'changelog.html' }, Site.ic('book', 16), 'Open') });
  Site.command({ id: 'rec-notes', g: 'Tools', t: 'Open the notification centre', s: 'Every message the site showed you', icon: 'info', shortcut: ['Alt', 'N'], run: () => openRecords('notes'), keys: 'bell notifications messages' });
  Site.command({ id: 'rec-history', g: 'Tools', t: 'Open local history', s: 'Pages, settings changes with undo, demo runs, searches', icon: 'history', shortcut: ['Alt', 'H'], run: () => openRecords('hist'), keys: 'history undo' });
  Site.command({ id: 'rec-queue', g: 'Tools', t: 'Open the job queue', s: 'Jobs waiting to run after another one', icon: 'list', shortcut: ['Alt', 'Q'], run: () => openRecords('queue'), keys: 'queue jobs waiting' });
  Site.command({ id: 'rec-data', g: 'Tools', t: 'Export or import site data', s: 'JSON or CSV with a preview', icon: 'box', run: () => openRecords('data'), keys: 'export import backup json csv' });
  Site.command({ id: 'rec-readall', g: 'Tools', t: 'Mark every notification read', icon: 'check', run: () => { const k = notes.filter((n) => !n.read); k.forEach((n) => { n.read = true; }); notesChanged(); notify('rec.notes.read', { n: k.length }); }, keys: 'notifications read' });
  Site.command({ id: 'rec-changelog', g: 'Pages', t: 'Changelog', s: 'Every change, live from GitHub', icon: 'book', run: () => { location.href = 'changelog.html'; }, keys: 'changes commits releases what is new' });
  Site.command({ id: 'rec-actions', g: 'Tools', t: 'Check GitHub Actions status', s: 'Reads the newest workflow run from GitHub', icon: 'bolt', run: () => request('actions-check', {}, {}), keys: 'github actions workflow build status' });
  Site.menu((el) => {
    const out = [];
    const row = el.closest && el.closest('.recrow');
    if (row && row._rec) {
      const { it, api } = row._rec;
      out.push({ group: 'records', t: 'Select this row', icon: 'check', run: () => api.select(it.id) });
      if ('read' in it) out.push({ group: 'records', t: it.read ? 'Mark as unread' : 'Mark as read', icon: 'eye', run: () => { it.read = !it.read; notesChanged(); } });
      if (it.label || it.text) out.push({ group: 'records', t: 'Copy this entry', icon: 'copy', run: () => copy(`${fmtFull(it.at)} ${it.label || it.text}`).then(() => notify('rec.export.copied', { n: 1, fmt: 'text' }, 'copy')).catch(() => notify('rec.copy.failed', {}, 'warning')) });
    }
    out.push({ group: 'records', t: 'Notification centre', icon: 'info', shortcut: ['Alt', 'N'], run: () => openRecords('notes') },
      { group: 'records', t: 'Local history', icon: 'history', shortcut: ['Alt', 'H'], run: () => openRecords('hist') },
      { group: 'records', t: 'Changelog', icon: 'book', run: () => { location.href = 'changelog.html'; } });
    return out;
  });

  // ---------- GitHub requests ----------
  async function gh(path) {
    let r;
    try { r = await fetch(path.startsWith('http') ? path : API + path, { headers: { Accept: 'application/vnd.github+json' } }); }
    catch { const e = new Error('the request did not get through (offline, blocked, or GitHub is down).'); e.offline = true; throw e; }
    let body = null; try { body = await r.json(); } catch { /* not JSON */ }
    if (!r.ok) {
      const e = new Error(`HTTP ${r.status}${body && body.message ? `: ${scrub(body.message)}` : ''}`);
      e.status = r.status; e.body = body; e.ghMessage = body && body.message ? scrub(body.message) : '';
      e.reset = (Number(r.headers.get('x-ratelimit-reset')) || 0) * 1000; e.limited = r.headers.get('x-ratelimit-remaining') === '0';
      throw e;
    }
    return { body, link: r.headers.get('link') || '' };
  }
  const nextLink = (link) => (link.match(/<([^>]+)>;\s*rel="next"/) || [])[1] || '';

  // ---------- GitHub Actions drumroll ----------
  // disabledInfo(status, message): only a GitHub answer that says Actions is disabled counts; other failures stay ordinary.
  function disabledInfo(status, message) {
    const m = String(message || '');
    if (![403, 404, 409, 422].includes(Number(status)) || !/actions\b[^.]*\b(has|have|is|are)\s+(been\s+)?disabled/i.test(m)) return null;
    const owner = REPO.split('/')[0];
    if (/\buser\b/i.test(m)) return { scope: 'user', name: 'Account unverified', settings: 'https://github.com/settings', avatar: null };
    if (/organi[sz]ation|\borg\b|enterprise/i.test(m)) return { scope: 'organization', name: owner, settings: `https://github.com/organizations/${owner}/settings/actions`, avatar: `https://github.com/${owner}.png?size=96` };
    return { scope: 'repository', name: REPO, settings: `${GH}/settings/actions`, avatar: `https://github.com/${owner}.png?size=96` };
  }
  const SAMPLES = {
    user: { status: 422, message: 'Actions has been disabled for this user.' },
    organization: { status: 422, message: 'Actions has been disabled for this organization.' },
    repository: { status: 422, message: 'Actions is disabled for this repository.' },
    bad: { status: 422, message: "Unexpected inputs provided: [\"target\"]" },
  };
  function drumroll() {
    return new Promise((resolve) => {
      if (still()) { resolve(); return; }
      const kit = h('div.recdrumkit', drumSvg(), h('span.recstick.l', { 'aria-hidden': 'true' }), h('span.recstick.r', { 'aria-hidden': 'true' }));
      const word = h('div.recdrumtext', T('Drumroll please'));
      const ov = h('div.recdrum', { role: 'presentation' }, h('div.recspot'), kit, word);
      document.body.append(ov);
      const T0 = performance.now(); const DUR = 2500; let n = 0;
      const silent = S.lowStim === true;
      const hit = () => {
        const el = performance.now() - T0;
        if (el >= DUR || !ov.isConnected) { crash(); return; }
        const k = el / DUR; n++;
        ov.style.setProperty('--k', k.toFixed(3)); kit.style.setProperty('--shake', `${(1 + k * 5).toFixed(1)}px`);
        kit.classList.toggle('alt', n % 2 === 0); kit.classList.remove('hit'); void kit.offsetWidth; kit.classList.add('hit');
        word.classList.toggle('beat', n % 2 === 0);
        if (!silent) Site.beep(70 + k * 50 + (n % 2) * 12, 35, 'triangle', 0.05);
        setTimeout(hit, 1000 / (4 + 12 * k));
      };
      const crash = () => { ov.classList.add('crash'); if (!silent) { Site.beep(2200, 420, 'sawtooth', 0.025); Site.beep(1500, 380, 'square', 0.02); } setTimeout(() => { ov.remove(); resolve(); }, 520); };
      hit();
    });
  }
  function drumSvg(cls = '') {
    const s = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
    s.setAttribute('viewBox', '0 0 200 150'); s.setAttribute('aria-hidden', 'true'); if (cls) s.setAttribute('class', cls);
    s.innerHTML = '<defs><linearGradient id="recdrumshell" x1="0" x2="1"><stop offset="0" stop-color="#7a1410"/><stop offset=".5" stop-color="#e2392c"/><stop offset="1" stop-color="#5a0c08"/></linearGradient></defs>'
      + '<path d="M30 60v50c0 14 31 26 70 26s70-12 70-26V60" fill="url(#recdrumshell)" stroke="#111" stroke-width="3"/>'
      + '<g stroke="#d8d2dc" stroke-width="3">' + [45, 70, 100, 130, 155].map((x) => `<line x1="${x}" y1="${x === 100 ? 84 : 76}" x2="${x}" y2="${x === 100 ? 134 : 126}"/>`).join('') + '</g>'
      + '<ellipse cx="100" cy="60" rx="70" ry="24" fill="#efe9f2" stroke="#9b949f" stroke-width="5"/><ellipse cx="100" cy="60" rx="58" ry="18" fill="none" stroke="#cfc7d3" stroke-width="1.5"/>';
    return s;
  }
  let lastReveal = null;
  function reveal(info, ctx, withDrum) {
    $$('.recrevealwrap').forEach((x) => x.remove());
    const back = document.activeElement;
    const close = () => { wrap.remove(); try { back?.focus?.({ preventScroll: true }); } catch { /* gone */ } };
    const details = `GitHub Actions is disabled.\nAccount: ${info.name}\nScope: ${info.scope}\nGitHub said (HTTP ${ctx.status}): ${ctx.message}\nWhat was being done: ${ctx.doing}\nWhen: ${fmtFull(ctx.at)} ${tzLabel(ctx.at)}${ctx.sample ? '\nThis was a recorded sample answer, not a live one.' : ''}`;
    const closeKey = h('button.iconkey', { type: 'button', 'aria-label': 'Dismiss', onclick: close }, Site.ic('x', 20));
    const card = h('div.card.recreveal', { role: 'alertdialog', 'aria-modal': 'true', 'aria-label': `GitHub Actions is disabled for ${info.name}` },
      h('div.row', h('div.recavatar', info.avatar ? h('img', { src: info.avatar, alt: `${info.name} avatar`, width: '64', height: '64', loading: 'lazy', referrerpolicy: 'no-referrer', onerror: (e) => e.target.replaceWith(drumSvg('recstilldrum')) }) : drumSvg('recstilldrum')),
        h('div.grow', h('div.eyebrow', 'GitHub Actions is disabled'), h('h2.recrevealname', info.name), h('span.tag.err', `Scope: ${info.scope}`), ctx.sample ? h('span.tag', 'Recorded sample, not live') : null), closeKey),
      h('dl.recfacts',
        h('dt', 'GitHub said'), h('dd.mono', `HTTP ${ctx.status}: ${ctx.message}`),
        h('dt', 'What was being done'), h('dd', ctx.doing),
        h('dt', 'When'), h('dd.mono', `${fmtFull(ctx.at)} ${tzLabel(ctx.at)}`)),
      h('p.small.muted', 'Only what GitHub said is shown here. Builds and releases for this project wait until Actions is switched back on by someone who manages the account.'),
      h('div.row',
        h('a.btn.recshine', { href: info.settings, target: '_blank', rel: 'noopener noreferrer' }, Site.ic('gear', 18), 'Open the settings on GitHub'),
        ctx.sample ? null : h('button.btn.tonal.small', { type: 'button', onclick: () => { close(); request('actions-check', {}, {}); } }, Site.ic('history', 16), 'Try again'),
        h('button.btn.tonal.small', { type: 'button', onclick: () => copy(details).then(() => notify('rec.export.copied', { n: 1, fmt: 'text' }, 'copy')).catch(() => notify('rec.copy.failed', {}, 'warning')) }, Site.ic('copy', 16), 'Copy the details'),
        h('button.btn.tonal.small', { type: 'button', onclick: close }, 'Dismiss')));
    const wrap = h('div.recrevealwrap' + (withDrum ? '.crashed' : ''), { onclick: (e) => { if (e.target === wrap) close(); } }, card);
    card.addEventListener('keydown', (e) => {
      if (e.key === 'Escape') { e.preventDefault(); e.stopPropagation(); close(); }
      if (e.key === 'Tab') { const f = $$('a,button', card); if (e.shiftKey && document.activeElement === f[0]) { e.preventDefault(); f[f.length - 1].focus(); } else if (!e.shiftKey && document.activeElement === f[f.length - 1]) { e.preventDefault(); f[0].focus(); } }
    });
    document.body.append(wrap);
    $('.recshine', card).focus();
    lastReveal = { info, ctx };
  }
  // handleDisabled: drumroll once per unchanged state, then the reveal card that stays until dismissed.
  async function handleDisabled(info, ctx) {
    const key = `${info.scope}|${info.name}|${ctx.message}`;
    const seen = !ctx.sample && load(LS.drum, {}).key === key;
    if (!ctx.sample) store(LS.drum, { key, info, ctx });
    notify('rec.actions.disabled', { name: info.name, scope: T(info.scope) }, 'warning');
    actionsState = { kind: 'disabled', info, ctx }; drawActions();
    if ((S.recDrum === 'note' || seen) && !ctx.sample) return; // already revealed for this exact answer: Show the details again brings it back
    const drum = !still();
    await drumroll();
    reveal(info, ctx, drum);
  }
  let actionsState = null; let actionsBox = null;
  function drawActions() {
    if (!actionsBox) return;
    const s = actionsState;
    const stored = load(LS.drum, {});
    const lamp = !s ? 'amber' : s.kind === 'ok' ? (s.run && s.run.conclusion === 'failure' ? 'red' : 'g') : 'red';
    const body = !s ? h('p.small.muted', 'Not checked yet.')
      : s.kind === 'ok' ? (s.run ? h('div.recmain', h('div.rectext', h('a', { href: s.run.html_url, target: '_blank', rel: 'noopener noreferrer' }, s.run.name || 'Workflow run'), ` · ${s.run.status}${s.run.conclusion ? ` · ${s.run.conclusion}` : ''}`), h('div.recmeta.mono', `${s.run.event} on ${s.run.head_branch} · ${fmtFull(Date.parse(s.run.updated_at || s.run.created_at))} ${tzLabel()}`)) : h('p.small.muted', 'GitHub Actions answered, and this project has no workflow runs yet.'))
        : s.kind === 'disabled' ? h('div.recmain', h('div.rectext', `Disabled for ${s.info.name} (${s.info.scope})`), h('div.recmeta.mono', `HTTP ${s.ctx.status}: ${s.ctx.message}`))
          : h('div.recmain', h('div.rectext', 'The status could not be read.'), h('div.recmeta.mono', s.why), recovery(s.err, 'actions-check'));
    let sample = 'user';
    actionsBox.replaceChildren(
      h('div.row', h(`span.lamp.on.${lamp}`), body),
      h('div.row', jobButton('actions-check', 'Check GitHub Actions', 'bolt', () => ({}), 'btn.tonal.small', 'Ask GitHub for the newest workflow run of this project. Read only, no sign-in.'),
        (s && s.kind === 'disabled') || stored.key ? h('button.btn.tonal.small', { type: 'button', onclick: () => { const x = (s && s.kind === 'disabled') ? s : stored; reveal(x.info, x.ctx, false); } }, Site.ic('eye', 16), 'Show the details again') : null),
      h('div.recsample', h('span.lbl', 'Try it with a recorded answer'),
        seg([['user', 'Disabled for a user'], ['organization', 'For the organization'], ['repository', 'For the repository'], ['bad', 'Other 422 error']], sample, (v) => { sample = v; }, 'Recorded answer'),
        h('button.btn.tonal.small', { type: 'button', title: 'Plays what the site does with a saved GitHub answer. Nothing is sent and nothing is stored.', onclick: () => {
          const a = SAMPLES[sample]; const ctx = { status: a.status, message: a.message, doing: `Checking the newest GitHub Actions run of ${REPO} (sample answer)`, at: Date.now(), sample: true };
          const info = disabledInfo(a.status, a.message);
          if (info) handleDisabled(info, ctx); else notify('rec.actions.failed', { why: `HTTP ${a.status}: ${a.message}` }, 'warning');
        } }, Site.ic('target', 16), 'Play a recorded answer')));
  }
  job('actions-check', { t: 'GitHub Actions check', lane: 'github', quietFail: true, run: async (p, ctl) => {
    ctl.progress(0.4, 'Asking GitHub');
    try {
      const { body } = await gh('/actions/runs?per_page=1');
      const run = (body && body.workflow_runs && body.workflow_runs[0]) || null;
      if (load(LS.drum, {}).key) store(LS.drum, {}); // the disabled state cleared; next time it plays again
      actionsState = { kind: 'ok', run }; drawActions();
      notify('rec.actions.ok', { state: run ? `${run.name}, ${run.conclusion || run.status}` : T('no runs yet') }, run && run.conclusion === 'failure' ? 'warning' : 'check');
    } catch (e) {
      const info = disabledInfo(e.status, e.ghMessage);
      if (info) { await handleDisabled(info, { status: e.status, message: e.ghMessage, doing: `Checking the newest GitHub Actions run of ${REPO} from the ${page} page`, at: Date.now() }); return; }
      actionsState = { kind: 'error', why: e.message, err: e }; drawActions();
      notify('rec.actions.failed', { why: e.message }, 'warning');
      throw e;
    }
  } });

  // Recovery beside the control that failed: retry, wait for the rate limit, open on GitHub, copy a report.
  function recovery(err, kind) {
    if (!err) return null;
    const lines = [];
    if (err.limited && err.reset) lines.push(h('p.small', h('span.lamp.on.amber'), ` GitHub's limit for visitors without an account is used up. It resets at ${fmtTime(err.reset)} ${tzLabel(err.reset)}. This site never signs in, so there is nothing to sign in to; waiting is the fix.`));
    else if (err.offline) lines.push(h('p.small', h('span.lamp.on.red'), ' The browser could not reach api.github.com. Check the connection, or whether something on this network blocks GitHub.'));
    const report = `Material aws-nuke website: a GitHub request failed.\nPage: ${location.href}\nRequest: ${kind}\nError: ${err.message}\nTime: ${new Date().toISOString()}\nBrowser: ${navigator.userAgent}\nA fix must not force-push, rewrite or drop existing commits, or switch branches.`;
    return h('div.recrecover', { role: 'group', 'aria-label': 'Recovery' }, ...lines,
      h('div.row.chips',
        h('button.chip', { type: 'button', onclick: () => request(kind, {}, {}) }, Site.ic('history', 14), 'Try again'),
        h('a.chip', { href: kind === 'actions-check' ? `${GH}/actions` : `${GH}/commits/main`, target: '_blank', rel: 'noopener noreferrer' }, Site.ic('link', 14), 'Open it on GitHub'),
        h('button.chip', { type: 'button', title: 'Copies the page, the request and the exact error, ready for a bug report. It says that a fix must not force-push, rewrite commits or switch branches.', onclick: () => copy(report).then(() => notify('rec.export.copied', { n: 1, fmt: 'text' }, 'copy')).catch(() => notify('rec.copy.failed', {}, 'warning')) }, Site.ic('copy', 14), 'Copy a bug report')));
  }

  // ---------- Demo page: queue a scan or reset instead of being ignored while a scan runs ----------
  if (page === 'demo') {
    let bypass = false; let ext = null;
    const lampEl = $('[data-lamp="scan"]');
    const startExt = () => { if (running.demo) return; ext = running.demo = { id: uid(), kind: 'demo-scan', t: 'Demo scan', at: Date.now(), f: 0, text: 'Scanning the fake account', external: true }; qChanged(); };
    const endExt = () => { if (running.demo && running.demo.external) { delete running.demo; ext = null; qChanged(); pump(); } };
    if (lampEl) new MutationObserver(() => { if (lampEl.classList.contains('on')) startExt(); else if (!lampEl.classList.contains('on')) setTimeout(endExt, 30); }).observe(lampEl, { attributes: true, attributeFilter: ['class'] });
    const press = (sel) => new Promise((resolve, reject) => {
      const b = $(sel); if (!b) { reject(new Error('the demo controls are not on this page.')); return; }
      let failedGroup = false;
      const off = (m) => { if (m && m.id === 'demo.needgroup') failedGroup = true; };
      Site.on('message', off);
      bypass = true; b.click(); bypass = false;
      if (sel === '[data-reset]') { resolve(); return; }
      setTimeout(() => {
        if (failedGroup) { reject(new Error('no group was switched on, so there was nothing to scan.')); return; }
        if (!lampEl || !lampEl.classList.contains('on')) { resolve(); return; }
        const mo = new MutationObserver(() => { if (!lampEl.classList.contains('on')) { mo.disconnect(); resolve(); } });
        mo.observe(lampEl, { attributes: true, attributeFilter: ['class'] });
      }, 60);
    });
    job('demo-scan', { t: 'Demo scan', lane: 'demo', page: 'demo', pageName: 'Live demo', quietDone: true, run: async (p, ctl) => { ctl.progress(0, 'Scanning the fake account'); await press('[data-scan]'); } });
    job('demo-reset', { t: 'Demo reset', lane: 'demo', page: 'demo', pageName: 'Live demo', quietDone: true, run: async () => { await press('[data-reset]'); } });
    document.addEventListener('click', (e) => {
      const b = e.target.closest('[data-scan],[data-reset]'); if (!b || bypass) return;
      if (!running.demo) return;
      e.preventDefault(); e.stopImmediatePropagation();
      request(b.matches('[data-scan]') ? 'demo-scan' : 'demo-reset', {}, { anchor: b });
    }, true);
    // Show where a queued scan or reset stands, right beside the keys.
    const host = $('[data-scan]')?.parentElement;
    if (host) {
      const line = h('div.recjobstatus.small.recdemoq', { 'aria-live': 'polite' });
      host.after(line);
      const f = () => {
        const r = running.demo; const mine = queue.filter((q) => q.lane === 'demo');
        line.replaceChildren(...(r ? [h('span.recqline', h('span.lamp.on'), `${r.t} is running. Scan and Reset now queue to run right after it.`)] : []),
          ...mine.map((q) => h('span.recqline', h(`span.lamp.on.${q.state === 'paused' ? 'amber' : 'cyan'}`), q.state === 'paused' ? `${q.t}: ${q.reason} ` : `${q.t} runs after ${q.after}, place ${placeOf(q)} `,
            q.state === 'paused' ? h('button.chip', { type: 'button', onclick: (e) => runNow(q, e.currentTarget) }, 'Run now') : null,
            h('button.chip', { type: 'button', onclick: () => cancelItem(q) }, 'Cancel'), h('button.chip', { type: 'button', onclick: () => openRecords('queue') }, 'Open the queue'))));
      };
      qListeners.add(f); f();
    }
  }
  // Demo jobs queued on another page wait for the demo page; give them their names there too.
  if (page !== 'demo') {
    job('demo-scan', { t: 'Demo scan', lane: 'demo', page: 'demo', pageName: 'Live demo', run: async () => {} });
    job('demo-reset', { t: 'Demo reset', lane: 'demo', page: 'demo', pageName: 'Live demo', run: async () => {} });
  }

  // ---------- Home: site version and last update, read from GitHub ----------
  if (page === 'home') {
    const v = root.dataset.v || '';
    const verSeg = h('span.recled.amber.nolang', { 'data-ghost': '8888888888' }, h('span', v || 'unknown'));
    const when = h('span.recprovwhen.mono', 'Reading GitHub');
    const lampEl = h('span.lamp.on.amber');
    const link = h('a.small.mono', { hidden: true, target: '_blank', rel: 'noopener noreferrer' });
    const ex = explain('the version readout', 'Site version is the fingerprint of the script this page is running, set when the site was built. Last updated is the time of the newest commit on GitHub that changed the website files, shown in your own time zone with seconds. It is read from GitHub once per visit and kept for this browser tab only. When GitHub cannot be reached, it says so instead of guessing a time.');
    const box = h('div.recprov', { role: 'group', 'aria-label': 'Site version and last update' },
      h('div.recprovcell', h('span.lbl', 'Site version'), verSeg),
      h('div.recprovcell.grow', h('span.lbl', 'Last updated'), h('div.row', lampEl, when), link), ex.key, ex.box);
    const col = $('.hero > div'); if (col) col.append(box); else $('main')?.prepend(box);
    const show = (p) => {
      if (!p || !p.date) { lampEl.className = 'lamp on red'; when.textContent = `Update time unavailable: ${p && p.why ? p.why : 'GitHub could not be reached'}`; return; }
      const t = Date.parse(p.date); lampEl.className = 'lamp on';
      when.replaceChildren(h('time', { datetime: p.date }, `${fmtDate(t)} ${fmtTime(t)}`), ` ${tzLabel(t)}`);
      link.hidden = false; link.href = `${GH}/commit/${p.sha}`; link.textContent = `Commit ${p.sha.slice(0, 7)}`; link.title = `Full commit ID ${p.sha}`;
    };
    let cached = null; try { cached = JSON.parse(sessionStorage.getItem(SS_PROV) || 'null'); } catch { /* none */ }
    if (cached && cached.v === v && cached.date) show(cached);
    else {
      gh('/commits?path=site&per_page=1').then(({ body }) => {
        const c = body && body[0];
        if (!c) { show({ why: 'GitHub listed no commit for the website files' }); return; }
        const p = { v, sha: c.sha, date: c.commit.committer.date || c.commit.author.date };
        try { sessionStorage.setItem(SS_PROV, JSON.stringify(p)); } catch { /* private mode */ }
        show(p);
      }).catch((e) => show({ why: e.limited ? `GitHub's visitor limit is used up until ${fmtTime(e.reset)}` : e.message.replace(/\.$/, '') }));
    }
  }

  // ---------- Changelog page ----------
  if (page === 'changelog') {
    const TYPE_IDS = TYPES.map(([id]) => id);
    const ALIAS = { feature: 'feat', bugfix: 'fix', doc: 'docs', tests: 'test', perf: 'perf', deps: 'build', release: 'chore' };
    function parseCommit(c) {
      const msg = String(c.msg || ''); const [first, ...rest] = msg.split('\n');
      const m = first.match(/^(\w+)(?:\(([^)]+)\))?(!)?:\s*(.+)$/);
      let type = 'other'; let scope = ''; let subject = first; let breaking = false;
      if (m) { const t = (ALIAS[m[1].toLowerCase()] || m[1].toLowerCase()); type = TYPE_IDS.includes(t) ? t : 'other'; scope = m[2] || ''; breaking = !!m[3]; subject = m[4]; }
      else if (/^revert/i.test(first)) type = 'revert';
      const body = rest.join('\n').trim();
      if (/BREAKING CHANGE/.test(body)) breaking = true;
      return { sha: c.sha, at: c.at, url: c.url, author: c.author, type, scope, subject, breaking, body, raw: first };
    }
    const slim = (c) => ({ sha: c.sha, at: Date.parse(c.commit.committer?.date || c.commit.author?.date), msg: scrub(c.commit.message), url: c.html_url, author: (c.author && c.author.login) || c.commit.author?.name || '' });
    let entries = []; let commits = []; let source = null; let fullLoaded = false; let lastErr = null; let releases = null; let relErr = null;
    const cached = load(LS.cl, null);
    const types = new Set();
    const readout = $('[data-clreadout]'); const controls = $('[data-clcontrols]'); const listEl = $('#cllist'); const recov = $('[data-clrecover]');
    actionsBox = $('[data-clactions]');
    const segCount = h('span.recled', { 'data-ghost': '8888' }, h('span', '0000'));
    const segShown = h('span.recled.amber', { 'data-ghost': '8888' }, h('span', '0000'));
    const srcLamp = h('span.lamp.on.amber'); const srcText = h('span.small.mono', 'Waiting for GitHub');
    const loadBar = h('div.recloadbar');
    if (readout) {
      const ex = explain('the changelog readout', 'Changes counts every commit loaded from GitHub; Shown counts the ones that pass the search, type and date filters. The lamp is green when the list came from GitHub just now, amber when it is a copy saved in this browser from an earlier visit, and red when nothing could be loaded.');
      readout.replaceChildren(h('div.row.recreadrow',
        h('div.recprovcell', h('span.lbl', 'Changes'), segCount), h('div.recprovcell', h('span.lbl', 'Shown'), segShown),
        h('div.recprovcell.grow', h('span.lbl', 'Source'), h('div.row', srcLamp, srcText)), ex.key), ex.box, loadBar,
      h('div.row', jobButton('cl-load', 'Load the changelog', 'history', () => ({}), 'btn.tonal.small', 'Read the newest 100 commits and the desktop releases from GitHub again.'),
        jobButton('cl-full', 'Load the full history', 'history', () => ({}), 'btn.tonal.small', 'Slower: follows GitHub page by page (up to 10 more requests) to load older changes. Skipping it keeps only the newest 100 changes on this page.')),
      h('p.small.muted', 'Only the newest 100 changes load at first. Load the full history adds the older ones; until then, older changes are not listed here.'));
    }
    const range = dateRange(() => api && api.refresh(), 'Changelog dates');
    const typeChips = h('div.row.chips.reckinds');
    function drawTypeChips() {
      const counts = {}; entries.forEach((e) => { counts[e.type] = (counts[e.type] || 0) + 1; });
      typeChips.replaceChildren(h('button.chip', { type: 'button', 'aria-pressed': String(!types.size), onclick: () => { types.clear(); drawTypeChips(); api.refresh(); } }, `All types ${entries.length}`),
        ...TYPES.filter(([id]) => counts[id] || types.has(id)).map(([id, l]) => h('button.chip', { type: 'button', 'aria-pressed': String(types.has(id)), title: `${l} (${id}). Pick more than one type to combine them.`, onclick: () => { if (types.has(id)) types.delete(id); else types.add(id); drawTypeChips(); api.refresh(); } }, `${l} ${counts[id] || 0}`)));
    }
    let matcher = () => true; let visible = [];
    const textOf = (e) => `${e.type} ${e.scope} ${e.subject} ${e.sha} ${e.body} ${e.author}`;
    const sb = Site.searchBar('Search changes, for example site or fix', 'Search the changelog');
    const api = Site.wireSearch(sb, { items: () => entries, text: textOf, sample: () => entries.slice(0, 40).map((e) => e.raw), onchange: (m) => { matcher = m; return drawList(); } });
    function view() { return entries.filter((e) => (!types.size || types.has(e.type)) && range.test(e.at) && matcher(textOf(e))); }
    function drawList() {
      if (!listEl) return 0;
      visible = view();
      segCount.firstChild.textContent = String(entries.length).padStart(4, '0'); segShown.firstChild.textContent = String(visible.length).padStart(4, '0');
      if (!entries.length) { listEl.replaceChildren(h('p.recempty', lastErr ? 'No changes could be loaded. The recovery keys above can try again.' : 'Loading changes from GitHub.')); return 0; }
      if (!visible.length) { listEl.replaceChildren(h('p.recempty', `No change matches${types.size ? ` the types ${[...types].join(', ')},` : ''} ${range.active() ? `the dates ${range.describe()},` : ''} and the search "${api.input.value}". Loosen one of them to see more.`)); return 0; }
      const days = new Map(); for (const e of visible) { const k = isoDay(e.at); if (!days.has(k)) days.set(k, []); days.get(k).push(e); }
      const out = [];
      for (const [k, list] of days) {
        const groups = TYPES.map(([id]) => [id, list.filter((e) => e.type === id)]).filter(([, l]) => l.length);
        out.push(h('section.clday.card', { 'aria-label': fmtDay(list[0].at) },
          h('div.row.cldayhead', h('h3', h('time', { datetime: k }, fmtDay(list[0].at))), h('span.tag', `${list.length} change${list.length === 1 ? '' : 's'}`)),
          ...groups.map(([id, l]) => h('div.cltype', h('div.eyebrow.cltypehead', Site.say(`rec.type.${id}`), h('span.tag.cyan', id)),
            h('ul.clentries', l.map((e) => h('li.clentry',
              h('span.mono.cltime', fmtTime(e.at)),
              h('div.clbody', h('div.clsubject.nolang', e.scope ? h('span.tag', e.scope) : null, e.breaking ? h('span.tag.err', 'Breaking') : null, ' ', ...inline(e.subject)),
                e.body ? h('details.clmore', h('summary.small', 'Details'), md(e.body, { label: `Commit message for ${e.sha.slice(0, 7)}` })) : null),
              h('a.mono.clsha', { href: e.url || `${GH}/commit/${e.sha}`, target: '_blank', rel: 'noopener noreferrer', title: `Full commit ID ${e.sha}`, 'aria-label': `Commit ${e.sha.slice(0, 7)} on GitHub` }, e.sha.slice(0, 7)))))))));
      }
      listEl.replaceChildren(...out);
      return visible.length;
    }
    Site.on('change', (k) => { if (['lang', 'funnyEn', 'funnyYue'].includes(k)) drawList(); });
    function exportView(fmt) {
      const v = visible.length ? visible : [];
      const q = api.input.value;
      const head = { range: range.describe(), types: types.size ? [...types] : 'all', search: q || null, exported: new Date().toISOString(), source: `${GH}/commits/main`, encoding: 'UTF-8', lineEndings: 'LF', format: 'material-aws-nuke-changelog version 1', timeZone: tzName };
      if (fmt === 'json') return `${JSON.stringify({ ...head, changes: v.map((e) => ({ sha: e.sha, url: e.url, date: new Date(e.at).toISOString(), type: e.type, scope: e.scope, breaking: e.breaking, subject: e.subject, body: e.body })) }, null, 2)}\n`;
      const lines = ['# Material aws-nuke changelog', '', `- Source: ${head.source}`, `- Range: ${head.range}`, `- Types: ${types.size ? [...types].join(', ') : 'all'}`, `- Search: ${q ? `"${q}"` : 'none'}`, `- Exported: ${head.exported} (times below are ${tzLabel()})`, `- ${v.length} changes, UTF-8, LF line endings`, ''];
      let lastDay = ''; let lastType = '';
      for (const e of v) {
        const d = isoDay(e.at); if (d !== lastDay) { lines.push(`## ${d}`, ''); lastDay = d; lastType = ''; }
        if (e.type !== lastType) { lines.push(`### ${TYPES.find(([id]) => id === e.type)[1]}`, ''); lastType = e.type; }
        lines.push(`- ${fmtTime(e.at)} ${e.scope ? `**${e.scope}:** ` : ''}${e.breaking ? '(breaking) ' : ''}${e.subject} ([${e.sha.slice(0, 7)}](${e.url || `${GH}/commit/${e.sha}`}), \`${e.sha}\`)`);
      }
      return `${lines.join('\n')}\n`;
    }
    if (controls) {
      const ex = explain('the changelog filters', 'Search looks through the type, scope, summary, full commit message and commit ID. The Regex key opens the block builder. The type keys and the date range combine with the search. Copy and Export take exactly the changes shown, with the range, the filters and every full commit ID written into the file.');
      controls.replaceChildren(sb, h('div.recfilters', typeChips, range.el),
        h('div.row.rectoolbar',
          h('button.btn.tonal.small', { type: 'button', title: 'Copy the changes shown, as Markdown with their full commit IDs.', onclick: () => copy(exportView('md')).then(() => notify('rec.cl.copied', { n: visible.length }, 'copy')).catch(() => notify('rec.copy.failed', {}, 'warning')) }, Site.ic('copy', 16), 'Copy the view'),
          h('button.btn.tonal.small', { type: 'button', title: 'Download the changes shown as a Markdown file.', onclick: () => { download(`material-aws-nuke-changelog-${stamp()}.md`, exportView('md'), 'text/markdown'); notify('rec.cl.exported', { n: visible.length, fmt: 'Markdown' }, 'download'); record({ kind: 'data', label: `Exported ${visible.length} changelog entries as Markdown` }); } }, ic('download', 16), 'Export Markdown'),
          h('button.btn.tonal.small', { type: 'button', title: 'Download the changes shown as JSON.', onclick: () => { download(`material-aws-nuke-changelog-${stamp()}.json`, exportView('json'), 'application/json'); notify('rec.cl.exported', { n: visible.length, fmt: 'JSON' }, 'download'); record({ kind: 'data', label: `Exported ${visible.length} changelog entries as JSON` }); } }, ic('download', 16), 'Export JSON'), ex.key), ex.box);
    }
    function setSource(kind, text) { srcLamp.className = `lamp on ${kind === 'live' ? '' : kind === 'cache' ? 'amber' : 'red'}`; srcText.textContent = text; }
    function useCommits(list, src) {
      commits = list; source = src; entries = list.map(parseCommit).filter((e) => Number.isFinite(e.at)).sort((a, b) => b.at - a.at);
      drawTypeChips(); api.refresh();
    }
    function showRecovery() { if (recov) recov.replaceChildren(...(lastErr ? [h('div.card.recfail', h('h3', 'GitHub could not be reached'), h('p.small', `The changelog is read live from GitHub, and that did not work: ${lastErr.message}${cached ? ' The list below is the copy this browser saved on an earlier visit.' : ''}`), recovery(lastErr, 'cl-load'))] : [])); }
    job('cl-load', { t: 'Changelog load', lane: 'github', page: 'changelog', pageName: 'Changelog', quietFail: true, run: async (p, ctl) => {
      const bar = () => loadBar.replaceChildren(progressBar(running.github ? running.github.f : 0, 'Loading the changelog'), h('span.small.mono', running.github ? running.github.text : ''));
      ctl.progress(0.1, 'Reading commits'); bar();
      try {
        const { body } = await gh('/commits?per_page=100');
        const list = (body || []).map(slim);
        lastErr = null; showRecovery();
        store(LS.cl, { at: Date.now(), commits: list.slice(0, 1000) });
        fullLoaded = false; useCommits(list, 'live'); setSource('live', `GitHub, read ${fmtTime(Date.now())}`);
        notify('rec.cl.loaded', { n: list.length }, 'check');
      } catch (e) {
        lastErr = e; showRecovery();
        if (cached && cached.commits && !commits.length) { useCommits(cached.commits, 'cache'); setSource('cache', `Copy saved ${fmtFull(cached.at)}`); notify('rec.cl.cached', { when: fmtFull(cached.at) }, 'warning'); }
        else if (!commits.length) { setSource('none', 'Nothing loaded'); drawList(); }
        notify('rec.cl.failed', { why: e.message }, 'warning');
      }
      ctl.progress(0.6, 'Reading desktop releases'); bar();
      try { const { body } = await gh('/releases?per_page=100'); releases = (body || []).filter((x) => !x.draft && /^desktop-v/.test(x.tag_name)); relErr = null; } catch (e) { relErr = e; }
      ctl.progress(1, 'Done'); bar();
      drawReleases();
      setTimeout(() => loadBar.replaceChildren(), 800);
      if (lastErr) throw lastErr;
    } });
    job('cl-full', { t: 'Full history load', lane: 'github', page: 'changelog', pageName: 'Changelog', run: async (p, ctl) => {
      if (fullLoaded) return;
      let url = `${API}/commits?per_page=100&page=2`; let pageNo = 2; const all = commits.slice(); const MAX = 11;
      ctl.cancel = () => { ctl.cancelled = true; };
      while (url && pageNo <= MAX && !ctl.cancelled) {
        ctl.progress((pageNo - 1) / MAX, `Page ${pageNo} of up to ${MAX}, ${all.length} changes so far`);
        loadBar.replaceChildren(progressBar((pageNo - 1) / MAX, 'Loading the full history'), h('span.small.mono', `Page ${pageNo} of up to ${MAX}`), h('button.chip', { type: 'button', onclick: () => ctl.cancel() }, 'Cancel'));
        const { body, link } = await gh(url);
        const have = new Set(all.map((c) => c.sha));
        (body || []).map(slim).forEach((c) => { if (!have.has(c.sha)) all.push(c); });
        url = nextLink(link); pageNo++;
      }
      loadBar.replaceChildren();
      if (ctl.cancelled) throw new Error('cancelled. The changes loaded so far are listed.');
      fullLoaded = !url; useCommits(all, 'live');
      store(LS.cl, { at: Date.now(), commits: all.slice(0, 1000) });
      notify('rec.cl.full', { n: all.length }, 'check');
    } });

    // Desktop releases, with recorded dim sum code names and rendered release notes.
    const relWrap = $('[data-relsearch]'); const relList = $('#clrels');
    let catalog = null;
    async function loadCatalog() {
      if (catalog) return catalog;
      catalog = fetch('https://raw.githubusercontent.com/Ding-Ding-Projects/dim-sum-photos/main/catalog/index.json').then((r) => (r.ok ? r.json() : Promise.reject(new Error(`HTTP ${r.status}`)))).then((d) => (d.dishes || []).filter((x) => x && x.name && x.image && x.image.path)).catch((e) => { catalog = null; throw e; });
      return catalog;
    }
    const photoUrl = (dish) => { const n = Number(String(dish.id || '').match(/(\d+)$/)?.[1] || 1); const part = n <= 995 ? 1 : Math.floor((n - 996) / 990) + 2; const tag = part === 1 ? 'catalog-v1' : `catalog-v1-part-${String(part).padStart(3, '0')}`; return `https://github.com/Ding-Ding-Projects/dim-sum-photos/releases/download/${tag}/${dish.image.path.split('/').pop()}`; };
    const recordedName = (body) => { const m = String(body || '').match(/(?:dim sum\s+)?code\s*name\s*[:：]\s*\**([^\n*]+?)\**\s*$/im); return m ? m[1].trim() : ''; };
    function codeNameEl(rel) {
      const name = recordedName(rel.body);
      const el = h('div.clcode', { 'aria-live': 'polite' });
      if (!name) { el.append(h('span.small.muted', 'No dim sum code name is recorded in this release\'s notes, so none is shown. Nothing is guessed.')); return el; }
      el.append(h('span.small.muted', 'Checking the code name against the public dim sum catalogue'));
      loadCatalog().then((dishes) => {
        const [en, zh] = name.split(/\s*·\s*/);
        const low = (x) => String(x || '').trim().toLowerCase(); const dish = dishes.find((d) => low(d.name.en) === low(en) && (!zh || d.name.zhHant === zh.trim())) || (zh ? dishes.find((d) => d.name.zhHant === zh.trim()) : null);
        if (!dish) { el.replaceChildren(h('span.tag.err', 'Code name not in the catalogue'), h('span.small', ` The notes say "${name}", which the public catalogue does not list, so it is not shown as a code name.`)); return; }
        const alt = (dish.image.alt && dish.image.alt.en) || `Photograph of ${dish.name.en}`;
        el.replaceChildren(h('span.lbl', 'Code name'), h('b.nolang', `${dish.name.en} · ${dish.name.zhHant}`), h('a.chip', { href: photoUrl(dish), target: '_blank', rel: 'noopener noreferrer', 'aria-label': `Photo of ${dish.name.en} (${dish.name.zhHant}): ${alt}`, title: alt }, Site.ic('eye', 14), 'Photo'));
      }).catch(() => { el.replaceChildren(h('span.lbl', 'Code name'), h('b.nolang', name), h('span.small.muted', ' (recorded in the notes; the public catalogue could not be reached to check it)')); });
      return el;
    }
    function drawReleases() {
      if (!relList) return;
      if (relErr && !releases) { relList.replaceChildren(h('div.card.recfail', h('h3', 'The release list could not be loaded'), h('p.small', relErr.message), recovery(relErr, 'cl-load'))); return; }
      if (!releases) return;
      if (!releases.length) { relList.replaceChildren(h('p.recempty', 'No desktop build has been published yet.')); return; }
      const mb = (n) => `${(n / 1048576).toFixed(1)} MB`;
      relList.replaceChildren(...releases.map((x, i) => {
        const ver = (x.tag_name.match(/^desktop-v(.+)$/) || [])[1] || x.tag_name; const t = Date.parse(x.published_at || x.created_at);
        return h('article.card.clrel', { 'data-search': `${x.name} ${x.tag_name} ${recordedName(x.body)} ${(x.assets || []).map((a) => a.name).join(' ')}` },
          h('div.row', { style: { justifyContent: 'space-between' } }, h('h3', x.name || x.tag_name), h(`span.tag.${i ? 'cyan' : 'ok'}`, i ? 'Older' : 'Newest')),
          h('div.row', h('span.recled.amber.nolang', ver), h('span.small.mono', `${fmtFull(t)} ${tzLabel(t)}`)),
          codeNameEl(x),
          h('div.row.chips', (x.assets || []).length ? x.assets.map((a) => h('a.chip', { href: a.browser_download_url }, ic('download', 14), `${a.name.split('.').pop()} ${mb(a.size)}`)) : h('span.small.muted', 'No files attached')),
          h('details.clnotes', h('summary', 'Release notes'), md(x.body, { label: `Release notes for ${x.name || x.tag_name}`, base: `${GH}/blob/${x.target_commitish || 'main'}/` })),
          h('a.btn.tonal.small', { href: x.html_url, target: '_blank', rel: 'noopener noreferrer' }, Site.ic('link', 16), 'Open on GitHub'));
      }));
      const w = $('.searchwrap', relWrap); if (w && w._search) w._search.refresh();
    }
    if (relWrap) {
      const w = Site.searchBar('Search releases, code names and files, for example AppImage', 'Search desktop releases', '#clrels .clrel');
      relWrap.replaceChildren(w); Site.wireSearch(w);
    }
    if (cached && cached.commits) { useCommits(cached.commits, 'cache'); setSource('cache', `Copy saved ${fmtFull(cached.at)}, checking GitHub`); }
    else drawList();
    drawActions();
    request('cl-load', {}, { silent: true }).then(() => request('actions-check', {}, { silent: true }));
  } else if ($('[data-clactions]')) { actionsBox = $('[data-clactions]'); drawActions(); }

  // Jobs that were queued before a reload pick up where they left off.
  qChanged(); setTimeout(pump, 400);
  window.SiteRecords = { open: openRecords, record, request, md, notes: () => notes.slice(), history: () => hist.slice() };
})();
