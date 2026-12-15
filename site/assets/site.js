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

  // ---------- Palette (Ctrl K) ----------
  let paletteIndex = null;
  async function loadIndex() {
    if (paletteIndex) return paletteIndex;
    const idx = [];
    try { idx.push(...await (await fetch('assets/data/search.json')).json()); } catch { /* offline */ }
    idx.push({ g: 'Actions', t: 'Switch light or dark', a: 'theme' }, { g: 'Actions', t: 'Open site settings', a: 'settings' }, { g: 'Actions', t: 'Start the tour', a: 'tour' });
    try {
      const d = await (await fetch('assets/data/types.json')).json();
      for (const k of Object.keys(d.types)) idx.push({ g: 'Resource types', t: k, u: `types.html#${encodeURIComponent(k)}`, s: d.services[k] || '' });
    } catch { /* offline */ }
    paletteIndex = idx; return idx;
  }
  const GROUPICON = { Pages: 'page', Features: 'bolt', Safety: 'shield', Docs: 'book', 'Resource types': 'list', Actions: 'gear' };
  function closeLayer() { $$('.scrim').forEach((s) => s.remove()); const d = $('.drawer'); if (d) { d.classList.remove('open'); setTimeout(() => d.remove(), 300); } }
  async function palette() {
    closeLayer();
    const scrim = h('div.scrim', { onclick: (e) => { if (e.target === scrim) closeLayer(); } });
    const results = h('div.results', { role: 'listbox', 'aria-label': 'Results' });
    const sb = h('div.searchwrap', h('div.searchx', ic('search', 20), h('input', { type: 'search', placeholder: 'Pages, features, resource types, docs', 'aria-label': 'Search everything' }), h('span.hits', { 'aria-live': 'polite' }),
      h('button.rxkey', { type: 'button', 'data-k': 'case', 'aria-pressed': 'false', title: 'Match case' }, 'Aa'), h('button.rxkey', { type: 'button', 'data-k': 'rx', 'aria-pressed': 'false', title: 'Regular expression and builder' }, '.*  Regex')));
    const box = h('div.palette', { role: 'dialog', 'aria-modal': 'true', 'aria-label': 'Search everything' },
      h('div.row', h('span.eyebrow', { style: { fontSize: '11px' } }, 'Search everything'), h('span.grow'), h('span.kbd', 'Esc')), sb, results);
    scrim.append(box); document.body.append(scrim);
    const idx = await loadIndex();
    let sel = 0; let shown = [];
    const draw = (matcher) => {
      const hits = idx.filter((x) => matcher(`${x.t} ${x.s || ''}`));
      const q = $('input', sb).value;
      shown = (q ? hits : idx.filter((x) => x.g !== 'Resource types')).slice(0, 40);
      let last = '';
      results.replaceChildren(...shown.flatMap((x, i) => {
        const out = [];
        if (x.g !== last) { out.push(h('div.grp', x.g)); last = x.g; }
        out.push(h(x.u ? 'a.res' : 'button.res', { href: x.u, type: x.u ? null : 'button', role: 'option', 'aria-selected': String(i === sel), onclick: () => run(x) }, ic(GROUPICON[x.g] || 'page', 18), x.t, h('small', x.s || x.g)));
        return out;
      }));
      if (!shown.length) results.replaceChildren(h('div.small.muted', { style: { padding: '12px' } }, 'Nothing matches. Try fewer letters, or turn off the regex key.'));
      return hits.length;
    };
    const api = wireSearch(sb, { items: () => idx, text: (x) => x.t, sample: () => idx.slice(0, 200).map((x) => x.t), onchange: (m) => { sel = 0; return draw(m); } });
    draw(() => true);
    function run(x) { closeLayer(); if (x.a === 'theme') toggleTheme(); else if (x.a === 'settings') settings(); else if (x.a === 'tour') tour(true); }
    api.input.addEventListener('keydown', (e) => {
      const opts = $$('.res', results);
      if (e.key === 'ArrowDown' || e.key === 'ArrowUp') { e.preventDefault(); sel = (sel + (e.key === 'ArrowDown' ? 1 : -1) + opts.length) % Math.max(1, opts.length); opts.forEach((o, i) => o.setAttribute('aria-selected', String(i === sel))); opts[sel]?.scrollIntoView({ block: 'nearest' }); }
      if (e.key === 'Enter' && opts[sel]) { e.preventDefault(); opts[sel].click(); }
    });
    api.input.focus();
  }

  // ---------- Settings drawer ----------
  function toggleTheme() { S.theme = S.theme === 'light' ? 'dark' : 'light'; save(); apply(); toast(S.theme === 'light' ? 'Light theme on' : 'Dark theme on', 'sun'); }
  function settings() {
    closeLayer();
    const scrim = h('div.scrim', { onclick: () => closeLayer() });
    const row = (t, d, ctrl, cat) => h('div.setrow', { 'data-search': `${t} ${d} ${cat}` }, h('div', h('div.t', t), h('div.d', d)), ctrl);
    const accents = [['#FFB300', 'Amber'], ['#FF3D00', 'Red'], ['#39FF88', 'Green'], ['#00E5FF', 'Cyan'], ['#D0BCFF', 'Violet']];
    const sw = h('div.swatches', accents.map(([c, n]) => h('button.swatch', { type: 'button', 'aria-label': n, 'aria-pressed': String((S.accent || '#FFB300') === c), style: { background: c, color: c },
      onclick: (e) => { S.accent = c === '#FFB300' ? '' : c; save(); apply(); $$('.swatch', sw).forEach((b) => b.setAttribute('aria-pressed', String(b === e.currentTarget))); toast(`Accent set to ${n.toLowerCase()}`); } })));
    const sb = h('div.searchwrap', { 'data-filter': '.drawer .setrow' }, h('div.searchx', ic('search', 20), h('input', { type: 'search', placeholder: 'Search settings', 'aria-label': 'Search settings' }), h('span.hits', { 'aria-live': 'polite' }),
      h('button.rxkey', { type: 'button', 'data-k': 'case', 'aria-pressed': 'false' }, 'Aa'), h('button.rxkey', { type: 'button', 'data-k': 'rx', 'aria-pressed': 'false' }, '.*  Regex')));
    const d = h('aside.drawer', { role: 'dialog', 'aria-modal': 'true', 'aria-label': 'Site settings' },
      h('div.row', h('h2', { style: { margin: 0, font: '800 20px var(--head)' } }, 'Site settings'), h('span.grow'), h('button.iconkey', { type: 'button', 'aria-label': 'Close settings', onclick: closeLayer }, ic('x', 20))),
      sb,
      h('div.eyebrow', { style: { fontSize: '11px' } }, 'Look'),
      row('Light theme', 'Dark is the default', lever('', S.theme === 'light', (v) => { S.theme = v ? 'light' : 'dark'; save(); apply(); toast(v ? 'Light theme on' : 'Dark theme on', 'sun'); }), 'look'),
      row('Accent', 'Colour of lamps and keys', sw, 'look colour color'),
      h('div.eyebrow', { style: { fontSize: '11px' } }, 'Motion and layout'),
      row('Animations', 'Off also follows your system setting', lever('', S.motion !== false, (v) => { S.motion = v; save(); apply(); toast(v ? 'Animations on' : 'Animations off'); }), 'motion'),
      row('Compact layout', 'Tighter spacing', lever('', S.density === 'compact', (v) => { S.density = v ? 'compact' : 'comfortable'; save(); apply(); toast(v ? 'Compact layout on' : 'Comfortable layout on'); }), 'layout density'),
      row('Sound effects', 'Clicks and alarms on controls', lever('', S.sound, (v) => { S.sound = v; save(); beep(880, 80); toast(v ? 'Sound on' : 'Sound off'); }), 'sound audio'),
      h('div.row', h('button.btn.tonal.small', { type: 'button', onclick: () => { closeLayer(); tour(true); } }, ic('map', 16), 'Start the tour'),
        h('button.btn.tonal.small', { type: 'button', onclick: () => { for (const k of Object.keys(S)) delete S[k]; Object.assign(S, { theme: 'dark', accent: '', motion: true, density: 'comfortable', sound: false, toured: {} }); save(); apply(); closeLayer(); toast('Settings reset'); } }, 'Reset settings')));
    document.body.append(scrim, d);
    wireSearch(sb);
    requestAnimationFrame(() => d.classList.add('open'));
    $('input', sb).focus();
  }

  // ---------- Tour (once per page, can be replayed) ----------
  const TOURS = {
    common: [['.searchkey', 'Search everything', 'Press Ctrl K on any page to find pages, features, resource types and docs.'], ['[data-open="settings"]', 'Site settings', 'Switch theme, accent colour, animations, layout and sound.']],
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
    if ((e.ctrlKey || e.metaKey) && (k === 'k' || (e.shiftKey && k === 'f'))) { e.preventDefault(); palette(); return; }
    if (k === 'escape' && ($('.scrim') || $('.drawer'))) { closeLayer(); return; }
    if (k === '/' && !e.target.closest('input,textarea')) { const i = $('main .searchx input'); if (i) { e.preventDefault(); i.focus(); } }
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
    toast(inp.checked ? 'Showing ready features only' : 'Showing every feature');
  }));

  // ---------- Home: the big red button ----------
  const red = $('[data-bigred]');
  if (red) red.addEventListener('click', () => {
    if (!red.classList.contains('open')) { red.classList.add('open'); beep(220, 200, 'sawtooth'); toast('Cover open. Press again to open the demo.', 'warning'); return; }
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
    $('[data-reset]').addEventListener('click', () => { if (!busy) { reset(); toast('Demo reset'); } });
    $('[data-scan]').addEventListener('click', async () => {
      if (busy) return; busy = true; seed = 7 + Number($('[data-dial="size"]').value) * 31 + Number($('[data-dial="regions"]').value);
      const groups = $$('[data-group]').filter((x) => x.checked).map((x) => x.dataset.group);
      if (!groups.length) { toast('Switch on at least one group first', 'warning'); busy = false; return; }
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
      toast(`Plan ready: ${removed} would be removed`, removed ? 'warning' : 'check'); busy = false;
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
      $('[data-cconly]').addEventListener('change', (e) => { ccOnly = e.target.checked; api.refresh(); toast(ccOnly ? 'Showing Cloud Control types only' : 'Showing every type'); });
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
})();
