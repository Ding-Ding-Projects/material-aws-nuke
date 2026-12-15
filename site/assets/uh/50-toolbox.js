/* Toolbox page: a dockable workspace of tools that run in the browser.
   Tools: file converter, Base64, JSON to types, API requests, server setup builder, notes.
   The workspace (tabs, splits, drag to dock, saved layout) is written here, no library.
   Palette commands work on every page and open toolbox.html#<tool>. Nothing is uploaded. */
(() => {
  'use strict';
  const Site = window.Site;
  if (!Site) return;
  const { h, $, $$ } = Site;
  const onPage = document.body.dataset.page === 'toolbox';
  const M = (id, en, yue) => Site.message(id, { en, yue });
  const say = (id, vars, icon) => Site.notify(id, vars || {}, icon);
  const T = (s) => Site.t(s);

  // ---------- Tool list (also used by the palette on every page) ----------
  const TOOLS = [
    { id: 'converter', t: 'File converter', s: 'JSON, YAML, CSV, images and text encodings', icon: 'swap', keys: 'convert yaml json csv png jpeg webp image encoding utf-8' },
    { id: 'base64', t: 'Base64', s: 'Encode and decode text and files', icon: 'binary', keys: 'base64 encode decode data url hex url-safe' },
    { id: 'types', t: 'JSON to types', s: 'TypeScript, JSON Schema, Go and Python from JSON', icon: 'braces', keys: 'quicktype typescript schema go python dataclass interface generate' },
    { id: 'api', t: 'API requests', s: 'Send requests, keep history and collections', icon: 'send', keys: 'api postman http request fetch rest collection environment' },
    { id: 'server', t: 'Server setup', s: 'docker-compose.yml and docker run for the web app', icon: 'server', keys: 'docker compose server web app container builder' },
    { id: 'notes', t: 'Notes', s: 'Rich text notes kept in this browser', icon: 'note', keys: 'notes rich text editor write' },
  ];
  const DESK = [
    { id: 'virtual-disks', t: 'Virtual disk manager' },
    { id: 'quick-pack-actions', t: 'Quick pack on GitHub Actions' },
    { id: 'vm-manager', t: 'Virtual machine manager' },
    { id: 'installer-builder', t: 'Installer builder' },
    { id: 'ollama-manager', t: 'Local AI model manager' },
  ];
  const toolById = (id) => TOOLS.find((x) => x.id === id);

  // Extra icons drawn here (the shared set has no converter, server or note icons).
  const XI = {
    swap: '<path d="M7 4 3 8l4 4"/><path d="M3 8h13a4 4 0 0 1 4 4"/><path d="m17 20 4-4-4-4"/><path d="M21 16H8a4 4 0 0 1-4-4"/>',
    binary: '<rect x="3" y="4" width="6" height="7" rx="2"/><path d="M15 4h3v7M15 11h6M4 14h3v7M3 21h6"/><rect x="15" y="14" width="6" height="7" rx="2"/>',
    braces: '<path d="M8 3H7a2 2 0 0 0-2 2v4a2 2 0 0 1-2 2 2 2 0 0 1 2 2v4a2 2 0 0 0 2 2h1"/><path d="M16 3h1a2 2 0 0 1 2 2v4a2 2 0 0 0 2 2 2 2 0 0 0-2 2v4a2 2 0 0 1-2 2h-1"/>',
    send: '<path d="M22 2 11 13"/><path d="M22 2 15 22l-4-9-9-4z"/>',
    server: '<rect x="3" y="3" width="18" height="7" rx="2"/><rect x="3" y="14" width="18" height="7" rx="2"/><path d="M7 6.5h.01M7 17.5h.01"/>',
    note: '<path d="M4 4h16v12l-4 4H4z"/><path d="M16 20v-4h4M8 9h8M8 13h5"/>',
    pin: '<path d="M12 17v5"/><path d="M9 3h6l-1 6 4 4H6l4-4z"/>',
    undo: '<path d="M9 14 4 9l5-5"/><path d="M4 9h11a5 5 0 0 1 0 10h-3"/>',
    redo: '<path d="m15 14 5-5-5-5"/><path d="M20 9H9a5 5 0 0 0 0 10h3"/>',
    down: '<path d="M12 3v12"/><path d="m7 10 5 5 5-5"/><path d="M5 21h14"/>',
    up: '<path d="M12 21V9"/><path d="m7 14 5-5 5 5"/><path d="M5 3h14"/>',
    split: '<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M12 4v16"/>',
    trash: '<path d="M3 6h18M8 6V4h8v2M6 6l1 14h10l1-14"/>',
    play: '<path d="M7 4v16l13-8z"/>',
    stop: '<rect x="6" y="6" width="12" height="12" rx="2"/>',
    pause: '<path d="M8 5v14M16 5v14"/>',
  };
  function ic(name, size = 18) {
    if (!XI[name]) return Site.ic(name, size);
    const s = Site.ic('page', size); s.innerHTML = XI[name]; return s;
  }

  // ---------- Messages: five funny levels in English and Cantonese, same facts at every level ----------
  M('tbx.open', ['{name} opened.', '{name} opened in the workspace.', '{name} is open. Tools at the ready.', '{name} rolled out of the tool cupboard.', '{name} is OPEN! The tool cupboard creaked dramatically.'],
    ['已開{name}。', '已喺工作區開咗{name}。', '{name}開咗，工具準備就緒。', '{name}由工具櫃碌咗出嚟。', '{name}開晒！工具櫃戲劇性咁吱咗一聲。']);
  M('tbx.close', ['{name} closed. Reopen it from the tab search.', '{name} closed. Find it in the tab search to reopen it.', '{name} closed. It waits in the tab search.', '{name} went back in the cupboard. The tab search knows where.', '{name} CLOSED! It is napping in the tab search until you call.'],
    ['已關{name}，可以喺分頁搜尋重開。', '{name}關咗，喺分頁搜尋搵返佢就重開得。', '{name}關咗，喺分頁搜尋度等你。', '{name}返咗工具櫃，分頁搜尋知佢喺邊。', '{name}關晒！佢喺分頁搜尋度瞓緊，叫佢就醒。']);
  M('tbx.split', ['{name} moved to a new panel on the {side}.', '{name} now has its own panel on the {side}.', '{name} split off to the {side}. More room for everyone.', '{name} moved out to the {side}. Its own office at last.', '{name} SPLIT to the {side}! New panel, new view, same tool.'],
    ['{name}搬咗去{side}嘅新面板。', '{name}而家喺{side}有自己嘅面板。', '{name}分咗去{side}，大家都闊落啲。', '{name}搬咗去{side}，終於有自己間房。', '{name}分晒出去{side}！新面板、新景觀、同一件工具。']);
  M('tbx.moved', ['{name} moved.', '{name} moved to its new place.', '{name} moved. The workspace is rearranged.', '{name} moved. The furniture is shuffled.', '{name} MOVED! Interior design complete.'],
    ['已移動{name}。', '{name}已經搬到新位置。', '{name}搬咗，工作區重新排好。', '{name}搬咗，傢俬重新擺過。', '{name}搬晒！室內設計完成。']);
  M('tbx.pin', ['{name} pinned.', '{name} pinned to the front of its strip.', '{name} pinned. It stays at the front.', '{name} pinned. Bulk closes cannot touch it now.', '{name} PINNED! Nailed to the front, bulk closes bounce off.'],
    ['已釘住{name}。', '{name}已經釘喺分頁列最前。', '{name}釘咗，會一直喺最前。', '{name}釘咗，批量關閉郁唔到佢。', '{name}釘實晒！釘喺最前，批量關閉彈返開。']);
  M('tbx.unpin', ['{name} unpinned.', '{name} unpinned.', '{name} unpinned. It moves like the rest again.', '{name} unpinned. Back with the crowd.', '{name} UNPINNED! Free to roam the strip again.'],
    ['已取消釘住{name}。', '{name}已取消釘住。', '{name}取消釘住，同其他分頁一樣郁得。', '{name}取消釘住，返返入人群。', '{name}唔再釘住！又可以周圍走喇。']);
  M('tbx.reset', ['Layout reset. Every tool is open again.', 'Workspace layout reset to the default. Every tool is open.', 'Layout reset. Factory arrangement, every tool open.', 'Layout reset. The tools lined back up like nothing happened.', 'Layout RESET! Every tool is back in its factory spot.'],
    ['排版已還原，所有工具重新打開。', '工作區排版已還原做預設，所有工具都開咗。', '排版還原咗，原廠排法，所有工具都開咗。', '排版還原咗，工具好似乜都冇發生過咁排返好。', '排版還原晒！所有工具返晒原廠位置。']);
  M('tbx.openall', ['{n} tabs reopened.', '{n} closed tabs reopened.', '{n} tabs reopened. Full house.', '{n} tabs came back from their break.', '{n} tabs REOPENED! Full house, nobody missing.'],
    ['已重開 {n} 個分頁。', '已重開 {n} 個關咗嘅分頁。', '重開咗 {n} 個分頁，全部到齊。', '{n} 個分頁小休完返嚟。', '重開晒 {n} 個分頁！全部到齊，一個都唔少。']);
  M('tbx.bulk', ['{n} tabs closed. Pinned tabs were kept.', '{n} tabs closed. Pinned tabs were left open.', '{n} tabs closed. Pinned ones stayed put.', '{n} tabs closed. The pinned ones held on tight.', '{n} tabs CLOSED! Pinned tabs clung on like limpets.'],
    ['已關 {n} 個分頁，釘住嘅冇關。', '已關 {n} 個分頁，釘住嘅保留咗。', '關咗 {n} 個分頁，釘住嘅冇郁。', '關咗 {n} 個分頁，釘住嘅揸得好實。', '關晒 {n} 個分頁！釘住嘅好似石狗公咁黐實。']);
  M('tbx.bulkempty', ['Type some text first. Nothing was closed.', 'Type text in the tab search first. Nothing was closed.', 'The tab search is empty, so nothing was closed.', 'Empty search, so nothing closed. Safety first.', 'EMPTY search! Closing everything by accident is not on the menu.'],
    ['請先輸入文字，冇關任何分頁。', '請先喺分頁搜尋打字，冇關任何嘢。', '分頁搜尋係空嘅，所以冇關嘢。', '搜尋係空，所以冇關嘢，安全第一。', '搜尋係空嘅！唔小心關晒唔喺餐牌度。']);
  M('tbx.bulkbad', ['The pattern is not valid. Nothing was closed.', 'The search pattern is not valid. Nothing was closed.', 'That pattern does not work yet, so nothing was closed.', 'Broken pattern, so nothing closed. Fix it and try again.', 'INVALID pattern! Nothing closed, the regex needs a hug.'],
    ['搜尋模式無效，冇關任何分頁。', '搜尋模式唔啱，冇關任何嘢。', '個模式未用得，所以冇關嘢。', '模式壞咗，所以冇關嘢，整好再試。', '模式無效！冇關嘢，個正規表示式需要攬攬。']);
  M('tbx.bulknone', ['No unpinned tab matches. Nothing was closed.', 'No unpinned tab matches. Nothing was closed.', 'No unpinned tab matches, so nothing closed.', 'Nothing unpinned matches. The tabs are safe.', 'NO match! Every tab survives this round.'],
    ['冇未釘住嘅分頁符合，冇關嘢。', '冇未釘住嘅分頁符合，冇關任何嘢。', '冇未釘住嘅分頁符合，所以冇關。', '冇未釘住嘅符合，分頁全部安全。', '一個都唔符合！所有分頁今輪生還。']);
  M('tbx.download', ['Downloaded {name}.', '{name} downloaded.', '{name} downloaded. Check your downloads folder.', '{name} landed in your downloads folder.', '{name} DOWNLOADED! Special delivery to your downloads folder.'],
    ['已下載 {name}。', '{name} 已下載。', '{name} 下載咗，睇吓下載資料夾。', '{name} 降落咗喺你嘅下載資料夾。', '{name} 下載晒！專人送到下載資料夾。']);
  M('tbx.cleared', ['Toolbox data cleared from this browser.', 'Toolbox data cleared: history, collections, notes and forms.', 'Toolbox data cleared. A clean bench.', 'Toolbox data cleared. The bench is spotless.', 'Toolbox data WIPED! History, collections, notes and forms all gone.'],
    ['已清除呢個瀏覽器入面嘅工具箱資料。', '工具箱資料已清除：紀錄、集合、筆記同表格。', '工具箱資料清咗，工作枱乾乾淨淨。', '工具箱資料清咗，工作枱一塵不染。', '工具箱資料清晒！紀錄、集合、筆記、表格全部冇晒。']);
  M('tbx.confirm', ['Press again to confirm.', 'Press the key again to confirm.', 'Press again to confirm. This cannot be undone.', 'Press again if you really mean it. No undo after this.', 'Press AGAIN to confirm! There is no undo button for this one.'],
    ['再撳一次確認。', '再撳多一次確認。', '再撳一次確認，做咗就返唔到轉頭。', '真係要嘅話再撳一次，之後冇得還原。', '再撳一次確認！呢個冇得還原㗎。']);
  M('tbx.undo', ['Undone.', 'Last change undone.', 'Undone. Back one step.', 'Undone. Time went back one step.', 'UNDONE! Rewound one step.'],
    ['已還原。', '已還原上一個改動。', '還原咗，退後一步。', '還原咗，時光倒流一步。', '還原晒！倒帶一步。']);
  M('tbx.redo', ['Redone.', 'Change redone.', 'Redone. Forward one step.', 'Redone. Time skipped forward again.', 'REDONE! Fast forward one step.'],
    ['已重做。', '已重做改動。', '重做咗，向前一步。', '重做咗，時光又向前跳。', '重做晒！快進一步。']);
  M('tbx.nothing', ['Nothing to undo or redo.', 'There is nothing to undo or redo.', 'Nothing to undo or redo yet.', 'Nothing to undo or redo. The past is empty.', 'NOTHING to undo or redo! History is a blank page.'],
    ['冇嘢可以還原或者重做。', '冇改動可以還原或者重做。', '暫時冇嘢可以還原或者重做。', '冇嘢可以還原或重做，過去係一片空白。', '乜都冇得還原或重做！歷史係一張白紙。']);
  M('conv.done', ['{name} is ready to download.', '{name} converted and checked. Ready to download.', '{name} converted and checked. Grab it below.', '{name} came out of the converter checked and warm.', '{name} CONVERTED and checked! Fresh out of the machine.'],
    ['{name} 準備好下載。', '{name} 轉換咗兼檢查好，可以下載。', '{name} 轉換兼檢查咗，喺下面攞。', '{name} 由轉換機出嚟，檢查過仲熱辣辣。', '{name} 轉換晒兼檢查過！新鮮出爐。']);
  M('conv.fail', ['{name} could not be converted: {why}', '{name} could not be converted: {why}', '{name} did not convert: {why}', '{name} jammed the converter: {why}', '{name} JAMMED the converter! Reason: {why}'],
    ['{name} 轉換唔到：{why}', '{name} 轉換唔到：{why}', '{name} 轉唔到：{why}', '{name} 卡死咗轉換機：{why}', '{name} 卡爆轉換機！原因：{why}']);
  M('conv.cancel', ['Conversion stopped. Finished files are kept.', 'Conversion stopped. Files already done are kept.', 'Conversion stopped. Finished ones stay.', 'Conversion stopped mid-way. The finished ones are safe.', 'Conversion HALTED! Finished files kept, the rest stand down.'],
    ['轉換已停止，做好咗嘅保留。', '轉換停咗，已經做好嘅檔案會保留。', '轉換停咗，做好嘅留低。', '轉換做到一半停咗，做好嘅冇事。', '轉換緊急停止！做好嘅保留，其餘收隊。']);
  M('b64.bad', ['The Base64 is not valid: {why}', 'The Base64 text is not valid: {why}', 'That Base64 does not decode: {why}', 'That Base64 is scrambled: {why}', 'Base64 SCRAMBLED! {why}'],
    ['Base64 無效：{why}', 'Base64 文字無效：{why}', '呢段 Base64 解唔到：{why}', '呢段 Base64 亂晒：{why}', 'Base64 亂到七彩！{why}']);
  M('b64.file', ['{name} done and verified.', '{name} done. The SHA-256 round trip matched.', '{name} done. The round trip check matched.', '{name} done. Encoded, decoded back and matched.', '{name} DONE! Round trip matched to the last byte.'],
    ['{name} 完成兼驗證咗。', '{name} 完成，SHA-256 來回檢查吻合。', '{name} 完成，來回檢查吻合。', '{name} 完成，編碼再解返，完全吻合。', '{name} 完成晒！來回檢查連最後一個位元組都啱。']);
  M('b64.verifyfail', ['{name} failed the check. Nothing was saved.', '{name} failed the round trip check. Nothing was saved.', '{name} did not match on the way back, so nothing was saved.', '{name} came back different. Nothing saved, to be safe.', '{name} FAILED the check! Nothing saved, no half-baked files.'],
    ['{name} 檢查失敗，冇儲存任何嘢。', '{name} 來回檢查唔吻合，冇儲存。', '{name} 解返出嚟唔一樣，所以冇儲存。', '{name} 返嚟唔同咗，為安全冇儲存。', '{name} 檢查失敗！冇儲存，唔出半生熟檔案。']);
  M('b64.cancel', ['Stopped. Nothing was saved.', 'File conversion stopped. Nothing was saved.', 'Stopped part way. Nothing was saved.', 'Stopped. No half files left lying around.', 'STOPPED! Nothing saved, no half files anywhere.'],
    ['停咗，冇儲存任何嘢。', '檔案轉換停咗，冇儲存。', '做到一半停咗，冇儲存。', '停咗，冇半份檔案周圍擺。', '停晒！冇儲存，冇半份檔案。']);
  M('hist.clear', ['History cleared.', 'History cleared from this browser.', 'History cleared. Clean slate.', 'History cleared. Nobody will ever know.', 'History CLEARED! The slate is spotless.'],
    ['紀錄已清除。', '已清除呢個瀏覽器嘅紀錄。', '紀錄清咗，重新開始。', '紀錄清咗，冇人會知。', '紀錄清晒！白板一樣乾淨。']);
  M('qt.bad', ['The JSON is not valid: {why}', 'The JSON could not be read: {why}', 'That JSON does not parse: {why}', 'That JSON tripped over itself: {why}', 'JSON TRIPPED! {why}'],
    ['JSON 無效：{why}', 'JSON 讀唔到：{why}', '呢段 JSON 解析唔到：{why}', '呢段 JSON 自己絆親自己：{why}', 'JSON 跌親！{why}']);
  M('api.ok', ['Response {status} in {ms} ms.', 'Response {status} received in {ms} ms.', 'Response {status} back in {ms} ms.', 'Response {status} raced back in {ms} ms.', 'Response {status} in {ms} ms! The wire is humming.'],
    ['回應 {status}，用咗 {ms} 毫秒。', '收到回應 {status}，用咗 {ms} 毫秒。', '回應 {status} 喺 {ms} 毫秒返嚟。', '回應 {status} 衝返嚟，用咗 {ms} 毫秒。', '回應 {status}，{ms} 毫秒！條線嗡嗡聲。']);
  M('api.fail', ['No response. The browser blocked it or the server did not answer. Cross-origin rules (CORS) are the usual cause.', 'No response. The browser blocked the request or the server did not answer. Cross-origin rules (CORS) are the usual cause.', 'No response. Most likely the server does not allow requests from this website (CORS), or it is offline.', 'No response. The server probably does not let other websites call it (CORS), or it is napping.', 'NO response! The server likely refuses calls from other websites (CORS), or it is offline.'],
    ['冇回應，瀏覽器擋咗或者伺服器冇答。通常係跨來源規則（CORS）。', '冇回應，瀏覽器擋咗請求或者伺服器冇答。通常係跨來源規則（CORS）。', '冇回應，多數係伺服器唔准呢個網站叫佢（CORS），或者佢熄咗。', '冇回應，伺服器應該唔俾其他網站叫佢（CORS），或者佢瞓緊。', '冇回應！伺服器多數拒絕其他網站（CORS），或者佢熄咗機。']);
  M('api.timeout', ['Stopped after {s} seconds with no answer.', 'The request stopped after {s} seconds with no answer.', 'No answer after {s} seconds, so it stopped.', 'Waited {s} seconds, heard nothing, gave up.', 'TIMEOUT after {s} seconds! The server left us on read.'],
    ['等咗 {s} 秒冇回應，已停止。', '請求等咗 {s} 秒冇回應，停咗。', '{s} 秒都冇回應，所以停咗。', '等咗 {s} 秒都冇聲氣，放棄。', '{s} 秒超時！伺服器已讀不回。']);
  M('api.badurl', ['Enter a full address that starts with https:// or http://.', 'Enter a full address that starts with https:// or http://.', 'The address needs to start with https:// or http://.', 'That address is missing its https:// or http:// start.', 'Address needs https:// or http:// at the front! Like a proper envelope.'],
    ['請輸入以 https:// 或 http:// 開頭嘅完整地址。', '請輸入以 https:// 或 http:// 開頭嘅完整地址。', '地址要用 https:// 或 http:// 開頭。', '呢個地址漏咗 https:// 或 http:// 開頭。', '地址前面要有 https:// 或 http://！好似信封要寫地址咁。']);
  M('api.saved', ['Saved to {name}.', 'Request saved to the collection {name}.', 'Saved to {name}. Secret values were left out.', 'Saved to {name}. Secrets stayed in your head, not on disk.', 'SAVED to {name}! Secrets were left out, as always.'],
    ['已儲存到 {name}。', '請求已儲存到集合 {name}。', '已儲存到 {name}，秘密值冇存。', '已儲存到 {name}，秘密留喺你個腦，唔喺硬碟。', '儲存晒到 {name}！秘密值照舊冇存。']);
  M('api.imported', ['{n} requests imported.', '{n} requests imported into a new collection.', '{n} requests imported. Ready to send.', '{n} requests moved in and unpacked.', '{n} requests IMPORTED! Unpacked and ready to fire.'],
    ['已匯入 {n} 個請求。', '已匯入 {n} 個請求到新集合。', '匯入咗 {n} 個請求，可以發送。', '{n} 個請求搬咗入嚟拆好箱。', '匯入晒 {n} 個請求！拆好箱準備發射。']);
  M('api.importfail', ['That file could not be imported: {why}', 'That file could not be imported: {why}', 'Import did not work: {why}', 'The import fell over: {why}', 'Import FAILED! {why}'],
    ['匯入唔到呢個檔案：{why}', '匯入唔到呢個檔案：{why}', '匯入唔成功：{why}', '匯入跌咗一跤：{why}', '匯入失敗！{why}']);
  M('srv.invalid', ['Fix the form first: {why}', 'Fix the form before copying: {why}', 'One setting needs fixing first: {why}', 'The form has a wobble: {why}', 'Form says NO! {why}'],
    ['請先改好表格：{why}', '複製之前請改好表格：{why}', '有個設定要先改好：{why}', '表格有啲唔妥：{why}', '表格話唔得！{why}']);
  M('srv.preset', ['Preset applied: {name}.', 'Preset applied: {name}. Undo puts it back.', 'Preset {name} applied. Undo works if you change your mind.', 'Preset {name} applied. Undo is standing by.', 'Preset {name} APPLIED! Undo is on standby.'],
    ['已套用預設：{name}。', '已套用預設：{name}，還原可以改返。', '套用咗預設 {name}，改變主意可以還原。', '套用咗預設 {name}，還原隨時候命。', '預設 {name} 套用晒！還原隨時候命。']);
  M('notes.new', ['New note started.', 'New blank note started.', 'New blank note. Start typing.', 'A fresh blank note. The page is yours.', 'NEW note! A perfectly blank page awaits.'],
    ['已開新筆記。', '已開新嘅空白筆記。', '新空白筆記，開始打字啦。', '一張新嘅白紙，任你寫。', '新筆記！一張完美白紙等緊你。']);
  M('notes.deleted', ['Note deleted: {name}.', 'Note deleted: {name}.', 'Note {name} deleted.', 'Note {name} is gone for good.', 'Note {name} DELETED! Gone like yesterday\'s lunch.'],
    ['已刪除筆記：{name}。', '已刪除筆記：{name}。', '筆記 {name} 刪咗。', '筆記 {name} 永遠消失咗。', '筆記 {name} 刪晒！好似琴日個午餐咁冇咗。']);
  M('notes.paste', ['Pasted as clean text. Styles and scripts were removed.', 'Pasted with formatting cleaned. Styles and scripts were removed.', 'Pasted and cleaned. Only headings, lists, links and basic styles kept.', 'Pasted and scrubbed. The odd fonts and scripts stayed outside.', 'Pasted and SCRUBBED! Weird fonts and scripts left at the door.'],
    ['已用乾淨文字貼上，樣式同程式碼已移除。', '已貼上兼清理格式，樣式同程式碼已移除。', '貼上兼清理咗，只保留標題、清單、連結同基本樣式。', '貼上兼洗乾淨，怪字型同程式碼留咗喺門口。', '貼上兼洗刷晒！怪字型同程式碼喺門口止步。']);
  M('notes.badlink', ['Links must start with https://, http:// or mailto:.', 'Links must start with https://, http:// or mailto:.', 'That link needs https://, http:// or mailto: at the start.', 'That link is missing its https://, http:// or mailto: start.', 'Link REJECTED! It needs https://, http:// or mailto: in front.'],
    ['連結要用 https://、http:// 或 mailto: 開頭。', '連結要用 https://、http:// 或 mailto: 開頭。', '呢條連結開頭要有 https://、http:// 或 mailto:。', '呢條連結漏咗 https://、http:// 或 mailto: 開頭。', '連結唔收！前面要有 https://、http:// 或 mailto:。']);

  // ---------- Labels in Cantonese ----------
  Site.strings({
    Toolbox: '工具箱', 'File converter': '檔案轉換器', Base64: 'Base64', 'JSON to types': 'JSON 轉類型', 'API requests': 'API 請求', 'Server setup': '伺服器設定', Notes: '筆記',
    'Reset layout': '還原排版', 'Open every tab': '打開所有分頁', 'Close tabs containing text': '關閉含有文字嘅分頁', 'Close tabs not containing text': '關閉唔含文字嘅分頁',
    Close: '關閉', Pin: '釘住', Unpin: '取消釘住', Open: '打開', Closed: '已關閉', Pinned: '已釘住', Cancel: '取消', Copy: '複製', Download: '下載', Undo: '還原', Redo: '重做',
    'Convert all': '全部轉換', 'Clear list': '清除清單', Convert: '轉換', Encode: '編碼', Decode: '解碼', Send: '發送', Save: '儲存', Import: '匯入', Export: '匯出', Delete: '刪除', Load: '載入',
    'New note': '新筆記', 'Clear history': '清除紀錄', History: '紀錄', Collections: '集合', Environments: '環境', Headers: '標頭', Body: '內容', Params: '參數', Auth: '授權', Code: '程式碼',
    'Desktop app tools': '桌面版工具', 'Desktop app only': '只限桌面版', 'Why it needs the desktop app': '點解要用桌面版', 'Get the desktop app': '下載桌面版',
    'Handy tools that run in your browser': '喺瀏覽器運行嘅實用工具', 'Works in this browser': '喺呢個瀏覽器用得', 'Not in the website': '網站版冇',
    'Pick files': '揀檔案', 'Drop files here or press to pick': '將檔案拖放到呢度，或者撳一下揀檔案', 'Paste text instead': '改為貼上文字', 'Converter catalogue': '轉換器目錄',
    'Inferred types': '推斷出嚟嘅類型', 'Start from defaults': '由預設開始', Presets: '預設', 'Live preview': '即時預覽', 'Workspace': '工作區', 'Tabs and catalogue': '分頁同目錄',
  });

  // ---------- Small helpers ----------
  const STORE = 'man-toolbox';
  const store = (() => {
    let d = {};
    try { d = JSON.parse(localStorage.getItem(STORE) || '{}') || {}; } catch { d = {}; }
    const save = () => { try { localStorage.setItem(STORE, JSON.stringify(d)); } catch { /* full or private */ } };
    return { get: (k, def) => (k in d ? d[k] : def), set: (k, v) => { d[k] = v; save(); }, clear: () => { d = {}; save(); } };
  })();
  const fmtBytes = (n) => (n < 1024 ? `${n} B` : n < 1048576 ? `${(n / 1024).toFixed(1)} KB` : n < 1073741824 ? `${(n / 1048576).toFixed(1)} MB` : `${(n / 1073741824).toFixed(2)} GB`);
  function download(data, name, type = 'application/octet-stream') {
    const blob = data instanceof Blob ? data : new Blob([data], { type });
    const a = h('a', { href: URL.createObjectURL(blob), download: name });
    document.body.append(a); a.click(); a.remove();
    setTimeout(() => URL.revokeObjectURL(a.href), 4000);
    say('tbx.download', { name }, 'check');
  }
  function copy(text) {
    (navigator.clipboard ? navigator.clipboard.writeText(text) : Promise.reject())
      .then(() => say('copied')).catch(() => Site.toast('Copy failed. Select the text and copy it yourself.', 'warning'));
  }
  async function sha256(buf) {
    if (!crypto.subtle) return '';
    const d = await crypto.subtle.digest('SHA-256', buf);
    return Array.from(new Uint8Array(d), (b) => b.toString(16).padStart(2, '0')).join('');
  }
  const debounce = (fn, ms) => { let t; return (...a) => { clearTimeout(t); t = setTimeout(() => fn(...a), ms); }; };
  // Segmented switch, same markup as the settings drawer.
  function seg(opts, val, change, label) {
    const box = h('div.segs', { role: 'radiogroup', 'aria-label': label });
    box.append(...opts.map(([v, l]) => h('button.seg', { type: 'button', role: 'radio', 'aria-checked': String(v === val), 'data-v': v, onclick: (e) => { $$('.seg', box).forEach((b) => b.setAttribute('aria-checked', String(b === e.currentTarget))); change(v); } }, l)));
    box.setValue = (v) => $$('.seg', box).forEach((b) => b.setAttribute('aria-checked', String(b.dataset.v === v)));
    return box;
  }
  const key = (label, icon, onclick, cls = '.tonal.small', attrs = {}) => h(`button.btn${cls}`, Object.assign({ type: 'button', onclick }, attrs), icon ? ic(icon, 16) : null, label);
  function field(label, control, hint) {
    return h('label.tbx-field', h('span.tbx-flabel', label), control, hint ? h('span.tbx-hint', hint) : null);
  }
  const input = (attrs) => h('input.tbx-in', Object.assign({ type: 'text', spellcheck: 'false', autocomplete: 'off' }, attrs));
  const area = (attrs) => h('textarea.tbx-ta', Object.assign({ spellcheck: 'false' }, attrs));
  function select(opts, val, attrs = {}) {
    const s = h('select.tbx-sel', attrs, opts.map(([v, l]) => h('option', { value: v }, l)));
    s.value = val; return s;
  }
  // Tool header with an info key that shows a plain explanation.
  function head(title, explain, ...extra) {
    const more = h('div.explain', { hidden: true }, explain);
    const info = h('button.infokey', { type: 'button', 'aria-label': `What ${title} does`, 'aria-expanded': 'false', onclick: () => { more.hidden = !more.hidden; info.setAttribute('aria-expanded', String(!more.hidden)); } }, Site.ic('info', 14));
    return h('div.tbx-head', h('div.tbx-htop', h('h2.tbx-title', title), info, h('span.grow'), ...extra), more);
  }
  // A small inline explanation behind an info key, for any control.
  function infoFor(label, text) {
    const more = h('div.explain.tbx-explain', { hidden: true }, text);
    const b = h('button.infokey', { type: 'button', 'aria-label': `What ${label} means`, 'aria-expanded': 'false', onclick: () => { more.hidden = !more.hidden; b.setAttribute('aria-expanded', String(!more.hidden)); } }, Site.ic('info', 14));
    return [b, more];
  }
  // Two-press confirm for anything that cannot be undone.
  function confirmKey(label, icon, run) {
    let armed = 0;
    const b = key(label, icon, () => {
      if (Date.now() - armed < 4000) { armed = 0; b.classList.remove('armed'); run(); return; }
      armed = Date.now(); b.classList.add('armed'); say('tbx.confirm', {}, 'warning');
      setTimeout(() => b.classList.remove('armed'), 4000);
    });
    return b;
  }
  // A search bar with the regex builder over a list the tool draws itself.
  function listSearch(placeholder, label, items, text) {
    const wrap = Site.searchBar(placeholder, label);
    const api = Site.wireSearch(wrap, { items, text: text || ((el) => el.dataset.search || el.textContent) });
    return { wrap, api };
  }
  // Mini tab strip inside a tool (real tabs with arrow keys).
  function miniTabs(defs, label, onchange) {
    const strip = h('div.tbx-mtabs', { role: 'tablist', 'aria-label': label });
    const panels = {}; let cur = defs[0][0];
    const btns = defs.map(([id, l]) => h('button.tbx-mtab', { type: 'button', role: 'tab', 'data-id': id, 'aria-selected': String(id === cur), tabindex: id === cur ? '0' : '-1', onclick: () => pick(id), onkeydown: (e) => {
      const i = defs.findIndex((d) => d[0] === id);
      const j = e.key === 'ArrowRight' ? i + 1 : e.key === 'ArrowLeft' ? i - 1 : e.key === 'Home' ? 0 : e.key === 'End' ? defs.length - 1 : null;
      if (j == null) return; e.preventDefault(); const n = defs[(j + defs.length) % defs.length][0]; pick(n); btns.find((b) => b.dataset.id === n).focus();
    } }, l));
    strip.append(...btns);
    const body = h('div.tbx-mbody');
    function pick(id) {
      cur = id; btns.forEach((b) => { const on = b.dataset.id === id; b.setAttribute('aria-selected', String(on)); b.tabIndex = on ? 0 : -1; });
      body.replaceChildren(panels[id]); if (onchange) onchange(id);
    }
    return { strip, body, add: (id, node) => { panels[id] = h('div.tbx-mpanel', { role: 'tabpanel', 'aria-label': (defs.find((d) => d[0] === id) || [])[1] }, node); if (id === cur) body.replaceChildren(panels[id]); }, pick, get cur() { return cur; } };
  }
  // Simple undo stack of snapshots.
  function undoStack(apply) {
    const st = { back: [], fwd: [], last: null };
    return {
      push(s) { const j = JSON.stringify(s); if (j === st.last) return; if (st.last != null) st.back.push(st.last); st.last = j; st.fwd = []; },
      undo() { if (!st.back.length) { say('tbx.nothing'); return; } st.fwd.push(st.last); st.last = st.back.pop(); apply(JSON.parse(st.last)); say('tbx.undo', {}, 'history'); },
      redo() { if (!st.fwd.length) { say('tbx.nothing'); return; } st.back.push(st.last); st.last = st.fwd.pop(); apply(JSON.parse(st.last)); say('tbx.redo', {}, 'history'); },
    };
  }

  // ---------- Palette commands (every page) ----------
  let dock = null; // set on the toolbox page
  function openTool(id) {
    if (!onPage) { location.href = `toolbox.html#${id}`; return; }
    if (toolById(id)) { dock.open(id, true); window.history.replaceState(null, '', `#${id}`); return; }
    const el = document.getElementById(id); if (el) Site.flash(el);
  }
  for (const x of TOOLS) Site.command({ id: `tbx-${x.id}`, g: 'Tools', t: `Toolbox: ${x.t}`, s: x.s, icon: 'box', keys: `toolbox open ${x.keys}`, run: () => openTool(x.id) });
  for (const x of DESK) Site.command({ id: `tbx-${x.id}`, g: 'Tools', t: `Toolbox: ${x.t} (desktop app)`, s: 'Read what the desktop app does', icon: 'book', keys: 'toolbox desktop windows article', run: () => openTool(x.id) });
  Site.command({ id: 'tbx-reset', g: 'Tools', t: 'Toolbox: reset the layout', s: 'Every tool open in the default arrangement', icon: 'history', keys: 'layout workspace reset dock', run: () => (onPage ? dock.reset() : (location.href = 'toolbox.html#reset-layout')) });
  Site.command({ id: 'tbx-openall', g: 'Tools', t: 'Toolbox: open every tab', s: 'Reopen every closed tool tab', icon: 'plus', keys: 'tabs reopen', run: () => (onPage ? dock.openAll() : (location.href = 'toolbox.html')) });
  Site.command({ id: 'tbx-page', g: 'Tools', t: 'Open the Toolbox page', s: 'Converters, Base64, types, API requests, server setup, notes', icon: 'box', keys: 'toolbox tools page', run: () => { location.href = 'toolbox.html'; } });

  // ---------- Settings ----------
  Site.DEFAULTS.tbxLayout = null;
  Site.DEFAULTS.tbxEdge = 'top';
  for (const k of ['tbxLayout', 'tbxEdge']) if (!(k in Site.S)) Site.S[k] = Site.DEFAULTS[k];
  const EDGES = [['top', 'Top'], ['left', 'Left'], ['right', 'Right'], ['bottom', 'Bottom']];
  Site.setting({ id: 'tbxEdge', cat: 'motion', key: 'tbxEdge', t: 'Toolbox tab strip edge', d: 'Which edge of each Toolbox panel holds its tabs.', explain: 'Top suits narrow panels. Left or right stacks the tabs down the side, which shows more tab names at once on a wide screen; in a narrow panel the side strip shrinks to icons. The arrow keys follow the strip: left and right on a top or bottom strip, up and down on a side strip.', keys: 'tabs dock edge left right top bottom toolbox', fmt: (v) => (EDGES.find((e) => e[0] === v) || EDGES[0])[1],
    control: () => seg(EDGES, Site.S.tbxEdge, (v) => { Site.set('tbxEdge', v); if (dock) dock.render(); }, 'Toolbox tab strip edge') });
  Site.setting({ id: 'tbxLayoutReset', cat: 'motion', key: 'tbxLayout', t: 'Toolbox layout', d: 'Put every Toolbox tool back in its default panel.', explain: 'Your arrangement of panels and tabs is kept in this browser. Reset opens every tool again in the default two panels. It does not touch notes, history or collections.', keys: 'layout workspace reset dock split', fmt: (v) => (v ? 'Your own arrangement' : 'Default arrangement'),
    control: () => h('button.btn.tonal.small', { type: 'button', onclick: () => { if (dock) dock.reset(); else { Site.set('tbxLayout', null); say('tbx.reset'); } } }, 'Reset layout') });
  Site.setting({ id: 'tbxClear', cat: 'data', t: 'Clear Toolbox data', d: 'Delete notes, request history, collections, environments and saved forms.', explain: 'The Toolbox keeps its work in this browser only, under its own storage key. This removes all of it. Press twice to confirm. The layout and site settings stay.', keys: 'clear delete notes history collections privacy toolbox',
    control: () => confirmKey('Clear Toolbox data', 'trash', () => { store.clear(); say('tbx.cleared', {}, 'shield'); if (onPage) setTimeout(() => location.reload(), 900); }) });

  if (!onPage) return;

  // ======================================================================
  // Dock workspace: panels of tabs, split by dragging a tab, saved layout
  // ======================================================================
  const SIDE_YUE = { left: '左邊', right: '右邊', top: '上面', bottom: '下面' };
  const sideWord = (s) => (Site.lang() === 'yue' ? SIDE_YUE[s] : s);
  let gseq = 0;
  const newId = () => `g${Date.now().toString(36)}${(gseq++).toString(36)}`;
  function defaultLayout(offered) {
    return {
      v: 1, closed: [], pinned: [], focus: 'converter',
      offered: Array.from(new Set([...(offered || []), ...TOOLS.map((x) => x.id)])),
      root: { k: 's', d: 'h', sz: [56, 44], kids: [
        { k: 'g', id: 'g1', tabs: ['converter', 'base64', 'types', 'notes'], a: 'converter' },
        { k: 'g', id: 'g2', tabs: ['api', 'server'], a: 'api' },
      ] },
    };
  }

  function makeDock(host, bar) {
    const phone = matchMedia('(max-width: 760px)');
    const panels = {};
    let L = load();
    const groups = (n = L.root, out = []) => { if (n.k === 'g') out.push(n); else n.kids.forEach((k) => groups(k, out)); return out; };
    const groupOf = (tool) => groups().find((g) => g.tabs.includes(tool));
    function parentOf(node, n = L.root, p = null) {
      if (n === node) return p;
      if (n.k === 's') for (const k of n.kids) { const r = parentOf(node, k, n); if (r) return r; }
      return null;
    }
    function load() {
      let l = null;
      try { l = Site.S.tbxLayout ? JSON.parse(JSON.stringify(Site.S.tbxLayout)) : null; } catch { l = null; }
      if (!l || l.v !== 1 || !l.root) return defaultLayout();
      l.closed = (l.closed || []).filter(toolById); l.pinned = (l.pinned || []).filter(toolById); l.offered = l.offered || [];
      return l;
    }
    function sortPinned(g) { g.tabs = [...g.tabs.filter((t) => L.pinned.includes(t)), ...g.tabs.filter((t) => !L.pinned.includes(t))]; }
    function norm(n, seen) {
      if (!n || (n.k !== 'g' && n.k !== 's')) return null;
      if (n.k === 'g') {
        n.id = n.id || newId();
        n.tabs = (n.tabs || []).filter((t) => toolById(t) && !seen.has(t) && !L.closed.includes(t) && seen.add(t));
        sortPinned(n); if (!n.tabs.includes(n.a)) n.a = n.tabs[0] || null;
        return n.tabs.length ? n : null;
      }
      const kids = []; const sz = [];
      (n.kids || []).forEach((k, i) => {
        const r = norm(k, seen); if (!r) return;
        const w = Number(n.sz && n.sz[i]) || 50;
        if (r.k === 's' && r.d === n.d) { const tot = r.sz.reduce((a, b) => a + b, 0); r.kids.forEach((kk, j) => { kids.push(kk); sz.push((w * r.sz[j]) / tot); }); } else { kids.push(r); sz.push(w); }
      });
      if (!kids.length) return null;
      if (kids.length === 1) return kids[0];
      const tot = sz.reduce((a, b) => a + b, 0);
      n.d = n.d === 'v' ? 'v' : 'h'; n.kids = kids; n.sz = sz.map((x) => (x * 100) / tot);
      return n;
    }
    function tidy() {
      const seen = new Set();
      L.root = norm(L.root, seen) || { k: 'g', id: newId(), tabs: [], a: null };
      // A tool this browser has never been offered (new in an update) opens once; a closed tool stays closed.
      for (const x of TOOLS) {
        if (!L.offered.includes(x.id)) { L.offered.push(x.id); L.closed = L.closed.filter((c) => c !== x.id); }
        if (!seen.has(x.id) && !L.closed.includes(x.id)) { const g = groupOf(L.focus) || groups()[0]; g.tabs.push(x.id); if (!g.a) g.a = x.id; seen.add(x.id); }
      }
      if (!groupOf(L.focus)) L.focus = (groups()[0] || {}).a || null;
    }
    const save = () => Site.set('tbxLayout', JSON.parse(JSON.stringify(L)), true);
    function commit() { tidy(); save(); render(); }
    const name = (tool) => T(toolById(tool).t);

    // ----- operations -----
    function activate(tool, focusTab) {
      const g = groupOf(tool); if (!g) return;
      g.a = tool; L.focus = tool; save(); render();
      if (focusTab) focusTabEl(tool);
    }
    function open(tool, reveal) {
      if (!toolById(tool)) return;
      let g = groupOf(tool);
      if (!g) {
        L.closed = L.closed.filter((x) => x !== tool);
        g = groupOf(L.focus) || groups()[0];
        g.tabs.push(tool); say('tbx.open', { name: name(tool) }, 'box');
      }
      g.a = tool; L.focus = tool; commit();
      if (reveal) { const el = $(`#tab-${tool}`); if (el) { host.scrollIntoView({ block: 'start', behavior: document.documentElement.classList.contains('still') ? 'instant' : 'smooth' }); focusTabEl(tool); } }
    }
    function close(tool, quiet) {
      const g = groupOf(tool); if (!g) return;
      const i = g.tabs.indexOf(tool);
      g.tabs.splice(i, 1);
      if (g.a === tool) g.a = g.tabs[Math.min(i, g.tabs.length - 1)] || null;
      L.closed.push(tool); L.pinned = L.pinned.filter((x) => x !== tool);
      if (L.focus === tool) L.focus = g.a;
      if (quiet) return;
      commit(); say('tbx.close', { name: name(tool) }, 'x');
      if (g.a) focusTabEl(g.a);
    }
    function move(tool, gid, idx) {
      const src = groupOf(tool); const dst = groups().find((g) => g.id === gid);
      if (!src || !dst) return;
      const si = src.tabs.indexOf(tool);
      if (src === dst && (idx === si || idx === si + 1)) { activate(tool, true); return; }
      src.tabs.splice(si, 1);
      if (src === dst && si < idx) idx--;
      dst.tabs.splice(Math.max(0, Math.min(idx, dst.tabs.length)), 0, tool);
      if (src.a === tool) src.a = src.tabs[0] || null;
      dst.a = tool; L.focus = tool; commit(); focusTabEl(tool);
      say('tbx.moved', { name: name(tool) }, 'bolt');
    }
    function split(tool, gid, side) {
      const src = groupOf(tool); const dst = groups().find((g) => g.id === gid);
      if (!src || !dst || (src === dst && src.tabs.length < 2)) return;
      src.tabs.splice(src.tabs.indexOf(tool), 1);
      if (src.a === tool) src.a = src.tabs[0] || null;
      const ng = { k: 'g', id: newId(), tabs: [tool], a: tool };
      const d = side === 'left' || side === 'right' ? 'h' : 'v';
      const before = side === 'left' || side === 'top';
      const p = parentOf(dst);
      if (p && p.d === d) {
        const i = p.kids.indexOf(dst); const half = p.sz[i] / 2; p.sz[i] = half;
        const at = before ? i : i + 1; p.kids.splice(at, 0, ng); p.sz.splice(at, 0, half);
      } else {
        const sp = { k: 's', d, sz: [50, 50], kids: before ? [ng, dst] : [dst, ng] };
        if (!p) L.root = sp; else p.kids[p.kids.indexOf(dst)] = sp;
      }
      L.focus = tool; commit(); focusTabEl(tool);
      say('tbx.split', { name: name(tool), side: sideWord(side) }, 'expand');
    }
    function step(tool, dir) {
      const g = groupOf(tool); if (!g) return;
      const i = g.tabs.indexOf(tool); const j = i + dir;
      if (j < 0 || j >= g.tabs.length) return;
      if (L.pinned.includes(tool) !== L.pinned.includes(g.tabs[j])) return; // pinned tabs keep their own region
      [g.tabs[i], g.tabs[j]] = [g.tabs[j], g.tabs[i]]; commit(); focusTabEl(tool);
    }
    function pin(tool) {
      const on = !L.pinned.includes(tool);
      L.pinned = on ? [...L.pinned, tool] : L.pinned.filter((x) => x !== tool);
      commit(); focusTabEl(tool); say(on ? 'tbx.pin' : 'tbx.unpin', { name: name(tool) }, 'lock');
    }
    function closeOthers(tool) {
      const g = groupOf(tool); if (!g) return;
      const out = g.tabs.filter((t) => t !== tool && !L.pinned.includes(t));
      out.forEach((t) => close(t, true)); g.a = tool; commit();
      if (out.length) say('tbx.bulk', { n: out.length }, 'x'); else say('tbx.bulknone');
    }
    function reset() { L = defaultLayout(L.offered); commit(); say('tbx.reset', {}, 'history'); }
    function openAll() {
      const n = L.closed.length; if (!n) return;
      const g = groupOf(L.focus) || groups()[0];
      TOOLS.forEach((x) => { if (L.closed.includes(x.id)) g.tabs.push(x.id); });
      L.closed = []; commit(); say('tbx.openall', { n }, 'plus');
    }
    function focusTabEl(tool) { requestAnimationFrame(() => { const el = $(`#tab-${tool}`); if (el) { el.focus({ preventScroll: true }); el.scrollIntoView({ block: 'nearest', inline: 'nearest' }); } }); }

    // ----- rendering -----
    function panel(tool) {
      if (!panels[tool]) panels[tool] = BUILD[tool]();
      return panels[tool];
    }
    function renderNode(n, edge) {
      if (n.k === 'g') return renderGroup(n, edge);
      const box = h(`div.tbx-split.${n.d}`);
      n.kids.forEach((k, i) => {
        if (i) box.append(sash(n, i - 1, box));
        box.append(h('div.tbx-cell', { style: { flex: `${n.sz[i]} 1 0px` } }, renderNode(k, edge)));
      });
      return box;
    }
    function renderGroup(g, edge) {
      const vertical = edge === 'left' || edge === 'right';
      const strip = h('div.tbx-strip', { role: 'tablist', 'aria-label': 'Tools in this panel', 'aria-orientation': vertical ? 'vertical' : 'horizontal' });
      strip.append(...g.tabs.map((tool) => tabEl(tool, g, vertical)));
      const more = h('button.tbx-more', { type: 'button', hidden: true, 'aria-label': 'More tabs in this panel', 'aria-haspopup': 'true', onclick: (e) => overflow(g, e.currentTarget) }, '⋯');
      const body = h('div.tbx-body', { role: 'tabpanel', id: `tbxpanel-${g.id}`, 'aria-labelledby': g.a ? `tab-${g.a}` : null });
      body.append(g.a ? panel(g.a) : h('div.tbx-empty', h('span.lamp.red.on'), h('b', 'Every tool tab is closed.'), h('span.muted.small', 'Find one in the tab search above, or open them all again.'), key('Open every tab', 'plus', openAll, '.small')));
      return h(`div.tbx-group.edge-${edge}`, { 'data-gid': g.id }, h('div.tbx-stripwrap', strip, more), body);
    }
    function tabEl(tool, g, vertical) {
      const x = toolById(tool); const on = g.a === tool; const pinned = L.pinned.includes(tool);
      const t = h('div.tbx-tab', { role: 'tab', id: `tab-${tool}`, 'aria-selected': String(on), 'aria-controls': `tbxpanel-${g.id}`, tabindex: on ? '0' : '-1', 'data-tool': tool, title: `${x.t}: ${x.s}`, 'aria-keyshortcuts': 'Delete Alt+ArrowLeft Alt+ArrowRight' },
        h(`span.lamp${on ? '.on.amber' : ''}`), ic(x.icon, 16), h('span.tbx-lbl', T(x.t)),
        pinned ? h('span.tbx-pinmark', { 'aria-label': 'Pinned' }, ic('pin', 13)) : h('button.tbx-x', { type: 'button', tabindex: '-1', 'aria-label': `Close ${x.t}`, title: 'Close (Delete)', onclick: (e) => { e.stopPropagation(); close(tool); } }, Site.ic('x', 12), h('span', 'Close')));
      t.addEventListener('click', (e) => { if (t._dragged) { t._dragged = false; return; } if (!e.target.closest('.tbx-x')) activate(tool, true); });
      t.addEventListener('auxclick', (e) => { if (e.button === 1 && !pinned) { e.preventDefault(); close(tool); } });
      t.addEventListener('keydown', (e) => {
        const back = vertical ? 'ArrowUp' : 'ArrowLeft'; const fwd = vertical ? 'ArrowDown' : 'ArrowRight';
        const arrows = { ArrowLeft: 'left', ArrowRight: 'right', ArrowUp: 'top', ArrowDown: 'bottom' };
        if (e.altKey && e.shiftKey && arrows[e.key]) { e.preventDefault(); if (!phone.matches) split(tool, g.id === '__phone' ? groupOf(tool).id : g.id, arrows[e.key]); return; }
        if (e.altKey && (e.key === back || e.key === fwd)) { e.preventDefault(); step(tool, e.key === back ? -1 : 1); return; }
        if (e.key === 'Delete') { e.preventDefault(); if (!pinned) close(tool); return; }
        let j = null; const i = g.tabs.indexOf(tool);
        if (e.key === back) j = i - 1; else if (e.key === fwd) j = i + 1; else if (e.key === 'Home') j = 0; else if (e.key === 'End') j = g.tabs.length - 1;
        if (j == null) return;
        e.preventDefault(); activate(g.tabs[(j + g.tabs.length) % g.tabs.length], true);
      });
      // Drag a tab: onto another strip to move it, onto a panel's edge to split, onto a panel's middle to join it.
      t.addEventListener('pointerdown', (e) => {
        if (e.button !== 0 || e.target.closest('.tbx-x') || phone.matches || e.pointerType === 'touch') return;
        drag = { tool, x: e.clientX, y: e.clientY, started: false, el: t, id: e.pointerId };
        t.setPointerCapture(e.pointerId);
      });
      t.addEventListener('pointermove', (e) => {
        if (!drag || drag.id !== e.pointerId) return;
        if (!drag.started) { if (Math.hypot(e.clientX - drag.x, e.clientY - drag.y) < 6) return; startDrag(); }
        moveDrag(e.clientX, e.clientY);
      });
      t.addEventListener('pointerup', (e) => { if (!drag || drag.id !== e.pointerId) return; const d = drag; endDrag(); if (d.started) { t._dragged = true; drop(d); } });
      t.addEventListener('pointercancel', () => endDrag());
      return t;
    }

    // ----- dragging -----
    let drag = null; let ghost = null; let zone = null; let mark = null;
    function startDrag() {
      drag.started = true; host.classList.add('dragging');
      const x = toolById(drag.tool);
      ghost = document.body.appendChild(h('div.tbx-ghost', { 'aria-hidden': 'true' }, ic(x.icon, 16), T(x.t)));
      zone = document.body.appendChild(h('div.tbx-zone', { 'aria-hidden': 'true' }, h('span')));
      mark = document.body.appendChild(h('div.tbx-mark', { 'aria-hidden': 'true' }));
      document.addEventListener('keydown', escDrag, true);
    }
    function escDrag(e) { if (e.key === 'Escape') { e.preventDefault(); e.stopPropagation(); endDrag(); } }
    function endDrag() {
      host.classList.remove('dragging');
      [ghost, zone, mark].forEach((x) => x && x.remove()); ghost = zone = mark = null;
      document.removeEventListener('keydown', escDrag, true);
      if (drag && drag.el.hasPointerCapture && drag.el.hasPointerCapture(drag.id)) drag.el.releasePointerCapture(drag.id);
      if (drag) drag.target = drag.target || null;
      const d = drag; drag = null; return d;
    }
    const SIDE_LABEL = { left: 'Split left', right: 'Split right', top: 'Split up', bottom: 'Split down', center: 'Move here' };
    function moveDrag(x, y) {
      ghost.style.transform = `translate(${x + 14}px, ${y + 14}px)`;
      const under = document.elementFromPoint(x, y);
      const wrap = under && under.closest('.tbx-stripwrap');
      const grp = under && under.closest('.tbx-group');
      drag.target = null; zone.hidden = true; mark.hidden = true;
      if (!grp || !host.contains(grp)) return;
      const gid = grp.dataset.gid;
      if (wrap) {
        const strip = $('.tbx-strip', wrap); const vertical = strip.getAttribute('aria-orientation') === 'vertical';
        const tabs = $$('.tbx-tab', strip); let idx = tabs.length; let pos = null;
        for (let i = 0; i < tabs.length; i++) { const r = tabs[i].getBoundingClientRect(); const mid = vertical ? r.top + r.height / 2 : r.left + r.width / 2; if ((vertical ? y : x) < mid) { idx = i; pos = vertical ? r.top : r.left; break; } }
        const last = tabs[tabs.length - 1]; const lr = last ? last.getBoundingClientRect() : strip.getBoundingClientRect();
        if (pos == null) pos = vertical ? lr.bottom : lr.right;
        const sr = strip.getBoundingClientRect();
        Object.assign(mark.style, vertical ? { left: `${sr.left}px`, top: `${pos - 2}px`, width: `${sr.width}px`, height: '4px' } : { left: `${pos - 2}px`, top: `${sr.top}px`, width: '4px', height: `${sr.height}px` });
        mark.hidden = false; drag.target = { type: 'move', gid, idx };
        return;
      }
      const body = $('.tbx-body', grp); const r = body.getBoundingClientRect();
      const fx = (x - r.left) / r.width; const fy = (y - r.top) / r.height;
      const side = fx < 0.25 ? 'left' : fx > 0.75 ? 'right' : fy < 0.25 ? 'top' : fy > 0.75 ? 'bottom' : 'center';
      const box = { left: r.left, top: r.top, width: r.width, height: r.height };
      if (side === 'left') box.width /= 2; if (side === 'right') { box.left += r.width / 2; box.width /= 2; }
      if (side === 'top') box.height /= 2; if (side === 'bottom') { box.top += r.height / 2; box.height /= 2; }
      Object.assign(zone.style, { left: `${box.left}px`, top: `${box.top}px`, width: `${box.width}px`, height: `${box.height}px` });
      zone.firstChild.textContent = T(SIDE_LABEL[side]); zone.hidden = false;
      drag.target = side === 'center' ? { type: 'move', gid, idx: Infinity } : { type: 'split', gid, side };
    }
    function drop(d) {
      const tg = d.target; if (!tg) return;
      if (tg.type === 'move') { const g = groups().find((x) => x.id === tg.gid); if (!g) return; move(d.tool, tg.gid, tg.idx === Infinity ? g.tabs.length : tg.idx); }
      else split(d.tool, tg.gid, tg.side);
    }

    // ----- resizing -----
    function sash(n, i, box) {
      const s = h('div.tbx-sash', { role: 'separator', tabindex: '0', 'aria-orientation': n.d === 'h' ? 'vertical' : 'horizontal', 'aria-label': 'Resize panels (arrow keys)', 'aria-valuemin': '8', 'aria-valuemax': '92', 'aria-valuenow': String(Math.round(n.sz[i])) });
      const cells = () => Array.from(box.children).filter((c) => c.classList.contains('tbx-cell'));
      const apply = (a) => {
        const pair = n.sz[i] + n.sz[i + 1]; const na = Math.max(8, Math.min(pair - 8, a));
        n.sz[i] = na; n.sz[i + 1] = pair - na;
        const c = cells(); c[i].style.flex = `${n.sz[i]} 1 0px`; c[i + 1].style.flex = `${n.sz[i + 1]} 1 0px`;
        s.setAttribute('aria-valuenow', String(Math.round(na)));
      };
      let st = null;
      s.addEventListener('pointerdown', (e) => { if (e.button !== 0) return; e.preventDefault(); s.setPointerCapture(e.pointerId); const r = box.getBoundingClientRect(); st = { p: n.d === 'h' ? e.clientX : e.clientY, a: n.sz[i], px: n.d === 'h' ? r.width : r.height }; s.classList.add('on'); });
      s.addEventListener('pointermove', (e) => { if (!st) return; apply(st.a + (((n.d === 'h' ? e.clientX : e.clientY) - st.p) / st.px) * 100); });
      const done = () => { if (!st) return; st = null; s.classList.remove('on'); save(); checkOverflow(); };
      s.addEventListener('pointerup', done); s.addEventListener('pointercancel', done);
      s.addEventListener('keydown', (e) => {
        const d = { ArrowLeft: -4, ArrowUp: -4, ArrowRight: 4, ArrowDown: 4 }[e.key];
        if (d == null) return; e.preventDefault(); apply(n.sz[i] + d); save(); checkOverflow();
      });
      return s;
    }

    // ----- overflow surface for a crowded strip -----
    function checkOverflow() {
      $$('.tbx-stripwrap', host).forEach((w) => {
        const s = $('.tbx-strip', w); const v = s.getAttribute('aria-orientation') === 'vertical';
        $('.tbx-more', w).hidden = v ? s.scrollHeight <= s.clientHeight + 2 : s.scrollWidth <= s.clientWidth + 2;
      });
    }
    function overflow(g, btn) {
      $$('.tbx-pop').forEach((p) => p.remove());
      const r = btn.getBoundingClientRect();
      const pop = h('div.tbx-pop', { role: 'menu', 'aria-label': 'Tabs in this panel' }, ...g.tabs.map((tool) => h('button.tbx-popitem', { type: 'button', role: 'menuitem', onclick: () => { pop.remove(); activate(tool, true); } }, h(`span.lamp${g.a === tool ? '.on.amber' : ''}`), ic(toolById(tool).icon, 16), T(toolById(tool).t))));
      document.body.append(pop);
      const pr = pop.getBoundingClientRect();
      pop.style.left = `${Math.max(8, Math.min(innerWidth - pr.width - 8, r.right - pr.width))}px`;
      pop.style.top = `${Math.max(8, Math.min(innerHeight - pr.height - 8, r.bottom + 6))}px`;
      const away = (e) => { if (!pop.contains(e.target) && e.target !== btn) { pop.remove(); document.removeEventListener('pointerdown', away, true); } };
      setTimeout(() => document.addEventListener('pointerdown', away, true), 0);
      pop.addEventListener('keydown', (e) => {
        const items = $$('.tbx-popitem', pop); const i = items.indexOf(document.activeElement);
        if (e.key === 'Escape') { pop.remove(); btn.focus(); }
        if (e.key === 'ArrowDown' || e.key === 'ArrowUp') { e.preventDefault(); items[(i + (e.key === 'ArrowDown' ? 1 : -1) + items.length) % items.length].focus(); }
      });
      $('.tbx-popitem', pop).focus();
    }
    if (window.ResizeObserver) new ResizeObserver(() => checkOverflow()).observe(host);

    function render() {
      const edge = Site.S.tbxEdge || 'top';
      host.classList.toggle('phone', phone.matches);
      if (phone.matches) {
        const all = groups().flatMap((g) => g.tabs);
        const virt = { k: 'g', id: '__phone', tabs: all, a: all.includes(L.focus) ? L.focus : all[0] || null };
        host.replaceChildren(renderGroup(virt, edge === 'bottom' ? 'bottom' : 'top'));
      } else host.replaceChildren(renderNode(L.root, edge));
      requestAnimationFrame(checkOverflow);
      drawBar();
    }
    phone.addEventListener('change', render);

    // ----- tab search, catalogue and bulk close above the workspace -----
    const chips = h('div.tbx-tabchips', { role: 'list', 'aria-label': 'Every Toolbox tab' });
    const tabSearch = listSearch('Find a tool tab, open or closed', 'Search Toolbox tabs', () => $$('.tbx-tabchip', chips), (el) => el.dataset.search);
    const includePinned = { v: false };
    const preview = h('div.tbx-bulk', { hidden: true, 'aria-live': 'polite' });
    const openAllKey = key('Open every tab', 'plus', () => openAll());
    function bulk(not) {
      const q = tabSearch.api.input.value;
      preview.hidden = true;
      if (!q.trim()) { say('tbx.bulkempty', {}, 'warning'); return; }
      if ($('.searchx', tabSearch.wrap).classList.contains('bad')) { say('tbx.bulkbad', {}, 'warning'); return; }
      const open = groups().flatMap((g) => g.tabs);
      const hit = (t) => tabSearch.api.test(toolById(t).t);
      const pick = open.filter((t) => (not ? !hit(t) : hit(t)));
      const kept = pick.filter((t) => L.pinned.includes(t) && !includePinned.v);
      const go = pick.filter((t) => !kept.includes(t));
      if (!go.length) { say('tbx.bulknone'); return; }
      preview.replaceChildren(
        h('div.small', h('b', `${not ? 'Not containing' : 'Containing'} "${q}": `), `${go.length} of ${open.length} open tabs would close: ${go.map(name).join(', ')}.`, kept.length ? ` Pinned and kept: ${kept.map(name).join(', ')}.` : ''),
        h('div.row', key(`Close ${go.length} ${go.length === 1 ? 'tab' : 'tabs'}`, 'x', () => { go.forEach((t) => close(t, true)); commit(); preview.hidden = true; say('tbx.bulk', { n: go.length }, 'x'); }, '.small'), key('Cancel', null, () => { preview.hidden = true; })));
      preview.hidden = false;
    }
    function drawBar() {
      const st = (id) => (L.closed.includes(id) ? 'Closed' : L.pinned.includes(id) ? 'Pinned' : 'Open');
      const gs = groups();
      chips.replaceChildren(...TOOLS.map((x) => {
        const s = st(x.id); const gi = gs.findIndex((g) => g.tabs.includes(x.id));
        return h('button.tbx-tabchip', { type: 'button', role: 'listitem', 'data-search': `${x.t} ${x.s}`, 'data-tool': x.id, title: x.s, onclick: () => open(x.id, true) },
          h(`span.lamp${s === 'Closed' ? '' : s === 'Pinned' ? '.on.cyan' : '.on'}`), ic(x.icon, 16), h('span.tbx-lbl', T(x.t)),
          h(`span.tag${s === 'Closed' ? '.err' : s === 'Pinned' ? '.cyan' : '.ok'}`, T(s)), gi >= 0 && !phone.matches && gs.length > 1 ? h('small.mono.muted', `P${gi + 1}`) : null);
      }));
      openAllKey.disabled = !L.closed.length;
      tabSearch.api.refresh();
    }
    bar.append(
      h('div.tbx-barrow', h('div.tbx-bartitle', h('span.eyebrow', 'Tabs and catalogue'), h('span.small.muted', 'Every tool is listed here, open or closed. Press one to open it.')), h('span.grow'), openAllKey, key('Reset layout', 'history', () => reset())),
      tabSearch.wrap, chips,
      h('div.tbx-barrow', key('Close tabs containing text', 'x', () => bulk(false)), key('Close tabs not containing text', 'x', () => bulk(true)), Site.lever('Include pinned tabs', false, (v) => { includePinned.v = v; })),
      preview);

    // ----- right-click and long-press menu on tabs and panels -----
    Site.menu((el) => {
      const tab = el.closest && el.closest('.tbx-tab');
      const tool = tab ? tab.dataset.tool : (el.closest && el.closest('.tbx-tool') || {}).dataset?.tool;
      if (!tool || !host.contains(el)) return [];
      const g = groupOf(tool); if (!g) return [];
      const pinned = L.pinned.includes(tool); const can = !phone.matches && g.tabs.length > 1;
      const out = [];
      const own = panels[tool] && panels[tool]._menu ? panels[tool]._menu(el) : [];
      out.push(...own.map((x) => Object.assign({ group: 'tool' }, x)));
      out.push({ group: 'tab', t: `Close ${name(tool)}`, icon: 'x', shortcut: ['Delete'], run: () => (pinned ? say('tbx.bulknone') : close(tool)) },
        { group: 'tab', t: 'Close other tabs in this panel', icon: 'x', run: () => closeOthers(tool) },
        { group: 'tab', t: pinned ? 'Unpin this tab' : 'Pin this tab', icon: 'lock', run: () => pin(tool) },
        { group: 'tab', t: 'Move tab left', icon: 'bolt', shortcut: ['Alt', '←'], run: () => step(tool, -1) },
        { group: 'tab', t: 'Move tab right', icon: 'bolt', shortcut: ['Alt', '→'], run: () => step(tool, 1) });
      if (can) out.push(
        { group: 'tab', t: 'Split to the right', icon: 'expand', shortcut: ['Alt', 'Shift', '→'], run: () => split(tool, g.id, 'right') },
        { group: 'tab', t: 'Split to the left', icon: 'expand', shortcut: ['Alt', 'Shift', '←'], run: () => split(tool, g.id, 'left') },
        { group: 'tab', t: 'Split down', icon: 'expand', shortcut: ['Alt', 'Shift', '↓'], run: () => split(tool, g.id, 'bottom') },
        { group: 'tab', t: 'Split up', icon: 'expand', shortcut: ['Alt', 'Shift', '↑'], run: () => split(tool, g.id, 'top') });
      out.push({ group: 'tab', t: 'Open every tab', icon: 'plus', run: openAll }, { group: 'tab', t: 'Reset layout', icon: 'history', run: reset });
      return out;
    });

    tidy(); render();
    return { open, openAll, reset, render, close, get layout() { return L; } };
  }

  // ======================================================================
  // Data formats written here: YAML (common subset), CSV, text encodings
  // ======================================================================
  const YAML = (() => {
    const fail = (msg, n) => { const e = new Error(n != null ? `${msg} (line ${n + 1})` : msg); e.line = n; throw e; };
    function endQuote(s, i) {
      const q = s[i];
      for (let j = i + 1; j < s.length; j++) {
        if (q === '"' && s[j] === '\\') { j++; continue; }
        if (s[j] === q) { if (q === "'" && s[j + 1] === "'") { j++; continue; } return j; }
      }
      return -1;
    }
    function stripComment(s) {
      for (let i = 0; i < s.length; i++) {
        const c = s[i];
        if ((c === '"' || c === "'") && (i === 0 || /[\s[{,:]/.test(s[i - 1]))) { const e = endQuote(s, i); if (e < 0) return s; i = e; continue; }
        if (c === '#' && (i === 0 || /\s/.test(s[i - 1]))) return s.slice(0, i).replace(/\s+$/, '');
      }
      return s.replace(/\s+$/, '');
    }
    function unquote(s, n) {
      if (s[0] === "'") return s.slice(1, -1).replace(/''/g, "'");
      try { return JSON.parse(s.replace(/\\x([0-9a-fA-F]{2})/g, '\\u00$1').replace(/\\([0abtnvfre /])/g, (m, c) => ({ 0: '\\u0000', a: '\\u0007', b: '\\b', t: '\\t', n: '\\n', v: '\\u000b', f: '\\f', r: '\\r', e: '\\u001b', ' ': ' ', '/': '/' }[c]))); } catch { return fail('A quoted text is not closed or has a bad escape', n); }
    }
    function plain(s, n) {
      if (/^[&*!]/.test(s)) fail('Anchors, aliases and tags are not supported by this browser converter', n);
      if (/^(null|Null|NULL|~)$/.test(s)) return null;
      if (/^(true|True|TRUE)$/.test(s)) return true;
      if (/^(false|False|FALSE)$/.test(s)) return false;
      if (/^[-+]?(0|[1-9]\d*)$/.test(s)) { const v = Number(s); return Number.isSafeInteger(v) ? v : s; }
      if (/^0x[0-9a-fA-F]+$/.test(s)) return parseInt(s, 16);
      if (/^0o[0-7]+$/.test(s)) return parseInt(s.slice(2), 8);
      if (/^[-+]?(\.\d+|\d+\.\d*|\d+)([eE][-+]?\d+)?$/.test(s) && !/^[-+]?0\d/.test(s)) return Number(s);
      return s;
    }
    function scalar(s, n) { return s[0] === '"' || s[0] === "'" ? (endQuote(s, 0) === s.length - 1 ? unquote(s, n) : fail('Text after a closing quote', n)) : plain(s, n); }
    function flow(src, n) {
      let i = 0;
      const ws = () => { while (i < src.length && /\s/.test(src[i])) i++; };
      function val(stop) {
        ws();
        if (src[i] === '[') { i++; const out = []; ws(); if (src[i] === ']') { i++; return out; } for (;;) { out.push(val(',]')); ws(); if (src[i] === ',') { i++; ws(); if (src[i] === ']') { i++; return out; } continue; } if (src[i] === ']') { i++; return out; } fail('A [ list ] is not closed', n); } }
        if (src[i] === '{') { i++; const out = {}; ws(); if (src[i] === '}') { i++; return out; } for (;;) { const k = val(':,}'); ws(); let v = null; if (src[i] === ':') { i++; v = val(',}'); ws(); } out[String(k)] = v; if (src[i] === ',') { i++; ws(); if (src[i] === '}') { i++; return out; } continue; } if (src[i] === '}') { i++; return out; } fail('A { map } is not closed', n); } }
        if (src[i] === '"' || src[i] === "'") { const e = endQuote(src, i); if (e < 0) fail('A quoted text is not closed', n); const s = src.slice(i, e + 1); i = e + 1; return unquote(s, n); }
        const st = i; while (i < src.length && !stop.includes(src[i]) && !(src[i] === ':' && /[\s,\]}]/.test(src[i + 1] || ' '))) i++;
        return plain(src.slice(st, i).trim(), n);
      }
      const v = val(''); ws(); if (i < src.length) fail('Unexpected text after a flow value', n); return v;
    }
    function keyOf(s) {
      if (s[0] === '"' || s[0] === "'") { const e = endQuote(s, 0); if (e < 0) return null; const m = s.slice(e + 1).match(/^\s*:(\s+|$)/); if (!m) return null; return { k: unquote(s.slice(0, e + 1)), r: s.slice(e + 1 + m[0].length).trim() }; }
      if (s[0] === '[' || s[0] === '{') return null;
      const m = s.match(/^(.*?)\s*:(\s+|$)/); if (!m || !m[1]) return null;
      return { k: m[1], r: s.slice(m[0].length).trim() };
    }
    function parse(src) {
      const raw = String(src).replace(/^\uFEFF/, '').replace(/\r\n?/g, '\n').split('\n');
      const lines = []; let started = false;
      for (let n = 0; n < raw.length; n++) {
        const r = raw[n];
        if (/^%/.test(r) && !started) continue;
        if (/^---(\s|$)/.test(r)) { if (started) break; started = true; const rest = stripComment(r.slice(3)).trim(); if (rest) lines.push({ ind: 0, s: rest, n, raw: r }); continue; }
        if (/^\.\.\.\s*$/.test(r)) break;
        const lead = r.match(/^[ \t]*/)[0];
        const t = stripComment(r);
        if (!t.trim()) { lines.push({ blank: true, n, raw: r }); continue; }
        if (lead.includes('\t')) fail('Tabs cannot be used to indent YAML', n);
        started = true;
        lines.push({ ind: lead.length, s: t.trim(), n, raw: r });
      }
      let i = 0;
      const peek = () => { while (i < lines.length && lines[i].blank) i++; return lines[i]; };
      const isSeq = (s) => s === '-' || s.startsWith('- ');
      function node(ind) {
        const l = peek(); if (!l || l.ind < ind) return null;
        if (isSeq(l.s)) return seq(l.ind);
        if (keyOf(l.s)) return map(l.ind);
        i++; return value(l.s, l.ind - 1, l);
      }
      function value(r, ind, l) {
        const m = r.match(/^([|>])([-+]?)(\d?)([-+]?)$/);
        if (m) return block(m[1], m[2] || m[4], ind);
        if (r[0] === '[' || r[0] === '{') {
          let src = r; let depth = 0;
          const bal = (s) => { let d = 0; let q = null; for (const c of s) { if (q) { if (c === q) q = null; continue; } if (c === '"' || c === "'") q = c; else if (c === '[' || c === '{') d++; else if (c === ']' || c === '}') d--; } return d; };
          depth = bal(src);
          while (depth > 0) { const nx = lines[i]; if (!nx) fail('A flow value is not closed', l.n); i++; if (nx.blank) continue; src += ` ${nx.s}`; depth = bal(src); }
          return flow(src, l.n);
        }
        return scalar(r, l.n);
      }
      function block(style, chomp, ind) {
        const body = []; let bi = null;
        while (i < lines.length) {
          const ln = lines[i]; const r = ln.raw;
          if (/^\s*$/.test(r)) { body.push(''); i++; continue; }
          const li = r.match(/^ */)[0].length;
          if (li <= ind) break;
          if (bi == null) bi = li;
          if (li < bi) break;
          body.push(r.slice(bi)); i++;
        }
        while (body.length && body[body.length - 1] === '' && i < lines.length && false) body.pop();
        let trail = 0; while (body.length && body[body.length - 1] === '') { body.pop(); trail++; }
        let text;
        if (style === '|') text = body.join('\n');
        else { text = ''; body.forEach((ln, k) => { if (k === 0) text = ln; else if (ln === '') text += '\n'; else text += (body[k - 1] === '' || /^\s/.test(ln) ? '' : ' ') + ln; }); }
        if (chomp === '-') return text;
        if (chomp === '+') return `${text}\n${'\n'.repeat(trail)}`;
        return body.length ? `${text}\n` : '';
      }
      function seq(ind) {
        const out = [];
        for (let l = peek(); l && l.ind === ind && isSeq(l.s); l = peek()) {
          const rest = l.s === '-' ? '' : l.s.slice(2).replace(/^\s+/, '');
          if (!rest) { i++; const nx = peek(); out.push(nx && nx.ind > ind ? node(nx.ind) : null); continue; }
          if (isSeq(rest) || keyOf(rest)) { l.ind = ind + (l.s.length - rest.length); l.s = rest; out.push(isSeq(rest) ? seq(l.ind) : map(l.ind)); continue; }
          i++; out.push(value(rest, ind, l));
        }
        const l = peek(); if (l && l.ind > ind) fail('This line is indented more than the list above it', l.n);
        return out;
      }
      function map(ind) {
        const out = {};
        for (let l = peek(); l && l.ind === ind && !isSeq(l.s); l = peek()) {
          const kv = keyOf(l.s); if (!kv) fail('Expected "key: value"', l.n);
          i++;
          if (kv.k === '<<') fail('Merge keys (<<) are not supported by this browser converter', l.n);
          if (!kv.r) { const nx = peek(); out[kv.k] = nx && nx.ind > ind ? node(nx.ind) : nx && nx.ind === ind && isSeq(nx.s) ? seq(ind) : null; }
          else out[kv.k] = value(kv.r, ind, l);
        }
        const l = peek(); if (l && l.ind > ind) fail('This line is indented more than the key above it', l.n);
        return out;
      }
      const first = peek(); if (!first) return null;
      const v = node(first.ind);
      const left = peek(); if (left) fail('Unexpected text after the end of the document', left.n);
      return v;
    }
    const RESERVED = /^(null|Null|NULL|~|true|True|TRUE|false|False|FALSE|yes|Yes|YES|no|No|NO|on|On|ON|off|Off|OFF|y|Y|n|N)$/;
    function needsQuote(s) {
      return s === '' || /^\s|\s$/.test(s) || /^[-?:,[\]{}#&*!|>'"%@`]/.test(s) || /: |:$| #|\t/.test(s) || RESERVED.test(s)
        || /^[-+]?(\.\d+|\d[\d_]*\.?\d*)([eE][-+]?\d+)?$/.test(s) || /^0[xo]/i.test(s) || /^\.(inf|nan)$/i.test(s) || /[\u0000-\u001f\u007f\u2028\u2029]/.test(s.replace(/\n/g, '')) || /^(---|\.\.\.)/.test(s);
    }
    const isObj = (v) => v && typeof v === 'object' && !Array.isArray(v);
    function inline(v, ind) {
      if (v === null || v === undefined) return 'null';
      if (typeof v === 'boolean') return String(v);
      if (typeof v === 'number') return Number.isFinite(v) ? String(v) : Number.isNaN(v) ? '.nan' : v > 0 ? '.inf' : '-.inf';
      if (Array.isArray(v)) return '[]';
      if (isObj(v)) return '{}';
      const s = String(v);
      if (s.includes('\n') && !/^\s/.test(s) && !/[\u0000-\u0008\u000b-\u001f\u007f]/.test(s) && !/[ \t]\n/.test(s) && !/\n\n+$/.test(s)) {
        const pad = ' '.repeat(ind);
        const body = s.endsWith('\n') ? s.slice(0, -1) : s;
        return `${s.endsWith('\n') ? '|' : '|-'}\n${body.split('\n').map((l) => (l ? pad + l : '')).join('\n')}`;
      }
      return needsQuote(s) ? JSON.stringify(s) : s;
    }
    function lines(v, ind) {
      const pad = ' '.repeat(ind); const out = [];
      const nested = (x) => (isObj(x) && Object.keys(x).length) || (Array.isArray(x) && x.length);
      if (Array.isArray(v)) {
        for (const x of v) {
          if (nested(x)) { const sub = lines(x, ind + 2); out.push(`${pad}- ${sub[0].slice(ind + 2)}`, ...sub.slice(1)); }
          else out.push(`${pad}- ${inline(x, ind + 2)}`);
        }
      } else if (isObj(v)) {
        for (const [k, x] of Object.entries(v)) {
          const ks = needsQuote(k) || k.includes('\n') ? JSON.stringify(k) : k;
          if (nested(x)) out.push(`${pad}${ks}:`, ...lines(x, ind + 2));
          else out.push(`${pad}${ks}: ${inline(x, ind + 2)}`);
        }
      } else out.push(pad + inline(v, ind));
      return out;
    }
    const stringify = (v) => `${lines(v, 0).join('\n')}\n`;
    return { parse, stringify };
  })();

  // Deep equality for round-trip checks.
  function same(a, b) {
    if (a === b) return true;
    if (typeof a === 'number' && typeof b === 'number') return Number.isNaN(a) && Number.isNaN(b);
    if (!a || !b || typeof a !== 'object' || typeof b !== 'object' || Array.isArray(a) !== Array.isArray(b)) return false;
    const ka = Object.keys(a); const kb = Object.keys(b);
    return ka.length === kb.length && ka.every((k) => Object.prototype.hasOwnProperty.call(b, k) && same(a[k], b[k]));
  }
  // JSON that also accepts comments and trailing commas.
  function looseJSON(text) {
    try { return JSON.parse(text); } catch (first) {
      let out = ''; let q = false;
      for (let i = 0; i < text.length; i++) {
        const c = text[i];
        if (q) { out += c; if (c === '\\') { out += text[++i] || ''; } else if (c === '"') q = false; continue; }
        if (c === '"') { q = true; out += c; continue; }
        if (c === '/' && text[i + 1] === '/') { while (i < text.length && text[i] !== '\n') i++; out += '\n'; continue; }
        if (c === '/' && text[i + 1] === '*') { const e = text.indexOf('*/', i + 2); i = e < 0 ? text.length : e + 1; continue; }
        out += c;
      }
      out = out.replace(/,(\s*[}\]])/g, '$1');
      try { return JSON.parse(out); } catch { throw jsonWhere(first, text); }
    }
  }
  function jsonWhere(err, text) {
    const m = String(err.message).match(/position (\d+)/) || String(err.message).match(/column (\d+)/);
    const lm = String(err.message).match(/line (\d+) column (\d+)/);
    if (lm) return new Error(`${err.message.split(' in JSON')[0].split(':')[0]} at line ${lm[1]}, column ${lm[2]}`);
    if (m) { const p = Number(m[1]); const before = text.slice(0, p).split('\n'); return new Error(`Unexpected text at line ${before.length}, column ${before[before.length - 1].length + 1}`); }
    return new Error(String(err.message).replace(/^JSON\.parse: /, ''));
  }

  const CSV = {
    delim(text) {
      const first = text.split(/\r?\n/).find((l) => l.trim()) || '';
      let best = ','; let n = -1;
      for (const d of [',', ';', '\t', '|']) { let c = 0; let q = false; for (const ch of first) { if (ch === '"') q = !q; else if (!q && ch === d) c++; } if (c > n) { n = c; best = d; } }
      return best;
    },
    parse(text, d) {
      const rows = []; let row = []; let f = ''; let q = false; let i = 0;
      text = text.replace(/^\uFEFF/, '');
      for (; i < text.length; i++) {
        const c = text[i];
        if (q) { if (c === '"') { if (text[i + 1] === '"') { f += '"'; i++; } else q = false; } else f += c; continue; }
        if (c === '"' && f === '') { q = true; continue; }
        if (c === d) { row.push(f); f = ''; continue; }
        if (c === '\n' || c === '\r') { if (c === '\r' && text[i + 1] === '\n') i++; row.push(f); rows.push(row); row = []; f = ''; continue; }
        f += c;
      }
      if (q) throw new Error('A quoted field is not closed');
      if (f !== '' || row.length) { row.push(f); rows.push(row); }
      return rows.filter((r) => !(r.length === 1 && r[0] === ''));
    },
    cell(v, d) { const s = v == null ? '' : typeof v === 'object' ? JSON.stringify(v) : String(v); return /["\r\n]|^\s|\s$/.test(s) || s.includes(d) ? `"${s.replace(/"/g, '""')}"` : s; },
    stringify(rows, d = ',') { return `${rows.map((r) => r.map((v) => CSV.cell(v, d)).join(d)).join('\r\n')}\r\n`; },
  };

  const ENC = [['utf-8', 'UTF-8'], ['utf-16le', 'UTF-16 LE'], ['utf-16be', 'UTF-16 BE'], ['latin1', 'Latin-1 (ISO 8859-1)']];
  function encodeText(s, enc, bom) {
    if (enc === 'utf-8') { const b = new TextEncoder().encode(s); if (!bom) return { bytes: b, lost: 0 }; const o = new Uint8Array(b.length + 3); o.set([0xef, 0xbb, 0xbf]); o.set(b, 3); return { bytes: o, lost: 0 }; }
    if (enc === 'latin1') { const o = new Uint8Array(s.length); let lost = 0; for (let i = 0; i < s.length; i++) { const c = s.charCodeAt(i); if (c > 255) { o[i] = 63; lost++; } else o[i] = c; } return { bytes: o, lost }; }
    const le = enc === 'utf-16le'; const off = bom ? 2 : 0; const o = new Uint8Array(s.length * 2 + off);
    if (bom) o.set(le ? [0xff, 0xfe] : [0xfe, 0xff]);
    for (let i = 0; i < s.length; i++) { const c = s.charCodeAt(i); o[off + i * 2 + (le ? 0 : 1)] = c & 255; o[off + i * 2 + (le ? 1 : 0)] = c >> 8; }
    return { bytes: o, lost: 0 };
  }
  function decodeText(bytes, enc, strict) {
    if (enc === 'auto') enc = bytes[0] === 0xff && bytes[1] === 0xfe ? 'utf-16le' : bytes[0] === 0xfe && bytes[1] === 0xff ? 'utf-16be' : 'utf-8';
    if (enc === 'latin1') { let s = ''; for (let i = 0; i < bytes.length; i += 0x8000) s += String.fromCharCode.apply(null, bytes.subarray(i, i + 0x8000)); return s; }
    return new TextDecoder(enc, { fatal: !!strict }).decode(bytes);
  }

  // Bounded byte inspection: only the first 4 KB decide the type.
  async function sniff(file) {
    const head = new Uint8Array(await file.slice(0, 4096).arrayBuffer());
    const at = (sig, o = 0) => sig.every((b, i) => head[o + i] === b);
    const asc = (s, o = 0) => [...s].every((c, i) => head[o + i] === c.charCodeAt(0));
    const ext = (file.name.match(/\.([a-z0-9]+)$/i) || [])[1]?.toLowerCase() || '';
    if (at([0x89, 0x50, 0x4e, 0x47])) return 'png';
    if (at([0xff, 0xd8, 0xff])) return 'jpeg';
    if (asc('RIFF') && asc('WEBP', 8)) return 'webp';
    if (asc('GIF8')) return 'gif';
    if (asc('BM') && ext === 'bmp') return 'bmp';
    if (asc('%PDF')) return 'pdf';
    if (at([0x50, 0x4b, 0x03, 0x04])) return /^(docx|xlsx|pptx|odt|ods)$/.test(ext) ? 'office' : 'zip';
    if (at([0x1f, 0x8b]) || asc('7z') || asc('Rar!')) return 'zip';
    if (asc('ID3') || asc('fLaC') || asc('OggS') || (asc('RIFF') && asc('WAVE', 8))) return 'audio';
    if (asc('ftyp', 4) || at([0x1a, 0x45, 0xdf, 0xa3])) return 'video';
    // Text: no NUL bytes in UTF-8, or a UTF-16 byte order mark.
    const u16 = (head[0] === 0xff && head[1] === 0xfe) || (head[0] === 0xfe && head[1] === 0xff);
    if (!u16 && head.includes(0)) return 'binary';
    let txt = '';
    try { txt = decodeText(head, 'auto', false).replace(/^\uFEFF/, ''); } catch { return 'binary'; }
    const t = txt.trimStart();
    if (ext === 'json' || ((t[0] === '{' || t[0] === '[') && ext !== 'yaml' && ext !== 'yml')) return 'json';
    if (ext === 'yaml' || ext === 'yml') return 'yaml';
    if (ext === 'csv' || ext === 'tsv') return 'csv';
    if (/^(---|[A-Za-z_][\w.-]*:(\s|$))/m.test(t) && /^\s*[A-Za-z_][\w.-]*:/.test(t)) return 'yaml';
    return 'text';
  }
  const KIND = { json: 'JSON', yaml: 'YAML', csv: 'CSV', text: 'Text', png: 'PNG image', jpeg: 'JPEG image', webp: 'WebP image', gif: 'GIF image', bmp: 'BMP image', pdf: 'PDF', zip: 'Archive', office: 'Office document', audio: 'Audio', video: 'Video', binary: 'Binary file' };
  const baseName = (n) => n.replace(/\.[^.]+$/, '') || n;

  // ======================================================================
  // Tool 1: file converter
  // ======================================================================
  const LIMIT = 200 * 1048576;
  async function readText(file, enc) { return decodeText(new Uint8Array(await file.arrayBuffer()), enc || 'auto', false).replace(/^\uFEFF/, ''); }
  function jsonToRows(v) {
    if (!Array.isArray(v)) v = [v];
    if (v.every(Array.isArray)) return { rows: v, nested: v.some((r) => r.some((c) => c && typeof c === 'object')) };
    if (!v.every((r) => r && typeof r === 'object')) throw new Error('JSON must be a list of objects (or of lists) to become a table');
    const keys = []; for (const r of v) for (const k of Object.keys(r)) if (!keys.includes(k)) keys.push(k);
    return { rows: [keys, ...v.map((r) => keys.map((k) => (k in r ? r[k] : '')))], nested: v.some((r) => Object.values(r).some((c) => c && typeof c === 'object')) };
  }
  function rowsToJson(rows, typed) {
    if (!rows.length) return [];
    const head = rows[0].map((k, i) => (k.trim() ? k.trim() : `column ${i + 1}`));
    head.forEach((k, i) => { const dup = head.indexOf(k); if (dup !== i) head[i] = `${k} ${i + 1}`; });
    const val = (s) => { if (!typed) return s; if (s === 'true' || s === 'false') return s === 'true'; if (s === '') return s; if (/^-?(0|[1-9]\d*)(\.\d+)?([eE][-+]?\d+)?$/.test(s)) return Number(s); return s; };
    return rows.slice(1).map((r) => Object.fromEntries(head.map((k, i) => [k, val(r[i] == null ? '' : r[i])])));
  }
  async function imageTo(file, type, q) {
    let bmp;
    try { bmp = await createImageBitmap(file); } catch { throw new Error('The browser could not open this image'); }
    const c = document.createElement('canvas'); c.width = bmp.width; c.height = bmp.height;
    const x = c.getContext('2d');
    if (type === 'image/jpeg') { x.fillStyle = '#ffffff'; x.fillRect(0, 0, c.width, c.height); }
    x.drawImage(bmp, 0, 0); if (bmp.close) bmp.close();
    const blob = await new Promise((res) => c.toBlob(res, type, q));
    if (!blob || blob.type !== type) throw new Error(`This browser cannot write ${type.split('/')[1].toUpperCase()} images`);
    const back = await createImageBitmap(blob);
    const ok = back.width === c.width && back.height === c.height; if (back.close) back.close();
    if (!ok) throw new Error('The new image did not reopen at the same size');
    return { blob, note: `${c.width} × ${c.height} pixels, reopened and checked` };
  }
  const ADAPTERS = [
    { id: 'json-yaml', cat: 'Structured data', t: 'JSON to YAML', from: ['json'], ext: 'yaml', mime: 'application/yaml',
      run: async (f, o) => { const v = looseJSON(await readText(f, o.from)); const out = YAML.stringify(v); if (!same(YAML.parse(out), v)) throw new Error('The YAML did not read back the same'); return { blob: new Blob([out], { type: 'application/yaml' }), text: out, note: 'YAML read back and matched the JSON' }; } },
    { id: 'yaml-json', cat: 'Structured data', t: 'YAML to JSON', from: ['yaml'], ext: 'json', mime: 'application/json',
      run: async (f, o) => { const v = YAML.parse(await readText(f, o.from)); const out = `${JSON.stringify(v, null, 2)}\n`; if (!same(JSON.parse(out), v)) throw new Error('The JSON did not read back the same'); return { blob: new Blob([out], { type: 'application/json' }), text: out, note: 'JSON read back and matched the YAML' }; } },
    { id: 'csv-json', cat: 'Spreadsheets and tables', t: 'CSV to JSON', from: ['csv'], ext: 'json', mime: 'application/json',
      run: async (f, o) => { const txt = await readText(f, o.from); const rows = CSV.parse(txt, CSV.delim(txt)); const v = rowsToJson(rows, o.typed); const out = `${JSON.stringify(v, null, 2)}\n`; if (JSON.parse(out).length !== Math.max(0, rows.length - 1)) throw new Error('Row count changed'); return { blob: new Blob([out], { type: 'application/json' }), text: out, note: `${v.length} rows, ${rows[0] ? rows[0].length : 0} columns` }; } },
    { id: 'json-csv', cat: 'Spreadsheets and tables', t: 'JSON to CSV', from: ['json'], ext: 'csv', mime: 'text/csv',
      run: async (f, o) => { const { rows, nested } = jsonToRows(looseJSON(await readText(f, o.from))); const out = CSV.stringify(rows); if (CSV.parse(out, ',').length !== rows.length) throw new Error('Row count changed'); return { blob: new Blob([out], { type: 'text/csv' }), text: out, note: `${rows.length - 1} rows${nested ? '. Nested values were written as JSON text in their cells' : ''}` }; } },
    { id: 'yaml-csv', cat: 'Spreadsheets and tables', t: 'YAML to CSV', from: ['yaml'], ext: 'csv', mime: 'text/csv',
      run: async (f, o) => { const { rows, nested } = jsonToRows(YAML.parse(await readText(f, o.from))); const out = CSV.stringify(rows); return { blob: new Blob([out], { type: 'text/csv' }), text: out, note: `${rows.length - 1} rows${nested ? '. Nested values were written as JSON text in their cells' : ''}` }; } },
    { id: 'img-png', cat: 'Images', t: 'Image to PNG', from: ['jpeg', 'webp', 'gif', 'bmp'], ext: 'png', mime: 'image/png', note: 'Lossless. A GIF keeps only its first frame.',
      run: (f) => imageTo(f, 'image/png') },
    { id: 'img-jpeg', cat: 'Images', t: 'Image to JPEG', from: ['png', 'webp', 'gif', 'bmp'], ext: 'jpg', mime: 'image/jpeg', lossy: 'JPEG loses some detail, and transparent parts become white.',
      run: (f, o) => imageTo(f, 'image/jpeg', o.q) },
    { id: 'img-webp', cat: 'Images', t: 'Image to WebP', from: ['png', 'jpeg', 'gif', 'bmp'], ext: 'webp', mime: 'image/webp', lossy: 'WebP below quality 100 loses some detail.',
      run: (f, o) => imageTo(f, 'image/webp', o.q) },
    { id: 'text-enc', cat: 'Code and text', t: 'Change text encoding', from: ['text', 'json', 'yaml', 'csv'], ext: null, mime: 'text/plain', lossy: 'Latin-1 cannot hold every character: the ones it cannot hold become a question mark, and the result says how many.',
      run: async (f, o) => { const txt = decodeText(new Uint8Array(await f.arrayBuffer()), o.from, true).replace(/^\uFEFF/, ''); const { bytes, lost } = encodeText(txt, o.to, o.bom); const back = decodeText(bytes, o.to, false).replace(/^\uFEFF/, ''); if (!lost && back !== txt) throw new Error('The text did not read back the same'); return { blob: new Blob([bytes], { type: 'text/plain' }), note: `${ENC.find((e) => e[0] === o.to)[1]}${o.bom ? ' with a byte order mark' : ''}${lost ? `. ${lost} characters became ?` : '. Read back and matched'}` }; } },
  ];
  const MISSING = [
    ['Documents and PDF', 'PDF split, merge, rotate, extract and metadata', 'Needs a PDF engine. The website only carries converters it can run safely in your browser.'],
    ['Documents and PDF', 'Word, OpenDocument and other office files', 'Needs an office document engine, which the website does not carry.'],
    ['Audio', 'MP3, WAV, FLAC, Ogg and other audio', 'Needs an audio encoder, which the website does not carry.'],
    ['Video', 'MP4, WebM, MKV and other video', 'Needs a video encoder, which the website does not carry.'],
    ['Archives', 'ZIP, 7z, TAR and other archives', 'Needs an archive engine, which the website does not carry.'],
    ['Spreadsheets and tables', 'Excel workbooks (XLSX)', 'Needs a spreadsheet engine, which the website does not carry. CSV works here.'],
  ];

  function buildConverter() {
    const opts = { q: 0.9, typed: false, from: 'auto', to: 'utf-8', bom: false };
    const queue = []; let cancel = false; let busy = false;
    const picker = h('input', { type: 'file', multiple: true, hidden: true, onchange: (e) => { add([...e.target.files]); e.target.value = ''; } });
    const zone = h('button.tbx-dropzone', { type: 'button', onclick: () => picker.click() }, ic('down', 28), h('b', 'Drop files here or press to pick'), h('span.small.muted', 'JSON, YAML, CSV, PNG, JPEG, WebP, GIF and text files. Files stay on this device.'));
    ['dragenter', 'dragover'].forEach((ev) => zone.addEventListener(ev, (e) => { e.preventDefault(); zone.classList.add('over'); }));
    ['dragleave', 'drop'].forEach((ev) => zone.addEventListener(ev, () => zone.classList.remove('over')));
    zone.addEventListener('drop', (e) => { e.preventDefault(); add([...(e.dataTransfer.files || [])]); });
    const list = h('div.tbx-queue', { 'aria-live': 'polite' });
    const listSb = listSearch('Filter the file list', 'Filter the file list', () => $$('.tbx-qrow', list));
    const qual = h('input.fader', { type: 'range', min: '0.4', max: '1', step: '0.01', value: '0.9', 'aria-label': 'Image quality', oninput: (e) => { opts.q = Number(e.target.value); qv.textContent = `${Math.round(opts.q * 100)}`; } });
    const qv = h('span.seg.small.amber', '90');
    const fromSel = select([['auto', 'Detect (UTF-8 or UTF-16 mark)'], ...ENC], 'auto', { 'aria-label': 'Read text as', onchange: (e) => { opts.from = e.target.value; } });
    const toSel = select(ENC, 'utf-8', { 'aria-label': 'Write text as', onchange: (e) => { opts.to = e.target.value; } });
    const targetsFor = (kind) => ADAPTERS.filter((a) => a.from.includes(kind));
    async function add(files) {
      for (const f of files) {
        const kind = f.size > LIMIT ? 'big' : await sniff(f);
        const ts = kind === 'big' ? [] : targetsFor(kind);
        const sel = select(ts.length ? ts.map((a) => [a.id, a.t]) : [['', 'No converter in the website for this type']], ts.length ? ts[0].id : '', { 'aria-label': `Convert ${f.name} to` });
        sel.disabled = !ts.length;
        const lamp = h('span.lamp'); const status = h('span.small.muted', kind === 'big' ? 'Over 200 MB: too big to convert in the browser' : ts.length ? 'Ready' : 'Shown for reference; nothing to convert it to here');
        const result = h('div.tbx-result');
        const row = { f, kind, sel, lamp, status, result, done: false };
        const go = key('Convert', 'play', () => convert(row), '.small'); go.disabled = !ts.length;
        const lossy = h('div.tbx-hint.warn-text', { hidden: true });
        const showLossy = () => { const a = ADAPTERS.find((x) => x.id === sel.value); lossy.hidden = !(a && a.lossy); if (a && a.lossy) lossy.textContent = `Lossy: ${a.lossy}`; };
        sel.addEventListener('change', showLossy); showLossy();
        row.el = h('div.tbx-qrow', { 'data-search': `${f.name} ${KIND[kind] || ''}` },
          h('div.tbx-qtop', lamp, h('b.tbx-fname.nolang', f.name), h('span.tag', KIND[kind] || 'Too big'), h('span.small.mono.muted', fmtBytes(f.size)), h('span.grow'), sel, go,
            h('button.iconkey.small', { type: 'button', 'aria-label': `Remove ${f.name} from the list`, onclick: () => { queue.splice(queue.indexOf(row), 1); row.el.remove(); listSb.api.refresh(); } }, Site.ic('x', 16))),
          lossy, status, result);
        queue.push(row); list.append(row.el);
      }
      listSb.api.refresh();
    }
    async function convert(row) {
      const a = ADAPTERS.find((x) => x.id === row.sel.value); if (!a) return;
      row.lamp.className = 'lamp on amber'; row.status.textContent = 'Converting…'; row.result.replaceChildren();
      try {
        const r = await a.run(row.f, opts);
        const ext = a.ext || (row.f.name.match(/\.([^.]+)$/) || [, 'txt'])[1];
        const outName = `${baseName(row.f.name)}${a.ext ? '' : '.converted'}.${ext}`;
        row.lamp.className = 'lamp on'; row.status.textContent = `Done: ${r.note}. The original file was not changed.`; row.done = true;
        const prev = r.text != null ? h('pre.tbx-pre.nolang', r.text.length > 4000 ? `${r.text.slice(0, 4000)}\n…` : r.text)
          : a.cat === 'Images' ? h('img.tbx-thumb', { alt: `Preview of ${outName}`, src: URL.createObjectURL(r.blob) }) : null;
        row.result.replaceChildren(h('div.row', key(`Download ${outName}`, 'down', () => download(r.blob, outName), '.small'), h('span.small.mono.muted', fmtBytes(r.blob.size)), r.text != null ? key('Copy', 'copy', () => copy(r.text)) : null), prev);
        row.out = { blob: r.blob, name: outName };
        say('conv.done', { name: outName }, 'check');
      } catch (e) {
        row.lamp.className = 'lamp on red'; row.status.textContent = `Not converted: ${e.message}`;
        say('conv.fail', { name: row.f.name, why: e.message }, 'warning');
      }
    }
    async function convertAll() {
      if (busy) return; busy = true; cancel = false; stopKey.disabled = false;
      for (const r of queue) { if (cancel) break; if (!r.sel.disabled && !r.done) await convert(r); }
      busy = false; stopKey.disabled = true;
      if (cancel) say('conv.cancel', {}, 'warning');
    }
    const stopKey = key('Stop', 'stop', () => { cancel = true; }); stopKey.disabled = true;

    // Paste text instead of a file.
    const pasteIn = area({ rows: 6, placeholder: 'Paste JSON, YAML or CSV here. Nothing is sent anywhere.', 'aria-label': 'Text to convert' });
    const pasteTo = select(ADAPTERS.filter((a) => a.from.some((k) => ['json', 'yaml', 'csv'].includes(k)) && a.id !== 'text-enc').map((a) => [a.id, a.t]), 'json-yaml', { 'aria-label': 'Conversion' });
    const pasteOut = area({ rows: 6, readonly: true, placeholder: 'The result appears here.', 'aria-label': 'Converted text' });
    const pasteMsg = h('div.small.muted', { 'aria-live': 'polite' });
    async function pasteGo() {
      const a = ADAPTERS.find((x) => x.id === pasteTo.value);
      if (!pasteIn.value.trim()) { pasteMsg.textContent = 'Paste some text first.'; return; }
      try { const r = await a.run(new File([pasteIn.value], `pasted.${a.from[0]}`), opts); pasteOut.value = r.text; pasteMsg.textContent = `Done: ${r.note}.`; }
      catch (e) { pasteOut.value = ''; pasteMsg.textContent = `Not converted: ${e.message}`; say('conv.fail', { name: 'Pasted text', why: e.message }, 'warning'); }
    }
    const paste = h('details.tbx-fold', h('summary', 'Paste text instead'),
      h('div.tbx-col', pasteIn, h('div.row', pasteTo, key('Convert', 'play', pasteGo, '.small'), key('Copy', 'copy', () => pasteOut.value && copy(pasteOut.value)),
        key('Download', 'down', () => { const a = ADAPTERS.find((x) => x.id === pasteTo.value); if (pasteOut.value) download(pasteOut.value, `converted.${a.ext}`, a.mime); })), pasteMsg, pasteOut));

    // Catalogue of every converter, the ones the website cannot run included.
    const cat = h('div.tbx-catlist');
    const catRows = [...ADAPTERS.map((a) => ({ cat: a.cat, t: a.t, ok: true, d: `From ${a.from.map((k) => KIND[k]).join(', ')}. ${a.lossy ? `Lossy: ${a.lossy}` : a.note || 'Lossless, checked by reading the result back.'}` })),
      ...MISSING.map(([c, t, d]) => ({ cat: c, t, ok: false, d }))];
    const cats = [...new Set(catRows.map((r) => r.cat))];
    cat.append(...cats.flatMap((c) => [h('div.tbx-catgrp.eyebrow', c), ...catRows.filter((r) => r.cat === c).map((r) => h(`div.tbx-catrow${r.ok ? '' : '.off'}`, { 'data-search': `${r.cat} ${r.t} ${r.d}`, 'aria-disabled': r.ok ? null : 'true' },
      h(`span.lamp${r.ok ? '.on' : ''}`), h('div', h('b', r.t), h('div.small.muted', r.d)), h(`span.tag${r.ok ? '.ok' : '.err'}`, r.ok ? 'Works in this browser' : 'Not in the website')))]));
    const catSb = listSearch('Search converters', 'Search the converter catalogue', () => $$('.tbx-catrow', cat));
    catSb.api.input.addEventListener('input', () => $$('.tbx-catgrp', cat).forEach((g) => { let n = g.nextElementSibling; let any = false; while (n && !n.classList.contains('tbx-catgrp')) { if (!n.hidden) any = true; n = n.nextElementSibling; } g.hidden = !any; }));

    const [qi, qx] = infoFor('Image quality', 'Used for JPEG and WebP. Higher keeps more detail and makes a bigger file. 90 is a good default. PNG ignores it because PNG is lossless.');
    const [ei, ex] = infoFor('Text encoding', 'How letters are stored as bytes. UTF-8 suits almost everything. UTF-16 is common in Windows tools. Latin-1 only holds Western European letters. Detect reads a byte order mark if the file has one and otherwise assumes UTF-8.');
    const el = h('section.tbx-tool', { id: 'tool-converter', 'data-tool': 'converter', 'aria-label': 'File converter' },
      head('File converter', 'Turns files into other formats inside your browser: JSON and YAML both ways, CSV and JSON both ways, PNG, JPEG and WebP images, and text encodings. The type is found by looking at the first bytes of the file, not just its name. Every result is checked by reading it back, the original file is never changed, and lossy conversions say so before you convert.'),
      picker, zone,
      h('div.tbx-opts',
        h('div.tbx-opt', h('span.tbx-flabel', 'Image quality', qi), h('div.row', qual, qv), qx),
        h('div.tbx-opt', h('span.tbx-flabel', 'Text encoding', ei), h('div.row', field('Read as', fromSel), field('Write as', toSel)), Site.lever('Add a byte order mark', false, (v) => { opts.bom = v; }), ex),
        h('div.tbx-opt', h('span.tbx-flabel', 'CSV to JSON'), Site.lever('Numbers and true/false as values', false, (v) => { opts.typed = v; }), h('span.tbx-hint', 'Off keeps every cell as text, so codes like 007 stay as they are.'))),
      h('div.row', key('Convert all', 'play', convertAll, '.small'), stopKey, key('Clear list', 'trash', () => { queue.length = 0; list.replaceChildren(); listSb.api.refresh(); })),
      listSb.wrap, list,
      paste,
      h('details.tbx-fold', h('summary', 'Converter catalogue'), h('div.tbx-col', catSb.wrap, cat)));
    el._menu = () => [{ t: 'Pick files to convert', icon: 'plus', run: () => picker.click() }, { t: 'Convert all files in the list', icon: 'bolt', run: convertAll }];
    return el;
  }

  // ======================================================================
  // Tool 2: Base64
  // ======================================================================
  const B64 = {
    fromBytes(u8) { let s = ''; for (let i = 0; i < u8.length; i += 0x8000) s += String.fromCharCode.apply(null, u8.subarray(i, i + 0x8000)); return btoa(s); },
    lineLen: (o) => (o.variant === 'mime' ? 76 : o.variant === 'custom' ? Math.max(4, Number(o.len) || 64) : 0),
    nl: (o) => (o.variant === 'mime' ? '\r\n' : '\n'),
    shape(s, o, last = true) { if (o.variant === 'url') s = s.replace(/\+/g, '-').replace(/\//g, '_'); if (!o.pad && last) s = s.replace(/=+$/, ''); return s; },
    wrap(s, L, nl, col = 0) { let out = ''; for (let i = 0; i < s.length;) { if (col === L) { out += nl; col = 0; } const n = Math.min(L - col, s.length - i); out += s.substr(i, n); i += n; col += n; } return { s: out, col }; },
    encode(u8, o) { let s = B64.shape(B64.fromBytes(u8), o); const L = B64.lineLen(o); if (L) s = B64.wrap(s, L, B64.nl(o)).s; return s; },
    decode(text, o) {
      const url = o.variant === 'url';
      const fail = (why, at) => { const e = new Error(at != null ? `${why} at character ${at + 1}` : why); e.offset = at; throw e; };
      const shown = (c) => (c === ' ' ? 'space' : c === '\t' ? 'tab' : c === '\n' ? 'line break' : c === '\r' ? 'carriage return' : `"${c}"`);
      let clean = '';
      if (o.strict) {
        const ok = url ? /[A-Za-z0-9\-_]/ : /[A-Za-z0-9+/]/; const breaks = o.variant === 'mime' || o.variant === 'custom';
        let pad = -1;
        for (let i = 0; i < text.length; i++) {
          const c = text[i];
          if (breaks && (c === '\r' || c === '\n')) continue;
          if (c === '=') { if (pad < 0) pad = i; clean += c; continue; }
          if (pad >= 0) fail(`${shown(c)} after the padding`, i);
          if (!ok.test(c)) fail(`${shown(c)} is not in the ${url ? 'URL-safe' : 'standard'} alphabet`, i);
          clean += c;
        }
        const pads = (clean.match(/=*$/) || [''])[0].length;
        if (pads > 2) fail('More than two padding characters', pad);
        if (!o.pad && pads) fail('Padding found, but padding is off', pad);
        if (o.pad && clean.length % 4) fail(`The length (${clean.length}) is not a multiple of 4, and padding is on`, text.length - 1);
      } else {
        for (let i = 0; i < text.length; i++) {
          const c = text[i];
          if (/\s/.test(c)) continue;
          if (!/[A-Za-z0-9+/=\-_]/.test(c)) fail(`${shown(c)} is not Base64`, i);
          clean += c;
        }
        if (/=[^=]/.test(clean)) fail('Text after the padding', text.search(/=[^=\s]/) + 1);
      }
      let std = clean.replace(/-/g, '+').replace(/_/g, '/').replace(/=+$/, '');
      if (std.length % 4 === 1) fail('The length cannot be valid Base64 (one character too many or too few)', text.length - 1);
      std += '='.repeat((4 - (std.length % 4)) % 4);
      const bin = atob(std); const u8 = new Uint8Array(bin.length);
      for (let i = 0; i < bin.length; i++) u8[i] = bin.charCodeAt(i);
      return u8;
    },
  };
  function hexdump(u8, max = 4096) {
    const out = []; const n = Math.min(u8.length, max);
    for (let o = 0; o < n; o += 16) {
      const row = u8.subarray(o, Math.min(o + 16, n));
      out.push(`${o.toString(16).padStart(8, '0')}  ${Array.from(row, (b) => b.toString(16).padStart(2, '0')).join(' ').padEnd(47, ' ')}  ${Array.from(row, (b) => (b >= 32 && b < 127 ? String.fromCharCode(b) : '.')).join('')}`);
    }
    if (u8.length > max) out.push(`… ${u8.length - max} more bytes not shown`);
    return out.join('\n') || '(no bytes)';
  }
  function percentBytes(s) { const out = []; for (let i = 0; i < s.length; i++) { if (s[i] === '%' && /^[0-9a-f]{2}$/i.test(s.substr(i + 1, 2))) { out.push(parseInt(s.substr(i + 1, 2), 16)); i += 2; } else out.push(...new TextEncoder().encode(s[i])); } return new Uint8Array(out); }
  function parseDataUrl(s, o) {
    const m = s.trim().match(/^data:([^,]*),([\s\S]*)$/i); if (!m) throw new Error('A data: URL needs a comma between its type and its data');
    const parts = m[1].split(';'); const b64 = parts.some((p) => p.toLowerCase() === 'base64');
    const mime = parts[0] || 'text/plain'; const params = parts.slice(1).filter((p) => p.toLowerCase() !== 'base64');
    return { mime, params, bytes: b64 ? B64.decode(m[2], Object.assign({}, o, { strict: false })) : percentBytes(m[2]) };
  }
  const EXT = { png: 'png', jpeg: 'jpg', webp: 'webp', gif: 'gif', bmp: 'bmp', pdf: 'pdf', zip: 'zip', json: 'json', yaml: 'yaml', csv: 'csv', text: 'txt' };
  const MIMEX = { 'image/png': 'png', 'image/jpeg': 'jpg', 'image/webp': 'webp', 'image/gif': 'gif', 'application/pdf': 'pdf', 'application/json': 'json', 'text/plain': 'txt', 'text/csv': 'csv', 'application/zip': 'zip', 'image/svg+xml': 'svg', 'text/html': 'html' };
  const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

  function buildBase64() {
    const o = Object.assign({ mode: 'encode', variant: 'std', len: 64, pad: true, strict: false, enc: 'utf-8', keep: false }, store.get('b64opts', {}));
    const saveOpts = () => store.set('b64opts', Object.assign({}, o));
    let lastBytes = new Uint8Array(0); let lastMeta = null;
    const inp = area({ rows: 7, placeholder: 'Type or paste text to encode. To decode, switch to Decode and paste Base64 or a data: URL.', 'aria-label': 'Input' });
    const out = area({ rows: 7, readonly: true, placeholder: 'The result appears here as you type.', 'aria-label': 'Result' });
    const inCount = h('span.tbx-count.mono'); const outCount = h('span.tbx-count.mono');
    const err = h('div.tbx-err', { hidden: true, role: 'alert' });
    const meta = h('div.small.muted', { 'aria-live': 'polite' });
    const view = seg([['text', 'Text'], ['hex', 'Hex'], ['preview', 'Preview']], 'text', (v) => { o.view = v; draw(); }, 'Show the bytes as');
    o.view = 'text';
    const viewBox = h('div.tbx-view');
    const undo = undoStack((s) => { inp.value = s.text; o.mode = s.mode; modeSeg.setValue(o.mode); run(); });
    function draw() {
      const u8 = lastBytes;
      if (o.view === 'hex') { viewBox.replaceChildren(h('pre.tbx-pre.tbx-hex.nolang', hexdump(u8))); return; }
      if (o.view === 'preview') {
        const k = lastMeta && lastMeta.kind;
        if (k && ['png', 'jpeg', 'webp', 'gif', 'bmp'].includes(k)) { viewBox.replaceChildren(h('img.tbx-thumb', { alt: 'Decoded image', src: URL.createObjectURL(new Blob([u8], { type: `image/${k}` })) })); return; }
        viewBox.replaceChildren(h('div.small.muted', k && !['text', 'json', 'yaml', 'csv'].includes(k) ? 'No safe preview for this type. The hex view shows the bytes. Nothing decoded is ever run or opened.' : 'Text shows in the Text view. Nothing decoded is ever run or opened.'));
        return;
      }
      viewBox.replaceChildren(h('pre.tbx-pre.nolang', u8.length ? decodeText(u8.subarray(0, 20000), o.enc === 'latin1' ? 'latin1' : o.enc, false) : '(no bytes yet)'));
    }
    async function run() {
      err.hidden = true; meta.textContent = '';
      const t = inp.value;
      try {
        if (o.mode === 'encode') {
          if (o.enc === 'latin1') { const bad = [...t].findIndex((c) => c.charCodeAt(0) > 255); if (bad >= 0) throw new Error(`"${t[bad]}" at character ${bad + 1} cannot be written in Latin-1`); }
          const { bytes } = encodeText(t, o.enc, false);
          lastBytes = bytes; out.value = t ? B64.encode(bytes, o) : '';
          inCount.textContent = `${bytes.length} bytes in`; outCount.textContent = `${out.value.length} characters out`;
          lastMeta = { kind: 'text' };
        } else {
          let bytes; let mime = null;
          if (/^\s*data:/i.test(t)) { const d = parseDataUrl(t, o); bytes = d.bytes; mime = d.mime; meta.textContent = `data: URL with type ${d.mime}${d.params.length ? `, ${d.params.join(', ')}` : ''}, ${d.bytes.length} bytes.`; }
          else bytes = t.trim() ? B64.decode(t, o) : new Uint8Array(0);
          lastBytes = bytes;
          const kind = bytes.length ? await sniff(new File([bytes.subarray(0, 4096)], mime ? `x.${MIMEX[mime] || 'bin'}` : 'x')) : null;
          lastMeta = { kind, mime };
          const text = ['text', 'json', 'yaml', 'csv'].includes(kind) || !kind ? decodeText(bytes, o.enc, false) : '';
          out.value = text || (bytes.length ? `(${KIND[kind] || 'binary data'}, ${bytes.length} bytes: use Hex or Preview, or download it)` : '');
          if (text.includes('\uFFFD')) meta.textContent += ' Some bytes are not valid in this text encoding; the hex view shows them exactly.';
          inCount.textContent = `${t.length} characters in`; outCount.textContent = `${bytes.length} bytes out${kind ? `, looks like ${KIND[kind]}` : ''}`;
          if (o.view === 'text' && kind && !['text', 'json', 'yaml', 'csv'].includes(kind)) { o.view = ['png', 'jpeg', 'webp', 'gif', 'bmp'].includes(kind) ? 'preview' : 'hex'; view.setValue(o.view); }
        }
        draw(); commit();
      } catch (e) {
        out.value = ''; lastBytes = new Uint8Array(0); err.textContent = e.message; err.hidden = false; draw();
        if (e.offset != null) { inp.setSelectionRange(e.offset, e.offset + 1); }
      }
    }
    const commit = debounce(async () => {
      if (!inp.value) return;
      undo.push({ text: inp.value, mode: o.mode });
      const hist = store.get('b64hist', []);
      const hash = (await sha256(new TextEncoder().encode(inp.value))).slice(0, 16);
      if (hist[0] && hist[0].hash === hash && hist[0].mode === o.mode) return;
      hist.unshift({ at: Date.now(), mode: o.mode, variant: o.variant, enc: o.enc, inLen: inp.value.length, outLen: out.value.length, hash, text: o.keep && inp.value.length < 20000 ? inp.value : null });
      store.set('b64hist', hist.slice(0, 200)); drawHist();
    }, 1200);
    inp.addEventListener('input', debounce(run, 120));
    const modeSeg = seg([['encode', 'Encode'], ['decode', 'Decode']], o.mode, (v) => { o.mode = v; saveOpts(); run(); }, 'Encode or decode');
    const lenIn = input({ type: 'number', min: '4', max: '1000', value: String(o.len), 'aria-label': 'Line length', disabled: o.variant !== 'custom', oninput: (e) => { o.len = Number(e.target.value) || 64; saveOpts(); run(); } });
    const varSel = select([['std', 'Standard (RFC 4648)'], ['url', 'URL-safe (- and _)'], ['mime', 'MIME (76 per line)'], ['custom', 'Custom line length']], o.variant, { 'aria-label': 'Variant', onchange: (e) => { o.variant = e.target.value; lenIn.disabled = o.variant !== 'custom'; saveOpts(); run(); } });
    const encSel = select(ENC, o.enc, { 'aria-label': 'Text encoding', onchange: (e) => { o.enc = e.target.value; saveOpts(); run(); } });
    const mimeIn = input({ placeholder: 'Type, for example text/plain or image/png', 'aria-label': 'Type for the data: URL' });

    // Files: encode beside the name (name.ext.base64.txt), decode back to the original name.
    const prog = h('div.tbx-prog', { hidden: true }, h('div.tbx-bar', h('i')), h('span.small.mono'));
    let job = null;
    const pauseKey = key('Pause', 'pause', () => { if (!job) return; job.paused = !job.paused; pauseKey.lastChild.textContent = T(job.paused ? 'Resume' : 'Pause'); });
    const stopKey = key('Cancel', 'stop', () => { if (job) job.cancel = true; });
    const showProg = (done, total, label) => { prog.hidden = false; const p = total ? Math.round((done / total) * 100) : 100; prog.querySelector('i').style.width = `${p}%`; prog.querySelector('span').textContent = `${label} ${p}% · ${fmtBytes(done)} of ${fmtBytes(total)}`; };
    async function encodeFile(file) {
      job = { paused: false, cancel: false }; const L = B64.lineLen(o); const nl = B64.nl(o);
      const CH = 57 * 3 * 4096; const parts = []; let col = 0;
      for (let off = 0; off < file.size || (off === 0 && file.size === 0); off += CH) {
        while (job.paused && !job.cancel) await sleep(150);
        if (job.cancel) { job = null; prog.hidden = true; say('b64.cancel', {}, 'warning'); return; }
        const u8 = new Uint8Array(await file.slice(off, off + CH).arrayBuffer());
        let s = B64.shape(B64.fromBytes(u8), o, off + CH >= file.size);
        if (L) { const r = B64.wrap(s, L, nl, col); s = r.s; col = r.col; }
        parts.push(s); showProg(Math.min(file.size, off + CH), file.size, 'Encoding');
        if (file.size === 0) break;
      }
      const blob = new Blob(parts, { type: 'text/plain' }); const outName = `${file.name}.base64.txt`;
      let note = 'too big to verify in the browser';
      if (file.size <= LIMIT) {
        showProg(file.size, file.size, 'Checking');
        const back = B64.decode(await blob.text(), Object.assign({}, o, { strict: false }));
        const [a, b] = await Promise.all([sha256(await file.arrayBuffer()), sha256(back)]);
        if (a !== b) { job = null; prog.hidden = true; say('b64.verifyfail', { name: outName }, 'warning'); return; }
        note = `SHA-256 ${a.slice(0, 16)}… matched`;
      }
      job = null; prog.hidden = true; fileMsg.textContent = `${outName}: ${fmtBytes(blob.size)}, ${note}.`;
      download(blob, outName, 'text/plain'); say('b64.file', { name: outName }, 'check');
    }
    async function decodeFile(file) {
      if (file.size > LIMIT) { say('b64.bad', { why: 'the file is over 200 MB, too big to decode in the browser' }, 'warning'); return; }
      showProg(0, file.size, 'Decoding');
      const text = await file.text(); let bytes; let mime = null;
      try { if (/^\s*data:/i.test(text)) { const d = parseDataUrl(text, o); bytes = d.bytes; mime = d.mime; } else bytes = B64.decode(text, o); }
      catch (e) { prog.hidden = true; say('b64.bad', { why: e.message }, 'warning'); return; }
      let outName = file.name.replace(/\.base64\.txt$/i, '').replace(/\.(b64|txt)$/i, '');
      if (!/\.[a-z0-9]{1,8}$/i.test(outName) || outName === file.name) {
        const kind = await sniff(new File([bytes.subarray(0, 4096)], 'x'));
        outName = `${outName === file.name ? baseName(outName) : outName}.${(mime && MIMEX[mime]) || EXT[kind] || 'bin'}`;
      }
      const again = B64.encode(bytes, Object.assign({}, o, { variant: 'std', pad: false }));
      const canon = (s) => s.replace(/\s+/g, '').replace(/-/g, '+').replace(/_/g, '/').replace(/=+$/, '');
      if (!mime && canon(again) !== canon(text)) { prog.hidden = true; say('b64.verifyfail', { name: outName }, 'warning'); return; }
      const hash = await sha256(bytes);
      prog.hidden = true; fileMsg.textContent = `${outName}: ${fmtBytes(bytes.length)}, SHA-256 ${hash.slice(0, 16)}…, re-encoded and matched.`;
      download(new Blob([bytes], { type: mime || 'application/octet-stream' }), outName); say('b64.file', { name: outName }, 'check');
    }
    const fileMsg = h('div.small.muted', { 'aria-live': 'polite' });
    function target(label, sub, fn) {
      const p = h('input', { type: 'file', hidden: true, onchange: (e) => { const f = e.target.files[0]; e.target.value = ''; if (f) fn(f); } });
      const z = h('button.tbx-dropzone.small', { type: 'button', onclick: () => p.click() }, ic(fn === encodeFile ? 'up' : 'down', 22), h('b', label), h('span.small.muted', sub));
      ['dragenter', 'dragover'].forEach((ev) => z.addEventListener(ev, (e) => { e.preventDefault(); z.classList.add('over'); }));
      ['dragleave', 'drop'].forEach((ev) => z.addEventListener(ev, () => z.classList.remove('over')));
      z.addEventListener('drop', (e) => { e.preventDefault(); const f = e.dataTransfer.files[0]; if (f) fn(f); });
      return [p, z];
    }
    const dataPick = h('input', { type: 'file', hidden: true, onchange: async (e) => {
      const f = e.target.files[0]; e.target.value = ''; if (!f) return;
      if (f.size > 20 * 1048576) { say('b64.bad', { why: 'data: URLs over 20 MB are not practical; encode the file instead' }, 'warning'); return; }
      const u8 = new Uint8Array(await f.arrayBuffer()); const kind = await sniff(f);
      const mime = mimeIn.value.trim() || f.type || Object.keys(MIMEX).find((k) => MIMEX[k] === EXT[kind]) || 'application/octet-stream';
      out.value = `data:${mime};base64,${B64.fromBytes(u8)}`; outCount.textContent = `${out.value.length} characters out`; lastBytes = u8; lastMeta = { kind }; draw();
    } });
    function dataUrl() {
      if (o.mode !== 'encode') { o.mode = 'encode'; modeSeg.setValue('encode'); }
      const { bytes } = encodeText(inp.value, o.enc, false);
      const mime = mimeIn.value.trim() || `text/plain;charset=${o.enc === 'latin1' ? 'iso-8859-1' : o.enc}`;
      out.value = `data:${mime};base64,${B64.fromBytes(bytes)}`; outCount.textContent = `${out.value.length} characters out`;
    }
    async function record() {
      const rec = { tool: 'Base64', made: new Date().toISOString(), mode: o.mode, variant: o.variant, lineLength: B64.lineLen(o) || null, padding: o.pad, strict: o.strict, textEncoding: o.enc, inputCharacters: inp.value.length, outputCharacters: out.value.length, bytes: lastBytes.length, bytesSha256: await sha256(lastBytes) };
      if (o.keep) rec.input = inp.value;
      download(`${JSON.stringify(rec, null, 2)}\n`, 'base64-record.json', 'application/json');
    }
    // History: names, sizes and hashes only, unless you switch on keeping the text.
    const histList = h('div.tbx-hist');
    const histSb = listSearch('Search the Base64 history', 'Search the Base64 history', () => $$('.tbx-hrow', histList));
    function drawHist() {
      const hist = store.get('b64hist', []);
      histList.replaceChildren(...(hist.length ? hist.map((x) => h('div.tbx-hrow', { 'data-search': `${x.mode} ${x.variant} ${x.enc} ${x.text || ''}` },
        h('span.tag', x.mode === 'encode' ? 'Encode' : 'Decode'), h('span.small.mono', `${x.variant} · ${x.enc} · ${x.inLen} → ${x.outLen}`), h('span.small.mono.muted', new Date(x.at).toLocaleString()), h('span.grow'),
        x.text != null ? key('Restore', 'undo', () => { inp.value = x.text; o.mode = x.mode; modeSeg.setValue(o.mode); run(); }) : h('span.small.muted', 'Text not kept'))) : [h('div.small.muted', 'No conversions yet. Each one is listed here with its size and a short hash.')]));
      histSb.api.refresh();
    }
    const [fp, fz] = target('Encode a file', 'Saves name.ext.base64.txt', encodeFile);
    const [dp, dz] = target('Decode a file', 'Restores the original name and type', decodeFile);
    const [vi, vx] = infoFor('Variant', 'Standard uses + and /. URL-safe swaps them for - and _ so the text fits in web addresses and file names. MIME breaks lines every 76 characters with CRLF, as email does. Custom breaks lines at the length you choose.');
    const [si, sx] = infoFor('Strict decoding', 'Strict refuses any character outside the chosen alphabet, wrong padding and a wrong length, and says exactly where. Off ignores spaces and line breaks, accepts both alphabets and adds missing padding.');
    const el = h('section.tbx-tool', { id: 'tool-base64', 'data-tool': 'base64', 'aria-label': 'Base64' },
      head('Base64', 'Encodes text or files to Base64 and decodes them back, on this device only. Pick the variant, padding, line breaks and text encoding. Decoding shows the bytes as text, as a hex dump or as a safe image preview, and reads data: URLs too. Files are processed in chunks with a progress bar, and every file result is checked by a SHA-256 round trip before it is saved.'),
      h('div.tbx-opts',
        h('div.tbx-opt', h('span.tbx-flabel', 'Mode'), modeSeg),
        h('div.tbx-opt', h('span.tbx-flabel', 'Variant', vi), h('div.row', varSel, field('Line length', lenIn)), vx),
        h('div.tbx-opt', h('span.tbx-flabel', 'Options', si), Site.lever('Padding (=)', o.pad, (v) => { o.pad = v; saveOpts(); run(); }), Site.lever('Strict decoding', o.strict, (v) => { o.strict = v; saveOpts(); run(); }), sx),
        h('div.tbx-opt', h('span.tbx-flabel', 'Text encoding'), encSel)),
      h('div.tbx-io',
        h('div.tbx-col', h('div.row', h('span.tbx-flabel', 'Input'), h('span.grow'), inCount), inp),
        h('div.tbx-col', h('div.row', h('span.tbx-flabel', 'Result'), h('span.grow'), outCount), out)),
      err, meta,
      h('div.row', key('Swap', 'swap', () => { inp.value = out.value; o.mode = o.mode === 'encode' ? 'decode' : 'encode'; modeSeg.setValue(o.mode); run(); }), key('Copy', 'copy', () => out.value && copy(out.value)),
        key('Download', 'down', () => { if (o.mode === 'decode' && lastBytes.length) download(new Blob([lastBytes]), `decoded.${EXT[lastMeta && lastMeta.kind] || 'bin'}`); else if (out.value) download(out.value, 'encoded.base64.txt', 'text/plain'); }),
        key('Undo', 'undo', () => undo.undo()), key('Redo', 'redo', () => undo.redo()), key('Export record', 'page', record)),
      h('div.row', h('span.tbx-flabel', 'Show the bytes as'), view), viewBox,
      h('details.tbx-fold', h('summary', 'data: URLs'), h('div.tbx-col', h('p.small.muted', 'Build a data: URL from the input text or from a file. To read one, switch to Decode and paste it: its type, settings and bytes are shown.'), field('Type (blank means detect)', mimeIn), h('div.row', key('From the input text', 'link', dataUrl), key('From a file', 'link', () => dataPick.click()), dataPick))),
      h('details.tbx-fold', { open: true }, h('summary', 'Files'), h('div.tbx-col', h('div.tbx-io', h('div', fp, fz), h('div', dp, dz)), prog, h('div.row', pauseKey, stopKey), fileMsg,
        h('p.small.muted', 'A website cannot write beside the original file, so the result downloads under the same name the desktop app would use. Nothing is ever overwritten.'))),
      h('details.tbx-fold', h('summary', 'History'), h('div.tbx-col', Site.lever('Keep the text in history (off keeps only sizes and a hash)', o.keep, (v) => { o.keep = v; saveOpts(); }), histSb.wrap, histList,
        h('div.row', confirmKey('Clear history', 'trash', () => { store.set('b64hist', []); drawHist(); say('hist.clear', {}, 'check'); })))));
    drawHist(); draw();
    el._menu = () => [{ t: 'Switch encode or decode', icon: 'bolt', run: () => { o.mode = o.mode === 'encode' ? 'decode' : 'encode'; modeSeg.setValue(o.mode); run(); } }, { t: 'Copy the Base64 result', icon: 'copy', run: () => out.value && copy(out.value) }];
    return el;
  }

  // ======================================================================
  // Tool 3: JSON to types (TypeScript, JSON Schema, Go, Python)
  // ======================================================================
  const QT = (() => {
    const ISO = /^\d{4}-\d{2}-\d{2}([Tt ]\d{2}:\d{2}(:\d{2}(\.\d+)?)?([Zz]|[+-]\d{2}:?\d{2})?)?$/;
    const pascal = (s) => (String(s).replace(/[^A-Za-z0-9]+(.)?/g, (_, c) => (c ? c.toUpperCase() : '')).replace(/^./, (c) => c.toUpperCase()) || 'Item').replace(/^(\d)/, 'N$1');
    const singular = (s) => (/ies$/i.test(s) ? s.replace(/ies$/i, 'y') : /(ss|us)$/i.test(s) ? s : /s$/i.test(s) && s.length > 3 ? s.slice(0, -1) : `${s}Item`);
    function infer(v, hint, o) {
      const t = { kinds: new Set(), obj: null, arr: null };
      if (v === null) t.kinds.add('null');
      else if (typeof v === 'boolean') t.kinds.add('bool');
      else if (typeof v === 'number') t.kinds.add(Number.isInteger(v) ? 'int' : 'float');
      else if (typeof v === 'string') t.kinds.add(o.dates && ISO.test(v) ? 'date' : 'string');
      else if (Array.isArray(v)) { t.kinds.add('array'); t.arr = v.reduce((acc, x) => merge(acc, infer(x, singular(hint), o)), null) || { kinds: new Set(['any']), obj: null, arr: null }; }
      else { t.kinds.add('object'); const props = new Map(); for (const [k, x] of Object.entries(v)) props.set(k, { t: infer(x, k, o), n: 1 }); t.obj = { hint, count: 1, props }; }
      return t;
    }
    function merge(a, b) {
      if (!a) return b; if (!b) return a;
      const t = { kinds: new Set([...a.kinds, ...b.kinds]), obj: null, arr: null };
      if (t.kinds.has('float')) t.kinds.delete('int');
      if (t.kinds.has('string')) t.kinds.delete('date');
      if (t.kinds.size > 1) t.kinds.delete('any');
      if (a.obj || b.obj) {
        if (!a.obj || !b.obj) t.obj = a.obj || b.obj;
        else {
          const props = new Map();
          for (const [k, p] of a.obj.props) props.set(k, { t: p.t, n: p.n });
          for (const [k, p] of b.obj.props) { const q = props.get(k); props.set(k, q ? { t: merge(q.t, p.t), n: q.n + p.n } : { t: p.t, n: p.n }); }
          t.obj = { hint: a.obj.hint, count: a.obj.count + b.obj.count, props };
        }
      }
      if (a.arr || b.arr) t.arr = a.arr && b.arr ? merge(a.arr, b.arr) : a.arr || b.arr;
      return t;
    }
    // Give every object a unique class name, parents before children.
    function classes(root, rootName) {
      const out = []; const used = new Set();
      const named = (base) => { let n = pascal(base); let i = 2; while (used.has(n)) n = `${pascal(base)}${i++}`; used.add(n); return n; };
      (function walk(t, hint) {
        if (!t) return;
        if (t.obj && !t.obj.name) { t.obj.name = named(hint); out.push(t.obj); for (const [k, p] of t.obj.props) walk(p.t, k); }
        if (t.arr) walk(t.arr, singular(hint));
      })(root, rootName);
      return out;
    }
    const opt = (o, c, p) => o.allOptional || p.n < c.count;
    // ---- TypeScript ----
    function tsType(t) {
      const parts = [];
      for (const k of t.kinds) {
        if (k === 'object') parts.push(t.obj.name);
        else if (k === 'array') { const inner = tsType(t.arr); parts.push(/[ |]/.test(inner) ? `(${inner})[]` : `${inner}[]`); }
        else parts.push({ null: 'null', bool: 'boolean', int: 'number', float: 'number', string: 'string', date: 'string', any: 'unknown' }[k]);
      }
      return [...new Set(parts)].join(' | ') || 'unknown';
    }
    const tsKey = (k) => (/^[A-Za-z_$][\w$]*$/.test(k) ? k : JSON.stringify(k));
    function ts(cls, o) {
      return `${cls.map((c) => `export interface ${c.name} {\n${[...c.props].map(([k, p]) => `${p.t.kinds.has('date') ? '    /** Date and time text (ISO 8601) */\n' : ''}    ${tsKey(k)}${opt(o, c, p) ? '?' : ''}: ${tsType(p.t)};`).join('\n')}\n}`).join('\n\n')}\n`;
    }
    // ---- JSON Schema (2020-12) ----
    function schemaOf(t) {
      const any = [];
      for (const k of t.kinds) {
        if (k === 'object') any.push({ $ref: `#/$defs/${t.obj.name}` });
        else if (k === 'array') any.push({ type: 'array', items: schemaOf(t.arr) });
        else if (k === 'date') any.push({ type: 'string', format: 'date-time' });
        else if (k === 'any') any.push({});
        else any.push({ type: { null: 'null', bool: 'boolean', int: 'integer', float: 'number', string: 'string' }[k] });
      }
      if (any.length === 1) return any[0];
      if (any.every((x) => typeof x.type === 'string' && Object.keys(x).length === 1)) return { type: any.map((x) => x.type) };
      return { anyOf: any };
    }
    function schema(root, cls, o, name) {
      const defs = {};
      for (const c of cls) defs[c.name] = { type: 'object', properties: Object.fromEntries([...c.props].map(([k, p]) => [k, schemaOf(p.t)])), required: [...c.props].filter(([, p]) => !opt(o, c, p)).map(([k]) => k), additionalProperties: true };
      for (const d of Object.values(defs)) if (!d.required.length) delete d.required;
      return `${JSON.stringify(Object.assign({ $schema: 'https://json-schema.org/draft/2020-12/schema', title: pascal(name) }, schemaOf(root), { $defs: defs }), null, 2)}\n`;
    }
    // ---- Go ----
    const GOI = { id: 'ID', url: 'URL', uri: 'URI', arn: 'ARN', api: 'API', http: 'HTTP', json: 'JSON', ip: 'IP', aws: 'AWS', uuid: 'UUID', html: 'HTML', sql: 'SQL', vpc: 'VPC' };
    const goName = (k) => { const words = String(k).replace(/([a-z0-9])([A-Z])/g, '$1 $2').split(/[^A-Za-z0-9]+/).filter(Boolean); const n = words.map((w) => GOI[w.toLowerCase()] || w[0].toUpperCase() + w.slice(1)).join(''); return /^[A-Za-z]/.test(n) ? n : `F${n}`; };
    function goType(t, nullable) {
      const ks = [...t.kinds].filter((k) => k !== 'null'); const n = nullable || t.kinds.has('null');
      if (ks.length !== 1) return 'interface{}';
      const k = ks[0];
      if (k === 'array') return `[]${goType(t.arr, false)}`;
      const base = k === 'object' ? t.obj.name : { bool: 'bool', int: 'int64', float: 'float64', string: 'string', date: 'time.Time', any: 'interface{}' }[k];
      return n && base !== 'interface{}' ? `*${base}` : base;
    }
    function go(cls, o, usesDate) {
      const body = cls.map((c) => {
        const used = new Set();
        const rows = [...c.props].map(([k, p]) => { let f = goName(k); let i = 2; while (used.has(f)) f = `${goName(k)}${i++}`; used.add(f); const op = opt(o, c, p); return [f, goType(p.t, op && !p.t.kinds.has('array')), `\`json:"${k.replace(/"/g, '')}${op ? ',omitempty' : ''}"\``]; });
        const w1 = Math.max(0, ...rows.map((r) => r[0].length)); const w2 = Math.max(0, ...rows.map((r) => r[1].length));
        return `type ${c.name} struct {\n${rows.map((r) => `\t${r[0].padEnd(w1)} ${r[1].padEnd(w2)} ${r[2]}`).join('\n')}\n}`;
      }).join('\n\n');
      return `// Generated by the Material aws-nuke Toolbox from a JSON sample.\npackage main\n${usesDate ? '\nimport "time"\n' : ''}\n${body}\n`;
    }
    // ---- Python dataclasses ----
    const PYK = new Set('False None True and as assert async await break class continue def del elif else except finally for from global if import in is lambda nonlocal not or pass raise return try while with yield'.split(' '));
    const pyName = (k) => { let n = String(k).replace(/([a-z0-9])([A-Z])/g, '$1_$2').replace(/[^A-Za-z0-9_]+/g, '_').replace(/^_+|_+$/g, '').toLowerCase() || 'field'; if (/^\d/.test(n)) n = `f_${n}`; return PYK.has(n) ? `${n}_` : n; };
    function pyType(t) {
      const ks = [...t.kinds].filter((k) => k !== 'null');
      const one = (k) => (k === 'object' ? `"${t.obj.name}"` : k === 'array' ? `List[${pyType(t.arr)}]` : { bool: 'bool', int: 'int', float: 'float', string: 'str', date: 'datetime', any: 'Any' }[k]);
      let s = ks.length === 0 ? 'Any' : ks.length === 1 ? one(ks[0]) : `Union[${ks.map(one).join(', ')}]`;
      if (t.kinds.has('null') && s !== 'Any') s = `Optional[${s}]`;
      return s;
    }
    function pyConv(t, expr) {
      const ks = [...t.kinds].filter((k) => k !== 'null'); if (ks.length !== 1) return expr;
      const k = ks[0]; let e = expr;
      if (k === 'object') e = `${t.obj.name}.from_dict(${expr})`;
      else if (k === 'date') e = `datetime.fromisoformat(${expr}.replace("Z", "+00:00"))`;
      else if (k === 'array') { const inner = pyConv(t.arr, 'x'); if (inner === 'x') return expr; e = `[${inner} for x in ${expr}]`; }
      else return expr;
      return t.kinds.has('null') ? `${e} if ${expr} is not None else None` : e;
    }
    function py(cls, o) {
      const order = [...cls].reverse();
      const body = order.map((c) => {
        const used = new Set();
        const fields = [...c.props].map(([k, p]) => { let n = pyName(k); let i = 2; while (used.has(n)) n = `${pyName(k)}_${i++}`; used.add(n); const op = opt(o, c, p); let ty = pyType(p.t); if (op && !ty.startsWith('Optional[') && ty !== 'Any') ty = `Optional[${ty}]`; return { k, n, ty, op, t: p.t }; });
        const req = fields.filter((f) => !f.op); const optl = fields.filter((f) => f.op);
        const lines = [...req.map((f) => `    ${f.n}: ${f.ty}`), ...optl.map((f) => `    ${f.n}: ${f.ty} = None`)];
        const from = fields.map((f) => { const src = f.op ? `d.get(${JSON.stringify(f.k)})` : `d[${JSON.stringify(f.k)}]`; const conv = pyConv(f.t, src); return `            ${f.n}=${f.op && conv !== src ? `(${pyConv(f.t, 'v')}) if (v := ${src}) is not None else None` : conv},`; });
        return `@dataclass\nclass ${c.name}:\n${lines.join('\n') || '    pass'}\n\n    @staticmethod\n    def from_dict(d: dict) -> "${c.name}":\n        return ${c.name}(\n${from.join('\n')}\n        )`;
      }).join('\n\n\n');
      return `# Generated by the Material aws-nuke Toolbox from a JSON sample.\nfrom __future__ import annotations\n\nfrom dataclasses import dataclass\nfrom datetime import datetime\nfrom typing import Any, List, Optional, Union\n\n\n${body}\n`;
    }
    function run(value, o) {
      const root = infer(value, o.name, o);
      if (!root.obj && !(root.arr && root.arr.obj)) throw new Error('The sample needs at least one object ({ … }) to make types from');
      const cls = classes(root, o.name);
      let usesDate = false; for (const c of cls) for (const [, p] of c.props) if (p.t.kinds.has('date') || (p.t.arr && p.t.arr.kinds.has('date'))) usesDate = true;
      return { cls, typescript: ts(cls, o), schema: schema(root, cls, o, o.name), go: go(cls, o, usesDate), python: py(cls, o), describe: tsType };
    }
    return { run, pascal };
  })();
  // $.a.b[0]["c"][-1] paths to pick part of the sample.
  function pickPath(v, path) {
    const p = path.trim(); if (!p || p === '$') return v;
    if (p[0] !== '$') throw new Error('A path starts with $');
    const re = /\.([A-Za-z_$][\w$-]*)|\[(-?\d+)\]|\[(["'])(.*?)\3\]/gy; re.lastIndex = 1; let cur = v; let m;
    while (re.lastIndex < p.length) {
      m = re.exec(p); if (!m) throw new Error(`Cannot read the path from character ${re.lastIndex + 1}`);
      if (m[2] != null) { if (!Array.isArray(cur)) throw new Error('Not a list at that point'); const i = Number(m[2]); cur = cur[i < 0 ? cur.length + i : i]; }
      else { const k = m[1] != null ? m[1] : m[4]; if (!cur || typeof cur !== 'object') throw new Error(`No "${k}" there`); cur = cur[k]; }
      if (cur === undefined) throw new Error('The path points at nothing');
    }
    return cur;
  }
  // Small, safe colouring: built from text nodes only.
  const HL = {
    typescript: /(\/\*\*[\s\S]*?\*\/|\/\/.*)|("(?:[^"\\]|\\.)*")|\b(export|interface|type|string|number|boolean|null|unknown)\b/g,
    schema: /()("(?:[^"\\]|\\.)*"(?=\s*:))|("(?:[^"\\]|\\.)*")|\b(true|false|null)\b/g,
    go: /(\/\/.*)|(`[^`]*`|"(?:[^"\\]|\\.)*")|\b(package|import|type|struct|string|int64|float64|bool|interface)\b/g,
    python: /(#.*)|("(?:[^"\\]|\\.)*")|\b(from|import|class|def|return|if|else|is|not|None|for|in|dataclass|staticmethod)\b/g,
  };
  function codeView(text, lang) {
    const pre = h('pre.tbx-code.nolang', { tabindex: '0' });
    text.replace(/\n$/, '').split('\n').forEach((line) => {
      const ln = h('span.ln'); let last = 0; const re = new RegExp(HL[lang].source, 'g'); let m;
      while ((m = re.exec(line))) {
        if (m.index > last) ln.append(line.slice(last, m.index));
        const cls = m[1] ? 'c' : m[2] ? (lang === 'schema' ? 'k' : 's') : m[3] ? (lang === 'schema' ? 's' : 'k') : 'k';
        ln.append(h(`span.hl-${cls}`, m[0])); last = m.index + m[0].length; if (!m[0].length) re.lastIndex++;
      }
      ln.append(line.slice(last)); pre.append(ln, '\n');
    });
    return pre;
  }

  function buildTypes() {
    const o = Object.assign({ name: 'Root', allOptional: false, dates: true, path: '$', lang: 'typescript' }, store.get('qtopts', {}));
    const saveO = () => store.set('qtopts', Object.assign({}, o));
    const src = area({ rows: 12, placeholder: 'Paste a JSON sample here, for example an API response. Comments and trailing commas are fine. The more examples a list holds, the better optional fields are spotted.', 'aria-label': 'JSON sample' });
    src.value = store.get('qtsrc', '');
    const nameIn = input({ value: o.name, 'aria-label': 'Top type name', placeholder: 'Root' });
    const pathIn = input({ value: o.path, 'aria-label': 'Start from this path', placeholder: '$ or $.items[0]' });
    const outBox = h('div.tbx-codebox'); const err = h('div.tbx-err', { hidden: true, role: 'alert' });
    const stat = h('div.small.muted', { 'aria-live': 'polite' });
    const inspect = h('div.tbx-inspect');
    const insSb = listSearch('Search the inferred types', 'Search the inferred types', () => $$('.tbx-irow', inspect));
    let res = null;
    const FILES = { typescript: ['types.ts', 'text/typescript'], schema: ['schema.json', 'application/schema+json'], go: ['types.go', 'text/x-go'], python: ['types.py', 'text/x-python'] };
    const langTabs = miniTabs([['typescript', 'TypeScript'], ['schema', 'JSON Schema'], ['go', 'Go'], ['python', 'Python']], 'Output language', (v) => { o.lang = v; saveO(); show(); });
    function show() { if (!res) { langTabs.add(o.lang, h('div.small.muted.tbx-pad', 'Paste a JSON sample to see the types.')); return; } langTabs.add(o.lang, codeView(res[o.lang], o.lang)); }
    function gen() {
      store.set('qtsrc', src.value.length < 200000 ? src.value : '');
      err.hidden = true;
      if (!src.value.trim()) { res = null; stat.textContent = ''; inspect.replaceChildren(h('div.small.muted', 'Nothing to inspect yet.')); show(); return; }
      try {
        const all = looseJSON(src.value);
        const part = pickPath(all, o.path);
        res = QT.run(part, o);
        stat.textContent = `${res.cls.length} type${res.cls.length === 1 ? '' : 's'} made, ${res.cls.reduce((a, c) => a + c.props.size, 0)} fields.`;
        inspect.replaceChildren(...res.cls.flatMap((c) => [h('div.tbx-ihead.mono', c.name), ...[...c.props].map(([k, p]) => h('div.tbx-irow', { 'data-search': `${c.name}.${k} ${res.describe(p.t)}` }, h('span.mono', `${c.name}.${k}`), h('span.mono.muted', res.describe(p.t)), o.allOptional || p.n < c.count ? h('span.tag.cyan', `Optional (in ${p.n} of ${c.count})`) : h('span.tag.ok', 'Always present')))]));
        insSb.api.refresh(); show();
      } catch (e) { res = null; err.textContent = e.message; err.hidden = false; show(); }
    }
    const live = debounce(gen, 250);
    src.addEventListener('input', live);
    nameIn.addEventListener('input', () => { o.name = nameIn.value.trim() || 'Root'; saveO(); live(); });
    pathIn.addEventListener('input', () => { o.path = pathIn.value.trim() || '$'; saveO(); live(); });
    const fileIn = h('input', { type: 'file', accept: '.json,application/json', hidden: true, onchange: async (e) => { const f = e.target.files[0]; e.target.value = ''; if (!f) return; src.value = await f.text(); gen(); } });
    src.addEventListener('dragover', (e) => e.preventDefault());
    src.addEventListener('drop', async (e) => { const f = e.dataTransfer.files[0]; if (!f) return; e.preventDefault(); src.value = await f.text(); gen(); });
    const [oi, ox] = infoFor('Options', 'All optional marks every field as optional, which suits partial samples. Dates turns text like 2026-12-15T10:00:00Z into a date type (Date text in TypeScript, time.Time in Go, datetime in Python, date-time format in JSON Schema). Without it, such text stays a plain string.');
    const [pi, px] = infoFor('Path', 'Make types from part of the sample only. $ is the whole sample, $.items[0] is the first item of items, $["odd key"] reads a key with spaces, and [-1] is the last item.');
    const el = h('section.tbx-tool', { id: 'tool-types', 'data-tool': 'types', 'aria-label': 'JSON to types' },
      head('JSON to types', 'Reads a JSON sample and writes matching types for TypeScript, JSON Schema, Go and Python, live as you type, on this device. Lists of objects are merged, so a field missing from some items becomes optional and mixed values become unions. The inspector lists every field it found. This browser version reads JSON samples; it makes no network request.'),
      h('div.tbx-opts',
        h('div.tbx-opt', field('Top type name', nameIn)),
        h('div.tbx-opt', h('span.tbx-flabel', 'Path', pi), pathIn, px),
        h('div.tbx-opt', h('span.tbx-flabel', 'Options', oi), Site.lever('All optional', o.allOptional, (v) => { o.allOptional = v; saveO(); gen(); }), Site.lever('Dates', o.dates, (v) => { o.dates = v; saveO(); gen(); }), ox)),
      h('div.tbx-io',
        h('div.tbx-col', h('div.row', h('span.tbx-flabel', 'JSON sample'), h('span.grow'), key('Open file', 'page', () => fileIn.click()), fileIn, key('Format', 'braces', () => { try { src.value = JSON.stringify(looseJSON(src.value), null, 2); gen(); } catch (e) { say('qt.bad', { why: e.message }, 'warning'); } })), src, err, stat),
        h('div.tbx-col', langTabs.strip, langTabs.body, h('div.row', key('Copy', 'copy', () => res && copy(res[o.lang])), key('Download', 'down', () => res && download(res[o.lang], FILES[o.lang][0], FILES[o.lang][1]))))),
      h('details.tbx-fold', { open: true }, h('summary', 'Inferred types'), h('div.tbx-col', insSb.wrap, inspect)));
    langTabs.pick(o.lang); gen();
    el._menu = () => [{ t: 'Copy the generated code', icon: 'copy', run: () => res && copy(res[o.lang]) }, { t: 'Format the JSON sample', icon: 'bolt', run: () => { try { src.value = JSON.stringify(looseJSON(src.value), null, 2); gen(); } catch { /* shown inline */ } } }];
    return el;
  }

  // ======================================================================
  // Tool 4: API requests (sent with fetch from this browser)
  // ======================================================================
  const SECRETH = /^(authorization|proxy-authorization|cookie|x-api-key|api-key|x-auth-token)$|token|secret|password|session|signature/i;
  const MASK = '••••••';
  const maskUrl = (u) => u.replace(/([?&][^=&#]*(?:token|key|secret|password|signature|sig|auth)[^=&#]*=)([^&#]*)/gi, (m, a, v) => (/^\{\{.*\}\}$/.test(v) ? m : a + MASK));
  const uid = () => Math.random().toString(36).slice(2, 10);
  function shellSplit(s) {
    const out = []; let cur = ''; let q = null; let has = false;
    s = s.replace(/\\\r?\n/g, ' ');
    for (let i = 0; i < s.length; i++) {
      const c = s[i];
      if (q) { if (c === q) q = null; else if (c === '\\' && q === '"' && i + 1 < s.length) cur += s[++i]; else cur += c; continue; }
      if (c === "'" || c === '"') { q = c; has = true; continue; }
      if (c === '\\' && i + 1 < s.length) { cur += s[++i]; has = true; continue; }
      if (/\s/.test(c)) { if (cur || has) out.push(cur); cur = ''; has = false; continue; }
      cur += c; has = true;
    }
    if (q) throw new Error('A quote is not closed');
    if (cur || has) out.push(cur);
    return out;
  }
  function fromCurl(text) {
    const a = shellSplit(text.trim()); if (a[0] !== 'curl') throw new Error('The command must start with curl');
    const r = { method: '', url: '', headers: [], bodyType: 'none', body: '', authType: 'none' }; let user = null;
    for (let i = 1; i < a.length; i++) {
      const t = a[i]; const nx = () => a[++i];
      if (t === '-X' || t === '--request') r.method = (nx() || '').toUpperCase();
      else if (t === '-H' || t === '--header') { const v = nx() || ''; const j = v.indexOf(':'); if (j > 0) r.headers.push({ k: v.slice(0, j).trim(), v: v.slice(j + 1).trim(), on: true }); }
      else if (/^(-d|--data|--data-raw|--data-binary|--data-ascii|--data-urlencode)$/.test(t)) { r.body = r.body ? `${r.body}&${nx()}` : nx(); }
      else if (t === '-u' || t === '--user') user = nx();
      else if (t === '--url') r.url = nx();
      else if (/^(-L|--location|-s|--silent|-k|--insecure|--compressed|-i|-v|-S|--fail)$/.test(t)) continue;
      else if (/^-/.test(t)) { if (/^(-o|--output|-A|--user-agent|-e|--referer|-b|--cookie|-m|--max-time|--connect-timeout)$/.test(t)) i++; }
      else if (!r.url) r.url = t;
    }
    if (!r.url) throw new Error('No address found in the command');
    if (r.body) { const ct = (r.headers.find((x) => /^content-type$/i.test(x.k)) || {}).v || ''; r.bodyType = /json/.test(ct) || /^\s*[{[]/.test(r.body) ? 'json' : 'text'; }
    r.method = r.method || (r.body ? 'POST' : 'GET');
    if (!r.headers.length) r.headers.push({ k: '', v: '', on: true });
    r.headers = r.headers.map((x) => (SECRETH.test(x.k) ? Object.assign(x, { v: `{{${x.k.toLowerCase().replace(/[^a-z0-9]+/g, '_')}}}` }) : x));
    return { req: r, user };
  }

  function buildApi() {
    const blank = () => ({ method: 'GET', url: '', headers: [{ k: '', v: '', on: true }], bodyType: 'none', body: '', form: [{ k: '', v: '', on: true }], authType: 'none', timeout: 30 });
    let req = Object.assign(blank(), store.get('apireq', {}));
    const auth = { token: '', user: '', pass: '', keyName: 'X-Api-Key', keyValue: '', keyIn: 'header' }; // memory only
    const secrets = new Map(); // environment secret values, memory only
    let envs = store.get('apienvs', []); let envId = store.get('apienv', '');
    const saveReq = debounce(() => store.set('apireq', forSave(req)), 300); // secrets in the address or headers are saved as {{variables}}, never as values
    const env = () => envs.find((e) => e.id === envId);
    const lookup = (k, mask) => { const e = env(); if (!e) return undefined; const v = e.vars.find((x) => x.k === k && x.on !== false); if (!v) return undefined; if (v.secret) return mask ? MASK : secrets.get(`${e.id}:${k}`) ?? ''; return v.v; };
    const resolve = (s, mask) => String(s || '').replace(/\{\{\s*([\w.-]+)\s*\}\}/g, (m, k) => { const v = lookup(k, mask); return v === undefined ? m : v; });
    const unknown = (s) => [...String(s || '').matchAll(/\{\{\s*([\w.-]+)\s*\}\}/g)].map((m) => m[1]).filter((k) => lookup(k) === undefined);

    // ----- request bar -----
    const METHODS = ['GET', 'POST', 'PUT', 'PATCH', 'DELETE', 'HEAD', 'OPTIONS'];
    const methodSel = select(METHODS.map((m) => [m, m]), req.method, { 'aria-label': 'Method', class: 'tbx-sel tbx-method', onchange: (e) => { req.method = e.target.value; saveReq(); } });
    const urlIn = input({ value: req.url, placeholder: 'https://api.example.com/items?page={{page}}', 'aria-label': 'Request address' });
    const urlNote = h('div.small.mono.muted.tbx-resolved', { 'aria-live': 'polite' });
    const sendKey = key('Send', 'send', () => send(), '');
    const stopKey = key('Stop', 'stop', () => ctrl && ctrl.abort('stopped')); stopKey.disabled = true;
    const timeoutIn = input({ type: 'number', min: '1', max: '600', value: String(req.timeout || 30), 'aria-label': 'Time limit in seconds', oninput: (e) => { req.timeout = Number(e.target.value) || 30; saveReq(); } });
    function noteUrl() {
      const miss = [...new Set([...unknown(req.url), ...req.headers.filter((x) => x.on).flatMap((x) => unknown(x.v))])];
      urlNote.textContent = req.url ? `${miss.length ? `Unknown variables: ${miss.join(', ')}. ` : ''}Sends to: ${maskUrl(resolve(req.url, true))}` : 'Variables like {{name}} come from the chosen environment.';
    }
    urlIn.addEventListener('input', () => { req.url = urlIn.value; saveReq(); drawParams(); noteUrl(); });
    urlIn.addEventListener('keydown', (e) => { if (e.key === 'Enter') { e.preventDefault(); send(); } });

    // ----- key and value tables -----
    function kvTable(rows, change, label, opts = {}) {
      const box = h('div.tbx-kv', { role: 'group', 'aria-label': label });
      function draw() {
        box.replaceChildren(...rows.map((r, i) => {
          const sec = opts.secret && r.secret;
          const val = input({ type: sec ? 'password' : 'text', value: sec ? (opts.getSecret(r) || '') : r.v || '', placeholder: sec ? 'Secret: kept in memory only' : 'Value', 'aria-label': `${label} value ${i + 1}`, oninput: (e) => { if (sec) opts.setSecret(r, e.target.value); else r.v = e.target.value; change(); } });
          return h('div.tbx-kvrow',
            h('input.tbx-check', { type: 'checkbox', checked: r.on !== false, 'aria-label': `Use row ${i + 1}`, onchange: (e) => { r.on = e.target.checked; change(); } }),
            input({ value: r.k || '', placeholder: opts.keyHint || 'Name', 'aria-label': `${label} name ${i + 1}`, oninput: (e) => { r.k = e.target.value; change(); } }), val,
            opts.secret ? h('label.tbx-mini', h('input', { type: 'checkbox', checked: !!r.secret, onchange: (e) => { r.secret = e.target.checked; if (r.secret) { opts.setSecret(r, r.v || ''); r.v = ''; } change(); draw(); } }), 'Secret') : null,
            h('button.iconkey.small', { type: 'button', 'aria-label': `Remove row ${i + 1}`, onclick: () => { rows.splice(i, 1); if (!rows.length) rows.push({ k: '', v: '', on: true }); change(); draw(); } }, Site.ic('x', 14)));
        }), h('button.chip', { type: 'button', onclick: () => { rows.push({ k: '', v: '', on: true }); draw(); change(); } }, Site.ic('plus', 14), 'Add row'));
      }
      draw(); box.redraw = draw; return box;
    }
    // Params mirror the query part of the address.
    let params = [];
    const paramsBox = h('div');
    function drawParams() {
      const q = (req.url.split('#')[0].split('?')[1] || '');
      params = q ? q.split('&').map((p) => { const j = p.indexOf('='); return { k: j < 0 ? p : p.slice(0, j), v: j < 0 ? '' : p.slice(j + 1), on: true }; }) : [{ k: '', v: '', on: true }];
      paramsBox.replaceChildren(kvTable(params, () => {
        const base = req.url.split('#')[0].split('?')[0]; const hash = req.url.includes('#') ? `#${req.url.split('#').slice(1).join('#')}` : '';
        const qs = params.filter((p) => p.on !== false && p.k).map((p) => (p.v === '' ? p.k : `${p.k}=${p.v}`)).join('&');
        req.url = base + (qs ? `?${qs}` : '') + hash; urlIn.value = req.url; saveReq(); noteUrl();
      }, 'Query parameter'));
    }
    const headersBox = kvTable(req.headers, () => { saveReq(); noteUrl(); }, 'Header', { keyHint: 'Header name' });
    const bodyArea = area({ rows: 8, placeholder: 'Request body. {{variables}} work here too.', 'aria-label': 'Request body', oninput: (e) => { req.body = e.target.value; saveReq(); } });
    bodyArea.value = req.body;
    const formBox = kvTable(req.form, saveReq, 'Form field');
    const bodyWrap = h('div.tbx-col');
    const drawBody = () => { bodyWrap.replaceChildren(req.bodyType === 'none' ? h('div.small.muted', 'No body. GET and HEAD requests never carry one.') : req.bodyType === 'form' ? formBox : bodyArea); };
    const bodySeg = seg([['none', 'None'], ['json', 'JSON'], ['text', 'Text'], ['form', 'Form (urlencoded)']], req.bodyType, (v) => { req.bodyType = v; saveReq(); drawBody(); }, 'Body type');
    drawBody();
    // Authorization values stay in memory and are never saved.
    const authBox = h('div.tbx-col');
    function drawAuth() {
      const memo = h('p.small.muted', 'These values stay in this tab\'s memory only. They are never saved, never kept in history and never exported; a saved request keeps only the kind of authorization.');
      const f = {
        none: [h('div.small.muted', 'No authorization is added.')],
        bearer: [field('Token', input({ type: 'password', value: auth.token, placeholder: 'Token, or {{variable}}', oninput: (e) => { auth.token = e.target.value; } }))],
        basic: [field('User name', input({ value: auth.user, oninput: (e) => { auth.user = e.target.value; } })), field('Password', input({ type: 'password', value: auth.pass, oninput: (e) => { auth.pass = e.target.value; } }))],
        apikey: [field('Name', input({ value: auth.keyName, oninput: (e) => { auth.keyName = e.target.value; } })), field('Value', input({ type: 'password', value: auth.keyValue, oninput: (e) => { auth.keyValue = e.target.value; } })), seg([['header', 'As a header'], ['query', 'In the address']], auth.keyIn, (v) => { auth.keyIn = v; }, 'Where the key goes')],
      }[req.authType];
      authBox.replaceChildren(seg([['none', 'None'], ['bearer', 'Bearer token'], ['basic', 'Basic'], ['apikey', 'API key']], req.authType, (v) => { req.authType = v; saveReq(); drawAuth(); }, 'Authorization type'), ...f, memo);
    }
    drawAuth();

    // ----- environments -----
    const envBox = h('div.tbx-col');
    function drawEnv() {
      const e = env();
      const sel = select([['', 'No environment'], ...envs.map((x) => [x.id, x.name])], envId, { 'aria-label': 'Active environment', onchange: (ev) => { envId = ev.target.value; store.set('apienv', envId); drawEnv(); noteUrl(); } });
      const nameIn = input({ placeholder: 'New environment name, for example Staging', 'aria-label': 'New environment name' });
      envBox.replaceChildren(
        h('div.row', field('Active environment', sel), nameIn, key('Add', 'plus', () => { const n = nameIn.value.trim(); if (!n) return; const x = { id: uid(), name: n, vars: [{ k: '', v: '', on: true }] }; envs.push(x); envId = x.id; store.set('apienvs', envs); store.set('apienv', envId); drawEnv(); })),
        e ? kvTable(e.vars, () => { store.set('apienvs', envs.map((x) => Object.assign({}, x, { vars: x.vars.map((v) => (v.secret ? Object.assign({}, v, { v: '' }) : v)) }))); noteUrl(); }, 'Variable', { secret: true, keyHint: 'Variable name', getSecret: (r) => secrets.get(`${e.id}:${r.k}`), setSecret: (r, v) => secrets.set(`${e.id}:${r.k}`, v) }) : h('div.small.muted', 'Pick or add an environment to hold variables. Use them as {{name}} in the address, headers and body.'),
        e ? h('div.row', confirmKey('Delete this environment', 'trash', () => { envs = envs.filter((x) => x.id !== e.id); envId = ''; store.set('apienvs', envs); store.set('apienv', ''); drawEnv(); noteUrl(); })) : null,
        h('p.small.muted', 'Tick Secret for tokens and passwords: the value is kept in memory for this tab only and is shown masked. Other values are saved in this browser.'));
    }
    drawEnv();

    // ----- response -----
    const statusSeg = h('span.seg.small', { 'data-ghost': '888' }, h('span', '---'));
    const timeSeg = h('span.seg.small.amber', { 'data-ghost': '88888' }, h('span', '-----'));
    const sizeOut = h('span.small.mono.muted');
    const lamp = h('span.lamp');
    const resBody = h('div.tbx-col'); const resHeads = h('div.tbx-heads'); const resErr = h('div.tbx-err', { hidden: true, role: 'alert' });
    const headSb = listSearch('Search the response headers', 'Search the response headers', () => $$('.tbx-hrow', resHeads));
    const resTabs = miniTabs([['body', 'Body'], ['headers', 'Headers']], 'Response');
    resTabs.add('body', resBody); resTabs.add('headers', h('div.tbx-col', headSb.wrap, resHeads, h('p.small.muted', 'A browser only shows the headers a server chooses to share with other websites, so some may be missing here.')));
    resBody.append(h('div.small.muted', 'Send a request to see the answer here.'));
    let lastRes = null; let ctrl = null;

    async function send() {
      const url = resolve(req.url).trim();
      let u; try { if (!/^https?:\/\//i.test(url)) throw 0; u = new URL(url); } catch { say('api.badurl', {}, 'warning'); urlIn.focus(); return; }
      const headers = new Headers(); const skipped = [];
      for (const x of req.headers) if (x.on !== false && x.k.trim()) { try { headers.append(resolve(x.k).trim(), resolve(x.v)); } catch { skipped.push(x.k); } }
      if (req.authType === 'bearer' && auth.token) headers.set('Authorization', `Bearer ${resolve(auth.token)}`);
      if (req.authType === 'basic' && (auth.user || auth.pass)) headers.set('Authorization', `Basic ${btoa(unescape(encodeURIComponent(`${resolve(auth.user)}:${resolve(auth.pass)}`)))}`);
      if (req.authType === 'apikey' && auth.keyName) { if (auth.keyIn === 'query') u.searchParams.set(auth.keyName, resolve(auth.keyValue)); else headers.set(auth.keyName, resolve(auth.keyValue)); }
      let body;
      if (!['GET', 'HEAD'].includes(req.method)) {
        if (req.bodyType === 'json' || req.bodyType === 'text') { body = resolve(req.body); if (!headers.has('Content-Type')) headers.set('Content-Type', req.bodyType === 'json' ? 'application/json' : 'text/plain;charset=UTF-8'); }
        if (req.bodyType === 'form') body = new URLSearchParams(req.form.filter((x) => x.on !== false && x.k).map((x) => [resolve(x.k), resolve(x.v)]));
      }
      ctrl = new AbortController(); const limit = Math.max(1, req.timeout || 30);
      const timer = setTimeout(() => ctrl.abort('timeout'), limit * 1000);
      sendKey.disabled = true; stopKey.disabled = false; lamp.className = 'lamp on amber'; resErr.hidden = true;
      const t0 = performance.now(); let entry = null;
      try {
        const res = await fetch(u, { method: req.method, headers, body, signal: ctrl.signal, credentials: 'omit', redirect: 'follow', cache: 'no-store', referrerPolicy: 'no-referrer' });
        const buf = new Uint8Array(await res.arrayBuffer()); const ms = Math.round(performance.now() - t0);
        lastRes = { res, buf, ms, type: res.headers.get('content-type') || '' };
        statusSeg.firstChild.textContent = String(res.status).padStart(3, '0'); statusSeg.className = `seg small ${res.ok ? '' : 'red'}`;
        timeSeg.firstChild.textContent = String(Math.min(ms, 99999)).padStart(5, '0'); sizeOut.textContent = `${res.status} ${res.statusText} · ${fmtBytes(buf.length)} · ${ms} ms`;
        lamp.className = `lamp on${res.ok ? '' : ' red'}`;
        drawResponse(); say('api.ok', { status: res.status, ms }, res.ok ? 'check' : 'warning');
        entry = { status: res.status, ms };
      } catch (e) {
        const ms = Math.round(performance.now() - t0); lamp.className = 'lamp on red';
        statusSeg.firstChild.textContent = 'ERR'; statusSeg.className = 'seg small red'; timeSeg.firstChild.textContent = String(Math.min(ms, 99999)).padStart(5, '0');
        const why = ctrl.signal.reason === 'timeout' ? 'timeout' : ctrl.signal.reason === 'stopped' ? 'stopped' : 'blocked';
        resErr.textContent = why === 'timeout' ? `No answer within ${limit} seconds.` : why === 'stopped' ? 'You stopped the request.' : 'No response. Either the server did not answer, or it does not allow requests from other websites (CORS), so the browser held the answer back. Servers you control can allow this website, or use the desktop app, which is not limited by CORS.';
        resErr.hidden = false; sizeOut.textContent = '';
        if (why === 'timeout') say('api.timeout', { s: limit }, 'warning'); else if (why === 'blocked') say('api.fail', {}, 'warning');
        entry = { status: 0, ms };
      } finally { clearTimeout(timer); sendKey.disabled = false; stopKey.disabled = true; ctrl = null; }
      if (skipped.length) resErr.hidden = false, resErr.textContent += ` Headers the browser does not allow a page to set were left out: ${skipped.join(', ')}.`;
      addHistory(entry);
    }
    function drawResponse() {
      const { res, buf, type } = lastRes;
      resHeads.replaceChildren(...[...res.headers].map(([k, v]) => h('div.tbx-hrow', { 'data-search': `${k} ${v}` }, h('b.mono', k), h('span.mono.nolang', v))));
      headSb.api.refresh();
      const text = /image\//.test(type) ? '' : new TextDecoder().decode(buf.subarray(0, 2 * 1048576));
      let pretty = null;
      if (/json/.test(type) || /^\s*[{[]/.test(text)) { try { pretty = JSON.stringify(JSON.parse(text), null, 2); } catch { /* not JSON */ } }
      const view = pretty != null ? codeView(pretty.length > 400000 ? `${pretty.slice(0, 400000)}\n…` : pretty, 'schema') : /image\//.test(type) ? h('img.tbx-thumb', { alt: 'Response image', src: URL.createObjectURL(new Blob([buf], { type })) }) : h('pre.tbx-pre.nolang', text.length > 400000 ? `${text.slice(0, 400000)}\n…` : text || '(empty body)');
      resBody.replaceChildren(h('div.row', h('span.tag', type || 'no type'), h('span.grow'), pretty != null || text ? key('Copy', 'copy', () => copy(pretty != null ? pretty : text)) : null, key('Download', 'down', () => download(new Blob([buf], { type }), `response.${MIMEX[type.split(';')[0]] || 'bin'}`))), view);
      resTabs.pick('body');
    }

    // ----- history: masked, never holds secrets -----
    const histList = h('div.tbx-hist');
    const histSb = listSearch('Search request history', 'Search request history', () => $$('.tbx-hrow', histList));
    const masked = (r) => ({ method: r.method, url: maskUrl(r.url), headers: r.headers.filter((x) => x.k).map((x) => ({ k: x.k, v: SECRETH.test(x.k) && !/^\{\{.*\}\}$/.test(x.v.trim()) ? MASK : x.v, on: x.on !== false })), bodyType: r.bodyType, body: r.body.length < 20000 ? r.body : '', form: r.form.map((x) => ({ k: x.k, v: SECRETH.test(x.k) ? MASK : x.v, on: x.on !== false })), authType: r.authType, timeout: r.timeout });
    function addHistory(res) {
      const hist = store.get('apihist', []);
      hist.unshift(Object.assign({ id: uid(), at: Date.now() }, masked(req), res));
      store.set('apihist', hist.slice(0, 100)); drawHist();
    }
    function load(r, note) {
      req = Object.assign(blank(), JSON.parse(JSON.stringify(r)));
      req.headers = req.headers.length ? req.headers : [{ k: '', v: '', on: true }];
      req.headers.forEach((x) => { if (x.v === MASK) x.v = ''; }); req.form = (req.form && req.form.length ? req.form : [{ k: '', v: '', on: true }]); req.form.forEach((x) => { if (x.v === MASK) x.v = ''; });
      req.url = req.url.split(MASK).join('');
      methodSel.value = req.method; urlIn.value = req.url; bodyArea.value = req.body; bodySeg.setValue(req.bodyType);
      rebuild(); drawParams(); drawBody(); drawAuth(); noteUrl(); saveReq(); reqTabs.pick('params');
      if (note) Site.toast(note, 'info');
    }
    function rebuild() { headersHost.replaceChildren(kvTable(req.headers, () => { saveReq(); noteUrl(); }, 'Header', { keyHint: 'Header name' })); }
    function drawHist() {
      const hist = store.get('apihist', []);
      histList.replaceChildren(...(hist.length ? hist.map((x) => h('div.tbx-hrow', { 'data-search': `${x.method} ${x.url} ${x.status}` },
        h(`span.tag${x.status >= 200 && x.status < 400 ? '.ok' : '.err'}`, x.status || 'ERR'), h('b.mono', x.method), h('span.mono.tbx-ellip.nolang', x.url), h('span.small.mono.muted', `${x.ms} ms · ${new Date(x.at).toLocaleString()}`), h('span.grow'),
        key('Load', 'undo', () => load(x, 'Loaded from history. Masked values need typing again.')))) : [h('div.small.muted', 'Requests you send are listed here. Authorization and other secret headers are masked.')]));
      histSb.api.refresh();
    }

    // ----- collections -----
    let cols = store.get('apicols', []);
    const saveCols = () => store.set('apicols', cols);
    const colList = h('div.tbx-hist');
    const colSb = listSearch('Search saved requests', 'Search saved requests', () => $$('.tbx-hrow', colList));
    const reqName = input({ placeholder: 'Request name, for example List items', 'aria-label': 'Request name' });
    const colName = input({ placeholder: 'Collection name, for example My API', 'aria-label': 'Collection name' });
    const forSave = (r) => { const m = masked(r); m.headers = m.headers.map((x) => (x.v === MASK ? Object.assign(x, { v: `{{${x.k.toLowerCase().replace(/[^a-z0-9]+/g, '_')}}}` }) : x)); m.url = m.url.split(MASK).join('{{secret}}'); return m; };
    function saveToCol() {
      const cn = colName.value.trim() || 'My requests'; const rn = reqName.value.trim() || `${req.method} ${req.url || 'request'}`.slice(0, 80);
      let c = cols.find((x) => x.name === cn); if (!c) { c = { id: uid(), name: cn, items: [] }; cols.push(c); }
      c.items.push({ id: uid(), name: rn, req: forSave(req) }); saveCols(); drawCols(); say('api.saved', { name: cn }, 'check');
    }
    function postman(c) {
      return { info: { name: c.name, schema: 'https://schema.getpostman.com/json/collection/v2.1.0/collection.json' }, item: c.items.map((it) => ({ name: it.name, request: Object.assign({ method: it.req.method, header: it.req.headers.filter((x) => x.k).map((x) => Object.assign({ key: x.k, value: x.v }, x.on === false ? { disabled: true } : {})), url: { raw: it.req.url } },
        it.req.bodyType === 'json' || it.req.bodyType === 'text' ? { body: { mode: 'raw', raw: it.req.body, options: { raw: { language: it.req.bodyType === 'json' ? 'json' : 'text' } } } } : it.req.bodyType === 'form' ? { body: { mode: 'urlencoded', urlencoded: it.req.form.filter((x) => x.k).map((x) => ({ key: x.k, value: x.v })) } } : {},
        it.req.authType !== 'none' ? { auth: { type: it.req.authType } } : {}) })) };
    }
    function importPostman(j) {
      if (!j || !Array.isArray(j.item)) throw new Error('This is not a Postman collection (no item list)');
      const items = [];
      (function walk(list, prefix) {
        for (const it of list) {
          if (Array.isArray(it.item)) { walk(it.item, `${prefix}${it.name || 'Folder'} / `); continue; }
          const r = it.request || {}; if (typeof r === 'string') { items.push({ id: uid(), name: prefix + (it.name || r), req: Object.assign(blank(), { url: r }) }); continue; }
          const b = r.body || {}; const at = r.auth && r.auth.type;
          const req2 = Object.assign(blank(), {
            method: (r.method || 'GET').toUpperCase(), url: typeof r.url === 'string' ? r.url : (r.url && r.url.raw) || '',
            headers: (r.header || []).map((x) => ({ k: x.key, v: SECRETH.test(x.key || '') ? `{{${String(x.key).toLowerCase().replace(/[^a-z0-9]+/g, '_')}}}` : x.value, on: !x.disabled })),
            bodyType: b.mode === 'raw' ? (b.options && b.options.raw && b.options.raw.language === 'json' ? 'json' : /^\s*[{[]/.test(b.raw || '') ? 'json' : 'text') : b.mode === 'urlencoded' ? 'form' : 'none',
            body: b.mode === 'raw' ? b.raw || '' : '', form: b.mode === 'urlencoded' ? (b.urlencoded || []).map((x) => ({ k: x.key, v: x.value, on: !x.disabled })) : [{ k: '', v: '', on: true }],
            authType: ['bearer', 'basic', 'apikey'].includes(at) ? at : 'none',
          });
          if (!req2.headers.length) req2.headers.push({ k: '', v: '', on: true });
          items.push({ id: uid(), name: prefix + (it.name || req2.url), req: req2 });
        }
      })(j.item, '');
      const c = { id: uid(), name: (j.info && j.info.name) || 'Imported collection', items }; cols.push(c); saveCols(); drawCols();
      say('api.imported', { n: items.length }, 'check');
    }
    const importIn = h('input', { type: 'file', accept: '.json,application/json', hidden: true, onchange: async (e) => { const f = e.target.files[0]; e.target.value = ''; if (!f) return; try { importPostman(JSON.parse(await f.text())); } catch (er) { say('api.importfail', { why: er.message }, 'warning'); } } });
    const curlIn = area({ rows: 3, placeholder: 'Paste a curl command to load it as a request.', 'aria-label': 'curl command' });
    function drawCols() {
      colList.replaceChildren(...(cols.length ? cols.flatMap((c) => [
        h('div.tbx-ihead.row', h('b', c.name), h('span.small.muted', `${c.items.length} requests`), h('span.grow'), key('Export', 'down', () => download(`${JSON.stringify(postman(c), null, 2)}\n`, `${c.name.replace(/[^\w.-]+/g, '-')}.postman_collection.json`, 'application/json')),
          confirmKey('Delete', 'trash', () => { cols = cols.filter((x) => x !== c); saveCols(); drawCols(); })),
        ...c.items.map((it) => h('div.tbx-hrow', { 'data-search': `${c.name} ${it.name} ${it.req.method} ${it.req.url}` }, h('b.mono', it.req.method), h('span', it.name), h('span.mono.muted.tbx-ellip.nolang', it.req.url), h('span.grow'),
          key('Load', 'undo', () => load(it.req)), h('button.iconkey.small', { type: 'button', 'aria-label': `Delete ${it.name}`, onclick: () => { c.items = c.items.filter((x) => x !== it); saveCols(); drawCols(); } }, Site.ic('x', 14))))]) : [h('div.small.muted', 'No saved requests yet. Save the current request, or import a Postman collection.')]));
      colSb.api.refresh();
    }

    // ----- code snippets (secrets stay as variable names) -----
    const codeLang = { v: 'curl' };
    const codeOut = h('div');
    function snippet() {
      const hs = req.headers.filter((x) => x.on !== false && x.k).map((x) => [x.k, SECRETH.test(x.k) && !/\{\{/.test(x.v) ? `{{${x.k.toLowerCase().replace(/[^a-z0-9]+/g, '_')}}}` : x.v]);
      if (req.authType === 'bearer') hs.push(['Authorization', 'Bearer {{token}}']);
      if (req.authType === 'basic') hs.push(['Authorization', 'Basic {{basic_credentials}}']);
      if (req.authType === 'apikey' && auth.keyIn === 'header') hs.push([auth.keyName || 'X-Api-Key', '{{api_key}}']);
      const body = ['GET', 'HEAD'].includes(req.method) || req.bodyType === 'none' ? null : req.bodyType === 'form' ? req.form.filter((x) => x.on !== false && x.k).map((x) => `${encodeURIComponent(x.k)}=${encodeURIComponent(x.v)}`).join('&') : req.body;
      if (body != null && req.bodyType === 'form' && !hs.some((x) => /^content-type$/i.test(x[0]))) hs.push(['Content-Type', 'application/x-www-form-urlencoded']);
      if (body != null && req.bodyType === 'json' && !hs.some((x) => /^content-type$/i.test(x[0]))) hs.push(['Content-Type', 'application/json']);
      const url = maskUrl(req.url).split(MASK).join('{{secret}}') + (req.authType === 'apikey' && auth.keyIn === 'query' ? `${req.url.includes('?') ? '&' : '?'}${auth.keyName}={{api_key}}` : '');
      const sq = (s) => `'${String(s).replace(/'/g, "'\\''")}'`;
      if (codeLang.v === 'curl') return [`curl -X ${req.method} ${sq(url)}`, ...hs.map(([k, v]) => `  -H ${sq(`${k}: ${v}`)}`), ...(body != null ? [`  --data-raw ${sq(body)}`] : [])].join(' \\\n');
      if (codeLang.v === 'fetch') return `const res = await fetch(${JSON.stringify(url)}, {\n  method: ${JSON.stringify(req.method)},\n  headers: ${JSON.stringify(Object.fromEntries(hs), null, 2).replace(/\n/g, '\n  ')},${body != null ? `\n  body: ${JSON.stringify(body)},` : ''}\n});\nconsole.log(res.status, await res.text());`;
      return `import requests\n\nres = requests.request(\n    ${JSON.stringify(req.method)},\n    ${JSON.stringify(url)},\n    headers=${JSON.stringify(Object.fromEntries(hs))},${body != null ? `\n    data=${JSON.stringify(body)},` : ''}\n    timeout=${req.timeout || 30},\n)\nprint(res.status_code, res.text)`;
    }
    function drawCode() { const s = snippet(); codeOut.replaceChildren(h('pre.tbx-pre.nolang', s), h('div.row', key('Copy', 'copy', () => copy(s)), h('span.small.muted', 'Secret values are written as {{variable}} names, never as their real values.'))); }

    // ----- layout -----
    const headersHost = h('div', headersBox);
    const reqTabs = miniTabs([['params', 'Params'], ['headers', 'Headers'], ['body', 'Body'], ['auth', 'Auth'], ['env', 'Environments'], ['history', 'History'], ['collections', 'Collections'], ['code', 'Code']], 'Request', (id) => { if (id === 'code') drawCode(); });
    reqTabs.add('params', paramsBox);
    reqTabs.add('headers', h('div.tbx-col', headersHost, h('p.small.muted', 'Some headers, like Host, Cookie and User-Agent, cannot be set by a web page; the browser drops them.')));
    reqTabs.add('body', h('div.tbx-col', bodySeg, bodyWrap));
    reqTabs.add('auth', authBox);
    reqTabs.add('env', envBox);
    reqTabs.add('history', h('div.tbx-col', histSb.wrap, histList, h('div.row', confirmKey('Clear history', 'trash', () => { store.set('apihist', []); drawHist(); say('hist.clear', {}, 'check'); }))));
    reqTabs.add('collections', h('div.tbx-col', h('div.row', reqName, colName, key('Save request', 'plus', saveToCol)), h('div.row', key('Import Postman collection', 'up', () => importIn.click()), importIn),
      h('details.tbx-fold', h('summary', 'Import a curl command'), h('div.tbx-col', curlIn, h('div.row', key('Load the command', 'undo', () => { try { const { req: r, user } = fromCurl(curlIn.value); load(r); if (user) { req.authType = 'basic'; const j = user.indexOf(':'); auth.user = j < 0 ? user : user.slice(0, j); auth.pass = j < 0 ? '' : user.slice(j + 1); drawAuth(); } } catch (er) { say('api.importfail', { why: er.message }, 'warning'); } })))),
      colSb.wrap, colList));
    reqTabs.add('code', h('div.tbx-col', seg([['curl', 'cURL'], ['fetch', 'JavaScript fetch'], ['python', 'Python requests']], 'curl', (v) => { codeLang.v = v; drawCode(); }, 'Snippet language'), codeOut));
    const el = h('section.tbx-tool', { id: 'tool-api', 'data-tool': 'api', 'aria-label': 'API requests' },
      head('API requests', 'Builds and sends HTTP requests from this browser: method, address, query parameters, headers, body and authorization, with environments of {{variables}}, a history and saved collections that export and import as Postman v2.1. The browser enforces cross-origin rules (CORS): a server only answers this page if it allows requests from other websites. Tokens and passwords are kept in memory only, and history masks the Authorization header and other secret values.'),
      h('div.tbx-warnbar', Site.ic('warning', 16), h('span', 'Requests go straight from your browser to the address you enter. Many APIs refuse requests from other websites (CORS); the desktop app has no such limit.')),
      h('div.tbx-reqbar', methodSel, urlIn, sendKey, stopKey), urlNote,
      h('div.row.small', field('Time limit (seconds)', timeoutIn)),
      reqTabs.strip, reqTabs.body,
      h('div.tbx-resbar', lamp, h('div', h('div.small.mono.muted', 'STATUS'), statusSeg), h('div', h('div.small.mono.muted', 'MS'), timeSeg), sizeOut), resErr,
      resTabs.strip, resTabs.body);
    drawParams(); noteUrl(); drawHist(); drawCols();
    el._menu = () => [{ t: 'Send the request', icon: 'bolt', shortcut: ['Enter'], run: send }, { t: 'Copy as cURL', icon: 'copy', run: () => { const c = codeLang.v; codeLang.v = 'curl'; copy(snippet()); codeLang.v = c; } }];
    return el;
  }

  // ======================================================================
  // Tool 5: server setup builder (docker-compose.yml and docker run)
  // ======================================================================
  function buildServer() {
    const tzHere = (() => { try { return Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC'; } catch { return 'UTC'; } })();
    // The web app's own defaults: port 8740 and a data folder (see the server's web entry).
    const DEF = { name: 'material-aws-nuke', image: 'ghcr.io/ding-ding-projects/material-aws-nuke-server', tag: 'latest', port: 8740, localOnly: false, folder: './material-aws-nuke-data', tz: tzHere, restart: 'unless-stopped', secure: false, mem: '', shell: 'bash' };
    let st = Object.assign({}, DEF, store.get('srv', {}));
    const undo = undoStack((s) => { st = s; fill(); gen(false); });
    const F = {};
    const inp = (k, attrs) => { F[k] = input(Object.assign({ value: String(st[k]), oninput: (e) => { st[k] = attrs && attrs.type === 'number' ? Number(e.target.value) : e.target.value.trim(); gen(true); } }, attrs)); return F[k]; };
    const zones = (() => { try { return Intl.supportedValuesOf('timeZone'); } catch { return ['UTC', 'Europe/London', 'America/New_York', 'America/Toronto', 'Asia/Hong_Kong']; } })();
    const tzList = h('datalist', { id: 'tbx-tzlist' }, zones.map((z) => h('option', { value: z })));
    const rules = {
      name: (v) => (/^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,62}$/.test(v) ? '' : 'Container name: letters, digits, dot, dash or underscore, starting with a letter or digit'),
      image: (v) => (/^[a-z0-9]+([._/-][a-z0-9]+)*(:\d+)?(\/[a-z0-9]+([._-][a-z0-9]+)*)*$/.test(v) ? '' : 'Image: lower-case letters, digits, dots, dashes and slashes, like ghcr.io/owner/name'),
      tag: (v) => (/^[A-Za-z0-9_][A-Za-z0-9_.-]{0,127}$/.test(v) ? '' : 'Tag: letters, digits, dot, dash or underscore, like latest or 1.2.0'),
      port: (v) => (Number.isInteger(v) && v >= 1 && v <= 65535 ? '' : 'Port: a whole number from 1 to 65535'),
      folder: (v) => (v && !/['"`$;&|<>\n\r]/.test(v) ? '' : 'Data folder: a path without quotes, $, ;, &, | or angle brackets'),
      tz: (v) => { try { if (!/^[A-Za-z0-9_+\-/]+$/.test(v)) throw 0; new Intl.DateTimeFormat('en', { timeZone: v }); return ''; } catch { return 'Time zone: a name like Europe/London or America/Toronto'; } },
      mem: (v) => (!v || /^\d+(\.\d+)?[bkmg]$/i.test(v) ? '' : 'Memory limit: blank, or a number with b, k, m or g, like 512m'),
    };
    const errs = h('ul.tbx-errs', { 'aria-live': 'polite' });
    const outCompose = h('div'); const outRun = h('div');
    const outTabs = miniTabs([['compose', 'docker-compose.yml'], ['run', 'docker run']], 'Server setup output');
    outTabs.add('compose', outCompose); outTabs.add('run', outRun);
    const shellSeg = seg([['bash', 'macOS and Linux'], ['ps', 'PowerShell'], ['cmd', 'Command Prompt']], st.shell, (v) => { st.shell = v; gen(true); }, 'Shell');
    const after = h('ol.tbx-steps');
    function check() {
      const list = Object.entries(rules).map(([k, fn]) => [k, fn(st[k])]).filter(([, m]) => m);
      Object.keys(rules).forEach((k) => F[k] && F[k].setAttribute('aria-invalid', String(list.some(([x]) => x === k))));
      errs.replaceChildren(...list.map(([, m]) => h('li', m)));
      return list;
    }
    const isAbs = (p) => /^(\/|[A-Za-z]:[\\/]|\\\\)/.test(p);
    function hostPath(shell) {
      const p = st.folder;
      if (p.startsWith('~/')) return shell === 'cmd' ? `%USERPROFILE%\\${p.slice(2).replace(/\//g, '\\')}` : `$HOME/${p.slice(2)}`;
      if (isAbs(p)) return p;
      const rel = p.replace(/^\.[\\/]/, '');
      return shell === 'bash' ? `$(pwd)/${rel}` : shell === 'ps' ? `\${PWD}/${rel}` : `%cd%\\${rel.replace(/\//g, '\\')}`;
    }
    const portMap = () => `${st.localOnly ? '127.0.0.1:' : ''}${st.port}:8740`;
    function compose() {
      const svc = st.name.toLowerCase().replace(/[^a-z0-9_-]+/g, '-');
      return [
        '# docker-compose.yml for the Material aws-nuke web app',
        '# Made with the Toolbox on the Material aws-nuke website. Start it with: docker compose up -d',
        'services:',
        `  ${svc}:`,
        `    image: ${st.image}:${st.tag}`,
        `    container_name: ${st.name}`,
        `    restart: ${st.restart === 'no' ? '"no"' : st.restart}`,
        '    ports:',
        `      - "${portMap()}"`,
        '    environment:',
        '      DATA_DIR: /data',
        `      TZ: "${st.tz}"`,
        ...(st.secure ? ['      SECURE_COOKIES: "1"'] : []),
        '    volumes:',
        '      # Holds the owner account and the AWS sign-in the app saves. Keep it private and back it up.',
        `      - '${st.folder.replace(/'/g, "''")}:/data'`,
        ...(st.mem ? [`    mem_limit: ${st.mem.toLowerCase()}`] : []),
        '',
      ].join('\n');
    }
    function run() {
      const cont = { bash: ' \\', ps: ' `', cmd: ' ^' }[st.shell];
      const q = (s) => `"${s}"`;
      const parts = ['docker run -d', `--name ${st.name}`, `--restart ${st.restart}`, `-p ${portMap()}`, '-e DATA_DIR=/data', `-e TZ=${st.tz}`, ...(st.secure ? ['-e SECURE_COOKIES=1'] : []), `-v ${q(`${hostPath(st.shell)}:/data`)}`, ...(st.mem ? [`--memory ${st.mem.toLowerCase()}`] : []), `${st.image}:${st.tag}`];
      return `${parts.map((p, i) => (i ? `  ${p}` : p)).join(`${cont}\n`)}\n`;
    }
    const files = () => ({ compose: ['docker-compose.yml', compose(), 'application/yaml'], run: st.shell === 'bash' ? ['run-material-aws-nuke.sh', `#!/bin/sh\n${run()}`, 'text/x-shellscript'] : st.shell === 'ps' ? ['run-material-aws-nuke.ps1', run(), 'text/plain'] : ['run-material-aws-nuke.cmd', `@echo off\r\n${run().replace(/\n/g, '\r\n')}`, 'text/plain'] });
    function gen(record) {
      store.set('srv', st);
      if (record) pushUndo();
      const bad = check();
      const block = (txt) => (bad.length ? h('div.tbx-err', 'Fix the settings marked above to see the result.') : h('pre.tbx-pre.tbx-out.nolang', txt));
      outCompose.replaceChildren(block(compose()));
      outRun.replaceChildren(shellSeg, block(run()));
      const addr = `http://${st.localOnly ? 'localhost' : 'localhost (or this computer\'s network address)'}:${st.port}`;
      after.replaceChildren(
        h('li', 'Install Docker, then save docker-compose.yml in an empty folder.'),
        h('li', h('span', 'In that folder run '), h('code', 'docker compose up -d'), h('span', ', or paste the docker run command instead.')),
        h('li', `Open ${addr}. The first person to open it creates the owner account, so open it yourself straight away.`),
        h('li', st.localOnly ? 'Only this computer can reach it. Put an HTTPS proxy in front before sharing it on a network.' : 'Anyone on your network can reach it. Use HTTPS (and switch on the HTTPS setting) before it leaves your own network.'));
    }
    const pushUndo = debounce(() => undo.push(Object.assign({}, st)), 400);
    function fill() {
      for (const k of Object.keys(F)) F[k].value = String(st[k]);
      levers.local.querySelector('input').checked = st.localOnly; levers.secure.querySelector('input').checked = st.secure;
      restartSeg.setValue(st.restart); shellSeg.setValue(st.shell);
    }
    const levers = {
      local: Site.lever('Only this computer can open it', st.localOnly, (v) => { st.localOnly = v; gen(true); }),
      secure: Site.lever('Behind HTTPS (secure cookies)', st.secure, (v) => { st.secure = v; gen(true); }),
    };
    const restartSeg = seg([['unless-stopped', 'Unless stopped'], ['always', 'Always'], ['on-failure', 'On failure'], ['no', 'Never']], st.restart, (v) => { st.restart = v; gen(true); }, 'Restart policy');
    const PRESETS = [
      ['Start from defaults', 'Sets every field back to the web app\'s own defaults: name material-aws-nuke, port 8740, data folder ./material-aws-nuke-data, restart unless stopped, open to your network, no HTTPS setting, no memory limit, and this browser\'s time zone.', () => Object.assign({}, DEF)],
      ['Only this computer', 'Sets the port to listen on 127.0.0.1 only, so other computers cannot reach it. Changes nothing else.', () => Object.assign({}, st, { localOnly: true })],
      ['Behind an HTTPS proxy', 'Listens on 127.0.0.1 only and switches on secure cookies, for a proxy such as Caddy or nginx that adds HTTPS in front. Changes nothing else.', () => Object.assign({}, st, { localOnly: true, secure: true })],
      ['Always running', 'Sets the restart policy to Always, so Docker starts it again after a reboot or a crash. Changes nothing else.', () => Object.assign({}, st, { restart: 'always' })],
    ];
    const presetBox = h('div.tbx-presets', PRESETS.map(([n, d, fn]) => h('div.tbx-preset', h('b', n), h('span.small.muted', d), key('Apply', 'check', () => { undo.push(Object.assign({}, st)); st = fn(); fill(); gen(false); undo.push(Object.assign({}, st)); say('srv.preset', { name: n }, 'check'); }))));
    function out(kind, act) {
      if (check().length) { say('srv.invalid', { why: errs.firstChild.textContent }, 'warning'); return; }
      const [n, txt, mime] = files()[kind]; if (act === 'copy') copy(txt); else download(txt, n, mime);
    }
    const [ii, ix] = infoFor('Data folder', 'The folder on your computer that is mounted at /data inside the container. The web app keeps its owner account, settings and the AWS sign-in you save in it, so keep it private and back it up. A relative path like ./material-aws-nuke-data sits beside docker-compose.yml.');
    const [hi, hx] = infoFor('HTTPS', 'Switch on only when a proxy in front adds HTTPS. The app then marks its sign-in cookies as secure, and a browser will not send them over plain http.');
    const el = h('section.tbx-tool', { id: 'tool-server', 'data-tool': 'server', 'aria-label': 'Server setup' },
      head('Server setup', 'A guided form that writes the files to run the Material aws-nuke web app on your own computer or server with Docker: a docker-compose.yml and the same thing as one docker run command for macOS and Linux, PowerShell or Command Prompt. Every change shows at once in the preview. The website does not check whether the image has been published yet; the Download page lists what is published.'),
      h('div.tbx-io',
        h('div.tbx-col',
          h('fieldset.tbx-fs', h('legend', '1. Container'), field('Container name', inp('name', { 'aria-label': 'Container name' })), h('div.row', field('Image', inp('image', { 'aria-label': 'Image' })), field('Tag', inp('tag', { 'aria-label': 'Tag', size: 10 })))),
          h('fieldset.tbx-fs', h('legend', '2. Network'), field('Port on this computer', inp('port', { type: 'number', min: '1', max: '65535', 'aria-label': 'Port' }), 'The app listens on 8740 inside the container.'), levers.local, h('div.row', levers.secure, hi), hx),
          h('fieldset.tbx-fs', h('legend', '3. Data and time'), h('div.row', h('span.tbx-flabel', 'Data folder for the AWS sign-in', ii)), inp('folder', { 'aria-label': 'Data folder' }), ix, field('Time zone', inp('tz', { list: 'tbx-tzlist', 'aria-label': 'Time zone' }), 'Used for the times shown in run logs.'), tzList),
          h('fieldset.tbx-fs', h('legend', '4. Running'), h('span.tbx-flabel', 'Restart policy'), restartSeg, field('Memory limit (optional)', inp('mem', { placeholder: 'For example 512m', 'aria-label': 'Memory limit' }))),
          errs),
        h('div.tbx-col', h('span.eyebrow', 'Live preview'), outTabs.strip, outTabs.body,
          h('div.row', key('Copy', 'copy', () => out(outTabs.cur, 'copy')), key('Download', 'down', () => out(outTabs.cur, 'download')), key('Undo', 'undo', () => undo.undo()), key('Redo', 'redo', () => undo.redo())),
          h('span.eyebrow', 'Then'), after)),
      h('details.tbx-fold', h('summary', 'Presets'), h('div.tbx-col', h('p.small.muted', 'Each preset says exactly what it changes. Undo puts the form back.'), presetBox)));
    undo.push(Object.assign({}, st)); gen(false);
    el._menu = () => [{ t: 'Copy docker-compose.yml', icon: 'copy', run: () => out('compose', 'copy') }, { t: 'Copy the docker run command', icon: 'copy', run: () => out('run', 'copy') }, { t: 'Start from defaults', icon: 'history', run: () => { undo.push(Object.assign({}, st)); st = Object.assign({}, DEF); fill(); gen(false); undo.push(Object.assign({}, st)); say('srv.preset', { name: 'Start from defaults' }); } }];
    return el;
  }

  // ======================================================================
  // Tool 6: notes with a rich text editor
  // ======================================================================
  // Paste and load cleaning: keeps a short list of tags, drops every style and script.
  const KEEP = { P: 'p', H1: 'h1', H2: 'h2', H3: 'h3', B: 'strong', STRONG: 'strong', I: 'em', EM: 'em', U: 'u', S: 's', STRIKE: 's', DEL: 's', UL: 'ul', OL: 'ol', LI: 'li', A: 'a', CODE: 'code', PRE: 'pre', BLOCKQUOTE: 'blockquote', BR: 'br', DIV: 'p', H4: 'h3', H5: 'h3', H6: 'h3', TT: 'code', KBD: 'code' };
  const DROP = new Set(['SCRIPT', 'STYLE', 'TEMPLATE', 'IFRAME', 'OBJECT', 'EMBED', 'SVG', 'MATH', 'HEAD', 'TITLE', 'META', 'LINK', 'NOSCRIPT', 'FORM', 'INPUT', 'BUTTON', 'SELECT', 'TEXTAREA', 'CANVAS', 'VIDEO', 'AUDIO', 'IMG']);
  const safeHref = (u) => { const s = String(u || '').trim(); return /^(https?:\/\/|mailto:)/i.test(s) && !/[\s<>"]/.test(s) ? s : ''; };
  function clean(html) {
    const doc = new DOMParser().parseFromString(`<body>${html}</body>`, 'text/html');
    const out = document.createDocumentFragment();
    const blocks = new Set(['p', 'h1', 'h2', 'h3', 'ul', 'ol', 'pre', 'blockquote']);
    (function walk(src, dst, inPre) {
      for (const n of Array.from(src.childNodes)) {
        if (n.nodeType === 3) { dst.append(document.createTextNode(inPre ? n.nodeValue : n.nodeValue.replace(/[\t\n\r ]+/g, ' '))); continue; }
        if (n.nodeType !== 1 || DROP.has(n.tagName)) continue;
        const t = KEEP[n.tagName];
        if (!t) { walk(n, dst, inPre); continue; } // unknown tag: keep its text only
        // A div that holds blocks is only a wrapper: keep its children, drop the div.
        if (n.tagName === 'DIV' && n.querySelector('p,div,h1,h2,h3,h4,h5,h6,ul,ol,pre,blockquote,table,li')) { walk(n, dst, inPre); continue; }
        // Keep blocks out of inline parents and lists out of nothing odd.
        if (blocks.has(t) && dst.nodeType === 1 && !['blockquote', 'li'].includes(dst.localName) && dst !== out && dst.localName !== 'body') { walk(n, dst, inPre); if (t !== 'ul' && t !== 'ol') dst.append(document.createElement('br')); continue; }
        if (t === 'li' && !(dst.localName === 'ul' || dst.localName === 'ol')) { const p = document.createElement('p'); walk(n, p, inPre); dst.append(p); continue; }
        const e = document.createElement(t);
        if (t === 'a') { const href = safeHref(n.getAttribute('href')); if (!href) { walk(n, dst, inPre); continue; } e.setAttribute('href', href); e.setAttribute('rel', 'noopener noreferrer'); e.setAttribute('target', '_blank'); }
        walk(n, e, inPre || t === 'pre');
        if (t !== 'br' && !e.textContent.trim() && !e.querySelector('br') && t !== 'li') continue; // empty wrappers from office apps
        dst.append(e);
      }
    })(doc.body, out, false);
    const box = document.createElement('div'); box.append(out);
    return box.innerHTML.replace(/(<br>\s*){3,}/g, '<br><br>');
  }
  const escHtml = (s) => s.replace(/[&<>"]/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' })[c]);
  // Turns the editor's small set of tags into Markdown.
  function toMarkdown(root) {
    const inl = (n) => Array.from(n.childNodes).map((c) => {
      if (c.nodeType === 3) return c.nodeValue.replace(/([*_`[\]\\])/g, '\\$1');
      if (c.nodeType !== 1) return '';
      const x = inl(c);
      switch (c.localName) {
        case 'strong': case 'b': return x.trim() ? `**${x}**` : x;
        case 'em': case 'i': return x.trim() ? `*${x}*` : x;
        case 's': return x.trim() ? `~~${x}~~` : x;
        case 'code': return `\`${c.textContent}\``;
        case 'a': return `[${x}](${c.getAttribute('href') || ''})`;
        case 'br': return '  \n';
        default: return x;
      }
    }).join('');
    const out = [];
    const block = (n, depth) => {
      for (const c of Array.from(n.childNodes)) {
        if (c.nodeType === 3) { if (c.nodeValue.trim()) out.push(c.nodeValue.trim()); continue; }
        if (c.nodeType !== 1) continue;
        const tag = c.localName;
        if (/^h[1-3]$/.test(tag)) out.push(`${'#'.repeat(Number(tag[1]))} ${inl(c).trim()}`);
        else if (tag === 'pre') out.push(`\`\`\`\n${c.textContent.replace(/\n$/, '')}\n\`\`\``);
        else if (tag === 'blockquote') { const sub = toMarkdown(c); out.push(sub.split('\n').map((l) => `> ${l}`).join('\n')); }
        else if (tag === 'ul' || tag === 'ol') {
          let i = 1; const lines = [];
          for (const li of Array.from(c.children)) {
            const nested = Array.from(li.children).filter((k) => k.localName === 'ul' || k.localName === 'ol');
            const own = li.cloneNode(true); own.querySelectorAll('ul,ol').forEach((k) => k.remove());
            lines.push(`${'  '.repeat(depth)}${tag === 'ol' ? `${i++}.` : '-'} ${inl(own).trim()}`);
            for (const k of nested) { const save = out.length; block(h('div', k.cloneNode(true)), depth + 1); lines.push(...out.splice(save)); }
          }
          out.push(lines.join('\n'));
        } else if (tag === 'br') continue;
        else if (tag === 'p' || tag === 'div') { const t = inl(c).trim(); if (t) out.push(t); }
        else { const t = inl(c).trim(); if (t) out.push(t); }
      }
    };
    block(root, 0);
    return out.join('\n\n');
  }

  function buildNotes() {
    const now = () => new Date().toISOString();
    let notes = (store.get('notes', []) || []).filter((n) => n && n.id).map((n) => ({ id: String(n.id), title: String(n.title || ''), html: clean(String(n.html || '')), at: n.at || now() }));
    let curId = store.get('noteCur', '');
    const saveAll = debounce(() => { store.set('notes', notes); store.set('noteCur', curId); }, 300);
    const cur = () => notes.find((n) => n.id === curId);
    const listBox = h('div.tbx-notelist', { role: 'list', 'aria-label': 'Your notes' });
    const nameOf = (n) => n.title.trim() || 'Untitled note';
    const title = input({ placeholder: 'Note title', 'aria-label': 'Note title', oninput: () => { const n = cur(); if (!n) return; n.title = title.value; n.at = now(); saveAll(); drawList(); } });
    const ed = h('div.tbx-ed', { contenteditable: 'true', role: 'textbox', 'aria-multiline': 'true', 'aria-label': 'Note text', spellcheck: 'true', 'data-placeholder': 'Start typing. Use the keys above for headings, lists, links and code. Notes stay in this browser only.' });
    const count = h('span.tbx-count', { 'aria-live': 'polite' });
    const blank = () => { const empty = !ed.textContent.trim() && !ed.querySelector('li,pre,blockquote,h1,h2,h3'); ed.classList.toggle('blank', empty); return empty; };
    const plain = () => (ed.innerText != null ? ed.innerText : ed.textContent);
    const tally = () => { const t = plain(); const words = (t.match(/\S+/g) || []).length; count.textContent = `${words} ${words === 1 ? 'word' : 'words'} · ${t.trim().length} characters`; };
    const exec = (cmd, val) => { ed.focus(); try { document.execCommand(cmd, false, val); } catch { /* old browser */ } changed(); };
    function changed() { const n = cur(); if (!n) return; blank(); tally(); n.html = ed.innerHTML; n.at = now(); saveAll(); drawListSoon(); state(); }
    // ---- Toolbar ----
    const TB = [
      ['bold', 'Bold', 'B', () => exec('bold'), 'Ctrl+B'], ['italic', 'Italic', 'I', () => exec('italic'), 'Ctrl+I'], ['underline', 'Underline', 'U', () => exec('underline'), 'Ctrl+U'], ['strikeThrough', 'Strike through', 'S', () => exec('strikeThrough')],
      '|', ['h1', 'Heading 1', 'H1', () => block('H1')], ['h2', 'Heading 2', 'H2', () => block('H2')], ['h3', 'Heading 3', 'H3', () => block('H3')], ['p', 'Paragraph', '¶', () => block('P')],
      '|', ['insertUnorderedList', 'Bullet list', '•', () => exec('insertUnorderedList')], ['insertOrderedList', 'Numbered list', '1.', () => exec('insertOrderedList')], ['blockquote', 'Quote', '❝', () => block('BLOCKQUOTE')],
      '|', ['code', 'Inline code', '</>', () => inlineCode()], ['pre', 'Code block', '{ }', () => block('PRE')], ['link', 'Add link', 'Link', () => linkBar(true)], ['unlink', 'Remove link', 'Unlink', () => exec('unlink')],
      '|', ['removeFormat', 'Clear formatting', 'Clear', () => { exec('removeFormat'); exec('formatBlock', '<p>'); }], ['undo', 'Undo', null, () => exec('undo'), 'Ctrl+Z'], ['redo', 'Redo', null, () => exec('redo'), 'Ctrl+Y'],
    ];
    const tbBtns = {};
    const bar = h('div.tbx-tb', { role: 'toolbar', 'aria-label': 'Formatting' }, TB.map((d) => {
      if (d === '|') return h('span.tbx-tbsep', { 'aria-hidden': 'true' });
      const [id, label, face, fn, sc] = d;
      const b = h('button.tbx-tbkey', { type: 'button', 'data-cmd': id, title: sc ? `${label} (${sc})` : label, 'aria-label': label, onmousedown: (e) => e.preventDefault(), onclick: fn }, face ? h('span.tbx-face.nolang', face) : ic(id, 16));
      if (!['undo', 'redo', 'link', 'unlink', 'removeFormat'].includes(id)) b.setAttribute('aria-pressed', 'false');
      tbBtns[id] = b; return b;
    }));
    // Roving focus across the toolbar keys.
    bar.addEventListener('keydown', (e) => {
      const keys = $$('.tbx-tbkey', bar); const i = keys.indexOf(document.activeElement); if (i < 0) return;
      const j = e.key === 'ArrowRight' ? i + 1 : e.key === 'ArrowLeft' ? i - 1 : e.key === 'Home' ? 0 : e.key === 'End' ? keys.length - 1 : null;
      if (j == null) return; e.preventDefault(); keys[(j + keys.length) % keys.length].focus();
    });
    function block(tag) {
      const curTag = (document.queryCommandValue('formatBlock') || '').toUpperCase();
      exec('formatBlock', `<${curTag === tag && tag !== 'P' ? 'P' : tag}>`);
    }
    function inlineCode() {
      const sel = getSelection(); if (!sel.rangeCount || !ed.contains(sel.anchorNode)) { ed.focus(); return; }
      const inCode = sel.anchorNode.parentElement && sel.anchorNode.parentElement.closest('code');
      if (inCode && ed.contains(inCode) && !inCode.closest('pre')) { const r = document.createRange(); r.selectNodeContents(inCode); sel.removeAllRanges(); sel.addRange(r); exec('insertHTML', escHtml(inCode.textContent)); return; }
      const text = sel.toString() || 'code';
      exec('insertHTML', `<code>${escHtml(text)}</code>&#8203;`);
    }
    // ---- Link field ----
    let saved = null;
    const linkIn = input({ type: 'url', placeholder: 'https://example.com', 'aria-label': 'Link address', onkeydown: (e) => { if (e.key === 'Enter') { e.preventDefault(); applyLink(); } else if (e.key === 'Escape') { e.preventDefault(); e.stopPropagation(); linkBar(false); } } });
    const linkRow = h('div.tbx-linkrow', { hidden: true }, h('span.tbx-flabel', 'Link address'), linkIn, key('Add link', 'link', applyLink, '.small'), key('Cancel', 'x', () => linkBar(false)));
    function linkBar(open) {
      if (open) {
        const sel = getSelection();
        saved = sel.rangeCount && ed.contains(sel.anchorNode) ? sel.getRangeAt(0).cloneRange() : null;
        const a = sel.anchorNode && sel.anchorNode.parentElement && sel.anchorNode.parentElement.closest('a');
        linkIn.value = a && ed.contains(a) ? a.getAttribute('href') : '';
        linkRow.hidden = false; linkIn.focus();
      } else { linkRow.hidden = true; ed.focus(); if (saved) { const s = getSelection(); s.removeAllRanges(); s.addRange(saved); } }
    }
    function applyLink() {
      const href = safeHref(linkIn.value);
      if (!href) { say('notes.badlink', {}, 'warning'); linkIn.focus(); linkIn.setAttribute('aria-invalid', 'true'); return; }
      linkIn.removeAttribute('aria-invalid');
      linkRow.hidden = true; ed.focus();
      const s = getSelection(); if (saved) { s.removeAllRanges(); s.addRange(saved); }
      if (s.isCollapsed) exec('insertHTML', `<a href="${escHtml(href)}">${escHtml(href)}</a>&#8203;`);
      else exec('createLink', href);
      $$('a', ed).forEach((a) => { if (!safeHref(a.getAttribute('href'))) a.replaceWith(...a.childNodes); else { a.rel = 'noopener noreferrer'; a.target = '_blank'; } });
      changed();
    }
    // ---- Pressed state follows the cursor ----
    function state() {
      const sel = getSelection(); if (!sel.rangeCount || !ed.contains(sel.anchorNode)) return;
      const q = (c) => { try { return document.queryCommandState(c); } catch { return false; } };
      ['bold', 'italic', 'underline', 'strikeThrough', 'insertUnorderedList', 'insertOrderedList'].forEach((c) => tbBtns[c].setAttribute('aria-pressed', String(q(c))));
      const el = sel.anchorNode.nodeType === 1 ? sel.anchorNode : sel.anchorNode.parentElement;
      const blk = el && el.closest('h1,h2,h3,pre,blockquote,p,li');
      const tag = blk && ed.contains(blk) ? blk.localName : 'p';
      ['h1', 'h2', 'h3', 'pre', 'blockquote'].forEach((t) => tbBtns[t].setAttribute('aria-pressed', String(!!(el && el.closest(t) && ed.contains(el.closest(t))))));
      tbBtns.p.setAttribute('aria-pressed', String(tag === 'p'));
      const code = el && el.closest('code'); tbBtns.code.setAttribute('aria-pressed', String(!!(code && ed.contains(code) && !code.closest('pre'))));
    }
    document.addEventListener('selectionchange', () => { if (ed.isConnected) state(); });
    // ---- Editor events ----
    ed.addEventListener('input', changed);
    ed.addEventListener('keydown', (e) => {
      // Keep the site's / shortcut (jump to search) from firing while writing.
      if (e.key === '/' && !e.ctrlKey && !e.metaKey) { e.stopPropagation(); return; }
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') { e.preventDefault(); e.stopPropagation(); linkBar(true); return; }
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'y') { e.preventDefault(); exec('redo'); return; }
      if (e.key === 'Tab' && !e.shiftKey && getSelection().anchorNode && getSelection().anchorNode.parentElement.closest('li')) { e.preventDefault(); exec('indent'); return; }
      if (e.key === 'Tab' && e.shiftKey && getSelection().anchorNode && getSelection().anchorNode.parentElement.closest('li')) { e.preventDefault(); exec('outdent'); }
    });
    ed.addEventListener('paste', (e) => {
      const cd = e.clipboardData; if (!cd) return;
      e.preventDefault();
      const html = cd.getData('text/html');
      if (html) { exec('insertHTML', clean(html.replace(/^[\s\S]*<!--StartFragment-->|<!--EndFragment-->[\s\S]*$/g, ''))); say('notes.paste', {}, 'check'); }
      else { const t = cd.getData('text/plain'); exec('insertHTML', escHtml(t).replace(/\r?\n/g, '<br>')); }
    });
    ed.addEventListener('drop', (e) => { if (e.dataTransfer && e.dataTransfer.files && e.dataTransfer.files.length) e.preventDefault(); });
    ed.addEventListener('click', (e) => { const a = e.target.closest('a'); if (a && (e.ctrlKey || e.metaKey)) { e.preventDefault(); const u = safeHref(a.getAttribute('href')); if (u) window.open(u, '_blank', 'noopener'); } });
    // ---- Notes list ----
    function openNote(id) {
      curId = id; const n = cur();
      title.value = n ? n.title : ''; ed.innerHTML = n ? n.html : '';
      const off = !n; title.disabled = off; ed.contentEditable = off ? 'false' : 'true'; ed.setAttribute('aria-disabled', String(off));
      $$('.tbx-tbkey', bar).forEach((b) => { b.disabled = off; });
      emptyMsg.hidden = !off; blank(); tally(); saveAll(); drawList();
    }
    function newNote() {
      const n = { id: Math.random().toString(36).slice(2, 10), title: '', html: '', at: now() };
      notes.unshift(n); openNote(n.id); title.focus(); say('notes.new', {}, 'plus');
    }
    const fmtAt = (iso) => { try { return new Date(iso).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' }); } catch { return iso; } };
    function drawList() {
      notes.sort((a, b) => (a.at < b.at ? 1 : -1));
      listBox.replaceChildren(...notes.map((n) => {
        const tmp = document.createElement('div'); tmp.innerHTML = n.html; const snip = tmp.textContent.replace(/\s+/g, ' ').trim().slice(0, 90);
        return h('button.tbx-noteitem', { type: 'button', role: 'listitem', 'aria-current': String(n.id === curId), 'data-search': `${nameOf(n)} ${tmp.textContent}`, onclick: () => openNote(n.id) },
          h('b', nameOf(n)), h('span.small.muted', fmtAt(n.at)), snip ? h('span.small', snip) : null);
      }));
      if (!notes.length) listBox.append(h('p.small.muted', 'No notes yet. Press New note to start one.'));
      sb.api.refresh();
    }
    const drawListSoon = debounce(drawList, 500);
    const sb = listSearch('Search your notes', 'Search notes', () => $$('.tbx-noteitem', listBox));
    const del = confirmKey('Delete note', 'trash', () => {
      const n = cur(); if (!n) return; const name = nameOf(n);
      notes = notes.filter((x) => x.id !== n.id); openNote(notes[0] ? notes[0].id : ''); say('notes.deleted', { name }, 'warning');
    });
    // ---- Export ----
    function exportAs(kind) {
      const n = cur(); if (!n) { say('tbx.nothing'); return; }
      const base = (nameOf(n).replace(/[^\w\- ]+/g, '').trim().replace(/\s+/g, '-').toLowerCase() || 'note').slice(0, 60);
      if (kind === 'html') download(`<!doctype html>\n<html lang="en"><head><meta charset="utf-8"><title>${escHtml(nameOf(n))}</title></head>\n<body>\n<h1>${escHtml(nameOf(n))}</h1>\n${clean(ed.innerHTML)}\n</body></html>\n`, `${base}.html`, 'text/html');
      else if (kind === 'md') download(`# ${nameOf(n)}\n\n${toMarkdown(ed)}\n`, `${base}.md`, 'text/markdown');
      else download(`${nameOf(n)}\n\n${plain().trim()}\n`, `${base}.txt`, 'text/plain');
    }
    // ---- Templates: only on request, each says exactly what it inserts ----
    const TPL = [
      ['Run checklist', 'Inserts a heading "Run checklist" and a numbered list with five empty-ish steps to fill in: Account, Dry run, Read the list, Real run, Save the log.', '<h2>Run checklist</h2><ol><li>Account: </li><li>Dry run: </li><li>Read the list: </li><li>Real run: </li><li>Save the log: </li></ol>'],
      ['Meeting notes', 'Inserts three headings with an empty bullet under each: Who, Decided, Next steps.', '<h2>Who</h2><ul><li><br></li></ul><h2>Decided</h2><ul><li><br></li></ul><h2>Next steps</h2><ul><li><br></li></ul>'],
    ];
    const tplBox = h('div.tbx-presets', TPL.map(([n, d, html]) => h('div.tbx-preset', h('b', n), h('span.small.muted', d), key('Insert', 'plus', () => { if (!cur()) newNote(); ed.focus(); exec('insertHTML', html); }))));
    const emptyMsg = h('p.tbx-hint', { hidden: true }, 'No note is open. Press New note to start one.');
    const [ki, kx] = infoFor('editor keys', 'Ctrl+B bold, Ctrl+I italic, Ctrl+U underline, Ctrl+K link, Ctrl+Z undo, Ctrl+Y redo (Cmd on a Mac). Tab and Shift+Tab move a list item in and out. Ctrl+click opens a link. Pasted text is cleaned: only headings, lists, links, quotes, code and basic styles are kept.');
    const el = h('section.tbx-tool', { id: 'tool-notes', 'data-tool': 'notes', 'aria-label': 'Notes' },
      head('Notes', 'A small rich text notebook. Notes are saved in this browser only, as you type, and never leave it unless you download one. New notes start blank. Clearing your browser data, or Clear Toolbox data in settings, removes them.', key('New note', 'plus', newNote, '.small')),
      h('div.tbx-notes',
        h('div.tbx-col.tbx-noteside', sb.wrap, listBox),
        h('div.tbx-col.tbx-notemain', title, h('div.row', bar, ki), kx, linkRow, emptyMsg, ed,
          h('div.row', count, h('span.grow'), key('HTML', 'down', () => exportAs('html')), key('Markdown', 'down', () => exportAs('md')), key('Text', 'down', () => exportAs('txt')), del))),
      h('details.tbx-fold', h('summary', 'Templates'), h('div.tbx-col', h('p.small.muted', 'Nothing is added unless you press Insert. Undo takes it out again.'), tplBox)));
    openNote(cur() ? curId : notes[0] ? notes[0].id : '');
    el._menu = () => [{ t: 'New note', icon: 'plus', run: newNote }, { t: 'Download note as Markdown', icon: 'page', run: () => exportAs('md') }];
    return el;
  }

  // ======================================================================
  // Start
  // ======================================================================
  const BUILD = { converter: buildConverter, base64: buildBase64, types: buildTypes, api: buildApi, server: buildServer, notes: buildNotes };
  const host = $('#tbx-dock'); const barHost = $('#tbx-bar');
  if (!host || !barHost) return;
  host.replaceChildren();
  dock = makeDock(host, barHost);
  function fromHash() {
    const id = decodeURIComponent(location.hash.slice(1));
    if (!id) return;
    if (id === 'reset-layout') { dock.reset(); window.history.replaceState(null, '', location.pathname); return; }
    if (toolById(id)) { dock.open(id, true); return; }
    const el = document.getElementById(id); if (el && el.closest('#tbx-desk')) { el.scrollIntoView({ block: 'center' }); Site.flash(el); }
  }
  fromHash();
  window.addEventListener('hashchange', fromHash);
})();
