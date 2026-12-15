/* Material aws-nuke website: appearance and layout module.
   Per-element appearance editor, the infinite colour picker with a colour translator and a rainbow,
   logo and title customization, floating panels (quick settings, accessibility tools, site updates),
   overlay treatment, foldable filters, accessibility sizing, the important-button shine,
   granular motion controls, the tidy-up reminder, "update coming soon" and the live scan chart.
   Everything is kept in this browser only. No libraries, no tracking. */
(() => {
  'use strict';
  const Site = window.Site;
  if (!Site) return;
  const { h, $, $$, S } = Site;
  const root = document.documentElement;
  const page = Site.page || document.body.dataset.page || '';
  const LS = (k, fb) => { try { const v = localStorage.getItem(k); return v == null ? fb : JSON.parse(v); } catch { return fb; } };
  const LSset = (k, v) => { try { localStorage.setItem(k, JSON.stringify(v)); return true; } catch { return false; } };
  const LSdel = (k) => { try { localStorage.removeItem(k); } catch { /* private mode */ } };
  const clone = (o) => JSON.parse(JSON.stringify(o));
  const clamp = (v, a, b) => Math.min(b, Math.max(a, v));
  const num = (v, fb) => (Number.isFinite(Number(v)) ? Number(v) : fb);
  const t = (s) => Site.t(s);
  const reducedOS = () => matchMedia('(prefers-reduced-motion: reduce)').matches;
  const still = () => root.classList.contains('still') || root.classList.contains('low-stim') || root.classList.contains('lowstim') || S.lowStim === true || reducedOS();
  const clock = (d) => new Date(d).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', second: '2-digit', hour12: false });
  const clockShort = (d) => new Date(d).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', hour12: false });
  const dur = (ms) => { ms = Math.max(0, Math.round(ms / 1000)); const m = Math.floor(ms / 60); const s = ms % 60; return m ? `${m} min ${String(s).padStart(2, '0')} s` : `${s} s`; };

  // ---------- Extra icons (24 by 24, stroked like the core set) ----------
  const ICX = {
    pin: '<path d="M12 17v5M9 3h6l-1 6 4 4H6l4-4z"/>',
    move: '<path d="M5 9l-3 3 3 3M9 5l3-3 3 3M15 19l-3 3-3-3M19 9l3 3-3 3M2 12h20M12 2v20"/>',
    palette: '<circle cx="13.5" cy="6.5" r="1.5"/><circle cx="17.5" cy="10.5" r="1.5"/><circle cx="8.5" cy="7.5" r="1.5"/><circle cx="6.5" cy="12.5" r="1.5"/><path d="M12 2a10 10 0 0 0 0 20c1.1 0 2-.9 2-2 0-.5-.2-1-.5-1.3-.3-.4-.5-.8-.5-1.3 0-1.1.9-2 2-2h2.4A5.6 5.6 0 0 0 22 9.8C22 5.5 17.5 2 12 2z"/>',
    undo: '<path d="M9 14 4 9l5-5"/><path d="M4 9h11a5 5 0 0 1 0 10h-3"/>',
    redo: '<path d="m15 14 5-5-5-5"/><path d="M20 9H9a5 5 0 0 0 0 10h3"/>',
    download: '<path d="M12 3v12M7 10l5 5 5-5M5 21h14"/>',
    upload: '<path d="M12 21V9M7 14l5-5 5 5M5 3h14"/>',
    dropper: '<path d="m2 22 1-1h3l9-9"/><path d="M3 21v-3l9-9"/><path d="m15 6 3.4-3.4a2.1 2.1 0 1 1 3 3L18 9l.4.4a2.1 2.1 0 1 1-3 3l-3.8-3.8a2.1 2.1 0 1 1 3-3z"/>',
    eyeoff: '<path d="M3 3l18 18"/><path d="M10.6 5.1A10 10 0 0 1 12 5c6.4 0 10 7 10 7a17 17 0 0 1-3.2 4M6.6 6.6A17 17 0 0 0 2 12s3.6 7 10 7a9.7 9.7 0 0 0 5.4-1.6"/><path d="M9.9 9.9a3 3 0 0 0 4.2 4.2"/>',
    chevron: '<path d="m6 9 6 6 6-6"/>',
    image: '<rect x="3" y="3" width="18" height="18" rx="2"/><circle cx="9" cy="9" r="2"/><path d="m21 15-5-5L5 21"/>',
    speaker: '<path d="M11 5 6 9H2v6h4l5 4z"/><path d="M15.5 8.5a5 5 0 0 1 0 7M19 5a10 10 0 0 1 0 14"/>',
    pause: '<path d="M7 4h3v16H7zM14 4h3v16h-3z"/>',
    play: '<path d="m6 4 14 8-14 8z"/>',
    stop: '<rect x="5" y="5" width="14" height="14" rx="1"/>',
    broom: '<path d="m14 4 6-2-2 6"/><path d="M20 2 11 11"/><path d="M11 11c-3 0-7 2-8 9 4 0 8-1 10-4l-2-5z"/>',
    refresh: '<path d="M21 12a9 9 0 1 1-3-6.7L21 8"/><path d="M21 3v5h-5"/>',
    sliders: '<path d="M4 21v-7M4 10V3M12 21v-9M12 8V3M20 21v-5M20 12V3M1 14h6M9 8h6M17 16h6"/>',
    keyboard: '<rect x="2" y="6" width="20" height="12" rx="2"/><path d="M6 10h.01M10 10h.01M14 10h.01M18 10h.01M7 14h10"/>',
    chart: '<path d="M3 3v18h18"/><path d="m7 15 4-4 3 3 6-7"/>',
    contrast: '<circle cx="12" cy="12" r="10"/><path d="M12 2v20a10 10 0 0 0 0-20z" fill="currentColor"/>',
    text: '<path d="M4 20h4M6 20 12 4l6 16M16 20h4M8.5 14h7"/>',
    resize: '<path d="M21 15v6h-6M21 21l-7-7M3 9V3h6M3 3l7 7"/>',
  };
  function ic(name, size = 18) {
    if (!ICX[name]) return Site.ic(name, size);
    const s = Site.ic('page', size); s.innerHTML = ICX[name]; return s;
  }

  // Toasts take the core icon names; our extra names map to the nearest core one.
  const KINDS = { palette: 'eye', image: 'eye', pin: 'target', text: 'page', keyboard: 'help', download: 'check', upload: 'check', refresh: 'check', speaker: 'help', broom: 'check', chart: 'bolt', access: 'access' };
  const note = (id, vars = {}, kind) => Site.notify(id, vars, KINDS[kind] || kind);

  // ---------- Small controls shared by every panel ----------
  // Segmented control: real radio semantics, Left and Right move the choice.
  function seg(opts, val, change, label) {
    const g = h('div.segs.apx-segs', { role: 'radiogroup', 'aria-label': label });
    const btns = opts.map(([v, l]) => h('button.seg', { type: 'button', role: 'radio', 'aria-checked': String(v === val), tabindex: v === val ? '0' : '-1', 'data-v': String(v),
      onclick: (e) => pick(e.currentTarget) }, l));
    function pick(b) { btns.forEach((x) => { x.setAttribute('aria-checked', String(x === b)); x.tabIndex = x === b ? 0 : -1; }); change(opts[btns.indexOf(b)][0]); }
    g.addEventListener('keydown', (e) => {
      if (!['ArrowLeft', 'ArrowRight', 'ArrowUp', 'ArrowDown'].includes(e.key)) return;
      e.preventDefault(); e.stopPropagation();
      const i = btns.indexOf(document.activeElement); const j = (i + (e.key === 'ArrowLeft' || e.key === 'ArrowUp' ? -1 : 1) + btns.length) % btns.length;
      btns[j].focus(); pick(btns[j]);
    });
    if (!btns.some((b) => b.tabIndex === 0) && btns[0]) btns[0].tabIndex = 0;
    g.append(...btns); return g;
  }
  // Fader with a live readout. input fires while dragging (quiet preview), change when let go.
  function fader(min, max, step, val, { input, change, fmt = String, label, width }) {
    const out = h('span.sval', fmt(val));
    const inp = h('input.knobslider', { type: 'range', min, max, step, value: val, 'aria-label': label, 'aria-valuetext': fmt(val),
      style: width ? { width } : null,
      oninput: (e) => { const v = Number(e.target.value); out.textContent = fmt(v); inp.setAttribute('aria-valuetext', fmt(v)); if (input) input(v); },
      onchange: (e) => { if (change) change(Number(e.target.value)); } });
    return h('span.sliderwrap', inp, out);
  }
  // Lever switch with a real name and the switch role, so a screen reader hears its label and state.
  const lev = (label, on, change) => { const l = Site.lever('', on, change); const i = $('input', l); i.setAttribute('role', 'switch'); i.setAttribute('aria-label', label); return l; };
  const keybtn = (label, icon, onclick, extra = {}) => h(`button.btn.tonal.small${extra.cls ? '.' + extra.cls : ''}`, { type: 'button', onclick, title: extra.title || null, 'aria-label': extra.aria || null, disabled: extra.disabled || null }, icon ? ic(icon, 16) : null, label);
  const iconkey = (label, icon, onclick, pressed) => h('button.iconkey.small', { type: 'button', 'aria-label': label, title: label, 'aria-pressed': pressed == null ? null : String(!!pressed), onclick }, ic(icon, 18));
  const field = (value, { label, placeholder, maxlength = 60, oninput, onchange, cls = '' }) => h(`input.apx-in${cls}`, { type: 'text', value: value || '', 'aria-label': label, placeholder: placeholder || '', maxlength, spellcheck: 'false', oninput, onchange });
  const lampTag = (text, tone) => h(`span.tag${tone ? '.' + tone : ''}`, h(`span.lamp.on${tone === 'err' ? '.red' : tone === 'cyan' ? '.cyan' : tone === 'warn' ? '.amber' : ''}`), text);
  function download(name, text, type = 'application/json') {
    const a = h('a', { href: URL.createObjectURL(new Blob([text], { type })), download: name });
    document.body.append(a); a.click(); setTimeout(() => { URL.revokeObjectURL(a.href); a.remove(); }, 500);
  }
  function pickFile(accept, cb) {
    const inp = h('input', { type: 'file', accept, style: { position: 'fixed', left: '-9999px' } });
    inp.addEventListener('change', () => { const f = inp.files && inp.files[0]; inp.remove(); if (f) cb(f); });
    document.body.append(inp); inp.click();
  }
  const copyText = (s, id = 'apx.copied', vars = {}) => (navigator.clipboard ? navigator.clipboard.writeText(s) : Promise.reject()).then(() => note(id, vars, 'copy')).catch(() => note('apx.copyfail', {}, 'warning'));

  // ---------- Append-only local history (bounded, newest last) ----------
  const HKEY = 'man-site-history';
  function history(what, detail = '') {
    const list = LS(HKEY, []); list.push({ at: Date.now(), page, what, detail: String(detail).slice(0, 300) });
    while (list.length > 500) list.shift();
    LSset(HKEY, list); Site.emit('apx-history');
  }

  // ---------- Settings this module owns (declared before they are read) ----------
  const D = {
    looks: {}, accentCustom: '', accentRainbow: false,
    rainbow: { level: 4, dir: 'normal', range: 'full', from: 0, to: 360, sat: 90, light: 60, stepped: false },
    colorRecent: [], colorSaved: [],
    lookFont: '', lookHead: '', lookMono: '', lookRound: 100, lookGlow: 55, lookGlass: 55, lookFx: true,
    logoMode: 'preset', logoPreset: 'atom', logoText: 'AN', logoBg: '', logoFg: '', logoTitle: '', logoSub: '',
    panelRects: {}, pinned: [], overlayStyle: 'blur',
    folds: {},
    a11yText: 100, a11yScale: 100, a11yLines: 'normal', a11yContrast: false, a11yLinks: false, a11yFocus: 'normal', a11yFont: 'off', a11yTargets: false, a11yButton: true, a11yRate: 1, a11yVoice: '',
    shine: true, motionSpeed: 100,
    mBg: true, mLamps: true, mEntrance: true, mNeedles: true, mTicker: true, mStripes: true, mGlitch: true, mChart: true,
    mess: true, messHours: 3, messQuiet: '22-7', messName: '',
    siteUpdates: true,
    chartWindow: 'all', chartSeries: { found: true, remove: true, kept: true },
    apxEpoch: '',
  };
  for (const [k, v] of Object.entries(D)) { Site.DEFAULTS[k] = clone(v); if (!(k in S)) S[k] = clone(v); }
  // Older or hand-edited saves are filled in and clamped, never trusted raw.
  function sane() {
    const rb = Object.assign(clone(D.rainbow), typeof S.rainbow === 'object' && S.rainbow ? S.rainbow : {});
    rb.level = clamp(Math.round(num(rb.level, 4)), 1, 10); rb.from = clamp(num(rb.from, 0), 0, 360); rb.to = clamp(num(rb.to, 360), 0, 720);
    rb.sat = clamp(num(rb.sat, 90), 0, 100); rb.light = clamp(num(rb.light, 60), 10, 90); rb.stepped = !!rb.stepped;
    if (!['normal', 'reverse', 'alternate'].includes(rb.dir)) rb.dir = 'normal';
    if (!['full', 'warm', 'cool', 'custom'].includes(rb.range)) rb.range = 'full';
    S.rainbow = rb;
    for (const k of ['looks', 'panelRects', 'folds', 'chartSeries']) if (!S[k] || typeof S[k] !== 'object' || Array.isArray(S[k])) S[k] = clone(D[k]);
    for (const k of ['colorRecent', 'colorSaved', 'pinned']) if (!Array.isArray(S[k])) S[k] = [];
    S.a11yText = clamp(num(S.a11yText, 100), 80, 200); S.a11yScale = clamp(num(S.a11yScale, 100), 75, 200);
    S.messHours = clamp(num(S.messHours, 3), 3, 48); S.motionSpeed = clamp(num(S.motionSpeed, 100), 25, 400);
    S.lookRound = clamp(num(S.lookRound, 100), 0, 250); S.lookGlow = clamp(num(S.lookGlow, 55), 0, 100); S.lookGlass = clamp(num(S.lookGlass, 55), 10, 100);
  }
  sane();
  const setq = (k, v) => Site.set(k, v, true); // live preview without redrawing the settings drawer

  // ---------- Colour maths: one pure set of functions used by every picker and the rainbow ----------
  const NAMED = 'aliceblue:f0f8ff,antiquewhite:faebd7,aqua:00ffff,aquamarine:7fffd4,azure:f0ffff,beige:f5f5dc,bisque:ffe4c4,black:000000,blanchedalmond:ffebcd,blue:0000ff,blueviolet:8a2be2,brown:a52a2a,burlywood:deb887,cadetblue:5f9ea0,chartreuse:7fff00,chocolate:d2691e,coral:ff7f50,cornflowerblue:6495ed,cornsilk:fff8dc,crimson:dc143c,cyan:00ffff,darkblue:00008b,darkcyan:008b8b,darkgoldenrod:b8860b,darkgray:a9a9a9,darkgreen:006400,darkkhaki:bdb76b,darkmagenta:8b008b,darkolivegreen:556b2f,darkorange:ff8c00,darkorchid:9932cc,darkred:8b0000,darksalmon:e9967a,darkseagreen:8fbc8f,darkslateblue:483d8b,darkslategray:2f4f4f,darkturquoise:00ced1,darkviolet:9400d3,deeppink:ff1493,deepskyblue:00bfff,dimgray:696969,dodgerblue:1e90ff,firebrick:b22222,floralwhite:fffaf0,forestgreen:228b22,fuchsia:ff00ff,gainsboro:dcdcdc,ghostwhite:f8f8ff,gold:ffd700,goldenrod:daa520,gray:808080,green:008000,greenyellow:adff2f,honeydew:f0fff0,hotpink:ff69b4,indianred:cd5c5c,indigo:4b0082,ivory:fffff0,khaki:f0e68c,lavender:e6e6fa,lavenderblush:fff0f5,lawngreen:7cfc00,lemonchiffon:fffacd,lightblue:add8e6,lightcoral:f08080,lightcyan:e0ffff,lightgoldenrodyellow:fafad2,lightgray:d3d3d3,lightgreen:90ee90,lightpink:ffb6c1,lightsalmon:ffa07a,lightseagreen:20b2aa,lightskyblue:87cefa,lightslategray:778899,lightsteelblue:b0c4de,lightyellow:ffffe0,lime:00ff00,limegreen:32cd32,linen:faf0e6,magenta:ff00ff,maroon:800000,mediumaquamarine:66cdaa,mediumblue:0000cd,mediumorchid:ba55d3,mediumpurple:9370db,mediumseagreen:3cb371,mediumslateblue:7b68ee,mediumspringgreen:00fa9a,mediumturquoise:48d1cc,mediumvioletred:c71585,midnightblue:191970,mintcream:f5fffa,mistyrose:ffe4e1,moccasin:ffe4b5,navajowhite:ffdead,navy:000080,oldlace:fdf5e6,olive:808000,olivedrab:6b8e23,orange:ffa500,orangered:ff4500,orchid:da70d6,palegoldenrod:eee8aa,palegreen:98fb98,paleturquoise:afeeee,palevioletred:db7093,papayawhip:ffefd5,peachpuff:ffdab9,peru:cd853f,pink:ffc0cb,plum:dda0dd,powderblue:b0e0e6,purple:800080,rebeccapurple:663399,red:ff0000,rosybrown:bc8f8f,royalblue:4169e1,saddlebrown:8b4513,salmon:fa8072,sandybrown:f4a460,seagreen:2e8b57,seashell:fff5ee,sienna:a0522d,silver:c0c0c0,skyblue:87ceeb,slateblue:6a5acd,slategray:708090,snow:fffafa,springgreen:00ff7f,steelblue:4682b4,tan:d2b48c,teal:008080,thistle:d8bfd8,tomato:ff6347,turquoise:40e0d0,violet:ee82ee,wheat:f5deb3,white:ffffff,whitesmoke:f5f5f5,yellow:ffff00,yellowgreen:9acd32'
    .split(',').map((x) => x.split(':'));
  const NAMEMAP = Object.fromEntries(NAMED);
  const C = {};
  C.toLin = (c) => { const a = Math.abs(c); return Math.sign(c) * (a <= 0.04045 ? a / 12.92 : ((a + 0.055) / 1.055) ** 2.4); };
  C.toGam = (c) => { const a = Math.abs(c); return Math.sign(c) * (a <= 0.0031308 ? 12.92 * a : 1.055 * a ** (1 / 2.4) - 0.055); };
  const mul = (m, v) => [m[0][0] * v[0] + m[0][1] * v[1] + m[0][2] * v[2], m[1][0] * v[0] + m[1][1] * v[1] + m[1][2] * v[2], m[2][0] * v[0] + m[2][1] * v[1] + m[2][2] * v[2]];
  const M_RGB_XYZ = [[0.41239079926595934, 0.357584339383878, 0.1804807884018343], [0.21263900587151027, 0.715168678767756, 0.07219231536073371], [0.01933081871559182, 0.11919477979462598, 0.9505321522496607]];
  const M_XYZ_RGB = [[3.2409699419045226, -1.537383177570094, -0.4986107602930034], [-0.9692436362808796, 1.8759675015077202, 0.04155505740717559], [0.05563007969699366, -0.20397695888897652, 1.0569715142428786]];
  const M_D65_D50 = [[1.0479298208405488, 0.022946793341019088, -0.05019222954313557], [0.029627815688159344, 0.990434484573249, -0.01707382502938514], [-0.009243058152591178, 0.015055144896577895, 0.7518742899580008]];
  const M_D50_D65 = [[0.9554734527042182, -0.023098536874261423, 0.0632593086610217], [-0.028369706963208136, 1.0099954580058226, 0.021041398966943008], [0.012314001688319899, -0.020507696433477912, 1.3303659366080753]];
  const W50 = [0.3457 / 0.3585, 1, (1 - 0.3457 - 0.3585) / 0.3585];
  C.hsvToRgb = (hh, s, v) => { const f = (n) => { const k = (n + hh / 60) % 6; return v - v * s * Math.max(0, Math.min(k, 4 - k, 1)); }; return { r: f(5), g: f(3), b: f(1) }; };
  C.hue = (r, g, b) => { const mx = Math.max(r, g, b), mn = Math.min(r, g, b), d = mx - mn; if (!d) return 0; let hh = mx === r ? ((g - b) / d) % 6 : mx === g ? (b - r) / d + 2 : (r - g) / d + 4; hh *= 60; return hh < 0 ? hh + 360 : hh; };
  C.rgbToHsv = ({ r, g, b }) => { const mx = Math.max(r, g, b), mn = Math.min(r, g, b); return { h: C.hue(r, g, b), s: mx ? (mx - mn) / mx : 0, v: mx }; };
  C.hslToRgb = (hh, s, l) => { const a = s * Math.min(l, 1 - l); const f = (n) => { const k = (n + hh / 30) % 12; return l - a * Math.max(-1, Math.min(k - 3, 9 - k, 1)); }; return { r: f(0), g: f(8), b: f(4) }; };
  C.rgbToHsl = ({ r, g, b }) => { const mx = Math.max(r, g, b), mn = Math.min(r, g, b), l = (mx + mn) / 2, d = mx - mn; return { h: C.hue(r, g, b), s: d ? d / (1 - Math.abs(2 * l - 1)) : 0, l }; };
  C.hwbToRgb = (hh, w, bk) => { if (w + bk >= 1) { const g = w / (w + bk); return { r: g, g, b: g }; } const c = C.hslToRgb(hh, 1, 0.5); const f = (x) => x * (1 - w - bk) + w; return { r: f(c.r), g: f(c.g), b: f(c.b) }; };
  C.rgbToHwb = ({ r, g, b }) => ({ h: C.hue(r, g, b), w: Math.min(r, g, b), b: 1 - Math.max(r, g, b) });
  C.rgbToXyz50 = ({ r, g, b }) => mul(M_D65_D50, mul(M_RGB_XYZ, [C.toLin(r), C.toLin(g), C.toLin(b)]));
  C.xyz50ToRgb = (xyz) => { const l = mul(M_XYZ_RGB, mul(M_D50_D65, xyz)); return { r: C.toGam(l[0]), g: C.toGam(l[1]), b: C.toGam(l[2]) }; };
  const EPS = 216 / 24389, KAP = 24389 / 27;
  C.rgbToLab = (c) => { const x = C.rgbToXyz50(c).map((v, i) => v / W50[i]); const f = x.map((v) => (v > EPS ? Math.cbrt(v) : (KAP * v + 16) / 116)); return { L: 116 * f[1] - 16, a: 500 * (f[0] - f[1]), b: 200 * (f[1] - f[2]) }; };
  C.labToRgb = (L, a, b) => { const fy = (L + 16) / 116, fx = a / 500 + fy, fz = fy - b / 200; const x = fx ** 3 > EPS ? fx ** 3 : (116 * fx - 16) / KAP; const y = L > KAP * EPS ? fy ** 3 : L / KAP; const z = fz ** 3 > EPS ? fz ** 3 : (116 * fz - 16) / KAP; return C.xyz50ToRgb([x * W50[0], y * W50[1], z * W50[2]]); };
  C.rgbToOklab = ({ r, g, b }) => {
    const [R, G, B] = [C.toLin(r), C.toLin(g), C.toLin(b)];
    const l = Math.cbrt(0.4122214708 * R + 0.5363325363 * G + 0.0514459929 * B), m = Math.cbrt(0.2119034982 * R + 0.6806995451 * G + 0.1073969566 * B), s = Math.cbrt(0.0883024619 * R + 0.2817188376 * G + 0.6299787005 * B);
    return { L: 0.2104542553 * l + 0.7936177850 * m - 0.0040720468 * s, a: 1.9779984951 * l - 2.4285922050 * m + 0.4505937099 * s, b: 0.0259040371 * l + 0.7827717662 * m - 0.8086757660 * s };
  };
  C.oklabToRgb = (L, a, b) => {
    const l = (L + 0.3963377774 * a + 0.2158037573 * b) ** 3, m = (L - 0.1055613458 * a - 0.0638541728 * b) ** 3, s = (L - 0.0894841775 * a - 1.2914855480 * b) ** 3;
    return { r: C.toGam(4.0767416621 * l - 3.3077115913 * m + 0.2309699292 * s), g: C.toGam(-1.2684380046 * l + 2.6097574011 * m - 0.3413193965 * s), b: C.toGam(-0.0041960863 * l - 0.7034186147 * m + 1.7076147010 * s) };
  };
  C.polar = (a, b) => { let hh = Math.atan2(b, a) * 180 / Math.PI; if (hh < 0) hh += 360; return { C: Math.hypot(a, b), h: hh }; };
  C.inGamut = ({ r, g, b }) => [r, g, b].every((v) => v >= -0.0005 && v <= 1.0005);
  C.clip = ({ r, g, b, a = 1 }) => ({ r: clamp(r, 0, 1), g: clamp(g, 0, 1), b: clamp(b, 0, 1), a: clamp(a, 0, 1) });
  const h2 = (v) => Math.round(clamp(v, 0, 1) * 255).toString(16).padStart(2, '0');
  C.hex = (c, alpha) => `#${h2(c.r)}${h2(c.g)}${h2(c.b)}${alpha || (c.a != null && c.a < 1) ? h2(c.a == null ? 1 : c.a) : ''}`.toUpperCase();
  C.lum = (c) => { const k = C.clip(c); return 0.2126 * C.toLin(k.r) + 0.7152 * C.toLin(k.g) + 0.0722 * C.toLin(k.b); };
  C.contrast = (a, b) => { const x = C.lum(a), y = C.lum(b); return (Math.max(x, y) + 0.05) / (Math.min(x, y) + 0.05); };
  C.over = (fg, bg) => { const a = fg.a == null ? 1 : fg.a; return { r: fg.r * a + bg.r * (1 - a), g: fg.g * a + bg.g * (1 - a), b: fg.b * a + bg.b * (1 - a), a: 1 }; };
  // Parse any supported notation. Returns { c: {r,g,b,a}, space, inGamut } or null. Never clips by itself.
  function parseNum(tok, scale = 1, pctScale = 1) { if (tok == null) return NaN; const s = String(tok).trim().toLowerCase(); if (s === 'none') return 0; if (s.endsWith('%')) return parseFloat(s) / 100 * pctScale; if (s.endsWith('deg')) return parseFloat(s); if (s.endsWith('turn')) return parseFloat(s) * 360; if (s.endsWith('rad')) return parseFloat(s) * 180 / Math.PI; return parseFloat(s) * scale; }
  C.parse = (input) => {
    if (input == null) return null;
    let s = String(input).trim().toLowerCase();
    if (!s) return null;
    if (s === 'transparent') return { c: { r: 0, g: 0, b: 0, a: 0 }, space: 'Named', inGamut: true };
    if (NAMEMAP[s]) s = '#' + NAMEMAP[s];
    const hx = s.match(/^#?([0-9a-f]{3,4}|[0-9a-f]{6}|[0-9a-f]{8})$/);
    if (hx) {
      let x = hx[1]; if (x.length <= 4) x = x.split('').map((ch) => ch + ch).join('');
      const v = (i) => parseInt(x.slice(i, i + 2), 16) / 255;
      return { c: { r: v(0), g: v(2), b: v(4), a: x.length === 8 ? v(6) : 1 }, space: x.length === 8 ? 'HEX8' : 'HEX', inGamut: true };
    }
    const fn = s.match(/^([a-z-]+)\(([^)]*)\)$/); if (!fn) return null;
    const name = fn[1]; const body = fn[2];
    const [main, alphaPart] = body.split('/');
    let parts = main.trim().split(/[\s,]+/).filter(Boolean);
    let alpha = alphaPart != null ? parseNum(alphaPart.trim(), 1, 1) : NaN;
    const want = name.includes('cmyk') ? 4 : 3;
    if (parts.length === want + 1 && isNaN(alpha)) { alpha = parseNum(parts[want], 1, 1); parts = parts.slice(0, want); }
    if (parts.length !== want) return null;
    if (isNaN(alpha)) alpha = 1;
    let c = null, space = '';
    const P = (i, sc, pc) => parseNum(parts[i], sc, pc);
    if (name === 'rgb' || name === 'rgba') { c = { r: P(0, 1 / 255, 1), g: P(1, 1 / 255, 1), b: P(2, 1 / 255, 1) }; space = 'RGB'; }
    else if (name === 'hsl' || name === 'hsla') { c = C.hslToRgb(((P(0) % 360) + 360) % 360, P(1, 0.01, 1), P(2, 0.01, 1)); space = 'HSL'; }
    else if (name === 'hsv' || name === 'hsb') { c = C.hsvToRgb(((P(0) % 360) + 360) % 360, P(1, 0.01, 1), P(2, 0.01, 1)); space = 'HSV'; }
    else if (name === 'hwb') { c = C.hwbToRgb(((P(0) % 360) + 360) % 360, P(1, 0.01, 1), P(2, 0.01, 1)); space = 'HWB'; }
    else if (name === 'lab') { c = C.labToRgb(P(0, 1, 100), P(1, 1, 125), P(2, 1, 125)); space = 'CIELAB'; }
    else if (name === 'lch') { const L = P(0, 1, 100), ch = P(1, 1, 150), hh = P(2) * Math.PI / 180; c = C.labToRgb(L, ch * Math.cos(hh), ch * Math.sin(hh)); space = 'LCH'; }
    else if (name === 'oklab') { c = C.oklabToRgb(P(0, 1, 1), P(1, 1, 0.4), P(2, 1, 0.4)); space = 'OKLab'; }
    else if (name === 'oklch') { const L = P(0, 1, 1), ch = P(1, 1, 0.4), hh = P(2) * Math.PI / 180; c = C.oklabToRgb(L, ch * Math.cos(hh), ch * Math.sin(hh)); space = 'OKLCH'; }
    else if (name === 'cmyk' || name === 'device-cmyk') { const [cy, m, y, k] = [0, 1, 2, 3].map((i) => P(i, parts[i].includes('%') ? 1 : 1, 1)); const f = (x) => (1 - x) * (1 - k); c = { r: f(cy), g: f(m), b: f(y) }; space = 'CMYK'; }
    else return null;
    if (![c.r, c.g, c.b, alpha].every(Number.isFinite)) return null;
    c.a = clamp(alpha, 0, 1);
    return { c, space, inGamut: C.inGamut(c) };
  };
  const f1 = (v, d = 1) => Number(v.toFixed(d)).toString();
  // Every representation of one colour, for the translator. Alpha is kept in each.
  C.formats = (c0) => {
    const c = C.clip(c0); const a = c.a == null ? 1 : c.a; const al = a < 1 ? ` / ${f1(a * 100, 0)}%` : '';
    const R = Math.round(c.r * 255), G = Math.round(c.g * 255), B = Math.round(c.b * 255);
    const hsl = C.rgbToHsl(c), hsv = C.rgbToHsv(c), hwb = C.rgbToHwb(c), lab = C.rgbToLab(c), lch = C.polar(lab.a, lab.b), ok = C.rgbToOklab(c), okc = C.polar(ok.a, ok.b);
    const k = 1 - Math.max(c.r, c.g, c.b); const cm = (x) => (k >= 1 ? 0 : (1 - x - k) / (1 - k));
    const hex6 = C.hex({ ...c, a: 1 }).toLowerCase();
    const named = NAMED.find(([, v]) => '#' + v === hex6);
    return [
      ['Named', named && a === 1 ? named[0] : '(no CSS name for this exact colour)'],
      ['HEX', C.hex({ ...c, a: 1 })], ['HEX8', C.hex(c, true)],
      ['RGB', `rgb(${R} ${G} ${B}${al})`],
      ['HSL', `hsl(${f1(hsl.h)} ${f1(hsl.s * 100)}% ${f1(hsl.l * 100)}%${al})`],
      ['HSV', `hsv(${f1(hsv.h)} ${f1(hsv.s * 100)}% ${f1(hsv.v * 100)}%${al})`],
      ['HWB', `hwb(${f1(hwb.h)} ${f1(hwb.w * 100)}% ${f1(hwb.b * 100)}%${al})`],
      ['CIELAB', `lab(${f1(lab.L, 2)}% ${f1(lab.a, 2)} ${f1(lab.b, 2)}${al})`],
      ['LCH', `lch(${f1(lab.L, 2)}% ${f1(lch.C, 2)} ${f1(lch.h, 1)}${al})`],
      ['OKLab', `oklab(${f1(ok.L * 100, 2)}% ${f1(ok.a, 4)} ${f1(ok.b, 4)}${al})`],
      ['OKLCH', `oklch(${f1(ok.L * 100, 2)}% ${f1(okc.C, 4)} ${f1(okc.h, 1)}${al})`],
      ['CMYK', `cmyk(${f1(cm(c.r) * 100, 0)}% ${f1(cm(c.g) * 100, 0)}% ${f1(cm(c.b) * 100, 0)}% ${f1(k * 100, 0)}%${al})`],
    ];
  };
  // Resolve a CSS colour the browser already understands (for computed styles) into {r,g,b,a}.
  const probe = document.createElement('canvas').getContext('2d');
  C.fromCss = (css) => {
    const p = C.parse(css); if (p) return p.c;
    const m = String(css).match(/rgba?\(([^)]+)\)/); if (m) { const q = C.parse(`rgb(${m[1]})`); if (q) return q.c; }
    try { probe.fillStyle = '#000'; probe.fillStyle = css; const q = C.parse(probe.fillStyle); if (q) return q.c; } catch { /* not a colour */ }
    return null;
  };
  // ---------- The rainbow: a sentinel, animated in the stylesheet, one global lap ----------
  const RAINBOW = 'rainbow';
  const RB_SECONDS = [0, 2, 4, 6, 8, 12, 16, 22, 30, 45, 60]; // level 1..10 to seconds, shared by the control and the stylesheet
  // Pure: rainbow settings to hue start, hue end and the settled hue for reduced motion.
  C.rainbowRange = (rb) => {
    const ranges = { full: [0, 360], warm: [-40, 70], cool: [150, 290], custom: [rb.from, rb.to <= rb.from ? rb.to + 360 : rb.to] };
    const [a, b] = ranges[rb.range] || ranges.full; return { from: a, to: b, settle: ((a + b) / 2 + 360) % 360 };
  };
  function rainbowCss() {
    const rb = S.rainbow; const r = C.rainbowRange(rb);
    const st = document.getElementById('apx-rainbow') || document.head.appendChild(h('style', { id: 'apx-rainbow' }));
    st.textContent = `@keyframes apxHue{from{--rb-h:${r.from}}to{--rb-h:${r.to}}}
html.rb-on{--rb-dur:${RB_SECONDS[rb.level]}s;--rb-s:${rb.sat}%;--rb-l:${rb.light}%;--rb-h:${r.settle};animation:apxHue var(--rb-dur) ${rb.stepped ? 'steps(12,jump-none)' : 'linear'} infinite ${rb.dir === 'alternate' ? 'alternate' : rb.dir === 'reverse' ? 'reverse' : 'normal'}}
html.rb-on.still,html.rb-on.low-stim,html.rb-on.lowstim{animation:none;--rb-h:${r.settle}}
@media (prefers-reduced-motion: reduce){html.rb-on{animation:none;--rb-h:${r.settle}}}`;
  }
  const rbColor = 'hsl(var(--rb-h) var(--rb-s) var(--rb-l))';

  // ---------- Messages: five funny levels per language, the facts never change ----------
  const M = (id, en, yue) => Site.message(id, { en, yue });
  M('apx.copied', ['Copied.', 'Copied to the clipboard.', 'Copied. Ready to paste.', 'Copied. The clipboard is holding it tight.', 'COPIED! The clipboard is guarding it with its life.'],
    ['已複製。', '已複製到剪貼簿。', '複製咗，可以貼喇。', '複製咗，剪貼簿揸實咗。', '複製晒！剪貼簿用生命守住佢。']);
  M('apx.copyfail', ['Copy failed. Select the text and copy it yourself.', 'Copy failed. Select the text and copy it yourself.', 'Copy failed. The clipboard said no; select the text and copy it yourself.', 'Copy failed. The clipboard is on strike; select the text and copy it yourself.', 'Copy FAILED! The clipboard slammed the door. Select the text and copy it yourself.'],
    ['複製唔到，請自己揀字再複製。', '複製唔到，請自己揀字再複製。', '複製唔到，剪貼簿話唔得，請自己揀字複製。', '複製唔到，剪貼簿罷工，請自己揀字複製。', '複製失敗！剪貼簿閂咗門，請自己揀字複製。']);
  M('apx.reset.el', ['Appearance of {name} reset.', 'Appearance of {name} reset to the built-in look.', '{name} is back to its factory look.', '{name} took off its costume. Factory look restored.', '{name} RESET! Back to factory paint like nothing ever happened.'],
    ['{name} 嘅外觀已還原。', '{name} 嘅外觀已還原做內置樣。', '{name} 變返出廠樣。', '{name} 除咗戲服，變返出廠樣。', '{name} 還原晒！好似乜都冇發生過咁。']);
  M('apx.reset.all', ['All appearance edits removed ({n}).', 'All {n} appearance edits removed. The site uses its built-in look.', 'All {n} appearance edits removed. Factory paint everywhere.', 'All {n} appearance edits removed. The paint crew scrubbed every panel.', 'ALL {n} appearance edits wiped! Every panel is factory fresh again.'],
    ['已移除全部外觀修改（{n} 個）。', '已移除全部 {n} 個外觀修改，網站用返內置樣。', '全部 {n} 個外觀修改已移除，周圍變返出廠油。', '全部 {n} 個外觀修改已移除，油漆師傅擦晒每塊面板。', '{n} 個外觀修改全部清晒！每塊面板好似新出廠。']);
  M('apx.copystyle', ['Style copied.', 'Style of this element copied. Paste it on another element.', 'Style copied. Ready to stamp onto another element.', 'Style copied. The paint brush is loaded.', 'Style COPIED! The paint gun is loaded and ready.'],
    ['已複製樣式。', '已複製呢個元素嘅樣式，可以貼去另一個元素。', '樣式複製咗，可以印落另一個元素。', '樣式複製咗，油掃已經點滿油。', '樣式複製晒！噴油槍準備好。']);
  M('apx.pastestyle', ['Style pasted on {name}.', 'Style pasted on {name}.', 'Style pasted on {name}. Matching outfits.', '{name} is now wearing the copied style.', 'Style PASTED on {name}! Twins!'],
    ['已將樣式貼落 {name}。', '已將樣式貼落 {name}。', '樣式貼咗落 {name}，著返同款。', '{name} 而家著住複製咗嘅樣式。', '樣式貼晒落 {name}！變咗孖生！']);
  M('apx.nopaste', ['Nothing to paste. Copy a style first.', 'Nothing to paste yet. Copy a style from another element first.', 'Nothing to paste yet. Copy a style first.', 'The style clipboard is empty. Copy one first.', 'Nothing to paste! The paint bucket is EMPTY. Copy a style first.'],
    ['冇嘢可以貼，請先複製樣式。', '仲未有嘢可以貼，請先喺另一個元素複製樣式。', '未有嘢貼，請先複製樣式。', '樣式剪貼簿係空嘅，請先複製一個。', '冇嘢貼！油桶空晒，請先複製樣式。']);
  M('apx.undo', ['Undone.', 'Last appearance change undone.', 'Undone. Back one step.', 'Undone. The time machine worked.', 'UNDONE! Rewound one step like a VHS tape.'],
    ['已復原。', '已復原上一個外觀修改。', '復原咗，退後一步。', '復原咗，時光機成功。', '復原晒！好似錄影帶咁倒帶一步。']);
  M('apx.redo', ['Redone.', 'Appearance change redone.', 'Redone. Forward one step.', 'Redone. Back to the future.', 'REDONE! Fast forward one step.'],
    ['已重做。', '已重做外觀修改。', '重做咗，前進一步。', '重做咗，回到未來。', '重做晒！快轉一步。']);
  M('apx.nothing', ['Nothing to undo or redo.', 'There is nothing to undo or redo.', 'Nothing to undo or redo. History is clean.', 'Nothing to undo or redo. The time machine has no fuel.', 'NOTHING to undo or redo! The time machine is just a box.'],
    ['冇嘢可以復原或者重做。', '冇嘢可以復原或者重做。', '冇嘢可以復原或重做，紀錄好乾淨。', '冇嘢可以復原或重做，時光機冇油。', '冇嘢可以復原或重做！時光機得返個盒。']);
  M('apx.hidden', ['{name} hidden. Bring it back in Settings, Look, Edited elements.', '{name} hidden. Bring it back in Settings, Look, Edited elements.', '{name} hidden. Settings, Look, Edited elements brings it back.', '{name} vanished. Settings, Look, Edited elements can summon it back.', '{name} VANISHED! Summon it back in Settings, Look, Edited elements.'],
    ['{name} 已隱藏。可以喺設定、外觀、已修改元素度攞返出嚟。', '{name} 已隱藏。可以喺設定、外觀、已修改元素度攞返出嚟。', '{name} 收埋咗。設定、外觀、已修改元素可以攞返出嚟。', '{name} 消失咗。設定、外觀、已修改元素可以召喚返佢。', '{name} 消失晒！去設定、外觀、已修改元素召喚返佢。']);
  M('apx.self', ['That part belongs to the editor. Use Edit this editor instead.', 'That part belongs to the editor itself. Use the Edit this editor key inside it.', 'That part belongs to the editor. Use its Edit this editor key.', 'The editor will not edit its own insides directly. Use its Edit this editor key.', 'The editor refuses surgery on itself! Use its Edit this editor key.'],
    ['嗰部分屬於編輯器，請用「編輯呢個編輯器」。', '嗰部分屬於編輯器本身，請用入面嘅「編輯呢個編輯器」鍵。', '嗰部分屬於編輯器，請用佢嘅「編輯呢個編輯器」鍵。', '編輯器唔會直接改自己內臟，請用「編輯呢個編輯器」鍵。', '編輯器拒絕幫自己做手術！請用「編輯呢個編輯器」鍵。']);
  M('apx.preset.saved', ['Preset {name} saved.', 'Appearance preset {name} saved in this browser.', 'Preset {name} saved. Ready to reuse.', 'Preset {name} saved in the wardrobe.', 'Preset {name} SAVED! Filed in the wardrobe forever.'],
    ['已儲存預設 {name}。', '外觀預設 {name} 已存喺呢個瀏覽器。', '預設 {name} 存好咗，隨時再用。', '預設 {name} 已經掛入衣櫃。', '預設 {name} 存晒！永久收入衣櫃。']);
  M('apx.preset.applied', ['Preset {name} applied.', 'Appearance preset {name} applied.', 'Preset {name} applied. New look on.', 'Preset {name} applied. Costume change complete.', 'Preset {name} APPLIED! Full costume change!'],
    ['已套用預設 {name}。', '已套用外觀預設 {name}。', '預設 {name} 套用咗，換咗新樣。', '預設 {name} 套用咗，換衫完成。', '預設 {name} 套用晒！全套換裝！']);
  M('apx.preset.deleted', ['Preset {name} deleted.', 'Appearance preset {name} deleted.', 'Preset {name} deleted.', 'Preset {name} thrown out of the wardrobe.', 'Preset {name} DELETED! Gone from the wardrobe.'],
    ['已刪除預設 {name}。', '已刪除外觀預設 {name}。', '預設 {name} 刪咗。', '預設 {name} 已經掉出衣櫃。', '預設 {name} 刪晒！衣櫃冇咗佢。']);
  M('apx.exported', ['Appearance saved to {file}.', 'Appearance saved to the file {file}.', 'Appearance saved to {file}. Keep it safe.', 'Appearance packed into {file}, ready to travel.', 'Appearance PACKED into {file}! Take it anywhere.'],
    ['外觀已存做 {file}。', '外觀已存做檔案 {file}。', '外觀存咗做 {file}，好好保管。', '外觀已經打包入 {file}，隨時出發。', '外觀打包晒入 {file}！去邊都帶住。']);
  M('apx.imported', ['Appearance imported: {n} element styles. {extra}', 'Appearance imported: {n} element styles. {extra}', 'Appearance imported: {n} element styles. {extra}', 'Appearance unpacked: {n} element styles. {extra}', 'Appearance UNPACKED: {n} element styles! {extra}'],
    ['已匯入外觀：{n} 個元素樣式。{extra}', '已匯入外觀：{n} 個元素樣式。{extra}', '外觀匯入咗：{n} 個元素樣式。{extra}', '外觀拆咗包：{n} 個元素樣式。{extra}', '外觀拆晒包：{n} 個元素樣式！{extra}']);
  M('apx.importbad', ['That file could not be imported: {why}', 'That file could not be imported: {why} Nothing was changed.', 'Import stopped: {why} Nothing was changed.', 'Import refused: {why} Nothing was changed.', 'Import REFUSED: {why} Nothing was touched, promise.'],
    ['匯入唔到呢個檔案：{why}', '匯入唔到呢個檔案：{why} 乜都冇改。', '匯入停咗：{why} 乜都冇改。', '匯入被拒：{why} 乜都冇改。', '匯入被拒！{why} 保證乜都冇掂過。']);
  M('look.site', ['{name} set to {value}.', '{name} set to {value}.', '{name} set to {value}. The whole site follows.', '{name} set to {value}. Every panel got the memo.', '{name} cranked to {value}! The whole control room obeys.'],
    ['{name} 已設為 {value}。', '{name} 已設為 {value}。', '{name} 設咗做 {value}，成個網站跟住轉。', '{name} 設咗做 {value}，每塊面板都收到通知。', '{name} 扭到 {value}！成個控制室跟住做。']);
  M('accent.custom', ['Accent set to {hex}.', 'Accent set to {hex}. Lamps and keys updated.', 'Accent set to {hex}. Every lamp got repainted.', 'Accent set to {hex}. The maintenance crew mixed a custom paint.', 'Accent set to {hex}! Custom paint, mixed by hand, on every lamp.'],
    ['主色已轉做 {hex}。', '主色已轉做 {hex}，燈同掣都跟住轉。', '主色轉咗做 {hex}，所有燈都重新油過。', '主色轉咗做 {hex}，維修師傅自己調咗隻色。', '主色轉晒做 {hex}！人手調色，每盞燈都換晒。']);
  M('accent.rainbow', ['Accent is now the rainbow.', 'Accent is now the rainbow. It settles on one colour when animations are off.', 'Accent is now the rainbow. Every lamp cycles through the colours.', 'Accent is now the rainbow. The control room is having a disco.', 'RAINBOW accent! Full disco mode in the control room.'],
    ['主色而家係彩虹。', '主色而家係彩虹，關咗動畫就會停喺一隻色。', '主色變咗彩虹，所有燈輪住轉色。', '主色變咗彩虹，控制室開緊的士高。', '彩虹主色！控制室全面的士高模式！']);
  M('rainbow.reset', ['Rainbow settings reset.', 'Rainbow settings back to their defaults.', 'Rainbow settings reset. 8 second lap again.', 'Rainbow settings reset. The disco ball is back to normal speed.', 'Rainbow RESET! The disco ball is spinning at factory speed.'],
    ['彩虹設定已還原。', '彩虹設定還原做預設。', '彩虹設定還原咗，又係 8 秒一圈。', '彩虹設定還原咗，的士高球轉返正常速度。', '彩虹還原晒！的士高球用出廠速度轉。']);
  M('color.gamut', ['That colour is outside what screens here can show. Press Clip to use the nearest one.', 'That colour is outside the sRGB range. Press Clip to use the nearest colour, or keep editing.', 'Outside the sRGB range. Clip to the nearest colour, or keep editing.', 'That colour is too wild for this screen. Clip to the nearest, or keep editing.', 'That colour is OUT OF BOUNDS for this screen! Clip to the nearest, or keep editing.'],
    ['呢隻色超出咗螢幕可以顯示嘅範圍，撳「裁剪」用最近嗰隻。', '呢隻色超出 sRGB 範圍，撳「裁剪」用最近嘅色，或者繼續改。', '超出 sRGB 範圍，裁剪做最近嘅色，或者繼續改。', '呢隻色太狂野，螢幕頂唔順。裁剪做最近嘅，或者繼續改。', '呢隻色出界喇！裁剪做最近嘅，或者繼續改。']);
  M('color.bad', ['That is not a colour this picker can read.', 'That is not a colour this picker can read. Try #FFB300, rgb(), hsl(), oklch() or a colour name.', 'Not a colour I can read. Try #FFB300, rgb(), hsl(), oklch() or a name.', 'That colour is in a language I do not speak. Try #FFB300, rgb(), hsl(), oklch() or a name.', 'Unknown colour! Try #FFB300, rgb(), hsl(), oklch() or a colour name.'],
    ['呢個唔係揀色器睇得明嘅顏色。', '呢個唔係揀色器睇得明嘅顏色。試下 #FFB300、rgb()、hsl()、oklch() 或者顏色名。', '睇唔明呢隻色。試下 #FFB300、rgb()、hsl()、oklch() 或者名。', '呢隻色講緊我唔識嘅語言。試下 #FFB300、rgb()、hsl()、oklch() 或者名。', '唔識呢隻色！試下 #FFB300、rgb()、hsl()、oklch() 或者顏色名。']);
  M('color.nodrop', ['This browser has no eyedropper.', 'This browser has no eyedropper. Chrome and Edge on a computer have one.', 'No eyedropper in this browser. Chrome or Edge on a computer has one.', 'This browser forgot to bring its eyedropper. Chrome or Edge on a computer has one.', 'NO eyedropper here! Chrome or Edge on a computer brings one.'],
    ['呢個瀏覽器冇吸管工具。', '呢個瀏覽器冇吸管工具，電腦上嘅 Chrome 同 Edge 有。', '呢個瀏覽器冇吸管，電腦版 Chrome 或 Edge 有。', '呢個瀏覽器唔記得帶吸管，電腦版 Chrome 或 Edge 有。', '呢度冇吸管！電腦版 Chrome 或 Edge 有。']);
  M('logo.preset', ['Logo set to {name}.', 'Logo set to {name}.', 'Logo set to {name}. The top bar got a new badge.', 'Logo set to {name}. The sign painter is very proud.', 'Logo set to {name}! Brand new badge on the control room door.'],
    ['標誌已轉做{name}。', '標誌已轉做{name}。', '標誌轉咗做{name}，頂欄換咗新徽章。', '標誌轉咗做{name}，招牌師傅好自豪。', '標誌轉晒做{name}！控制室門口換咗新徽章！']);
  M('logo.image', ['Custom logo in use. {detail}', 'Custom logo in use. {detail}', 'Custom logo in use. {detail}', 'Custom logo hung on the door. {detail}', 'Custom logo is UP! {detail}'],
    ['用緊自訂標誌。{detail}', '用緊自訂標誌。{detail}', '用緊自訂標誌。{detail}', '自訂標誌掛咗上門口。{detail}', '自訂標誌上咗！{detail}']);
  M('logo.bad', ['That image was not used: {why}', 'That image was not used: {why} Your logo did not change.', 'Image not used: {why} Your logo stayed the same.', 'Image refused at the door: {why} Your logo stayed the same.', 'Image REJECTED: {why} The old logo stays put.'],
    ['冇用呢張圖：{why}', '冇用呢張圖：{why} 你個標誌冇變。', '冇用呢張圖：{why} 標誌保持原樣。', '呢張圖喺門口被拒：{why} 標誌保持原樣。', '圖片被拒！{why} 舊標誌照用。']);
  M('logo.reset', ['Logo and title reset.', 'Logo and title back to the built-in ones.', 'Logo and title reset. Factory badge back on.', 'Logo and title reset. The sign painter put the old sign back.', 'Logo and title RESET! The original badge is back on the door.'],
    ['標誌同標題已還原。', '標誌同標題還原做內置嘅。', '標誌同標題還原咗，出廠徽章返嚟喇。', '標誌同標題還原咗，招牌師傅擺返舊招牌。', '標誌同標題還原晒！原裝徽章返晒嚟！']);
  M('logo.title', ['Title set to {name}.', 'Title set to {name}. Only the name you see changes.', 'Title set to {name}. Only your view changes.', 'Title set to {name}. The site answers to a new name in this browser.', 'Title set to {name}! New name on the door, same control room inside.'],
    ['標題已轉做 {name}。', '標題已轉做 {name}，只係你見到嘅名改咗。', '標題轉咗做 {name}，只改你睇到嘅。', '標題轉咗做 {name}，喺呢個瀏覽器用新名。', '標題轉晒做 {name}！門口換新名，入面照舊。']);
  M('panel.pinned', ['{name} pinned. It opens on every page.', '{name} pinned. It opens on every page until you unpin it.', '{name} pinned to every page.', '{name} pinned. It now follows you around.', '{name} PINNED! It follows you to every page like a loyal robot.'],
    ['{name} 已釘住，每頁都會開。', '{name} 已釘住，未拔走之前每頁都會開。', '{name} 釘咗喺每一頁。', '{name} 釘咗，而家會跟住你周圍去。', '{name} 釘晒！好似忠心機械人咁跟你去每一頁。']);
  M('panel.unpinned', ['{name} unpinned.', '{name} unpinned. It stays closed on other pages.', '{name} unpinned.', '{name} unpinned. It stays home now.', '{name} UNPINNED! It gets to stay home.'],
    ['{name} 已拔走。', '{name} 已拔走，其他頁唔會再開。', '{name} 拔走咗。', '{name} 拔走咗，而家留喺屋企。', '{name} 拔晒！可以留喺屋企。']);
  M('panel.reset', ['{name} size and place reset.', '{name} is back to its default size and place.', '{name} size and place reset.', '{name} went back to its parking spot.', '{name} RESET! Back in its own parking spot.'],
    ['{name} 嘅大細同位置已還原。', '{name} 返返預設大細同位置。', '{name} 大細同位置還原咗。', '{name} 返咗去自己車位。', '{name} 還原晒！泊返自己車位。']);
  M('overlay.style', ['Overlay set to {name}.', 'Overlay behind dialogs set to {name}.', 'Overlay set to {name}. Dialogs look the same everywhere.', 'Overlay set to {name}. Every dialog wears the same curtain.', 'Overlay set to {name}! Every dialog gets matching curtains.'],
    ['遮罩已設為{name}。', '對話框後面嘅遮罩設為{name}。', '遮罩設咗做{name}，對話框周圍一樣。', '遮罩設咗做{name}，每個對話框都掛同款窗簾。', '遮罩設咗做{name}！每個對話框配返同款窗簾！']);
  M('fold.closed', ['Filters folded. {active}', 'Filters folded. {active}', 'Filters folded away. {active}', 'Filters tucked in. {active}', 'Filters FOLDED! {active}'],
    ['已摺埋篩選。{active}', '已摺埋篩選。{active}', '篩選摺埋咗。{active}', '篩選收埋咗。{active}', '篩選摺晒！{active}']);
  M('fold.open', ['Filters shown.', 'Filters shown.', 'Filters unfolded.', 'Filters back out on the desk.', 'Filters UNFOLDED! Back on the desk.'],
    ['已顯示篩選。', '已顯示篩選。', '篩選打開咗。', '篩選擺返上枱。', '篩選打開晒！擺返上枱！']);
  M('fold.cleared', ['Filters cleared.', 'Every filter on this panel cleared.', 'Filters cleared. Showing everything.', 'Filters cleared. Nothing is hiding now.', 'Filters CLEARED! Nobody is hiding anymore.'],
    ['已清除篩選。', '已清除呢塊面板嘅所有篩選。', '篩選清咗，顯示晒全部。', '篩選清咗，冇嘢匿埋喇。', '篩選清晒！冇人再匿埋！']);
  M('a11y.set', ['{name}: {value}.', '{name} set to {value}.', '{name} set to {value}.', '{name} set to {value}. Adjusted for you.', '{name} set to {value}! Tuned just for you.'],
    ['{name}：{value}。', '{name} 設為 {value}。', '{name} 設咗做 {value}。', '{name} 設咗做 {value}，幫你調好咗。', '{name} 設晒做 {value}！專登為你調好！']);
  M('a11y.reset', ['Accessibility settings reset.', 'Accessibility settings back to their defaults.', 'Accessibility settings reset.', 'Accessibility settings reset to factory comfort.', 'Accessibility RESET! Back to factory comfort.'],
    ['無障礙設定已還原。', '無障礙設定還原做預設。', '無障礙設定還原咗。', '無障礙設定還原做出廠舒適度。', '無障礙還原晒！出廠舒適度！']);
  M('a11y.hidden', ['Accessibility button hidden. Settings, Accessibility, Show accessibility button brings it back.', 'Accessibility button hidden. Settings, Accessibility, Show accessibility button brings it back. Your settings stay as they are.', 'Accessibility button hidden. Bring it back in Settings, Accessibility, Show accessibility button.', 'Accessibility button hidden. Settings, Accessibility, Show accessibility button summons it again.', 'Accessibility button HIDDEN! Summon it back in Settings, Accessibility, Show accessibility button.'],
    ['無障礙掣已收埋。設定、無障礙、顯示無障礙掣可以攞返出嚟。', '無障礙掣已收埋。設定、無障礙、顯示無障礙掣可以攞返出嚟，你嘅設定照舊。', '無障礙掣收埋咗，去設定、無障礙、顯示無障礙掣攞返出嚟。', '無障礙掣收埋咗，設定、無障礙、顯示無障礙掣可以召喚返佢。', '無障礙掣收晒！去設定、無障礙、顯示無障礙掣召喚返佢！']);
  M('a11y.shown', ['Accessibility button shown.', 'Accessibility button shown on every page.', 'Accessibility button is back.', 'Accessibility button is back at its post.', 'Accessibility button is BACK on duty!'],
    ['已顯示無障礙掣。', '每頁都會顯示無障礙掣。', '無障礙掣返嚟喇。', '無障礙掣返咗崗位。', '無障礙掣返晒嚟當值！']);
  M('a11y.read', ['{what}', '{what}', '{what}', '{what}', '{what}'], ['{what}', '{what}', '{what}', '{what}', '{what}']);
  M('a11y.noread', ['Read aloud is not available in this browser.', 'Read aloud is not available in this browser. It needs speech synthesis, which most desktop and phone browsers have.', 'No read aloud in this browser. Most desktop and phone browsers have it.', 'This browser cannot speak. Most desktop and phone browsers can.', 'This browser is MUTE! Most desktop and phone browsers can talk.'],
    ['呢個瀏覽器冇朗讀功能。', '呢個瀏覽器冇朗讀功能，需要語音合成，大部分電腦同手機瀏覽器都有。', '呢個瀏覽器冇朗讀，大部分電腦同手機瀏覽器有。', '呢個瀏覽器唔識講嘢，大部分電腦同手機瀏覽器識。', '呢個瀏覽器係啞嘅！大部分電腦同手機瀏覽器識講嘢。']);
  M('shine.on', ['Important button shine on.', 'Important button shine on. The main button of each page glows and shines.', 'Shine on. The main button on each page sparkles again.', 'Shine on. The main buttons are polished and gleaming.', 'SHINE ON! The main buttons are gleaming like trophies.'],
    ['已開重要掣閃光。', '已開重要掣閃光，每頁主要個掣會發光閃動。', '閃光開咗，每頁主要個掣又閃喇。', '閃光開咗，主要個掣擦到發亮。', '閃光開晒！主要個掣閃到好似獎盃！']);
  M('shine.off', ['Important button shine off.', 'Important button shine off. The main button still stands out by colour.', 'Shine off. The main button still stands out by colour.', 'Shine off. The polish dried, but the main button is still bright.', 'Shine OFF! The main button is still the brightest kid in class.'],
    ['已關重要掣閃光。', '已關重要掣閃光，主要個掣仍然用顏色突出。', '閃光關咗，主要個掣仍然靠顏色突出。', '閃光關咗，蠟乾咗但主要個掣仍然光猛。', '閃光關晒！主要個掣仍然係全班最光嗰個！']);
  M('motion.kind', ['{name} animations {state}.', '{name} animations {state}.', '{name} animations {state}.', '{name} animations {state}. The control room adjusted.', '{name} animations {state}! The control room obeys.'],
    ['{name}動畫已{state}。', '{name}動畫已{state}。', '{name}動畫{state}咗。', '{name}動畫{state}咗，控制室跟住調整。', '{name}動畫{state}晒！控制室照做！']);
  M('mess.remind', ['Did you clean the mess yet? Your brother\'s expectations are sky high. Even an atom growing wrong will start a war!', 'Did you clean the mess yet? Your brother\'s expectations are sky high. Even an atom growing wrong will start a war!', 'Did you clean the mess yet? Your brother\'s expectations are sky high. Even an atom growing wrong will start a war! Even a grain of rice turned around counts.', 'Did you clean the mess yet? Your brother\'s expectations are sky high. Even an atom growing wrong will start a war! The inspection could be any minute.', 'Did you clean the mess yet?! Your brother\'s expectations are sky high. Even an atom growing wrong will start a war! Grab the broom, commander!'],
    ['執咗啲嘢未？你兄弟要求高到上天，連一粒原子生錯咗都會開戰！', '執咗啲嘢未？你兄弟要求高到上天，連一粒原子生錯咗都會開戰！', '執咗啲嘢未？你兄弟要求高到上天，連一粒原子生錯咗都會開戰！一粒米擺錯方向都計。', '執咗啲嘢未？你兄弟要求高到上天，連一粒原子生錯咗都會開戰！隨時突擊檢查。', '執咗啲嘢未？！你兄弟要求高到上天，連一粒原子生錯咗都會開戰！指揮官，快啲攞掃把！']);
  M('mess.remindname', ['Did you clean the mess yet? {who}\'s expectations are sky high. Even an atom growing wrong will start a war!', 'Did you clean the mess yet? {who}\'s expectations are sky high. Even an atom growing wrong will start a war!', 'Did you clean the mess yet? {who}\'s expectations are sky high. Even an atom growing wrong will start a war! Even a grain of rice turned around counts.', 'Did you clean the mess yet? {who}\'s expectations are sky high. Even an atom growing wrong will start a war! The inspection could be any minute.', 'Did you clean the mess yet?! {who}\'s expectations are sky high. Even an atom growing wrong will start a war! Grab the broom, commander!'],
    ['執咗啲嘢未？{who}要求高到上天，連一粒原子生錯咗都會開戰！', '執咗啲嘢未？{who}要求高到上天，連一粒原子生錯咗都會開戰！', '執咗啲嘢未？{who}要求高到上天，連一粒原子生錯咗都會開戰！一粒米擺錯方向都計。', '執咗啲嘢未？{who}要求高到上天，連一粒原子生錯咗都會開戰！隨時突擊檢查。', '執咗啲嘢未？！{who}要求高到上天，連一粒原子生錯咗都會開戰！指揮官，快啲攞掃把！']);
  M('mess.cleaned', ['Noted. Next reminder in {n} hours.', 'Noted. The next reminder comes in {n} hours.', 'Nice work. Next reminder in {n} hours.', 'Spotless. Inspection passed. Next reminder in {n} hours.', 'SPOTLESS! Not one atom out of place. Next reminder in {n} hours.'],
    ['收到，{n} 個鐘後再提。', '收到，下次提醒喺 {n} 個鐘後。', '做得好，{n} 個鐘後再提。', '一塵不染，檢查合格。{n} 個鐘後再提。', '一塵不染！冇一粒原子擺錯！{n} 個鐘後再提。']);
  M('mess.snooze', ['Reminder put off for {n} hours.', 'Reminder put off. It comes back in {n} hours.', 'Snoozed. Back in {n} hours.', 'Snoozed. The broom will wait {n} hours.', 'SNOOZED! The broom waits patiently for {n} hours.'],
    ['提醒延遲 {n} 個鐘。', '提醒延遲咗，{n} 個鐘後再嚟。', '延遲咗，{n} 個鐘後再嚟。', '延遲咗，掃把等你 {n} 個鐘。', '延遲晒！掃把耐心等 {n} 個鐘！']);
  M('mess.off', ['Tidy-up reminder off.', 'Tidy-up reminder off. Switch it on again in Settings, Schedules.', 'Tidy-up reminder off. Settings, Schedules turns it back on.', 'Tidy-up reminder off. The broom went back in the cupboard. Settings, Schedules brings it back.', 'Tidy-up reminder OFF! Broom retired to the cupboard. Settings, Schedules brings it back.'],
    ['已關執屋提醒。', '已關執屋提醒，可以喺設定、時間表再開。', '執屋提醒關咗，設定、時間表可以再開。', '執屋提醒關咗，掃把返咗入櫃。設定、時間表可以攞返出嚟。', '執屋提醒關晒！掃把退休返入櫃。設定、時間表可以攞返出嚟。']);
  M('mess.on', ['Tidy-up reminder on, every {n} hours at most.', 'Tidy-up reminder on. At most one every {n} hours.', 'Tidy-up reminder on, at most once every {n} hours.', 'Tidy-up reminder on. The broom is on patrol every {n} hours.', 'Tidy-up reminder ON! Broom patrol every {n} hours!'],
    ['已開執屋提醒，最多每 {n} 個鐘一次。', '已開執屋提醒，最多每 {n} 個鐘一次。', '執屋提醒開咗，最多每 {n} 個鐘一次。', '執屋提醒開咗，掃把每 {n} 個鐘巡邏一次。', '執屋提醒開晒！掃把每 {n} 個鐘巡邏！']);
  M('upd.published', ['A newer version of this site is published. Reload to see it.', 'A newer version of this site is published. Reload the page to see it. Nothing reloads by itself.', 'A newer version of the site is out. Reload when you are ready.', 'Fresh site version just landed. Reload when you are ready.', 'NEW site version landed! Reload whenever you like.'],
    ['網站有新版本，重新載入就睇到。', '網站有新版本，重新載入頁面就睇到，唔會自己重新載入。', '網站出咗新版，準備好就重新載入。', '新版網站啱啱降落，準備好就重新載入。', '新版網站降落喇！幾時重新載入都得。']);
  M('upd.coming', ['Update coming soon: site build {n} is in progress.', 'Update coming soon: site build {n} is being made and is not published yet.', 'Update coming soon: build {n} is on the assembly line.', 'Update coming soon: build {n} is in the oven.', 'Update COMING SOON: build {n} is cooking right now!'],
    ['更新即將推出：網站建置 {n} 進行緊。', '更新即將推出：網站建置 {n} 整緊，未發佈。', '更新即將推出：建置 {n} 喺生產線上。', '更新即將推出：建置 {n} 喺焗爐入面。', '更新即將推出：建置 {n} 而家煮緊！']);
  M('upd.failed', ['Site build {n} failed. The published site is unchanged.', 'Site build {n} failed. The published site is unchanged.', 'Site build {n} failed. Nothing changed on the published site.', 'Site build {n} tripped over. The published site is untouched.', 'Site build {n} CRASHED! The published site is safe and unchanged.'],
    ['網站建置 {n} 失敗，已發佈網站冇變。', '網站建置 {n} 失敗，已發佈網站冇變。', '網站建置 {n} 失敗，已發佈網站乜都冇改。', '網站建置 {n} 跌咗一跤，已發佈網站冇掂過。', '網站建置 {n} 撞車！已發佈網站安全冇變！']);
  M('upd.none', ['This is the newest version of the site.', 'This is the newest published version of the site. No new build is in progress.', 'Up to date. No new build in progress.', 'Up to date. The build line is quiet.', 'UP TO DATE! The build line is snoozing.'],
    ['呢個係最新版網站。', '呢個係最新發佈嘅網站版本，冇新建置進行緊。', '已經係最新，冇新建置進行緊。', '已經係最新，生產線好靜。', '最新版！生產線瞓緊覺！']);
  M('upd.unknown', ['Could not check for site updates: {why}', 'Could not check for site updates: {why} The page keeps working.', 'Update check skipped: {why}', 'Update check could not get through: {why}', 'Update check BLOCKED: {why} The page carries on anyway.'],
    ['檢查唔到網站更新：{why}', '檢查唔到網站更新：{why} 頁面照常用得。', '跳過咗更新檢查：{why}', '更新檢查過唔到：{why}', '更新檢查被擋：{why} 頁面照用！']);
  M('upd.toggle', ['Site update checks {state}.', 'Site update checks {state}.', 'Site update checks {state}.', 'Site update checks {state}. The lookout adjusted.', 'Site update checks {state}! The lookout tower got the message.'],
    ['網站更新檢查已{state}。', '網站更新檢查已{state}。', '網站更新檢查{state}咗。', '網站更新檢查{state}咗，瞭望台跟住調整。', '網站更新檢查{state}晒！瞭望台收到！']);
  M('design.check', ['Design check: {n} components found, {bad} generic controls.', 'Design check: {n} registered components on this page, {bad} generic controls found.', 'Design check: {n} components, {bad} generic controls.', 'Design check done: {n} components, {bad} generic stragglers.', 'Design check DONE: {n} components, {bad} generic stragglers!'],
    ['設計檢查：搵到 {n} 個元件，{bad} 個普通控制項。', '設計檢查：呢頁有 {n} 個已登記元件，搵到 {bad} 個普通控制項。', '設計檢查：{n} 個元件，{bad} 個普通控制項。', '設計檢查完成：{n} 個元件，{bad} 個普通落單嘅。', '設計檢查完晒：{n} 個元件，{bad} 個普通落單嘅！']);
  M('keys.help', ['Keyboard help opened.', 'Keyboard help opened.', 'Keyboard help opened.', 'Keyboard cheat sheet opened.', 'Keyboard cheat sheet OPEN!'],
    ['已開鍵盤說明。', '已開鍵盤說明。', '開咗鍵盤說明。', '開咗鍵盤貼士。', '鍵盤貼士開晒！']);

  // ---------- Floating panels: own surface, viewport bounded, draggable, resizable, keyboard path, persisted ----------
  const PANELS = {};
  function vw() { return document.documentElement.clientWidth; }
  function vh() { return window.innerHeight; }
  function clampRect(r) {
    const W = vw(), H = vh();
    const w = clamp(r.w, Math.min(260, W - 16), W - 16); const hh = clamp(r.h, Math.min(180, H - 16), H - 16);
    return { x: clamp(r.x, 8 - w + 120, W - 120), y: clamp(r.y, 8, H - 48), w, h: hh };
  }
  // floatPanel({ id, title, emoji, build(body, api), anchor, w, h, pinnable, onClose, label })
  function floatPanel(o) {
    if (PANELS[o.id]) { PANELS[o.id].focus(); return PANELS[o.id]; }
    const opener = document.activeElement;
    const titleId = `fp-${o.id}-t`;
    const body = h('div.fp-body');
    const pinBtn = o.pinnable ? iconkey('Pin to every page', 'pin', () => togglePin(), S.pinned.includes(o.id)) : null;
    const moveBtn = iconkey('Move or resize with the keyboard', 'move', () => { moveMode = !moveMode; moveBtn.setAttribute('aria-pressed', String(moveMode)); head.focus(); hint.hidden = !moveMode; }, false);
    const resetBtn = iconkey('Reset size and place', 'refresh', () => { delete S.panelRects[o.id]; Site.set('panelRects', S.panelRects, true); userMoved = false; place(); note('panel.reset', { name: t(o.title) }, 'refresh'); });
    const closeBtn = iconkey('Close', 'x', () => api.close());
    const hint = h('div.fp-hint.small', { hidden: true }, 'Arrow keys move the panel. Shift and an arrow key resize it. Escape or the move key stops.');
    const head = h('div.fp-head', { tabindex: '0', 'aria-label': `${o.title}: drag to move, or use the move key for the keyboard` },
      h('span.fp-grip', { 'aria-hidden': 'true' }), Site.dialogTitle(o.emoji || '🎛️', o.title), h('span.grow'), pinBtn, moveBtn, resetBtn, closeBtn);
    $('.dlgtitle', head).id = titleId;
    const el = h('section.fpanel.apx', { role: 'dialog', 'aria-modal': 'false', 'aria-labelledby': titleId, 'data-panel': o.id }, head, hint, body,
      ...['n', 's', 'e', 'w', 'ne', 'nw', 'se', 'sw'].map((d) => h(`div.fp-rs.rs-${d}`, { 'data-d': d, 'aria-hidden': 'true' })));
    if ($('body > .scrim, body > .drawer, body > .apx-scrim')) el.classList.add('fp-over'); // never under the layer that opened it
    document.body.append(el);
    let userMoved = !!S.panelRects[o.id]; let moveMode = false; let rect = null;
    function apply() { rect = clampRect(rect); Object.assign(el.style, { left: `${rect.x}px`, top: `${rect.y}px`, width: `${rect.w}px`, height: `${rect.h}px` }); }
    function save() { S.panelRects[o.id] = { ...rect }; Site.set('panelRects', S.panelRects, true); }
    function place() {
      const saved = S.panelRects[o.id];
      const w = o.w || 380, hh = Math.min(o.h || 520, vh() - 24);
      if (saved && userMoved) rect = { ...saved };
      else if (o.anchor && o.anchor.isConnected) {
        const a = o.anchor.getBoundingClientRect(); const W = vw();
        let x = a.right + 12; if (x + w > W - 8) x = a.left - w - 12; // beside the element, never over it
        let y = a.top;
        if (x < 8) { x = clamp(a.left, 8, W - w - 8); y = a.bottom + 10; if (y + hh > vh() - 8) y = Math.max(8, a.top - hh - 10); }
        rect = { x, y: clamp(y, 8, vh() - hh - 8), w, h: hh };
      } else rect = { x: vw() - w - 16, y: 72, w, h: hh };
      apply();
    }
    // Drag by the header, resize from every edge and corner. Pointer capture keeps it smooth; the rect stays grabbable.
    let drag = null;
    el.addEventListener('pointerdown', (e) => {
      const rs = e.target.closest('.fp-rs'); const onHead = e.target.closest('.fp-head') && !e.target.closest('button,input,select');
      if (!rs && !onHead) return;
      e.preventDefault(); drag = { d: rs ? rs.dataset.d : 'move', sx: e.clientX, sy: e.clientY, r: { ...rect } }; el.setPointerCapture(e.pointerId); el.classList.add('dragging');
    });
    el.addEventListener('pointermove', (e) => {
      if (!drag) return; const dx = e.clientX - drag.sx, dy = e.clientY - drag.sy; const r = { ...drag.r };
      if (drag.d === 'move') { r.x += dx; r.y += dy; } else {
        if (drag.d.includes('e')) r.w += dx; if (drag.d.includes('s')) r.h += dy;
        if (drag.d.includes('w')) { r.w -= dx; r.x += dx; } if (drag.d.includes('n')) { r.h -= dy; r.y += dy; }
      }
      rect = r; userMoved = true; apply();
    });
    const endDrag = () => { if (!drag) return; drag = null; el.classList.remove('dragging'); save(); };
    el.addEventListener('pointerup', endDrag); el.addEventListener('pointercancel', endDrag);
    head.addEventListener('keydown', (e) => {
      if (!moveMode) return;
      const k = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1] }[e.key];
      if (e.key === 'Escape' || e.key === 'Enter') { e.preventDefault(); e.stopPropagation(); moveMode = false; moveBtn.setAttribute('aria-pressed', 'false'); hint.hidden = true; return; }
      if (!k) return; e.preventDefault();
      const step = 16;
      if (e.shiftKey) { rect.w += k[0] * step; rect.h += k[1] * step; } else { rect.x += k[0] * step; rect.y += k[1] * step; }
      userMoved = true; apply(); save();
    });
    el.addEventListener('keydown', (e) => { if (e.key === 'Escape' && !moveMode && !e.defaultPrevented) { e.stopPropagation(); api.close(); } });
    function togglePin() {
      const on = !S.pinned.includes(o.id); S.pinned = on ? [...S.pinned, o.id] : S.pinned.filter((x) => x !== o.id); Site.set('pinned', S.pinned, true);
      pinBtn.setAttribute('aria-pressed', String(on)); note(on ? 'panel.pinned' : 'panel.unpinned', { name: t(o.title) }, 'pin');
    }
    // Follow the anchor while the person has not moved the panel themselves.
    let raf = 0; const follow = () => { if (raf) return; raf = requestAnimationFrame(() => { raf = 0; if (!userMoved && o.anchor) place(); else apply(); }); };
    addEventListener('scroll', follow, true); addEventListener('resize', follow);
    const api = {
      el, body, head,
      focus: () => { const f = $('input,select,button:not(.iconkey),[tabindex="0"]', body) || head; f.focus({ preventScroll: true }); },
      close: (silent) => {
        if (o.onClose && o.onClose(silent) === false) return;
        removeEventListener('scroll', follow, true); removeEventListener('resize', follow); el.remove(); delete PANELS[o.id];
        if (o.pinnable && !silent && S.pinned.includes(o.id)) { /* pinned panels stay pinned; closing hides it on this page only */ }
        if (opener && opener.isConnected && !silent) opener.focus({ preventScroll: true });
      },
      reanchor: (a) => { o.anchor = a; userMoved = !!S.panelRects[o.id] && userMoved; place(); },
    };
    PANELS[o.id] = api;
    o.build(body, api);
    place();
    requestAnimationFrame(() => { el.classList.add('open'); if (o.focus !== false) api.focus(); });
    return api;
  }

  // ---------- Modal dialogs: own scrim, focus kept inside, Escape and Cancel return focus ----------
  function modal({ title, emoji, build, onClose, wide, label }) {
    const opener = document.activeElement;
    const scrim = h('div.apx-scrim');
    const titleEl = Site.dialogTitle(emoji || '🎛️', title); titleEl.id = `dlg-${Math.random().toString(36).slice(2, 8)}`;
    const body = h('div.apx-dbody');
    const box = h(`div.apx-dlg.apx${wide ? '.wide' : ''}`, { role: 'dialog', 'aria-modal': 'true', 'aria-labelledby': titleEl.id, 'aria-label': label || null },
      h('div.row.apx-dhead', titleEl, h('span.grow'), iconkey('Close', 'x', () => close())), body);
    scrim.append(box); document.body.append(scrim);
    let closed = false;
    function close(result) { if (closed) return; if (onClose && onClose(result) === false) return; closed = true; scrim.remove(); if (opener && opener.isConnected) opener.focus({ preventScroll: true }); }
    scrim.addEventListener('pointerdown', (e) => { if (e.target === scrim) close(); });
    box.addEventListener('keydown', (e) => {
      if (e.key === 'Escape') { e.preventDefault(); e.stopPropagation(); close(); return; }
      if (e.key !== 'Tab') return;
      const f = $$('button,input,select,textarea,a[href],[tabindex="0"]', box).filter((x) => !x.disabled && x.offsetParent !== null);
      if (!f.length) return; const first = f[0], last = f[f.length - 1];
      if (e.shiftKey && document.activeElement === first) { e.preventDefault(); last.focus(); } else if (!e.shiftKey && document.activeElement === last) { e.preventDefault(); first.focus(); }
    });
    build(body, close);
    requestAnimationFrame(() => { const f = $('[data-autofocus]', box) || $('input,select,button:not(.iconkey)', body) || $('button', box); if (f) f.focus(); });
    return { close, box, body };
  }
  // Escape inside one of our layers is handled by that layer and stops there, so the core drawer behind it stays open.

  // ---------- One overlay treatment for every layer (drawer, palette, menus, our dialogs) ----------
  const OVERLAYS = [['blur', 'Blur and dim'], ['dim', 'Dim only'], ['clear', 'Light tint']];
  function layerWatch() {
    const open = !!$('body > .scrim, body > .drawer, body > .apx-scrim');
    root.classList.toggle('layer-open', open);
    root.classList.toggle('menu-open', !!$('body > .ctxmenu'));
  }
  new MutationObserver(layerWatch).observe(document.body, { childList: true });
  Site.setting({ id: 'overlayStyle', cat: 'look', key: 'overlayStyle', t: 'Overlay behind dialogs', d: 'How the page behind Search, Settings and other dialogs is covered.', explain: 'Every layer that sits over the page, such as Site settings, Search everything and the editors on this site, uses the same treatment. Blur and dim softens and darkens the page so the dialog is easy to read. Dim only darkens without blur, which some people find calmer and which is lighter work for slow devices. Light tint keeps the page visible behind a thin tint.', keys: 'overlay scrim blur dim dialog layer backdrop',
    fmt: (v) => t((OVERLAYS.find((x) => x[0] === v) || OVERLAYS[0])[1]),
    control: () => seg(OVERLAYS, S.overlayStyle, (v) => { Site.set('overlayStyle', v); note('overlay.style', { name: t((OVERLAYS.find((x) => x[0] === v) || OVERLAYS[0])[1]).toLowerCase() }); }, 'Overlay behind dialogs') });

  // ---------- Infinite colour picker ----------
  // colorPicker({ value, alpha, rainbow, label, onInput(v), onCommit(v), contrast: [{ label, color: () => {r,g,b} }] })
  // Values are '#RRGGBB', '#RRGGBBAA' or the rainbow sentinel. The sentinel never enters a swatch list.
  const cssVar = (name, fb) => getComputedStyle(root).getPropertyValue(name).trim() || fb;
  const pageBg = () => C.fromCss(cssVar('--bg', '#07060B')) || { r: 0, g: 0, b: 0, a: 1 };
  function rememberColor(hex) {
    if (!hex || hex === RAINBOW) return;
    S.colorRecent = [hex, ...S.colorRecent.filter((x) => x !== hex)].slice(0, 12); Site.set('colorRecent', S.colorRecent, true);
  }
  function colorPicker(o) {
    const start = o.value || '';
    let mode = start === RAINBOW ? 'rainbow' : 'color';
    const p0 = C.parse(start === RAINBOW ? '' : start) || C.parse(o.fallback || '#FFB300');
    let hsv = C.rgbToHsv(p0.c); let a = p0.c.a == null ? 1 : p0.c.a; let lastSpace = p0.space || 'HEX';
    const cur = () => ({ ...C.hsvToRgb(hsv.h, hsv.s, hsv.v), a });
    const value = () => (mode === 'rainbow' ? RAINBOW : C.hex(cur(), o.alpha !== false && a < 1));
    const el = h('div.cp', { role: 'group', 'aria-label': o.label || 'Colour picker' });
    const prevWas = h('span.cp-was', { title: 'Before' }); const prevNow = h('span.cp-now', { title: 'Now' });
    const spaceTag = h('span.tag.cyan.cp-space'); const gamutLamp = h('span.tag.ok', 'In sRGB');
    // Field, hue and alpha
    const thumb = h('span.cp-thumb'); const fieldEl = h('div.cp-field', { role: 'slider', tabindex: '0', 'aria-label': 'Saturation and brightness', 'aria-valuemin': '0', 'aria-valuemax': '100' }, thumb);
    const hue = h('input.cp-hue', { type: 'range', min: 0, max: 360, step: 1, 'aria-label': 'Hue' });
    const alpha = h('input.cp-alpha', { type: 'range', min: 0, max: 100, step: 1, 'aria-label': 'Opacity' });
    // Numeric entry, all two-way
    const anyIn = field('', { label: 'Type any colour', placeholder: 'Any colour: #FFB300, rgb(), hsl(), oklch(), lab(), cmyk(), a name', maxlength: 80, cls: '.cp-any' });
    const hexIn = field('', { label: 'HEX', maxlength: 9, cls: '.cp-hex' });
    const nums = {};
    const numIn = (k, max, label) => (nums[k] = h('input.apx-num', { type: 'number', min: 0, max, step: 1, 'aria-label': label, oninput: fromNums, onchange: commit }));
    const warn = h('div.cp-warn', { hidden: true, role: 'alert' });
    const contrastBox = h('div.cp-contrast', { 'aria-live': 'polite' });
    const trans = h('div.cp-trans');
    function paint(skip) {
      const c = cur(); const hex = C.hex(c, true);
      thumb.style.left = `${hsv.s * 100}%`; thumb.style.top = `${(1 - hsv.v) * 100}%`;
      fieldEl.style.setProperty('--cp-h', hsv.h); fieldEl.setAttribute('aria-valuenow', String(Math.round(hsv.s * 100)));
      fieldEl.setAttribute('aria-valuetext', `${t('Saturation')} ${Math.round(hsv.s * 100)}%, ${t('Brightness')} ${Math.round(hsv.v * 100)}%`);
      el.style.setProperty('--cp-c', C.hex({ ...c, a: 1 })); el.style.setProperty('--cp-ca', hex);
      if (skip !== 'hue') hue.value = String(Math.round(hsv.h)); if (skip !== 'alpha') alpha.value = String(Math.round(a * 100));
      alpha.setAttribute('aria-valuetext', `${Math.round(a * 100)}%`);
      if (skip !== 'hex') hexIn.value = C.hex(c, a < 1);
      if (skip !== 'nums') { const hs = C.rgbToHsl(c); nums.r.value = Math.round(c.r * 255); nums.g.value = Math.round(c.g * 255); nums.b.value = Math.round(c.b * 255); nums.h.value = Math.round(hs.h); nums.s.value = Math.round(hs.s * 100); nums.l.value = Math.round(hs.l * 100); nums.a.value = Math.round(a * 100); }
      prevNow.style.background = mode === 'rainbow' ? rbColor : hex;
      spaceTag.textContent = `${t('Editing in sRGB')} · ${t('last typed as')} ${lastSpace}`;
      // Translator
      trans.replaceChildren(...C.formats(c).map(([k, v]) => h('div.cp-tr', h('span.mono.cp-k', k), h('code.cp-v', v), v.startsWith('(') ? h('span') : h('button.iconkey.small', { type: 'button', 'aria-label': `${t('Copy')} ${k}`, title: `${t('Copy')} ${k}`, onclick: () => copyText(v, 'apx.copied') }, ic('copy', 14)))));
      // Contrast readouts
      const pairs = o.contrast || [{ label: 'Against the page background', color: pageBg }];
      contrastBox.replaceChildren(...pairs.map((p) => {
        const other = p.color(); const r = C.contrast(C.over(c, other), other); const grade = r >= 7 ? 'AAA' : r >= 4.5 ? 'AA' : r >= 3 ? 'AA large text' : 'Too low';
        return h('div.cp-cr', h('span.small', t(p.label)), h('b.mono', `${r.toFixed(2)} : 1`), h(`span.tag${r >= 4.5 ? '.ok' : r >= 3 ? '' : '.err'}`, t(grade)));
      }));
    }
    function emit() { if (o.onInput) o.onInput(value()); }
    function commit() { if (mode !== 'rainbow') rememberColor(value()); if (o.onCommit) o.onCommit(value()); drawSwatches(); }
    function fromNums(e) {
      const k = e.target === nums.h || e.target === nums.s || e.target === nums.l ? 'hsl' : e.target === nums.a ? 'a' : 'rgb';
      if (k === 'a') a = clamp(num(nums.a.value, 100), 0, 100) / 100;
      else if (k === 'rgb') hsv = C.rgbToHsv({ r: clamp(num(nums.r.value, 0), 0, 255) / 255, g: clamp(num(nums.g.value, 0), 0, 255) / 255, b: clamp(num(nums.b.value, 0), 0, 255) / 255 });
      else { const hs = C.hslToRgb(clamp(num(nums.h.value, 0), 0, 360) % 360, clamp(num(nums.s.value, 0), 0, 100) / 100, clamp(num(nums.l.value, 0), 0, 100) / 100); const hv = C.rgbToHsv(hs); hsv = { h: clamp(num(nums.h.value, 0), 0, 360) % 360, s: hv.s, v: hv.v }; }
      lastSpace = k === 'hsl' ? 'HSL' : k === 'a' ? lastSpace : 'RGB'; mode = 'color'; modeSeg && syncMode(); paint('nums'); emit();
    }
    let pending = null;
    function fromText(txt, src) {
      const p = C.parse(txt);
      if (!p) { warn.hidden = false; warn.replaceChildren(h('span', Site.say('color.bad'))); return false; }
      if (!p.inGamut) {
        pending = p; warn.hidden = false;
        warn.replaceChildren(h('span', `${p.space}: ${Site.say('color.gamut')}`), h('div.row',
          keybtn('Clip to the nearest colour', 'check', () => { setColor(C.clip(pending.c), pending.space); pending = null; warn.hidden = true; emit(); commit(); }),
          keybtn('Keep editing', null, () => { warn.hidden = true; (src || anyIn).focus(); })));
        gamutLamp.className = 'tag err'; gamutLamp.textContent = t('Outside sRGB'); return false;
      }
      warn.hidden = true; setColor(p.c, p.space); return true;
    }
    function setColor(c, space) { hsv = C.rgbToHsv(C.clip(c)); if (hsv.s === 0) hsv.h = num(hue.value, 0); a = c.a == null ? 1 : c.a; if (space) lastSpace = space; mode = 'color'; if (modeSeg) syncMode(); gamutLamp.className = 'tag ok'; gamutLamp.textContent = t('In sRGB'); paint(); }
    anyIn.addEventListener('keydown', (e) => { if (e.key === 'Enter') { e.preventDefault(); if (fromText(anyIn.value, anyIn)) { emit(); commit(); } } });
    anyIn.addEventListener('change', () => { if (anyIn.value.trim() && fromText(anyIn.value, anyIn)) { emit(); commit(); } });
    hexIn.addEventListener('input', () => { const p = C.parse(hexIn.value); if (p && /^#?[0-9a-f]{3,8}$/i.test(hexIn.value.trim())) { hsv = C.rgbToHsv(p.c); a = p.c.a; lastSpace = p.space; paint('hex'); emit(); } });
    hexIn.addEventListener('change', commit);
    hue.addEventListener('input', () => { hsv.h = Number(hue.value); mode = 'color'; if (modeSeg) syncMode(); paint('hue'); emit(); });
    hue.addEventListener('change', commit);
    alpha.addEventListener('input', () => { a = Number(alpha.value) / 100; paint('alpha'); emit(); });
    alpha.addEventListener('change', commit);
    if (o.alpha === false) alpha.hidden = true;
    // 2D field: pointer and keyboard
    let fdrag = false;
    const fromPoint = (e) => { const r = fieldEl.getBoundingClientRect(); hsv.s = clamp((e.clientX - r.left) / r.width, 0, 1); hsv.v = clamp(1 - (e.clientY - r.top) / r.height, 0, 1); mode = 'color'; if (modeSeg) syncMode(); paint(); emit(); };
    fieldEl.addEventListener('pointerdown', (e) => { fdrag = true; fieldEl.setPointerCapture(e.pointerId); fromPoint(e); fieldEl.focus(); });
    fieldEl.addEventListener('pointermove', (e) => { if (fdrag) fromPoint(e); });
    fieldEl.addEventListener('pointerup', () => { if (fdrag) { fdrag = false; commit(); } });
    fieldEl.addEventListener('keydown', (e) => {
      const st = e.shiftKey ? 0.1 : 0.01; const k = { ArrowLeft: ['s', -st], ArrowRight: ['s', st], ArrowUp: ['v', st], ArrowDown: ['v', -st] }[e.key];
      if (!k) return; e.preventDefault(); e.stopPropagation(); hsv[k[0]] = clamp(hsv[k[0]] + k[1], 0, 1); mode = 'color'; if (modeSeg) syncMode(); paint(); emit(); clearTimeout(fieldEl._t); fieldEl._t = setTimeout(commit, 500);
    });
    // Eyedropper, where the browser has one
    const dropBtn = keybtn('Pick from screen', 'dropper', async () => {
      if (!window.EyeDropper) { note('color.nodrop', {}, 'warning'); return; }
      try { const r = await new window.EyeDropper().open(); setColor(C.parse(r.sRGBHex).c, 'HEX'); emit(); commit(); } catch { /* cancelled */ }
    }, { title: window.EyeDropper ? 'Pick any colour on the screen' : 'Not available in this browser. Chrome and Edge on a computer have it.' });
    if (!window.EyeDropper) dropBtn.setAttribute('aria-disabled', 'true');
    const saveBtn = keybtn('Save colour', 'plus', () => { const v = value(); if (v === RAINBOW) return; S.colorSaved = [v, ...S.colorSaved.filter((x) => x !== v)].slice(0, 24); Site.set('colorSaved', S.colorSaved, true); drawSwatches(); });
    // Swatches: conveniences on top of the continuous picker, searchable with the regex builder
    const swBox = h('div.cp-swatches');
    const swSearch = Site.searchBar('Find a colour by name or code', 'Find a colour');
    function swatch(hex, name, grp) {
      return h('button.cp-sw', { type: 'button', style: { '--sw': hex }, 'aria-label': `${name} ${hex}`, title: `${name} ${hex}`, 'data-search': `${name} ${hex} ${grp}`,
        onclick: () => { setColor(C.parse(hex).c, name === hex ? 'HEX' : 'Named'); emit(); commit(); } });
    }
    const TONES = []; for (let hh = 0; hh < 360; hh += 30) for (const l of [0.32, 0.5, 0.7]) TONES.push(C.hex(C.hslToRgb(hh, 0.9, l)));
    function drawSwatches() {
      const groups = [['Recent colours', S.colorRecent.filter((x) => x !== RAINBOW)], ['Saved colours', S.colorSaved], ['Tones', TONES], ['Named colours', NAMED.map(([n, v]) => [n, '#' + v.toUpperCase()])]];
      swBox.replaceChildren(...groups.filter(([, l]) => l.length).map(([g, list]) => h('div.cp-grp', h('div.small.muted', t(g)),
        h('div.cp-swrow', ...list.map((x) => (Array.isArray(x) ? swatch(x[1], x[0], g) : swatch(x, x, g)))))));
      if (swSearch._search) swSearch._search.refresh();
    }
    // Rainbow: one of the choices, with its full settings beside it
    const rbBox = h('div.cp-rb', { hidden: mode !== 'rainbow' });
    function drawRainbow() {
      const rb = S.rainbow; const upd = (k, v, quiet = true) => { S.rainbow = { ...S.rainbow, [k]: v }; Site.set('rainbow', S.rainbow, quiet); rainbowCss(); strip(); };
      const stripEl = h('div.cp-strip', { 'aria-hidden': 'true' });
      function strip() { const r = C.rainbowRange(S.rainbow); const stops = []; for (let i = 0; i <= 12; i++) stops.push(`hsl(${r.from + (r.to - r.from) * i / 12} ${S.rainbow.sat}% ${S.rainbow.light}%)`); stripEl.style.background = `linear-gradient(90deg,${stops.join(',')})`; }
      strip();
      rbBox.replaceChildren(
        h('div.small.muted', 'The rainbow cycles the hue around the colour wheel. Every rainbow on the site turns together. With animations off or reduced motion it settles on one colour.'), stripEl,
        h('div.cp-rrow', h('span', 'Lap time'), fader(1, 10, 1, rb.level, { label: 'Rainbow lap time', fmt: (v) => `${RB_SECONDS[v]} s`, input: (v) => upd('level', v), change: (v) => upd('level', v) })),
        h('div.cp-rrow', h('span', 'Direction'), seg([['normal', 'Forward'], ['reverse', 'Backward'], ['alternate', 'Bounce']], rb.dir, (v) => upd('dir', v), 'Rainbow direction')),
        h('div.cp-rrow', h('span', 'Colours'), seg([['full', 'Full rainbow'], ['warm', 'Warm'], ['cool', 'Cool'], ['custom', 'Hue range']], rb.range, (v) => { upd('range', v); drawRainbow(); }, 'Rainbow colours')),
        rb.range === 'custom' ? h('div.cp-rrow', h('span', 'From hue'), fader(0, 360, 1, rb.from, { label: 'Rainbow from hue', fmt: (v) => `${v}°`, input: (v) => upd('from', v), change: (v) => upd('from', v) })) : null,
        rb.range === 'custom' ? h('div.cp-rrow', h('span', 'To hue'), fader(0, 360, 1, rb.to % 361, { label: 'Rainbow to hue', fmt: (v) => `${v}°`, input: (v) => upd('to', v), change: (v) => upd('to', v) })) : null,
        h('div.cp-rrow', h('span', 'Saturation'), fader(0, 100, 1, rb.sat, { label: 'Rainbow saturation', fmt: (v) => `${v}%`, input: (v) => upd('sat', v), change: (v) => upd('sat', v) })),
        h('div.cp-rrow', h('span', 'Brightness'), fader(10, 90, 1, rb.light, { label: 'Rainbow brightness', fmt: (v) => `${v}%`, input: (v) => upd('light', v), change: (v) => upd('light', v) })),
        h('div.cp-rrow', h('span', 'Stepped'), lev(t('Stepped rainbow'), rb.stepped, (v) => upd('stepped', v))),
        keybtn('Reset rainbow', 'refresh', () => { Site.set('rainbow', clone(D.rainbow), true); rainbowCss(); drawRainbow(); history('Rainbow settings reset'); note('rainbow.reset', {}, 'refresh'); }));
    }
    let modeSeg = null;
    const colorBox = h('div.cp-colorbox', { hidden: mode === 'rainbow' },
      fieldEl, h('div.cp-rails', h('label.small', 'Hue'), hue, o.alpha === false ? null : h('label.small', 'Opacity'), alpha),
      h('div.cp-inputs', h('label.cp-lbl', 'Any colour', anyIn), h('label.cp-lbl', 'HEX', hexIn),
        h('div.cp-trip', h('span.small.mono', 'RGB'), numIn('r', 255, 'Red'), numIn('g', 255, 'Green'), numIn('b', 255, 'Blue')),
        h('div.cp-trip', h('span.small.mono', 'HSL'), numIn('h', 360, 'Hue degrees'), numIn('s', 100, 'Saturation percent'), numIn('l', 100, 'Lightness percent')),
        h('div.cp-trip', { hidden: o.alpha === false }, h('span.small.mono', 'A %'), numIn('a', 100, 'Opacity percent'))),
      warn, h('div.row.cp-tools', dropBtn, saveBtn), contrastBox,
      h('details.cp-det', h('summary', 'Colour translator: every format'), trans),
      h('details.cp-det', { open: true }, h('summary', 'Swatches and named colours'), swSearch, swBox));
    function syncMode() { $$('.seg', modeSeg).forEach((b) => { const on = b.dataset.v === mode; b.setAttribute('aria-checked', String(on)); b.tabIndex = on ? 0 : -1; }); colorBox.hidden = mode === 'rainbow'; rbBox.hidden = mode !== 'rainbow'; prevNow.style.background = mode === 'rainbow' ? rbColor : C.hex(cur(), true); }
    if (o.rainbow !== false) modeSeg = seg([['color', 'Colour'], ['rainbow', 'Rainbow']], mode, (v) => { mode = v; syncMode(); if (v === 'rainbow') { root.classList.add('rb-on'); drawRainbow(); } emit(); commit(); }, 'Colour or rainbow');
    prevWas.style.background = start === RAINBOW ? rbColor : (start || o.fallback || 'transparent');
    el.append(h('div.row.cp-top', h('span.cp-prev', prevWas, prevNow), h('div.cp-meta', spaceTag, gamutLamp)), modeSeg, colorBox, rbBox);
    paint(); drawSwatches(); if (mode === 'rainbow') drawRainbow();
    Site.wireSearch(swSearch, { items: () => $$('.cp-sw', swBox), text: (x) => x.dataset.search, sample: () => NAMED.slice(0, 40).map(([n]) => n) });
    return { el, value, set: (v) => { if (v === RAINBOW) { mode = 'rainbow'; if (modeSeg) syncMode(); drawRainbow(); } else { const p = C.parse(v); if (p) setColor(p.c, p.space); } } };
  }
  // Opens a picker in its own floating panel beside the control that asked for it.
  function openPicker(anchor, o) {
    if (PANELS.picker) PANELS.picker.close(true);
    let latest = o.value; let wasReset = false;
    return floatPanel({ id: 'picker', title: o.title || 'Colour', emoji: '🎨', anchor, w: 380, h: 620,
      build: (body) => {
        const cp = colorPicker({ ...o, onInput: (v) => { latest = v; if (o.onInput) o.onInput(v); }, onCommit: (v) => { latest = v; if (o.onCommit) o.onCommit(v); } });
        body.append(cp.el, h('div.row.cp-foot', o.onReset ? keybtn('Reset to default', 'refresh', () => { wasReset = true; o.onReset(); PANELS.picker && PANELS.picker.close(); }) : null, h('span.grow'),
          h('button.btn.small', { type: 'button', onclick: () => { PANELS.picker && PANELS.picker.close(); } }, ic('check', 16), 'Done')));
      },
      onClose: () => { if (!wasReset && o.onDone) o.onDone(latest); } });
  }
  // A small swatch key that shows the current value and opens the picker.
  function colorKey(label, getVal, o) {
    const b = h('button.apx-swkey', { type: 'button', 'aria-label': `${label}: ${t('open the colour picker')}`, title: label });
    const paintKey = () => { const v = getVal(); b.style.setProperty('--sw', v === RAINBOW ? rbColor : v || 'transparent'); b.classList.toggle('unset', !v); b.classList.toggle('rb', v === RAINBOW); b.dataset.v = v || ''; };
    paintKey();
    b.addEventListener('click', () => openPicker(b, { ...o, value: getVal(), title: label, onReset: o.onReset ? () => { o.onReset(); paintKey(); } : null, onInput: (v) => { o.onInput && o.onInput(v); paintKey(); }, onCommit: (v) => { o.onCommit && o.onCommit(v); paintKey(); }, onDone: (v) => { o.onDone && o.onDone(v); paintKey(); } }));
    b._paint = paintKey; return b;
  }

  // ---------- Fonts: bundled faces, common system faces, and installed faces where the browser can list them ----------
  const FONTS = [
    ['Built into this site', [['Inter', '"Inter",system-ui,sans-serif'], ['Space Grotesk', '"Space Grotesk",system-ui,sans-serif'], ['JetBrains Mono', '"JetBrains Mono",ui-monospace,monospace']]],
    ['On most systems', [['System interface', 'system-ui,sans-serif'], ['Segoe UI', '"Segoe UI",system-ui,sans-serif'], ['Helvetica or Arial', 'Helvetica,Arial,sans-serif'], ['Verdana', 'Verdana,Tahoma,sans-serif'], ['Tahoma', 'Tahoma,Verdana,sans-serif'], ['Trebuchet MS', '"Trebuchet MS",sans-serif'], ['Georgia', 'Georgia,serif'], ['Times', '"Times New Roman",Times,serif'], ['Rounded', 'ui-rounded,"SF Pro Rounded","Arial Rounded MT Bold",system-ui,sans-serif'], ['Courier', '"Courier New",Courier,monospace'], ['System monospace', 'ui-monospace,Menlo,Consolas,monospace'], ['Chinese, Hong Kong', '"PingFang HK","Microsoft JhengHei","Noto Sans HK",sans-serif']]],
  ];
  let installedFonts = [];
  const safeFont = (f) => (typeof f === 'string' && /^[\w\s,"'.-]{1,160}$/.test(f) ? f : '');
  function fontPicker(current, onPick, label = 'Font') {
    const wrap = h('div.fontpick');
    const sb = Site.searchBar('Find a font', 'Find a font');
    const list = h('div.fontlist', { role: 'listbox', 'aria-label': label });
    const note = h('div.small.muted');
    function draw() {
      const groups = [...FONTS, ...(installedFonts.length ? [['Installed on this device', installedFonts.map((n) => [n, `"${n.replace(/"/g, '')}",system-ui,sans-serif`])]] : [])];
      list.replaceChildren(h('button.fontopt', { type: 'button', role: 'option', 'aria-selected': String(!current), 'data-search': 'default built-in', onclick: () => { current = ''; onPick(''); draw(); } }, t('Built-in default')),
        ...groups.flatMap(([g, fonts]) => [h('div.grp.small.muted', t(g)), ...fonts.map(([n, css]) => h('button.fontopt', { type: 'button', role: 'option', 'aria-selected': String(current === css), 'data-search': `${n} ${g}`, style: { fontFamily: css }, onclick: () => { current = css; onPick(css); draw(); } }, n, h('span.small.muted', ' Aa 字體')))]));
      if (sb._search) sb._search.refresh();
    }
    const loadBtn = keybtn('List fonts installed on this device', 'text', async () => {
      if (!window.queryLocalFonts) { note.textContent = t('This browser cannot list installed fonts. Chrome and Edge on a computer can, after you allow it. You can still pick any font above.'); return; }
      try { const fs = await window.queryLocalFonts(); installedFonts = [...new Set(fs.map((f) => f.family))].filter((n) => safeFont(n)).sort().slice(0, 600); note.textContent = `${installedFonts.length} ${t('installed font families found. They stay in this page only.')}`; draw(); }
      catch { note.textContent = t('Listing installed fonts was not allowed. You can still pick any font above.'); }
    });
    wrap.append(sb, loadBtn, note, list); draw();
    Site.wireSearch(sb, { items: () => $$('.fontopt', list), text: (x) => x.dataset.search, sample: () => FONTS.flatMap(([, f]) => f.map(([n]) => n)) });
    return wrap;
  }

  // ---------- Per-element appearance: properties, states, parts and the stylesheet that renders them ----------
  const SHADOWS = { none: 'none', soft: '0 8px 24px rgba(0,0,0,.35)', deep: '0 24px 60px rgba(0,0,0,.6)', glow: '0 0 28px var(--glow)', ring: '0 0 0 3px var(--acc)', inset: 'inset 0 3px 10px rgba(0,0,0,.8)' };
  const EASES = [['ease', 'Ease'], ['linear', 'Linear'], ['ease-in', 'Ease in'], ['ease-out', 'Ease out'], ['ease-in-out', 'Ease in and out'], ['cubic-bezier(.2,1.6,.4,1)', 'Springy'], ['cubic-bezier(.2,1,.3,1)', 'Emphasized'], ['steps(4)', 'Stepped']];
  const P = (id, tab, label, type, extra = {}) => ({ id, tab, t: label, type, ...extra });
  const PROPS = [
    P('color', 'colour', 'Text colour', 'color', { css: 'color' }),
    P('bg', 'colour', 'Background', 'color', { css: 'background' }),
    P('borderColor', 'colour', 'Border colour', 'color', { css: 'border-color' }),
    P('acc', 'colour', 'Accent inside this element', 'color', { css: '--acc', note: 'Recolours lamps, keys and highlights inside this element only.' }),
    P('outlineColor', 'colour', 'Focus ring colour', 'color', { css: 'outline-color' }),
    P('borderWidth', 'box', 'Border width', 'px', { css: 'border-width', min: 0, max: 24, step: 1 }),
    P('borderStyle', 'box', 'Border style', 'choice', { css: 'border-style', opts: [['solid', 'Solid'], ['dashed', 'Dashed'], ['dotted', 'Dotted'], ['double', 'Double'], ['none', 'None']] }),
    P('radius', 'box', 'Corner radius', 'px', { css: 'border-radius', min: 0, max: 80, step: 1 }),
    P('width', 'box', 'Width', 'len', { css: 'width' }),
    P('minHeight', 'box', 'Height, at least', 'px', { css: 'min-height', min: 0, max: 1200, step: 4 }),
    P('hidden', 'box', 'Hidden', 'bool', { note: 'Hides this element. Bring it back from Settings, Look, Edited elements.' }),
    P('padding', 'spacing', 'Inner spacing', 'px', { css: 'padding', min: 0, max: 120, step: 1 }),
    P('margin', 'spacing', 'Outer spacing', 'px', { css: 'margin', min: -60, max: 120, step: 1 }),
    P('gap', 'spacing', 'Gap between children', 'px', { css: 'gap', min: 0, max: 96, step: 1 }),
    P('font', 'text', 'Font', 'font', { css: 'font-family' }),
    P('fontSize', 'text', 'Font size', 'px', { css: 'font-size', min: 8, max: 140, step: 0.5 }),
    P('fontWeight', 'text', 'Weight', 'choice', { css: 'font-weight', opts: [['300', 'Light'], ['400', 'Regular'], ['600', 'Semibold'], ['700', 'Bold'], ['900', 'Black']] }),
    P('fontStyle', 'text', 'Style', 'choice', { css: 'font-style', opts: [['normal', 'Upright'], ['italic', 'Italic']] }),
    P('decoration', 'text', 'Lines', 'choice', { css: 'text-decoration-line', opts: [['none', 'None'], ['underline', 'Underline'], ['line-through', 'Strikethrough'], ['overline', 'Overline']] }),
    P('letterSpacing', 'text', 'Letter spacing', 'px', { css: 'letter-spacing', min: -3, max: 20, step: 0.1 }),
    P('lineHeight', 'text', 'Line height', 'num', { css: 'line-height', min: 0.8, max: 3, step: 0.05 }),
    P('textTransform', 'text', 'Capitals', 'choice', { css: 'text-transform', opts: [['none', 'As written'], ['uppercase', 'All capitals'], ['lowercase', 'All small'], ['capitalize', 'Each word']] }),
    P('textAlign', 'text', 'Alignment', 'choice', { css: 'text-align', opts: [['left', 'Left'], ['center', 'Centre'], ['right', 'Right'], ['justify', 'Justify']] }),
    P('opacity', 'effects', 'Opacity', 'pct', { css: 'opacity', min: 0, max: 100, step: 1 }),
    P('shadow', 'effects', 'Shadow and glow', 'choice', { css: 'box-shadow', opts: [['none', 'None'], ['soft', 'Soft'], ['deep', 'Deep'], ['glow', 'Glow'], ['ring', 'Ring'], ['inset', 'Inset']] }),
    P('blur', 'effects', 'Blur', 'px', { filter: 'blur', min: 0, max: 20, step: 0.5 }),
    P('brightness', 'effects', 'Brightness', 'pct', { filter: 'brightness', min: 20, max: 200, step: 1 }),
    P('saturate', 'effects', 'Saturation', 'pct', { filter: 'saturate', min: 0, max: 300, step: 1 }),
    P('hueRotate', 'effects', 'Hue shift', 'deg', { filter: 'hue-rotate', min: -180, max: 180, step: 1 }),
    P('rotate', 'effects', 'Rotate', 'deg', { css: 'rotate', min: -180, max: 180, step: 1 }),
    P('scale', 'effects', 'Scale', 'pct', { css: 'scale', min: 25, max: 300, step: 1 }),
    P('transDur', 'motion', 'Transition length', 'ms', { css: 'transition-duration', min: 0, max: 3000, step: 10, motion: true }),
    P('transDelay', 'motion', 'Transition delay', 'ms', { css: 'transition-delay', min: -1000, max: 3000, step: 10, motion: true }),
    P('transEase', 'motion', 'Transition easing', 'choice', { css: 'transition-timing-function', opts: EASES, motion: true }),
    P('transProp', 'motion', 'What transitions', 'choice', { css: 'transition-property', opts: [['all', 'Everything'], ['color,background-color,border-color', 'Colours'], ['transform,translate,scale,rotate', 'Movement'], ['opacity', 'Fading'], ['none', 'Nothing']], motion: true }),
    P('anim', 'motion', 'Animation', 'choice', { opts: [['run', 'Running'], ['pause', 'Paused'], ['off', 'Off']] }),
    P('animDur', 'motion', 'Animation length', 'sec', { css: 'animation-duration', min: 0.1, max: 60, step: 0.1, motion: true }),
    P('animDelay', 'motion', 'Animation delay', 'sec', { css: 'animation-delay', min: -30, max: 30, step: 0.1, motion: true }),
    P('animIter', 'motion', 'Repeats', 'choice', { css: 'animation-iteration-count', opts: [['infinite', 'Forever'], ['1', 'Once'], ['2', 'Twice'], ['3', 'Three times']], motion: true }),
    P('animDir', 'motion', 'Direction', 'choice', { css: 'animation-direction', opts: [['normal', 'Forward'], ['reverse', 'Backward'], ['alternate', 'Bounce'], ['alternate-reverse', 'Bounce backward']], motion: true }),
    P('animEase', 'motion', 'Animation easing', 'choice', { css: 'animation-timing-function', opts: EASES, motion: true }),
  ];
  const PBYID = Object.fromEntries(PROPS.map((p) => [p.id, p]));
  const TABS = [['colour', 'Colour'], ['box', 'Box'], ['spacing', 'Spacing'], ['text', 'Text'], ['effects', 'Effects'], ['motion', 'Motion'], ['more', 'More']];
  const STATES = [['normal', 'Normal'], ['hover', 'Hover'], ['focus', 'Focus'], ['active', 'Pressed'], ['disabled', 'Disabled']];
  const STATESEL = { normal: '', hover: ':hover', focus: ':focus-visible', active: ':active', disabled: ':disabled' };
  const PARTS = [['el', 'Element'], ['before', 'Before decoration'], ['after', 'After decoration']];
  const PARTSEL = { el: '', before: '::before', after: '::after' };
  const SCOPES = [['one', 'This element'], ['like', 'All like it, this page'], ['likeall', 'All like it, every page']];
  // Validate one value for one property. Returns the clean value or undefined (rejected).
  function cleanVal(p, v) {
    if (v == null || v === '') return undefined;
    switch (p.type) {
      case 'color': { if (v === RAINBOW) return RAINBOW; const q = C.parse(v); return q ? C.hex(C.clip(q.c), q.c.a < 1) : undefined; }
      case 'px': case 'num': case 'pct': case 'ms': case 'sec': case 'deg': { const n = Number(v); return Number.isFinite(n) ? clamp(n, p.min, p.max) : undefined; }
      case 'choice': return p.opts.some(([o]) => o === v) ? v : undefined;
      case 'font': return safeFont(v) || undefined;
      case 'bool': return v === true ? true : undefined;
      case 'len': return /^(auto|\d{1,4}(\.\d+)?(px|%|vw|rem))$/.test(String(v)) ? String(v) : undefined;
      default: return undefined;
    }
  }
  function cssVal(p, v) {
    switch (p.type) {
      case 'color': return v === RAINBOW ? rbColor : v;
      case 'px': return `${v}px`; case 'ms': return `${v}ms`; case 'sec': return `${v}s`; case 'deg': return `${v}deg`;
      case 'pct': return p.id === 'opacity' ? String(v / 100) : `${v}%`;
      default: return String(v);
    }
  }
  function declsFor(props) {
    const plain = []; const motion = [];
    const filters = [];
    for (const p of PROPS) {
      const v = props[p.id]; if (v === undefined) continue;
      if (p.id === 'hidden') { plain.push('display:none'); continue; }
      if (p.id === 'anim') { if (v === 'off') plain.push('animation:none'); else if (v === 'pause') plain.push('animation-play-state:paused'); continue; }
      if (p.id === 'shadow') { plain.push(`box-shadow:${SHADOWS[v]}`); continue; }
      if (p.id === 'bg') { plain.push(`background:${cssVal(p, v)}`); continue; }
      if (p.filter) { filters.push(`${p.filter}(${p.id === 'brightness' || p.id === 'saturate' ? v / 100 : cssVal(p, v)})`); continue; }
      if (p.id === 'scale') { plain.push(`scale:${v / 100}`); continue; }
      (p.motion ? motion : plain).push(`${p.css}:${cssVal(p, v)}`);
    }
    if (props.borderWidth !== undefined && props.borderStyle === undefined) plain.push('border-style:solid');
    if (filters.length) plain.push(`filter:${filters.join(' ')}`);
    return { plain, motion };
  }
  const selOk = (s) => { try { document.querySelector(s); return true; } catch { return false; } };
  let compareOff = false; // hold-to-compare shows the built-in look for a moment
  function renderLooks() {
    const st = document.getElementById('apx-looks') || document.head.appendChild(h('style', { id: 'apx-looks' }));
    if (compareOff) { st.textContent = ''; return; }
    let out = ''; let rb = !!S.accentRainbow || S.logoBg === RAINBOW || S.logoFg === RAINBOW || !!PANELS.picker;
    for (const e of Object.values(S.looks)) {
      if (!e || !e.sel || !e.rules || (e.scope !== 'likeall' && e.page !== page) || !selOk(e.sel)) continue;
      for (const [k, props] of Object.entries(e.rules)) {
        const [part, state] = k.split('|'); if (!(part in PARTSEL) || !(state in STATESEL)) continue;
        const s = e.sel.split(',').map((x) => `${x.trim()}${STATESEL[state]}${PARTSEL[part]}`).join(',');
        const { plain, motion } = declsFor(props);
        if (Object.values(props).includes(RAINBOW)) rb = true;
        if (plain.length) out += `${s}{${plain.map((d) => `${d}!important`).join(';')}}\n`;
        // Motion edits never switch animation back on when animations are off or reduced motion is asked for.
        if (motion.length) out += `@media (prefers-reduced-motion: no-preference){html:not(.still):not(.low-stim):not(.lowstim) ${s.split(',').join(',html:not(.still):not(.low-stim):not(.lowstim) ')}{${motion.map((d) => `${d}!important`).join(';')}}}\n`;
      }
    }
    st.textContent = out; root.classList.toggle('rb-on', rb);
  }
  // Which element am I editing: a stable selector, a friendly name.
  const SKIPCLS = /^(on|open|sel|teleported|dragging|bad|unset|folded|shine|apx-.*|layer-open|still|light|compact|rb-on)$/;
  const cssId = (s) => (window.CSS && CSS.escape ? CSS.escape(s) : s.replace(/[^\w-]/g, '\\$&'));
  function likeSel(el) { return el.tagName.toLowerCase() + [...el.classList].filter((c) => !SKIPCLS.test(c)).slice(0, 3).map((c) => '.' + cssId(c)).join(''); }
  function oneSel(el) {
    if (el === document.body) return 'body';
    if (el.id && $$(`#${cssId(el.id)}`).length === 1) return `#${cssId(el.id)}`;
    const parts = []; let n = el;
    while (n && n !== document.body && n.nodeType === 1) {
      if (n !== el && n.id && $$(`#${cssId(n.id)}`).length === 1) { parts.unshift(`#${cssId(n.id)}`); n = null; break; }
      const p = n.parentElement; if (!p) break;
      parts.unshift(`${n.tagName.toLowerCase()}:nth-child(${[...p.children].indexOf(n) + 1})`); n = p;
    }
    if (n === document.body) parts.unshift('body');
    return parts.join(' > ');
  }
  const KIND = { A: 'Link', BUTTON: 'Button', H1: 'Heading', H2: 'Heading', H3: 'Heading', P: 'Paragraph', ARTICLE: 'Panel', SECTION: 'Section', HEADER: 'Top bar', FOOTER: 'Footer', NAV: 'Navigation', MAIN: 'Page body', LABEL: 'Switch', TABLE: 'Table', TR: 'Table row', TD: 'Table cell', TH: 'Column heading', INPUT: 'Field', IMG: 'Picture', svg: 'Icon', LI: 'List item', SPAN: 'Text', DIV: 'Box', ASIDE: 'Side panel', DETAILS: 'Fold-out panel', SUMMARY: 'Fold-out title', BODY: 'Whole page' };
  function friendly(el) {
    const cls = el.classList || { contains: () => false };
    const kind = cls.contains('card') ? 'Panel' : cls.contains('btn') ? 'Button' : cls.contains('chip') ? 'Key' : cls.contains('lamp') ? 'Lamp' : cls.contains('seg') && !el.closest('.segs') ? 'Readout' : cls.contains('gauge') ? 'Gauge' : cls.contains('lever') ? 'Lever' : cls.contains('tag') ? 'Tag' : cls.contains('logo') ? 'Logo' : cls.contains('iconkey') ? 'Icon key' : KIND[el.tagName] || 'Element';
    const txt = (el.getAttribute && (el.getAttribute('aria-label') || '')) || (el.innerText || el.textContent || '').replace(/\s+/g, ' ').trim();
    return `${t(kind)}${txt ? ` "${txt.slice(0, 36)}${txt.length > 36 ? '…' : ''}"` : ''}`;
  }
  const lookKey = (scope, sel) => `${scope}:${scope === 'likeall' ? '' : page + ':'}${sel}`;
  // Undo and redo across every appearance change in this visit; history keeps the record.
  const UNDO = []; const REDO = []; let lastPush = 0;
  function pushUndo(force) { const now = Date.now(); if (!force && now - lastPush < 700) return; lastPush = now; UNDO.push(JSON.stringify(S.looks)); if (UNDO.length > 120) UNDO.shift(); REDO.length = 0; }
  function saveLooks() { Site.set('looks', S.looks, true); renderLooks(); Site.emit('apx-looks'); }
  function undo() { if (!UNDO.length) { note('apx.nothing'); return; } REDO.push(JSON.stringify(S.looks)); S.looks = JSON.parse(UNDO.pop()); saveLooks(); history('Undo'); note('apx.undo', {}, 'history'); }
  function redo() { if (!REDO.length) { note('apx.nothing'); return; } UNDO.push(JSON.stringify(S.looks)); S.looks = JSON.parse(REDO.pop()); saveLooks(); history('Redo'); note('apx.redo', {}, 'history'); }
  const histTimers = {};
  function setProp(key, meta, rk, pid, v) {
    const p = PBYID[pid]; const clean = v === null ? undefined : cleanVal(p, v);
    pushUndo();
    const e = S.looks[key] || (S.looks[key] = { ...meta, rules: {} });
    const r = e.rules[rk] || (e.rules[rk] = {});
    if (clean === undefined) delete r[pid]; else r[pid] = clean;
    if (!Object.keys(r).length) delete e.rules[rk];
    if (!Object.keys(e.rules).length && !e.unknown) delete S.looks[key];
    saveLooks();
    clearTimeout(histTimers[key + pid]);
    histTimers[key + pid] = setTimeout(() => history(clean === undefined ? 'Appearance property reset' : 'Appearance changed', `${meta.label}: ${t(p.t)} ${clean === undefined ? '' : '= ' + clean} (${rk.replace('|', ', ')})`), 1200);
  }
  function resetEntry(key, quiet) {
    const e = S.looks[key]; if (!e) return; pushUndo(true); delete S.looks[key]; saveLooks();
    history('Element appearance reset', e.label); if (!quiet) note('apx.reset.el', { name: e.label }, 'refresh');
  }
  function resetAll() {
    const n = Object.keys(S.looks).length; pushUndo(true); S.looks = {}; saveLooks(); history('All appearance edits reset', `${n}`); note('apx.reset.all', { n }, 'refresh');
  }
  let styleClip = LS('man-site-styleclip', null);

  // ---------- The editor panel: anchored beside the element, non-modal, focus goes back on close ----------
  let ring = null; let ringRaf = 0; let ED = null;
  function ringTo(el) {
    if (!ring) ring = document.body.appendChild(h('div.apx-ring', { 'aria-hidden': 'true' }));
    cancelAnimationFrame(ringRaf);
    const step = () => { if (!ED || !el.isConnected) { ring.hidden = true; return; } const r = el.getBoundingClientRect(); ring.hidden = false; Object.assign(ring.style, { left: `${r.left - 4}px`, top: `${r.top - 4}px`, width: `${r.width + 8}px`, height: `${r.height + 8}px` }); ringRaf = requestAnimationFrame(step); };
    step();
  }
  function numCtl(p, val, fallback, onInput, onCommit) {
    const shown = val !== undefined ? val : fallback;
    const fmt = (v) => `${Number(v).toFixed(p.step < 1 ? (p.step < 0.1 ? 2 : 1) : 0)}${{ px: ' px', pct: ' %', ms: ' ms', sec: ' s', deg: '°' }[p.type] || ''}`;
    const f = fader(p.min, p.max, p.step, shown, { label: t(p.t), fmt, width: '120px', input: (v) => { box.value = v; onInput(v); }, change: onCommit });
    const box = h('input.apx-num', { type: 'number', min: p.min, max: p.max, step: p.step, value: shown, 'aria-label': `${t(p.t)} ${t('exact value')}`,
      onchange: (e) => { const v = clamp(num(e.target.value, shown), p.min, p.max); e.target.value = v; $('input', f).value = v; $('.sval', f).textContent = fmt(v); onInput(v); onCommit(v); } });
    return h('span.apx-numctl', f, box);
  }
  function computedNum(el, prop, p) {
    try {
      const cs = getComputedStyle(el, ED && ED.part !== 'el' ? `::${ED.part}` : null); const v = parseFloat(cs.getPropertyValue(prop));
      if (!Number.isFinite(v)) return p.min > 0 ? p.min : clamp(0, p.min, p.max);
      return clamp(prop === 'opacity' ? v * 100 : v, p.min, p.max);
    } catch { return p.min; }
  }
  function effectiveBg(el) {
    for (let n = el; n && n.nodeType === 1; n = n.parentElement) { const c = C.fromCss(getComputedStyle(n).backgroundColor); if (c && c.a > 0.5) return c; }
    return pageBg();
  }
  function openEditor(target, opts = {}) {
    if (!target || target.nodeType !== 1) return;
    if (target.closest('.apx') && !opts.self) { note('apx.self', {}, 'info'); return; }
    if (target.namespaceURI === 'http://www.w3.org/2000/svg' && target.tagName.toLowerCase() !== 'svg') target = target.closest('svg') || target;
    const returnTo = opts.returnTo || (target.matches('a,button,input,select,textarea,[tabindex]') ? target : document.activeElement);
    ED = { target, scope: opts.scope || 'one', part: 'el', state: 'normal', tab: ED ? ED.tab : 'colour', returnTo };
    const existing = PANELS['apx-editor'];
    if (existing) { existing.reanchor(target); drawEditor(); ringTo(target); return; }
    floatPanel({ id: 'apx-editor', title: 'Edit appearance', emoji: '🎨', anchor: target, w: 420, h: 640, focus: true,
      build: () => drawEditor(),
      onClose: () => { ED = null; if (ring) ring.hidden = true; if (PANELS.fonts) PANELS.fonts.close(true); if (PANELS.picker) PANELS.picker.close(true); const r = returnTo; setTimeout(() => { if (r && r.isConnected && r.focus) r.focus({ preventScroll: true }); }, 0); } });
    ringTo(target);
  }
  function edMeta() {
    const sel = ED.scope === 'one' ? oneSel(ED.target) : likeSel(ED.target);
    return { key: lookKey(ED.scope, sel), meta: { sel, scope: ED.scope, page, label: friendly(ED.target) } };
  }
  function drawEditor() {
    const P0 = PANELS['apx-editor']; if (!P0 || !ED) return;
    const body = P0.body; const { key, meta } = edMeta(); const rk = `${ED.part}|${ED.state}`;
    const entry = S.looks[key]; const props = (entry && entry.rules[rk]) || {};
    const count = $$(meta.sel).length;
    const head = h('div.apx-target',
      h('div.row', h('b.apx-tname', meta.label), h('span.grow'), h('span.tag.cyan', `${count} ${t(count === 1 ? 'match' : 'matches')}`)),
      h('code.small.apx-sel', meta.sel),
      h('div.row.apx-nav', keybtn('Parent', null, () => { const p = ED.target.parentElement; if (p && p !== document.documentElement) openEditor(p, { scope: ED.scope, returnTo: ED.returnTo }); }, { title: 'Edit the element around this one' }),
        keybtn('First inside', null, () => { const c = ED.target.firstElementChild; if (c) openEditor(c, { scope: ED.scope, returnTo: ED.returnTo }); }, { title: 'Edit the first element inside this one' }),
        keybtn('Pick another', 'target', () => pickMode(), { title: 'Then click any element on the page. Escape cancels.' })));
    const scopeSeg = seg(SCOPES, ED.scope, (v) => { ED.scope = v; drawEditor(); }, 'Which elements this edit applies to');
    const partSeg = seg(PARTS, ED.part, (v) => { ED.part = v; drawEditor(); }, 'Part of the element');
    const stateSeg = seg(STATES, ED.state, (v) => { ED.state = v; drawEditor(); }, 'State');
    const tabs = h('div.apx-tabs', { role: 'tablist', 'aria-label': 'Property groups' }, ...TABS.map(([id, l]) => {
      const n = id === 'more' ? 0 : PROPS.filter((p) => p.tab === id && props[p.id] !== undefined).length;
      return h('button.apx-tab', { type: 'button', role: 'tab', 'aria-selected': String(ED.tab === id), tabindex: ED.tab === id ? '0' : '-1', id: `apx-tab-${id}`, 'aria-controls': 'apx-tabpanel',
        onclick: () => { ED.tab = id; drawEditor(); setTimeout(() => { const b = $(`#apx-tab-${id}`); if (b) b.focus(); }, 0); } }, t(l), n ? h('span.apx-count', String(n)) : null);
    }));
    tabs.addEventListener('keydown', (e) => { if (e.key !== 'ArrowLeft' && e.key !== 'ArrowRight') return; e.preventDefault(); const i = TABS.findIndex(([id]) => id === ED.tab); ED.tab = TABS[(i + (e.key === 'ArrowLeft' ? -1 : 1) + TABS.length) % TABS.length][0]; drawEditor(); setTimeout(() => { const b = $(`#apx-tab-${ED.tab}`); if (b) b.focus(); }, 0); });
    const search = Site.searchBar('Find a property, for example radius', 'Find a property');
    const panel = h('div.apx-tabpanel', { id: 'apx-tabpanel', role: 'tabpanel', 'aria-labelledby': `apx-tab-${ED.tab}` });
    const set = (pid, v) => { setProp(key, meta, rk, pid, v); };
    function row(p) {
      const v = props[p.id];
      let ctl;
      const cssProp = p.css || (p.filter ? 'filter' : '');
      if (p.type === 'color') {
        let fb = '#FFB300'; try { const c = C.fromCss(getComputedStyle(ED.target, ED.part === 'el' ? null : `::${ED.part}`).getPropertyValue(p.css === 'background' ? 'background-color' : p.css)); if (c) fb = C.hex(c, c.a < 1); } catch { /* keep */ }
        const contrast = p.id === 'color' ? [{ label: 'Against this element\'s background', color: () => effectiveBg(ED.target) }] : p.id === 'bg' ? [{ label: 'With this element\'s text colour', color: () => C.fromCss(getComputedStyle(ED.target).color) || { r: 1, g: 1, b: 1, a: 1 } }] : undefined;
        ctl = colorKey(t(p.t), () => (S.looks[key] && S.looks[key].rules[rk] ? S.looks[key].rules[rk][p.id] : undefined), { fallback: fb, contrast, onInput: (x) => set(p.id, x), onCommit: (x) => set(p.id, x), onReset: () => { set(p.id, null); drawEditor(); }, onDone: () => drawEditor() });
      } else if (['px', 'num', 'pct', 'ms', 'sec', 'deg'].includes(p.type)) {
        const fb = p.filter ? ({ blur: 0, brightness: 100, saturate: 100, 'hue-rotate': 0 })[p.filter] : p.id === 'scale' ? 100 : p.motion ? (p.type === 'ms' ? 0 : 1) : computedNum(ED.target, p.css, p);
        ctl = numCtl(p, v, fb, (x) => set(p.id, x), () => drawEditor());
      } else if (p.type === 'choice') ctl = seg(p.opts.map(([o, l]) => [o, t(l)]), v, (x) => { set(p.id, x); drawEditor(); }, t(p.t));
      else if (p.type === 'bool') ctl = lev(t(p.t), !!v, (x) => { set(p.id, x ? true : null); if (x) note('apx.hidden', { name: meta.label }, 'eyeoff'); drawEditor(); });
      else if (p.type === 'font') ctl = h('button.btn.tonal.small', { type: 'button', style: { fontFamily: v || 'inherit' }, onclick: (e) => openFonts(e.currentTarget, v, (f) => { set(p.id, f || null); drawEditor(); }) }, ic('type', 16), v ? v.split(',')[0].replace(/"/g, '') : t('Built-in'));
      else if (p.type === 'len') ctl = field(v || '', { label: t(p.t), placeholder: 'auto, 320px or 50%', maxlength: 12, onchange: (e) => { const c = cleanVal(p, e.target.value.trim()); if (e.target.value.trim() && c === undefined) { e.target.classList.add('bad'); return; } e.target.classList.remove('bad'); set(p.id, c === undefined ? null : c); drawEditor(); } });
      const rs = v !== undefined ? h('button.iconkey.small.apx-rs', { type: 'button', 'aria-label': `${t('Reset')} ${t(p.t)}`, title: `${t('Reset')} ${t(p.t)}`, onclick: () => { set(p.id, null); drawEditor(); } }, ic('x', 14)) : h('span.apx-rs');
      return h('div.apx-row', { 'data-search': `${t(p.t)} ${p.t} ${p.id} ${cssProp} ${p.tab}` }, h('div.apx-l', h(`span.lamp${v !== undefined ? '.on.amber' : ''}`), h('span', t(p.t)), p.note ? h('small.muted', t(p.note)) : null), ctl, rs);
    }
    const q = () => $('input', search).value;
    function drawTab() {
      const all = !!q();
      if (ED.tab === 'more' && !all) { panel.replaceChildren(moreTab(key, meta, rk)); return; }
      const list = PROPS.filter((p) => all || p.tab === ED.tab);
      const rows = list.map(row);
      const extra = [];
      if (ED.tab === 'colour' && !all) {
        const fg = C.fromCss(getComputedStyle(ED.target).color); const bg = effectiveBg(ED.target);
        if (fg) { const r = C.contrast(C.over(fg, bg), bg); extra.push(h('div.apx-diag', h('span.small', t('Text contrast here')), h('b.mono', `${r.toFixed(2)} : 1`), h(`span.tag${r >= 4.5 ? '.ok' : r >= 3 ? '' : '.err'}`, t(r >= 7 ? 'AAA' : r >= 4.5 ? 'AA' : r >= 3 ? 'AA large text' : 'Too low')))); }
      }
      if (ED.tab === 'motion' && !all) extra.push(h('div.apx-note.small', still() ? t('Animations are off or reduced motion is on, so motion edits are saved but not played. The element stays still and every value stays readable.') : t('Motion edits play only while animations are on. Turning animations off, or asking your system for reduced motion, stops them again.')));
      panel.replaceChildren(...extra, ...rows);
      if (search._search) search._search.refresh();
    }
    const undoKey = iconkey('Undo (Ctrl Z)', 'undo', () => { undo(); drawEditor(); });
    const redoKey = iconkey('Redo (Ctrl Y)', 'redo', () => { redo(); drawEditor(); });
    const cmp = h('button.btn.tonal.small', { type: 'button', 'aria-pressed': 'false', title: t('Hold to see the built-in look'),
      onpointerdown: () => { compareOff = true; renderLooks(); cmp.setAttribute('aria-pressed', 'true'); }, onpointerup: () => { compareOff = false; renderLooks(); cmp.setAttribute('aria-pressed', 'false'); }, onpointerleave: () => { if (compareOff) { compareOff = false; renderLooks(); cmp.setAttribute('aria-pressed', 'false'); } },
      onkeydown: (e) => { if (e.key === ' ' && !e.repeat) { e.preventDefault(); compareOff = true; renderLooks(); cmp.setAttribute('aria-pressed', 'true'); } },
      onkeyup: (e) => { if (e.key === ' ') { compareOff = false; renderLooks(); cmp.setAttribute('aria-pressed', 'false'); } } }, ic('eye', 16), 'Hold to compare');
    const foot = h('div.row.apx-foot', undoKey, redoKey, cmp, h('span.grow'),
      keybtn('Reset element', 'refresh', () => { resetEntry(key); drawEditor(); }, { disabled: !entry }));
    body.replaceChildren(head, h('div.apx-ctl', h('span.small.muted', 'Applies to'), scopeSeg), h('div.apx-ctl', h('span.small.muted', 'Part'), partSeg), h('div.apx-ctl', h('span.small.muted', 'State'), stateSeg), tabs, search, panel, foot);
    drawTab();
    Site.wireSearch(search, { items: () => $$('.apx-row', panel), text: (x) => x.dataset.search, sample: () => PROPS.map((p) => p.t), onchange: (m) => { const all = !!q(); if (panel._all !== all) { panel._all = all; drawTab(); } let n = 0; $$('.apx-row', panel).forEach((r) => { const ok = m(r.dataset.search); r.hidden = !ok; if (ok) n++; }); return n; } });
  }
  function moreTab(key, meta, rk) {
    const entry = S.looks[key];
    const presets = LS('man-site-look-presets', {});
    const nameIn = field('', { label: 'Preset name', placeholder: 'Preset name', maxlength: 40 });
    const presetList = h('div.apx-presets', ...(Object.keys(presets).length ? Object.keys(presets).sort().map((n) => h('div.row.apx-preset', h('b', n), h('span.grow'),
      keybtn('Apply', 'check', () => { applyPreset(n); drawEditor(); }), keybtn('Delete', 'x', () => { const p2 = LS('man-site-look-presets', {}); delete p2[n]; LSset('man-site-look-presets', p2); history('Preset deleted', n); note('apx.preset.deleted', { name: n }); drawEditor(); })))
      : [h('div.small.muted', 'No presets yet. Name the current look and save it to make one.')]));
    const unknown = entry && entry.unknown ? Object.entries(entry.unknown) : [];
    return h('div.apx-more',
      h('div.eyebrow.setcat', 'This element'),
      h('div.row', keybtn('Copy style', 'copy', () => { const r = entry && entry.rules[rk]; styleClip = r ? clone(r) : {}; LSset('man-site-styleclip', styleClip); note('apx.copystyle', {}, 'copy'); }),
        keybtn('Paste style', 'check', () => { if (!styleClip || !Object.keys(styleClip).length) { note('apx.nopaste', {}, 'warning'); return; } pushUndo(true); const e = S.looks[key] || (S.looks[key] = { ...meta, rules: {} }); e.rules[rk] = Object.assign(e.rules[rk] || {}, clone(styleClip)); saveLooks(); history('Style pasted', meta.label); note('apx.pastestyle', { name: meta.label }); drawEditor(); })),
      unknown.length ? h('div.apx-note.small', `${t('Kept from an imported file but not applied, because this website cannot show them:')} ${unknown.map(([k2, v2]) => `${k2} = ${JSON.stringify(v2)}`).join(', ')}`) : null,
      h('div.eyebrow.setcat', 'Whole site'),
      h('div.row', keybtn('Edited elements…', 'list', () => editedDialog()), keybtn('History…', 'history', () => historyDialog())),
      h('div.row', keybtn('Export appearance', 'download', () => exportLook()), keybtn('Import appearance', 'upload', () => importLook())),
      h('div.row', keybtn('Edit this editor', 'palette', () => { const pnl = PANELS['apx-editor'] && PANELS['apx-editor'].el; if (pnl) openEditor(pnl, { self: true, scope: 'likeall', returnTo: ED.returnTo }); }, { title: 'Change how floating panels like this one look, on every page' }),
        keybtn('Reset everything', 'warning', () => confirmResetAll())),
      h('div.eyebrow.setcat', 'Presets'),
      h('div.row', nameIn, keybtn('Save preset', 'plus', () => { const n = nameIn.value.trim().slice(0, 40); if (!n) { nameIn.focus(); return; } const p2 = LS('man-site-look-presets', {}); p2[n] = snapshotLook(); LSset('man-site-look-presets', p2); history('Preset saved', n); note('apx.preset.saved', { name: n }); drawEditor(); })),
      presetList,
      h('div.eyebrow.setcat', 'What this editor can do here'),
      h('div.apx-note.small', t('This website editor changes colour, background, border, corners, size, spacing, font, text, effects, motion timing and visibility, for the element itself, its two decorations, and its normal, hover, focus, pressed and disabled states. Every change shows at once, is kept in this browser, and can be undone, reset, copied, saved as a preset, exported and imported.')),
      h('div.apx-note.small', t('Not on the website: keyframe tracks and timelines, layers, masks, selections and other picture-editor tools. A browser cannot safely rewrite this site\'s own animations or images from a page, so those stay in the desktop app\'s full editor. They are listed here so nothing is hidden.')));
  }
  function confirmResetAll() {
    const n = Object.keys(S.looks).length;
    modal({ title: 'Reset every appearance edit?', emoji: '⚠️', build: (b, close) => {
      b.append(h('p', `${t('This removes all')} ${n} ${t('element edits on every page. Site-wide settings like fonts and the accent stay. You can undo this during this visit.')}`),
        h('div.row', h('button.btn.tonal', { type: 'button', 'data-autofocus': '', onclick: () => close() }, 'Cancel'), h('button.btn.danger', { type: 'button', onclick: () => { resetAll(); close(); drawEditor(); } }, ic('warning', 16), 'Reset every edit')));
    } });
  }
  function openFonts(anchor, cur, pick) {
    if (PANELS.fonts) PANELS.fonts.close(true);
    floatPanel({ id: 'fonts', title: 'Font', emoji: '🔤', anchor, w: 340, h: 520, build: (b) => b.append(fontPicker(cur, (f) => pick(f))) });
  }
  // Pick mode: hover outlines an element, a click edits it, Escape cancels. Keyboard users use Parent and First inside.
  function pickMode() {
    const tip = h('div.apx-picktip', { role: 'status' }, t('Click the element to edit. Escape cancels.'));
    document.body.append(tip); root.classList.add('apx-picking');
    const over = (e) => { if (!e.target.closest('.apx,.apx-picktip')) ringTo(e.target); };
    const click = (e) => { if (e.target.closest('.apx,.apx-picktip')) return; e.preventDefault(); e.stopPropagation(); done(); openEditor(e.target, { scope: ED ? ED.scope : 'one', returnTo: ED && ED.returnTo }); };
    const key = (e) => { if (e.key === 'Escape') { e.preventDefault(); e.stopPropagation(); done(); if (ED) ringTo(ED.target); } };
    function done() { tip.remove(); root.classList.remove('apx-picking'); document.removeEventListener('pointerover', over, true); document.removeEventListener('click', click, true); document.removeEventListener('keydown', key, true); }
    document.addEventListener('pointerover', over, true); document.addEventListener('click', click, true); document.addEventListener('keydown', key, true);
  }
  // Undo and redo keys while the editor has focus
  document.addEventListener('keydown', (e) => {
    if (!e.target.closest || !e.target.closest('[data-panel="apx-editor"]') || e.target.matches('input[type=text],input[type=number],input[type=search]')) return;
    const k = e.key.toLowerCase();
    if ((e.ctrlKey || e.metaKey) && k === 'z' && !e.shiftKey) { e.preventDefault(); undo(); drawEditor(); }
    else if ((e.ctrlKey || e.metaKey) && (k === 'y' || (k === 'z' && e.shiftKey))) { e.preventDefault(); redo(); drawEditor(); }
  });

  // ---------- Presets, export and import (validated, versioned, nothing silently dropped) ----------
  const LOOKKEYS = ['lookFont', 'lookHead', 'lookMono', 'lookRound', 'lookGlow', 'lookGlass', 'lookFx', 'accent', 'accentRainbow', 'accentCustom', 'rainbow', 'logoMode', 'logoPreset', 'logoText', 'logoBg', 'logoFg', 'logoTitle', 'logoSub'];
  function snapshotLook() {
    const site = {}; for (const k of LOOKKEYS) site[k] = clone(S[k]);
    if (site.logoMode === 'image') site.logoMode = 'preset'; // a custom picture never leaves this browser
    return { format: 'material-aws-nuke-appearance', version: 1, savedAt: new Date().toISOString(), looks: clone(S.looks), site };
  }
  function cleanLooks(src, report) {
    const out = {};
    for (const [k, e] of Object.entries(src || {})) {
      if (!e || typeof e !== 'object' || typeof e.sel !== 'string' || e.sel.length > 400 || !selOk(e.sel)) { report.skipped++; continue; }
      const scope = SCOPES.some(([x]) => x === e.scope) ? e.scope : 'one';
      const ent = { sel: e.sel, scope, page: /^[\w-]{0,40}$/.test(e.page || '') ? e.page || '' : '', label: String(e.label || e.sel).slice(0, 120), rules: {} };
      const unknown = Object.assign({}, e.unknown || {});
      for (const [rk, props] of Object.entries(e.rules || {})) {
        const [part, state] = String(rk).split('|');
        if (!(part in PARTSEL) || !(state in STATESEL) || !props || typeof props !== 'object') { unknown[rk] = props; report.kept++; continue; }
        const r = {};
        for (const [pid, v] of Object.entries(props)) { const p = PBYID[pid]; const c = p ? cleanVal(p, v) : undefined; if (c === undefined) { unknown[`${rk} ${pid}`] = v; report.kept++; } else r[pid] = c; }
        if (Object.keys(r).length) ent.rules[rk] = r;
      }
      if (Object.keys(unknown).length) ent.unknown = unknown;
      if (Object.keys(ent.rules).length || ent.unknown) { out[k.slice(0, 600)] = ent; report.n++; }
    }
    return out;
  }
  function applySnapshot(snap, label) {
    if (!snap || snap.format !== 'material-aws-nuke-appearance') throw new Error(t('This is not a Material aws-nuke appearance file.'));
    if (snap.version !== 1) throw new Error(`${t('This file is version')} ${snap.version}. ${t('This website reads version 1.')}`);
    const report = { n: 0, kept: 0, skipped: 0 };
    const looks = cleanLooks(snap.looks, report);
    pushUndo(true); S.looks = looks; Site.set('looks', looks, true);
    const site = snap.site || {};
    for (const k of LOOKKEYS) {
      if (!(k in site)) continue; const v = site[k];
      if (['accent', 'accentCustom', 'logoBg', 'logoFg'].includes(k)) { const c = v === '' ? '' : cleanVal({ type: 'color' }, v); if (c !== undefined && c !== RAINBOW) S[k] = c; else report.kept++; }
      else if (['lookFont', 'lookHead', 'lookMono'].includes(k)) S[k] = v === '' ? '' : safeFont(v) || S[k];
      else if (['lookFx', 'accentRainbow'].includes(k)) S[k] = !!v;
      else if (['lookRound', 'lookGlow', 'lookGlass'].includes(k)) S[k] = num(v, S[k]);
      else if (k === 'rainbow') S.rainbow = v;
      else if (['logoTitle', 'logoSub', 'logoText'].includes(k)) S[k] = String(v || '').slice(0, k === 'logoText' ? 3 : 40);
      else if (k === 'logoMode') S[k] = v === 'text' ? 'text' : 'preset';
      else if (k === 'logoPreset') S[k] = LOGOS[v] ? v : 'atom';
    }
    sane(); Site.set('looks', S.looks); applyAll(); renderLooks();
    history(label, `${report.n} element styles, ${report.kept} kept but not applied, ${report.skipped} skipped`);
    return report;
  }
  function applyPreset(n) {
    const p2 = LS('man-site-look-presets', {}); if (!p2[n]) return;
    try { applySnapshot(p2[n], `Preset applied: ${n}`); note('apx.preset.applied', { name: n }, 'palette'); } catch (err) { note('apx.importbad', { why: err.message }, 'warning'); }
  }
  function exportLook() {
    const file = `material-aws-nuke-appearance-${new Date().toISOString().slice(0, 10)}.json`;
    download(file, JSON.stringify(snapshotLook(), null, 2)); history('Appearance exported', file); note('apx.exported', { file }, 'download');
  }
  function importLook() {
    pickFile('.json,application/json', (f) => {
      if (f.size > 1048576) { note('apx.importbad', { why: t('The file is larger than 1 MB.') }, 'warning'); return; }
      f.text().then((txt) => {
        let snap; try { snap = JSON.parse(txt); } catch { note('apx.importbad', { why: t('The file is not valid JSON.') }, 'warning'); return; }
        try {
          const r = applySnapshot(snap, `Appearance imported from ${f.name.slice(0, 60)}`);
          const extra = r.kept || r.skipped ? `${r.kept} ${t('values kept but not applied')}, ${r.skipped} ${t('elements skipped. Edited elements lists what was kept.')}` : t('Everything applied.');
          note('apx.imported', { n: r.n, extra }, 'upload'); if (ED) drawEditor();
        } catch (err) { note('apx.importbad', { why: err.message }, 'warning'); }
      });
    });
  }

  // ---------- Lists: edited elements and history, each with a search and the regex builder ----------
  function listDialog({ title, emoji, items, empty, row, extra }) {
    modal({ title, emoji, wide: true, build: (b) => {
      const sb = Site.searchBar('Filter this list', 'Filter this list');
      const list = h('div.apx-list', { role: 'list' });
      const draw = () => { const it = items(); list.replaceChildren(...(it.length ? it.map((x) => { const r = row(x, draw); r.setAttribute('role', 'listitem'); return r; }) : [h('div.apx-empty.small.muted', empty)])); if (sb._search) sb._search.refresh(); };
      b.append(extra ? extra(draw) : '', sb, list); draw();
      Site.wireSearch(sb, { items: () => $$('.apx-li', list), text: (x) => x.dataset.search });
    } });
  }
  function editedDialog() {
    listDialog({ title: 'Edited elements', emoji: '🎨', empty: 'No elements edited yet. Right-click anything on the site and pick Edit appearance… to start.',
      items: () => Object.entries(S.looks).sort((a, b) => (a[1].page || '').localeCompare(b[1].page || '')),
      extra: (draw) => h('div.row', keybtn('Export appearance', 'download', exportLook), keybtn('Import appearance', 'upload', () => { importLook(); setTimeout(draw, 800); }), h('span.grow'), keybtn('Reset every edit', 'warning', () => { confirmResetAll(); setTimeout(draw, 400); })),
      row: ([key, e], draw) => {
        const here = e.scope === 'likeall' || e.page === page; const els = here && selOk(e.sel) ? $$(e.sel) : [];
        const n = Object.values(e.rules || {}).reduce((s, r) => s + Object.keys(r).length, 0);
        const hidden = Object.values(e.rules || {}).some((r) => r.hidden);
        return h('div.apx-li', { 'data-search': `${e.label} ${e.sel} ${e.page} ${e.scope}` },
          h('div.apx-lit', h('b', e.label), h('code.small', e.sel), h('div.small.muted', `${t((SCOPES.find((x) => x[0] === e.scope) || SCOPES[0])[1])} · ${e.scope === 'likeall' ? t('every page') : `${t('page')} ${e.page}`} · ${n} ${t('values')}${hidden ? ` · ${t('hidden')}` : ''}${e.unknown ? ` · ${Object.keys(e.unknown).length} ${t('kept but not applied')}` : ''}`)),
          h('div.row', els.length ? keybtn('Show', 'eye', () => { const m = $('.apx-scrim'); if (m) m.remove(); Site.flash(els[0]); }) : h('span.small.muted', here ? t('Not on screen now') : t('On another page')),
            hidden ? keybtn('Unhide', 'eye', () => { pushUndo(true); for (const r of Object.values(e.rules)) delete r.hidden; for (const [rk, r] of Object.entries(e.rules)) if (!Object.keys(r).length) delete e.rules[rk]; if (!Object.keys(e.rules).length && !e.unknown) delete S.looks[key]; saveLooks(); history('Element unhidden', e.label); draw(); }) : null,
            els.length ? keybtn('Edit', 'palette', () => { const m = $('.apx-scrim'); if (m) m.remove(); openEditor(els[0], { scope: e.scope }); }) : null,
            keybtn('Reset', 'x', () => { resetEntry(key); draw(); })));
      } });
  }
  function historyDialog() {
    listDialog({ title: 'Appearance history', emoji: '🕰️', empty: 'Nothing recorded yet. Changes to appearance, logo and presets are listed here, newest first.',
      items: () => LS(HKEY, []).slice().reverse(),
      extra: () => h('div.small.muted', t('Kept in this browser only. The newest 500 entries are kept; entries are never edited.')),
      row: (x) => h('div.apx-li', { 'data-search': `${x.what} ${x.detail} ${x.page}` }, h('span.mono.small', `${new Date(x.at).toLocaleDateString()} ${clock(x.at)}`), h('div.apx-lit', h('b', x.what), x.detail ? h('span.small.muted', x.detail) : null), h('span.tag', x.page || '')) });
  }

  // ---------- Site-wide look: fonts, corners, glow, glass and background effects ----------
  function applySiteLook() {
    const st = root.style;
    const dys = S.a11yFont !== 'off' ? DYS[S.a11yFont] : '';
    const setv = (k, v) => (v ? st.setProperty(k, v) : st.removeProperty(k));
    setv('--sans', dys || S.lookFont); setv('--head', dys || S.lookHead); setv('--mono', S.lookMono);
    root.classList.toggle('has-rs', S.lookRound !== 100); st.setProperty('--rs', String(S.lookRound / 100));
    setv('--r', S.lookRound !== 100 ? `${Math.round(22 * S.lookRound / 100)}px` : '');
    setv('--glow', S.lookGlow !== 55 ? `color-mix(in srgb,var(--acc) ${S.lookGlow}%,transparent)` : '');
    setv('--glass', S.lookGlass !== 55 ? (S.theme === 'light' ? `rgba(255,255,255,${Math.min(1, S.lookGlass / 100 + 0.07)})` : `rgba(24,20,34,${S.lookGlass / 100})`) : '');
    root.classList.toggle('no-fx', !S.lookFx);
  }
  const fontName = (v) => (v ? v.split(',')[0].replace(/"/g, '') : t('Built-in'));
  const fontSetting = (id, key, label, d) => Site.setting({ id, cat: 'look', key, t: label, d, explain: `${t('Pick from the faces built into this site, faces found on most systems, or, where the browser allows it, every font installed on this device. The list shows each name in its own face. If a face is missing on another device, the next one in its family is used, and Chinese text falls back to a Hong Kong Chinese face.')}`, keys: 'font typeface family text', fmt: fontName,
    control: () => h('button.btn.tonal.small', { type: 'button', style: { fontFamily: S[key] || 'inherit' }, onclick: (e) => { const btn = e.currentTarget; openFonts(btn, S[key], (f) => { setq(key, f); applySiteLook(); history('Font changed', `${label}: ${fontName(f)}`); btn.textContent = fontName(f); btn.style.fontFamily = f || 'inherit'; }); } }, fontName(S[key])) });
  fontSetting('lookFont', 'lookFont', 'Interface font', 'The font for body text, keys and labels.');
  fontSetting('lookHead', 'lookHead', 'Heading font', 'The font for page and panel headings.');
  fontSetting('lookMono', 'lookMono', 'Readout font', 'The font for readouts, codes and the terminal.');
  const lookSlider = (id, key, label, d, explain, min, max, step, fmt) => Site.setting({ id, cat: 'look', key, t: label, d, explain, keys: `${label} look appearance`, fmt,
    control: () => fader(min, max, step, S[key], { label, fmt, input: (v) => { setq(key, v); applySiteLook(); }, change: (v) => { Site.set(key, v); applySiteLook(); history('Site look changed', `${label}: ${fmt(v)}`); note('look.site', { name: t(label), value: fmt(v) }, 'palette'); } }) });
  lookSlider('lookRound', 'lookRound', 'Corner roundness', 'How round panels, keys and fields are.', 'Scales every corner on the site together, from square at 0 percent to extra round at 250 percent. 100 percent is the built-in shape.', 0, 250, 5, (v) => `${v}%`);
  lookSlider('lookGlow', 'lookGlow', 'Glow strength', 'How strongly lamps, keys and panels glow.', 'Sets how much of the accent colour is mixed into glows and halos. 0 turns glows off; the built-in value is 55.', 0, 100, 1, (v) => `${v}`);
  lookSlider('lookGlass', 'lookGlass', 'Panel glass', 'How see-through the glass panels are.', 'Lower values let more of the background effects show through panels. Higher values make panels solid, which can be easier to read.', 10, 100, 1, (v) => `${v}%`);
  Site.setting({ id: 'lookFx', cat: 'look', key: 'lookFx', t: 'Background effects', d: 'The glowing orbs, radar sweep and grid behind the page.', explain: 'Turning this off leaves a plain background. It also saves a little battery on phones and laptops.', keys: 'background orbs radar grid effects', fmt: (v) => (v ? t('On') : t('Off')),
    control: () => lev(t('Background effects'), S.lookFx, (v) => { Site.set('lookFx', v); applySiteLook(); history('Background effects', v ? 'on' : 'off'); note('look.site', { name: t('Background effects'), value: v ? t('on') : t('off') }, 'eye'); }) });
  Site.setting({ id: 'appearanceEdits', cat: 'look', key: 'looks', t: 'Edited elements', d: 'Every element you changed with Edit appearance…, with show, edit, unhide and reset.', explain: 'Right-click any element on any page, or press Alt Shift E on it, and pick Edit appearance… to change its colour, border, corners, size, spacing, font, effects and motion. This list shows every edit on every page. Export saves them to a file, Import reads one back, and History shows what changed and when.', keys: 'appearance editor element custom style css hidden unhide history presets export import',
    fmt: (v) => `${Object.keys(v || {}).length} ${t('edited')}`,
    control: () => h('div.row.apx-setkeys', keybtn('Open', 'list', () => editedDialog()), keybtn('History', 'history', () => historyDialog())) });

  // ---------- Accent: any colour, or the rainbow (a new setting beside the built-in swatches) ----------
  let ownAccent = false;
  function accentHex() { return S.accent || '#FFB300'; }
  function setAccent(v, commit) {
    ownAccent = true;
    if (v === RAINBOW) { S.accentRainbow = true; if (commit) Site.set('accentRainbow', true, true); else setq('accentRainbow', true); }
    else {
      const p2 = C.parse(v); if (!p2) { ownAccent = false; return; }
      const hex = C.hex(C.clip(p2.c)).slice(0, 7);
      S.accentRainbow = false; S.accentCustom = hex;
      Site.set('accentRainbow', false, true); Site.set('accentCustom', hex, true);
      Site.set('accent', hex === '#FFB300' ? '' : hex, !commit);
    }
    ownAccent = false; applyAccent();
  }
  // Text on the accent stays readable whatever colour is picked.
  function applyAccent() {
    root.classList.toggle('acc-rainbow', !!S.accentRainbow);
    const c = C.parse(accentHex()); const st = root.style;
    if (c && !S.accentRainbow) { const dark = C.contrast(c.c, C.parse('#1A1200').c); const light = C.contrast(c.c, C.parse('#FFFFFF').c); if (light > dark + 0.5) st.setProperty('--on-acc', '#FFFFFF'); else st.removeProperty('--on-acc'); }
    else st.removeProperty('--on-acc');
    renderLooks();
  }
  Site.on('change', (k) => { if (k === 'accent' && !ownAccent && S.accentRainbow) { S.accentRainbow = false; Site.set('accentRainbow', false, true); applyAccent(); } });
  Site.setting({ id: 'accentCustom', cat: 'look', key: 'accentCustom', t: 'Any colour accent', d: 'Pick any accent colour, type one in any notation, or choose the rainbow.', explain: 'Opens the colour picker. Drag in the colour field, type a hex, rgb, hsl, oklch, Lab or colour name, use the eyedropper where the browser has one, or pick a recent colour. Rainbow cycles the accent through the colours at the speed you choose, and settles on one colour when animations are off or your system asks for reduced motion. The built-in swatches above still work and replace this choice.', keys: 'accent colour color custom any hex rgb hsl oklch picker rainbow eyedropper',
    fmt: (v) => (S.accentRainbow ? t('Rainbow') : v || t('Built-in')),
    control: () => h('div.row.apx-setkeys',
      colorKey(t('Accent colour'), () => (S.accentRainbow ? RAINBOW : accentHex()), { rainbow: true, fallback: '#FFB300', contrast: [{ label: 'Text on the accent', color: () => (C.parse(getComputedStyle(root).getPropertyValue('--on-acc').trim()) || C.parse('#1A1200')).c }, { label: 'Against the page background', color: pageBg }],
        onInput: (v) => setAccent(v, false),
        onDone: (v) => { setAccent(v, true); if (v === RAINBOW) note('accent.rainbow', {}, 'palette'); else note('accent.custom', { hex: accentHex() }, 'palette'); rememberColor(v); history('Accent changed', v === RAINBOW ? 'rainbow' : accentHex()); },
        onReset: () => { setAccent('#FFB300', true); Site.set('accentCustom', '', true); note('accent.custom', { hex: '#FFB300' }, 'palette'); history('Accent reset', '#FFB300'); } })) });
  Site.setting({ id: 'rainbowSettings', cat: 'look', key: 'rainbow', t: 'Rainbow speed and colours', d: 'How fast the rainbow cycles, which way, and through which colours.', explain: 'Applies to the rainbow accent and to every element you painted with the rainbow in Edit appearance. Speed 1 is the fastest lap (2 seconds) and 10 the slowest (60 seconds); 4 is the built-in 8 second lap. Under reduced motion the rainbow holds still on its first colour.', keys: 'rainbow speed lap direction hue colours',
    fmt: (v) => `${RB_SECONDS[(v || {}).level || 4]} s`,
    control: () => h('div.row.apx-setkeys', fader(1, 10, 1, S.rainbow.level, { label: t('Rainbow speed'), fmt: (v) => `${RB_SECONDS[v]} s`, input: (v) => { S.rainbow.level = v; setq('rainbow', S.rainbow); rainbowCss(); }, change: () => history('Rainbow speed', `${RB_SECONDS[S.rainbow.level]} s`) }),
      keybtn('Reset', 'refresh', () => { S.rainbow = clone(D.rainbow); Site.set('rainbow', S.rainbow); rainbowCss(); note('rainbow.reset', {}, 'palette'); })) });

  // ---------- Logo and title: glyph presets, letters, colours, a safely converted picture ----------
  const ATOM = '<circle cx="12" cy="12" r="2"/><ellipse cx="12" cy="12" rx="10" ry="4"/><ellipse cx="12" cy="12" rx="10" ry="4" transform="rotate(60 12 12)"/><ellipse cx="12" cy="12" rx="10" ry="4" transform="rotate(120 12 12)"/>';
  const LOGOS = {
    atom: ['Atom (built in)', ATOM],
    radiation: ['Radiation sign', '<circle cx="12" cy="12" r="1.6"/><path d="M12 10.4 9 5.2a8 8 0 0 1 6 0zM13.4 12.8l3 5.2a8 8 0 0 0 3-5.2zM10.6 12.8l-3 5.2a8 8 0 0 1-3-5.2z" fill="currentColor"/>'],
    broom: ['Broom', ICX.broom],
    bolt: ['Lightning bolt', '<path d="M13 2 4 14h7l-1 8 9-12h-7z"/>'],
    shield: ['Shield', '<path d="M12 2 4 5v6c0 5 3.4 9.4 8 11 4.6-1.6 8-6 8-11V5z"/><path d="m9 12 2 2 4-4"/>'],
    power: ['Power key', '<path d="M12 2v10"/><path d="M18.4 6.6a9 9 0 1 1-12.8 0"/>'],
    cloud: ['Mushroom cloud', '<path d="M7 11a5 5 0 0 1 10 0 3 3 0 0 1 0 6H7a3 3 0 0 1 0-6z"/><path d="M10 17v5h4v-5"/>'],
    target: ['Target', '<circle cx="12" cy="12" r="9"/><circle cx="12" cy="12" r="5"/><circle cx="12" cy="12" r="1.5"/>'],
    reactor: ['Reactor core', '<path d="M12 2 21 7v10l-9 5-9-5V7z"/><circle cx="12" cy="12" r="3"/>'],
    gauge: ['Gauge', '<path d="M4 18a8 8 0 1 1 16 0"/><path d="m12 18 4-6"/>'],
    radar: ['Radar', '<circle cx="12" cy="12" r="9"/><path d="M12 12 18 6"/><circle cx="12" cy="12" r="4"/>'],
    rocket: ['Rocket', '<path d="M12 2c3 3 4 7 3 12H9C8 9 9 5 12 2z"/><path d="M9 14l-3 3 1 3 3-2M15 14l3 3-1 3-3-2"/><circle cx="12" cy="9" r="1.5"/>'],
  };
  const LOGOIMG = 'man-site-logo-img';
  const ORIG = { brand: new WeakMap(), title: document.title };
  function brandBits() {
    return $$('.brand').map((b) => {
      const logo = $('.logo', b); const span = [...b.children].find((c) => c.tagName === 'SPAN' && !c.classList.contains('logo')) || null;
      const textNode = [...(span || b).childNodes].find((n) => n.nodeType === 3 && n.nodeValue.trim());
      const small = span ? $('small', span) : null;
      if (!ORIG.brand.has(b)) ORIG.brand.set(b, { logo: logo ? logo.innerHTML : '', text: textNode ? textNode.nodeValue : '', small: small ? small.textContent : '', bg: logo ? logo.style.background : '' });
      return { b, logo, textNode, small, orig: ORIG.brand.get(b) };
    });
  }
  const svgOf = (inner) => `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${inner}</svg>`;
  function logoMarkup(mode = S.logoMode) {
    if (mode === 'image') { const img = LS(LOGOIMG, null); if (img && /^data:image\/png;base64,[A-Za-z0-9+/=]+$/.test(img.data)) return `<img src="${img.data}" alt="" style="width:100%;height:100%;object-fit:contain;border-radius:inherit">`; }
    if (mode === 'text') { const tx = String(S.logoText || 'AN').slice(0, 3).replace(/[<>&"]/g, ''); return `<span class="apx-logotext" aria-hidden="true" data-n="${tx.length}">${tx}</span>`; }
    return svgOf((LOGOS[S.logoPreset] || LOGOS.atom)[1]);
  }
  function applyLogo() {
    const custom = S.logoMode !== 'preset' || S.logoPreset !== 'atom' || S.logoBg || S.logoFg;
    for (const x of brandBits()) {
      if (x.logo) {
        x.logo.innerHTML = custom ? logoMarkup() : x.orig.logo;
        x.logo.classList.toggle('apx-logo', !!custom); x.logo.classList.toggle('apx-logo-img', S.logoMode === 'image');
        x.logo.style.setProperty('--logo-bg', S.logoBg === RAINBOW ? rbColor : S.logoBg || '');
        x.logo.style.setProperty('--logo-fg', S.logoFg === RAINBOW ? rbColor : S.logoFg || '');
        if (!S.logoBg) x.logo.style.removeProperty('--logo-bg'); if (!S.logoFg) x.logo.style.removeProperty('--logo-fg');
      }
      if (x.textNode) x.textNode.nodeValue = S.logoTitle ? x.orig.text.replace(/\S.*\S|\S/, S.logoTitle) : x.orig.text;
      if (x.small) x.small.textContent = S.logoSub || x.orig.small;
    }
    document.title = S.logoTitle ? ORIG.title.replace('Material aws-nuke', S.logoTitle) : ORIG.title;
    root.classList.toggle('rb-on', root.classList.contains('rb-on') || S.logoBg === RAINBOW || S.logoFg === RAINBOW);
  }
  // Safe picture conversion. Only still PNG, JPEG and WebP; size, header and pixel limits are checked before decoding.
  const LIMIT = { bytes: 512 * 1024, side: 4096, pixels: 16777216, out: 80000 };
  function sniff(buf) {
    const u = new Uint8Array(buf); const str = (o, n) => String.fromCharCode(...u.slice(o, o + n));
    const be32 = (o) => ((u[o] << 24) | (u[o + 1] << 16) | (u[o + 2] << 8) | u[o + 3]) >>> 0;
    if (u[0] === 0x89 && str(1, 3) === 'PNG') {
      const w = be32(16), hh = be32(20); let o = 8; let animated = false;
      while (o + 8 < u.length) { const len = be32(o); const type = str(o + 4, 4); if (type === 'acTL') animated = true; if (type === 'IDAT' || type === 'IEND') break; o += 12 + len; }
      return { kind: 'PNG', w, h: hh, animated };
    }
    if (u[0] === 0xff && u[1] === 0xd8 && u[2] === 0xff) {
      let o = 2;
      while (o + 9 < u.length) {
        if (u[o] !== 0xff) { o++; continue; }
        const m = u[o + 1]; const len = (u[o + 2] << 8) | u[o + 3];
        if (m >= 0xc0 && m <= 0xcf && ![0xc4, 0xc8, 0xcc].includes(m)) return { kind: 'JPEG', h: (u[o + 5] << 8) | u[o + 6], w: (u[o + 7] << 8) | u[o + 8], animated: false };
        o += 2 + len;
      }
      return { kind: 'JPEG', w: 0, h: 0, animated: false };
    }
    if (str(0, 4) === 'RIFF' && str(8, 4) === 'WEBP') {
      const fourcc = str(12, 4); let w = 0, hh = 0, animated = false;
      if (fourcc === 'VP8X') { animated = !!(u[20] & 0x02); w = 1 + (u[24] | (u[25] << 8) | (u[26] << 16)); hh = 1 + (u[27] | (u[28] << 8) | (u[29] << 16)); }
      else if (fourcc === 'VP8 ') { w = (u[26] | (u[27] << 8)) & 0x3fff; hh = (u[28] | (u[29] << 8)) & 0x3fff; }
      else if (fourcc === 'VP8L') { const b = u[21] | (u[22] << 8) | (u[23] << 16) | (u[24] << 24); w = (b & 0x3fff) + 1; hh = ((b >> 14) & 0x3fff) + 1; }
      for (let o = 12; o + 4 < Math.min(u.length, 4096); o++) if (str(o, 4) === 'ANIM') animated = true;
      return { kind: 'WebP', w, h: hh, animated };
    }
    return null;
  }
  async function checkPicture(file) {
    if (file.size > LIMIT.bytes) throw new Error(`${t('The file is')} ${(file.size / 1024).toFixed(0)} KB. ${t('The limit is 512 KB.')}`);
    const info = sniff(await file.slice(0, 65536).arrayBuffer());
    if (!info) throw new Error(t('Only PNG, JPEG and WebP pictures can be used. SVG, GIF and other formats are refused for safety.'));
    if (info.animated) throw new Error(`${t('This')} ${info.kind} ${t('is animated. Only still pictures can be used.')}`);
    if (!info.w || !info.h) throw new Error(t('The picture size could not be read from the file header.'));
    if (info.w > LIMIT.side || info.h > LIMIT.side || info.w * info.h > LIMIT.pixels) throw new Error(`${t('The picture is')} ${info.w} × ${info.h}. ${t('The limit is 4096 pixels on each side.')}`);
    let bmp;
    try { bmp = await createImageBitmap(file); } catch { throw new Error(t('The picture could not be decoded. It may be damaged.')); }
    return { info, bmp };
  }
  function renderPicture(bmp, o, size) {
    const cv = h('canvas', { width: size, height: size }); const g = cv.getContext('2d');
    if (o.bg !== 'none') { g.fillStyle = o.bg === 'accent' ? accentHex() : C.hex(pageBg()); g.fillRect(0, 0, size, size); }
    const fit = o.fit === 'cover' ? Math.max(size / bmp.width, size / bmp.height) : Math.min(size / bmp.width, size / bmp.height);
    const sc = fit * (o.zoom / 100); const w = bmp.width * sc; const hh = bmp.height * sc;
    const x = (size - w) * (o.fx / 100); const y = (size - hh) * (o.fy / 100);
    g.imageSmoothingQuality = 'high'; g.drawImage(bmp, x, y, w, hh);
    return cv;
  }
  async function convertPicture(bmp, o) {
    for (const size of [128, 96, 64]) {
      const data = renderPicture(bmp, o, size).toDataURL('image/png');
      if (data.length > LIMIT.out) continue;
      const ok = await new Promise((res) => { const im = new Image(); im.onload = () => res(im.naturalWidth === size); im.onerror = () => res(false); im.src = data; });
      if (!ok) throw new Error(t('The converted picture did not read back correctly.'));
      return { data, size };
    }
    throw new Error(t('Even at 64 pixels the picture is too detailed to store. Try a simpler picture.'));
  }
  function pictureDialog(file) {
    checkPicture(file).then(({ info, bmp }) => {
      const o = { fit: 'contain', zoom: 100, fx: 50, fy: 50, bg: 'none' };
      modal({ title: 'Use a picture as the logo', emoji: '🖼️', build: (b, close) => {
        const prev = h('div.apx-logoprev', { 'aria-label': t('Previews at 16, 32 and 48 pixels on dark and light') });
        const draw = () => { prev.replaceChildren(...[16, 32, 48].flatMap((s) => ['dark', 'light'].map((th) => { const cv = renderPicture(bmp, o, 128); cv.style.width = cv.style.height = `${s}px`; return h(`span.apx-pv.${th}`, cv, h('small', `${s}px`)); }))); };
        const focal = h('div.apx-col', fader(0, 100, 1, o.fx, { label: t('Focus left to right'), fmt: (v) => `${v}%`, input: (v) => { o.fx = v; draw(); } }), fader(0, 100, 1, o.fy, { label: t('Focus top to bottom'), fmt: (v) => `${v}%`, input: (v) => { o.fy = v; draw(); } }));
        b.append(h('p.small.muted', `${file.name.slice(0, 60)} · ${info.kind} · ${info.w} × ${info.h} · ${(file.size / 1024).toFixed(0)} KB`),
          h('div.apx-grid2',
            h('span.small', t('Shape')), seg([['contain', 'Fit inside'], ['cover', 'Fill and crop']], o.fit, (v) => { o.fit = v; draw(); }, t('Shape')),
            h('span.small', t('Zoom')), fader(50, 300, 5, o.zoom, { label: t('Zoom'), fmt: (v) => `${v}%`, input: (v) => { o.zoom = v; draw(); } }),
            h('span.small', t('Focus point')), focal,
            h('span.small', t('Background')), seg([['none', 'See-through'], ['panel', 'Panel colour'], ['accent', 'Accent']], o.bg, (v) => { o.bg = v; draw(); }, t('Background'))),
          prev,
          h('p.small.muted', t('The picture is redrawn at 128 by 128 pixels (smaller if needed to fit 60 KB) and saved as PNG in this browser only. Camera details, colour profiles and anything hidden in the file are dropped. Your current logo stays until you press Use this picture.')),
          h('div.row', h('span.grow'), keybtn('Cancel', 'x', () => { history('Logo picture discarded', file.name.slice(0, 60)); close(); }), h('button.btn.small', { type: 'button', 'data-autofocus': '', onclick: async (e) => {
            const btn = e.currentTarget; btn.disabled = true;
            try {
              const out = await convertPicture(bmp, o);
              if (!LSset(LOGOIMG, { data: out.data, size: out.size, from: `${info.kind} ${info.w}×${info.h}`, at: Date.now() })) throw new Error(t('This browser has no room left to store it.'));
              Site.set('logoMode', 'image'); applyLogo();
              const lost = [`${info.w}×${info.h} → ${out.size}×${out.size}`, info.kind !== 'PNG' ? `${info.kind} → PNG` : null, t('metadata removed')].filter(Boolean).join(', ');
              history('Logo picture set', `${file.name.slice(0, 60)}: ${lost}`); note('logo.image', { detail: lost }, 'image'); close();
            } catch (err) { btn.disabled = false; note('logo.bad', { why: err.message }, 'warning'); }
          } }, ic('check', 16), 'Use this picture')));
        draw();
      } });
    }).catch((err) => { history('Logo picture refused', `${file.name.slice(0, 60)}: ${err.message}`); note('logo.bad', { why: err.message }, 'warning'); });
  }
  function glyphDialog() {
    modal({ title: 'Choose the logo', emoji: '⚛️', build: (b, close) => {
      const sb = Site.searchBar('Find a logo', 'Find a logo');
      const grid = h('div.apx-logogrid', { role: 'radiogroup', 'aria-label': t('Logo') }, ...Object.entries(LOGOS).map(([k, [name, inner]]) => {
        const on = S.logoMode === 'preset' && S.logoPreset === k;
        const btn = h('button.apx-logoopt', { type: 'button', role: 'radio', 'aria-checked': String(on), 'data-search': `${name} ${k}`, onclick: () => { Site.set('logoMode', 'preset'); Site.set('logoPreset', k); applyLogo(); history('Logo changed', name); note('logo.preset', { name: t(name).toLowerCase() }, 'image'); close(); } });
        btn.innerHTML = `<span class="apx-logochip">${svgOf(inner)}</span>`; btn.append(h('span.small', t(name))); return btn;
      }));
      const letters = field(S.logoText, { label: t('Letters for the logo, up to 3'), maxlength: 3, placeholder: 'AN' });
      b.append(sb, grid, h('div.eyebrow', t('Or use letters')), h('div.row', letters, keybtn('Use letters', 'text', () => { const v = letters.value.trim().slice(0, 3); if (!v) return; Site.set('logoText', v); Site.set('logoMode', 'text'); applyLogo(); history('Logo changed', `letters ${v}`); note('logo.preset', { name: v }, 'text'); close(); })));
      Site.wireSearch(sb, { items: () => $$('.apx-logoopt', grid), text: (x) => x.dataset.search });
    } });
  }
  const logoName = () => (S.logoMode === 'image' ? t('Your picture') : S.logoMode === 'text' ? `${t('Letters')} ${S.logoText}` : t((LOGOS[S.logoPreset] || LOGOS.atom)[0]));
  Site.setting({ id: 'logoGlyph', cat: 'look', key: 'logoPreset', t: 'Logo', d: 'The badge in the top bar and footer: a built-in symbol, letters or your own picture.', explain: 'Choose one of the built-in symbols or up to three letters. Picture reads a PNG, JPEG or WebP of up to 512 KB in your browser, checks it is a still picture of at most 4096 pixels a side, lets you fit, zoom and pick the focus point, then stores a 128 pixel PNG copy in this browser only. If anything fails your current logo stays.', keys: 'logo badge icon symbol letters picture image upload brand',
    fmt: () => logoName(),
    control: () => h('div.row.apx-setkeys', (() => { const x = h('span.apx-logochip.apx-logonow', { 'aria-hidden': 'true' }); x.innerHTML = logoMarkup(); return x; })(), keybtn('Choose…', 'palette', glyphDialog), keybtn('Picture…', 'image', () => pickFile('image/png,image/jpeg,image/webp', pictureDialog)),
      S.logoMode === 'image' ? keybtn('Remove picture', 'x', () => { LSdel(LOGOIMG); Site.set('logoMode', 'preset'); applyLogo(); history('Logo picture removed', ''); note('logo.reset', {}, 'image'); }) : null) });
  Site.setting({ id: 'logoColors', cat: 'look', key: 'logoBg', t: 'Logo colours', d: 'The colour of the symbol or letters, and of the badge behind it.', explain: 'Each key opens the colour picker, with the rainbow as one choice. Leave a colour at its default to follow the accent.', keys: 'logo colour color badge background glyph',
    fmt: (v) => v || t('Follows the accent'),
    control: () => h('div.row.apx-setkeys',
      h('span.small', t('Symbol')), colorKey(t('Logo symbol colour'), () => S.logoFg, { rainbow: true, fallback: '#1A1200', onInput: (v) => { S.logoFg = v; applyLogo(); }, onDone: (v) => { Site.set('logoFg', v, true); applyLogo(); history('Logo colour', `symbol ${v}`); }, onReset: () => { Site.set('logoFg', '', true); applyLogo(); } }),
      h('span.small', t('Badge')), colorKey(t('Logo badge colour'), () => S.logoBg, { rainbow: true, fallback: '#FFB300', onInput: (v) => { S.logoBg = v; applyLogo(); }, onDone: (v) => { Site.set('logoBg', v, true); applyLogo(); history('Logo colour', `badge ${v}`); }, onReset: () => { Site.set('logoBg', '', true); applyLogo(); } })) });
  Site.setting({ id: 'logoTitle', cat: 'look', key: 'logoTitle', t: 'Site title', d: 'The name and subtitle beside the logo and in the browser tab.', explain: 'Changes only what you see in this browser. Downloads, reports and the real project name stay Material aws-nuke. Leave a field empty to use the built-in text.', keys: 'title name rename subtitle brand tab',
    fmt: (v) => v || 'Material aws-nuke',
    control: () => h('div.apx-col',
      field(S.logoTitle, { label: t('Site title'), placeholder: 'Material aws-nuke', maxlength: 40, oninput: (e) => { S.logoTitle = e.target.value.trim(); applyLogo(); }, onchange: (e) => { Site.set('logoTitle', e.target.value.trim(), true); history('Title changed', e.target.value.trim() || 'built-in'); note('logo.title', { name: e.target.value.trim() || 'Material aws-nuke' }, 'text'); } }),
      field(S.logoSub, { label: t('Subtitle'), placeholder: 'Control room', maxlength: 40, oninput: (e) => { S.logoSub = e.target.value.trim(); applyLogo(); }, onchange: (e) => { Site.set('logoSub', e.target.value.trim(), true); history('Subtitle changed', e.target.value.trim() || 'built-in'); } })) });
  function resetLogo() {
    LSdel(LOGOIMG); for (const k of ['logoMode', 'logoPreset', 'logoText', 'logoBg', 'logoFg', 'logoTitle', 'logoSub']) S[k] = clone(D[k]);
    Site.set('logoMode', 'preset'); applyLogo(); history('Logo and title reset', ''); note('logo.reset', {}, 'image');
  }
  Site.setting({ id: 'logoReset', cat: 'look', t: 'Reset logo and title', d: 'Put the built-in atom, colours and name back.', explain: 'Removes your picture from this browser too. Other appearance edits are not touched.', keys: 'logo reset title default',
    control: () => keybtn('Reset', 'refresh', resetLogo) });

  // ---------- Accessibility sizing: text size, UI scale, spacing, contrast, links, focus, readable fonts, targets ----------
  const DYS = { readable: 'Verdana,Tahoma,"Segoe UI",system-ui,sans-serif', comic: '"Comic Sans MS","Comic Neue","Chalkboard SE",Verdana,sans-serif', device: '"OpenDyslexic","Atkinson Hyperlegible","Lexend",Verdana,sans-serif' };
  const FONTOPTS = [['off', 'Site fonts'], ['readable', 'Wide and plain'], ['comic', 'Rounded hand'], ['device', 'Dyslexia font on this device']];
  let tsList = null;
  const splitSel = (s) => { const out = []; let d = 0, cur = ''; for (const ch of s) { if (ch === '(') d++; if (ch === ')') d--; if (ch === ',' && !d) { out.push(cur); cur = ''; } else cur += ch; } out.push(cur); return out; };
  const tsSel = (x) => { x = x.trim(); if (/^(html|:root)(?![\w-])/.test(x)) return x.replace(/^(html|:root)/, 'html.apx-ts'); if (/^\.(light|still|compact|low-stim|lowstim)(?![\w-])/.test(x)) return `html.apx-ts${x}`; return `html.apx-ts ${x}`; };
  function textScaleCss() {
    if (!tsList) {
      tsList = [];
      const walk = (rules, media) => {
        for (const r of rules) {
          if (r.cssRules && r.conditionText !== undefined && !r.selectorText) { walk(r.cssRules, r.media ? r.media.mediaText : r.conditionText); continue; }
          if (!r.selectorText || !r.style) continue;
          const m = /(?:^|;)\s*font(?:-size)?\s*:\s*[^;]*?(\d+(?:\.\d+)?)px/.exec(r.style.cssText);
          if (m) tsList.push([media, splitSel(r.selectorText).map(tsSel).join(','), Number(m[1])]);
        }
      };
      for (const sh of document.styleSheets) { if (sh.ownerNode && /^apx-/.test(sh.ownerNode.id || '')) continue; try { walk(sh.cssRules, ''); } catch { /* another origin */ } }
    }
    const css = tsList.map(([media, sel, px]) => { const rule = `${sel}{font-size:calc(${px}px * var(--ts))}`; return media ? `@media ${media}{${rule}}` : rule; }).join('\n');
    const st = document.getElementById('apx-ts') || document.head.insertBefore(h('style', { id: 'apx-ts' }), document.getElementById('apx-looks') || null);
    st.textContent = `html.apx-ts body{font-size:calc(16px * var(--ts))}\n${css}`;
    for (const el of $$('[style*="font-size"]')) {
      if (el.closest('.apx')) continue;
      if (!el.dataset.apxFs) el.dataset.apxFs = el.style.fontSize;
      el.style.fontSize = S.a11yText !== 100 ? `calc(${el.dataset.apxFs} * var(--ts))` : el.dataset.apxFs;
    }
  }
  function applyA11y() {
    const st = root.style;
    st.setProperty('--ts', String(S.a11yText / 100)); root.classList.toggle('apx-ts', S.a11yText !== 100);
    if (S.a11yText !== 100 || $('#apx-ts')) textScaleCss();
    st.setProperty('--ui-zoom', String(S.a11yScale / 100)); root.classList.toggle('apx-zoom', S.a11yScale !== 100);
    root.dataset.lines = S.a11yLines; root.dataset.focus = S.a11yFocus;
    root.classList.toggle('apx-hc', !!S.a11yContrast); root.classList.toggle('apx-ul', !!S.a11yLinks); root.classList.toggle('apx-targets', !!S.a11yTargets);
    root.classList.toggle('apx-dys', S.a11yFont !== 'off');
    applySiteLook(); a11yEntry();
  }
  const A11Y = [
    { id: 'a11yText', t: 'Text size', d: 'Make every piece of text bigger or smaller.', explain: 'Scales text only, from 80 to 200 percent, on every page and in every panel. Layout and pictures keep their size, so lines wrap instead of running off the screen.', keys: 'text size font bigger larger zoom', kind: 'fader', min: 80, max: 200, step: 5, fmt: (v) => `${v}%` },
    { id: 'a11yScale', t: 'Interface scale', d: 'Make keys, panels and spacing bigger or smaller together.', explain: 'Zooms the top bar, the page and the footer as a whole, from 75 to 200 percent. Dialogs and floating panels keep their place on screen.', keys: 'scale zoom ui interface size', kind: 'fader', min: 75, max: 200, step: 5, fmt: (v) => `${v}%` },
    { id: 'a11yLines', t: 'Line spacing', d: 'Space between lines, letters and words.', explain: 'Relaxed adds space between lines. Loose also adds space between letters and words, which many people with dyslexia find easier.', keys: 'line height spacing letter word dyslexia', kind: 'seg', opts: [['normal', 'Normal'], ['relaxed', 'Relaxed'], ['loose', 'Loose']] },
    { id: 'a11yContrast', t: 'High contrast', d: 'Stronger text, borders and panels.', explain: 'Makes secondary text full strength, panels solid, borders thicker and removes glows behind text. Warning colours keep their meaning.', keys: 'contrast high strong borders', kind: 'lever' },
    { id: 'a11yLinks', t: 'Underline links', d: 'Show every link in text with an underline.', explain: 'Links are then recognised by shape as well as colour.', keys: 'links underline', kind: 'lever' },
    { id: 'a11yFocus', t: 'Focus ring', d: 'How strongly the keyboard focus is marked.', explain: 'Strong draws a thicker ring with a dark edge so it shows on any colour. Maximum adds a glow and a solid outline that is hard to miss.', keys: 'focus ring outline keyboard visible', kind: 'seg', opts: [['normal', 'Normal'], ['strong', 'Strong'], ['max', 'Maximum']] },
    { id: 'a11yFont', t: 'Reading font', d: 'A plainer font that some people find easier to read.', explain: 'Wide and plain uses Verdana or Tahoma. Rounded hand uses Comic Sans, which many dyslexic readers prefer. Dyslexia font on this device uses OpenDyslexic, Atkinson Hyperlegible or Lexend if one is installed, and Verdana if none is. Nothing is downloaded.', keys: 'dyslexia font readable typeface comic opendyslexic atkinson', kind: 'seg', opts: FONTOPTS },
    { id: 'a11yTargets', t: 'Larger targets', d: 'Make every key, chip and link at least 44 pixels tall.', explain: 'Easier to press on touch screens and with a shaky hand. Some rows get a little taller.', keys: 'targets touch bigger buttons tap', kind: 'lever' },
  ];
  const a11yFmt = (x, v) => (x.kind === 'lever' ? (v ? t('On') : t('Off')) : x.kind === 'seg' ? t((x.opts.find((o) => o[0] === v) || x.opts[0])[1]) : x.fmt(v));
  function a11yControl(x, compact) {
    const done = (v) => { Site.set(x.id, v, true); applyA11y(); history('Accessibility', `${x.t}: ${a11yFmt(x, v)}`); note('a11y.set', { name: t(x.t), value: a11yFmt(x, v) }, 'access'); Site.emit('apx-a11y'); };
    if (x.kind === 'fader') return fader(x.min, x.max, x.step, S[x.id], { label: t(x.t), fmt: x.fmt, width: compact ? '110px' : null, input: (v) => { S[x.id] = v; applyA11y(); }, change: done });
    if (x.kind === 'seg') return seg(x.opts, S[x.id], done, t(x.t));
    return lev(t(x.t), !!S[x.id], done);
  }
  for (const x of A11Y) Site.setting({ id: x.id, cat: 'access', key: x.id, t: x.t, d: x.d, explain: x.explain, keys: x.keys, fmt: (v) => a11yFmt(x, v), control: () => a11yControl(x) });
  Site.setting({ id: 'a11yButton', cat: 'access', key: 'a11yButton', t: 'Show accessibility button', d: 'The accessibility key in the top bar and over open dialogs.', explain: 'The button opens accessibility tools from every page, even while a dialog or settings are open. Hiding it keeps all your choices; this switch, Search everything and the command list always bring it back.', keys: 'accessibility button show hide restore tools',
    fmt: (v) => (v ? t('Shown') : t('Hidden')), control: () => lev(t('Show accessibility button'), !!S.a11yButton, (v) => { Site.set('a11yButton', v, true); a11yEntry(); history('Accessibility button', v ? 'shown' : 'hidden'); note(v ? 'a11y.shown' : 'a11y.hidden', {}, 'access'); }) });
  function resetA11y() {
    for (const k of ['a11yText', 'a11yScale', 'a11yLines', 'a11yContrast', 'a11yLinks', 'a11yFocus', 'a11yFont', 'a11yTargets', 'a11yButton', 'a11yRate', 'a11yVoice']) S[k] = clone(D[k]);
    Site.set('a11yText', 100); applyA11y(); history('Accessibility reset', ''); note('a11y.reset', {}, 'access');
  }
  Site.setting({ id: 'a11yReset', cat: 'access', t: 'Reset accessibility settings', d: 'Text size, scale, spacing, contrast, links, focus, font, targets, read aloud and the button.', explain: 'Puts every accessibility choice back to its default and shows the accessibility button again. Nothing else changes.', keys: 'reset accessibility defaults', control: () => keybtn('Reset', 'refresh', resetA11y) });

  // The accessibility key: in the top bar, and as a proxy over any open layer so it is always reachable.
  let a11yKey = null; let a11yProxy = null;
  function a11yEntry() {
    if (!a11yKey) {
      a11yKey = h('button.iconkey.apx-a11ykey', { type: 'button', 'aria-label': t('Accessibility tools'), title: t('Accessibility tools'), onclick: (e) => openA11y(e.currentTarget) }, ic('access', 20));
      const tools = $('.top .tools'); if (tools) tools.prepend(a11yKey);
      a11yProxy = h('button.iconkey.apx-a11yproxy.apx', { type: 'button', 'aria-label': t('Accessibility tools'), title: t('Accessibility tools'), onclick: (e) => openA11y(e.currentTarget) }, ic('access', 20));
      document.body.append(a11yProxy);
    }
    a11yKey.hidden = !S.a11yButton; a11yProxy.hidden = !S.a11yButton;
  }

  // Read aloud: the person starts it, it reads the page text, never form fields or anything hidden.
  const speech = { on: false, paused: false, voices: [] };
  const canSpeak = 'speechSynthesis' in window && 'SpeechSynthesisUtterance' in window;
  if (canSpeak) { const lv = () => { speech.voices = speechSynthesis.getVoices(); Site.emit('apx-voices'); }; lv(); speechSynthesis.addEventListener && speechSynthesis.addEventListener('voiceschanged', lv); }
  function readable(rootEl) {
    const out = [];
    const walker = document.createTreeWalker(rootEl, NodeFilter.SHOW_TEXT, { acceptNode: (n) => {
      const p = n.parentElement; if (!p || !n.nodeValue.trim()) return NodeFilter.FILTER_REJECT;
      if (p.closest('input,textarea,select,script,style,[hidden],[aria-hidden="true"],.sr-skip,[data-secret],[type="password"],[data-uh-locked],[data-uh-setlocked],[data-uhcode],.apx,.ctxmenu,.toasts,.fx')) return NodeFilter.FILTER_REJECT;
      const cs = getComputedStyle(p); if (cs.display === 'none' || cs.visibility === 'hidden') return NodeFilter.FILTER_REJECT;
      return NodeFilter.FILTER_ACCEPT; } });
    while (walker.nextNode()) out.push(walker.currentNode.nodeValue.replace(/\s+/g, ' ').trim());
    return out.join(' ').replace(/\s+/g, ' ').slice(0, 30000);
  }
  function speak(what) {
    if (!canSpeak) { note('a11y.noread', {}, 'warning'); return; }
    speechSynthesis.cancel();
    const sel = String(getSelection() || '').trim();
    const text = what === 'selection' && sel ? sel : readable($('main') || document.body);
    const chunks = text.match(/[^.!?。！？]{1,220}[.!?。！？]?/g) || [];
    const voice = speech.voices.find((v) => v.voiceURI === S.a11yVoice);
    chunks.forEach((c, i) => { const u = new SpeechSynthesisUtterance(c); if (voice) u.voice = voice; else u.lang = Site.lang() === 'yue' ? 'zh-HK' : 'en'; u.rate = S.a11yRate; if (i === chunks.length - 1) u.onend = () => { speech.on = false; speech.paused = false; Site.emit('apx-speech'); }; speechSynthesis.speak(u); });
    speech.on = !!chunks.length; speech.paused = false; Site.emit('apx-speech');
  }
  function speechCtl(act) {
    if (!canSpeak) return;
    if (act === 'pause') { if (speech.paused) speechSynthesis.resume(); else speechSynthesis.pause(); speech.paused = !speech.paused; }
    if (act === 'stop') { speechSynthesis.cancel(); speech.on = false; speech.paused = false; }
    Site.emit('apx-speech');
  }
  function readAloudBox() {
    const box = h('div.apx-col.apx-read');
    const draw = () => {
      if (!canSpeak) { box.replaceChildren(h('p.small.muted', t('Read aloud needs the speech feature of the browser, and this browser does not have it. Chrome, Edge, Safari and Firefox on most computers and phones do.'))); return; }
      const voices = speech.voices.filter((v) => /^(en|zh-HK|yue)/i.test(v.lang));
      box.replaceChildren(
        h('div.row', keybtn(speech.on ? 'Read again' : 'Read this page', 'speaker', () => speak('page')), keybtn('Read selection', 'text', () => speak('selection')),
          h('button.iconkey.small', { type: 'button', 'aria-label': speech.paused ? t('Resume reading') : t('Pause reading'), title: speech.paused ? t('Resume reading') : t('Pause reading'), disabled: !speech.on || null, onclick: () => speechCtl('pause') }, ic(speech.paused ? 'play' : 'pause', 18)),
          h('button.iconkey.small', { type: 'button', 'aria-label': t('Stop reading'), title: t('Stop reading'), disabled: !speech.on || null, onclick: () => speechCtl('stop') }, ic('stop', 18)),
          speech.on ? lampTag(speech.paused ? t('Paused') : t('Reading'), speech.paused ? 'warn' : 'cyan') : null),
        h('div.apx-grid2', h('span.small', t('Speed')), fader(0.5, 2, 0.1, S.a11yRate, { label: t('Reading speed'), fmt: (v) => `${Number(v).toFixed(1)}×`, change: (v) => { Site.set('a11yRate', v, true); } }),
          h('span.small', t('Voice')), voices.length ? voicePick(voices) : h('span.small.muted', t('The browser lists no English or Cantonese voices yet. The default voice is used.'))),
        h('p.small.muted', t('Reads the visible text of the page. Text fields, hidden parts, codes marked secret and anything locked are never read.')));
    };
    Site.on('apx-speech', () => { if (box.isConnected) draw(); }); Site.on('apx-voices', () => { if (box.isConnected) draw(); });
    draw(); return box;
  }
  function voicePick(voices) {
    const cur = voices.find((v) => v.voiceURI === S.a11yVoice);
    return h('button.btn.tonal.small', { type: 'button', onclick: (e) => listPick(e.currentTarget, 'Voice', [['', t('Default voice')], ...voices.map((v) => [v.voiceURI, `${v.name} (${v.lang})`])], S.a11yVoice, (v) => { Site.set('a11yVoice', v, true); e.target.closest('button').lastChild.textContent = v ? voices.find((x) => x.voiceURI === v).name : t('Default voice'); }) }, ic('chevron', 14), cur ? cur.name : t('Default voice'));
  }
  // A dropdown list with its own search and regex builder.
  function listPick(anchor, title, items, current, pick) {
    if (PANELS.list) PANELS.list.close(true);
    floatPanel({ id: 'list', title, emoji: '📋', anchor, w: 320, h: 420, build: (body, api) => {
      const sb = Site.searchBar(`${t('Find')} ${t(title).toLowerCase()}`, t(title));
      const list = h('div.apx-list', { role: 'listbox', 'aria-label': t(title) }, ...items.map(([v, l]) => h('button.apx-li.apx-opt', { type: 'button', role: 'option', 'aria-selected': String(v === current), 'data-search': l, onclick: () => { pick(v); api.close(); } }, l)));
      body.append(sb, list); Site.wireSearch(sb, { items: () => $$('.apx-opt', list), text: (x) => x.dataset.search });
    } });
  }
  function keyboardHelp() {
    const rows = [['Ctrl Shift F', 'Search everything'], ['Ctrl ,', 'Site settings'], ['/', 'Search this page'], ['Alt Shift E', 'Edit appearance of the focused element'], ['Alt Shift S', 'Quick settings'], ['Alt Shift A', 'Accessibility tools'], ['Alt Shift K', 'This keyboard help'], ['Shift F10 or the menu key', 'Right-click menu for the focused element'], ['Tab and Shift Tab', 'Move between controls'], ['Arrow keys', 'Change a segmented choice, a fader, a colour field or menu row'], ['Space', 'Flip a lever'], ['Escape', 'Close the top panel, menu or dialog'], ['Ctrl Z, Ctrl Y', 'Undo and redo inside Edit appearance']];
    for (const c of Site.REG.commands) if (c.shortcut && !rows.some(([k]) => k === c.shortcut.join(' '))) rows.push([c.shortcut.join(' '), c.t]);
    listDialog({ title: 'Keyboard help', emoji: '⌨️', empty: '', items: () => rows, row: ([k, d]) => h('div.apx-li', { 'data-search': `${k} ${d}` }, h('span.kbds', ...k.split(' ').map((x) => h('span.kbd', x))), h('span', t(d))) });
    note('keys.help', {}, 'keyboard');
  }
  function openA11y(anchor, quiet) {
    if (PANELS.a11y) { if (!quiet) PANELS.a11y.close(); return; }
    floatPanel({ id: 'a11y', title: 'Accessibility tools', emoji: '♿', anchor, w: 380, h: 620, pinnable: true, focus: !quiet, build: (body) => {
      const draw = () => {
        body.replaceChildren(
          ...A11Y.map((x) => h('div.apx-row', h('span.apx-rl', t(x.t), infoKey(x.explain)), a11yControl(x, true))),
          h('div.apx-row', h('span.apx-rl', t('Reduce motion'), infoKey('Stops animations on every page. The site also stops them whenever your system asks for reduced motion.')), lev(t('Reduce motion'), S.motion === false, (v) => { Site.set('motion', !v); note(v ? 'motion.off' : 'motion.on'); })),
          h('div.eyebrow', t('Read aloud')), readAloudBox(),
          h('div.row', keybtn('Keyboard help', 'keyboard', keyboardHelp), keybtn('Reset', 'refresh', () => { resetA11y(); draw(); })),
          h('div.apx-sep'),
          h('div.row', keybtn('Hide accessibility button…', 'eyeoff', confirmHideA11y, { cls: 'apx-quiet' })));
      };
      draw(); Site.on('apx-a11y', () => { if (body.isConnected) draw(); });
    } });
  }
  function confirmHideA11y() {
    modal({ title: 'Hide the accessibility button?', emoji: '♿', build: (b, close) => {
      b.append(h('p', t('The button leaves the top bar and the dialogs. Your accessibility choices stay as they are.')),
        h('p.small.muted', t('To bring it back: Site settings, Accessibility, Show accessibility button. Search everything finds it too.')),
        h('div.row', h('span.grow'), h('button.btn.tonal.small', { type: 'button', 'data-autofocus': '', onclick: () => close() }, 'Cancel'),
          h('button.btn.small', { type: 'button', onclick: () => { close(); Site.set('a11yButton', false, true); a11yEntry(); if (PANELS.a11y) PANELS.a11y.close(true); history('Accessibility button', 'hidden'); note('a11y.hidden', {}, 'access'); } }, 'Hide the button')));
    } });
  }
  const infoKey = (text) => {
    const more = h('span.apx-explain.small', { hidden: true }, t(text));
    const k = h('button.infokey', { type: 'button', 'aria-label': t('What this does'), 'aria-expanded': 'false', onclick: () => { more.hidden = !more.hidden; k.setAttribute('aria-expanded', String(!more.hidden)); } }, ic('info', 14));
    return h('span.apx-info', k, more);
  };

  // ---------- Quick settings: a pinnable floating panel built from the real setting controls ----------
  const QUICK = ['theme', 'accent', 'accentCustom', 'motion', 'density', 'sound', 'lang', 'a11yText', 'a11yContrast', 'overlayStyle', 'shine', 'motionSpeed'];
  function openQuick(anchor, quiet) {
    if (PANELS.quick) { if (!quiet) PANELS.quick.close(); return; }
    floatPanel({ id: 'quick', title: 'Quick settings', emoji: '🎚️', anchor, w: 400, h: 600, pinnable: true, focus: !quiet, build: (body) => {
      const sb = Site.searchBar('Filter quick settings', 'Filter quick settings');
      const list = h('div.apx-col.apx-quick');
      const draw = () => {
        list.replaceChildren(...QUICK.map((id) => Site.REG.settings.find((x) => x.id === id)).filter(Boolean).map((x) => h('div.apx-row.apx-qrow', { 'data-search': `${x.t} ${x.d || ''} ${x.keys || ''}` }, h('span.apx-rl', t(x.t), infoKey(x.explain || x.d || '')), x.control ? x.control() : null)));
        if (sb._search) sb._search.refresh();
      };
      body.append(sb, list, h('div.row', keybtn('All settings', 'gear', () => Site.settings()), keybtn('Accessibility tools', 'access', (e) => openA11y(e.currentTarget))));
      draw(); Site.wireSearch(sb, { items: () => $$('.apx-qrow', list), text: (x) => x.dataset.search });
      Site.on('changed', () => { if (list.isConnected && !list.contains(document.activeElement)) draw(); });
    } });
  }
  Site.setting({ id: 'quickSettings', cat: 'look', t: 'Quick settings panel', d: 'A small floating panel with the settings you change most.', explain: 'Opens beside the page instead of over it. Drag it by its header, resize it from any edge, and press the pin key to keep it open on every page. Alt Shift S opens it from anywhere.', keys: 'quick settings panel floating pin',
    control: () => keybtn('Open', 'sliders', (e) => openQuick(e.currentTarget)) });

  // ---------- Motion, piece by piece ----------
  const MKINDS = [
    ['mBg', 'Background', 'The drifting orbs, radar sweep and scan lines behind the page.'],
    ['mLamps', 'Lamps and glows', 'Breathing lamps, the pulsing logo and annunciator lights. Red warning lamps stay red when this is off.'],
    ['mEntrance', 'Panels sliding in', 'Sections, toasts and menus rising into place.'],
    ['mNeedles', 'Gauge needles', 'Needles sweeping and settling on the gauges.'],
    ['mTicker', 'Scrolling ticker', 'The line of messages that scrolls across the page.'],
    ['mStripes', 'Hazard stripes and shine', 'Moving warning stripes and the shine across the main button.'],
    ['mGlitch', 'Glitch effect', 'The flicker on the big page heading.'],
    ['mChart', 'Chart easing', 'The live chart line gliding to each new value. When off it jumps straight there.'],
  ];
  function applyMotion() {
    for (const [k] of MKINDS) root.classList.toggle(`no-${k}`, S[k] === false);
    root.classList.toggle('no-shine', !S.shine);
    root.style.setProperty('--apx-speed', String(S.motionSpeed / 100));
    speedAll();
  }
  // Speed: every running CSS animation plays at the chosen rate. New ones pick it up as they start.
  function speedAll(target) {
    if (!document.getAnimations) return;
    const rate = S.motionSpeed / 100;
    for (const a of (target ? target.getAnimations({ subtree: false }) : document.getAnimations())) { try { if (a.playbackRate !== rate) a.playbackRate = rate; } catch { /* finished */ } }
  }
  document.addEventListener('animationstart', (e) => { if (S.motionSpeed !== 100) speedAll(e.target); }, true);
  for (const [k, name, d] of MKINDS) Site.setting({ id: k, cat: 'motion', key: k, t: `${name} animations`, d, explain: `${d} ${t('Turning every animation off with Animations, or your system asking for reduced motion, stops this too, whatever this switch says.')}`, keys: `motion animation ${name}`,
    fmt: (v) => (v === false ? t('Off') : t('On')), control: () => lev(t(`${name} animations`), S[k] !== false, (v) => { Site.set(k, v, true); applyMotion(); history('Motion', `${name}: ${v ? 'on' : 'off'}`); note('motion.kind', { name: t(name), state: v ? t('on') : t('off') }, 'bolt'); }) });
  Site.setting({ id: 'motionSpeed', cat: 'motion', key: 'motionSpeed', t: 'Animation speed', d: 'Play every animation slower or faster.', explain: 'From a quarter of the speed (25 percent) to four times (400 percent). Slower is calmer; it never changes what the numbers say.', keys: 'speed animation slow fast',
    fmt: (v) => `${v}%`, control: () => fader(25, 400, 25, S.motionSpeed, { label: t('Animation speed'), fmt: (v) => `${v}%`, input: (v) => { S.motionSpeed = v; applyMotion(); }, change: (v) => { Site.set('motionSpeed', v, true); history('Motion', `speed ${v}%`); note('look.site', { name: t('Animation speed'), value: `${v}%` }, 'bolt'); } }) });

  // ---------- Important button shine ----------
  function importantButtons() {
    const pick = [];
    const add = (el) => { if (el && !el.disabled && !el.classList.contains('tonal') && !el.classList.contains('danger') && !pick.includes(el)) pick.push(el); };
    $$('[data-important]').forEach(add);
    if (page === 'home') add($('main .hero .btn.huge:not(.tonal)') || $('main .hero .btn:not(.tonal)'));
    if (page === 'demo') add($('[data-scan]'));
    if (page === 'docs') add($('main .btn.huge:not(.tonal)'));
    if (page === 'notfound') add($('#nf .btn:not(.tonal)'));
    if (page === 'download') {
      const ua = navigator.userAgent; const os = /Windows/i.test(ua) ? 'windows' : /Mac/i.test(ua) && !/iPhone|iPad/i.test(ua) ? 'mac' : /Linux/i.test(ua) && !/Android/i.test(ua) ? 'linux' : '';
      if (os) add($(`[data-plat="${os}"] .btn`));
    }
    return pick;
  }
  function markShine() { for (const b of importantButtons()) b.classList.add('apx-shine'); }
  Site.setting({ id: 'shine', cat: 'motion', key: 'shine', t: 'Shine on the main button', d: 'The main button of each page glows and a light sweeps across it.', explain: 'Marks the one button each page wants you to press most, such as Download the app or Scan. The glow breathes and a band of light crosses the button every few seconds. It stops when animations are off or your system asks for reduced motion; the button still stands out by colour.', keys: 'shine glow important button highlight sheen',
    fmt: (v) => (v ? t('On') : t('Off')), control: () => lev(t('Shine on the main button'), !!S.shine, (v) => { Site.set('shine', v, true); applyMotion(); history('Shine', v ? 'on' : 'off'); note(v ? 'shine.on' : 'shine.off', {}, 'bolt'); }) });

  // ---------- Foldable filters: every search bar, chip row and filter lever, folded per page ----------
  function filterGroups() {
    const parts = [...$$('main .searchwrap'), ...$$('main [data-chipfilter], main [data-services]'), ...$$('main [data-readyonly], main [data-cconly]').map((i) => i.closest('.lever, label') || i)]
      .filter((x) => !x.closest('.apx, .apx-foldbody'));
    const groups = new Map();
    for (const el of parts) { const g = el.closest('.card, section') || el.parentElement; if (!groups.has(g)) groups.set(g, []); groups.get(g).push(el); }
    return [...groups.entries()];
  }
  function activeFilters(els) {
    const out = [];
    for (const el of els) {
      const inp = $('.searchx input', el); if (inp && inp.value) out.push(`${t('search')} “${inp.value.slice(0, 24)}”`);
      const chip = $('.chip.on', el); if (chip && chip.dataset.cat !== 'all' && chip.dataset.svc !== '' && (el.matches('[data-chipfilter],[data-services]'))) out.push(`${t('only')} ${chip.textContent.trim()}`);
      const lev = el.matches('input') ? el : $('input[type=checkbox]', el); if (lev && lev.checked && (lev.matches('[data-readyonly],[data-cconly]'))) out.push(lev.closest('label, .lever') ? lev.closest('label, .lever').textContent.trim() : t('a filter switch'));
    }
    return out;
  }
  function clearFilters(els) {
    for (const el of els) {
      const wrap = el.matches('.searchwrap') ? el : null; if (wrap && wrap._search && wrap._search.input.value) wrap._search.set('');
      if (el.matches('[data-chipfilter],[data-services]')) { const all = $('[data-cat="all"], [data-svc=""]', el); if (all && !all.classList.contains('on')) all.click(); }
      const lev = el.matches('input') ? el : $('input[type=checkbox]', el); if (lev && lev.checked && lev.matches('[data-readyonly],[data-cconly]')) lev.click();
    }
  }
  function setupFolds() {
    filterGroups().forEach(([g, els], i) => {
      if (g.querySelector(':scope > .apx-foldbar') || els[0].previousElementSibling?.classList.contains('apx-foldbar')) return;
      const id = `g${i}`; const folds = S.folds[page] || {};
      const key = h('button.apx-foldkey', { type: 'button', 'aria-expanded': 'true' }, ic('chevron', 16), h('span', t('Filters')));
      const sum = h('span.apx-foldsum.small', { 'aria-live': 'polite' });
      const clear = keybtn('Clear filters', 'x', () => { clearFilters(els); note('fold.cleared', {}, 'check'); upd(); });
      const bar = h('div.apx-foldbar', key, sum, h('span.grow'), clear);
      els[0].before(bar);
      const ids = []; els.forEach((el, j) => { if (!el.id) el.id = `apx-f-${i}-${j}`; ids.push(el.id); });
      key.setAttribute('aria-controls', ids.join(' '));
      const set = (folded, say) => {
        els.forEach((el) => el.classList.toggle('apx-folded', folded)); key.setAttribute('aria-expanded', String(!folded)); bar.classList.toggle('folded', folded);
        S.folds[page] = { ...(S.folds[page] || {}), [id]: folded }; if (!folded) delete S.folds[page][id]; Site.set('folds', S.folds, true); upd();
        if (say) { const a = activeFilters(els); note(folded ? 'fold.closed' : 'fold.open', { active: a.length ? `${t('Still filtering')}: ${a.join(', ')}.` : t('No filter is active.') }, 'list'); }
      };
      function upd() {
        const a = activeFilters(els); const folded = bar.classList.contains('folded');
        sum.textContent = a.length ? `${a.length} ${t('active')}: ${a.join(', ')}` : folded ? t('None active, showing everything') : '';
        bar.classList.toggle('active', a.length > 0); clear.hidden = !a.length;
      }
      key.addEventListener('click', () => set(!bar.classList.contains('folded'), true));
      g.addEventListener('input', () => setTimeout(upd, 0)); g.addEventListener('change', () => setTimeout(upd, 0)); g.addEventListener('click', () => setTimeout(upd, 0));
      set(!!folds[id], false);
    });
  }
  Site.setting({ id: 'folds', cat: 'motion', key: 'folds', t: 'Folded filters', d: 'Search bars and filter rows you folded away, remembered per page.', explain: 'Every search bar, filter chip row and filter switch has a Filters key that folds it away. While folded, the bar still says which filters are active and offers Clear filters, so nothing is hidden without saying so. Reset unfolds them on every page.', keys: 'fold collapse filters search hide',
    fmt: (v) => `${Object.values(v || {}).reduce((n, x) => n + Object.keys(x).length, 0)} ${t('folded')}`,
    control: () => keybtn('Unfold everywhere', 'refresh', () => { S.folds = {}; Site.set('folds', {}, true); $$('.apx-foldbar.folded .apx-foldkey').forEach((k) => k.click()); history('Filters unfolded', 'every page'); note('fold.open', {}, 'list'); }) });

  // ---------- Right-click menu items, commands and their working shortcuts ----------
  function hideElement(el) {
    const sel = oneSel(el); const key = lookKey('one', sel); pushUndo(true);
    const e = S.looks[key] || (S.looks[key] = { sel, scope: 'one', page, label: friendly(el), rules: {} });
    (e.rules['el|normal'] = e.rules['el|normal'] || {}).hidden = true; saveLooks();
    history('Element hidden', e.label); note('apx.hidden', { name: e.label }, 'eye');
  }
  const entryFor = (el) => Object.entries(S.looks).filter(([, e]) => (e.scope === 'likeall' || e.page === page) && selOk(e.sel) && el.matches(e.sel));
  const focusTarget = () => { const a = document.activeElement; return a && a !== document.body && a !== root ? a : $('main') || document.body; };
  Site.menu((el) => {
    const out = [{ group: 'look', t: 'Edit appearance…', icon: 'eye', shortcut: ['Alt', 'Shift', 'E'], keys: 'appearance style colour color border font edit customize', run: (x) => openEditor(x, { returnTo: x }) }];
    const mine = el.closest('.apx') ? [] : entryFor(el);
    if (mine.length) out.push({ group: 'look', t: 'Reset appearance of this element', icon: 'x', keys: 'reset style', run: () => mine.forEach(([k]) => resetEntry(k)) });
    if (!el.closest('.apx, .top, .drawer, .palette') && el !== document.body && el.tagName !== 'MAIN') out.push({ group: 'look', t: 'Hide this element…', icon: 'eye', keys: 'hide remove element', run: (x) => confirmHide(x) });
    const bar = el.closest('.card, section') && $('.apx-foldbar', el.closest('.card, section'));
    if (bar) out.push({ group: 'look', t: bar.classList.contains('folded') ? 'Unfold filters' : 'Fold filters', icon: 'list', keys: 'collapse filters fold', run: () => $('.apx-foldkey', bar).click() });
    out.push(
      { group: 'look', t: 'Text size', icon: 'page', keys: 'text size bigger accessibility', control: () => a11yControl(A11Y[0], true) },
      { group: 'look', t: 'Shine on the main button', icon: 'bolt', keys: 'shine glow', control: () => lev(t('Shine on the main button'), !!S.shine, (v) => { Site.set('shine', v, true); applyMotion(); note(v ? 'shine.on' : 'shine.off', {}, 'bolt'); }) },
      { group: 'look', t: 'Quick settings', icon: 'gear', shortcut: ['Alt', 'Shift', 'S'], run: () => openQuick(focusTarget()) },
      { group: 'look', t: 'Accessibility tools', icon: 'access', shortcut: ['Alt', 'Shift', 'A'], run: () => openA11y(a11yKey && !a11yKey.hidden ? a11yKey : focusTarget()) },
      { group: 'look', t: 'Keyboard help', icon: 'help', shortcut: ['Alt', 'Shift', 'K'], run: keyboardHelp });
    return out;
  });
  function confirmHide(el) {
    const name = friendly(el);
    modal({ title: 'Hide this element?', emoji: '🙈', build: (b, close) => {
      b.append(h('p', `${t('Hide')} ${name}. ${t('It stays hidden on every visit until you bring it back.')}`), h('p.small.muted', t('To bring it back: Site settings, Look, Edited elements, then Unhide. Undo in Edit appearance works too.')),
        h('div.row', h('span.grow'), h('button.btn.tonal.small', { type: 'button', 'data-autofocus': '', onclick: () => close() }, 'Cancel'), h('button.btn.small', { type: 'button', onclick: () => { close(); hideElement(el); } }, 'Hide it')));
    } });
  }
  const CMDS = [
    { id: 'apx-edit', t: 'Edit appearance of the focused element', icon: 'eye', shortcut: ['Alt', 'Shift', 'E'], code: 'KeyE', run: () => { const el = focusTarget(); openEditor(el, { returnTo: el }); }, keys: 'appearance style editor colour' },
    { id: 'apx-quick', t: 'Quick settings', icon: 'gear', shortcut: ['Alt', 'Shift', 'S'], code: 'KeyS', run: () => openQuick(focusTarget()), keys: 'quick settings panel' },
    { id: 'apx-a11y', t: 'Accessibility tools', icon: 'access', shortcut: ['Alt', 'Shift', 'A'], code: 'KeyA', run: () => openA11y(a11yKey && !a11yKey.hidden ? a11yKey : focusTarget()), keys: 'accessibility text size contrast read aloud' },
    { id: 'apx-keys', t: 'Keyboard help', icon: 'help', shortcut: ['Alt', 'Shift', 'K'], code: 'KeyK', run: keyboardHelp, keys: 'shortcuts keys keyboard' },
    { id: 'apx-a11yshow', t: 'Show accessibility button', icon: 'access', run: () => { Site.set('a11yButton', true, true); a11yEntry(); note('a11y.shown', {}, 'access'); }, keys: 'accessibility button restore unhide' },
    { id: 'apx-edited', t: 'Edited elements', icon: 'list', run: editedDialog, keys: 'appearance edits list unhide' },
    { id: 'apx-history', t: 'Appearance history', icon: 'history', run: historyDialog, keys: 'appearance history changes' },
    { id: 'apx-export', t: 'Export appearance', icon: 'copy', run: exportLook, keys: 'appearance save file' },
    { id: 'apx-import', t: 'Import appearance', icon: 'copy', run: importLook, keys: 'appearance load file' },
    { id: 'apx-read', t: 'Read this page aloud', icon: 'help', run: () => speak('page'), keys: 'read aloud speech voice' },
    { id: 'apx-readstop', t: 'Stop reading aloud', icon: 'x', run: () => speechCtl('stop'), keys: 'read aloud stop' },
    { id: 'apx-logo', t: 'Choose the logo', icon: 'eye', run: glyphDialog, keys: 'logo badge brand' },
    { id: 'apx-unfold', t: 'Unfold every filter on this page', icon: 'list', run: () => $$('.apx-foldbar.folded .apx-foldkey').forEach((k) => k.click()), keys: 'filters unfold show' },
    { id: 'apx-design', t: 'Design check of this page', icon: 'target', run: () => designCheck(), keys: 'material design components check' },
    { id: 'apx-updates', t: 'Check for site updates', icon: 'history', run: () => { checkUpdates(true); openUpdates(); }, keys: 'update new version build' },
  ];
  for (const c of CMDS) Site.command({ id: c.id, g: 'Commands', t: c.t, icon: c.icon, shortcut: c.shortcut, run: c.run, keys: c.keys });
  // Alt Shift shortcuts are read by physical key, so they work on every keyboard layout and on a Mac.
  addEventListener('keydown', (e) => {
    if (!e.altKey || !e.shiftKey || e.ctrlKey || e.metaKey) return;
    if (e.target.closest && e.target.closest('input:not([type=checkbox]):not([type=radio]):not([type=range]),textarea,[contenteditable]')) return; // Alt Shift types characters on some keyboards
    const c = CMDS.find((x) => x.code === e.code); if (!c) return;
    e.preventDefault(); e.stopImmediatePropagation(); c.run();
  }, true);

  // ---------- "Did you clean the mess yet?" A gentle reminder, never more than once per interval ----------
  const MESS = 'man-site-mess';
  const messState = () => Object.assign({ stay: 0, beat: 0, last: 0 }, LS(MESS, {}));
  function quietNow(d = new Date()) {
    const m = /^(\d{1,2})-(\d{1,2})$/.exec(S.messQuiet || ''); if (!m) return false;
    const a = Number(m[1]), b = Number(m[2]), hr = d.getHours(); if (a === b) return false;
    return a < b ? hr >= a && hr < b : hr >= a || hr < b;
  }
  function messBusy() {
    return document.hidden || root.classList.contains('layer-open') || root.classList.contains('menu-open') || !!document.fullscreenElement || document.body.classList.contains('red-alert')
      || !!$('.tourtip, .apx-scrim, .toasts .toast') || !!$('.apx-mess');
  }
  let messTimer = 0;
  function messTick() {
    if (!S.mess) return;
    const now = Date.now(); const st = messState();
    if (now - st.beat > 30 * 60000) st.stay = now; // away more than half an hour: a new stay starts
    if (!document.hidden) st.beat = now;
    LSset(MESS, st);
    const every = S.messHours * 3600000;
    if (now < Math.max(st.stay + every, st.last + every)) return;
    if (quietNow()) { st.last = now; LSset(MESS, st); history('Tidy-up reminder skipped', 'quiet hours'); return; }
    if (messBusy()) return; // waits, and comes once the warning or dialog has gone
    st.last = now; LSset(MESS, st); showMess();
  }
  function showMess() {
    const who = S.messName && !Site.school() ? S.messName.slice(0, 40) : '';
    const text = who ? Site.say('mess.remindname', { who }) : Site.say('mess.remind');
    const art = h('span.apx-messart', { 'aria-hidden': 'true' }, h('span.rice'), h('span.sweep'));
    let gone = false;
    const shownAt = Date.now();
    const leave = () => { if (gone) return; gone = true; const st = messState(); st.closed = Date.now(); LSset(MESS, st); card.classList.add('leaving'); setTimeout(() => card.remove(), still() ? 0 : 300); };
    const card = h('aside.apx-mess.apx', { 'data-shown': String(shownAt), role: 'status', 'aria-live': 'polite', 'aria-label': t('Tidy-up reminder') }, art,
      h('div.apx-col', h('p.apx-messtext', text),
        h('div.row', keybtn('Cleaned', 'check', () => { leave(); note('mess.cleaned', { n: S.messHours }, 'check'); }),
          keybtn(S.messHours > 3 ? `${t('Remind me in')} ${S.messHours} ${t('hours')}` : 'Remind me in 3 hours', 'history', () => { const st = messState(); st.last = Date.now(); LSset(MESS, st); leave(); note('mess.snooze', { n: Math.max(3, S.messHours) }, 'history'); }),
          keybtn('Turn off', 'x', () => { Site.set('mess', false, true); leave(); note('mess.off', {}, 'check'); }))),
      iconkey('Dismiss', 'x', leave));
    document.body.append(card); Site.beep(660, 60, 'sine', 0.02);
    Site.emit('message', { id: 'mess.remind', text, kind: 'broom', at: Date.now() });
    let left = 60; const tick = setInterval(() => { if (gone) { clearInterval(tick); return; } if (!card.matches(':hover') && !card.contains(document.activeElement)) left--; if (left <= 0) { clearInterval(tick); leave(); } }, 1000);
  }
  addEventListener('storage', (e) => { if (e.key === MESS) { const c = $('.apx-mess'); const st = messState(); if (c && (st.closed || 0) > Number(c.dataset.shown)) c.remove(); } }); // answered in another tab
  function startMess() { clearInterval(messTimer); if (S.mess) { messTick(); messTimer = setInterval(messTick, 30000); } }
  document.addEventListener('visibilitychange', () => { if (!document.hidden) messTick(); });
  const hrsFmt = (v) => `${v} ${t('hours')}`;
  Site.setting({ id: 'mess', cat: 'schedule', key: 'mess', t: 'Tidy-up reminder', d: '“Did you clean the mess yet?” at most once every few hours.', explain: 'Your brother\'s expectations are sky high. Even an atom growing wrong will start a war! A small card asks once, at the earliest 3 hours after you start using the site, and never more often than you choose here. It never covers the page, takes focus or opens a dialog, waits while a warning or dialog is showing, and leaves by itself. Nothing is sent anywhere.', keys: 'tidy clean mess reminder brother 執咗啲嘢未',
    fmt: (v) => (v ? t('On') : t('Off')), control: () => lev(t('Tidy-up reminder'), !!S.mess, (v) => { Site.set('mess', v, true); startMess(); note(v ? 'mess.on' : 'mess.off', { n: S.messHours }, 'check'); }) });
  Site.setting({ id: 'messHours', cat: 'schedule', key: 'messHours', t: 'Tidy-up reminder interval', d: 'Hours between reminders. 3 is the shortest.', explain: 'You can make the reminder rarer, up to once every 48 hours, but never more often than every 3 hours. Missed reminders never pile up: after a long break there is at most one.', keys: 'tidy reminder interval hours',
    fmt: hrsFmt, control: () => fader(3, 48, 1, S.messHours, { label: t('Tidy-up reminder interval'), fmt: hrsFmt, change: (v) => { Site.set('messHours', v, true); note('mess.on', { n: v }, 'check'); } }) });
  const QUIETS = [['', 'None'], ['22-7', '22:00 to 07:00'], ['21-8', '21:00 to 08:00'], ['23-9', '23:00 to 09:00'], ['0-24', 'Always quiet']];
  Site.setting({ id: 'messQuiet', cat: 'schedule', key: 'messQuiet', t: 'Quiet hours for reminders', d: 'No tidy-up reminder during these hours.', explain: 'A reminder that falls in quiet hours is skipped, not saved for later. Times use your device clock.', keys: 'quiet hours night do not disturb',
    fmt: (v) => t((QUIETS.find((q) => q[0] === v) || [0, v])[1]), control: () => seg(QUIETS.slice(0, 4), S.messQuiet, (v) => { Site.set('messQuiet', v, true); history('Quiet hours', v || 'none'); }, t('Quiet hours for reminders')) });
  Site.setting({ id: 'messName', cat: 'schedule', key: 'messName', t: 'Name in the reminder', d: 'Show a name in place of “Your brother”.', explain: 'Leave empty for the built-in wording. The name stays in this browser and is not shown while School mode is on.', keys: 'name brother reminder household',
    fmt: (v) => v || t('Your brother'), control: () => field(S.messName, { label: t('Name in the reminder'), placeholder: t('Your brother'), maxlength: 40, onchange: (e) => Site.set('messName', e.target.value.trim(), true) }) });
  Site.setting({ id: 'messReset', cat: 'schedule', t: 'Reset tidy-up reminder', d: 'Switch on, every 3 hours, quiet 22:00 to 07:00, no name.', explain: 'Puts the reminder settings back and starts counting again from now.', keys: 'reset tidy reminder',
    control: () => keybtn('Reset', 'refresh', () => { for (const k of ['mess', 'messHours', 'messQuiet', 'messName']) S[k] = clone(D[k]); LSdel(MESS); Site.set('mess', true); startMess(); note('mess.on', { n: 3 }, 'check'); }) });
  Site.command({ id: 'apx-messtest', g: 'Commands', t: 'Show the tidy-up reminder now', icon: 'check', run: () => { if (!$('.apx-mess')) { const st = messState(); st.last = Date.now(); LSset(MESS, st); showMess(); } }, keys: 'tidy clean mess reminder preview' });

  // ---------- Update coming soon: the published site, and a new build on its way ----------
  // Read only from the site itself and from the public GitHub Actions record. No sign-in, nothing personal sent.
  const REPO = 'Ding-Ding-Projects/material-aws-nuke'; const API = `https://api.github.com/repos/${REPO}`;
  const UPD = { phase: 'idle', run: null, jobs: [], notes: [], events: [], est: 0, why: '', checked: 0, contents: [], older: null };
  const UPDB = 'man-site-upd';
  function budget() { const b = LS(UPDB, { calls: [] }); const now = Date.now(); b.calls = (b.calls || []).filter((x) => now - x < 3600000); return b; }
  async function gh(path) {
    const b = budget(); if (b.calls.length >= 40) { const e = new Error('budget'); e.retry = b.calls[0] + 3600000; throw e; }
    b.calls.push(Date.now()); LSset(UPDB, b);
    const r = await fetch(`${API}${path}`, { headers: { Accept: 'application/vnd.github+json' }, cache: 'no-store', credentials: 'omit', referrerPolicy: 'no-referrer' });
    if (r.status === 403 || r.status === 429) { const e = new Error('limit'); e.retry = Number(r.headers.get('x-ratelimit-reset') || 0) * 1000; throw e; }
    if (!r.ok) throw new Error(`GitHub answered ${r.status}`);
    return r.json();
  }
  const assetSig = (doc) => [...doc.querySelectorAll('script[src],link[rel="stylesheet"]')].map((x) => (x.getAttribute('src') || x.getAttribute('href') || '').replace(/^.*\//, '')).filter((x) => /\?v=/.test(x)).sort().join(' ');
  function uEvent(text, tone = '') { UPD.events.push({ at: Date.now(), text, tone }); if (UPD.events.length > 400) UPD.events.shift(); Site.emit('apx-upd-ev'); }
  let updTimer = 0; let lastPhase = '';
  async function checkUpdates(manual) {
    if (!S.siteUpdates && !manual) return;
    UPD.checked = Date.now();
    if (!navigator.onLine) { setPhase('offline', t('This device is offline.')); return; }
    try {
      const html = await (await fetch(`index.html?apx=${Date.now()}`, { cache: 'no-store' })).text();
      const doc = new DOMParser().parseFromString(html, 'text/html');
      const mine = assetSig(document); const theirs = assetSig(doc);
      if ((doc.documentElement.dataset.v && doc.documentElement.dataset.v !== root.dataset.v) || (theirs && mine && theirs !== mine)) { setPhase('published'); return; }
    } catch { /* the site itself could not be read; carry on with the build record */ }
    try {
      const runs = (await gh('/actions/workflows/docs.yaml/runs?per_page=8')).workflow_runs || [];
      const live = runs.filter((r) => r.status !== 'completed');
      const done = runs.filter((r) => r.status === 'completed');
      const ok = done.filter((r) => r.conclusion === 'success');
      const durs = ok.slice(0, 5).map((r) => new Date(r.updated_at) - new Date(r.run_started_at || r.created_at)).filter((x) => x > 0);
      UPD.est = durs.length ? durs.reduce((a, b) => a + b, 0) / durs.length : 0;
      const newest = runs[0];
      if (live.length) {
        const run = live[0]; UPD.older = live.slice(1);
        const jobs = (await gh(`/actions/runs/${run.id}/jobs?per_page=30`)).jobs || [];
        if (!UPD.run || UPD.run.id !== run.id) { UPD.contents = []; UPD.notes = []; if (UPD.run && UPD.run.status !== 'completed') uEvent(`${t('Build')} ${UPD.run.run_number} ${t('was replaced by build')} ${run.run_number}`, 'warn'); UPD.jobs = []; }
        diffJobs(UPD.jobs, jobs); UPD.run = run; UPD.jobs = jobs;
        if (!UPD.contents.length) loadContents(run, ok[0]);
        const elapsed = Date.now() - new Date(run.run_started_at || run.created_at);
        const changed = Math.max(...jobs.flatMap((j) => [j.started_at, j.completed_at, ...(j.steps || []).flatMap((s) => [s.started_at, s.completed_at])]).filter(Boolean).map((x) => +new Date(x)), +new Date(run.updated_at));
        setPhase(Date.now() - changed > Math.max(20 * 60000, UPD.est * 2) && elapsed > 10 * 60000 ? 'stalled' : 'coming');
      } else if (newest && newest.conclusion && newest.conclusion !== 'success' && newest.conclusion !== 'skipped') {
        const replaced = newest.conclusion === 'cancelled' && runs.some((r) => r !== newest && new Date(r.created_at) > new Date(newest.created_at));
        if (!UPD.run || UPD.run.id !== newest.id) { UPD.notes = []; UPD.contents = []; }
        UPD.run = newest; UPD.jobs = (await gh(`/actions/runs/${newest.id}/jobs?per_page=30`)).jobs || [];
        if (newest.conclusion === 'failure' && !UPD.notes.length) await loadNotes();
        if (Date.now() - new Date(newest.updated_at) > 7 * 86400000) setPhase('none'); else setPhase(replaced ? 'replaced' : 'failed');
      } else { UPD.run = newest || null; UPD.jobs = []; setPhase('none'); }
    } catch (err) {
      if (err.message === 'budget' || err.message === 'limit') setPhase('unknown', `${t('the limit for checks without signing in was reached. Next check after')} ${clockShort(err.retry || Date.now() + 3600000)}.`);
      else if (err instanceof TypeError) setPhase(navigator.onLine ? 'unknown' : 'offline', t('GitHub could not be reached.'));
      else setPhase('unknown', err.message);
    }
    if (manual) {
      const id = { published: 'upd.published', coming: 'upd.coming', stalled: 'upd.coming', failed: 'upd.failed', replaced: 'upd.coming', none: 'upd.none' }[UPD.phase] || 'upd.unknown';
      note(id, { n: UPD.run ? UPD.run.run_number : '', why: UPD.why }, UPD.phase === 'failed' || UPD.phase === 'unknown' || UPD.phase === 'offline' ? 'warning' : 'check');
    }
    schedule();
  }
  function schedule() {
    clearTimeout(updTimer); if (!S.siteUpdates) return;
    const every = ['coming', 'stalled'].includes(UPD.phase) ? 240000 : UPD.phase === 'published' ? 0 : 15 * 60000;
    if (every) updTimer = setTimeout(() => { if (!document.hidden) checkUpdates(false); else schedule(); }, every);
  }
  function diffJobs(before, after) {
    const key = (j, s) => `${j.name}${s ? ` · ${s.name}` : ''}`;
    const prev = new Map(); for (const j of before) { prev.set(key(j), j.status + j.conclusion); for (const s of j.steps || []) prev.set(key(j, s), s.status + s.conclusion); }
    for (const j of after) {
      const items = [[j, null], ...(j.steps || []).map((s) => [j, s])];
      for (const [jj, s] of items) { const x = s || jj; const k = key(jj, s); const now = x.status + x.conclusion; if (prev.get(k) !== now) uEvent(`${k}: ${stateWord(x)}`, x.conclusion === 'failure' ? 'err' : x.status === 'in_progress' ? 'cyan' : x.conclusion === 'success' ? 'ok' : ''); }
    }
  }
  async function loadContents(run, base) {
    const list = [`${t('Change')}: ${(run.display_title || (run.head_commit && run.head_commit.message) || '').split('\n')[0].slice(0, 160)}`];
    try {
      if (base && base.head_sha !== run.head_sha) {
        const cmp = await gh(`/compare/${base.head_sha}...${run.head_sha}`);
        list.splice(0, 1, ...(cmp.commits || []).slice(-20).reverse().map((c) => c.commit.message.split('\n')[0].slice(0, 160)));
      }
    } catch { list.push(t('The full list of changes could not be read.')); }
    UPD.contents = list; Site.emit('apx-upd');
  }
  async function loadNotes() {
    const out = [];
    for (const j of UPD.jobs.filter((x) => x.conclusion === 'failure').slice(0, 3)) {
      try { const id = String(j.check_run_url || '').split('/').pop(); const a = await gh(`/check-runs/${id}/annotations`); for (const n of a) out.push({ job: j.name, step: ((j.steps || []).find((s) => s.conclusion === 'failure') || {}).name || '', line: n.start_line, path: n.path, level: n.annotation_level, msg: n.message, url: j.html_url }); }
      catch { out.push({ job: j.name, step: '', line: 0, path: '', level: 'failure', msg: t('The problem list could not be read.'), url: j.html_url }); }
    }
    UPD.notes = out.reverse();
  }
  const stateWord = (x) => (x.status === 'completed' ? ({ success: t('done'), failure: t('failed'), skipped: t('skipped'), cancelled: t('cancelled') }[x.conclusion] || x.conclusion) : x.status === 'in_progress' ? t('running') : t('waiting'));
  const stateTone = (x) => (x.status === 'completed' ? ({ success: 'ok', failure: 'err', cancelled: 'warn' }[x.conclusion] || '') : x.status === 'in_progress' ? 'cyan' : '');
  function setPhase(p, why = '') {
    UPD.phase = p; UPD.why = why;
    if (p !== lastPhase) { if (lastPhase) uEvent(`${t('State')}: ${phaseText()}`, p === 'failed' ? 'err' : ''); if (p === 'published' && lastPhase && S.siteUpdates) note('upd.published', {}, 'check'); lastPhase = p; }
    drawBanner(); Site.emit('apx-upd');
  }
  function phaseText() {
    const n = UPD.run ? UPD.run.run_number : '';
    return { published: t('A newer version of this site is published. Reload to see it.'), coming: `${t('Update coming soon: site build')} ${n} ${t('is being made.')}`, stalled: `${t('Site build')} ${n} ${t('looks stalled: nothing has changed for a long time.')}`, failed: `${t('Site build')} ${n} ${t('failed. The published site is unchanged.')}`, replaced: `${t('Site build')} ${n} ${t('was replaced by a newer build.')}`, none: t('This is the newest published version. No new build is in progress.'), unknown: `${t('Update state unknown')}: ${UPD.why}`, offline: t('Offline: the update state cannot be checked.'), idle: t('Not checked yet.') }[UPD.phase];
  }
  function runBar(compact) {
    const steps = UPD.jobs.flatMap((j) => ((j.steps || []).length ? j.steps : [j]));
    return h(`div.apx-runbar${compact ? '.small' : ''}`, { role: 'img', 'aria-label': `${steps.filter((s) => s.status === 'completed').length} ${t('of')} ${steps.length} ${t('stages finished')}` }, ...steps.map((s) => h(`span.seg-${stateTone(s) || 'wait'}${s.status === 'in_progress' ? '.run' : ''}`, { title: `${s.name}: ${stateWord(s)}` })));
  }
  function drawBanner() {
    let b = $('.apx-upd'); const show = S.siteUpdates && ['published', 'coming', 'stalled', 'failed'].includes(UPD.phase) && !(UPD.phase === 'failed' && LS('man-site-upd-dismiss', 0) === (UPD.run && UPD.run.id));
    if (!show) { if (b) b.remove(); return; }
    if (!b) { b = h('div.apx-upd.apx', { role: 'status', 'aria-live': 'polite' }); const m = $('main'); if (m) m.prepend(b); else return; }
    const tone = UPD.phase === 'published' ? 'ok' : UPD.phase === 'failed' ? 'err' : UPD.phase === 'stalled' ? 'warn' : 'cyan';
    b.dataset.tone = tone;
    b.replaceChildren(h(`span.lamp.on${tone === 'err' ? '.red' : tone === 'cyan' ? '.cyan' : ''}`), h('span.apx-updt', phaseText()),
      UPD.phase !== 'published' && UPD.jobs.length ? runBar(true) : null, h('span.grow'),
      UPD.phase === 'published' ? keybtn('Reload', 'refresh', () => location.reload()) : keybtn('Details', 'list', (e) => openUpdates(e.currentTarget)),
      UPD.phase === 'failed' ? iconkey('Dismiss', 'x', () => { LSset('man-site-upd-dismiss', UPD.run.id); drawBanner(); }) : null);
  }
  function openUpdates(anchor, quiet) {
    if (PANELS.updates) { if (!quiet) PANELS.updates.focus(); return; }
    floatPanel({ id: 'updates', title: 'Site updates', emoji: '🛰️', anchor: anchor || $('.apx-upd') || null, w: 460, h: 640, pinnable: true, focus: !quiet, build: (body) => {
      const head = h('div.apx-col'); const jobsBox = h('div.apx-col.apx-jobs'); const notes = h('div.apx-col');
      const con = h('div.apx-console', { role: 'log', 'aria-label': t('Build events'), tabindex: '0' });
      const sb = Site.searchBar('Search build events', 'Search build events');
      let follow = true; const followKey = iconkey('Follow new events', 'play', () => { follow = !follow; followKey.setAttribute('aria-pressed', String(follow)); if (follow) con.scrollTop = con.scrollHeight; }, true);
      con.addEventListener('scroll', () => { const atEnd = con.scrollHeight - con.scrollTop - con.clientHeight < 8; if (!atEnd && follow) { follow = false; followKey.setAttribute('aria-pressed', 'false'); } });
      const drawCon = () => { con.replaceChildren(...(UPD.events.length ? UPD.events.map((e) => h(`div.ev${e.tone ? '.' + e.tone : ''}`, { 'data-search': e.text }, h('span.ts', clock(e.at)), ` ${e.text}`)) : [h('div.ev.d', t('No events yet. Changes to the build show here as this page sees them.'))])); if (sb._search) sb._search.refresh(); if (follow) con.scrollTop = con.scrollHeight; };
      const draw = () => {
        const r = UPD.run; const jobs = UPD.jobs; const all = jobs.flatMap((j) => j.steps || []);
        const cnt = (f) => jobs.filter(f).length;
        const started = r ? new Date(r.run_started_at || r.created_at) : null; const elapsed = started ? (r.status === 'completed' ? new Date(r.updated_at) - started : Date.now() - started) : 0;
        head.replaceChildren(h('div.row', lampTag(t({ published: 'Published', coming: 'Building', stalled: 'Stalled', failed: 'Failed', replaced: 'Replaced', none: 'Up to date', unknown: 'Unknown', offline: 'Offline', idle: 'Not checked' }[UPD.phase]), { published: 'ok', coming: 'cyan', failed: 'err', stalled: 'warn', replaced: 'warn', unknown: 'warn', offline: 'warn' }[UPD.phase] || ''), r ? h('b', `${t('Build')} ${r.run_number}`) : null, h('span.grow'), keybtn('Check now', 'refresh', () => checkUpdates(true))),
          h('p.small', phaseText()),
          r ? h('div.apx-grid2.small', h('span.muted', t('Started')), h('span.mono', `${started.toLocaleDateString()} ${clock(started)}`), h('span.muted', r.status === 'completed' ? t('Took') : t('Running for')), h('span.mono', dur(elapsed)),
            ['coming', 'stalled'].includes(UPD.phase) ? h('span.muted', t('Estimate')) : null, ['coming', 'stalled'].includes(UPD.phase) ? h('span.mono', UPD.est ? `${t('about')} ${dur(Math.max(0, UPD.est - elapsed))} ${t('left (estimate from the last builds)')}` : t('no earlier builds to estimate from')) : null,
            h('span.muted', t('Jobs')), h('span.mono', `${cnt((j) => j.conclusion === 'success')} ${t('done')} · ${cnt((j) => j.status === 'in_progress')} ${t('running')} · ${cnt((j) => j.status === 'queued' || j.status === 'waiting')} ${t('waiting')} · ${cnt((j) => j.conclusion === 'failure')} ${t('failed')} · ${cnt((j) => j.conclusion === 'skipped')} ${t('skipped')}`),
            h('span.muted', t('Last checked')), h('span.mono', UPD.checked ? clock(UPD.checked) : '–')) : null,
          jobs.length ? runBar(false) : null,
          UPD.contents.length ? h('details.apx-det', h('summary', t('What this build contains')), h('ul.small', ...UPD.contents.map((c) => h('li', c)))) : null);
        jobsBox.replaceChildren(...jobs.map((j) => h('div.apx-job', h('div.row', h(`span.tag.${stateTone(j) || 'plain'}`, stateWord(j)), h('b', j.name), h('span.grow'), h('span.small.muted', j.runner_name || (j.labels || []).join(', ') || '')),
          ...(j.steps || []).map((s) => h('div.apx-step', { 'data-state': stateTone(s) || 'wait' }, h('span.apx-stepn', s.name), h('span.small.mono', s.started_at ? clockShort(s.started_at) : ''), h('span.small.mono', s.started_at ? dur((s.completed_at ? new Date(s.completed_at) : Date.now()) - new Date(s.started_at)) : ''),
            h(`span.apx-prog${s.status === 'in_progress' ? '.wave' : ''}`, { role: 'progressbar', 'aria-label': `${s.name}: ${stateWord(s)}`, 'aria-valuemin': '0', 'aria-valuemax': '100', 'aria-valuenow': s.status === 'completed' ? '100' : s.status === 'in_progress' ? null : '0' }, h('i', { style: { width: s.status === 'completed' ? '100%' : '0%' } })))),
          j.html_url ? h('a.small', { href: j.html_url, target: '_blank', rel: 'noopener' }, t('Open this job on GitHub')) : null)));
        if (!jobs.length) jobsBox.replaceChildren(h('p.small.muted', UPD.phase === 'none' ? t('No build is in progress.') : t('No build details to show.')));
        notes.replaceChildren(...(UPD.notes.length ? [h('div.eyebrow', t('Problems, newest first')), ...UPD.notes.map((n) => h('details.apx-note', h('summary', h(`span.tag.${n.level === 'warning' ? 'warn' : 'err'}`, n.level), ` ${n.job}${n.step ? ` · ${n.step}` : ''}${n.line ? ` · ${t('line')} ${n.line}` : ''}`), h('pre.small', `${n.path ? `${n.path}:${n.line}\n` : ''}${n.msg}`), n.url ? h('a.small', { href: n.url, target: '_blank', rel: 'noopener' }, t('Open the log on GitHub')) : null))] : []));
        void all;
      };
      body.append(head, h('div.eyebrow', t('Jobs and steps')), jobsBox, notes, h('div.eyebrow', t('Build events seen by this page')), sb,
        h('div.row', followKey, keybtn('Copy events', 'copy', () => copyText(UPD.events.map((e) => `${clock(e.at)} ${e.text}`).join('\n'))), keybtn('First problem', 'warning', () => { const f = $('.ev.err', con); if (f) { f.scrollIntoView({ block: 'center' }); follow = false; followKey.setAttribute('aria-pressed', 'false'); } })),
        con, h('p.small.muted', t('GitHub shows the raw build log only to signed-in people, so it is not copied here. This list holds every change this page saw, with its time. The job links open the full log on GitHub.')));
      Site.wireSearch(sb, { items: () => $$('.ev', con), text: (x) => x.dataset.search || x.textContent });
      draw(); drawCon();
      Site.on('apx-upd', () => { if (body.isConnected) draw(); }); Site.on('apx-upd-ev', () => { if (body.isConnected) drawCon(); });
      const tick = setInterval(() => { if (!body.isConnected) { clearInterval(tick); return; } if (['coming', 'stalled'].includes(UPD.phase)) draw(); }, 5000);
    } });
  }
  Site.setting({ id: 'siteUpdates', cat: 'data', key: 'siteUpdates', t: 'Site update checks', d: 'Say when a newer version of this site is published or being built.', explain: 'Every 15 minutes, and every 4 minutes while a build is running, the page reads the site\'s own front page and the public GitHub Actions record of the site build. No sign-in, cookie or personal detail is sent, and at most 40 GitHub reads an hour are made. Nothing ever reloads, downloads or installs by itself; Reload is your choice.', keys: 'update new version build check github actions deploy',
    fmt: (v) => (v ? t('On') : t('Off')), control: () => h('div.row.apx-setkeys', lev(t('Site update checks'), !!S.siteUpdates, (v) => { Site.set('siteUpdates', v, true); if (v) checkUpdates(false); else { clearTimeout(updTimer); drawBanner(); } note('upd.toggle', { state: v ? t('on') : t('off') }, 'check'); }), keybtn('Check now', 'refresh', (e) => { checkUpdates(true); openUpdates(e.currentTarget); })) });

  // ---------- Live chart of the demo scan (Liveline style): only values the scan actually shows ----------
  const SERIES = [['found', 'Found', 'var(--acc)'], ['remove', 'Would be removed', 'var(--err)'], ['kept', 'Kept by filters', 'var(--ok)']];
  function liveChart() {
    const foundSeg = $('[data-seg="found"]'); const units = $('#units'); if (!foundSeg || !units) return;
    const card = foundSeg.closest('.card, article') || foundSeg.parentElement;
    const data = { found: [], remove: [], kept: [] }; const disp = {}; let yMax = 10; let yMaxDisp = 10; let paused = false; let catchUp = 0; let cross = -1; let lastObs = 0; let raf = 0; let lastSay = 0;
    const W = 600, H = 210, PL = 44, PR = 70, PT = 14, PB = 26;
    const NS = 'http://www.w3.org/2000/svg'; const sv = (tag, attrs = {}) => { const e = document.createElementNS(NS, tag); for (const [k, v] of Object.entries(attrs)) if (v != null) e.setAttribute(k, v); return e; };
    const svg = sv('svg', { viewBox: `0 0 ${W} ${H}`, class: 'apx-chart', tabindex: '0', role: 'img', 'aria-label': t('Live chart of the scan. Arrow keys move the crosshair.') });
    const defs = sv('defs'); svg.append(defs);
    const gGrid = sv('g', { class: 'grid' }); const gRef = sv('g', { class: 'ref' }); const gLines = sv('g'); const gCross = sv('g', { class: 'cross' }); svg.append(gGrid, gRef, gLines, gCross);
    const parts = {};
    for (const [k, , col] of SERIES) {
      const grad = sv('linearGradient', { id: `apx-fill-${k}`, x1: '0', y1: '0', x2: '0', y2: '1' }); grad.append(sv('stop', { offset: '0%', 'stop-color': 'currentColor', 'stop-opacity': '.28' }), sv('stop', { offset: '100%', 'stop-color': 'currentColor', 'stop-opacity': '0' })); defs.append(grad);
      const g = sv('g', { class: `s-${k}`, style: `color:${col}` });
      parts[k] = { g, fill: sv('path', { fill: `url(#apx-fill-${k})`, stroke: 'none' }), line: sv('path', { fill: 'none', stroke: 'currentColor', 'stroke-width': '2.4', 'stroke-linejoin': 'round', 'stroke-dasharray': k === 'kept' ? '6 4' : null }), ring: sv('circle', { r: '9', class: 'ring', fill: 'currentColor' }), dot: sv('circle', { r: '4.5', fill: 'currentColor' }), badge: sv('g', { class: 'badge' }) };
      parts[k].badge.append(sv('rect', { rx: '9', height: '18', fill: 'currentColor' }), sv('text', { y: '13', class: 'bt' }));
      g.append(parts[k].fill, parts[k].line, parts[k].ring, parts[k].dot, parts[k].badge); gLines.append(g); disp[k] = 0;
    }
    const shown = () => SERIES.filter(([k]) => S.chartSeries[k] !== false).map(([k]) => k);
    const big = h('div.apx-big', h('span.apx-bigv.mono', '0'), h('span.apx-bigl.small', t('would be removed')), h('span.apx-trend.small'));
    const state = h('span.tag'); const tip = h('div.apx-tip', { hidden: true });
    const chips = h('div.row.chips', ...SERIES.map(([k, l, col]) => h('button.chip.apx-schip', { type: 'button', 'aria-pressed': String(S.chartSeries[k] !== false), style: { '--sc': col }, onclick: (e) => { S.chartSeries[k] = S.chartSeries[k] === false; Site.set('chartSeries', S.chartSeries, true); e.currentTarget.setAttribute('aria-pressed', String(S.chartSeries[k] !== false)); kick(); } }, h('span.apx-sdot'), t(l))));
    const pauseKey = iconkey('Pause the chart', 'pause', () => { paused = !paused; pauseKey.setAttribute('aria-pressed', String(paused)); if (!paused) catchUp = 30; kick(); }, false);
    const winSeg = seg([['all', 'Whole scan'], ['30', '30 s'], ['10', '10 s']], S.chartWindow, (v) => { Site.set('chartWindow', v, true); kick(); }, t('Time window'));
    const live = h('div.sr', { 'aria-live': 'polite' });
    const wrap = h('div.apx-chartwrap.apx-chart-host', h('div.row', h('div.eyebrow', t('Live chart')), state, h('span.grow'), pauseKey), big, h('div.apx-chartbox', svg, tip), h('div.row', chips, h('span.grow'), winSeg), live);
    const term = $('.term', card); if (term) term.before(wrap); else card.append(wrap);
    const gauges = $$('.gauge', card);
    function observe() {
      const now = performance.now(); const doomed = units.querySelectorAll('.unit.doomed').length; const kept = units.querySelectorAll('.unit.kept').length; const found = Number(foundSeg.textContent) || 0;
      if (!doomed && !kept && found === 0) { if (data.found.length) { for (const k in data) data[k] = []; uSay(); } kick(); return; }
      const v = { found, remove: doomed, kept };
      for (const [k] of SERIES) { const arr = data[k]; const last = arr[arr.length - 1]; if (last && now - last.t < 50) last.v = v[k]; else arr.push({ t: now, v: v[k], at: Date.now() }); if (arr.length > 2000) arr.shift(); }
      lastObs = now;
      // The demo's own gauges, moved live with the same formulas the demo uses at the end of a scan.
      if (gauges.length === 2) { const total = doomed + kept; const setG = (g, f, txt) => { const n = $('.needle', g); const deg = -90 + clamp(f, 0, 1) * 180; n.style.animation = 'none'; n.style.setProperty('--n', `${deg}deg`); n.style.transform = `rotate(${deg}deg)`; $('[data-val]', g).textContent = txt; };
        setG(gauges[0], total ? doomed / Math.max(total, 120) * 1.4 : 0, String(doomed)); setG(gauges[1], total ? kept / Math.max(total, 40) * 2 : 0, String(kept)); }
      kick();
    }
    new MutationObserver(observe).observe(units, { childList: true });
    new MutationObserver(observe).observe(foundSeg, { childList: true, characterData: true, subtree: true });
    const scanning = () => { const l = $('[data-lamp="scan"]'); return l && l.classList.contains('on'); };
    function phase() {
      if (!data.found.length) return ['empty', t('Waiting for a scan'), ''];
      if (paused) return ['paused', t('Paused, still collecting'), 'warn'];
      if (scanning()) return performance.now() - lastObs > 3000 ? ['stalled', `${t('No new data for')} ${Math.round((performance.now() - lastObs) / 1000)} s`, 'warn'] : ['live', t('Live'), 'cyan'];
      return ['done', t('Scan finished'), 'ok'];
    }
    function kick() { if (!raf) raf = requestAnimationFrame(frame); }
    const snap = () => still() || S.mChart === false;
    function frame() {
      raf = 0;
      const [ph, word, tone] = phase(); state.className = `tag ${tone}`.trim(); state.textContent = word;
      wrap.dataset.state = ph;
      const keys = shown(); let moving = false;
      if (!paused || catchUp > 0) {
        const target = Math.max(10, ...keys.flatMap((k) => data[k].map((p) => p.v))) * 1.15; yMax = target;
        const k8 = snap() || catchUp > 0 ? 1 : 0.08; if (catchUp > 0) catchUp--;
        yMaxDisp += (yMax - yMaxDisp) * k8; if (Math.abs(yMax - yMaxDisp) > 0.05) moving = true; else yMaxDisp = yMax;
        for (const k of keys) { const last = data[k][data[k].length - 1]; const tv = last ? last.v : 0; disp[k] += (tv - disp[k]) * k8; if (Math.abs(tv - disp[k]) > 0.02) moving = true; else disp[k] = tv; }
      }
      draw(keys);
      if (moving || (ph === 'live' && !snap()) || ph === 'stalled') raf = requestAnimationFrame(frame);
      const now = Date.now(); if (now - lastSay > 2000 && data.found.length) { lastSay = now; uSay(); }
    }
    function xRange() {
      const all = data.found; if (!all.length) return [0, 1];
      const end = scanning() && !paused ? Math.max(all[all.length - 1].t, performance.now()) : all[all.length - 1].t;
      const span = S.chartWindow === 'all' ? Math.max(1000, end - all[0].t) : Number(S.chartWindow) * 1000;
      return [end - span, end];
    }
    function draw(keys) {
      const [x0, x1] = xRange(); const X = (tt) => PL + ((tt - x0) / (x1 - x0)) * (W - PL - PR); const Y = (v) => H - PB - (v / yMaxDisp) * (H - PT - PB);
      // Grid and labels move with the eased range.
      const step = niceStep(yMaxDisp / 4); gGrid.replaceChildren();
      for (let v = 0; v <= yMaxDisp; v += step) { gGrid.append(sv('line', { x1: PL, x2: W - PR, y1: Y(v), y2: Y(v) })); const tx = sv('text', { x: PL - 6, y: Y(v) + 4, 'text-anchor': 'end' }); tx.textContent = String(Math.round(v)); gGrid.append(tx); }
      if (data.found.length) { for (const f of [0, 0.5, 1]) { const tt = x0 + (x1 - x0) * f; const pt = data.found.find((p) => p.t >= tt) || data.found[data.found.length - 1]; const tx = sv('text', { x: X(tt), y: H - 6, 'text-anchor': f === 0 ? 'start' : f === 1 ? 'end' : 'middle' }); tx.textContent = clock(pt.at - (pt.t - tt)); gGrid.append(tx); } }
      gRef.replaceChildren();
      if (keys.includes('remove')) for (const [v, l] of [[25, 'LOW'], [80, 'MED'], [200, 'HIGH']]) if (v < yMaxDisp) { gRef.append(sv('line', { x1: PL, x2: W - PR, y1: Y(v), y2: Y(v) })); const tx = sv('text', { x: W - PR - 4, y: Y(v) - 4, 'text-anchor': 'end' }); tx.textContent = `${l} ${t('from')} ${v}`; gRef.append(tx); }
      for (const [k] of SERIES) {
        const p = parts[k]; const on = keys.includes(k) && data[k].length; p.g.style.display = on ? '' : 'none'; if (!on) continue;
        const pts = data[k].filter((q) => q.t >= x0 - 2000); const last = data[k][data[k].length - 1];
        const coords = pts.map((q, i) => [X(q.t), Y(i === pts.length - 1 ? disp[k] : q.v)]); if (!coords.length) coords.push([X(last.t), Y(disp[k])]);
        const endX = scanning() && !paused ? X(Math.max(last.t, x1)) : coords[coords.length - 1][0]; coords.push([Math.min(endX, W - PR), coords[coords.length - 1][1]]);
        const d = coords.map(([x, y], i) => `${i ? 'L' : 'M'}${x.toFixed(1)} ${y.toFixed(1)}`).join(' ');
        p.line.setAttribute('d', d); p.fill.setAttribute('d', `${d} L${coords[coords.length - 1][0].toFixed(1)} ${H - PB} L${coords[0][0].toFixed(1)} ${H - PB} Z`);
        const [ex, ey] = coords[coords.length - 1]; for (const c of [p.dot, p.ring]) { c.setAttribute('cx', ex); c.setAttribute('cy', ey); }
        const mom = momentum(k); const label = `${Math.round(disp[k])} ${mom > 0 ? '▲' : mom < 0 ? '▼' : '▶'}`;
        const bt = p.badge.lastChild; bt.textContent = label; const bw = 12 + label.length * 7.4; p.badge.firstChild.setAttribute('width', bw); bt.setAttribute('x', 6); p.badge.setAttribute('transform', `translate(${Math.min(ex + 10, W - bw - 2)},${clamp(ey - 9, PT, H - PB - 18)})`);
      }
      const r = data.remove[data.remove.length - 1]; $('.apx-bigv', big).textContent = String(Math.round(disp.remove || 0)); const m = momentum('remove');
      $('.apx-trend', big).textContent = r ? (m > 0 ? `▲ ${t('rising')}` : m < 0 ? `▼ ${t('falling')}` : `▶ ${t('steady')}`) : '';
      drawCross(X, Y);
    }
    function momentum(k) { const a = data[k]; if (a.length < 2) return 0; const last = a[a.length - 1]; const ref = [...a].reverse().find((p) => last.t - p.t >= 800) || a[0]; return Math.sign(last.v - ref.v); }
    function niceStep(x) { const p = 10 ** Math.floor(Math.log10(Math.max(1, x))); const n = x / p; return (n < 1.5 ? 1 : n < 3 ? 2 : n < 7 ? 5 : 10) * p; }
    function drawCross(X, Y) {
      gCross.replaceChildren(); if (cross < 0 || !data.found.length) { tip.hidden = true; return; }
      const i = Math.min(cross, data.found.length - 1); const p = data.found[i]; const x = X(p.t);
      gCross.append(sv('line', { x1: x, x2: x, y1: PT, y2: H - PB }));
      for (const k of shown()) { const q = data[k][i]; if (q) gCross.append(sv('circle', { cx: x, cy: Y(q.v), r: '3.5', class: `c-${k}` })); }
      tip.hidden = false; tip.replaceChildren(h('b.mono', clock(p.at)), ...shown().map((k) => h('div.small', `${t(SERIES.find((s) => s[0] === k)[1])}: ${data[k][i] ? data[k][i].v : '–'}`)));
      tip.style.left = `${clamp((x / W) * 100, 8, 70)}%`;
    }
    function uSay() {
      const v = (k) => (data[k].length ? data[k][data[k].length - 1].v : 0); const m = momentum('remove');
      live.textContent = data.found.length ? `${t('Found')} ${v('found')}, ${t('would be removed')} ${v('remove')} ${m > 0 ? t('rising') : m < 0 ? t('falling') : t('steady')}, ${t('kept')} ${v('kept')}. ${phase()[1]}.` : t('Waiting for a scan');
      svg.setAttribute('aria-label', `${t('Live chart of the scan.')} ${live.textContent} ${t('Arrow keys move the crosshair.')}`);
    }
    svg.addEventListener('pointermove', (e) => { if (!data.found.length) return; const b = svg.getBoundingClientRect(); const x = ((e.clientX - b.left) / b.width) * W; const [x0, x1] = xRange(); const tt = x0 + ((x - PL) / (W - PL - PR)) * (x1 - x0); let best = 0; data.found.forEach((p, i) => { if (Math.abs(p.t - tt) < Math.abs(data.found[best].t - tt)) best = i; }); cross = best; kick(); });
    svg.addEventListener('pointerleave', () => { cross = -1; kick(); });
    svg.addEventListener('keydown', (e) => {
      const n = data.found.length; if (!n) return;
      const step = e.shiftKey ? 10 : 1;
      if (e.key === 'ArrowLeft') cross = cross < 0 ? n - 1 : Math.max(0, cross - step); else if (e.key === 'ArrowRight') cross = cross < 0 ? n - 1 : Math.min(n - 1, cross + step);
      else if (e.key === 'Home') cross = 0; else if (e.key === 'End') cross = n - 1; else if (e.key === 'Escape' && cross >= 0) { cross = -1; e.stopPropagation(); } else return;
      e.preventDefault(); kick(); if (cross >= 0) live.textContent = tip.textContent;
    });
    Site.on('change', (k) => { if (k === 'motion') kick(); });
    const lampEl = $('[data-lamp="scan"]'); if (lampEl) new MutationObserver(kick).observe(lampEl, { attributes: true, attributeFilter: ['class'] });
    setInterval(() => { if (scanning() && wrap.isConnected) kick(); }, 1000); // a stalled feed says so even with animations off
    observe(); uSay(); kick();
  }
  function staticLabels() {
    const face = $('[data-console] .face > .row'); if (face && !$('.apx-static', face)) face.append(h('span.tag.apx-static', { title: t('These readouts are a fixed example. The live demo shows real numbers from its fake account.') }, t('Sample readout, not live')));
  }

  // ---------- Design check: components, generic controls, clipped text and low contrast on this page ----------
  const COMPONENTS = '.btn,.chip,.iconkey,.searchkey,.lever,.segs,.knobslider,.card,.tag,.lamp,.searchwrap,.seg,.gauge,.annun,.swatch,.rxkey,.infokey,.railkey,.apx-swkey,.apx-foldkey';
  function designCheck() {
    const scope = $('main') || document.body; const found = [];
    const comps = $$(COMPONENTS, scope).length;
    for (const el of $$('button, input, select, textarea, [role="button"]', scope)) {
      if (el.closest('.apx, .searchx, .rxb, .lever, .sliderwrap, .segs, .chips') || el.matches(COMPONENTS) || el.type === 'hidden' || el.offsetParent === null) continue;
      found.push(['Generic control', el, `${el.tagName.toLowerCase()}${el.type ? ` (${el.type})` : ''}: ${friendly(el)}`]);
    }
    for (const el of $$('h1, h2, h3, p, .btn, .chip, .tag, td, th, label, .small', scope)) {
      if (el.offsetParent === null || el.closest('.apx')) continue;
      const cs = getComputedStyle(el);
      if ((cs.overflow === 'hidden' || cs.textOverflow === 'ellipsis' || cs.whiteSpace === 'nowrap') && el.scrollWidth > el.clientWidth + 2) found.push(['Clipped text', el, `${friendly(el)}: ${el.textContent.trim().slice(0, 60)}`]);
      const fg = C.fromCss(cs.color); if (!fg || !el.textContent.trim()) continue;
      const r = C.contrast(C.over(fg, effectiveBg(el)), effectiveBg(el)); const large = parseFloat(cs.fontSize) >= 24 || (parseFloat(cs.fontSize) >= 18.6 && Number(cs.fontWeight) >= 700);
      if (r < (large ? 3 : 4.5)) found.push(['Low contrast', el, `${friendly(el)}: ${r.toFixed(2)} : 1, ${t('needs')} ${large ? 3 : 4.5}`]);
    }
    const bad = found.filter((f) => f[0] === 'Generic control').length;
    listDialog({ title: 'Design check', emoji: '🧪', empty: 'Nothing to report on this page: every control is a site component, no text is clipped and every text passes contrast.',
      extra: () => h('p.small.muted', `${comps} ${t('site components on this page.')} ${t('This check looks at what is on screen now; open panels and other themes can differ.')}`),
      items: () => found, row: ([kind, el, text]) => h('div.apx-li', { 'data-search': `${kind} ${text}` }, h(`span.tag.${kind === 'Low contrast' ? 'warn' : kind === 'Clipped text' ? 'err' : 'plain'}`, t(kind)), h('span.apx-lit.small', text), keybtn('Show', 'eye', () => { const m = $('.apx-scrim'); if (m) m.remove(); Site.flash(el); }), keybtn('Edit', 'eye', () => { const m = $('.apx-scrim'); if (m) m.remove(); openEditor(el); })) });
    note('design.check', { n: comps, bad }, 'target');
  }
  Site.setting({ id: 'designCheck', cat: 'help', t: 'Design check', d: 'List generic controls, clipped text and low contrast on this page.', explain: 'Looks at the page as it is on screen now. Every result has Show, which points at the element, and Edit, which opens Edit appearance on it so you can fix colours or size yourself.', keys: 'design check material components contrast clipped audit',
    control: () => keybtn('Run', 'target', designCheck) });

  // ---------- Apply everything, now and whenever settings change ----------
  function applyAll() {
    sane(); rainbowCss(); applySiteLook(); applyAccent(); applyA11y(); applyMotion(); applyLogo();
    root.dataset.overlay = S.overlayStyle;
  }
  function afterReset() {
    if (S.apxEpoch) return;
    if (LS(LOGOIMG, null) && S.logoMode !== 'image') { LSdel(LOGOIMG); history('Logo picture removed', 'settings reset'); }
    setq('apxEpoch', '1');
  }
  Site.on('change', (k) => {
    if (k === 'theme') applySiteLook();
    if (k === 'accent') applyAccent();
    if (k === 'overlayStyle') root.dataset.overlay = S.overlayStyle;
  });
  Site.on('changed', () => { afterReset(); applyAll(); drawBanner(); if (S.mess && !messTimer) startMess(); });
  afterReset(); applyAll();
  // Late pieces wait for the core to finish wiring the page.
  const ready = () => {
    a11yEntry(); markShine(); setupFolds(); staticLabels();
    if (page === 'demo') liveChart();
    startMess();
    for (const id of S.pinned) { if (id === 'quick') openQuick(null, true); if (id === 'a11y') openA11y(null, true); if (id === 'updates') openUpdates(null, true); }
    if (S.siteUpdates) setTimeout(() => checkUpdates(false), 4000);
  };
  // ---------- Cantonese labels for the controls above ----------
  Site.strings({
    'Edit appearance': '編輯外觀', 'Edit appearance…': '編輯外觀…', 'Reset appearance': '還原外觀', 'Appearance history': '外觀紀錄', 'Edited elements': '改過嘅元素', 'Edited elements…': '改過嘅元素…',
    'Export appearance': '匯出外觀', 'Import appearance': '匯入外觀', 'Reset every edit': '還原所有修改', 'Reset every appearance edit?': '還原所有外觀修改？', 'Reset element': '還原元素', 'Reset everything': '全部還原',
    'Reset appearance of this element': '還原呢個元素嘅外觀', 'Hide this element…': '隱藏呢個元素…', 'Hide this element?': '隱藏呢個元素？', 'Keep editing': '繼續編輯', 'Copy style': '複製樣式', 'Paste style': '貼上樣式',
    'Save preset': '儲存預設', Presets: '預設', Apply: '套用', Edit: '編輯', Show: '顯示', Hide: '隱藏', Hidden: '已隱藏', Shown: '顯示中', Reset: '還原', 'Reset to default': '還原預設', Cancel: '取消', Close: '關閉', Copy: '複製', Delete: '刪除', Change: '更改', More: '更多', Details: '詳情', Find: '搵', Found: '搵到', Open: '打開', Dismiss: '收埋',
    Element: '元素', Parent: '上一層', 'First inside': '入面第一個', 'Applies to': '套用到', 'This': '呢個', 'All like it, this page': '同類，呢一頁', 'All like it, every page': '同類，所有頁', 'Pin to every page': '釘到所有頁',
    Colour: '顏色', Colours: '顏色', Background: '背景', Text: '文字', Font: '字體', Spacing: '間距', Shape: '形狀', Effects: '效果', Motion: '動態', Opacity: '透明度', Glow: '發光', Border: '邊框', Hue: '色相', Saturation: '飽和度', Brightness: '亮度',
    'Accent colour': '主題色', 'Any colour accent': '任揀主題色', Rainbow: '彩虹', 'Rainbow speed': '彩虹速度', 'Rainbow speed and colours': '彩虹速度同顏色', 'Reset rainbow': '還原彩虹', 'Full rainbow': '成條彩虹', 'Stepped rainbow': '逐級彩虹', 'Pick from screen': '喺畫面揀色', 'Save colour': '儲存顏色', 'Pick another': '揀過另一個',
    Logo: '標誌', 'Choose the logo': '揀標誌', 'Logo colours': '標誌顏色', 'Site title': '網站標題', Subtitle: '副標題', Symbol: '符號', 'Or use letters': '或者用字母', 'Picture…': '圖片…', 'Remove picture': '移除圖片', 'Reset logo and title': '還原標誌同標題', 'Fit inside': '完整放入', 'Fill and crop': '填滿裁剪', 'Focus point': '焦點',
    'Site fonts': '網站字體', 'Reading font': '閱讀字體', 'Text size': '字體大小', 'Interface scale': '介面縮放', 'Line spacing': '行距', 'High contrast': '高對比', 'Larger targets': '加大按鈕', 'Focus ring': '焦點框', 'Reduce motion': '減少動態',
    'Accessibility tools': '無障礙工具', 'Reset accessibility settings': '還原無障礙設定', 'Hide accessibility button…': '隱藏無障礙按鈕…', 'Hide the accessibility button?': '隱藏無障礙按鈕？', 'Show accessibility button': '顯示無障礙按鈕', 'Keyboard help': '鍵盤說明',
    'Read aloud': '朗讀', 'Read this page aloud': '朗讀呢一頁', 'Read selection': '朗讀揀咗嘅文字', 'Pause reading': '暫停朗讀', 'Resume reading': '繼續朗讀', 'Stop reading': '停止朗讀', 'Stop reading aloud': '停止朗讀', 'Reading speed': '朗讀速度', 'Default voice': '預設聲音',
    'Quick settings': '快速設定', 'Quick settings panel': '快速設定面板', 'All settings': '所有設定', 'Overlay behind dialogs': '對話框後面嘅遮罩', 'Blur and dim': '模糊加調暗', 'Dim only': '淨係調暗', 'Reset size and place': '還原大細同位置',
    'Animation speed': '動畫速度', 'Background effects': '背景效果', 'Shine on the main button': '主按鈕閃光', 'Folded filters': '摺埋篩選', Filters: '篩選', 'Clear filters': '清除篩選', 'No filter is active.': '冇篩選生效。', 'None active, showing everything': '冇生效，全部顯示',
    'Remind me in': '提我喺', Cleaned: '執好咗', 'Reset tidy-up reminder': '還原執屋提醒', 'Show the tidy-up reminder now': '而家顯示執屋提醒', 'Name in the reminder': '提醒入面嘅名', 'Quiet hours for reminders': '提醒嘅安靜時間', 'Always quiet': '一直安靜',
    'Site updates': '網站更新', 'Site update checks': '網站更新檢查', 'Check now': '而家檢查', 'Check for site updates': '檢查網站更新', 'Site build': '網站建置', Jobs: '工作', 'Jobs and steps': '工作同步驟', 'Build events': '建置事件', 'First problem': '第一個問題', 'Follow new events': '跟住新事件', 'Copy events': '複製事件', Reload: '重新載入', Estimate: '估計', 'Last checked': '上次檢查', Running: '運行中', 'Running for': '已經運行', Started: '開始咗',
    'Live chart': '即時圖表', 'Live chart of the scan.': '掃描嘅即時圖表。', 'Pause the chart': '暫停圖表', Live: '即時', Paused: '已暫停', 'Scan finished': '掃描完成', 'Sample readout, not live': '示範讀數，唔係即時',
    'Design check': '設計檢查', 'Design check of this page': '呢一頁嘅設計檢查', 'Text contrast here': '呢度嘅文字對比', History: '紀錄', 'History…': '紀錄…', Now: '而家', Off: '關', On: '開', None: '冇', Normal: '正常', Speed: '速度', Direction: '方向'
  });

  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', ready); else setTimeout(ready, 0);
  window.addEventListener('online', () => checkUpdates(false));
  window.addEventListener('offline', () => setPhase('offline', t('This device is offline.')));
})();
