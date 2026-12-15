/* Material aws-nuke website: shared behaviour for every page.
   Search bars with a regex builder, the Ctrl K palette, the settings drawer,
   toasts, the first-visit tour, gauges, and the page-specific panels
   (live demo, resource types, downloads). No libraries, no tracking. */
(() => {
  'use strict';
  const $ = (s, r = document) => r.querySelector(s);
  const $$ = (s, r = document) => Array.from(r.querySelectorAll(s));
  const root = document.documentElement;
  const page = document.body.dataset.page || '';
  // Optional parts are often written as `cond ? el : null`. The DOM would print those as the word
  // "null", so every insert on this site skips null, undefined and false.
  for (const fn of ['append', 'prepend', 'replaceChildren', 'before', 'after']) {
    for (const proto of [Element.prototype, DocumentFragment.prototype]) {
      const orig = proto[fn]; if (typeof orig !== 'function' || orig.__skipsEmpty) continue;
      const wrapped = function (...kids) { return orig.apply(this, kids.filter((k) => k != null && k !== false)); };
      wrapped.__skipsEmpty = true; proto[fn] = wrapped;
    }
  }

  function h(tag, attrs, ...kids) {
    const [name, ...cls] = tag.split('.');
    const el = document.createElement(name || 'div');
    if (cls.length) el.className = cls.join(' ');
    if (attrs && (typeof attrs !== 'object' || attrs instanceof Node || Array.isArray(attrs))) { kids.unshift(attrs); attrs = null; }
    for (const [k, v] of Object.entries(attrs || {})) {
      if (v == null || v === false) continue;
      if (k.startsWith('on')) el.addEventListener(k.slice(2), v);
      else if (k === 'style' && typeof v === 'object') Object.assign(el.style, v);
      else el.setAttribute(k, v === true ? '' : v);
    }
    for (const kid of kids.flat()) if (kid != null && kid !== false) el.append(kid instanceof Node ? kid : document.createTextNode(String(kid)));
    return el;
  }
  const ICONS = {
    search: '<circle cx="11" cy="11" r="7"/><path d="m21 21-4.3-4.3"/>',
    x: '<path d="M6 6l12 12M18 6 6 18"/>',
    plus: '<path d="M12 5v14M5 12h14"/>',
    check: '<path d="m5 12 5 5 9-10"/>',
    page: '<path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><path d="M14 2v6h6"/>',
    bolt: '<path d="M13 2 4 14h7l-1 8 9-12h-7z"/>',
    book: '<path d="M4 4.5A2.5 2.5 0 0 1 6.5 2H20v18H6.5A2.5 2.5 0 0 0 4 22.5z"/>',
    list: '<path d="M8 6h13M8 12h13M8 18h13"/><circle cx="4" cy="6" r="1"/><circle cx="4" cy="12" r="1"/><circle cx="4" cy="18" r="1"/>',
    shield: '<path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/>',
    sun: '<circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M2 12h2M20 12h2"/>',
    map: '<path d="m3 6 6-3 6 3 6-3v15l-6 3-6-3-6 3z"/>',
    gear: '<circle cx="12" cy="12" r="3"/><path d="M12 2v3M12 19v3M2 12h3M19 12h3M4.9 4.9l2.1 2.1M17 17l2.1 2.1M4.9 19.1 7 17M17 7l2.1-2.1"/>',
    eye: '<path d="M2 12s3.6-7 10-7 10 7 10 7-3.6 7-10 7S2 12 2 12z"/><circle cx="12" cy="12" r="3"/>',
    globe: '<circle cx="12" cy="12" r="10"/><path d="M2 12h20M12 2a15 15 0 0 1 0 20M12 2a15 15 0 0 0 0 20"/>',
    target: '<circle cx="12" cy="12" r="10"/><circle cx="12" cy="12" r="6"/><circle cx="12" cy="12" r="2"/>',
    access: '<circle cx="12" cy="4" r="2"/><path d="M4 8l8 2 8-2M12 10v5l-3 7M12 15l3 7"/>',
    history: '<path d="M3 3v5h5"/><path d="M3.1 13A9 9 0 1 0 6 5.3L3 8"/><path d="M12 7v5l4 2"/>',
    help: '<circle cx="12" cy="12" r="10"/><path d="M9.1 9a3 3 0 0 1 5.8 1c0 2-3 3-3 3M12 17h.01"/>',
    info: '<circle cx="12" cy="12" r="10"/><path d="M12 16v-4M12 8h.01"/>',
    expand: '<path d="M15 3h6v6M9 21H3v-6M21 3l-7 7M3 21l7-7"/>',
    copy: '<rect x="9" y="9" width="13" height="13" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/>',
    link: '<path d="M10 13a5 5 0 0 0 7.5.5l3-3a5 5 0 0 0-7-7l-1.7 1.7"/><path d="M14 11a5 5 0 0 0-7.5-.5l-3 3a5 5 0 0 0 7 7l1.7-1.7"/>',
    print: '<path d="M6 9V2h12v7M6 18H4a2 2 0 0 1-2-2v-5a2 2 0 0 1 2-2h16a2 2 0 0 1 2 2v5a2 2 0 0 1-2 2h-2"/><rect x="6" y="14" width="12" height="8"/>',
    lock: '<rect x="4" y="11" width="16" height="10" rx="2"/><path d="M8 11V7a4 4 0 0 1 8 0v4"/>',
    box: '<path d="M21 8 12 3 3 8v8l9 5 9-5z"/><path d="m3 8 9 5 9-5M12 13v8"/>',
    warning: '<path d="M10.3 3.9 1.8 18a2 2 0 0 0 1.7 3h17a2 2 0 0 0 1.7-3L13.7 3.9a2 2 0 0 0-3.4 0z"/><path d="M12 9v4M12 17h.01"/>',
  };
  function ic(name, size = 18) {
    const s = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
    s.setAttribute('viewBox', '0 0 24 24'); s.setAttribute('fill', 'none'); s.setAttribute('stroke', 'currentColor');
    s.setAttribute('stroke-width', '2'); s.setAttribute('stroke-linecap', 'round'); s.setAttribute('stroke-linejoin', 'round');
    s.setAttribute('aria-hidden', 'true'); s.style.width = s.style.height = size + 'px';
    s.innerHTML = ICONS[name] || ICONS.page;
    return s;
  }

  // ---------- Settings (kept in this browser only) ----------
  const KEY = 'man-site';
  const S = Object.assign({ theme: 'dark', accent: '', motion: true, density: 'comfortable', sound: false, toured: {} }, (() => { try { return JSON.parse(localStorage.getItem(KEY) || '{}'); } catch { return {}; } })());
  const save = () => { try { localStorage.setItem(KEY, JSON.stringify(S)); } catch { /* private mode */ } };
  function apply() {
    root.classList.toggle('light', S.theme === 'light');
    root.classList.toggle('still', S.motion === false);
    root.classList.toggle('compact', S.density === 'compact');
    if (S.accent) root.style.setProperty('--acc', S.accent); else root.style.removeProperty('--acc');
  }
  apply();

  // ---------- Sound (off unless switched on in settings) ----------
  let actx = null;
  function beep(freq = 660, ms = 50, type = 'square', vol = 0.04) {
    if (!S.sound) return;
    try {
      actx = actx || new (window.AudioContext || window.webkitAudioContext)();
      const o = actx.createOscillator(); const g = actx.createGain();
      o.type = type; o.frequency.value = freq; g.gain.value = vol;
      o.connect(g); g.connect(actx.destination); o.start();
      g.gain.exponentialRampToValueAtTime(0.0001, actx.currentTime + ms / 1000); o.stop(actx.currentTime + ms / 1000);
    } catch { /* no audio */ }
  }
  document.addEventListener('click', (e) => { if (e.target.closest('.btn,.chip,.iconkey,.rxkey,.lever,.swatch')) beep(520 + Math.random() * 200, 40); });

  // ---------- Toasts ----------
  let toastBox = null;
  function toast(msg, kind = 'check') {
    toastBox = toastBox || document.body.appendChild(h('div.toasts', { role: 'status', 'aria-live': 'polite' }));
    const t = h('div.toast', ic(kind, 18), msg);
    toastBox.append(t);
    setTimeout(() => { t.style.transition = 'opacity .4s'; t.style.opacity = '0'; setTimeout(() => t.remove(), 450); }, 2600);
  }

  // ---------- Search bar with the regex block builder (same as the app) ----------
  const esc = (s) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
  const BLOCKS = {
    start: { label: 'Starts with', sym: '^', re: () => '^' },
    text: { label: 'Text', sym: 'abc', input: 'EC2', re: (b) => esc(b.v || '') },
    any: { label: 'Any text', sym: '.*', re: () => '.*' },
    digits: { label: 'Digits', sym: '0-9', re: () => '\\d+' },
    oneof: { label: 'One of', sym: '( | )', input: 'Instance, Volume', re: (b) => `(${(b.v || '').split(',').map((x) => esc(x.trim())).filter(Boolean).join('|')})` },
    opt: { label: 'Optional', sym: '?', re: () => '?' },
    end: { label: 'Ends with', sym: '$', re: () => '$' },
  };
  function blocksToRegex(blocks) {
    let out = ''; let prev = '';
    for (const b of blocks) {
      if (b.k === 'opt') { if (prev) { out = out.slice(0, out.length - prev.length) + `(?:${prev})?`; prev = ''; } continue; }
      prev = BLOCKS[b.k].re(b); out += prev;
    }
    return out;
  }
  function lever(label, on, change) {
    const inp = h('input', { type: 'checkbox', onchange: (e) => change(e.target.checked) });
    inp.checked = !!on;
    return h('label.lever', inp, h('span.track', h('span.knob')), label);
  }
  // wire(wrap, { items: () => [elements], text: (el) => string, sample: () => [strings], onchange })
  function wireSearch(wrap, opts = {}) {
    if (wrap._search) return wrap._search;
    const bar = $('.searchx', wrap); const input = $('input', bar); const hits = $('.hits', bar);
    const aa = $('[data-k="case"]', bar); const rx = $('[data-k="rx"]', bar);
    let builder = $('.rxb', wrap);
    if (!builder) { builder = h('div.rxb', { role: 'group', 'aria-label': 'Regex builder', hidden: true }); wrap.append(builder); }
    builder.hidden = true; input.value = ''; bar.classList.remove('focus'); rx.classList.remove('on'); rx.setAttribute('aria-pressed', 'false');
    const st = { regex: false, icase: true, whole: false, blocks: [] };
    const target = wrap.dataset.filter;
    const items = opts.items || (() => (target ? $$(target) : []));
    const text = opts.text || ((el) => (el.dataset.search || el.textContent).replace(/\s+/g, ' ').trim());
    const sample = opts.sample || (() => { const it = items(); return it.length ? it.map(text) : (wrap.dataset.sample || '').split(',').filter(Boolean); });
    let matcher = () => true;
    function compile() {
      const q = input.value; bar.classList.remove('bad');
      if (!q) return () => true;
      if (!st.regex) { const f = st.icase ? q.toLowerCase() : q; return (s) => (st.icase ? s.toLowerCase() : s).includes(f); }
      try { const re = new RegExp(st.whole ? `^(?:${q})$` : q, st.icase ? 'i' : ''); return (s) => re.test(s); } catch { bar.classList.add('bad'); return () => false; }
    }
    function fire() {
      matcher = compile();
      let shown = 0; const all = items();
      if (!opts.onchange) for (const el of all) { const ok = matcher(text(el)) && !el.dataset.hideBy; el.hidden = !ok; if (ok) shown++; }
      else shown = opts.onchange(matcher);
      hits.textContent = input.value ? (bar.classList.contains('bad') ? 'Pattern not valid' : `${shown} of ${all.length}`) : '';
      if (!builder.hidden) drawPreview();
    }
    function setRegex(on) {
      st.regex = on; rx.classList.toggle('on', on); rx.setAttribute('aria-pressed', String(on)); rx.setAttribute('aria-expanded', String(on));
      builder.hidden = !on; if (on) drawBuilder(); fire();
    }
    function fromBlocks() { input.value = blocksToRegex(st.blocks); drawBuilder(); fire(); }
    function drawBuilder() {
      const chips = st.blocks.map((b, i) => {
        const def = BLOCKS[b.k];
        const kids = [h('i', def.sym), def.label];
        if (def.input !== undefined) kids.push(h('input', { value: b.v || '', 'aria-label': `${def.label} value`, size: Math.max(4, (b.v || '').length), oninput: (e) => { b.v = e.target.value; e.target.size = Math.max(4, b.v.length); input.value = blocksToRegex(st.blocks); fire(); } }));
        kids.push(h('button.blkx', { type: 'button', 'aria-label': `Remove ${def.label}`, onclick: () => { st.blocks.splice(i, 1); fromBlocks(); } }, ic('x', 12)));
        const chip = h('span.blk', { draggable: 'true', tabindex: '0', title: 'Drag to reorder, or Alt and an arrow key' }, ...kids);
        chip.addEventListener('dragstart', (e) => e.dataTransfer.setData('text/plain', String(i)));
        chip.addEventListener('dragover', (e) => e.preventDefault());
        chip.addEventListener('drop', (e) => { e.preventDefault(); const from = Number(e.dataTransfer.getData('text/plain')); const [m] = st.blocks.splice(from, 1); st.blocks.splice(i, 0, m); fromBlocks(); });
        chip.addEventListener('keydown', (e) => {
          if (!e.altKey || (e.key !== 'ArrowLeft' && e.key !== 'ArrowRight')) return;
          const j = i + (e.key === 'ArrowLeft' ? -1 : 1); if (j < 0 || j >= st.blocks.length) return;
          [st.blocks[i], st.blocks[j]] = [st.blocks[j], st.blocks[i]]; fromBlocks(); builder.querySelectorAll('.blk')[j].focus();
        });
        return chip;
      });
      const quick = Object.entries(BLOCKS).map(([k, def]) => h('button.chip', { type: 'button', onclick: () => { st.blocks.push({ k, v: def.input }); fromBlocks(); } }, ic('plus', 14), def.label));
      builder.replaceChildren(
        h('div.row.small.mono.muted', { style: { justifyContent: 'space-between' } }, h('span', 'REGEX BUILDER: click blocks to add them, drag to reorder, or type a pattern in the search bar'),
          h('button.btn.tonal.small', { type: 'button', onclick: () => { st.blocks = []; input.value = ''; drawBuilder(); fire(); } }, 'Clear')),
        h('div.blocks', chips.length ? chips : h('span.small.muted', { style: { alignSelf: 'center' } }, 'No blocks yet. Start with Starts with or Text.')),
        h('div.row.chips', ...quick),
        h('div.levers',
          lever('Ignore case', st.icase, (v) => { st.icase = v; aa.classList.toggle('on', !v); aa.setAttribute('aria-pressed', String(!v)); fire(); }),
          lever('Whole name', st.whole, (v) => { st.whole = v; fire(); })),
        h('div.pattern'), h('div.preview', { 'aria-live': 'polite' }));
      drawPreview();
    }
    function drawPreview() {
      const box = $('.preview', builder); if (!box) return;
      $('.pattern', builder).textContent = input.value ? `/${st.whole ? `^(?:${input.value})$` : input.value}/${st.icase ? 'i' : ''}` : '(an empty pattern matches everything)';
      const list = sample().slice(0, 10);
      let re = null;
      try { re = input.value ? new RegExp(st.whole ? `^(?:${input.value})$` : input.value, st.icase ? 'i' : '') : null; } catch { box.replaceChildren(h('div.err-text', 'This pattern is not valid yet. Keep building, or remove the last block.')); return; }
      box.replaceChildren(h('div.small.muted', `Live preview of ${list.length}`), ...list.map((s) => {
        if (!re) return h('div.m', s);
        const m = re.exec(s); if (!m) return h('div.n', s);
        return h('div.m', s.slice(0, m.index), h('mark', m[0] || ' '), s.slice(m.index + m[0].length));
      }));
    }
    aa.addEventListener('click', () => { st.icase = !st.icase; aa.classList.toggle('on', !st.icase); aa.setAttribute('aria-pressed', String(!st.icase)); if (!builder.hidden) drawBuilder(); fire(); });
    rx.addEventListener('click', () => setRegex(!st.regex));
    input.addEventListener('input', fire);
    input.addEventListener('keydown', (e) => { if (e.key === 'Escape' && input.value) { e.stopPropagation(); input.value = ''; fire(); } });
    const api = { input, refresh: fire, test: (s) => matcher(s), set: (v) => { input.value = v; fire(); } };
    wrap._search = api;
    return api;
  }

  // ---------- Registries: every module adds its settings, commands and menu items here ----------
  const REG = { settings: [], commands: [], menus: [] };
  const CATS = [
    ['look', 'Look', 'eye'], ['motion', 'Motion and layout', 'bolt'], ['lang', 'Language and personality', 'globe'],
    ['focus', 'Focus and comfort', 'target'], ['access', 'Accessibility', 'access'], ['schedule', 'Schedules', 'history'],
    ['data', 'Data and privacy', 'shield'], ['help', 'Help', 'help'],
  ];
  const DEFAULTS = { theme: 'dark', accent: '', motion: true, density: 'comfortable', sound: false, toured: {}, lang: 'en', funnyEn: 5, funnyYue: 5, dialogEmoji: true, palSize: 'card' };
  for (const [k, v] of Object.entries(DEFAULTS)) if (!(k in S)) S[k] = v;
  const listeners = {};
  const on = (ev, fn) => { (listeners[ev] = listeners[ev] || []).push(fn); };
  const emit = (ev, ...a) => (listeners[ev] || []).forEach((fn) => { try { fn(...a); } catch (e) { console.error(e); } });
  // setting({ id, cat, t, d, explain, key, fmt, control, keys })
  function setting(def) { REG.settings = REG.settings.filter((x) => x.id !== def.id).concat(def); }
  // command({ id, g, t, s, icon, run, shortcut: ['Ctrl','Shift','F'], keys })
  function command(def) { REG.commands = REG.commands.filter((x) => x.id !== def.id).concat(def); }
  // menu(fn): fn(target element) returns menu items { t, icon, run, shortcut, control, group }
  function menu(fn) { REG.menus.push(fn); }
  function set(key, val, quiet) { S[key] = val; save(); apply(); emit('change', key, val); if (!quiet) emit('changed'); }
  const isMac = /Mac|iPhone|iPad/.test(navigator.platform || navigator.userAgent);
  const keyLabel = (k) => (isMac ? { Ctrl: '⌘', Shift: '⇧', Alt: '⌥' }[k] || k : k);
  const kbd = (keys) => h('span.kbds', { 'aria-hidden': 'true' }, keys.map((k) => h('span.kbd', keyLabel(k))));

  // ---------- Language: English, Cantonese, or both ----------
  let DICT = {}; let dictReady = null;
  const norm = (s) => s.replace(/\s+/g, ' ').trim();
  function loadDict() {
    dictReady = dictReady || fetch(`assets/i18n/yue.json?v=${document.documentElement.dataset.v || ''}`).then((r) => (r.ok ? r.json() : {})).then((d) => { DICT = Object.assign(d, DICT); }).catch(() => {});
    return dictReady;
  }
  function strings(map) { Object.assign(DICT, map); }
  function school() { try { return JSON.parse(localStorage.getItem('uh-school') || '{}').on === true; } catch { return false; } }
  const lang = () => (school() ? 'en' : S.lang || 'en');
  // t(text): the label in the chosen language. Both returns "English · 粵語" for short labels.
  function t(s) {
    const l = lang(); const y = DICT[norm(s)];
    if (l === 'en' || !y) return s;
    return l === 'yue' ? y : `${s} · ${y}`;
  }
  const SKIP = 'script,style,code,pre,textarea,input,select,svg,.mono,.kbd,.kbds,.nolang,[contenteditable],.bi';
  const SHORT = '.nav,.btn,.chip,.tag,.rxkey,.res,.lever,.searchkey,.eyebrow,.kbd,label,th,small,.lbl,.grp,.lamp,.lamps span';
  const orig = new WeakMap();
  function translate(rootEl = document.body) {
    const l = lang(); document.documentElement.lang = l === 'yue' ? 'zh-HK' : 'en';
    $$('.bi', rootEl).forEach((b) => b.remove());
    const walker = document.createTreeWalker(rootEl, NodeFilter.SHOW_TEXT, { acceptNode: (n) => (n.parentElement && !n.parentElement.closest(SKIP) && norm(n.nodeValue) ? NodeFilter.FILTER_ACCEPT : NodeFilter.FILTER_REJECT) });
    const nodes = []; while (walker.nextNode()) nodes.push(walker.currentNode);
    for (const n of nodes) {
      if (!orig.has(n)) orig.set(n, n.nodeValue);
      const en = orig.get(n); const y = DICT[norm(en)];
      n.nodeValue = l === 'yue' && y ? en.replace(norm(en), y) : en;
      if (l === 'both' && y) {
        const short = n.parentElement.closest(SHORT) || norm(en).length < 28;
        n.after(h(`span.bi${short ? '.inl' : ''}`, { lang: 'zh-HK' }, y));
      }
    }
    $$('[placeholder],[aria-label],[title]', rootEl).forEach((el) => {
      for (const a of ['placeholder', 'aria-label', 'title']) {
        if (!el.hasAttribute(a)) continue;
        const key = `data-en-${a}`; if (!el.hasAttribute(key)) el.setAttribute(key, el.getAttribute(a));
        const en = el.getAttribute(key); const y = DICT[norm(en)];
        el.setAttribute(a, l === 'en' || !y ? en : l === 'yue' ? y : `${en} · ${y}`);
      }
    });
  }
  let busy = false;
  new MutationObserver((muts) => {
    if (busy || lang() === 'en') return;
    busy = true;
    for (const m of muts) for (const n of m.addedNodes) { if (n.nodeType === 1 && !n.classList.contains('bi')) translate(n); else if (n.nodeType === 3 && n.parentElement && !n.parentElement.closest('.bi')) translate(n.parentElement); }
    busy = false;
  }).observe(document.body, { childList: true, subtree: true });
  on('change', (k) => { if (k === 'lang') { busy = true; translate(); busy = false; } });

  // ---------- Messages with a funny level per language (1 serious to 5 playful). Facts never change. ----------
  const MSG = {};
  // message(id, { en: [l1..l5], yue: [l1..l5] }) using {name} placeholders
  function message(id, variants) { MSG[id] = variants; }
  function say(id, vars = {}) {
    const m = MSG[id]; if (!m) return id;
    const fill = (s) => s.replace(/\{(\w+)\}/g, (_, k) => (vars[k] != null ? vars[k] : ''));
    const pick = (l) => { const arr = m[l] || m.en; const lvl = school() ? 1 : Number(l === 'yue' ? S.funnyYue : S.funnyEn) || 5; return fill(arr[Math.max(0, Math.min(arr.length - 1, lvl - 1))]); };
    const l = lang();
    if (l === 'en' || !m.yue) return pick('en');
    return l === 'yue' ? pick('yue') : `${pick('en')} · ${pick('yue')}`;
  }
  const notify = (id, vars, kind) => { const text = say(id, vars); toast(text, kind); emit('message', { id, text, kind, at: Date.now() }); return text; };

  // ---------- Search bar markup shared by the palette, settings and menus ----------
  function searchBar(placeholder, label, filter) {
    return h('div.searchwrap', filter ? { 'data-filter': filter } : null, h('div.searchx', ic('search', 20), h('input', { type: 'search', placeholder, 'aria-label': label }), h('span.hits', { 'aria-live': 'polite' }),
      h('button.rxkey', { type: 'button', 'data-k': 'case', 'aria-pressed': 'false', title: 'Match case' }, 'Aa'),
      h('button.rxkey', { type: 'button', 'data-k': 'rx', 'aria-pressed': 'false', title: 'Regular expression and builder' }, '.*  Regex')));
  }
  function flash(el) { if (!el) return; el.classList.remove('teleported'); void el.offsetWidth; el.classList.add('teleported'); el.scrollIntoView({ block: 'center', behavior: root.classList.contains('still') ? 'instant' : 'smooth' }); setTimeout(() => el.classList.remove('teleported'), 2200); }
  const dialogTitle = (emoji, text) => h('h2.dlgtitle', S.dialogEmoji && !school() ? h('span.dlgemoji', { 'aria-hidden': 'true' }, emoji) : null, text);

  // ---------- Palette (Ctrl+Shift+F) ----------
  let paletteIndex = null;
  async function loadIndex() {
    if (paletteIndex) return paletteIndex;
    const idx = [];
    try { idx.push(...await (await fetch('assets/data/search.json')).json()); } catch { /* offline */ }
    try {
      const d = await (await fetch('assets/data/types.json')).json();
      for (const k of Object.keys(d.types)) idx.push({ g: 'Resource types', t: k, u: `types.html#${encodeURIComponent(k)}`, s: d.services[k] || '' });
    } catch { /* offline */ }
    paletteIndex = idx; return idx;
  }
  const GROUPICON = { Pages: 'page', Features: 'bolt', Safety: 'shield', Docs: 'book', 'Resource types': 'list', Commands: 'bolt', Settings: 'gear', Tools: 'box' };
  function closeLayer() { $$('.scrim').forEach((s) => s.remove()); $$('.ctxmenu').forEach((m) => m.remove()); const d = $('.drawer'); if (d) { d.classList.remove('open'); setTimeout(() => d.remove(), 300); } }
  async function palette() {
    closeLayer();
    const opener = document.activeElement;
    const scrim = h('div.scrim', { onclick: (e) => { if (e.target === scrim) { closeLayer(); opener?.focus?.(); } } });
    const results = h('div.results', { role: 'listbox', 'aria-label': 'Results' });
    const sb = searchBar('Pages, features, settings, commands, resource types, docs', 'Search everything');
    const sizeBtn = h('button.iconkey.small', { type: 'button', 'aria-label': 'Switch between card and full window', 'aria-pressed': String(S.palSize === 'full'), onclick: () => { set('palSize', S.palSize === 'full' ? 'card' : 'full'); box.classList.toggle('full', S.palSize === 'full'); sizeBtn.setAttribute('aria-pressed', String(S.palSize === 'full')); } }, ic('expand', 18));
    const box = h(`div.palette${S.palSize === 'full' ? '.full' : ''}`, { role: 'dialog', 'aria-modal': 'true', 'aria-label': 'Search everything' },
      h('div.row', dialogTitle('🔎', 'Search everything'), h('span.grow'), sizeBtn, kbd(['Ctrl', 'Shift', 'F'])), sb, results);
    scrim.append(box); document.body.append(scrim);
    const base = await loadIndex();
    const idx = [
      ...REG.commands.map((c) => ({ g: c.g || 'Commands', t: c.t, s: c.s || '', cmd: c })),
      ...REG.settings.map((x) => ({ g: 'Settings', t: x.t, s: x.d || '', setting: x })),
      ...base,
    ];
    let sel = 0; let shown = [];
    const draw = (matcher) => {
      const hits = idx.filter((x) => matcher(`${x.t} ${x.s || ''} ${(x.setting || x.cmd || {}).keys || ''}`));
      const q = $('input', sb).value;
      shown = (q ? hits : idx.filter((x) => x.g !== 'Resource types')).slice(0, S.palSize === 'full' ? 120 : 50);
      let last = '';
      results.replaceChildren(...shown.flatMap((x, i) => {
        const out = [];
        if (x.g !== last) { out.push(h('div.grp', x.g)); last = x.g; }
        const live = x.setting && x.setting.control ? h('span.live', { onclick: (e) => e.stopPropagation(), onkeydown: (e) => e.stopPropagation() }, x.setting.control()) : null;
        const sc = x.cmd && x.cmd.shortcut ? kbd(x.cmd.shortcut) : null;
        out.push(h(x.u ? 'a.res' : 'div.res', { href: x.u, tabindex: x.u ? null : '-1', role: 'option', 'aria-selected': String(i === sel), onclick: () => run(x) },
          ic(x.cmd?.icon || GROUPICON[x.g] || 'page', 18), h('span.rt', x.t, x.setting ? h('small.sd', x.s) : null), live || sc || h('small', x.s || x.g)));
        return out;
      }));
      if (!shown.length) results.replaceChildren(h('div.small.muted', { style: { padding: '12px' } }, 'Nothing matches. Try fewer letters, or turn off the regex key.'));
      return hits.length;
    };
    const api = wireSearch(sb, { items: () => idx, text: (x) => x.t, sample: () => idx.slice(0, 200).map((x) => x.t), onchange: (m) => { sel = 0; return draw(m); } });
    draw(() => true);
    function run(x) {
      if (x.cmd) { closeLayer(); x.cmd.run(); return; }
      if (x.setting) { settings(x.setting.cat, x.setting.id); return; }
      if (x.u) { closeLayer(); try { const u = new URL(x.u, location.href); if (u.pathname === location.pathname && u.hash) { flash(document.getElementById(decodeURIComponent(u.hash.slice(1)))); } } catch { /* plain link */ } }
    }
    api.input.addEventListener('keydown', (e) => {
      const opts = $$('.res', results);
      if (e.key === 'ArrowDown' || e.key === 'ArrowUp') { e.preventDefault(); sel = (sel + (e.key === 'ArrowDown' ? 1 : -1) + opts.length) % Math.max(1, opts.length); opts.forEach((o, i) => o.setAttribute('aria-selected', String(i === sel))); opts[sel]?.scrollIntoView({ block: 'nearest' }); }
      if (e.key === 'Enter' && opts[sel]) { e.preventDefault(); opts[sel].click(); }
    });
    api.input.focus();
  }

  // ---------- Settings drawer, by category, with explanations and where each value came from ----------
  function provenance(x) {
    if (!x.key) return null;
    const v = S[x.key]; const d = DEFAULTS[x.key]; const fmt = x.fmt || ((y) => String(y));
    const same = JSON.stringify(v) === JSON.stringify(d);
    return h('div.prov', same ? `Built-in default: ${fmt(d)}` : `Saved in this browser: ${fmt(v)} (default ${fmt(d)})`);
  }
  function settingRow(x) {
    const more = h('div.explain', { hidden: true }, x.explain || x.d || '');
    const info = h('button.infokey', { type: 'button', 'aria-label': `What ${x.t} does`, 'aria-expanded': 'false', onclick: () => { more.hidden = !more.hidden; info.setAttribute('aria-expanded', String(!more.hidden)); } }, ic('info', 14));
    return h('div.setrow', { id: `set-${x.id}`, 'data-search': `${x.t} ${x.d || ''} ${x.keys || ''} ${x.cat}` },
      h('div.st', h('div.t', x.t, info), h('div.d', x.d || ''), provenance(x), more),
      x.control ? x.control() : null);
  }
  let drawerCat = 'look';
  function settings(cat, focusId) {
    if (cat) drawerCat = cat;
    const existing = $('.drawer.open');
    if (existing && focusId) { existing.remove(); $$('.scrim').forEach((s) => s.remove()); }
    else closeLayer();
    const scrim = h('div.scrim', { onclick: () => closeLayer() });
    const panel = h('div.setpanel');
    const sb = searchBar('Search every setting', 'Search settings', '.drawer .setrow');
    const rail = h('div.setrail', { role: 'tablist', 'aria-label': 'Setting categories' });
    function drawRail() {
      rail.replaceChildren(...CATS.filter(([id]) => REG.settings.some((x) => x.cat === id)).map(([id, label, icon]) =>
        h('button.railkey', { type: 'button', role: 'tab', 'aria-selected': String(id === drawerCat), onclick: () => { drawerCat = id; $('input', sb).value = ''; drawRail(); drawPanel(); } }, h('span.lamp' + (id === drawerCat ? '.on' : '')), ic(icon, 16), label)));
    }
    function drawPanel(skip) {
      const q = $('input', sb).value;
      const list = q ? REG.settings : REG.settings.filter((x) => x.cat === drawerCat);
      const groups = CATS.filter(([id]) => list.some((x) => x.cat === id));
      panel.replaceChildren(...groups.flatMap(([id, label]) => [h('div.eyebrow.setcat', label), ...list.filter((x) => x.cat === id).map(settingRow)]));
      if (!skip && sb._search) sb._search.refresh();
    }
    const d = h('aside.drawer', { role: 'dialog', 'aria-modal': 'true', 'aria-label': 'Site settings' },
      h('div.row', dialogTitle('🎛️', 'Site settings'), h('span.grow'), h('button.iconkey', { type: 'button', 'aria-label': 'Close settings', onclick: closeLayer }, ic('x', 20))),
      sb, rail, panel);
    document.body.append(scrim, d);
    drawRail(); drawPanel();
    const api = wireSearch(sb, { onchange: (m) => {
      const q = $('input', sb).value; const inCat = REG.settings.filter((x) => x.cat === drawerCat).length;
      if ((q && $$('.setrow', panel).length !== REG.settings.length) || (!q && $$('.setrow', panel).length !== inCat)) drawPanel(true);
      let n = 0; $$('.setrow', panel).forEach((r) => { const ok = m(r.dataset.search); r.hidden = !ok; if (ok) n++; });
      $$('.setcat', panel).forEach((c) => { let s2 = c.nextElementSibling; let any = false; while (s2 && !s2.classList.contains('setcat')) { if (!s2.hidden) any = true; s2 = s2.nextElementSibling; } c.hidden = !any; });
      return n; } });
    sb._search = api;
    on('changed', () => { if (d.isConnected) { const y = panel.scrollTop; drawPanel(); panel.scrollTop = y; } });
    requestAnimationFrame(() => d.classList.add('open'));
    if (focusId) setTimeout(() => flash($(`#set-${focusId}`)), 320); else $('input', sb).focus();
  }

  // ---------- Right-click menus on every element, with a filter and regex builder ----------
  function ctxMenu(target, x, y) {
    closeLayer();
    const opener = document.activeElement;
    const items = REG.menus.flatMap((fn) => { try { return fn(target) || []; } catch (e) { console.error(e); return []; } });
    const m = h('div.ctxmenu', { role: 'menu', 'aria-label': 'Actions for this element' });
    const list = h('div.ctxlist');
    const sb = searchBar('Filter this menu', 'Filter this menu');
    let lastGroup = null;
    const rows = items.map((it) => {
      const sep = it.group && it.group !== lastGroup && lastGroup !== null ? h('div.ctxsep', { role: 'separator' }) : null; lastGroup = it.group || lastGroup || '';
      const row = h('div.ctxitem', { role: 'menuitem', tabindex: '-1', 'data-search': `${it.t} ${it.keys || ''}`, 'aria-keyshortcuts': it.shortcut ? it.shortcut.join('+') : null,
        onclick: (e) => { if (e.target.closest('.live')) return; if (it.run) { close(); it.run(target); } } },
        ic(it.icon || 'bolt', 16), h('span.ct', it.t), it.control ? h('span.live', it.control()) : it.shortcut ? kbd(it.shortcut) : null);
      return sep ? [sep, row] : [row];
    }).flat();
    list.append(...rows);
    m.append(sb, list);
    document.body.append(m);
    const r = m.getBoundingClientRect();
    m.style.left = `${Math.max(8, Math.min(innerWidth - r.width - 8, x))}px`;
    m.style.top = `${Math.max(8, Math.min(innerHeight - r.height - 8, y))}px`;
    const api = wireSearch(sb, { items: () => $$('.ctxitem', list), text: (el) => el.dataset.search });
    function close() { m.remove(); document.removeEventListener('pointerdown', away, true); opener?.focus?.({ preventScroll: true }); }
    const away = (e) => { if (!m.contains(e.target)) close(); };
    setTimeout(() => document.addEventListener('pointerdown', away, true), 0);
    let sel = -1;
    m.addEventListener('keydown', (e) => {
      const vis = $$('.ctxitem', list).filter((el) => !el.hidden);
      if (e.key === 'ArrowDown' || e.key === 'ArrowUp') { e.preventDefault(); sel = (sel + (e.key === 'ArrowDown' ? 1 : -1) + vis.length) % Math.max(1, vis.length); vis.forEach((el, i) => el.classList.toggle('sel', i === sel)); vis[sel]?.scrollIntoView({ block: 'nearest' }); }
      else if (e.key === 'Enter' && vis[sel]) { e.preventDefault(); vis[sel].click(); }
      else if (e.key === 'Escape') { e.preventDefault(); e.stopPropagation(); if (api.input.value) api.set(''); else close(); }
    });
    api.input.focus();
  }
  document.addEventListener('contextmenu', (e) => {
    if (e.shiftKey || e.target.closest('.ctxmenu,input,textarea,[contenteditable]')) return; // Shift keeps the browser's own menu
    e.preventDefault(); ctxMenu(e.target, e.clientX, e.clientY);
  });
  let press = null;
  document.addEventListener('touchstart', (e) => { if (e.touches.length !== 1 || e.target.closest('input,textarea,[contenteditable],.ctxmenu')) return; const tt = e.touches[0]; press = setTimeout(() => { press = null; ctxMenu(e.target, tt.clientX, tt.clientY); }, 600); }, { passive: true });
  ['touchend', 'touchmove', 'touchcancel'].forEach((ev) => document.addEventListener(ev, () => { if (press) { clearTimeout(press); press = null; } }, { passive: true }));
  document.addEventListener('keydown', (e) => {
    if (e.key === 'ContextMenu' || (e.shiftKey && e.key === 'F10')) { const el = document.activeElement && document.activeElement !== document.body ? document.activeElement : $('main'); const r = el.getBoundingClientRect(); e.preventDefault(); ctxMenu(el, r.left + 12, r.bottom); }
  });

  function toggleTheme() { S.theme = S.theme === 'light' ? 'dark' : 'light'; save(); apply(); emit('changed'); notify(S.theme === 'light' ? 'theme.light' : 'theme.dark', {}, 'sun'); }

  // ---------- Messages: five funny levels in each language, the facts stay the same ----------
  const M = (id, en, yue) => message(id, { en, yue });
  M('theme.light', ['Light theme on.', 'Light theme on. Easier on bright rooms.', 'Lights up. The control room just got a window.', 'Light theme on. Someone opened the blast shutters.', 'Light theme ON. The reactor room is now a sunroom. Sunglasses optional.'],
    ['已開淺色主題。', '已開淺色主題，光猛啲易睇啲。', '開燈喇，控制室開咗扇窗。', '淺色主題開咗，有人打開咗防爆閘。', '淺色主題開晒！反應堆變咗陽光房，太陽眼鏡自備。']);
  M('theme.dark', ['Dark theme on.', 'Dark theme on. Easy on the eyes.', 'Lights down. Proper control room mood.', 'Dark theme on. The warning lamps look scarier now.', 'Dark theme ON. Back in the bunker where the red buttons glow best.']
    , ['已開深色主題。', '已開深色主題，對眼舒服啲。', '熄燈，控制室氣氛返晒嚟。', '深色主題開咗，警告燈睇落更加恐怖。', '深色主題開晒！返返地堡，紅掣喺度最靚。']);
  M('accent', ['Accent set to {name}.', 'Accent set to {name}. Lamps and keys updated.', 'Accent set to {name}. Every lamp got repainted.', 'Accent set to {name}. The maintenance crew is still dripping paint.', 'Accent set to {name}! Every lamp, key and warning light just got a makeover.'],
    ['主色已轉做{name}。', '主色已轉做{name}，燈同掣都跟住轉。', '主色轉咗做{name}，所有燈都重新油過。', '主色轉咗做{name}，維修師傅仲喺度滴緊油。', '主色轉晒做{name}！燈、掣、警告燈全部換新裝。']);
  M('motion.on', ['Animations on.', 'Animations on.', 'Animations on. The dials are moving again.', 'Animations on. Things spin, flash and wobble again.', 'Animations ON! Needles swing, radar sweeps, everything dramatic again.'],
    ['已開動畫。', '已開動畫。', '動畫開咗，錶又識郁喇。', '動畫開咗，又轉又閃又震。', '動畫開晒！指針擺、雷達掃，全部戲劇化返晒。']);
  M('motion.off', ['Animations off.', 'Animations off. Everything holds still.', 'Animations off. The control room is calm and still.', 'Animations off. The needles took a tea break.', 'Animations OFF. Every needle froze mid-swing like a statue.'],
    ['已關動畫。', '已關動畫，所有嘢都定晒。', '動畫關咗，控制室靜晒。', '動畫關咗，指針去咗飲茶。', '動畫關晒！所有指針凍結晒，好似雕像咁。']);
  M('density.compact', ['Compact layout on.', 'Compact layout on. More fits on screen.', 'Compact layout on. Panels squeezed closer.', 'Compact layout on. The panels are sitting shoulder to shoulder.', 'Compact layout ON! Panels packed tighter than a rush-hour MTR car.'],
    ['已開緊湊排版。', '已開緊湊排版，一版睇多啲。', '緊湊排版開咗，面板擠埋啲。', '緊湊排版開咗，面板膊頭貼膊頭。', '緊湊排版開晒！面板逼過繁忙時間嘅港鐵。']);
  M('density.comfortable', ['Comfortable layout on.', 'Comfortable layout on. More room around panels.', 'Comfortable layout on. Panels can breathe again.', 'Comfortable layout on. Everybody step back a little.', 'Comfortable layout ON! The panels got their personal space back.'],
    ['已開舒適排版。', '已開舒適排版，面板之間闊啲。', '舒適排版開咗，面板透得返氣。', '舒適排版開咗，大家行開少少。', '舒適排版開晒！面板攞返私人空間。']);
  M('sound.on', ['Sound on.', 'Sound on. Controls click and alarms sound.', 'Sound on. Every switch clicks now.', 'Sound on. Brace for beeps.', 'Sound ON! Clicks, beeps and sirens fully armed.'],
    ['已開聲效。', '已開聲效，掣會有聲，警報會響。', '聲效開咗，每個掣都會咔一聲。', '聲效開咗，準備聽嗶嗶聲。', '聲效開晒！咔聲、嗶聲、警報全部就位。']);
  M('sound.off', ['Sound off.', 'Sound off. Controls stay quiet.', 'Sound off. Silent running.', 'Sound off. The sirens are on mute.', 'Sound OFF. Stealth mode: not even a click.'],
    ['已關聲效。', '已關聲效，掣唔會出聲。', '聲效關咗，靜靜哋運作。', '聲效關咗，警報都靜音咗。', '聲效關晒！潛行模式，一聲都冇。']);
  M('settings.reset', ['Settings reset to defaults.', 'Settings reset to the defaults.', 'Settings reset. Factory fresh.', 'Settings reset. The control room forgot everything you taught it.', 'Settings RESET! Back to factory fresh, like it just rolled off the line.'],
    ['設定已還原做預設。', '設定已還原做預設值。', '設定還原咗，好似新買咁。', '設定還原咗，控制室唔記得晒你教過佢嘅嘢。', '設定還原晒！啱啱出廠咁新淨。']);
  M('cover.open', ['Cover open. Press again to open the demo.', 'Cover open. Press again to open the demo.', 'Cover open. Press again to open the demo, if you dare.', 'Cover lifted. Press again to open the demo. It is fake, promise.', 'COVER OPEN! Press again to open the demo. Totally fake account, totally real drama.'],
    ['蓋已打開。再撳一下開示範。', '蓋已打開，再撳一下就開示範。', '蓋開咗，夠膽就再撳一下開示範。', '蓋揭開咗，再撳一下開示範，係假嘅，保證。', '蓋開晒！再撳一下開示範，帳戶係假，氣氛係真。']);
  M('demo.reset', ['Demo reset.', 'Demo reset. Nothing kept.', 'Demo reset. Fresh fake account ready.', 'Demo reset. The fake account grew back.', 'Demo RESET! The fake account respawned like nothing happened.'],
    ['示範已重設。', '示範已重設，乜都冇留低。', '示範重設咗，新嘅假帳戶準備好。', '示範重設咗，假帳戶又生返晒出嚟。', '示範重設晒！假帳戶好似乜都冇發生過咁復活。']);
  M('demo.needgroup', ['Switch on at least one group first.', 'Switch on at least one group first.', 'Switch on at least one group first. Nothing to scan yet.', 'Switch on at least one group first. The scanner has nothing to chew on.', 'Switch on at least one group first! The scanner is starving.'],
    ['請先開最少一組。', '請先開最少一組。', '請先開最少一組，未有嘢可以掃。', '請先開最少一組，掃描器冇嘢好咬。', '請先開最少一組！掃描器餓到肚扁。']);
  M('demo.plan', ['Plan ready: {n} would be removed.', 'Plan ready: {n} would be removed.', 'Plan ready: {n} would be removed. Still only a dry run.', 'Plan ready: {n} would be removed. Relax, it is a dry run.', 'Plan READY: {n} would be removed! Dry run, so nothing actually exploded.'],
    ['計劃準備好：會刪除 {n} 個。', '計劃準備好：會刪除 {n} 個。', '計劃準備好：會刪除 {n} 個，仲係試行。', '計劃準備好：會刪除 {n} 個，放心，係試行。', '計劃準備好：會刪除 {n} 個！試行嚟，乜都冇真係爆。']);
  M('features.ready', ['Showing ready features only.', 'Showing ready features only.', 'Showing ready features only. The rest are still cooking.', 'Showing ready features only. The half-baked ones went back in the oven.', 'Ready features ONLY! Unfinished ones are hiding in the kitchen.'],
    ['只顯示已完成功能。', '只顯示已完成嘅功能。', '只顯示已完成功能，其他仲煮緊。', '只顯示已完成功能，半生熟嘅返咗焗爐。', '只顯示完成品！未完成嘅匿晒喺廚房。']);
  M('features.all', ['Showing every feature.', 'Showing every feature.', 'Showing every feature, finished or not.', 'Showing every feature, including the ones still in the oven.', 'EVERY feature on show! Finished, cooking and half-baked alike.'],
    ['顯示所有功能。', '顯示所有功能。', '顯示所有功能，完成咗定未都有。', '顯示所有功能，連仲喺焗爐嗰啲都有。', '全部功能出晒嚟！完成、煮緊、半生熟都有。']);
  M('types.cc', ['Showing Cloud Control types only.', 'Showing Cloud Control types only.', 'Showing Cloud Control types only.', 'Showing Cloud Control types only. The rest stepped aside.', 'Cloud Control types ONLY! Everyone else wait outside.'],
    ['只顯示 Cloud Control 類型。', '只顯示 Cloud Control 類型。', '只顯示 Cloud Control 類型。', '只顯示 Cloud Control 類型，其他企埋一邊。', '淨係 Cloud Control 類型！其他出去等。']);
  M('types.all', ['Showing every type.', 'Showing every type.', 'Showing every resource type.', 'Showing every resource type. Full roster.', 'EVERY resource type on parade!'],
    ['顯示所有類型。', '顯示所有類型。', '顯示所有資源類型。', '顯示所有資源類型，全部出齊。', '所有資源類型巡遊出場！']);
  M('copied', ['Copied.', 'Copied to the clipboard.', 'Copied. Ready to paste.', 'Copied. The clipboard is holding it tight.', 'COPIED! The clipboard is guarding it with its life.'],
    ['已複製。', '已複製到剪貼簿。', '複製咗，可以貼喇。', '複製咗，剪貼簿揸實咗。', '複製晒！剪貼簿用生命守住佢。']);
  M('lang', ['Language set to {name}.', 'Language set to {name}.', 'Language set to {name}. Every label switched.', 'Language set to {name}. The control room is now multilingual.', 'Language set to {name}! The whole control room just learned new words.'],
    ['語言已轉做{name}。', '語言已轉做{name}。', '語言轉咗做{name}，所有標籤都轉晒。', '語言轉咗做{name}，控制室識多國語言。', '語言轉晒做{name}！成個控制室學咗新詞。']);
  M('funny', ['{name} funny level set to {n}.', '{name} funny level set to {n}.', '{name} funny level set to {n}. Wording updated.', '{name} funny level set to {n}. The jokes department got the memo.', '{name} funny level cranked to {n}! The joke department is on full alert.'],
    ['{name}搞笑程度設為 {n}。', '{name}搞笑程度設為 {n}。', '{name}搞笑程度設為 {n}，字眼已更新。', '{name}搞笑程度設為 {n}，搞笑部收到通知。', '{name}搞笑程度扭到 {n}！搞笑部全面戒備。']);

  // ---------- Built-in settings ----------
  const ACCENTS = [['#FFB300', 'Amber'], ['#FF3D00', 'Red'], ['#39FF88', 'Green'], ['#00E5FF', 'Cyan'], ['#D0BCFF', 'Violet']];
  const accentName = (v) => (ACCENTS.find(([c]) => c === (v || '#FFB300')) || [0, v])[1];
  function seg(opts, val, change, label) {
    return h('div.segs', { role: 'radiogroup', 'aria-label': label }, opts.map(([v, l]) => h('button.seg', { type: 'button', role: 'radio', 'aria-checked': String(v === val), onclick: (e) => { $$('.seg', e.currentTarget.parentElement).forEach((b) => b.setAttribute('aria-checked', String(b === e.currentTarget))); change(v); } }, l)));
  }
  function slider(min, max, val, change, label) {
    const out = h('span.sval', String(val));
    const inp = h('input.knobslider', { type: 'range', min, max, step: 1, value: val, 'aria-label': label, oninput: (e) => { out.textContent = e.target.value; }, onchange: (e) => change(Number(e.target.value)) });
    return h('span.sliderwrap', inp, out);
  }
  setting({ id: 'theme', cat: 'look', key: 'theme', t: 'Light theme', d: 'Switch between the dark control room and a light one.', explain: 'Dark is built in. Light swaps the panels to pale glass with the same lamps and keys. Your choice is kept in this browser only.', keys: 'dark light mode colour', fmt: (v) => (v === 'light' ? 'Light' : 'Dark'), control: () => lever('', S.theme === 'light', (v) => { set('theme', v ? 'light' : 'dark'); notify(v ? 'theme.light' : 'theme.dark', {}, 'sun'); }) });
  setting({ id: 'accent', cat: 'look', key: 'accent', t: 'Accent', d: 'Colour of lamps, keys and highlights.', explain: 'Changes the colour used for lit lamps, pressed keys, focus rings and highlights on every page. Red, green and cyan keep their warning meanings either way.', keys: 'colour color amber red green cyan violet', fmt: accentName,
    control: () => h('div.swatches', ACCENTS.map(([c, n]) => h('button.swatch', { type: 'button', 'aria-label': n, 'aria-pressed': String((S.accent || '#FFB300') === c), style: { background: c, color: c }, onclick: () => { set('accent', c === '#FFB300' ? '' : c); notify('accent', { name: lang() === 'yue' ? t(n) : n.toLowerCase() }); } }))) });
  setting({ id: 'motion', cat: 'motion', key: 'motion', t: 'Animations', d: 'Moving needles, radar sweeps and dramatic effects.', explain: 'When off, every animation stops and numbers appear at once. The site also stops animating when your system asks for reduced motion, whatever this says.', keys: 'motion animation reduce', fmt: (v) => (v === false ? 'Off' : 'On'), control: () => lever('', S.motion !== false, (v) => { set('motion', v); notify(v ? 'motion.on' : 'motion.off'); }) });
  setting({ id: 'density', cat: 'motion', key: 'density', t: 'Compact layout', d: 'Tighter spacing so more fits on the screen.', explain: 'Shrinks the gaps between panels, cards and rows. Text size stays the same.', keys: 'density compact spacing', fmt: (v) => (v === 'compact' ? 'Compact' : 'Comfortable'), control: () => lever('', S.density === 'compact', (v) => { set('density', v ? 'compact' : 'comfortable'); notify(v ? 'density.compact' : 'density.comfortable'); }) });
  setting({ id: 'sound', cat: 'motion', key: 'sound', t: 'Sound effects', d: 'Clicks on switches and alarms on big buttons.', explain: 'Short synthesised sounds made in your browser. Nothing is downloaded. Off by default.', keys: 'sound audio beep', fmt: (v) => (v ? 'On' : 'Off'), control: () => lever('', S.sound, (v) => { set('sound', v); beep(880, 80); notify(v ? 'sound.on' : 'sound.off'); }) });
  setting({ id: 'palsize', cat: 'motion', key: 'palSize', t: 'Search window size', d: 'Open Search everything as a card or across the whole window.', explain: 'The card is the default. The full window shows more results at once. You can also switch with the expand key inside the search window.', keys: 'palette size full card', fmt: (v) => (v === 'full' ? 'Full window' : 'Card'), control: () => seg([['card', 'Card'], ['full', 'Full window']], S.palSize, (v) => set('palSize', v), 'Search window size') });
  const LANGS = [['en', 'English'], ['yue', '廣東話'], ['both', 'Both']];
  setting({ id: 'lang', cat: 'lang', key: 'lang', t: 'Language', d: 'English, Hong Kong Cantonese, or both side by side.', explain: 'Both keeps English first with Cantonese in smaller text beside short labels and under longer text. Resource type names and code stay in English.', keys: 'language cantonese english chinese both translate 廣東話 中文', fmt: (v) => (LANGS.find((x) => x[0] === v) || LANGS[0])[1],
    control: () => (school() ? h('span.small.muted', 'English only while School mode is on') : seg(LANGS, S.lang, (v) => { set('lang', v); loadDict().then(() => { busy = true; translate(); busy = false; notify('lang', { name: (LANGS.find((x) => x[0] === v) || LANGS[0])[1] }); }); }, 'Language')) });
  setting({ id: 'funnyEn', cat: 'lang', key: 'funnyEn', t: 'English funny level', d: '1 is fully serious, 5 is the most playful. Starts at 5.', explain: 'Changes how messages are worded in English, warnings and safety messages included. The facts in every message stay exactly the same at every level.', keys: 'funny humour humor joke playful serious english', fmt: String, control: () => (school() ? h('span.small.muted', 'Serious while School mode is on') : slider(1, 5, S.funnyEn, (v) => { set('funnyEn', v); notify('funny', { name: 'English', n: v }); }, 'English funny level')) });
  setting({ id: 'funnyYue', cat: 'lang', key: 'funnyYue', t: 'Cantonese funny level', d: '1 is fully serious, 5 is the most playful. Starts at 5.', explain: 'The Cantonese wording has its own level, so you can keep one language serious and the other playful. Facts never change.', keys: 'funny humour cantonese 搞笑 廣東話', fmt: String, control: () => (school() ? h('span.small.muted', 'Serious while School mode is on') : slider(1, 5, S.funnyYue, (v) => { set('funnyYue', v); notify('funny', { name: 'Cantonese', n: v }); }, 'Cantonese funny level')) });
  setting({ id: 'dialogEmoji', cat: 'lang', key: 'dialogEmoji', t: 'Show emojis in dialogs and message boxes', d: 'One emoji beside each dialog title. Never in buttons or labels.', explain: 'Adds a single emoji next to the title of windows like Search everything and Site settings. Buttons, labels and screen reader names never get emoji.', keys: 'emoji dialog title', fmt: (v) => (v ? 'On' : 'Off'), control: () => lever('', S.dialogEmoji, (v) => set('dialogEmoji', v)) });
  setting({ id: 'tour', cat: 'help', t: 'Tour this page', d: 'A short guided tour of the panels on this page.', explain: 'The tour shows once on your first visit to each page. Tap outside the tip or press Escape to end it at any time.', keys: 'tour guide help', control: () => h('button.btn.tonal.small', { type: 'button', onclick: () => { closeLayer(); tour(true); } }, ic('map', 16), 'Start the tour') });
  setting({ id: 'reset', cat: 'help', t: 'Reset site settings', d: 'Put every setting on this site back to its default.', explain: 'Clears what this site saved in your browser: theme, accent, motion, layout, sound, language, funny levels and tour progress. Nothing else is touched.', keys: 'reset defaults clear', control: () => h('button.btn.tonal.small', { type: 'button', onclick: () => { for (const k of Object.keys(S)) delete S[k]; Object.assign(S, JSON.parse(JSON.stringify(DEFAULTS))); save(); apply(); emit('changed'); busy = true; translate(); busy = false; closeLayer(); notify('settings.reset'); } }, 'Reset settings') });

  // ---------- Built-in commands ----------
  command({ id: 'palette', g: 'Commands', t: 'Search everything', icon: 'search', shortcut: ['Ctrl', 'Shift', 'F'], run: palette, keys: 'find palette' });
  command({ id: 'settings', g: 'Commands', t: 'Open site settings', icon: 'gear', shortcut: ['Ctrl', ','], run: () => settings(), keys: 'preferences options' });
  command({ id: 'theme', g: 'Commands', t: 'Switch light or dark', icon: 'sun', shortcut: ['Alt', 'T'], run: () => toggleTheme(), keys: 'theme dark light' });
  command({ id: 'tour', g: 'Commands', t: 'Start the tour', icon: 'map', run: () => tour(true), keys: 'guide help' });
  command({ id: 'pagesearch', g: 'Commands', t: 'Search this page', icon: 'search', shortcut: ['/'], run: () => { const i = $('main .searchx input'); if (i) i.focus(); else palette(); }, keys: 'filter find' });
  command({ id: 'print', g: 'Commands', t: 'Print this page', icon: 'print', shortcut: ['Ctrl', 'P'], run: () => print(), keys: 'pdf paper' });
  command({ id: 'top', g: 'Commands', t: 'Back to the top', icon: 'bolt', shortcut: ['Alt', 'Home'], run: () => scrollTo({ top: 0, behavior: 'smooth' }), keys: 'scroll' });
  command({ id: 'lang-en', g: 'Commands', t: 'Language: English', icon: 'globe', run: () => { set('lang', 'en'); busy = true; translate(); busy = false; notify('lang', { name: 'English' }); } });
  command({ id: 'lang-yue', g: 'Commands', t: 'Language: Cantonese', icon: 'globe', run: () => { set('lang', 'yue'); loadDict().then(() => { busy = true; translate(); busy = false; notify('lang', { name: '廣東話' }); }); }, keys: '廣東話 中文' });
  command({ id: 'lang-both', g: 'Commands', t: 'Language: English and Cantonese', icon: 'globe', run: () => { set('lang', 'both'); loadDict().then(() => { busy = true; translate(); busy = false; notify('lang', { name: 'Both' }); }); }, keys: 'bilingual both' });

  // ---------- Built-in menu items ----------
  const copyText = (s) => (navigator.clipboard ? navigator.clipboard.writeText(s) : Promise.reject()).then(() => notify('copied')).catch(() => toast('Copy failed. Select the text and copy it yourself.', 'warning'));
  menu((el) => {
    const out = [];
    const sel = String(getSelection() || '').trim();
    const block = el.closest('a,button,h1,h2,h3,p,li,td,th,.card,article,section,.tag,.chip') || el;
    const text = norm(sel || block.innerText || block.textContent || '').slice(0, 400);
    const link = el.closest('a[href]');
    const anchor = el.closest('[id]');
    if (text) out.push({ group: 'this', t: sel ? 'Copy selection' : 'Copy this text', icon: 'copy', shortcut: sel ? ['Ctrl', 'C'] : null, run: () => copyText(text) });
    if (link) out.push({ group: 'this', t: 'Copy link address', icon: 'link', run: () => copyText(link.href) }, { group: 'this', t: 'Open link in a new tab', icon: 'link', run: () => open(link.href, '_blank', 'noopener') });
    if (anchor && anchor.id && anchor.id !== 'main') out.push({ group: 'this', t: 'Copy a link to this part', icon: 'link', run: () => copyText(`${location.origin}${location.pathname}#${anchor.id}`) });
    if (text) out.push({ group: 'this', t: 'Search the site for this', icon: 'search', run: () => { palette().then(() => { const i = $('.palette input'); if (i) { i.value = text.slice(0, 60); i.dispatchEvent(new Event('input')); } }); } });
    out.push({ group: 'site', t: 'Search everything', icon: 'search', shortcut: ['Ctrl', 'Shift', 'F'], run: palette },
      { group: 'site', t: 'Dark theme', icon: 'sun', keys: 'light theme', control: () => lever('', S.theme !== 'light', (v) => { set('theme', v ? 'dark' : 'light'); notify(v ? 'theme.dark' : 'theme.light', {}, 'sun'); }) },
      { group: 'site', t: 'Animations', icon: 'bolt', control: () => lever('', S.motion !== false, (v) => { set('motion', v); notify(v ? 'motion.on' : 'motion.off'); }) },
      { group: 'site', t: 'Language', icon: 'globe', keys: 'english cantonese both', control: () => seg(LANGS, S.lang, (v) => { set('lang', v); loadDict().then(() => { busy = true; translate(); busy = false; }); }, 'Language') },
      { group: 'site', t: 'Site settings', icon: 'gear', shortcut: ['Ctrl', ','], run: () => settings() },
      { group: 'site', t: 'Print this page', icon: 'print', shortcut: ['Ctrl', 'P'], run: () => print() },
      { group: 'site', t: 'Start the tour', icon: 'map', run: () => tour(true) });
    return out;
  });
  if (S.lang !== 'en' && !school()) loadDict().then(() => { busy = true; translate(); busy = false; });

  // ---------- Tour (once per page, can be replayed) ----------
  const TOURS = {
    common: [['.searchkey', 'Search everything', 'Press Ctrl Shift F on any page to find pages, features, settings, commands and docs. Right-click anything for its own menu.'], ['[data-open="settings"]', 'Site settings', 'Every setting by category: look, language and funny levels, focus, accessibility, schedules and more. Funny levels change wording only, never facts.']],
    home: [['[data-console]', 'The reactor console', 'Lift the cover on the big red button to open the live demo.']],
    features: [['.searchwrap', 'Search with patterns', 'Type to filter, or press the Regex key to build a pattern from blocks.']],
    demo: [['#demo-panel', 'Set the run', 'Turn the dials and flip the levers, then press Scan. Everything here is fake.']],
    types: [['.searchwrap', 'Find a type', 'Search the full list. The Regex key opens the block builder.']],
    download: [['.plat', 'Pick your platform', 'Each button points at the newest build on GitHub.']],
  };
  function tour(force) {
    const steps = [...(TOURS[page] || []), ...TOURS.common].filter(([sel]) => $(sel));
    if (!steps.length || (!force && S.toured[page])) return;
    S.toured[page] = true; save();
    let i = 0, scrolled = false; const ring = h('div.tourring'); const tip = h('div.tourtip', { role: 'dialog', 'aria-label': 'Tour' });
    document.body.append(ring, tip);
    // Any tap outside the tip, or Escape anywhere, closes the tour, so the dimmed layer can never get stuck.
    const outside = (e) => { if (!tip.contains(e.target)) end(); };
    const esc = (e) => { if (e.key === 'Escape') end(); };
    const end = () => { ring.remove(); tip.remove(); window.removeEventListener('resize', show); document.removeEventListener('pointerdown', outside, true); document.removeEventListener('keydown', esc); };
    function show() {
      if (!tip.isConnected) return;
      const [sel, title, body] = steps[i]; const el = $(sel); let r = el.getBoundingClientRect();
      // Scroll once per step. A target taller than the screen (the console on a phone) is lined up with the top instead of retried forever.
      if (!scrolled && (r.top < 0 || r.bottom > innerHeight)) { scrolled = true; el.scrollIntoView({ block: r.height > innerHeight * 0.6 ? 'start' : 'center', behavior: 'instant' }); setTimeout(show, 60); return; }
      r = el.getBoundingClientRect();
      const top = Math.max(6, r.top - 6), bottom = Math.min(innerHeight - 6, r.bottom + 6);
      Object.assign(ring.style, { left: `${Math.max(6, r.left - 6)}px`, top: `${top}px`, width: `${Math.min(innerWidth - 12, r.width + 12)}px`, height: `${Math.max(0, bottom - top)}px` });
      tip.replaceChildren(h('div.eyebrow', { style: { fontSize: '11px' } }, `Tour ${i + 1} of ${steps.length}`), h('b', title), h('span.small', { style: { color: '#cfc8d6' } }, body),
        h('div.row', h('button.btn.small', { type: 'button', onclick: () => { i++; scrolled = false; if (i >= steps.length) end(); else show(); } }, i + 1 === steps.length ? 'Done' : 'Next'), h('button.btn.tonal.small', { type: 'button', onclick: end }, 'Skip')));
      const th = tip.offsetHeight || 200, tw = tip.offsetWidth || 340;
      let ty = r.bottom + 14 + th < innerHeight ? r.bottom + 14 : r.top - 14 - th;
      if (ty < 12) ty = innerHeight - th - 12; // no room above or below: pin the tip to the bottom of the screen
      Object.assign(tip.style, { left: `${Math.max(12, Math.min(innerWidth - tw - 12, r.left))}px`, top: `${ty}px` });
      $('.btn', tip).focus({ preventScroll: true });
    }
    window.addEventListener('resize', show); document.addEventListener('keydown', esc);
    setTimeout(() => document.addEventListener('pointerdown', outside, true), 0);
    show();
  }

  // ---------- Gauges and readouts ----------
  function setGauge(g, frac, text) {
    const n = $('.needle', g); const deg = -90 + Math.max(0, Math.min(1, frac)) * 180;
    n.style.animation = 'none'; n.style.setProperty('--n', `${deg}deg`); n.style.transform = `rotate(${deg}deg)`;
    if (text != null) $('[data-val]', g).textContent = text;
  }
  function countUp(el, to, ms = 900, pad = 0) {
    if (root.classList.contains('still') || matchMedia('(prefers-reduced-motion: reduce)').matches) { el.textContent = String(to).padStart(pad, '0'); return; }
    const t0 = performance.now();
    const step = (t) => { const k = Math.min(1, (t - t0) / ms); el.textContent = String(Math.round(to * (1 - (1 - k) ** 3))).padStart(pad, '0'); if (k < 1) requestAnimationFrame(step); };
    requestAnimationFrame(step);
  }

  // ---------- Shared wiring ----------
  document.addEventListener('click', (e) => {
    const o = e.target.closest('[data-open]'); if (o) { e.preventDefault(); if (o.dataset.open === 'palette') palette(); else settings(); return; }
    const a = e.target.closest('[data-act="theme"]'); if (a) { toggleTheme(); }
  });
  document.addEventListener('keydown', (e) => {
    const k = e.key.toLowerCase();
    if ((e.ctrlKey || e.metaKey) && e.shiftKey && k === 'f') { e.preventDefault(); palette(); return; }
    for (const c of REG.commands) { const sc = c.shortcut; if (!sc || c.id === 'palette') continue; const want = sc[sc.length - 1].toLowerCase(); if (k === want && !!e.shiftKey === sc.includes('Shift') && !!(e.ctrlKey || e.metaKey) === sc.includes('Ctrl') && !!e.altKey === sc.includes('Alt') && (sc.length > 1 || !e.target.closest('input,textarea,select,[contenteditable]'))) { e.preventDefault(); c.run(); return; } }
    if (k === 'escape' && ($('.scrim') || $('.drawer') || $('.ctxmenu'))) { closeLayer(); return; }
    if (k === '/' && !e.target.closest('input,textarea,select,[contenteditable]')) { const i = $('main .searchx input'); if (i) { e.preventDefault(); i.focus(); } }
  });
  if (page !== 'types') $$('main .searchwrap[data-filter]').forEach((w) => wireSearch(w));
  $$('[data-count]').forEach((el) => countUp(el, Number(el.dataset.count)));

  // Feature category chips and the ready-only lever.
  $$('[data-chipfilter]').forEach((bar) => {
    const cats = () => $$(bar.dataset.chipfilter);
    $$('[data-cat]', bar).forEach((c) => c.addEventListener('click', () => {
      $$('[data-cat]', bar).forEach((x) => { x.classList.toggle('on', x === c); x.setAttribute('aria-pressed', String(x === c)); });
      cats().forEach((s) => { s.hidden = c.dataset.cat !== 'all' && s.dataset.cat !== c.dataset.cat; });
    }));
  });
  $$('[data-readyonly]').forEach((inp) => inp.addEventListener('change', () => {
    $$(inp.dataset.readyonly).forEach((c) => { if (c.dataset.ready === 'False') { if (inp.checked) c.dataset.hideBy = '1'; else delete c.dataset.hideBy; } });
    const w = $('main .searchwrap'); if (w && w._search) w._search.refresh();
    notify(inp.checked ? 'features.ready' : 'features.all');
  }));

  // ---------- Home: the big red button ----------
  const red = $('[data-bigred]');
  if (red) red.addEventListener('click', () => {
    if (!red.classList.contains('open')) { red.classList.add('open'); beep(220, 200, 'sawtooth'); notify('cover.open', {}, 'warning'); return; }
    document.body.classList.add('red-alert'); beep(110, 500, 'sawtooth', 0.06);
    setTimeout(() => { location.href = 'demo.html'; }, root.classList.contains('still') ? 0 : 650);
  });

  // ---------- Live demo (fake data, runs only in this browser) ----------
  if (page === 'demo') {
    const POOL = {
      compute: [['EC2Instance', 'i-'], ['EC2Volume', 'vol-'], ['LambdaFunction', 'fn-'], ['EC2Snapshot', 'snap-'], ['ECSCluster', 'ecs-'], ['AutoScalingGroup', 'asg-']],
      storage: [['S3Bucket', 'bucket-'], ['EFSFileSystem', 'fs-'], ['S3Object', 'obj-'], ['BackupVault', 'vault-']],
      network: [['EC2VPC', 'vpc-'], ['EC2Subnet', 'subnet-'], ['EC2SecurityGroup', 'sg-'], ['ELBv2', 'alb-'], ['EC2NATGateway', 'nat-'], ['EC2InternetGateway', 'igw-']],
      data: [['RDSInstance', 'db-'], ['DynamoDBTable', 'table-'], ['SQSQueue', 'queue-'], ['ElastiCacheCluster', 'cache-']],
    };
    const REGIONS = ['us-east-1', 'us-east-2', 'us-west-1', 'us-west-2', 'ca-central-1', 'eu-west-1', 'eu-west-2', 'eu-central-1', 'eu-north-1', 'ap-south-1', 'ap-northeast-1', 'ap-northeast-2', 'ap-southeast-1', 'ap-southeast-2', 'sa-east-1', 'me-central-1', 'af-south-1'];
    const term = $('[data-term]'); const units = $('#units'); const [gRemove, gKeep] = $$('.gauge');
    const lamp = (k, on) => $(`[data-lamp="${k}"]`).classList.toggle('on', on);
    $$('[data-dial]').forEach((r) => {
      const upd = () => { $(`[data-out="${r.dataset.dial}"]`).textContent = r.value; r.parentElement.querySelector('[data-dialknob]').style.transform = `rotate(${-135 + 270 * (r.value - r.min) / (r.max - r.min)}deg)`; };
      r.addEventListener('input', upd); upd();
    });
    let seed = 7; const rnd = () => { seed = (seed * 16807) % 2147483647; return seed / 2147483647; };
    const hex = (n) => Array.from({ length: n }, () => '0123456789abcdef'[Math.floor(rnd() * 16)]).join('');
    let busy = false;
    function line(cls, txt) { term.append(h(`div${cls ? '.' + cls : ''}`, txt)); term.scrollTop = term.scrollHeight; }
    function reset() { term.replaceChildren(h('div.d', '$ aws-nuke run --config demo.yaml'), h('div.d', 'Waiting for Scan.')); units.replaceChildren(); setGauge(gRemove, 0, '0'); setGauge(gKeep, 0, '0'); $('[data-seg="found"]').textContent = '0000'; $('[data-seg="sev"]').textContent = 'IDLE'; ['scan', 'done', 'kept'].forEach((k) => lamp(k, false)); }
    $('[data-reset]').addEventListener('click', () => { if (!busy) { reset(); notify('demo.reset'); } });
    $('[data-scan]').addEventListener('click', async () => {
      if (busy) return; busy = true; seed = 7 + Number($('[data-dial="size"]').value) * 31 + Number($('[data-dial="regions"]').value);
      const groups = $$('[data-group]').filter((x) => x.checked).map((x) => x.dataset.group);
      if (!groups.length) { notify('demo.needgroup', {}, 'warning'); busy = false; return; }
      const keepTag = $('[data-keeptag]').checked; const regions = REGIONS.slice(0, Number($('[data-dial="regions"]').value)); const size = Number($('[data-dial="size"]').value);
      reset(); term.replaceChildren(h('div.d', '$ aws-nuke run --config demo.yaml'));
      lamp('scan', true); line('w', 'aws-nuke is running in dry run mode. Nothing will be removed.'); line('d', 'Account 000000000000 (alias demo-sandbox). This is fake data.');
      const plan = [];
      for (const reg of regions) for (const g of groups) for (const [type, pre] of POOL[g]) {
        const n = Math.floor(rnd() * (size + 1.5)); for (let i = 0; i < n; i++) plan.push({ reg, type, id: pre + hex(5), keep: keepTag && rnd() < 0.18 });
      }
      const still = root.classList.contains('still'); const delay = still ? 0 : Math.max(4, 900 / Math.max(1, plan.length));
      let removed = 0; let kept = 0;
      for (const p of plan) {
        if (p.keep) { kept++; line('g', `${p.reg} - ${p.type} - ${p.id} - filtered by tag keep=true`); } else { removed++; line('r', `${p.reg} - ${p.type} - ${p.id} - would remove`); }
        units.append(h(`div.unit.${p.keep ? 'kept' : 'doomed'}`, { 'data-search': `${p.type} ${p.id} ${p.reg}` }, p.type, h('br'), p.id));
        $('[data-seg="found"]').textContent = String(removed + kept).padStart(4, '0');
        if (delay) await new Promise((r) => setTimeout(r, delay));
      }
      const total = removed + kept;
      setGauge(gRemove, total ? removed / Math.max(total, 120) * 1.4 : 0, String(removed)); setGauge(gKeep, total ? kept / Math.max(total, 40) * 2 : 0, String(kept));
      const sev = removed === 0 ? 'NONE' : removed < 25 ? 'LOW' : removed < 80 ? 'MED' : removed < 200 ? 'HIGH' : 'FULL';
      $('[data-seg="sev"]').textContent = sev;
      line('', `Scan complete: ${total} found, ${removed} would be removed, ${kept} kept by filters.`);
      line('w', removed ? `A real run of this size would ask for the ${({ LOW: 'hold to confirm', MED: 'cut the wires', HIGH: 'two keys and a slider', FULL: 'launch code' })[sev]} confirmation in the app.` : 'Nothing would be removed.');
      lamp('scan', false); lamp('done', true); lamp('kept', kept > 0);
      const w = $('main .searchwrap[data-filter="#units .unit"]'); if (w && w._search) w._search.refresh();
      notify('demo.plan', { n: removed }, removed ? 'warning' : 'check'); busy = false;
    });
  }

  // ---------- Resource types ----------
  if (page === 'types') {
    (async () => {
      const body = $('#typerows'); const foot = $('[data-typesfoot]');
      let d;
      try { d = await (await fetch('assets/data/types.json')).json(); } catch { foot.textContent = 'The type list could not be loaded. Try reloading the page.'; return; }
      const keys = Object.keys(d.types).sort((a, b) => a.localeCompare(b));
      body.replaceChildren(...keys.map((k) => h('tr', { id: k, 'data-svc': d.services[k] || '', 'data-kind': d.types[k], 'data-search': `${k} ${d.services[k] || ''}` },
        h('td.mono', k), h('td', d.services[k] || ''), h('td', h(`span.tag.${d.types[k] === 'CloudControl' ? 'cyan' : 'ok'}`, d.types[k] === 'CloudControl' ? 'Cloud Control' : 'Account')))));
      const shownSeg = $('[data-seg="shown"]');
      let svc = ''; let ccOnly = false;
      const wrap = $('main .searchwrap');
      const api = wireSearch(wrap, {
        items: () => $$('#typerows tr'),
        sample: () => keys,
        onchange: (m) => {
          let n = 0;
          for (const tr of $$('#typerows tr')) { const ok = m(tr.dataset.search) && (!svc || tr.dataset.svc === svc) && (!ccOnly || tr.dataset.kind === 'CloudControl'); tr.hidden = !ok; if (ok) n++; }
          shownSeg.textContent = String(n).padStart(3, '0'); foot.textContent = `${n} of ${keys.length} types shown. The list comes from the same data file the app uses.`;
          return n;
        },
      });
      const services = [...new Set(Object.values(d.services))].sort();
      const chips = $('[data-services]');
      chips.replaceChildren(h('button.chip.on', { type: 'button', 'aria-pressed': 'true', 'data-svc': '' }, 'All services'), ...services.map((s) => h('button.chip', { type: 'button', 'aria-pressed': 'false', 'data-svc': s }, s)));
      chips.addEventListener('click', (e) => { const c = e.target.closest('[data-svc]'); if (!c) return; svc = c.dataset.svc; $$('.chip', chips).forEach((x) => { x.classList.toggle('on', x === c); x.setAttribute('aria-pressed', String(x === c)); }); api.refresh(); });
      $('[data-cconly]').addEventListener('change', (e) => { ccOnly = e.target.checked; api.refresh(); notify(ccOnly ? 'types.cc' : 'types.all'); });
      api.refresh(); countUp(shownSeg, keys.length, 900, 3);
      if (location.hash) { const tr = document.getElementById(decodeURIComponent(location.hash.slice(1))); if (tr) { api.set(tr.id); tr.scrollIntoView({ block: 'center' }); tr.style.outline = '2px solid var(--acc)'; } }
    })();
  }

  // ---------- Downloads, read live from GitHub releases ----------
  if (page === 'download') {
    (async () => {
      const status = $('[data-relstatus]'); const list = $('#rellist'); const empty = $('[data-relempty]');
      const mb = (n) => `${(n / 1048576).toFixed(1)} MB`;
      let rels = [];
      try {
        const r = await fetch('https://api.github.com/repos/Ding-Ding-Projects/material-aws-nuke/releases?per_page=30', { headers: { Accept: 'application/vnd.github+json' } });
        if (!r.ok) throw new Error(String(r.status));
        rels = (await r.json()).filter((x) => !x.draft && /^desktop-v/.test(x.tag_name));
      } catch {
        status.className = 'tag err'; status.replaceChildren(ic('warning', 14), 'GitHub could not be reached. The buttons open the releases page instead.'); list.replaceChildren(); return;
      }
      if (!rels.length) {
        status.className = 'tag'; status.replaceChildren('No build has been published yet'); list.replaceChildren(); empty.hidden = false;
        $$('[data-size]').forEach((s) => { s.textContent = 'Not published yet'; }); return;
      }
      const newest = rels[0]; const ver = (newest.tag_name.match(/^desktop-v([\d.]+)/) || [])[1] || '';
      status.className = 'tag ok'; status.replaceChildren(h('span.lamp.on'), `Newest build: ${newest.name || newest.tag_name}`);
      $('[data-reltag]').textContent = new Date(newest.published_at).toLocaleString([], { dateStyle: 'medium', timeStyle: 'short' });
      $$('[data-ver]').forEach((v) => { v.textContent = ver; });
      $$('[data-asset]').forEach((a) => {
        const ext = a.dataset.asset; const card = a.closest('.card'); const size = $('[data-size]', card);
        const asset = rels.flatMap((x) => x.assets.map((s) => ({ s, x }))).find(({ s }) => s.name.endsWith(ext));
        if (asset) { a.href = asset.s.browser_download_url; size.textContent = `${asset.s.name} (${mb(asset.s.size)})${asset.x !== newest ? ', from an earlier build' : ''}`; }
        else { a.href = newest.html_url; size.textContent = 'Not in a published build yet. The button opens the release page.'; a.classList.add('tonal'); }
      });
      list.replaceChildren(...rels.map((x, i) => h('article.card', { 'data-search': `${x.name} ${x.tag_name} ${x.assets.map((a) => a.name).join(' ')}` },
        h('div.row', { style: { justifyContent: 'space-between' } }, h('h3', x.name || x.tag_name), h(`span.tag.${i ? 'cyan' : 'ok'}`, i ? 'Older' : 'Newest')),
        h('div.small.muted', new Date(x.published_at).toLocaleString([], { dateStyle: 'medium', timeStyle: 'short' })),
        h('div.row.chips', x.assets.length ? x.assets.map((a) => h('a.chip', { href: a.browser_download_url }, ic('check', 14), `${a.name.split('.').pop()} ${mb(a.size)}`)) : h('span.small.muted', 'No files attached')),
        h('a.btn.tonal.small', { href: x.html_url }, 'Release notes'))));
      const w = $('main .searchwrap[data-filter="#rellist .card"]'); if (w && w._search) w._search.refresh();
    })();
  }

  // First visit to a page: the tour, after the page settles.
  setTimeout(() => tour(false), 900);
  window.MAN = { toast, palette, settings, tour };
  window.Site = { h, ic, $, $$, S, DEFAULTS, save, apply, set, on, emit, toast, notify, say, message, strings, t, lang, school, translate, loadDict, wireSearch, searchBar, lever, kbd, flash, dialogTitle, closeLayer, palette, settings, setting, command, menu, tour, beep, page, CATS, REG };
  document.dispatchEvent(new CustomEvent('site-ready'));
})();
