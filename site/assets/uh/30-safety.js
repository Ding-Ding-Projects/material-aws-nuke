/* Material aws-nuke website: safety, locks and trust.
   - window.SiteSafety.confirm(): the two-key super confirmation gate for every destructive action.
   - Toy locks on every element (right-click > Lock this element…), with PIN, password and code factors.
   - The unlock ladder that can shorten a lockout wait (never the credential).
   - A local authenticator (RFC 6238 TOTP over Web Crypto) and an in-browser QR encoder.
   - The support desk page and the honest pricing page with a live list of what this site stores.
   Everything stays in this browser. Nothing here sends data anywhere. */
(() => {
  'use strict';

  // =====================================================================================
  // Pure helpers with no page access: base32, hashes, HOTP/TOTP, otpauth links, QR codes
  // =====================================================================================
  const core = (() => {
    const B32 = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ234567';
    function b32encode(bytes) {
      let bits = 0; let val = 0; let out = '';
      for (const b of bytes) {
        val = ((val & ((1 << bits) - 1)) << 8) | b; bits += 8;
        while (bits >= 5) { out += B32[(val >>> (bits - 5)) & 31]; bits -= 5; }
      }
      if (bits > 0) out += B32[(val << (5 - bits)) & 31];
      return out;
    }
    function b32decode(str) {
      const s = String(str || '').toUpperCase().replace(/[\s-]/g, '').replace(/=+$/, '');
      if (!s || /[^A-Z2-7]/.test(s)) return null;
      let bits = 0; let val = 0; const out = [];
      for (const c of s) {
        val = ((val & 0xff) << 5) | B32.indexOf(c); bits += 5;
        if (bits >= 8) { out.push((val >>> (bits - 8)) & 255); bits -= 8; }
      }
      return out.length ? new Uint8Array(out) : null;
    }
    const group = (s, n = 4) => String(s).replace(new RegExp(`(.{${n}})(?=.)`, 'g'), '$1 ');
    const hasCrypto = () => !!(globalThis.crypto && globalThis.crypto.subtle);
    const hex = (buf) => Array.from(new Uint8Array(buf), (b) => b.toString(16).padStart(2, '0')).join('');
    async function sha256hex(text) { return hex(await crypto.subtle.digest('SHA-256', new TextEncoder().encode(text))); }
    function randomBytes(n) { return crypto.getRandomValues(new Uint8Array(n)); }
    const ALGOS = { SHA1: 'SHA-1', SHA256: 'SHA-256', SHA512: 'SHA-512' };
    // RFC 4226 HOTP: HMAC over an 8-byte big-endian counter, dynamic truncation, modulo 10^digits.
    async function hotp(key, counter, algo = 'SHA1', digits = 6) {
      const msg = new Uint8Array(8); let c = counter;
      for (let i = 7; i >= 0; i--) { msg[i] = c % 256; c = Math.floor(c / 256); }
      const k = await crypto.subtle.importKey('raw', key, { name: 'HMAC', hash: ALGOS[algo] || 'SHA-1' }, false, ['sign']);
      const mac = new Uint8Array(await crypto.subtle.sign('HMAC', k, msg));
      const off = mac[mac.length - 1] & 15;
      const bin = (mac[off] & 0x7f) * 16777216 + (mac[off + 1] << 16) + (mac[off + 2] << 8) + mac[off + 3];
      return String(bin % 10 ** digits).padStart(digits, '0');
    }
    // RFC 6238 TOTP: the counter is whole periods since the Unix epoch.
    const totp = (key, seconds, algo = 'SHA1', digits = 6, period = 30) => hotp(key, Math.floor(seconds / period), algo, digits);
    async function verifyTotp(key, code, opt = {}) {
      const { algo = 'SHA1', digits = 6, period = 30, skew = 1, now = Date.now() / 1000 } = opt;
      const want = String(code || '').replace(/\s/g, '');
      if (!/^\d+$/.test(want) || want.length !== digits) return false;
      for (let w = -skew; w <= skew; w++) if ((await totp(key, now + w * period, algo, digits, period)) === want) return true;
      return false;
    }
    // The published RFC 6238 test vectors (8 digits; the 6-digit code is the last six digits).
    const VECTORS = [[59, '94287082', '46119246', '90693936'], [1111111109, '07081804', '68084774', '25091201'], [1111111111, '14050471', '67062674', '99943326'],
      [1234567890, '89005924', '91819424', '93441116'], [2000000000, '69279037', '90698825', '38618901'], [20000000000, '65353130', '77737706', '47863826']];
    async function selfTest() {
      const te = (s) => new TextEncoder().encode(s);
      const keys = { SHA1: te('12345678901234567890'), SHA256: te('12345678901234567890123456789012'), SHA512: te('1234567890123456789012345678901234567890123456789012345678901234') };
      let pass = 0; let total = 0;
      for (const [t, ...codes] of VECTORS) {
        for (const [i, a] of ['SHA1', 'SHA256', 'SHA512'].entries()) {
          for (const d of [8, 6]) { total++; if ((await totp(keys[a], t, a, d)) === codes[i].slice(8 - d)) pass++; }
        }
      }
      return { pass, total };
    }
    function parseOtpauth(uri) {
      let u; try { u = new URL(String(uri || '').trim()); } catch { return null; }
      if (u.protocol !== 'otpauth:' || u.host.toLowerCase() !== 'totp') return null;
      const label = decodeURIComponent(u.pathname.replace(/^\//, ''));
      const [lIssuer, ...rest] = label.includes(':') ? label.split(':') : ['', label];
      const p = u.searchParams; const secret = (p.get('secret') || '').toUpperCase().replace(/[\s=]/g, '');
      if (!b32decode(secret)) return null;
      const algo = (p.get('algorithm') || 'SHA1').toUpperCase().replace('-', '');
      const digits = Number(p.get('digits') || 6); const period = Number(p.get('period') || 30);
      if (!ALGOS[algo] || !(digits >= 6 && digits <= 8) || !(period >= 1 && period <= 600)) return null;
      return { issuer: (p.get('issuer') || lIssuer || '').trim(), account: (rest.join(':') || '').trim(), secret, algo, digits, period };
    }
    function buildOtpauth(e) {
      const enc = encodeURIComponent; const label = e.issuer ? `${enc(e.issuer)}:${enc(e.account || '')}` : enc(e.account || 'lock');
      return `otpauth://totp/${label}?secret=${e.secret}${e.issuer ? `&issuer=${enc(e.issuer)}` : ''}&algorithm=${e.algo || 'SHA1'}&digits=${e.digits || 6}&period=${e.period || 30}`;
    }

    // ---- QR code (ISO/IEC 18004) in byte mode, versions 1 to 40, written for this site ----
    const QR = (() => {
      const ECC = [
        [-1, 7, 10, 15, 20, 26, 18, 20, 24, 30, 18, 20, 24, 26, 30, 22, 24, 28, 30, 28, 28, 28, 28, 30, 30, 26, 28, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30],
        [-1, 10, 16, 26, 18, 24, 16, 18, 22, 22, 26, 30, 22, 22, 24, 24, 28, 28, 26, 26, 26, 26, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28],
        [-1, 13, 22, 18, 26, 18, 24, 18, 22, 20, 24, 28, 26, 24, 20, 30, 24, 28, 28, 26, 30, 28, 30, 30, 30, 30, 28, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30],
        [-1, 17, 28, 22, 16, 22, 28, 26, 26, 24, 28, 24, 28, 22, 24, 24, 30, 28, 28, 26, 28, 30, 24, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30]];
      const NB = [
        [-1, 1, 1, 1, 1, 1, 2, 2, 2, 2, 4, 4, 4, 4, 4, 6, 6, 6, 6, 7, 8, 8, 9, 9, 10, 12, 12, 12, 13, 14, 15, 16, 17, 18, 19, 19, 20, 21, 22, 24, 25],
        [-1, 1, 1, 1, 2, 2, 4, 4, 4, 5, 5, 5, 8, 9, 9, 10, 10, 11, 13, 14, 16, 17, 17, 18, 20, 21, 23, 25, 26, 28, 29, 31, 33, 35, 37, 38, 40, 43, 45, 47, 49],
        [-1, 1, 1, 2, 2, 4, 4, 6, 6, 8, 8, 8, 10, 12, 16, 12, 17, 16, 18, 21, 20, 23, 23, 25, 27, 29, 34, 34, 35, 38, 40, 43, 45, 48, 51, 53, 56, 59, 62, 65, 68],
        [-1, 1, 1, 2, 4, 4, 4, 5, 6, 8, 8, 11, 11, 16, 16, 18, 16, 19, 21, 25, 25, 25, 34, 30, 32, 35, 37, 40, 42, 45, 48, 51, 54, 57, 60, 63, 66, 70, 74, 77, 81]];
      const ECL = { L: [0, 1], M: [1, 0], Q: [2, 3], H: [3, 2] };
      function rawModules(v) { let r = (16 * v + 128) * v + 64; if (v >= 2) { const n = Math.floor(v / 7) + 2; r -= (25 * n - 10) * n - 55; if (v >= 7) r -= 36; } return r; }
      const dataCw = (v, e) => Math.floor(rawModules(v) / 8) - ECC[e][v] * NB[e][v];
      function mul(x, y) { let z = 0; for (let i = 7; i >= 0; i--) { z = (z << 1) ^ ((z >>> 7) * 0x11d); z ^= ((y >>> i) & 1) * x; } return z; }
      function divisor(deg) {
        const r = new Array(deg).fill(0); r[deg - 1] = 1; let root = 1;
        for (let i = 0; i < deg; i++) { for (let j = 0; j < deg; j++) { r[j] = mul(r[j], root); if (j + 1 < deg) r[j] ^= r[j + 1]; } root = mul(root, 2); }
        return r;
      }
      function remainder(data, div) { const r = div.map(() => 0); for (const b of data) { const f = b ^ r.shift(); r.push(0); div.forEach((c, i) => { r[i] ^= mul(c, f); }); } return r; }
      function penalty(M, n) {
        let res = 0;
        const addHist = (len, hist) => { if (hist[0] === 0) len += n; hist.pop(); hist.unshift(len); };
        const count = (h) => { const k = h[1]; const core5 = k > 0 && h[2] === k && h[3] === k * 3 && h[4] === k && h[5] === k; return (core5 && h[0] >= k * 4 && h[6] >= k ? 1 : 0) + (core5 && h[6] >= k * 4 && h[0] >= k ? 1 : 0); };
        const finish = (color, len, hist) => { if (color) { addHist(len, hist); len = 0; } len += n; addHist(len, hist); return count(hist); };
        for (let pass = 0; pass < 2; pass++) {
          for (let a = 0; a < n; a++) {
            let color = false; let run = 0; const hist = [0, 0, 0, 0, 0, 0, 0];
            for (let b = 0; b < n; b++) {
              const c = pass ? M[b][a] : M[a][b];
              if (c === color) { run++; if (run === 5) res += 3; else if (run > 5) res++; }
              else { addHist(run, hist); if (!color) res += count(hist) * 40; color = c; run = 1; }
            }
            res += finish(color, run, hist) * 40;
          }
        }
        for (let y = 0; y < n - 1; y++) for (let x = 0; x < n - 1; x++) { const c = M[y][x]; if (c === M[y][x + 1] && c === M[y + 1][x] && c === M[y + 1][x + 1]) res += 3; }
        let dark = 0; M.forEach((row) => row.forEach((c) => { if (c) dark++; }));
        const total = n * n; res += (Math.ceil(Math.abs(dark * 20 - total * 10) / total) - 1) * 10;
        return res;
      }
      const MASKS = [(x, y) => (x + y) % 2 === 0, (x, y) => y % 2 === 0, (x) => x % 3 === 0, (x, y) => (x + y) % 3 === 0,
        (x, y) => (Math.floor(x / 3) + Math.floor(y / 2)) % 2 === 0, (x, y) => (x * y) % 2 + (x * y) % 3 === 0,
        (x, y) => ((x * y) % 2 + (x * y) % 3) % 2 === 0, (x, y) => ((x + y) % 2 + (x * y) % 3) % 2 === 0];
      function encode(text, eclName = 'M') {
        const bytes = Array.from(new TextEncoder().encode(text));
        const e = ECL[eclName][0]; let v = 1;
        for (; v <= 40; v++) if (4 + (v < 10 ? 8 : 16) + bytes.length * 8 <= dataCw(v, e) * 8) break;
        if (v > 40) return null;
        const bits = []; const push = (val, len) => { for (let i = len - 1; i >= 0; i--) bits.push((val >>> i) & 1); };
        push(4, 4); push(bytes.length, v < 10 ? 8 : 16); bytes.forEach((b) => push(b, 8));
        const cap = dataCw(v, e) * 8;
        push(0, Math.min(4, cap - bits.length)); push(0, (8 - (bits.length % 8)) % 8);
        for (let pad = 0xec; bits.length < cap; pad ^= 0xec ^ 0x11) push(pad, 8);
        const data = []; for (let i = 0; i < bits.length; i += 8) { let b = 0; for (let j = 0; j < 8; j++) b = (b << 1) | bits[i + j]; data.push(b); }
        const nb = NB[e][v]; const el = ECC[e][v]; const raw = Math.floor(rawModules(v) / 8); const nShort = nb - (raw % nb); const shortLen = Math.floor(raw / nb);
        const div = divisor(el); const blocks = [];
        for (let i = 0, k = 0; i < nb; i++) { const dat = data.slice(k, k + shortLen - el + (i < nShort ? 0 : 1)); k += dat.length; const ecc = remainder(dat, div); if (i < nShort) dat.push(0); blocks.push(dat.concat(ecc)); }
        const cw = []; for (let i = 0; i < blocks[0].length; i++) blocks.forEach((b, j) => { if (i !== shortLen - el || j >= nShort) cw.push(b[i]); });
        const size = v * 4 + 17; const M = []; const F = [];
        for (let y = 0; y < size; y++) { M.push(new Array(size).fill(false)); F.push(new Array(size).fill(false)); }
        const setF = (x, y, d) => { M[y][x] = d; F[y][x] = true; };
        for (let i = 0; i < size; i++) { setF(6, i, i % 2 === 0); setF(i, 6, i % 2 === 0); }
        const finder = (cx, cy) => { for (let dy = -4; dy <= 4; dy++) for (let dx = -4; dx <= 4; dx++) { const d = Math.max(Math.abs(dx), Math.abs(dy)); const x = cx + dx; const y = cy + dy; if (x >= 0 && x < size && y >= 0 && y < size) setF(x, y, d !== 2 && d !== 4); } };
        finder(3, 3); finder(size - 4, 3); finder(3, size - 4);
        const al = [];
        if (v > 1) { const n = Math.floor(v / 7) + 2; const step = v === 32 ? 26 : Math.ceil((v * 4 + 4) / (n * 2 - 2)) * 2; al.push(6); for (let p = size - 7; al.length < n; p -= step) al.splice(1, 0, p); }
        al.forEach((ay, i) => al.forEach((ax, j) => {
          if ((i === 0 && j === 0) || (i === 0 && j === al.length - 1) || (i === al.length - 1 && j === 0)) return;
          for (let dy = -2; dy <= 2; dy++) for (let dx = -2; dx <= 2; dx++) setF(ax + dx, ay + dy, Math.max(Math.abs(dx), Math.abs(dy)) !== 1);
        }));
        const format = (mask) => {
          const d5 = (ECL[eclName][1] << 3) | mask; let rem = d5;
          for (let i = 0; i < 10; i++) rem = (rem << 1) ^ ((rem >>> 9) * 0x537);
          const b = ((d5 << 10) | rem) ^ 0x5412; const bit = (i) => ((b >>> i) & 1) === 1;
          for (let i = 0; i <= 5; i++) setF(8, i, bit(i));
          setF(8, 7, bit(6)); setF(8, 8, bit(7)); setF(7, 8, bit(8));
          for (let i = 9; i < 15; i++) setF(14 - i, 8, bit(i));
          for (let i = 0; i < 8; i++) setF(size - 1 - i, 8, bit(i));
          for (let i = 8; i < 15; i++) setF(8, size - 15 + i, bit(i));
          setF(8, size - 8, true);
          return b;
        };
        format(0);
        if (v >= 7) {
          let rem = v; for (let i = 0; i < 12; i++) rem = (rem << 1) ^ ((rem >>> 11) * 0x1f25);
          const b = (v << 12) | rem;
          for (let i = 0; i < 18; i++) { const d = ((b >>> i) & 1) === 1; const a = size - 11 + (i % 3); const c = Math.floor(i / 3); setF(a, c, d); setF(c, a, d); }
        }
        let placed = 0;
        for (let right = size - 1; right >= 1; right -= 2) {
          if (right === 6) right = 5;
          for (let vert = 0; vert < size; vert++) {
            for (let j = 0; j < 2; j++) {
              const x = right - j; const up = ((right + 1) & 2) === 0; const y = up ? size - 1 - vert : vert;
              if (!F[y][x] && placed < cw.length * 8) { M[y][x] = ((cw[placed >>> 3] >>> (7 - (placed & 7))) & 1) === 1; placed++; }
            }
          }
        }
        const applyMask = (m) => { for (let y = 0; y < size; y++) for (let x = 0; x < size; x++) if (!F[y][x] && MASKS[m](x, y)) M[y][x] = !M[y][x]; };
        let best = 0; let bestP = Infinity;
        for (let m = 0; m < 8; m++) { applyMask(m); format(m); const p = penalty(M, size); if (p < bestP) { bestP = p; best = m; } applyMask(m); }
        applyMask(best); const formatBits = format(best);
        return { size, modules: M, version: v, mask: best, ecl: eclName, formatBits, codewords: cw.length };
      }
      return { encode, remainder, divisor };
    })();

    return { b32encode, b32decode, group, hasCrypto, sha256hex, randomBytes, hotp, totp, verifyTotp, selfTest, parseOtpauth, buildOtpauth, qr: QR.encode, rs: QR };
  })();

  window.SiteSafety = Object.assign(window.SiteSafety || {}, { core });
  const Site = window.Site;
  if (!Site || typeof document === 'undefined') return;

  const { h, ic, $, $$ } = Site;
  const root = document.documentElement;
  const page = Site.page || document.body.dataset.page || '';
  const still = () => root.classList.contains('still') || matchMedia('(prefers-reduced-motion: reduce)').matches;
  const store = {
    get(k, d) { try { const v = localStorage.getItem(k); return v == null ? d : JSON.parse(v); } catch { return d; } },
    set(k, v) { try { localStorage.setItem(k, JSON.stringify(v)); return true; } catch { return false; } },
  };
  const say = (id, vars) => Site.say(id, vars);
  const notify = (id, vars, icon) => Site.notify(id, vars, icon);
  const rid = () => Array.from(crypto.getRandomValues(new Uint8Array(6)), (b) => b.toString(16).padStart(2, '0')).join('');
  const clip = (s, n = 48) => { const t = String(s || '').replace(/\s+/g, ' ').trim(); return t.length > n ? `${t.slice(0, n - 1)}…` : t; };
  const copyText = (s) => (navigator.clipboard ? navigator.clipboard.writeText(s) : Promise.reject()).then(() => notify('copied')).catch(() => notify('copy.fail', {}, 'warning'));
  function download(name, text, type = 'application/json') {
    const a = h('a', { href: URL.createObjectURL(new Blob([text], { type })), download: name }); document.body.append(a); a.click();
    setTimeout(() => { URL.revokeObjectURL(a.href); a.remove(); }, 500);
  }
  const fmtWait = (ms) => { const s = Math.max(0, Math.ceil(ms / 1000)); return s >= 60 ? `${Math.floor(s / 60)} min ${String(s % 60).padStart(2, '0')} s` : `${s} s`; };
  // Explanation keys: any [data-explain] element on a page gets an info key that opens its explanation.
  function explainKey(text, label) {
    const box = h('div.explain', { hidden: true }, text);
    const key = h('button.infokey', { type: 'button', 'aria-label': `What ${label || 'this'} does`, 'aria-expanded': 'false', onclick: () => { box.hidden = !box.hidden; key.setAttribute('aria-expanded', String(!box.hidden)); } }, ic('info', 14));
    return [key, box];
  }
  function wireExplains(scope = document) {
    $$('[data-explain]:not([data-explained])', scope).forEach((el) => {
      el.setAttribute('data-explained', '');
      const [key, box] = explainKey(el.dataset.explain, el.dataset.explainLabel || clip(el.textContent, 30));
      el.append(' ', key); el.after(box);
    });
  }

  // =====================================================================================
  // Messages: five funny levels per language, the facts identical at every level
  // =====================================================================================
  const M = (id, en, yue) => Site.message(id, { en, yue });
  M('copy.fail', ['Copy failed. Select the text and copy it yourself.', 'Copy failed. Select the text and copy it yourself.', 'Copy failed. Select it and copy it by hand.', 'The clipboard said no. Select it and copy it by hand.', 'Clipboard on strike! Select the text and copy it yourself.'],
    ['複製唔到，請自己揀字複製。', '複製唔到，請自己揀字再複製。', '複製失敗，自己揀起佢再複製啦。', '剪貼簿話唔得，自己揀字複製啦。', '剪貼簿罷工！自己揀字複製啦。']);
  M('gate.cancel', ['Cancelled. Nothing was changed.', 'Cancelled. Nothing was changed.', 'Emergency exit used. Nothing was changed.', 'Emergency exit pulled. Nothing was changed. The control room exhales.', 'EMERGENCY EXIT! Nothing was changed. Everyone back to their tea.'],
    ['已取消，乜都冇改。', '已取消，乜都冇改到。', '用咗緊急出口，乜都冇改。', '拉咗緊急出口，乜都冇改，控制室鬆一口氣。', '緊急出口！乜都冇改，大家返去飲茶。']);
  M('gate.keys', ['Turn both keys to continue.', 'Turn both keys to continue.', 'Turn both keys. Each one on its own.', 'Turn both keys. Two keys, because one is too easy.', 'Turn BOTH keys! Like a movie, minus the sweating.'],
    ['扭兩條鎖匙先可以繼續。', '請扭兩條鎖匙先繼續。', '兩條鎖匙都要扭，一條一條嚟。', '兩條鎖匙都要扭，一條太易喇。', '兩條鎖匙都要扭！好似拍戲咁，不過唔使出汗。']);
  M('gate.word', ['Type {word} to unlock the slider.', 'Type {word} to unlock the slider.', 'Now type {word}. Then the slider wakes up.', 'Type {word}, letter by letter. The slider is waiting.', 'Spell it out: {word}! The slider is tapping its foot.'],
    ['輸入 {word} 先可以用滑桿。', '請輸入 {word} 解鎖滑桿。', '而家輸入 {word}，滑桿就會醒。', '一個一個字母輸入 {word}，滑桿等緊。', '串出嚟：{word}！滑桿等到踩腳喇。']);
  M('gate.slide', ['Slide all the way to arm.', 'Slide all the way to the end to arm.', 'Slide it all the way. Half way does nothing.', 'All the way to the end. Half way snaps back.', 'Slide it ALL the way! Half measures snap right back.'],
    ['將滑桿推到盡頭上膛。', '將滑桿推到盡頭先上膛。', '推到盡，推一半冇用。', '推到盡頭，推一半會彈返轉頭。', '推到盡呀！推一半即刻彈返。']);
  M('gate.snap', ['Not all the way. The slider went back to the start.', 'Not all the way. The slider went back to the start.', 'Not quite. The slider snapped back to the start.', 'So close. The slider snapped back to the start.', 'Almost! The slider sprang back to the start like a rubber band.'],
    ['未推到盡，滑桿返咗去起點。', '未推到盡，滑桿已返去起點。', '差少少，滑桿彈返去起點。', '好接近，滑桿彈返去起點。', '差啲啲！滑桿好似橡筋咁彈返起點。']);
  M('gate.hold', ['Hold the button until the ring is full.', 'Hold the button until the ring is full.', 'Now hold the button until the ring fills.', 'Hold it. Keep holding. Until the ring is full.', 'HOLD it! Do not let go until the ring is full!'],
    ['撳住個掣直到個圈滿晒。', '請撳住個掣，直到個圈滿晒。', '而家撳住個掣，等個圈滿。', '撳住，繼續撳，直到個圈滿晒。', '撳實佢！個圈未滿唔好放手！']);
  M('gate.armed', ['Confirmed. Going ahead.', 'Confirmed. Going ahead.', 'Both keys turned and armed. Going ahead.', 'Both keys, full slider. The big lever is pulled.', 'AUTHORIZED! Both keys, full slider. Going ahead.'],
    ['已確認，而家進行。', '已確認，而家進行。', '兩條鎖匙都扭咗，已上膛，而家進行。', '兩條鎖匙加滑桿，大掣拉落去喇。', '授權完成！兩條鎖匙加滑桿，而家進行。']);
  M('reset.kept', ['{n} locked settings kept their values.', '{n} locked settings kept their values.', '{n} locked settings kept their values. Locks win.', '{n} locked settings kept their values. They refused to be reset.', '{n} locked settings kept their values! Locked means locked.'],
    ['{n} 個上咗鎖嘅設定保持原值。', '{n} 個上咗鎖嘅設定保持原值。', '{n} 個上咗鎖嘅設定保持原值，鎖贏。', '{n} 個上咗鎖嘅設定保持原值，佢哋唔肯還原。', '{n} 個上咗鎖嘅設定保持原值！鎖咗就係鎖咗。']);
  M('lock.made', ['Locked: {name}. This is a toy lock, not security.', 'Locked: {name}. This is a toy lock, not security.', 'Locked: {name}. A toy lock, just for fun, not security.', 'Locked: {name}. A toy padlock, just for fun. Not security.', 'LOCKED: {name}! A toy padlock for fun, not security.'],
    ['已鎖：{name}。呢個係玩具鎖，唔係保安。', '已鎖：{name}。玩具鎖嚟，唔係保安。', '已鎖：{name}。玩具鎖，求個開心，唔係保安。', '已鎖：{name}。玩具掛鎖，玩吓啫，唔係保安。', '鎖咗：{name}！玩具掛鎖，玩嘢啫，唔係保安。']);
  M('lock.refused', ['{name} is locked. Unlock it first.', '{name} is locked. Unlock it first.', '{name} is locked. Unlock it first, then try again.', '{name} is locked tight. Unlock it first.', '{name} is LOCKED! Unlock it first, no sneaking round.'],
    ['{name} 上咗鎖，請先解鎖。', '{name} 上咗鎖，請先解鎖。', '{name} 上咗鎖，先解鎖再試。', '{name} 鎖得好實，請先解鎖。', '{name} 鎖咗！先解鎖，唔好兜路。']);
  M('lock.unlocked', ['Unlocked: {name}, {until}.', 'Unlocked: {name}, {until}.', 'Unlocked: {name}, {until}. Welcome back.', 'Unlocked: {name}, {until}. The padlock clicks open.', 'UNLOCKED: {name}, {until}! Click goes the padlock.'],
    ['已解鎖：{name}，{until}。', '已解鎖：{name}，{until}。', '已解鎖：{name}，{until}。歡迎返嚟。', '已解鎖：{name}，{until}。掛鎖咔一聲開咗。', '解鎖晒：{name}，{until}！掛鎖咔一聲。']);
  M('lock.wrong', ['That did not match. {left} tries left. Clearing this site\'s storage removes every lock.', 'That did not match. {left} tries left. Clearing this site\'s storage removes every lock.', 'Not a match. {left} tries left. Forgot it? Clearing this site\'s storage removes every lock.', 'Nope, not a match. {left} tries left. Forgot it? Clearing this site\'s storage removes every lock.', 'WRONG! {left} tries left. Forgot it? Clearing this site\'s storage removes every lock.'],
    ['唔啱。仲有 {left} 次機會。清除本網站儲存資料會移除所有鎖。', '唔啱。仲有 {left} 次。清除本網站儲存資料會移除所有鎖。', '唔夾。仲有 {left} 次。唔記得？清除本網站儲存資料會移除所有鎖。', '唔係呢個喎。仲有 {left} 次。唔記得？清除本網站儲存資料會移除所有鎖。', '錯咗！仲有 {left} 次。唔記得？清除本網站儲存資料會移除所有鎖。']);
  M('lock.wait', ['Too many tries. Wait {time}. Clearing this site\'s storage removes every lock.', 'Too many tries. Wait {time}. Clearing this site\'s storage removes every lock.', 'Too many tries. Wait {time}, or play the unlock ladder. Clearing this site\'s storage removes every lock.', 'Too many tries. Time out for {time}, or play the unlock ladder. Clearing this site\'s storage removes every lock.', 'TOO MANY TRIES! Sit tight for {time}, or play the unlock ladder. Clearing this site\'s storage removes every lock.'],
    ['試太多次。請等 {time}。清除本網站儲存資料會移除所有鎖。', '試太多次。請等 {time}。清除本網站儲存資料會移除所有鎖。', '試太多次。等 {time}，或者玩解鎖階梯。清除本網站儲存資料會移除所有鎖。', '試太多次。休息 {time}，或者玩解鎖階梯。清除本網站儲存資料會移除所有鎖。', '試太多次喇！坐定 {time}，或者玩解鎖階梯。清除本網站儲存資料會移除所有鎖。']);
  M('lock.relocked', ['Locked again: {name}.', 'Locked again: {name}.', 'Locked again: {name}. Back behind the padlock.', 'Locked again: {name}. Padlock snapped shut.', 'RE-LOCKED: {name}! The padlock is back on duty.'],
    ['已重新上鎖：{name}。', '已重新上鎖：{name}。', '已重新上鎖：{name}，返返去掛鎖後面。', '已重新上鎖：{name}，掛鎖啪一聲鎖返。', '鎖返晒：{name}！掛鎖返工喇。']);
  M('lock.removed', ['Lock removed: {name}.', 'Lock removed: {name}.', 'Lock removed: {name}. It is free again.', 'Lock removed: {name}. The padlock retired.', 'Lock REMOVED: {name}! The padlock has retired.'],
    ['已移除鎖：{name}。', '已移除鎖：{name}。', '已移除鎖：{name}，自由返喇。', '已移除鎖：{name}，掛鎖退休。', '鎖移除晒：{name}！掛鎖榮休。']);
  M('lock.allremoved', ['All {n} locks removed.', 'All {n} locks removed.', 'All {n} locks removed. Every padlock is gone.', 'All {n} locks removed. The padlock drawer is empty.', 'ALL {n} locks removed! Not a padlock left standing.'],
    ['已移除全部 {n} 個鎖。', '已移除全部 {n} 個鎖。', '已移除全部 {n} 個鎖，一個掛鎖都冇晒。', '已移除全部 {n} 個鎖，掛鎖櫃空晒。', '全部 {n} 個鎖移除晒！一個都唔剩。']);
  M('lock.valuekept', ['{name} is locked, so it kept its value.', '{name} is locked, so it kept its value.', '{name} is locked, so it kept its value. Unlock it to change it.', '{name} is locked and would not budge. Unlock it to change it.', '{name} is LOCKED and refused to move! Unlock it to change it.'],
    ['{name} 上咗鎖，所以保持原值。', '{name} 上咗鎖，所以保持原值。', '{name} 上咗鎖，保持原值。解鎖先改得。', '{name} 鎖咗，郁都唔郁。解鎖先改得。', '{name} 鎖咗，拒絕郁！解鎖先改得。']);
  M('lock.badpin', ['The PIN must be 4 to 12 digits, typed the same twice.', 'The PIN must be 4 to 12 digits, typed the same twice.', 'The PIN needs 4 to 12 digits, the same both times.', 'The PIN needs 4 to 12 digits, typed the same twice. No letters.', 'PIN rules: 4 to 12 digits, typed the same twice. Digits only!'],
    ['PIN 要 4 至 12 位數字，兩次要一樣。', 'PIN 要 4 至 12 位數字，兩次輸入要一樣。', 'PIN 要 4 至 12 位數字，兩次一樣。', 'PIN 要 4 至 12 位數字，兩次一樣，唔好有字母。', 'PIN 規矩：4 至 12 位數字，兩次一樣，淨係數字！']);
  M('lock.badpass', ['The password must be at least 4 characters, typed the same twice.', 'The password must be at least 4 characters, typed the same twice.', 'The password needs at least 4 characters, the same both times.', 'The password needs 4 characters or more, typed the same twice.', 'Password rules: 4 characters or more, typed the same twice!'],
    ['密碼最少 4 個字元，兩次要一樣。', '密碼最少要 4 個字元，兩次輸入要一樣。', '密碼最少 4 個字元，兩次一樣。', '密碼要 4 個字元或以上，兩次一樣。', '密碼規矩：4 個字元或以上，兩次一樣！']);
  M('lock.needpair', ['Type the current code from your authenticator first.', 'Type the current code from your authenticator first.', 'Pair it first: type the current code from your authenticator.', 'Pair it first. Type the code your authenticator shows right now.', 'Pair it FIRST! Type the code your authenticator shows right now.'],
    ['請先輸入驗證器而家顯示嘅碼。', '請先輸入驗證器而家嘅碼。', '先配對：輸入驗證器而家嘅碼。', '先配對，輸入驗證器而家顯示嘅碼。', '先配對呀！輸入驗證器而家顯示嘅碼。']);
  M('lock.needok', ['Tick the box saying this is a toy lock first.', 'Tick the box saying this is a toy lock first.', 'Tick the toy-lock box first. It is a toy, not security.', 'Tick the toy-lock box first. Honesty before padlocks.', 'Tick the toy-lock box FIRST! Honesty before padlocks.'],
    ['請先剔選「呢個係玩具鎖」。', '請先剔選玩具鎖嘅格。', '先剔玩具鎖個格，係玩具，唔係保安。', '先剔玩具鎖個格，老實先，掛鎖後。', '先剔玩具鎖個格呀！老實先，掛鎖後。']);
  M('lock.whole', ['The whole page cannot be locked. Pick a smaller part.', 'The whole page cannot be locked. Pick a smaller part.', 'The whole page cannot be locked, or the unlock key would be locked too.', 'The whole page cannot be locked. The unlock key would be stuck inside.', 'Nope, not the whole page! The unlock key would be locked inside.'],
    ['唔可以鎖成版，請揀細啲嘅部分。', '唔可以鎖成個網頁，請揀細啲嘅部分。', '唔可以鎖成版，否則解鎖掣都會鎖埋。', '唔可以鎖成版，解鎖掣會困咗喺入面。', '唔得鎖成版！解鎖掣會困喺入面。']);
  M('ladder.win', ['Wait cleared. You still need the right answer to unlock.', 'Wait cleared. You still need the right answer to unlock.', 'Wait cleared. The lock is still locked: you still need the right answer.', 'Ladder climbed, wait cleared. The lock still wants the right answer.', 'LADDER CLIMBED! The wait is gone, but the lock still wants the right answer.'],
    ['等候已取消。解鎖仍然要正確答案。', '等候已取消，解鎖仍然要正確答案。', '等候清咗，鎖仍然鎖住，仍然要正確答案。', '爬完階梯，唔使等。鎖仍然要正確答案。', '階梯爬完！唔使等喇，不過鎖仍然要正確答案。']);
  M('ladder.budget', ['The unlock ladder is used up for this hour. Only the clock is left.', 'The unlock ladder is used up for this hour. Only the clock is left.', 'The unlock ladder is used up for this hour ({n} of {max}). Only the clock is left.', 'Ladder used up for this hour ({n} of {max}). The clock it is.', 'Ladder ALL used up for this hour ({n} of {max})! Only the clock is left.'],
    ['今個鐘頭嘅解鎖階梯用晒，只可以等。', '今個鐘頭嘅解鎖階梯用晒，只可以等時間。', '今個鐘頭嘅解鎖階梯用晒（{n}/{max}），只可以等。', '今個鐘頭階梯用晒（{n}/{max}），等時間啦。', '今個鐘頭階梯用晒晒（{n}/{max}）！只可以等。']);
  M('ladder.dishwrong', ['Not that one. {left} dishes left before the sums.', 'Not that one. {left} dishes left before the sums.', 'Not that dish. {left} dishes left before the sums.', 'Wrong dish. {left} dishes left before the sums.', 'WRONG dish! {left} dishes left before the sums.'],
    ['唔係呢個。仲有 {left} 碟就到加減數。', '唔係呢個，仲有 {left} 碟就到加減數。', '唔係呢碟，仲有 {left} 碟就到加減數。', '揀錯點心，仲有 {left} 碟就到加減數。', '揀錯點心！仲有 {left} 碟就到加減數。']);
  M('ladder.sumwrong', ['Wrong sum. Next: whack-a-mole.', 'Wrong sum. Next: whack-a-mole.', 'Wrong sum. On to whack-a-mole.', 'Wrong sum. Grab the hammer: whack-a-mole next.', 'WRONG sum! Grab the hammer: whack-a-mole is next.'],
    ['計錯。下一關：打地鼠。', '計錯，下一關：打地鼠。', '計錯，去打地鼠。', '計錯，攞錘仔：下一關打地鼠。', '計錯數！攞錘仔，下一關打地鼠！']);
  M('ladder.molelost', ['Round lost: {hits} of {need} hits. The wait stays.', 'Round lost: {hits} of {need} hits. The wait stays.', 'Round lost: {hits} of {need}. The clock it is, the wait stays.', 'Round lost: {hits} of {need}. The moles win, the wait stays.', 'ROUND LOST: {hits} of {need}! The moles win and the wait stays.'],
    ['輸咗：打中 {hits}/{need}。要繼續等。', '輸咗：打中 {hits}/{need}，要繼續等。', '輸咗：{hits}/{need}，要等時間。', '輸咗：{hits}/{need}，地鼠贏，要繼續等。', '輸咗：{hits}/{need}！地鼠贏晒，要繼續等。']);
  M('ladder.early', ['Too early. The round has not finished yet.', 'Too early. The round has not finished yet.', 'Too early. The round runs its full time.', 'Too early. The round runs its full time, no shortcuts.', 'TOO EARLY! The round runs its full time.'],
    ['太早，呢回合未完。', '太早，呢回合仲未完。', '太早，回合要玩足時間。', '太早，回合要玩足時間，冇捷徑。', '太早喇！回合要玩足時間。']);
  M('ladder.practice', ['Practice finished. Nothing was unlocked or cleared.', 'Practice finished. Nothing was unlocked or cleared.', 'Practice finished. Nothing was unlocked or cleared, it was only practice.', 'Practice over. Nothing unlocked, nothing cleared. Good warm-up.', 'PRACTICE OVER! Nothing unlocked, nothing cleared. Nice warm-up.'],
    ['練習完。冇解鎖，亦冇清除任何嘢。', '練習完，冇解鎖，亦冇清除任何嘢。', '練習完，冇解鎖冇清除，只係練習。', '練習完，冇解鎖冇清除，熱身完成。', '練習完！冇解鎖冇清除，熱身一流。']);
  M('auth.added', ['Added {name} to the authenticator.', 'Added {name} to the authenticator.', 'Added {name}. Codes start now.', 'Added {name}. The code machine is warming up.', 'ADDED {name}! The code machine is humming.'],
    ['已將 {name} 加入驗證器。', '已將 {name} 加入驗證器。', '加咗 {name}，而家開始出碼。', '加咗 {name}，出碼機熱緊身。', '加咗 {name}！出碼機開工喇。']);
  M('auth.removed', ['Removed {n} authenticator entries.', 'Removed {n} authenticator entries.', 'Removed {n} entries from the authenticator.', 'Removed {n} entries. Their codes stopped.', 'REMOVED {n} entries! Their codes went quiet.'],
    ['已移除 {n} 個驗證器項目。', '已移除 {n} 個驗證器項目。', '已從驗證器移除 {n} 個項目。', '移除咗 {n} 個項目，佢哋唔再出碼。', '移除晒 {n} 個項目！佢哋收聲喇。']);
  M('auth.bad', ['That is not a valid secret or otpauth link.', 'That is not a valid secret or otpauth link.', 'That is not a valid secret or otpauth link. Check it and try again.', 'That is not a secret or an otpauth link. Check it and try again.', 'Hmm, not a valid secret or otpauth link! Check it and try again.'],
    ['呢個唔係有效嘅密鑰或 otpauth 連結。', '呢個唔係有效嘅密鑰或 otpauth 連結。', '唔係有效嘅密鑰或 otpauth 連結，檢查吓再試。', '呢個唔係密鑰亦唔係 otpauth 連結，檢查吓再試。', '咦，唔係有效密鑰或 otpauth 連結！檢查吓再試。']);
  M('auth.noscan', ['This browser cannot read QR codes here. Paste the otpauth link or type the secret.', 'This browser cannot read QR codes here. Paste the otpauth link or type the secret.', 'This browser has no QR reader here. Paste the otpauth link or type the secret.', 'This browser cannot read QR codes. Paste the otpauth link or type the secret instead.', 'No QR reader in this browser! Paste the otpauth link or type the secret.'],
    ['呢個瀏覽器喺度讀唔到 QR 碼，請貼上 otpauth 連結或者輸入密鑰。', '呢個瀏覽器讀唔到 QR 碼，請貼上 otpauth 連結或輸入密鑰。', '呢個瀏覽器冇 QR 讀取器，請貼連結或輸入密鑰。', '呢個瀏覽器讀唔到 QR 碼，改為貼連結或輸入密鑰啦。', '呢個瀏覽器冇 QR 讀取器！貼連結或輸入密鑰啦。']);
  M('auth.noqr', ['No QR code was found in that picture.', 'No QR code was found in that picture.', 'No QR code found in that picture. Try a sharper one.', 'No QR code in that picture. Try a sharper, closer one.', 'No QR code spotted in that picture! Try a sharper one.'],
    ['張相入面搵唔到 QR 碼。', '張相入面搵唔到 QR 碼。', '張相搵唔到 QR 碼，試清啲嗰張。', '張相冇 QR 碼，試吓影近啲清啲。', '張相搵唔到 QR 碼！試清啲嗰張。']);
  M('auth.skew', ['This device\'s clock is {secs} seconds off. Codes may be refused.', 'This device\'s clock is {secs} seconds off. Codes may be refused.', 'This device\'s clock is {secs} seconds off. Codes may be refused until you fix it.', 'Your clock is {secs} seconds off. Codes may be refused until you fix it.', 'Clock trouble: {secs} seconds off! Codes may be refused until you fix it.'],
    ['呢部機嘅時鐘差咗 {secs} 秒，啲碼可能會被拒絕。', '呢部機嘅時鐘差咗 {secs} 秒，啲碼可能會被拒。', '呢部機時鐘差咗 {secs} 秒，未校好之前啲碼可能會被拒。', '你個鐘差咗 {secs} 秒，未校好啲碼可能會被拒。', '時鐘出事：差咗 {secs} 秒！未校好啲碼可能會被拒。']);
  M('auth.clockok', ['This device\'s clock is within {secs} seconds. Codes are fine.', 'This device\'s clock is within {secs} seconds. Codes are fine.', 'This device\'s clock is within {secs} seconds. Codes will work.', 'Clock checked: within {secs} seconds. Codes will work.', 'Clock is spot on, within {secs} seconds! Codes will work.'],
    ['呢部機時鐘相差 {secs} 秒以內，啲碼冇問題。', '呢部機時鐘相差 {secs} 秒以內，碼冇問題。', '時鐘相差 {secs} 秒以內，碼用得。', '時鐘檢查好：{secs} 秒以內，碼用得。', '時鐘好準，{secs} 秒以內！碼用得。']);
  M('auth.clockfail', ['The clock could not be checked right now.', 'The clock could not be checked right now.', 'The clock could not be checked right now. Try again later.', 'No reply to compare the clock with. Try again later.', 'Clock check got no answer! Try again later.'],
    ['暫時檢查唔到時鐘。', '暫時檢查唔到時鐘。', '暫時檢查唔到時鐘，遲啲再試。', '冇回應可以對時，遲啲再試。', '對時冇人應！遲啲再試。']);
  M('auth.export', ['Exported {n} entries without their secrets.', 'Exported {n} entries without their secrets.', 'Exported {n} entries. Secrets were left out on purpose.', 'Exported {n} entries, secrets left out on purpose.', 'EXPORTED {n} entries! Secrets left out on purpose.'],
    ['已匯出 {n} 個項目，不包密鑰。', '已匯出 {n} 個項目，不包括密鑰。', '已匯出 {n} 個項目，刻意唔包密鑰。', '匯出咗 {n} 個項目，密鑰刻意留低。', '匯出晒 {n} 個項目！密鑰刻意唔帶。']);
  M('auth.exportsecrets', ['Exported {n} entries with their secrets in plain text.', 'Exported {n} entries with their secrets in plain text.', 'Exported {n} entries with secrets in plain text. Keep that file safe.', 'Exported {n} entries with secrets in plain text. Guard that file.', 'EXPORTED {n} entries WITH secrets in plain text! Guard that file.'],
    ['已匯出 {n} 個項目，包括明文密鑰。', '已匯出 {n} 個項目，包括明文密鑰。', '已匯出 {n} 個項目連明文密鑰，個檔案要小心保管。', '匯出咗 {n} 個項目連明文密鑰，好好看守個檔案。', '匯出晒 {n} 個項目連明文密鑰！好好看守個檔案。']);
  M('auth.pairok', ['Code matched. Paired.', 'Code matched. Paired.', 'Code matched. The pairing works.', 'Code matched. Phone and site agree.', 'CODE MATCHED! Phone and site are in sync.'],
    ['碼啱，配對完成。', '碼啱，配對完成。', '碼啱，配對成功。', '碼啱，手機同網站意見一致。', '碼啱晒！手機同網站同步。']);
  M('auth.pairbad', ['That code did not match. Check the clock and type the current code.', 'That code did not match. Check the clock and type the current code.', 'That code did not match. Check the clock, then type the current code.', 'No match. Check the clock, then type the code showing right now.', 'NO MATCH! Check the clock, then type the code showing right now.'],
    ['碼唔啱，檢查時鐘再輸入而家嘅碼。', '碼唔啱，請檢查時鐘再輸入而家嘅碼。', '碼唔啱，檢查時鐘再輸入而家嘅碼。', '唔夾，檢查時鐘，再輸入而家顯示嘅碼。', '唔夾呀！檢查時鐘，再輸入而家顯示嘅碼。']);
  M('auth.nocrypto', ['This browser has no Web Crypto on this page, so codes cannot be made.', 'This browser has no Web Crypto on this page, so codes cannot be made.', 'No Web Crypto on this page, so codes cannot be made. Open the site over https.', 'No Web Crypto here, so no codes. Open the site over https.', 'No Web Crypto, no codes! Open the site over https.'],
    ['呢個瀏覽器喺呢版冇 Web Crypto，整唔到碼。', '呢版冇 Web Crypto，整唔到碼。', '呢版冇 Web Crypto，整唔到碼，請用 https 開。', '呢度冇 Web Crypto，冇碼出，請用 https 開。', '冇 Web Crypto 就冇碼！請用 https 開。']);
  M('auth.grouped', ['Moved {n} entries to {group}.', 'Moved {n} entries to {group}.', 'Moved {n} entries to the {group} group.', 'Moved {n} entries to {group}. Tidy.', 'MOVED {n} entries to {group}! So tidy.'],
    ['已將 {n} 個項目移到 {group}。', '已將 {n} 個項目移到 {group}。', '已將 {n} 個項目移去 {group} 組。', '移咗 {n} 個項目去 {group}，整齊。', '移晒 {n} 個項目去 {group}！好整齊。']);
  M('qr.ready', ['Phone link ready. Scan the code with your phone.', 'Phone link ready. Scan the code with your phone.', 'Phone link ready. Point your phone camera at the code.', 'Phone link ready. Point your phone camera at the squares.', 'PHONE LINK READY! Point your phone camera at the squares.'],
    ['手機連結準備好，用手機掃描個碼。', '手機連結準備好，用手機掃描個碼。', '手機連結準備好，用手機鏡頭對住個碼。', '手機連結準備好，用手機鏡頭對住啲格仔。', '手機連結準備好！用手機鏡頭對住啲格仔。']);
  M('qr.applied', ['Settings from the link applied.', 'Settings from the link applied.', 'Settings from the link applied to this browser.', 'Settings from the link moved in and unpacked.', 'SETTINGS APPLIED! They moved in and unpacked.'],
    ['已套用連結入面嘅設定。', '已套用連結入面嘅設定。', '已將連結嘅設定套用到呢個瀏覽器。', '連結嘅設定搬咗入嚟，執好晒。', '設定套用晒！搬入嚟執好晒。']);
  M('qr.bad', ['That settings link could not be read.', 'That settings link could not be read.', 'That settings link could not be read. Nothing was changed.', 'That settings link is garbled. Nothing was changed.', 'Garbled settings link! Nothing was changed.'],
    ['讀唔到呢條設定連結。', '讀唔到呢條設定連結。', '讀唔到呢條設定連結，乜都冇改。', '呢條設定連結亂咗，乜都冇改。', '設定連結亂晒！乜都冇改。']);
  M('ticket.saved', ['Draft {num} saved in this browser.', 'Draft {num} saved in this browser.', 'Draft {num} saved in this browser. Nobody else can see it.', 'Draft {num} filed in this browser. Nobody else can see it.', 'Draft {num} FILED in this browser! Nobody else can see it.'],
    ['草稿 {num} 已儲存喺呢個瀏覽器。', '草稿 {num} 已儲存喺呢個瀏覽器。', '草稿 {num} 已儲存喺呢個瀏覽器，冇其他人睇到。', '草稿 {num} 已歸檔喺呢個瀏覽器，冇其他人睇到。', '草稿 {num} 歸檔晒喺呢個瀏覽器！冇其他人睇到。']);
  M('ticket.deleted', ['{n} drafts deleted.', '{n} drafts deleted.', '{n} drafts deleted from this browser.', '{n} drafts shredded in this browser.', '{n} drafts SHREDDED in this browser!'],
    ['已刪除 {n} 份草稿。', '已刪除 {n} 份草稿。', '已從呢個瀏覽器刪除 {n} 份草稿。', '喺呢個瀏覽器碎咗 {n} 份草稿。', '喺呢個瀏覽器碎晒 {n} 份草稿！']);
  M('ticket.status', ['{num} is now {status}.', '{num} is now {status}.', '{num} moved to {status}.', '{num} moved to {status}. Progress, of a kind.', '{num} is now {status}! Progress, sort of.'],
    ['{num} 而家係 {status}。', '{num} 而家係 {status}。', '{num} 轉咗做 {status}。', '{num} 轉咗做 {status}，算係有進展。', '{num} 而家係 {status}！算係有進展啦。']);
  M('ticket.opened', ['GitHub opened in a new tab. Nothing is sent until you press Submit there.', 'GitHub opened in a new tab. Nothing is sent until you press Submit there.', 'GitHub opened in a new tab. Nothing is sent until you press Submit there yourself.', 'GitHub is open in a new tab. Nothing goes anywhere until you press Submit there.', 'GitHub is open in a new tab! Nothing goes anywhere until you press Submit there.'],
    ['已喺新分頁開 GitHub。你喺嗰度撳提交之前乜都唔會送出。', '已喺新分頁開 GitHub，你撳提交之前乜都唔會送出。', '已喺新分頁開 GitHub，要你自己撳提交先會送出。', 'GitHub 喺新分頁開咗，你撳提交之前乜都唔會出去。', 'GitHub 開咗新分頁！你撳提交之前乜都唔會出去。']);
  M('ticket.need', ['Give the ticket a title first.', 'Give the ticket a title first.', 'Give the ticket a title first. One line is enough.', 'Give the ticket a title first. One line will do.', 'A title FIRST! One line will do.'],
    ['請先畀張單一個標題。', '請先畀張單一個標題。', '請先寫標題，一行就夠。', '先寫標題，一行就得。', '標題先呀！一行就得。']);
  M('ticket.export', ['Exported {n} drafts.', 'Exported {n} drafts.', 'Exported {n} drafts as a file.', 'Exported {n} drafts. Paperwork complete.', 'EXPORTED {n} drafts! Paperwork complete.'],
    ['已匯出 {n} 份草稿。', '已匯出 {n} 份草稿。', '已將 {n} 份草稿匯出做檔案。', '匯出咗 {n} 份草稿，文件工作完成。', '匯出晒 {n} 份草稿！文件工作完成。']);
  M('store.cleared', ['Cleared {key}.', 'Cleared {key} from this browser.', 'Cleared {key} from this browser.', 'Cleared {key}. That drawer is empty now.', 'CLEARED {key}! That drawer is empty.'],
    ['已清除 {key}。', '已從呢個瀏覽器清除 {key}。', '已從呢個瀏覽器清除 {key}。', '清咗 {key}，個櫃桶空晒。', '清晒 {key}！個櫃桶空晒。']);
  M('store.allcleared', ['Cleared {n} items this site stored. The page reloads now.', 'Cleared {n} items this site stored. The page reloads now.', 'Cleared {n} items this site stored. Reloading the page.', 'Cleared all {n} items this site stored. Fresh start, reloading.', 'CLEARED all {n} items! Fresh start, reloading.'],
    ['已清除本網站儲存嘅 {n} 項，而家重新載入。', '已清除本網站儲存嘅 {n} 項，而家重新載入。', '已清除本網站儲存嘅 {n} 項，重新載入緊。', '清晒本網站儲存嘅 {n} 項，重新開始，載入緊。', '清晒 {n} 項！重新開始，載入緊。']);

  // Labels and page text in Cantonese (Site.t and the page translator use these).
  Site.strings({
    'Emergency exit': '緊急出口', 'Key A': '鎖匙 A', 'Key B': '鎖匙 B', 'Slide to arm': '滑動上膛', 'Hold to confirm': '撳住確認', 'What happens': '會發生乜嘢',
    'Lock this element…': '鎖住呢個元素…', 'Unlock this element…': '解鎖呢個元素…', 'Show every lock': '顯示所有鎖', 'Lock it': '上鎖', 'Cancel': '取消', 'Unlock': '解鎖',
    'Lock again': '重新上鎖', 'Remove': '移除', 'Show': '顯示', 'Element locks': '元素鎖', 'Authenticator': '驗證器', 'Support tickets': '支援工單', 'Unlock all': '全部解鎖',
    'Just this visit': '今次瀏覽', 'For 15 minutes': '15 分鐘', 'Until I lock it again': '直到我再鎖', 'No secret': '冇密碼', 'PIN': 'PIN', 'Password': '密碼',
    'PIN plus password': 'PIN 加密碼', 'Password plus code': '密碼加驗證碼', 'PIN plus code': 'PIN 加驗證碼', 'Password, PIN and code': '密碼、PIN 加驗證碼',
    'Clear': '清除', 'Back': '退格', 'Submit': '提交', 'Play the unlock ladder': '玩解鎖階梯', 'Wider part': '揀大啲', 'Back to what I clicked': '返返我撳嗰個',
    'Show the QR code and secret': '顯示 QR 碼同密鑰', 'Check code': '檢查碼', 'Copy secret': '複製密鑰', 'Copy': '複製', 'Copy link': '複製連結',
    'Support desk': '支援台', 'Write a ticket': '寫工單', 'Drafts in this browser': '呢個瀏覽器嘅草稿', 'Locked out?': '鎖住咗出唔到？', 'Phone link': '手機連結',
    'The unlock ladder': '解鎖階梯', 'Bug report': '錯誤報告', 'Question': '問題', 'Locked out of a lock': '俾鎖鎖住', 'Idea': '建議',
    'Save draft': '儲存草稿', 'Open on GitHub': '喺 GitHub 開', 'Copy as text': '複製做文字', 'Start a new ticket': '開新工單', 'Add a step': '加一步',
    'Title': '標題', 'Expected': '預期', 'Actual': '實際', 'Where': '喺邊度', 'Version': '版本', 'Severity': '嚴重程度', 'Live preview': '即時預覽',
    'Select all': '全選', 'Delete selected': '刪除已選', 'Export': '匯出', 'Export with secrets': '連密鑰匯出', 'Move to group': '移去組別', 'Load': '載入', 'Next status': '下一個狀態',
    'Add entry': '加項目', 'Paste a link': '貼連結', 'Type the secret': '輸入密鑰', 'QR picture': 'QR 圖片', 'Camera': '鏡頭', 'Check this device\'s clock': '檢查呢部機嘅時鐘',
    'Make the phone link': '整手機連結', 'Practise the ladder': '練習解鎖階梯', 'Apply these settings': '套用呢啲設定', 'Ignore': '唔理',
    'Steps to reproduce': '重現步驟', 'What you expected': '你預期嘅結果', 'What happened instead': '實際發生咗乜', 'What you tried so far': '你試過咩', 'What you are trying to do': '你想做乜',
    'Your question': '你嘅問題', 'How it would work, step by step': '逐步點運作', 'What it would let you do': '可以俾你做乜', 'What happens today': '而家點樣', 'What you were doing': '你當時做緊乜',
    'What you wanted to unlock': '你想解鎖乜', 'What the lock says now': '個鎖而家顯示乜', 'Saved drafts': '已儲存草稿', 'Codes': '驗證碼', 'How it works': '點運作', 'Practise it': '練習吓',
    'Live preview of the issue': '工單即時預覽', 'What kind of ticket': '工單類型', 'Group': '組別', 'Secret': '密鑰', 'Issuer': '發行者', 'Account': '帳戶', 'Algorithm': '演算法', 'Digits': '位數',
    'Pair an authenticator app': '配對驗證器 app', 'Make a pairing secret': '整配對密鑰', 'Locked out of a toy lock': '俾玩具鎖鎖住', 'Remove every lock now': '即刻移除所有鎖',
    'Pricing': '價錢', 'Forgotten a PIN?': '唔記得 PIN？', 'Forgotten it?': '唔記得？', 'Export list': '匯出清單', 'Remove selected (open ones)': '移除已選（已開嘅）', 'Lock again selected': '重新鎖已選', 'Free. No catch.': '免費，冇陷阱。', 'What this site stores in your browser': '本網站喺你瀏覽器儲存咗乜', 'Refresh': '重新整理', 'Clear everything this site stored': '清除本網站儲存嘅所有嘢',
    'Reset site settings': '還原網站設定', 'Reset settings': '還原設定', 'Locked': '已鎖', 'Open': '已開', 'Lock list': '鎖清單', 'Move settings to a phone': '將設定搬去手機',
    'Nothing on this page is sent anywhere. Drafts stay in this browser and nobody reads them here. The only thing that leaves is a GitHub page you open yourself, and only when you press Open on GitHub.': '呢版乜都唔會送出去。草稿留喺呢個瀏覽器，冇人會喺度睇。唯一離開嘅係你自己撳「喺 GitHub 開」打開嘅 GitHub 頁面。',
    'Ask a question or report a bug': '問問題或者報告錯誤',
    'The app and this website are free and open source under the MIT licence. No ads, no tracking, no paid tier, nothing to buy.': '個 app 同呢個網站係免費開源，用 MIT 授權。冇廣告、冇追蹤、冇收費版、冇嘢要買。',
  });

  // =====================================================================================
  // Super confirmation gate: two keys, then (by severity) a typed word, a full slider and a hold
  // =====================================================================================
  let gateOpen = null;
  function confirmGate(opts = {}) {
    if (gateOpen) return Promise.resolve(false);
    const sev = ['low', 'medium', 'high'].includes(opts.severity) ? opts.severity : 'medium';
    const word = String(opts.word || (sev === 'high' ? 'DELETE' : '')).toUpperCase();
    const needWord = sev === 'high' && !!word;
    const holdMs = sev === 'high' ? 2400 : sev === 'medium' ? 1400 : 0;
    const opener = document.activeElement && document.activeElement !== document.body ? document.activeElement : null;
    const anchor = opts.anchor || opener;
    return new Promise((resolve) => {
      const st = { a: false, b: false, word: !needWord, armed: false, done: false };
      const id = `sfx${rid()}`;
      const live = h('div.sfx-status', { role: 'status', 'aria-live': 'polite' });
      const lamp = (k, label) => h('div', { 'data-l': k }, label);
      const annun = h('div.annun.sfx-annun', lamp('a', 'Key A'), lamp('b', 'Key B'), needWord ? lamp('w', 'Word') : null, lamp('s', 'Armed'), holdMs ? lamp('h', 'Hold') : null, lamp('go', 'Go'));
      const setLamp = (k, on, cls = '') => { const el = $(`[data-l="${k}"]`, annun); if (el) el.className = on ? `on ${cls}` : ''; };
      function keySwitch(name, k) {
        const b = h('button.sfx-key', { type: 'button', 'aria-pressed': 'false', 'aria-label': `${name}: turn to arm`, title: `${name}: press to turn the key` },
          h('span.sfx-keyface', { 'aria-hidden': 'true' }, h('span.sfx-keyhead')), h('span.sfx-keylbl', name));
        b.addEventListener('click', () => {
          if (st.done) return;
          st[k] = !st[k]; b.setAttribute('aria-pressed', String(st[k])); setLamp(k, st[k], 'g'); Site.beep(st[k] ? 760 : 320, 70);
          if (!st[k]) disarm(); update();
        });
        return b;
      }
      const keyA = keySwitch('Key A', 'a'); const keyB = keySwitch('Key B', 'b');
      const wordIn = needWord ? h('input.sfx-word', { type: 'text', autocomplete: 'off', autocapitalize: 'characters', spellcheck: 'false', 'aria-label': `Type ${word} to continue`, placeholder: word,
        oninput: (e) => { st.word = e.target.value.trim().toUpperCase() === word; setLamp('w', st.word, 'g'); if (!st.word) disarm(); update(); } }) : null;
      const pct = h('span.sfx-pct', '000');
      const arm = h('input.sfx-arm', { type: 'range', min: 0, max: 100, step: 1, value: 0, disabled: true, 'aria-label': 'Slide to arm', 'aria-valuetext': '0 percent, not armed' });
      const holdRing = h('span.sfx-ring', { 'aria-hidden': 'true' });
      const hold = holdMs ? h('button.sfx-hold', { type: 'button', disabled: true, 'aria-label': `Hold to confirm for ${holdMs / 1000} seconds` }, holdRing, h('span', 'Hold to confirm')) : null;
      const exit = h('button.btn.tonal.small.sfx-exit', { type: 'button', onclick: () => close(false) }, ic('x', 16), 'Emergency exit');
      const sevSeg = h('div.uh-led.small.amber.sfx-sev', { 'aria-label': `Severity ${sev}` }, h('span', sev === 'low' ? 'SEV LOW' : sev === 'medium' ? 'SEV MED' : 'SEV HIGH'));
      const panel = h(`div.sfx-gate.sev-${sev}`, { role: 'alertdialog', 'aria-modal': 'true', 'aria-labelledby': `${id}t`, 'aria-describedby': `${id}d` },
        h('div.hazard.sfx-haz', { 'aria-hidden': 'true' }),
        h('div.sfx-head', h('div', { id: `${id}t` }, Site.dialogTitle(sev === 'high' ? '☢️' : '⚠️', opts.title || 'Are you sure?')), sevSeg),
        h('div.sfx-what', { id: `${id}d` }, h('div.eyebrow', 'What happens'), h('p', opts.what || 'This cannot be undone.'), opts.detail ? h('p.small.muted', opts.detail) : null),
        annun,
        h('div.sfx-keys', keyA, keyB),
        needWord ? h('label.sfx-wordrow', h('span.small', `Type ${word} to unlock the slider`), wordIn) : null,
        h('div.sfx-armrow', h('div.sfx-track', arm, h('span.sfx-fill', { 'aria-hidden': 'true' }), h('span.sfx-arrows', { 'aria-hidden': 'true' }, '›››  SLIDE TO ARM  ›››')), h('span.uh-led.small.sfx-pctbox', pct)),
        hold ? h('div.sfx-holdrow', hold) : null,
        live,
        h('div.sfx-foot', h('span.small.muted', 'Escape or Emergency exit cancels. Nothing happens until every step is done.'), h('span.grow'), exit));
      const veil = h('div.sfx-veil', { onclick: (e) => { if (e.target === veil) { panel.classList.remove('nudge'); void panel.offsetWidth; panel.classList.add('nudge'); } } }, panel);
      panel.addEventListener('keydown', (e) => { if (e.key !== 'Escape' && e.key !== 'Tab') e.stopPropagation(); });
      document.body.append(veil);
      gateOpen = veil;

      function status(msgId, vars) { live.textContent = say(msgId, vars); }
      function prereq() { return st.a && st.b && st.word; }
      function disarm() { st.armed = false; setLamp('s', false); arm.value = 0; paint(); if (hold) { hold.disabled = true; resetHold(); } }
      function update() {
        arm.disabled = !prereq() || st.done;
        if (!st.a || !st.b) status('gate.keys');
        else if (!st.word) status('gate.word', { word });
        else if (!st.armed) status('gate.slide');
        else if (hold) status('gate.hold');
      }
      function paint() {
        const v = Number(arm.value); panel.style.setProperty('--p', v / 100); pct.textContent = String(v).padStart(3, '0');
        arm.setAttribute('aria-valuetext', `${v} percent${st.armed ? ', armed' : ', not armed'}`);
      }
      let snapT = null;
      function snapBack() {
        if (st.armed || st.done || Number(arm.value) === 0) return;
        status('gate.snap');
        if (still()) { arm.value = 0; paint(); return; }
        clearInterval(snapT); snapT = setInterval(() => { arm.value = Math.max(0, Number(arm.value) - 6); paint(); if (Number(arm.value) === 0) clearInterval(snapT); }, 16);
      }
      arm.addEventListener('input', () => {
        clearInterval(snapT); paint();
        if (Number(arm.value) >= 100 && prereq()) {
          st.armed = true; setLamp('s', true); Site.beep(980, 90); paint();
          if (hold) { hold.disabled = false; update(); hold.focus(); } else complete();
        } else if (st.armed && Number(arm.value) < 100) { st.armed = false; setLamp('s', false); if (hold) { hold.disabled = true; resetHold(); } update(); }
      });
      ['pointerup', 'pointercancel', 'touchend', 'blur'].forEach((ev) => arm.addEventListener(ev, () => setTimeout(snapBack, 0)));
      // Hold to confirm: pointer or keyboard (Space or Enter), released early resets.
      let holdStart = 0; let holdRaf = 0;
      function resetHold() { cancelAnimationFrame(holdRaf); holdStart = 0; panel.style.setProperty('--h', 0); }
      function startHold() {
        if (!hold || hold.disabled || holdStart || st.done) return;
        holdStart = performance.now();
        const step = (t) => { if (!holdStart) return; const k = Math.min(1, (t - holdStart) / holdMs); panel.style.setProperty('--h', k); setLamp('h', k > 0, ''); if (k >= 1) { setLamp('h', true, 'g'); complete(); } else holdRaf = requestAnimationFrame(step); };
        holdRaf = requestAnimationFrame(step);
      }
      function stopHold() { if (!st.done && holdStart) { resetHold(); setLamp('h', false); status('gate.hold'); } }
      if (hold) {
        hold.addEventListener('pointerdown', (e) => { e.preventDefault(); hold.setPointerCapture?.(e.pointerId); startHold(); });
        ['pointerup', 'pointercancel', 'pointerleave'].forEach((ev) => hold.addEventListener(ev, stopHold));
        hold.addEventListener('keydown', (e) => { if ((e.key === ' ' || e.key === 'Enter') && !e.repeat) { e.preventDefault(); startHold(); } });
        hold.addEventListener('keyup', (e) => { if (e.key === ' ' || e.key === 'Enter') stopHold(); });
        hold.addEventListener('click', (e) => e.preventDefault());
      }
      function complete() {
        if (st.done || !(st.a && st.b && st.word && st.armed)) return;
        st.done = true; setLamp('go', true, 'g'); panel.classList.add('ok'); arm.disabled = true; if (hold) hold.disabled = true;
        $('span', sevSeg).textContent = 'AUTHORIZED'; status('gate.armed'); Site.beep(1200, 160);
        setTimeout(() => close(true), still() ? 120 : 900);
      }
      const onKey = (e) => {
        if (!veil.isConnected) return;
        if (e.key === 'Escape') { e.preventDefault(); e.stopImmediatePropagation(); close(false); return; }
        if (e.key === 'Tab') {
          const f = $$('button:not([disabled]),input:not([disabled])', panel).filter((x) => x.offsetParent !== null);
          if (!f.length) return;
          const i = f.indexOf(document.activeElement);
          if (e.shiftKey && (i <= 0)) { e.preventDefault(); f[f.length - 1].focus(); } else if (!e.shiftKey && i === f.length - 1) { e.preventDefault(); f[0].focus(); } else if (i < 0) { e.preventDefault(); f[0].focus(); }
        }
      };
      window.addEventListener('keydown', onKey, true);
      function close(ok) {
        if (!veil.isConnected) return;
        window.removeEventListener('keydown', onKey, true); clearInterval(snapT); resetHold();
        veil.remove(); gateOpen = null;
        if (!ok) notify('gate.cancel', {}, 'shield');
        const back = anchor && anchor.isConnected ? anchor : opener;
        back?.focus?.({ preventScroll: true });
        resolve(!!ok);
      }
      // Anchor beside the control when the screen has room, otherwise centre it.
      const r = anchor && anchor.isConnected ? anchor.getBoundingClientRect() : null;
      if (r && innerWidth >= 900 && r.width) {
        veil.classList.add('anchored');
        const pw = Math.min(460, innerWidth - 24); const ph = panel.offsetHeight;
        let x = r.right + 16; if (x + pw > innerWidth - 12) x = r.left - pw - 16; if (x < 12) x = Math.max(12, (innerWidth - pw) / 2);
        const y = Math.max(12, Math.min(innerHeight - ph - 12, r.top - 40));
        Object.assign(panel.style, { position: 'fixed', left: `${x}px`, top: `${y}px`, width: `${pw}px`, margin: '0' });
      }
      update(); paint(); keyA.focus();
    });
  }
  window.SiteSafety.confirm = confirmGate;

  // The built-in "Reset site settings" button, replaced (same id) so it confirms first.
  function resetAllSettings() {
    const S = Site.S;
    for (const k of Object.keys(S)) delete S[k];
    Object.assign(S, JSON.parse(JSON.stringify(Site.DEFAULTS)));
    Site.save(); Site.apply(); Site.emit('changed'); Site.translate();
  }
  Site.setting({ id: 'reset', cat: 'help', t: 'Reset site settings', d: 'Put every setting on this site back to its default, after a two-key confirmation.',
    explain: 'Clears what this site saved as settings in your browser: theme, accent, motion, layout, sound, language, funny levels and tour progress. Element locks, authenticator entries and support drafts are kept, and a setting whose row is locked keeps its value. You turn two keys, slide to arm and hold the button before anything changes.',
    keys: 'reset defaults clear factory',
    control: () => h('button.btn.tonal.small', { type: 'button', onclick: async (e) => {
      const ok = await confirmGate({ title: 'Reset site settings?', what: 'Every site setting in this browser goes back to its default: theme, accent, motion, layout, sound, language, funny levels and tour progress.', detail: 'Element locks, authenticator entries and support drafts are kept. Locked settings keep their values.', severity: 'medium', anchor: e.currentTarget });
      if (!ok) return;
      resetAllSettings(); Site.closeLayer(); notify('settings.reset');
    } }, ic('history', 16), 'Reset settings') });

  // =====================================================================================
  // Toy element locks
  // =====================================================================================
  const POLICIES = [
    ['none', 'No secret', []], ['pin', 'PIN', ['pin']], ['pass', 'Password', ['pass']], ['pinpass', 'PIN plus password', ['pin', 'pass']],
    ['passtotp', 'Password plus code', ['pass', 'totp']], ['pintotp', 'PIN plus code', ['pin', 'totp']], ['passpintotp', 'Password, PIN and code', ['pass', 'pin', 'totp']]];
  const policyOf = (id) => POLICIES.find((p) => p[0] === id) || POLICIES[0];
  const DURS = [['page', 'Just this visit'], ['15', 'For 15 minutes'], ['manual', 'Until I lock it again']];
  const durName = (d) => ({ page: 'until you leave this page', 15: 'for 15 minutes', manual: 'until you lock it again' })[d] || 'until you leave this page';
  const GLOBAL_SCOPES = '.drawer,.top,footer,.palette,.ctxmenu';
  const OWN_UI = '.sfx-veil,.uhl-pop,.uhl-badges,.uhl-ladder,.toasts,.tourtip,.tourring';
  const TRIES = 5; const REFILL = 3;
  if (!('lockDur' in Site.DEFAULTS)) Site.DEFAULTS.lockDur = 'page';
  if (!('lockDur' in Site.S)) Site.S.lockDur = 'page';

  let locks = store.get('uh-locks', []); if (!Array.isArray(locks)) locks = [];
  const saveLocks = () => store.set('uh-locks', locks);
  const openNow = new Set();
  const sessGet = () => { try { return JSON.parse(sessionStorage.getItem('uh-lock-open') || '{}'); } catch { return {}; } };
  const sessSet = (o) => { try { sessionStorage.setItem('uh-lock-open', JSON.stringify(o)); } catch { /* private mode */ } };
  function isOpen(L) { if (L.open) return true; if (openNow.has(L.id)) return true; const t = sessGet()[L.id]; return !!(t && t > Date.now()); }
  const here = (L) => L.page === '*' || L.page === page;
  const lockById = (id) => locks.find((L) => L.id === id);

  function cssPath(el) {
    const parts = [];
    let n = el;
    while (n && n.nodeType === 1 && n !== document.body && n !== root) {
      if (n.id && !/^sfx|^uhl/.test(n.id)) { parts.unshift(`#${CSS.escape(n.id)}`); break; }
      const tag = n.tagName.toLowerCase(); let i = 1; let s = n;
      while ((s = s.previousElementSibling)) if (s.tagName === n.tagName) i++;
      parts.unshift(`${tag}:nth-of-type(${i})`); n = n.parentElement;
    }
    if (n === document.body) parts.unshift('body');
    return parts.join(' > ');
  }
  function labelOf(el) {
    if (!el) return 'element';
    const a = el.getAttribute('aria-label') || el.getAttribute('title') || el.getAttribute('placeholder');
    const tx = a || (el.closest('.setrow') && $('.t', el.closest('.setrow'))?.firstChild?.textContent) || el.innerText || el.value || '';
    return clip(tx, 40) || el.tagName.toLowerCase();
  }
  function settingFor(el) {
    const row = el.closest('.setrow[id^="set-"]') || el.closest('[data-uh-set]');
    if (!row) return null;
    const id = row.dataset.uhSet || row.id.slice(4);
    return Site.REG.settings.find((x) => x.id === id) || null;
  }
  function pinnable(el) {
    // Only a lock on a settings row (or a control inside one) pins that setting's value.
    const def = settingFor(el); return def && def.key ? def : null;
  }

  // Every setting control is tagged with its setting id, so a live copy in the search window is locked too.
  function tagSettings() {
    for (const def of Site.REG.settings) {
      if (!def.control || def._uhTagged) continue;
      const orig = def.control; def._uhTagged = true;
      def.control = (...a) => { const n = orig(...a); if (n && n.nodeType === 1) n.dataset.uhSet = def.id; return n; };
    }
  }

  // Applying locks: mark elements, snapshot form values, draw badges.
  const snaps = new WeakMap();
  let badgeLayer = null;
  function lockedSettingIds() { return new Set(locks.filter((L) => L.setId && !isOpen(L)).map((L) => L.setId)); }
  function applyLocks() {
    const live = new Map();
    for (const L of locks) {
      if (!here(L) || isOpen(L)) continue;
      let el = null; try { el = document.querySelector(L.path); } catch { el = null; }
      if (el && el !== document.body && el !== root && !el.closest(OWN_UI)) live.set(el, L);
    }
    $$('[data-uh-locked]').forEach((el) => { if (!live.has(el)) { el.removeAttribute('data-uh-locked'); if (el.dataset.uhAria) { el.removeAttribute('aria-disabled'); delete el.dataset.uhAria; } } });
    for (const [el, L] of live) {
      if (el.dataset.uhLocked !== L.id) { el.dataset.uhLocked = L.id; if (!el.hasAttribute('aria-disabled')) { el.setAttribute('aria-disabled', 'true'); el.dataset.uhAria = '1'; } }
      $$('input,select,textarea', el).concat(el.matches('input,select,textarea') ? [el] : []).forEach((f) => { if (!snaps.has(f)) snaps.set(f, { v: f.value, c: f.checked }); });
    }
    const setIds = lockedSettingIds();
    $$('[data-uh-set]').forEach((n) => {
      const on = setIds.has(n.dataset.uhSet);
      n.toggleAttribute('data-uh-setlocked', on);
      const res = n.closest('.palette .res');
      if (res) { let tag = $('.uhl-restag', res); if (on && !tag) res.querySelector('.rt')?.append(h('span.tag.err.uhl-restag', ic('lock', 12), 'Locked')); else if (!on && tag) tag.remove(); }
      if (on) $$('input,select,textarea', n).forEach((f) => { if (!snaps.has(f)) snaps.set(f, { v: f.value, c: f.checked }); });
    });
    drawBadges(live);
  }
  function drawBadges(live) {
    if (!badgeLayer) { badgeLayer = h('div.uhl-badges', { 'aria-hidden': 'false' }); document.body.append(badgeLayer); }
    const want = new Set();
    for (const [el, L] of live) {
      want.add(L.id);
      let b = badgeLayer.querySelector(`[data-for="${L.id}"]`);
      if (!b) { b = h('button.uhl-badge', { type: 'button', 'data-for': L.id, 'aria-label': `Locked: ${L.label}. Open the unlock prompt`, title: 'Locked. Click to unlock.', onclick: () => { const t = document.querySelector(`[data-uh-locked="${L.id}"]`); if (t) unlockPrompt(L, t); } }, ic('lock', 13)); badgeLayer.append(b); }
      b._el = el;
    }
    $$('.uhl-badge', badgeLayer).forEach((b) => { if (!want.has(b.dataset.for)) b.remove(); });
    placeBadges();
  }
  let placing = 0;
  function placeBadges() {
    if (placing || !badgeLayer) return;
    placing = requestAnimationFrame(() => {
      placing = 0;
      $$('.uhl-badge', badgeLayer).forEach((b) => {
        const el = b._el; if (!el || !el.isConnected) { b.hidden = true; return; }
        const r = el.getBoundingClientRect();
        const hiddenEl = (r.width === 0 && r.height === 0) || r.bottom < 0 || r.top > innerHeight;
        const inDrawerClosed = el.closest('.drawer') && !el.closest('.drawer.open');
        b.hidden = hiddenEl || !!inDrawerClosed;
        b.style.left = `${Math.min(innerWidth - 26, Math.max(2, r.right - 12))}px`; b.style.top = `${Math.max(2, r.top - 10)}px`;
        b.classList.toggle('over', !!el.closest('.drawer,.ctxmenu,.palette'));
      });
    });
  }
  addEventListener('scroll', placeBadges, { passive: true, capture: true });
  addEventListener('resize', placeBadges);
  let applyQ = 0;
  const queueApply = () => { if (!applyQ) applyQ = requestAnimationFrame(() => { applyQ = 0; tagSettings(); applyLocks(); }); };
  new MutationObserver((muts) => {
    if (muts.every((m) => m.target.closest && m.target.closest(OWN_UI))) return;
    queueApply();
  }).observe(document.body, { childList: true, subtree: true });

  // Pinned values: a locked settings row keeps its setting's value against every route
  // (shortcuts, menus, the search window, reset).
  let reverting = false; let revertAt = 0;
  function enforcePins() {
    if (reverting) return;
    const S = Site.S; const back = [];
    for (const L of locks) {
      if (!L.setKey || isOpen(L)) continue;
      if (L.pinVal === undefined) { L.pinVal = JSON.parse(JSON.stringify(S[L.setKey] ?? null)); saveLocks(); continue; }
      if (JSON.stringify(S[L.setKey]) !== JSON.stringify(L.pinVal)) { S[L.setKey] = JSON.parse(JSON.stringify(L.pinVal)); back.push(L); }
    }
    if (!back.length) return;
    reverting = true; revertAt = performance.now();
    Site.save(); Site.apply(); Site.emit('changed'); if (back.some((L) => L.setKey === 'lang')) Site.translate();
    reverting = false;
    // Take back any toast the refused change just showed, then say what really happened.
    setTimeout(() => {
      $$('.toasts .toast').forEach((t) => { if (t._at && t._at >= revertAt - 80 && !t.dataset.uhMine) t.remove(); });
      const text = notify('lock.valuekept', { name: back.map((L) => L.label).join(', ') }, 'lock');
      const last = $$('.toasts .toast').pop(); if (last && last.textContent.includes(text.slice(0, 12))) last.dataset.uhMine = '1';
    }, 0);
  }
  Site.on('change', () => enforcePins());
  Site.on('changed', () => enforcePins());
  new MutationObserver((muts) => { for (const m of muts) for (const n of m.addedNodes) if (n.nodeType === 1 && n.classList.contains('toast')) n._at = performance.now(); })
    .observe(document.body, { childList: true, subtree: true });

  // Blocking: every activation route on a locked element is refused before page code sees it.
  function lockOf(node) {
    const el = node && (node.nodeType === 1 ? node : node.parentElement);
    if (!el || !el.closest || el.closest(OWN_UI)) return null;
    const host = el.closest('[data-uh-locked]');
    if (host) { const L = lockById(host.dataset.uhLocked); if (L && !isOpen(L)) return { L, host }; }
    const sc = el.closest('[data-uh-set]');
    if (sc) { const L = locks.find((x) => x.setId === sc.dataset.uhSet && !isOpen(x)); if (L) return { L, host: sc }; }
    return null;
  }
  const PASS_KEYS = new Set(['Tab', 'Escape', 'ContextMenu', 'Shift', 'Control', 'Alt', 'Meta', 'CapsLock']);
  function guard(e) {
    const hit = lockOf(e.target); if (!hit) return;
    if (e.type.startsWith('key')) {
      if (PASS_KEYS.has(e.key) || /^F\d+$/.test(e.key) || e.altKey || ((e.ctrlKey || e.metaKey) && !/^[vxzy]$/i.test(e.key))) return;
      e.preventDefault(); e.stopImmediatePropagation();
      if (e.type === 'keydown' && (e.key === 'Enter' || e.key === ' ') && !e.repeat) unlockPrompt(hit.L, hit.host);
      return;
    }
    if (e.type === 'pointerdown' || e.type === 'mousedown' || e.type === 'pointerup' || e.type === 'mouseup') { if (e.button === 0) e.preventDefault(); return; }
    e.preventDefault(); e.stopImmediatePropagation();
    if (e.type === 'input' || e.type === 'change') { const s = snaps.get(e.target); if (s) { e.target.value = s.v; e.target.checked = s.c; } }
    if (e.type === 'click') unlockPrompt(hit.L, hit.host);
  }
  ['click', 'dblclick', 'auxclick', 'pointerdown', 'pointerup', 'mousedown', 'mouseup', 'keydown', 'keypress', 'keyup', 'beforeinput', 'input', 'change', 'paste', 'cut', 'drop', 'dragstart', 'submit']
    .forEach((t) => addEventListener(t, guard, { capture: true }));

  // ---------- Anchored, non-modal popovers (lock wizard and unlock prompt) ----------
  let pop = null;
  function closePop(focusBack = true) {
    if (!pop) return;
    const p = pop; pop = null; p._cleanup?.(); p.remove();
    $$('.uhl-target').forEach((x) => x.classList.remove('uhl-target'));
    if (focusBack && p._back && p._back.isConnected) p._back.focus?.({ preventScroll: true });
  }
  function openPop(node, target, back) {
    closePop(false);
    pop = node; node._back = back || target; document.body.append(node);
    const place = () => {
      if (!node.isConnected) return;
      const r = target.isConnected ? target.getBoundingClientRect() : { left: innerWidth / 2, right: innerWidth / 2, top: 80, bottom: 80 };
      const pw = node.offsetWidth; const ph = node.offsetHeight; const m = 10;
      const fitsX = (x) => x >= m && x + pw <= innerWidth - m; const clampY = (y) => Math.max(m, Math.min(innerHeight - ph - m, y)); const clampX = (x) => Math.max(m, Math.min(innerWidth - pw - m, x));
      let x; let y;
      if (innerWidth >= 700 && fitsX(r.right + m)) { x = r.right + m; y = clampY(r.top); }
      else if (innerWidth >= 700 && fitsX(r.left - pw - m)) { x = r.left - pw - m; y = clampY(r.top); }
      else if (r.bottom + m + ph <= innerHeight - m) { x = clampX(r.left); y = r.bottom + m; }
      else if (r.top - m - ph >= m) { x = clampX(r.left); y = r.top - m - ph; }
      else { x = clampX((innerWidth - pw) / 2); y = clampY((innerHeight - ph) / 2); }
      node.style.left = `${x}px`; node.style.top = `${y}px`;
    };
    const onKey = (e) => { if (e.key === 'Escape' && pop === node && !gateOpen && !$('.uhl-ladder')) { e.preventDefault(); e.stopImmediatePropagation(); closePop(); } };
    addEventListener('keydown', onKey, true);
    addEventListener('scroll', place, { passive: true, capture: true }); addEventListener('resize', place);
    node.addEventListener('keydown', (e) => { if (e.key !== 'Escape') e.stopPropagation(); });
    node._cleanup = () => { removeEventListener('keydown', onKey, true); removeEventListener('scroll', place, { capture: true }); removeEventListener('resize', place); };
    node._place = place;
    place(); requestAnimationFrame(place);
    return node;
  }
  const popHead = (title, sub) => h('div.uhl-head', h('span.uhl-padlock', { 'aria-hidden': 'true' }, ic('lock', 18)), h('div.grow', h('b', title), sub ? h('div.small.muted', sub) : null),
    h('button.iconkey.small', { type: 'button', 'aria-label': 'Close', onclick: () => closePop() }, ic('x', 16)));
  const toyLine = () => h('p.uhl-toy', ic('info', 14), h('span', 'Just for fun, not security. Locks live in this browser. To remove every lock, clear this site\'s storage (your browser\'s site settings for this address), or see ', h('a', { href: 'support.html?topic=locked#tickets' }, 'Support tickets'), '.'));

  // PIN entry: a keypad and a typed field feeding the same buffer and the same validator.
  function pinPad(onSubmit, label = 'PIN') {
    let buf = '';
    const view = h('div.uhl-pinview', { 'aria-hidden': 'true' });
    const manual = h('input.uhl-in', { type: 'password', inputmode: 'numeric', autocomplete: 'off', maxlength: 12, 'aria-label': `${label}, typed`, placeholder: 'or type it',
      oninput: (e) => { buf = e.target.value.replace(/\D/g, '').slice(0, 12); e.target.value = buf; draw(); }, onkeydown: (e) => { if (e.key === 'Enter') { e.preventDefault(); onSubmit(buf); } } });
    const draw = () => { view.replaceChildren(...Array.from({ length: Math.max(4, buf.length) }, (_, i) => h(`i${i < buf.length ? '.on' : ''}`))); manual.value = buf; };
    const key = (txt, aria, fn, cls = '') => h(`button.uhl-key${cls}`, { type: 'button', 'aria-label': aria, onclick: fn }, txt);
    const digit = (d) => key(d, `Digit ${d}`, () => { if (buf.length < 12) { buf += d; draw(); Site.beep(600 + Number(d) * 20, 30); } });
    const grid = h('div.uhl-keypad', { role: 'group', 'aria-label': `${label} keypad` },
      ...'123456789'.split('').map(digit), key('Clear', 'Clear', () => { buf = ''; draw(); }, '.fn'), digit('0'), key('⌫', 'Backspace', () => { buf = buf.slice(0, -1); draw(); }, '.fn'));
    draw();
    return { node: h('div.uhl-pin', view, grid, manual), get: () => buf, clear: () => { buf = ''; draw(); }, focus: () => manual.focus() };
  }

  // ---------- Lock wizard ----------
  function lockWizard(start) {
    if (!start || start === document.body || start === root || start.matches('main') && false) { notify('lock.whole', {}, 'warning'); return; }
    let target = start; const trail = [];
    const st = { policy: 'pin', dur: Site.S.lockDur || 'page', ok: false, totp: null, paired: false, keep: false };
    const targetLine = h('div.uhl-target-line');
    const fields = h('div.uhl-fields');
    const wider = h('button.chip', { type: 'button', onclick: () => { const p = target.parentElement; if (!p || p === document.body || p === root) { notify('lock.whole', {}, 'warning'); return; } trail.push(target); setTarget(p); } }, ic('expand', 14), 'Wider part');
    const back = h('button.chip', { type: 'button', onclick: () => { if (trail.length) setTarget(trail.pop()); } }, ic('history', 14), 'Back to what I clicked');
    function setTarget(el) {
      $$('.uhl-target').forEach((x) => x.classList.remove('uhl-target')); target = el; el.classList.add('uhl-target');
      const def = pinnable(el);
      targetLine.replaceChildren(h('span.tag', el.tagName.toLowerCase()), h('b', labelOf(el)), def ? h('span.small.muted', `Also keeps the "${def.t}" setting at its current value.`) : null);
      back.disabled = !trail.length; pop?._place?.();
    }
    const pin1 = pinPad(() => {}, 'New PIN'); const pin2 = h('input.uhl-in', { type: 'password', inputmode: 'numeric', autocomplete: 'off', maxlength: 12, 'aria-label': 'Type the PIN again', placeholder: 'PIN again' });
    const pass1 = h('input.uhl-in', { type: 'password', autocomplete: 'new-password', 'aria-label': 'New password', placeholder: 'Password' });
    const pass2 = h('input.uhl-in', { type: 'password', autocomplete: 'new-password', 'aria-label': 'Type the password again', placeholder: 'Password again' });
    const totpBox = h('div.uhl-totp');
    function drawTotp() {
      if (!st.totp) st.totp = { secret: core.b32encode(core.randomBytes(20)), algo: 'SHA1', digits: 6, period: 30, account: `lock ${clip(labelOf(target), 24)}` };
      const e = st.totp; const uri = core.buildOtpauth({ issuer: 'Material aws-nuke site', account: e.account, secret: e.secret, algo: e.algo, digits: e.digits, period: e.period });
      const reveal = h('div.uhl-reveal', { hidden: true }, qrSvg(uri, `QR code that pairs an authenticator app with this toy lock, issuer Material aws-nuke site, ${e.algo}, ${e.digits} digits, every ${e.period} seconds`),
        h('div.uhl-secret', h('div.small.muted', 'Secret (base32), SHA-1, 6 digits, every 30 seconds'), h('code.mono', core.group(e.secret)), h('button.chip', { type: 'button', onclick: () => copyText(e.secret) }, ic('copy', 14), 'Copy secret')));
      const showBtn = h('button.btn.tonal.small', { type: 'button', onclick: () => { reveal.hidden = false; showBtn.remove(); pop?._place?.(); } }, ic('eye', 16), 'Show the QR code and secret');
      const code = h('input.uhl-in', { type: 'text', inputmode: 'numeric', autocomplete: 'one-time-code', maxlength: 8, 'aria-label': 'Current code from your authenticator', placeholder: '6-digit code' });
      const check = h('button.btn.small', { type: 'button', onclick: async () => {
        if (!core.hasCrypto()) { notify('auth.nocrypto', {}, 'warning'); return; }
        const ok = await core.verifyTotp(core.b32decode(e.secret), code.value, { algo: e.algo, digits: e.digits, period: e.period });
        st.paired = ok; paired.className = ok ? 'tag ok' : 'tag err'; paired.textContent = ok ? 'Paired' : 'Not paired yet'; notify(ok ? 'auth.pairok' : 'auth.pairbad', {}, ok ? 'check' : 'warning');
      } }, 'Check code');
      const paired = h('span.tag.err', st.paired ? 'Paired' : 'Not paired yet');
      const keep = Site.lever('Also keep it in this site\'s authenticator', st.keep, (v) => { st.keep = v; });
      totpBox.replaceChildren(h('div.small', 'Scan with your authenticator app, then type the code it shows. The code factor arms only after a match.'), showBtn, reveal,
        h('div.row', code, check, paired), keep, h('p.small.muted', 'Keeping it here as well puts the key inside the box it opens, so the lock becomes ornamental. You can still do it.'));
    }
    function drawFields() {
      const need = policyOf(st.policy)[2]; const parts = [];
      if (need.includes('pin')) parts.push(h('fieldset.uhl-fs', h('legend', 'PIN, 4 to 12 digits'), pin1.node, pin2));
      if (need.includes('pass')) parts.push(h('fieldset.uhl-fs', h('legend', 'Password, at least 4 characters'), pass1, pass2));
      if (need.includes('totp')) { drawTotp(); parts.push(h('fieldset.uhl-fs', h('legend', 'Code from an authenticator app'), totpBox)); }
      if (!need.length) parts.push(h('p.small.muted', 'No secret: the unlock prompt still opens, and one press unlocks it. Handy as a speed bump.'));
      parts.push(h('div.small.muted', `Order of steps when unlocking: ${need.length ? need.map((x) => ({ pin: 'PIN', pass: 'password', totp: 'code' })[x]).join(', then ') : 'one press'}.`));
      fields.replaceChildren(...parts); pop?._place?.();
    }
    const seg = (opts, val, change, label) => h('div.segs', { role: 'radiogroup', 'aria-label': label }, opts.map(([v, l]) => h('button.seg', { type: 'button', role: 'radio', 'aria-checked': String(v === val),
      onclick: (e) => { $$('.seg', e.currentTarget.parentElement).forEach((b) => b.setAttribute('aria-checked', String(b === e.currentTarget))); change(v); } }, l)));
    const okLever = Site.lever('I understand this is a toy lock, just for fun. Clearing this site\'s storage removes it.', false, (v) => { st.ok = v; });
    const create = h('button.btn.small', { type: 'button', onclick: () => make() }, ic('lock', 16), 'Lock it');
    const node = h('div.uhl-pop', { role: 'dialog', 'aria-modal': 'false', 'aria-label': 'Lock this element' },
      popHead('Lock this element', 'Pick what to lock and how it opens.'),
      h('div.uhl-sec', h('div.eyebrow', 'Target'), targetLine, h('div.row.chips', wider, back)),
      h('div.uhl-sec', h('div.eyebrow', 'How it unlocks'), seg(POLICIES.map((p) => [p[0], p[1]]), st.policy, (v) => { st.policy = v; drawFields(); }, 'How it unlocks'), fields),
      h('div.uhl-sec', h('div.eyebrow', 'After unlocking, stay open'), seg(DURS, st.dur, (v) => { st.dur = v; }, 'Stay open for')),
      toyLine(), okLever, h('div.row', create, h('button.btn.tonal.small', { type: 'button', onclick: () => closePop() }, 'Cancel')));
    async function make() {
      if (!st.ok) { notify('lock.needok', {}, 'warning'); return; }
      if (target === document.body || target === root || target.closest(OWN_UI)) { notify('lock.whole', {}, 'warning'); return; }
      const need = policyOf(st.policy)[2];
      if (need.length && !core.hasCrypto()) { notify('auth.nocrypto', {}, 'warning'); return; }
      const pin = pin1.get();
      if (need.includes('pin') && (!/^\d{4,12}$/.test(pin) || pin !== pin2.value)) { notify('lock.badpin', {}, 'warning'); return; }
      if (need.includes('pass') && (pass1.value.length < 4 || pass1.value !== pass2.value)) { notify('lock.badpass', {}, 'warning'); return; }
      if (need.includes('totp') && !st.paired) { notify('lock.needpair', {}, 'warning'); return; }
      const salt = rid() + rid();
      const def = pinnable(target);
      const L = { id: `L${rid()}`, page: target.closest(GLOBAL_SCOPES) ? '*' : page, path: cssPath(target), label: labelOf(target), policy: st.policy, salt, dur: st.dur, created: Date.now(), tries: TRIES, lockouts: 0, waitUntil: 0 };
      if (need.includes('pin')) L.pin = await core.sha256hex(`${salt}:pin:${pin}`);
      if (need.includes('pass')) L.pass = await core.sha256hex(`${salt}:pass:${pass1.value}`);
      if (need.includes('totp')) L.totp = { secret: st.totp.secret, algo: 'SHA1', digits: 6, period: 30 };
      if (def) { L.setId = def.id; L.setKey = def.key; L.pinVal = JSON.parse(JSON.stringify(Site.S[def.key] ?? null)); }
      else { const sr = target.closest('.setrow[id^="set-"]'); if (sr) L.setId = sr.id.slice(4); }
      if (need.includes('totp') && st.keep) addAuthEntry({ issuer: 'Material aws-nuke site', account: st.totp.account, secret: st.totp.secret, algo: 'SHA1', digits: 6, period: 30, group: 'Site locks' });
      locks.push(L); saveLocks(); Site.S.lockDur = st.dur; Site.save();
      closePop(); applyLocks(); notify('lock.made', { name: L.label }, 'lock'); target.focus?.({ preventScroll: true }); emitLocks();
    }
    setTarget(target); drawFields();
    openPop(node, target, start);
    node.querySelector('.seg[aria-checked="true"]')?.focus();
  }

  // ---------- Lockout budget, waits and the unlock prompt ----------
  function refreshWait(L) { if (L.waitUntil && Date.now() >= L.waitUntil) { L.waitUntil = 0; L.tries = REFILL; saveLocks(); } }
  function failAttempt(L) {
    L.tries = Math.max(0, (L.tries ?? TRIES) - 1);
    if (L.tries === 0) { L.lockouts = (L.lockouts || 0) + 1; L.waitUntil = Date.now() + Math.min(30000 * 2 ** (L.lockouts - 1), 15 * 60000); L.ladderFor = 0; }
    saveLocks();
  }
  function setOpen(L, dur) {
    if (dur === 'manual') { L.open = true; saveLocks(); }
    else if (dur === '15') { const s = sessGet(); s[L.id] = Date.now() + 15 * 60000; sessSet(s); openNow.add(L.id); }
    else openNow.add(L.id);
    L.tries = TRIES; L.lockouts = 0; L.waitUntil = 0; saveLocks();
  }
  // A lock opened for this visit closes when the page goes; it keeps whatever value its setting has then.
  addEventListener('pagehide', () => { let n = 0; for (const L of locks) if (L.setKey && !L.open && isOpen(L)) { L.pinVal = JSON.parse(JSON.stringify(Site.S[L.setKey] ?? null)); n++; } if (n) saveLocks(); });
  function relock(L) {
    L.open = false; openNow.delete(L.id); const s = sessGet(); delete s[L.id]; sessSet(s);
    if (L.setKey) L.pinVal = JSON.parse(JSON.stringify(Site.S[L.setKey] ?? null));
    saveLocks(); applyLocks(); emitLocks();
  }
  // Timed unlocks end on their own.
  setInterval(() => { const s = sessGet(); let changed = false; for (const [k, t] of Object.entries(s)) if (t <= Date.now()) { delete s[k]; openNow.delete(k); changed = true; const L = lockById(k); if (L && L.setKey) L.pinVal = JSON.parse(JSON.stringify(Site.S[L.setKey] ?? null)); } if (changed) { sessSet(s); saveLocks(); applyLocks(); emitLocks(); } }, 5000);

  function unlockPrompt(L, host, onDone) {
    if (pop && pop._lockId === L.id) { pop.querySelector('input,button.uhl-key,.btn')?.focus(); return; }
    refreshWait(L);
    const steps = policyOf(L.policy)[2]; let stepI = 0; let dur = L.dur || 'page';
    const body = h('div.uhl-sec');
    const live = h('div.uhl-live', { role: 'status', 'aria-live': 'polite' });
    const triesSeg = h('span.uh-led.small.amber');
    const lamps = h('div.uhl-steps', steps.map((s, i) => h('span.uhl-step', { 'data-i': i }, h('span.lamp'), ({ pin: 'PIN', pass: 'Password', totp: 'Code' })[s])));
    const seg = h('div.segs', { role: 'radiogroup', 'aria-label': 'Stay open for' }, DURS.map(([v, l]) => h('button.seg', { type: 'button', role: 'radio', 'aria-checked': String(v === dur), onclick: (e) => { dur = v; $$('.seg', seg).forEach((b) => b.setAttribute('aria-checked', String(b === e.currentTarget))); } }, l)));
    let timer = 0;
    function paintLamps() { $$('.uhl-step', lamps).forEach((s, i) => { $('.lamp', s).className = `lamp${i < stepI ? ' on' : i === stepI ? ' on amber' : ''}`; }); triesSeg.replaceChildren(h('span', `TRIES ${L.tries ?? TRIES}`)); }
    async function check(kind, value) {
      if (kind === 'pin') return /^\d{1,12}$/.test(value) && (await core.sha256hex(`${L.salt}:pin:${value}`)) === L.pin;
      if (kind === 'pass') return !!value && (await core.sha256hex(`${L.salt}:pass:${value}`)) === L.pass;
      if (kind === 'totp') return core.verifyTotp(core.b32decode(L.totp.secret), value, { algo: L.totp.algo, digits: L.totp.digits, period: L.totp.period });
      return false;
    }
    async function submit(kind, value) {
      refreshWait(L); if (L.waitUntil) { draw(); return; }
      if (steps.length && !core.hasCrypto()) { notify('auth.nocrypto', {}, 'warning'); return; }
      const ok = kind === 'none' ? true : await check(kind, value);
      if (!ok) {
        failAttempt(L); stepI = 0; // a wrong answer at any step ends this attempt
        live.textContent = L.waitUntil ? say('lock.wait', { time: fmtWait(L.waitUntil - Date.now()) }) : say('lock.wrong', { left: L.tries });
        if (L.waitUntil) notify('lock.wait', { time: fmtWait(L.waitUntil - Date.now()) }, 'lock');
        draw(); return;
      }
      stepI++;
      if (stepI < steps.length) { live.textContent = ''; draw(); return; }
      setOpen(L, dur); closePop(false); applyLocks(); emitLocks();
      notify('lock.unlocked', { name: L.label, until: durName(dur) }, 'lock');
      host?.focus?.({ preventScroll: true });
      onDone?.(true);
    }
    function draw() {
      clearInterval(timer); paintLamps();
      if (L.waitUntil) {
        const out = h('span.uh-led.red', h('span', fmtWait(L.waitUntil - Date.now())));
        timer = setInterval(() => { refreshWait(L); if (!L.waitUntil) { clearInterval(timer); live.textContent = ''; draw(); return; } $('span', out).textContent = fmtWait(L.waitUntil - Date.now()); }, 1000);
        const budget = ladderBudget(); const offered = L.ladderFor !== L.lockouts;
        body.replaceChildren(h('div.small', 'Too many wrong tries. The wait gets longer each time it happens.'), h('div.row', h('span.small.muted', 'Wait left'), out),
          offered && budget.left > 0 ? h('button.btn.small', { type: 'button', onclick: async () => {
            L.ladderFor = L.lockouts; saveLocks();
            const won = await ladder({ reason: `Shorten the wait for ${L.label}` });
            if (won) { L.waitUntil = 0; L.tries = REFILL; saveLocks(); notify('ladder.win', {}, 'check'); }
            draw();
          } }, ic('target', 16), 'Play the unlock ladder') : h('p.small.muted', offered ? say('ladder.budget', { n: budget.used, max: budget.max }) : 'The ladder was already played for this wait, so only the clock is left.'),
          h('p.small.muted', `Clearing the wait never unlocks anything: you still need the right answer, and you get ${REFILL} tries, the same as when the clock runs out.`));
        return;
      }
      if (!steps.length) { body.replaceChildren(h('button.btn.small', { type: 'button', onclick: () => submit('none') }, ic('lock', 16), 'Unlock')); return; }
      const kind = steps[stepI];
      if (kind === 'pin') {
        const pad = pinPad((v) => submit('pin', v));
        body.replaceChildren(h('div.small', `Step ${stepI + 1} of ${steps.length}: PIN`), pad.node, h('button.btn.small', { type: 'button', onclick: () => submit('pin', pad.get()) }, 'Submit'));
        setTimeout(() => pad.focus(), 0);
      } else {
        const inp = h('input.uhl-in', { type: kind === 'pass' ? 'password' : 'text', inputmode: kind === 'totp' ? 'numeric' : null, autocomplete: kind === 'totp' ? 'one-time-code' : 'current-password', 'aria-label': kind === 'pass' ? 'Password' : 'Code from your authenticator',
          onkeydown: (e) => { if (e.key === 'Enter') { e.preventDefault(); submit(kind, inp.value); } } });
        body.replaceChildren(h('div.small', `Step ${stepI + 1} of ${steps.length}: ${kind === 'pass' ? 'password' : 'code from your authenticator app'}`), inp, h('button.btn.small', { type: 'button', onclick: () => submit(kind, inp.value) }, 'Submit'));
        setTimeout(() => inp.focus(), 0);
      }
      pop?._place?.();
    }
    const node = h('div.uhl-pop.unlock', { role: 'dialog', 'aria-modal': 'false', 'aria-label': `Unlock ${L.label}` },
      popHead(`Unlock: ${L.label}`, 'This element is locked. Its actions are refused until it is unlocked.'),
      h('div.row', lamps, h('span.grow'), triesSeg), body, live,
      h('div.uhl-sec', h('div.eyebrow', 'After unlocking, stay open'), seg), toyLine(),
      h('div.row', h('a.chip', { href: 'support.html?topic=locked#tickets' }, ic('help', 14), 'Forgotten it?'), h('button.chip', { type: 'button', onclick: () => { closePop(false); Site.settings('data', 'locks'); } }, ic('list', 14), 'Lock list')));
    node._lockId = L.id;
    openPop(node, host || document.body, host);
    const cleanup = node._cleanup; node._cleanup = () => { clearInterval(timer); cleanup(); };
    draw();
  }

  // ---------- Right-click menu, commands and settings for locks ----------
  Site.menu((el) => {
    if (!el || el.closest(OWN_UI)) return [];
    const target = el.nodeType === 1 && !(el instanceof SVGElement) ? el : el.closest('svg')?.parentElement || el.parentElement;
    const hit = lockOf(target);
    if (hit) return [{ group: 'lock', t: 'Unlock this element…', icon: 'lock', keys: 'unlock padlock', run: () => unlockPrompt(hit.L, hit.host) }, { group: 'lock', t: 'Show every lock', icon: 'list', run: () => Site.settings('data', 'locks') }];
    const t2 = target.closest('button,a,label,input,select,textarea,.chip,.seg,.lever,.swatch') || target;
    return [{ group: 'lock', t: 'Lock this element…', icon: 'lock', keys: 'lock padlock pin password toy', run: () => lockWizard(t2) }];
  });
  // Keyboard equivalent: Alt+L locks (or unlocks) the focused element.
  Site.command({ id: 'lock-element', g: 'Tools', t: 'Lock or unlock the focused element', s: 'Opens the lock wizard beside the element that has focus', icon: 'lock', shortcut: ['Alt', 'L'], keys: 'lock unlock padlock element',
    run: () => { const el = document.activeElement && document.activeElement !== document.body ? document.activeElement : null; if (!el) { Site.settings('data', 'locks'); return; } const hit = lockOf(el); if (hit) unlockPrompt(hit.L, hit.host); else lockWizard(el); } });
  Site.command({ id: 'lock-list', g: 'Tools', t: 'Show every lock', s: 'The lock list in Settings, with search', icon: 'list', run: () => Site.settings('data', 'locks'), keys: 'locks padlock list' });
  Site.command({ id: 'lock-all-again', g: 'Tools', t: 'Lock everything again', s: 'Every unlocked lock closes again', icon: 'lock', keys: 'relock locks', run: () => { const open = locks.filter(isOpen); open.forEach(relock); if (open.length) notify('lock.relocked', { name: open.map((L) => L.label).join(', ') }, 'lock'); } });
  const lockSubs = new Set();
  const emitLocks = () => lockSubs.forEach((fn) => { if (fn() === false) lockSubs.delete(fn); });

  function lockList() {
    const wrap = h('div.uhl-list');
    const sb = Site.searchBar('Search locks: name, page, policy, state', 'Search locks');
    const rows = h('div.uhl-rows', { role: 'list' });
    const sel = new Set();
    const allBox = h('input', { type: 'checkbox', 'aria-label': 'Select every lock shown', onchange: (e) => { $$('.uhl-row', rows).filter((r) => !r.hidden).forEach((r) => { const c = $('input', r); c.checked = e.target.checked; if (c.checked) sel.add(r.dataset.id); else sel.delete(r.dataset.id); }); } });
    function draw() {
      rows.replaceChildren(...(locks.length ? locks.map((L) => {
        const open = isOpen(L); const pol = policyOf(L.policy)[1];
        const box = h('input', { type: 'checkbox', 'aria-label': `Select ${L.label}`, onchange: (e) => { if (e.target.checked) sel.add(L.id); else sel.delete(L.id); } }); box.checked = sel.has(L.id);
        return h('div.uhl-row', { role: 'listitem', 'data-id': L.id, 'data-search': `${L.label} ${L.page === '*' ? 'every page' : L.page} ${pol} ${open ? 'open unlocked' : 'locked'}` }, box,
          h('span.lamp' + (open ? '.on' : '.on.red')), h('div.grow', h('b', L.label), h('div.small.muted', `${L.page === '*' ? 'Every page' : `Page: ${L.page}`} · ${pol}${L.setKey ? ' · keeps a setting' : ''}`)),
          h('span.tag' + (open ? '.ok' : '.err'), open ? 'Open' : 'Locked'),
          h('div.row.uhl-rowkeys',
            h('button.chip', { type: 'button', onclick: () => { if (here(L)) { Site.closeLayer(); const t = document.querySelector(L.path); if (t) Site.flash(t); } else location.href = `${L.page === 'home' ? 'index' : L.page}.html`; } }, 'Show'),
            open ? h('button.chip', { type: 'button', onclick: () => { relock(L); notify('lock.relocked', { name: L.label }, 'lock'); } }, 'Lock again')
              : h('button.chip', { type: 'button', onclick: (e) => { const t = here(L) && document.querySelector(L.path); unlockPrompt(L, t || e.currentTarget); } }, 'Unlock'),
            h('button.chip', { type: 'button', onclick: async (e) => {
              if (!isOpen(L)) { const t = here(L) && document.querySelector(L.path); unlockPrompt(L, t || e.currentTarget, () => removeLocks([L.id], e.currentTarget)); return; }
              removeLocks([L.id], e.currentTarget);
            } }, 'Remove')));
      }) : [h('p.small.muted', 'No locks yet. Right-click anything on the site and choose Lock this element…, or press Alt L on a focused control.')]));
      sb._search?.refresh();
    }
    async function removeLocks(ids, anchor) {
      const list = locks.filter((L) => ids.includes(L.id)); if (!list.length) return;
      const ok = await confirmGate({ title: `Remove ${list.length === 1 ? 'this lock' : `${list.length} locks`}?`, what: `The lock on ${list.map((L) => L.label).join(', ')} is removed from this browser. The element works normally again.`, severity: 'low', anchor });
      if (!ok) return;
      locks = locks.filter((L) => !ids.includes(L.id)); ids.forEach((i) => sel.delete(i)); saveLocks(); applyLocks(); emitLocks();
      notify('lock.removed', { name: list.map((L) => L.label).join(', ') }, 'lock');
    }
    const bulk = h('div.row.uhl-bulk', h('label.row.small', allBox, 'Select all'),
      h('button.chip', { type: 'button', onclick: () => { const l = locks.filter((L) => sel.has(L.id) && isOpen(L)); l.forEach(relock); if (l.length) notify('lock.relocked', { name: l.map((L) => L.label).join(', ') }, 'lock'); } }, 'Lock again selected'),
      h('button.chip', { type: 'button', onclick: (e) => { const ids = locks.filter((L) => sel.has(L.id) && isOpen(L)).map((L) => L.id); if (ids.length) removeLocks(ids, e.currentTarget); else notify('lock.refused', { name: 'Every selected lock' }, 'lock'); } }, 'Remove selected (open ones)'),
      h('a.chip', { href: 'support.html?topic=locked#tickets' }, ic('help', 14), 'Forgotten a PIN?'),
      h('button.chip', { type: 'button', onclick: () => { download('site-locks.json', JSON.stringify({ note: 'Lock list only. PIN and password hashes and code secrets are left out on purpose.', locks: locks.map(({ id, page: p, path, label, policy, dur, created }) => ({ id, page: p, path, label, policy, dur, created })) }, null, 2)); } }, ic('copy', 14), 'Export list'),
      h('button.btn.danger.small', { type: 'button', onclick: async (e) => {
        if (!locks.length) return;
        const ok = await confirmGate({ title: 'Unlock all: remove every lock?', what: `All ${locks.length} locks on this site are removed from this browser, on every page, without asking for their PINs, passwords or codes.`, detail: 'This is the same blanket reset as clearing this site\'s storage, limited to locks. Settings, authenticator entries and drafts are kept.', severity: 'high', word: 'UNLOCK', anchor: e.currentTarget });
        if (!ok) return;
        const n = locks.length; locks = []; openNow.clear(); sessSet({}); saveLocks(); applyLocks(); emitLocks(); notify('lock.allremoved', { n }, 'lock');
      } }, ic('warning', 16), 'Unlock all'));
    wrap.append(h('p.small.uhl-plainline', 'Locks are toy locks, just for fun, kept in this browser\'s storage. Clearing this site\'s storage (your browser\'s site settings for this address) removes every lock at once.'), sb, bulk, rows);
    Site.wireSearch(sb, { items: () => $$('.uhl-row', rows), text: (el) => el.dataset.search, sample: () => locks.map((L) => `${L.label} ${L.page}`) });
    lockSubs.add(() => { if (!wrap.isConnected) return false; draw(); return true; });
    draw();
    return wrap;
  }
  Site.setting({ id: 'locks', cat: 'data', t: 'Element locks', d: 'Every toy lock on this site, with search, relock, remove and Unlock all.',
    explain: 'Right-click any element and choose Lock this element… (or focus it and press Alt L). A locked element refuses clicks, typing and changes until you unlock it with its own PIN, password or code. Each lock has its own secrets; nothing is shared between locks. These are toy locks for fun, not security: they live in this browser\'s storage, and clearing this site\'s storage removes every one. Unlock all removes every lock after a two-key confirmation.',
    keys: 'lock locks padlock pin password totp unlock toy', control: () => lockList() });
  Site.setting({ id: 'lockDur', cat: 'data', key: 'lockDur', t: 'New locks stay open for', d: 'How long a lock stays open after you unlock it, unless you pick otherwise.',
    explain: 'The default choice in the lock wizard and the unlock prompt. Just this visit closes the lock again when you leave or reload the page. For 15 minutes uses this tab only. Until I lock it again keeps it open until you press Lock again.',
    keys: 'lock duration open minutes', fmt: (v) => (DURS.find((d) => d[0] === v) || DURS[0])[1],
    control: () => h('div.segs', { role: 'radiogroup', 'aria-label': 'New locks stay open for' }, DURS.map(([v, l]) => h('button.seg', { type: 'button', role: 'radio', 'aria-checked': String(Site.S.lockDur === v), onclick: () => Site.set('lockDur', v) }, l))) });

  // =====================================================================================
  // The unlock ladder: dim sum, ten sums, whack-a-mole, then the clock
  // =====================================================================================
  const LADDER_MAX = 3;
  function ladderBudget() {
    const now = Date.now(); const uses = (store.get('uh-ladder', {}).uses || []).filter((t) => now - t < 3600000);
    return { used: uses.length, max: LADDER_MAX, left: LADDER_MAX - uses.length, uses };
  }
  function spendLadder() { const b = ladderBudget(); b.uses.push(Date.now()); store.set('uh-ladder', { uses: b.uses }); }
  // Challenges are made and graded against single-use, expiring nonces. On this static site the grader
  // runs in your browser; the answer key stays inside this closure and never goes into the page.
  const grader = (() => {
    const open = new Map();
    const issue = (answer, ttl = 120000, extra = {}) => { const nonce = rid() + rid(); open.set(nonce, { answer, exp: Date.now() + ttl, ...extra }); return nonce; };
    function grade(nonce, fn) { const c = open.get(nonce); open.delete(nonce); if (!c) return { ok: false, why: 'used' }; if (Date.now() > c.exp) return { ok: false, why: 'expired' }; return fn(c); }
    return { issue, grade };
  })();
  const DISHES = [
    ['Har gow', 'Shrimp dumplings in a thin, see-through wrapper, pleated like a little fan.'],
    ['Siu mai', 'Open-topped pork and shrimp dumplings in a yellow wrapper, often with a dot of orange roe.'],
    ['Char siu bao', 'Fluffy white steamed buns filled with sweet barbecued pork.'],
    ['Cheung fun', 'Wide, silky rice noodle rolls with soy sauce poured over the top.'],
    ['Lo mai gai', 'Sticky rice with chicken and mushroom, steamed inside a lotus leaf parcel.'],
    ['Egg tart', 'A small pastry cup with a smooth, sweet, wobbly yellow custard.'],
    ['Phoenix claws', 'Chicken feet, fried then braised in black bean sauce until soft.'],
    ['Turnip cake', 'Pan-fried squares of grated radish and rice flour, crisp on the outside.'],
    ['Spring rolls', 'Thin, crisp fried rolls filled with shredded vegetables.'],
    ['Custard bun', 'A soft steamed bun with a sweet salted egg yolk filling that runs out.'],
  ];
  const shuffle = (a) => { const r = a.slice(); for (let i = r.length - 1; i > 0; i--) { const j = crypto.getRandomValues(new Uint32Array(1))[0] % (i + 1); [r[i], r[j]] = [r[j], r[i]]; } return r; };
  const rnd = (n) => crypto.getRandomValues(new Uint32Array(1))[0] % n;

  function ladder(opts = {}) {
    const practice = !!opts.practice;
    if (!practice) { const b = ladderBudget(); if (b.left <= 0) { notify('ladder.budget', { n: b.used, max: b.max }, 'warning'); return Promise.resolve(false); } spendLadder(); }
    const opener = document.activeElement;
    return new Promise((resolve) => {
      const live = h('div.uhl-live', { role: 'status', 'aria-live': 'polite' });
      const stage = h('div.uhl-stage');
      const rungs = h('div.uhl-rungs', ...(Site.school() ? [] : [h('span', { 'data-r': 'dish' }, 'Dim sum')]), h('span', { 'data-r': 'sums' }, 'Ten sums'), h('span', { 'data-r': 'mole' }, 'Whack-a-mole'), h('span', { 'data-r': 'clock' }, 'The clock'));
      const panel = h('div.uhl-ladder', { role: 'dialog', 'aria-modal': 'true', 'aria-label': 'The unlock ladder' },
        h('div.hazard', { 'aria-hidden': 'true' }),
        h('div.row', Site.dialogTitle('🪜', practice ? 'Unlock ladder: practice' : 'The unlock ladder'), h('span.grow'), h('button.iconkey.small', { type: 'button', 'aria-label': 'Leave the ladder', onclick: () => end(false) }, ic('x', 16))),
        h('p.small.muted', practice ? 'Practice only: nothing is unlocked and no wait is cleared.' : `${opts.reason || 'Shorten the wait'}. Winning ends the wait and nothing more: you still need the right answer to unlock.`),
        rungs, stage, live);
      const veil = h('div.sfx-veil.uhl-veil', panel);
      panel.addEventListener('keydown', (e) => { if (e.key === 'Escape') { e.preventDefault(); e.stopPropagation(); end(false); } else e.stopPropagation(); });
      document.body.append(veil);
      const mark = (r) => $$('span', rungs).forEach((s) => s.classList.toggle('on', s.dataset.r === r));
      let moleTimers = [];
      function end(won) {
        moleTimers.forEach(clearTimeout); moleTimers = [];
        if (!veil.isConnected) return;
        veil.remove(); opener?.focus?.({ preventScroll: true });
        if (practice) { notify('ladder.practice', {}, 'check'); resolve(false); } else resolve(!!won);
      }
      function win() { if (practice) { live.textContent = say('ladder.practice'); setTimeout(() => end(false), 900); } else end(true); }
      // Rung 1: one dish, four choices, up to five dishes.
      function dish(wrong = 0) {
        mark('dish');
        const pick = DISHES[rnd(DISHES.length)]; const others = shuffle(DISHES.filter((d) => d !== pick)).slice(0, 3);
        const choices = shuffle([pick, ...others]).map((d) => d[0]);
        const nonce = grader.issue(pick[0]);
        stage.replaceChildren(h('div.eyebrow', 'Rung 1: which dish is this?'), h('p.uhl-q', pick[1]),
          h('div.uhl-choices', choices.map((c) => h('button.btn.tonal.small', { type: 'button', onclick: () => {
            const r = grader.grade(nonce, (ch) => ({ ok: ch.answer === c }));
            if (r.ok) { win(); return; }
            if (wrong + 1 >= 5) { live.textContent = say('ladder.dishwrong', { left: 0 }); sums(); return; }
            live.textContent = say('ladder.dishwrong', { left: 5 - (wrong + 1) }); dish(wrong + 1);
          } }, c))));
        $('.uhl-choices button', stage)?.focus();
      }
      // Rung 2: ten easy sums, every one right.
      function sums(i = 0) {
        mark('sums');
        const a = 2 + rnd(30); const b = 1 + rnd(20); const plus = rnd(2) === 0; const x = plus ? a : Math.max(a, b); const y = plus ? b : Math.min(a, b);
        const nonce = grader.issue(plus ? x + y : x - y);
        const inp = h('input.uhl-in.uhl-sum', { type: 'text', inputmode: 'numeric', autocomplete: 'off', 'aria-label': `Sum ${i + 1} of 10: ${x} ${plus ? 'plus' : 'minus'} ${y}` });
        const go = () => {
          const r = grader.grade(nonce, (ch) => ({ ok: /^-?\d+$/.test(inp.value.trim()) && Number(inp.value) === ch.answer }));
          if (!r.ok) { live.textContent = say('ladder.sumwrong'); mole(); return; }
          if (i + 1 >= 10) win(); else sums(i + 1);
        };
        inp.addEventListener('keydown', (e) => { if (e.key === 'Enter') { e.preventDefault(); go(); } });
        stage.replaceChildren(h('div.eyebrow', `Rung 2: sum ${i + 1} of 10, every one must be right`), h('div.row', h('span.uh-led.amber', h('span', `${x} ${plus ? '+' : '−'} ${y} =`)), inp, h('button.btn.small', { type: 'button', onclick: go }, 'Submit')));
        inp.focus();
      }
      // Rung 3: whack-a-mole. 15 seconds, hit 6 moles. Each mole counts once, only while it is showing.
      function mole() {
        mark('mole');
        const DUR = 15000; const NEED = 6; const SHOW = still() ? 1500 : 1100; const t0 = performance.now();
        const sched = []; for (let t = 400; t < DUR - SHOW; t += SHOW + 150) sched.push({ id: rid(), cell: rnd(9), at: t });
        const nonce = grader.issue(null, DUR + 60000, { sched, t0 });
        const hits = new Set(); let current = null;
        const score = h('span.uh-led.small', h('span', `HITS 0/${NEED}`)); const clock = h('span.uh-led.small.amber', h('span', '15 s'));
        const cells = Array.from({ length: 9 }, (_, i) => h('button.uhl-hole', { type: 'button', 'aria-label': `Hole ${i + 1}`, onclick: () => whack(i) }));
        function whack(i) {
          if (!current || current.cell !== i || hits.has(current.id)) return;
          hits.add(current.id); cells[i].classList.remove('up'); cells[i].classList.add('hit'); setTimeout(() => cells[i].classList.remove('hit'), 200);
          $('span', score).textContent = `HITS ${hits.size}/${NEED}`; live.textContent = `${hits.size} of ${NEED}`;
        }
        const grid = h('div.uhl-moles', { role: 'group', 'aria-label': 'Mole holes. Number keys 1 to 9 also whack.' }, cells);
        grid.addEventListener('keydown', (e) => { if (/^[1-9]$/.test(e.key)) { e.preventDefault(); whack(Number(e.key) - 1); } });
        stage.replaceChildren(h('div.eyebrow', `Rung 3: whack ${NEED} moles in 15 seconds. Number keys 1 to 9 work too.`), h('div.row', score, clock), grid);
        cells[4].focus();
        for (const m of sched) {
          moleTimers.push(setTimeout(() => { current = m; cells[m.cell].classList.add('up'); cells[m.cell].setAttribute('aria-label', `Hole ${m.cell + 1}: mole up`); live.textContent = `Mole in hole ${m.cell + 1}`; }, m.at));
          moleTimers.push(setTimeout(() => { if (current === m) current = null; cells[m.cell].classList.remove('up'); cells[m.cell].setAttribute('aria-label', `Hole ${m.cell + 1}`); }, m.at + SHOW));
        }
        const tick = setInterval(() => { const left = Math.max(0, Math.ceil((DUR - (performance.now() - t0)) / 1000)); $('span', clock).textContent = `${left} s`; }, 250);
        moleTimers.push(tick);
        moleTimers.push(setTimeout(() => {
          clearInterval(tick);
          // A round cannot be won faster than it lasts: grading refuses anything before the full time.
          const r = grader.grade(nonce, (ch) => (performance.now() - ch.t0 < DUR ? { ok: false, why: 'early' } : { ok: [...hits].filter((id) => ch.sched.some((s) => s.id === id)).length >= NEED }));
          if (r.why === 'early') { live.textContent = say('ladder.early'); return; }
          if (r.ok) win(); else { live.textContent = say('ladder.molelost', { hits: hits.size, need: NEED }); clockRung(); }
        }, DUR + 20));
      }
      // Rung 4: the clock. The ladder is not offered again for this wait.
      function clockRung() {
        mark('clock');
        stage.replaceChildren(h('div.eyebrow', 'Rung 4: the clock'), h('p', practice ? 'In a real lockout you would now wait out the timer. The ladder is not offered again for that wait.' : 'The wait carries on as it was. The ladder is not offered again for this wait.'),
          h('button.btn.tonal.small', { type: 'button', onclick: () => end(false) }, 'Back to the wait'));
        $('button', stage).focus();
      }
      if (Site.school()) sums(); else dish();
    });
  }
  window.SiteSafety.ladder = ladder;
  window.SiteSafety.ladderBudget = ladderBudget;
  Site.command({ id: 'ladder-practice', g: 'Tools', t: 'Practise the unlock ladder', s: 'A practice round that unlocks and clears nothing', icon: 'target', keys: 'ladder dim sum sums mole game', run: () => ladder({ practice: true }) });

  // =====================================================================================
  // Authenticator entries (kept in this browser's storage)
  // =====================================================================================
  const authGet = () => { const a = store.get('uh-auth', { entries: [] }); return Array.isArray(a.entries) ? a : { entries: [] }; };
  const authSet = (a) => store.set('uh-auth', a);
  function addAuthEntry(e) {
    const a = authGet(); const entry = { id: `A${rid()}`, issuer: clip(e.issuer || '', 60), account: clip(e.account || '', 80), secret: e.secret, algo: e.algo || 'SHA1', digits: e.digits || 6, period: e.period || 30, group: clip(e.group || 'General', 30), added: Date.now() };
    a.entries.push(entry); authSet(a); notify('auth.added', { name: entry.issuer || entry.account || 'entry' }, 'check'); Site.emit('uh-auth');
    return entry;
  }
  window.SiteSafety.addAuthEntry = addAuthEntry;
  window.SiteSafety.lockElement = (el) => lockWizard(el);
  window.SiteSafety.isLocked = (el) => !!lockOf(el);

  // ---------- QR drawing (true black on white, with the quiet zone, in both themes) ----------
  function qrSvg(text, alt) {
    const q = core.qr(text, 'M') || core.qr(text, 'L');
    if (!q) return h('p.err-text', 'Too long for a QR code.');
    const n = q.size + 8; let d = '';
    q.modules.forEach((row, y) => row.forEach((c, x) => { if (c) d += `M${x + 4} ${y + 4}h1v1h-1z`; }));
    const svg = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
    svg.setAttribute('viewBox', `0 0 ${n} ${n}`); svg.setAttribute('role', 'img'); svg.setAttribute('aria-label', alt); svg.setAttribute('shape-rendering', 'crispEdges');
    svg.innerHTML = `<rect width="${n}" height="${n}" fill="#fff"/><path d="${d}" fill="#000"/>`;
    return h('figure.uhs-qr', svg, h('figcaption.small.muted', `QR version ${q.version}, ${q.size} by ${q.size} modules`));
  }
  window.SiteSafety.qrSvg = qrSvg;

  // ---------- Moving this browser's site settings to a phone by link ----------
  const b64u = (s) => btoa(String.fromCharCode(...new TextEncoder().encode(s))).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
  const unb64u = (s) => new TextDecoder().decode(Uint8Array.from(atob(s.replace(/-/g, '+').replace(/_/g, '/')), (c) => c.charCodeAt(0)));
  function portableSettings() {
    const out = {};
    for (const [k, d] of Object.entries(Site.DEFAULTS)) { if (k === 'toured') continue; const v = Site.S[k]; if (v !== undefined && JSON.stringify(v) !== JSON.stringify(d) && typeof v === typeof d) out[k] = v; }
    return out;
  }
  function settingsLink() { const base = location.href.replace(/[#?].*$/, '').replace(/[^/]*$/, ''); return `${base}index.html#import=${b64u(JSON.stringify({ v: 1, s: portableSettings() }))}`; }
  // A link with #import= offers its settings; nothing is applied until the visitor presses Apply.
  function offerImport() {
    const m = location.hash.match(/^#import=([A-Za-z0-9_-]+)$/); if (!m) return;
    let data = null; try { data = JSON.parse(unb64u(m[1])); } catch { data = null; }
    const clean = {};
    if (data && data.v === 1 && data.s && typeof data.s === 'object') for (const [k, v] of Object.entries(data.s)) if (k in Site.DEFAULTS && k !== 'toured' && typeof v === typeof Site.DEFAULTS[k] && JSON.stringify(v).length < 200) clean[k] = v;
    const main = $('main'); if (!main) return;
    const keys = Object.keys(clean);
    if (!data || !keys.length) { notify('qr.bad', {}, 'warning'); history.replaceState(null, '', location.pathname); return; }
    const card = h('section.section', h('article.card.uhs-import', h('h3', 'Settings from another browser'),
      h('p.muted', 'This link carries site settings. Nothing changes until you press Apply. Locks, authenticator entries and drafts are never in a link.'),
      h('div.tablebox', h('table', h('tbody', keys.map((k) => { const def = Site.REG.settings.find((x) => x.key === k); return h('tr', h('td', def ? def.t : k), h('td.mono', def && def.fmt ? def.fmt(clean[k]) : JSON.stringify(clean[k]))); })))),
      h('div.row', h('button.btn.small', { type: 'button', onclick: () => { for (const k of keys) Site.S[k] = clean[k]; Site.save(); Site.apply(); Site.emit('changed'); Site.loadDict().then(() => Site.translate()); card.remove(); history.replaceState(null, '', location.pathname); notify('qr.applied', {}, 'check'); } }, ic('check', 16), 'Apply these settings'),
        h('button.btn.tonal.small', { type: 'button', onclick: () => { card.remove(); history.replaceState(null, '', location.pathname); } }, 'Ignore'))));
    main.prepend(card);
  }

  // =====================================================================================
  // Settings and commands that lead to the support desk, authenticator, phone link and storage list
  // =====================================================================================
  const go = (href) => () => { Site.closeLayer(); const u = new URL(href, location.href); if (u.pathname === location.pathname && u.hash) { const t = document.getElementById(u.hash.slice(1)); if (t) { Site.flash(t); return; } } location.href = href; };
  const linkKey = (label, href, icon) => h('button.btn.tonal.small', { type: 'button', onclick: go(href) }, ic(icon, 16), label);
  Site.setting({ id: 'authenticator', cat: 'data', t: 'Authenticator', d: 'Make and check six-digit sign-in codes in this browser.', explain: 'Opens the authenticator on the support page. It keeps time-based code secrets (TOTP, RFC 6238) in this browser\'s storage and shows the live codes, for this site\'s locks or anything else. Nothing is sent anywhere. Ordinary exports leave the secrets out.', keys: 'totp 2fa otp code authenticator two factor', control: () => linkKey('Open', 'support.html#authenticator', 'shield') });
  Site.setting({ id: 'phonelink', cat: 'data', t: 'Move settings to a phone', d: 'A QR code that carries this browser\'s site settings to your phone.', explain: 'Draws a QR code in your browser holding a link with your site settings (theme, accent, language and so on). Scan it with your phone; the phone asks before applying anything. Locks, secrets and drafts are never included.', keys: 'qr phone pair sync transfer link', control: () => linkKey('Open', 'support.html#pair', 'link') });
  Site.setting({ id: 'stored', cat: 'data', t: 'What this site stores', d: 'A live list of everything this site keeps in your browser.', explain: 'Opens the list on the pricing page, read live from your browser\'s storage, with what each item is for and a way to clear it after a confirmation.', keys: 'storage localstorage privacy data stored cookies', control: () => linkKey('Open', 'pricing.html#stored', 'eye') });
  Site.setting({ id: 'support', cat: 'help', t: 'Support tickets', d: 'Write a bug report or question, or get out of a forgotten lock.', explain: 'Opens the support desk: a guided form with a live preview that you open on GitHub yourself. Drafts stay in this browser. Nothing is sent anywhere by the site. It also explains how to remove a lock you cannot open.', keys: 'support help bug issue ticket question locked out forgot', control: () => linkKey('Open', 'support.html#tickets', 'help') });
  Site.setting({ id: 'ladderinfo', cat: 'help', t: 'Practise the unlock ladder', d: 'Dim sum, ten sums and whack-a-mole, as a practice round.', explain: 'The ladder can shorten a lockout wait after too many wrong tries. It never unlocks anything and never gives back extra tries. Up to three uses an hour. The practice round here uses none of them.', keys: 'ladder game dim sum mole sums', control: () => h('button.btn.tonal.small', { type: 'button', onclick: () => { Site.closeLayer(); ladder({ practice: true }); } }, ic('target', 16), 'Practise') });
  Site.command({ id: 'support-tickets', g: 'Tools', t: 'Open support tickets', s: 'Report a bug or ask a question', icon: 'help', run: go('support.html#tickets'), keys: 'bug issue help github' });
  Site.command({ id: 'authenticator', g: 'Tools', t: 'Open the authenticator', s: 'Live sign-in codes in this browser', icon: 'shield', run: go('support.html#authenticator'), keys: 'totp otp 2fa' });
  Site.command({ id: 'phone-link', g: 'Tools', t: 'Move settings to a phone', s: 'QR code with your site settings', icon: 'link', run: go('support.html#pair'), keys: 'qr phone' });
  Site.command({ id: 'stored', g: 'Tools', t: 'What this site stores in your browser', s: 'Live list from your browser storage', icon: 'eye', run: go('pricing.html#stored'), keys: 'privacy storage' });
  Site.command({ id: 'pricing', g: 'Tools', t: 'Pricing: free, no ads, no tracking', s: 'How the project is funded', icon: 'shield', run: go('pricing.html'), keys: 'price cost free money donate' });

  // =====================================================================================
  // Support page
  // =====================================================================================
  const REPO = 'https://github.com/Ding-Ding-Projects/material-aws-nuke';
  const KINDS = {
    bug: { name: 'Bug report', steps: 'Steps to reproduce', exp: 'What you expected', act: 'What happened instead', statuses: ['Draft', 'Saved', 'Opened on GitHub', 'Closed'] },
    question: { name: 'Question', steps: 'What you tried so far', exp: 'What you are trying to do', act: 'Your question', statuses: ['Draft', 'Saved', 'Opened on GitHub', 'Answered'] },
    idea: { name: 'Idea', steps: 'How it would work, step by step', exp: 'What it would let you do', act: 'What happens today', statuses: ['Draft', 'Saved', 'Opened on GitHub', 'Closed'] },
    locked: { name: 'Locked out of a lock', steps: 'What you were doing', exp: 'What you wanted to unlock', act: 'What the lock says now', statuses: ['Draft', 'Filed in this browser', 'Escalated to nobody', 'Resolved'] },
  };
  const tkGet = () => { const t = store.get('uh-tickets', { next: 1, items: [] }); if (!Array.isArray(t.items)) t.items = []; return t; };
  const tkSet = (t) => store.set('uh-tickets', t);
  const ticketNum = (n) => `MAN-${String(n).padStart(4, '0')}`;

  function supportPage() {
    const f = (id) => document.getElementById(id);
    const form = { kind: 'bug', id: null, num: null, status: 0 };
    const kindSeg = f('tk-kind'); const title = f('tk-title'); const stepsOl = f('tk-steps'); const expd = f('tk-expected'); const act = f('tk-actual');
    const where = f('tk-where'); const ver = f('tk-version'); const sev = f('tk-sev'); const env = f('tk-env'); const preview = f('tk-preview'); const numSeg = f('tk-num'); const statusTag = f('tk-status'); const urlInfo = f('tk-urlinfo'); const desk = f('tk-desk');
    if (!kindSeg || !title) return;
    $('#tk-origin') && ($('#tk-origin').textContent = location.origin);
    function stepRow(v = '') {
      const inp = h('input.uhs-in', { type: 'text', value: v, 'aria-label': 'Step', oninput: render, placeholder: 'For example: open Settings, press Reset settings' });
      const li = h('li', inp, h('button.iconkey.small', { type: 'button', 'aria-label': 'Remove this step', onclick: () => { li.remove(); render(); } }, ic('x', 14)));
      return li;
    }
    function steps() { return $$('input', stepsOl).map((i) => i.value.trim()).filter(Boolean); }
    function body() {
      const K = KINDS[form.kind]; const out = [];
      const st = steps();
      out.push(`### ${K.act}`, act.value.trim() || '_(not filled in)_', '');
      out.push(`### ${K.steps}`, st.length ? st.map((s, i) => `${i + 1}. ${s}`).join('\n') : '_(none)_', '');
      out.push(`### ${K.exp}`, expd.value.trim() || '_(not filled in)_', '');
      out.push('### Where', `${where.value}${ver.value.trim() ? `, version ${ver.value.trim()}` : ''}`, '');
      if (form.kind !== 'question') out.push('### Severity', sev.value, '');
      if (env.checked) out.push('### Browser', `${navigator.userAgent}`, `Screen ${screen.width} x ${screen.height}, window ${innerWidth} x ${innerHeight}`, '');
      out.push('---', `Written with the support desk on the Material aws-nuke website (local draft ${form.num || 'not saved'}).`);
      return out.join('\n');
    }
    const issueTitle = () => `${form.kind === 'bug' ? '[Bug] ' : form.kind === 'question' ? '[Question] ' : form.kind === 'idea' ? '[Idea] ' : '[Locked out] '}${title.value.trim()}`;
    function issueUrl() {
      let b = body(); let cut = false;
      if (b.length > 6000) { b = `${b.slice(0, 6000)}\n\n(cut short to fit a link)`; cut = true; }
      return { url: `${REPO}/issues/new?title=${encodeURIComponent(issueTitle())}&body=${encodeURIComponent(b)}`, cut };
    }
    function render() {
      const K = KINDS[form.kind];
      f('tk-steps-label').firstChild.textContent = Site.t(K.steps); f('tk-exp-label').firstChild.textContent = Site.t(K.exp); f('tk-act-label').firstChild.textContent = Site.t(K.act);
      preview.textContent = `${issueTitle()}\n\n${body()}`;
      const { url, cut } = issueUrl();
      urlInfo.textContent = `The GitHub link is ${url.length} characters long${cut ? ' and the text was cut short to fit' : ''}. It opens only when you press Open on GitHub.`;
      numSeg.textContent = form.num || 'MAN-····'; statusTag.textContent = K.statuses[form.status] || K.statuses[0];
      desk.hidden = form.kind !== 'locked';
    }
    function setKind(k) { form.kind = KINDS[k] ? k : 'bug'; $$('.seg', kindSeg).forEach((b) => b.setAttribute('aria-checked', String(b.dataset.kind === form.kind))); if (form.status >= KINDS[form.kind].statuses.length) form.status = 0; render(); }
    $$('.seg', kindSeg).forEach((b) => b.addEventListener('click', () => setKind(b.dataset.kind)));
    [title, expd, act, ver].forEach((x) => x.addEventListener('input', render)); [where, sev, env].forEach((x) => x.addEventListener('change', render));
    f('tk-addstep').addEventListener('click', () => { const li = stepRow(); stepsOl.append(li); $('input', li).focus(); render(); });
    stepsOl.replaceChildren(stepRow(), stepRow());
    function current() { return { kind: form.kind, title: title.value.trim(), steps: steps(), expected: expd.value, actual: act.value, where: where.value, version: ver.value, severity: sev.value, env: env.checked }; }
    function save(quiet) {
      if (!title.value.trim()) { notify('ticket.need', {}, 'warning'); title.focus(); return null; }
      const t = tkGet(); let item = t.items.find((x) => x.id === form.id);
      if (!item) { item = { id: `T${rid()}`, num: ticketNum(t.next++), created: Date.now(), status: 1 }; t.items.unshift(item); form.id = item.id; form.num = item.num; form.status = 1; }
      Object.assign(item, current(), { updated: Date.now(), status: Math.max(item.status, form.status, 1) }); form.status = item.status;
      tkSet(t); render(); drawDrafts(); if (!quiet) notify('ticket.saved', { num: item.num }, 'check');
      return item;
    }
    function load(item) {
      form.id = item.id; form.num = item.num; form.status = item.status || 0; title.value = item.title || ''; expd.value = item.expected || ''; act.value = item.actual || ''; where.value = item.where || where.value; ver.value = item.version || ''; sev.value = item.severity || sev.value; env.checked = !!item.env;
      stepsOl.replaceChildren(...(item.steps && item.steps.length ? item.steps : ['']).map((s) => stepRow(s))); setKind(item.kind); f('tickets').scrollIntoView({ block: 'start' });
    }
    function fresh() { form.id = null; form.num = null; form.status = 0; title.value = ''; expd.value = ''; act.value = ''; ver.value = ''; env.checked = false; stepsOl.replaceChildren(stepRow(), stepRow()); render(); title.focus(); }
    function openGitHub(item) {
      if (!title.value.trim()) { notify('ticket.need', {}, 'warning'); title.focus(); return; }
      const saved = item || save(true); if (!saved) return;
      window.open(issueUrl().url, '_blank', 'noopener');
      const t = tkGet(); const it = t.items.find((x) => x.id === saved.id); if (it && it.status < 2) { it.status = 2; tkSet(t); form.status = 2; }
      render(); drawDrafts(); notify('ticket.opened', {}, 'link');
    }
    $('[data-tk="save"]').addEventListener('click', () => save());
    $('[data-tk="github"]').addEventListener('click', () => openGitHub());
    $('[data-tk="copy"]').addEventListener('click', () => copyText(`${issueTitle()}\n\n${body()}`));
    $('[data-tk="new"]').addEventListener('click', fresh);
    // The locked-out desk.
    const deskOut = f('tk-desk-response');
    $('[data-tk="advance"]')?.addEventListener('click', () => {
      if (!form.id && !save(true)) return;
      const t = tkGet(); const it = t.items.find((x) => x.id === form.id); const K = KINDS[form.kind];
      it.status = Math.min(K.statuses.length - 1, (it.status || 1) + 1); form.status = it.status; tkSet(t); render(); drawDrafts();
      notify('ticket.status', { num: it.num, status: K.statuses[it.status] }, 'history');
      if (deskOut) deskOut.hidden = it.status < 2;
    });
    $('[data-tk="copyorigin"]')?.addEventListener('click', () => copyText(location.origin));
    $('[data-tk="removelocks"]')?.addEventListener('click', async (e) => {
      const n = locks.length;
      const ok = await confirmGate({ title: 'Remove every lock on this site?', what: `All ${n} locks are removed from this browser, on every page, without their PINs, passwords or codes.`, detail: 'Settings, authenticator entries and drafts are kept. This is the only thing this button deletes.', severity: 'high', word: 'UNLOCK', anchor: e.currentTarget });
      if (!ok) return;
      locks = []; openNow.clear(); sessSet({}); saveLocks(); applyLocks(); emitLocks(); notify('lock.allremoved', { n }, 'lock');
    });

    // Drafts list.
    const list = f('draftlist'); const sel = new Set();
    function drawDrafts() {
      const t = tkGet();
      list.replaceChildren(...(t.items.length ? t.items.map((it) => {
        const K = KINDS[it.kind] || KINDS.bug; const status = K.statuses[it.status] || K.statuses[0];
        const box = h('input', { type: 'checkbox', 'aria-label': `Select ${it.num}`, onchange: (e) => { if (e.target.checked) sel.add(it.id); else sel.delete(it.id); } }); box.checked = sel.has(it.id);
        return h('div.uhs-item', { 'data-id': it.id, 'data-search': `${it.num} ${K.name} ${it.title} ${status} ${it.actual || ''}` }, box,
          h('span.uh-led.small', h('span', it.num)), h('div.grow', h('b', it.title || '(no title)'), h('div.small.muted', `${K.name} · ${new Date(it.updated || it.created).toLocaleString([], { dateStyle: 'medium', timeStyle: 'short' })}`)),
          h('span.tag', status),
          h('div.row.uhl-rowkeys', h('button.chip', { type: 'button', onclick: () => load(it) }, 'Load'),
            h('button.chip', { type: 'button', onclick: () => { const all = tkGet(); const x = all.items.find((y) => y.id === it.id); x.status = Math.min(K.statuses.length - 1, (x.status || 0) + 1); tkSet(all); drawDrafts(); if (form.id === it.id) { form.status = x.status; render(); } notify('ticket.status', { num: x.num, status: K.statuses[x.status] }, 'history'); } }, 'Next status')));
      }) : [h('p.small.muted', 'No drafts yet. Saved drafts appear here, kept in this browser only.')]));
      const w = list.parentElement.querySelector('.searchwrap'); w?._search?.refresh();
    }
    f('draft-all')?.addEventListener('change', (e) => { $$('.uhs-item', list).filter((r) => !r.hidden).forEach((r) => { $('input', r).checked = e.target.checked; if (e.target.checked) sel.add(r.dataset.id); else sel.delete(r.dataset.id); }); });
    $('[data-dr="delete"]')?.addEventListener('click', async (e) => {
      const ids = [...sel]; if (!ids.length) return;
      const ok = await confirmGate({ title: `Delete ${ids.length} draft${ids.length > 1 ? 's' : ''}?`, what: `${tkGet().items.filter((x) => ids.includes(x.id)).map((x) => x.num).join(', ')} are deleted from this browser. Anything already opened on GitHub stays on GitHub.`, severity: 'medium', anchor: e.currentTarget });
      if (!ok) return;
      const t = tkGet(); t.items = t.items.filter((x) => !ids.includes(x.id)); tkSet(t); ids.forEach((i) => sel.delete(i)); if (ids.includes(form.id)) fresh(); drawDrafts(); notify('ticket.deleted', { n: ids.length }, 'check');
    });
    $('[data-dr="close"]')?.addEventListener('click', () => { const t = tkGet(); let n = 0; t.items.forEach((x) => { if (sel.has(x.id)) { x.status = (KINDS[x.kind] || KINDS.bug).statuses.length - 1; n++; } }); tkSet(t); drawDrafts(); if (n) notify('ticket.status', { num: `${n}`, status: 'done' }, 'history'); });
    $('[data-dr="export"]')?.addEventListener('click', () => { const t = tkGet(); const items = sel.size ? t.items.filter((x) => sel.has(x.id)) : t.items; download('support-drafts.json', JSON.stringify({ exported: new Date().toISOString(), items }, null, 2)); notify('ticket.export', { n: items.length }, 'check'); });
    const topic = new URLSearchParams(location.search).get('topic');
    setKind(topic === 'locked' ? 'locked' : 'bug'); drawDrafts();
  }

  // ---------- Authenticator section ----------
  function authenticatorPage() {
    const list = document.getElementById('authlist'); if (!list) return;
    const selfOut = document.getElementById('auth-selftest');
    const sel = new Set(); const codeCache = new Map();
    if (!core.hasCrypto()) { selfOut.textContent = say('auth.nocrypto'); }
    else core.selfTest().then(({ pass, total }) => { selfOut.className = `tag ${pass === total ? 'ok' : 'err'}`; selfOut.textContent = `RFC 6238 test vectors: ${pass} of ${total} pass (SHA-1, SHA-256, SHA-512 at 6 and 8 digits)`; });
    // Adding: four routes.
    const tabs = $$('#auth-tabs .seg'); const panes = $$('[data-pane]');
    tabs.forEach((b) => b.addEventListener('click', () => { tabs.forEach((x) => x.setAttribute('aria-checked', String(x === b))); panes.forEach((p) => { p.hidden = p.dataset.pane !== b.dataset.tab; }); }));
    document.getElementById('auth-uri-add')?.addEventListener('click', () => {
      const e = core.parseOtpauth(document.getElementById('auth-uri').value); if (!e) { notify('auth.bad', {}, 'warning'); return; }
      addAuthEntry({ ...e, group: document.getElementById('auth-group').value || 'General' }); document.getElementById('auth-uri').value = '';
    });
    document.getElementById('auth-man-add')?.addEventListener('click', () => {
      const v = (id) => document.getElementById(id).value;
      const secret = v('auth-secret').toUpperCase().replace(/[\s=-]/g, '');
      if (!core.b32decode(secret)) { notify('auth.bad', {}, 'warning'); return; }
      addAuthEntry({ issuer: v('auth-issuer'), account: v('auth-account'), secret, algo: v('auth-algo'), digits: Number(v('auth-digits')), period: Math.max(1, Math.min(600, Number(v('auth-period')) || 30)), group: v('auth-group') || 'General' });
      document.getElementById('auth-secret').value = '';
    });
    document.getElementById('auth-secret-show')?.addEventListener('change', (e) => { document.getElementById('auth-secret').type = e.target.checked ? 'text' : 'password'; });
    const canScan = 'BarcodeDetector' in window;
    $$('[data-scan-state]').forEach((el) => { el.textContent = canScan ? 'This browser can read QR codes. Nothing leaves your device.' : 'This browser has no built-in QR reader, so this route is not available here. Paste the otpauth link or type the secret instead.'; el.className = `tag ${canScan ? 'ok' : 'err'}`; });
    async function fromDetected(codes) {
      const raw = (codes || []).map((c) => c.rawValue).find((x) => /^otpauth:/i.test(x));
      if (!raw) { notify('auth.noqr', {}, 'warning'); return false; }
      const e = core.parseOtpauth(raw); if (!e) { notify('auth.bad', {}, 'warning'); return false; }
      addAuthEntry({ ...e, group: document.getElementById('auth-group').value || 'General' }); return true;
    }
    document.getElementById('auth-file')?.addEventListener('change', async (ev) => {
      const file = ev.target.files[0]; ev.target.value = ''; if (!file) return;
      if (!canScan) { notify('auth.noscan', {}, 'warning'); return; }
      try { const bmp = await createImageBitmap(file); await fromDetected(await new window.BarcodeDetector({ formats: ['qr_code'] }).detect(bmp)); } catch { notify('auth.noqr', {}, 'warning'); }
    });
    document.getElementById('auth-paste')?.addEventListener('click', async () => {
      try {
        const items = await navigator.clipboard.read();
        for (const it of items) {
          const type = it.types.find((t) => t.startsWith('image/'));
          if (type) { if (!canScan) { notify('auth.noscan', {}, 'warning'); return; } await fromDetected(await new window.BarcodeDetector({ formats: ['qr_code'] }).detect(await createImageBitmap(await it.getType(type)))); return; }
          if (it.types.includes('text/plain')) { const txt = await (await it.getType('text/plain')).text(); const e = core.parseOtpauth(txt); if (e) { addAuthEntry({ ...e, group: document.getElementById('auth-group').value || 'General' }); return; } }
        }
        notify('auth.noqr', {}, 'warning');
      } catch { notify('auth.noscan', {}, 'warning'); }
    });
    let stream = null; let scanT = 0;
    const video = document.getElementById('auth-video');
    const stopCam = () => { clearInterval(scanT); stream?.getTracks().forEach((t) => t.stop()); stream = null; if (video) { video.srcObject = null; video.hidden = true; } };
    document.getElementById('auth-cam')?.addEventListener('click', async () => {
      if (!canScan || !navigator.mediaDevices?.getUserMedia) { notify('auth.noscan', {}, 'warning'); return; }
      try {
        stream = await navigator.mediaDevices.getUserMedia({ video: { facingMode: 'environment' } }); video.srcObject = stream; video.hidden = false; await video.play();
        const det = new window.BarcodeDetector({ formats: ['qr_code'] });
        scanT = setInterval(async () => { try { const c = await det.detect(video); if (c.length && c.some((x) => /^otpauth:/i.test(x.rawValue))) { stopCam(); await fromDetected(c); } } catch { /* keep looking */ } }, 400);
      } catch { stopCam(); notify('auth.noscan', {}, 'warning'); }
    });
    document.getElementById('auth-cam-stop')?.addEventListener('click', stopCam);

    // The list: live codes, countdown, next-code peek, copy, reorder, groups, bulk actions.
    function draw() {
      const a = authGet();
      list.replaceChildren(...(a.entries.length ? a.entries.map((e, i) => {
        const box = h('input', { type: 'checkbox', 'aria-label': `Select ${e.issuer} ${e.account}`, onchange: (ev) => { if (ev.target.checked) sel.add(e.id); else sel.delete(e.id); } }); box.checked = sel.has(e.id);
        const code = h('output.uhs-code', { 'data-uhcode': e.id, 'aria-live': 'polite', 'aria-label': `Current code for ${e.issuer || e.account}` }, '······');
        const ring = h('span.uhs-count', { 'data-uhcount': e.id }, h('span.uhs-dial', { 'aria-hidden': 'true' }), h('span.uhs-secs', '--'));
        const next = h('span.small.muted.uhs-next', { 'data-uhnext': e.id }, 'next ······');
        const move = (d) => () => { const all = authGet(); const j = i + d; if (j < 0 || j >= all.entries.length) return; [all.entries[i], all.entries[j]] = [all.entries[j], all.entries[i]]; authSet(all); draw(); };
        return h('div.uhs-item.uhs-auth', { 'data-id': e.id, 'data-search': `${e.issuer} ${e.account} ${e.group} ${e.algo}` }, box,
          h('div.grow', h('b', e.issuer || '(no issuer)'), h('div.small.muted', `${e.account || ''} · ${e.group} · ${e.algo}, ${e.digits} digits, ${e.period} s`)),
          h('div.uhs-codebox', code, h('div.row', ring, next)),
          h('div.row.uhl-rowkeys', h('button.chip', { type: 'button', onclick: () => copyText(codeCache.get(e.id) || '') }, ic('copy', 14), 'Copy'),
            h('button.iconkey.small', { type: 'button', 'aria-label': 'Move up', onclick: move(-1) }, '▲'), h('button.iconkey.small', { type: 'button', 'aria-label': 'Move down', onclick: move(1) }, '▼')));
      }) : [h('p.small.muted', 'No entries yet. Add one above: paste an otpauth link, type a secret, or read a QR code.')]));
      list.parentElement.querySelector('.searchwrap')?._search?.refresh();
      codeCache.clear(); tick(true);
    }
    let busy = false;
    async function tick(force) {
      if (busy || !core.hasCrypto()) return; busy = true;
      const now = Date.now() / 1000;
      for (const e of authGet().entries) {
        const left = e.period - (Math.floor(now) % e.period);
        const cnt = list.querySelector(`[data-uhcount="${e.id}"]`); if (cnt) { $('.uhs-secs', cnt).textContent = `${left} s`; cnt.style.setProperty('--k', left / e.period); cnt.classList.toggle('low', left <= 5); }
        const ctr = Math.floor(now / e.period);
        if (force || codeCache.get(`${e.id}:ctr`) !== ctr) {
          const key = core.b32decode(e.secret); if (!key) continue;
          const c = await core.hotp(key, ctr, e.algo, e.digits); const n = await core.hotp(key, ctr + 1, e.algo, e.digits);
          codeCache.set(e.id, c); codeCache.set(`${e.id}:ctr`, ctr);
          const out = list.querySelector(`[data-uhcode="${e.id}"]`); if (out) out.textContent = c.length > 6 ? c.replace(/(\d{4})(?=\d)/, '$1 ') : c.replace(/(\d{3})(?=\d)/, '$1 ');
          const nx = list.querySelector(`[data-uhnext="${e.id}"]`); if (nx) nx.textContent = `next ${n}`;
        }
      }
      busy = false;
    }
    setInterval(tick, 1000);
    Site.on('uh-auth', draw);
    document.getElementById('auth-all')?.addEventListener('change', (ev) => { $$('.uhs-item', list).filter((r) => !r.hidden).forEach((r) => { $('input', r).checked = ev.target.checked; if (ev.target.checked) sel.add(r.dataset.id); else sel.delete(r.dataset.id); }); });
    $('[data-au="delete"]')?.addEventListener('click', async (ev) => {
      const ids = [...sel]; if (!ids.length) return;
      const names = authGet().entries.filter((x) => ids.includes(x.id)).map((x) => x.issuer || x.account).join(', ');
      const ok = await confirmGate({ title: `Remove ${ids.length} authenticator entr${ids.length > 1 ? 'ies' : 'y'}?`, what: `${names}: the secrets are deleted from this browser. If an account still needs these codes and you have no other copy, you could be locked out of it.`, severity: 'high', word: 'REMOVE', anchor: ev.currentTarget });
      if (!ok) return;
      const a = authGet(); a.entries = a.entries.filter((x) => !ids.includes(x.id)); authSet(a); ids.forEach((i) => sel.delete(i)); draw(); notify('auth.removed', { n: ids.length }, 'check');
    });
    $('[data-au="group"]')?.addEventListener('click', () => { const g = clip(document.getElementById('auth-moveto').value || 'General', 30); const a = authGet(); let n = 0; a.entries.forEach((x) => { if (sel.has(x.id)) { x.group = g; n++; } }); authSet(a); draw(); if (n) notify('auth.grouped', { n, group: g }, 'check'); });
    $('[data-au="sort"]')?.addEventListener('click', () => { const a = authGet(); a.entries.sort((x, y) => `${x.group} ${x.issuer}`.localeCompare(`${y.group} ${y.issuer}`)); authSet(a); draw(); });
    $('[data-au="export"]')?.addEventListener('click', () => {
      const a = authGet(); const items = a.entries.filter((x) => !sel.size || sel.has(x.id));
      download('authenticator-without-secrets.json', JSON.stringify({ note: 'Secrets were left out of this export on purpose. Use Export with secrets to include them.', omitted: ['secret'], entries: items.map(({ secret, ...rest }) => rest) }, null, 2));
      notify('auth.export', { n: items.length }, 'check');
    });
    $('[data-au="exportsecrets"]')?.addEventListener('click', async (ev) => {
      const a = authGet(); const items = a.entries.filter((x) => !sel.size || sel.has(x.id)); if (!items.length) return;
      const ok = await confirmGate({ title: 'Export secrets in plain text?', what: `A file with ${items.length} usable secrets in plain text is saved to your device. Anyone who gets that file can make your codes.`, severity: 'high', word: 'SECRETS', anchor: ev.currentTarget });
      if (!ok) return;
      download('authenticator-WITH-SECRETS.json', JSON.stringify({ warning: 'This file contains usable secrets in plain text.', entries: items.map((e) => ({ ...e, otpauth: core.buildOtpauth(e) })) }, null, 2));
      notify('auth.exportsecrets', { n: items.length }, 'warning');
    });
    // Clock check: compares with the Date header of this same site (no secret is involved).
    document.getElementById('auth-clock')?.addEventListener('click', async () => {
      const out = document.getElementById('auth-clockout');
      try {
        const t0 = Date.now(); const r = await fetch(`${location.pathname}?clock=${t0}`, { method: 'HEAD', cache: 'no-store' }); const t1 = Date.now();
        const server = Date.parse(r.headers.get('date') || ''); if (!server) throw new Error('no date');
        const off = Math.round(((t0 + t1) / 2 - server) / 1000); const abs = Math.abs(off);
        if (abs > 20) { out.className = 'tag err'; out.textContent = say('auth.skew', { secs: abs }); notify('auth.skew', { secs: abs }, 'warning'); }
        else { out.className = 'tag ok'; out.textContent = say('auth.clockok', { secs: Math.max(2, abs) }); notify('auth.clockok', { secs: Math.max(2, abs) }, 'check'); }
      } catch { out.className = 'tag err'; out.textContent = say('auth.clockfail'); notify('auth.clockfail', {}, 'warning'); }
    });
    draw();
  }

  // ---------- Pairing bench and phone link ----------
  function pairPage() {
    const bench = document.getElementById('pair-otp'); const phone = document.getElementById('pair-settings');
    if (bench) {
      let e = null;
      const out = document.getElementById('pair-otp-out');
      document.getElementById('pair-otp-new')?.addEventListener('click', () => {
        e = { issuer: 'Material aws-nuke site', account: `pairing test ${new Date().toLocaleDateString()}`, secret: core.b32encode(core.randomBytes(20)), algo: 'SHA1', digits: 6, period: 30 };
        const uri = core.buildOtpauth(e);
        const reveal = h('div.uhl-reveal', { hidden: true }, qrSvg(uri, `QR code for a pairing test: issuer ${e.issuer}, account ${e.account}, SHA-1, 6 digits, every 30 seconds`),
          h('div.uhl-secret', h('div.small.muted', 'Secret (base32) · SHA-1 · 6 digits · every 30 seconds'), h('code.mono', core.group(e.secret)), h('button.chip', { type: 'button', onclick: () => copyText(e.secret) }, ic('copy', 14), 'Copy secret')));
        const showBtn = h('button.btn.tonal.small', { type: 'button', onclick: () => { reveal.hidden = false; showBtn.remove(); } }, ic('eye', 16), 'Show the QR code and secret');
        const code = h('input.uhs-in', { type: 'text', inputmode: 'numeric', maxlength: 6, autocomplete: 'one-time-code', 'aria-label': 'Code your app shows now', placeholder: '6-digit code' });
        const state = h('span.tag.err', 'Not paired yet');
        const keep = h('button.chip', { type: 'button', disabled: true, onclick: () => { addAuthEntry({ ...e, group: 'Pairing tests' }); keep.disabled = true; } }, ic('plus', 14), 'Also keep it in this site\'s authenticator');
        out.replaceChildren(h('p.small', 'A new secret was made in your browser. Reveal it, scan it with your phone\'s authenticator app, then type the code the app shows.'), showBtn, reveal,
          h('div.row', code, h('button.btn.small', { type: 'button', onclick: async () => {
            if (!core.hasCrypto()) { notify('auth.nocrypto', {}, 'warning'); return; }
            const ok = await core.verifyTotp(core.b32decode(e.secret), code.value, e);
            state.className = ok ? 'tag ok' : 'tag err'; state.textContent = ok ? 'Paired: codes match' : 'Not paired yet'; keep.disabled = !ok; notify(ok ? 'auth.pairok' : 'auth.pairbad', {}, ok ? 'check' : 'warning');
          } }, 'Check code'), state), keep);
      });
    }
    if (phone) {
      const out = document.getElementById('pair-settings-out');
      document.getElementById('pair-settings-make')?.addEventListener('click', () => {
        const s = portableSettings(); const link = settingsLink();
        const rows = Object.entries(s).map(([k, v]) => { const def = Site.REG.settings.find((x) => x.key === k); return h('li', `${def ? def.t : k}: ${def && def.fmt ? def.fmt(v) : JSON.stringify(v)}`); });
        out.replaceChildren(qrSvg(link, `QR code with a link to this website that carries ${rows.length} site settings`),
          h('div', h('p.small', rows.length ? `It carries ${rows.length} setting${rows.length > 1 ? 's' : ''} that differ from the defaults:` : 'All your settings are the defaults, so the link carries none.'), h('ul.small', rows),
            h('p.small.muted', 'Not included: locks, authenticator secrets, support drafts. The phone shows what the link carries and asks before applying it.'),
            h('div.row', h('button.chip', { type: 'button', onclick: () => copyText(link) }, ic('copy', 14), 'Copy link'))));
        notify('qr.ready', {}, 'link');
      });
    }
  }

  // ---------- Ladder section on the support page ----------
  function ladderSection() {
    const b = document.getElementById('ladder-budget'); if (!b) return;
    const draw = () => { const x = ladderBudget(); b.textContent = `${x.used} of ${x.max} ladder uses in the last hour`; };
    draw(); setInterval(draw, 15000);
    document.getElementById('ladder-practice')?.addEventListener('click', () => ladder({ practice: true }));
    const sch = document.getElementById('ladder-school'); if (sch) sch.textContent = Site.school() ? 'School mode is on, so the ladder starts at the sums.' : 'School mode is off, so the ladder starts with the dim sum question.';
  }

  // =====================================================================================
  // Pricing page: the live list of what this site stores in your browser
  // =====================================================================================
  const KNOWN = {
    'man-site': 'Site settings: theme, accent, motion, layout, sound, language, funny levels, tour progress.',
    'uh-locks': 'Toy locks: what is locked, salted hashes of PINs and passwords, and the code secret for locks that use one.',
    'uh-auth': 'Authenticator entries, including their secrets, in plain text in this browser.',
    'uh-tickets': 'Support ticket drafts.',
    'uh-ladder': 'When the unlock ladder was used, to keep its limit of three an hour.',
    'uh-school': 'School mode on or off.',
    'uh-lock-open': 'Locks you unlocked for 15 minutes, in this tab only.',
    'man-site-history': 'Undo history for the look editor.',
    'man-site-look-presets': 'Look presets you saved in the look editor.',
    'man-site-styleclip': 'A style you copied in the look editor, ready to paste.',
    'man-site-logo-img': 'A logo picture you chose for this site, kept in this browser only.',
    'man-toolbox': 'Your toolbox page settings and saved items.',
    'man-rels': 'A five-minute copy of the release list read from GitHub, in this tab only.',
    'man-status': 'A short-lived copy of the project status read from GitHub, in this tab only.',
  };
  const knownText = (k) => KNOWN[k] || (/^uh-records-/.test(k) ? 'Records pages: your notes, history, queue, changelog, trash and similar, kept in this browser.' : '');
  const ours = (k) => /^(man-|uh-)/.test(k);
  function storedPage() {
    const list = document.getElementById('storedlist'); if (!list) return;
    const sumOut = document.getElementById('stored-sum');
    function rowsFor(area, name) {
      const out = []; let s; try { s = window[area]; } catch { return out; }
      if (!s) return out;
      for (let i = 0; i < s.length; i++) { const k = s.key(i); const v = s.getItem(k) || ''; out.push({ area, name, k, size: new Blob([k, v]).size }); }
      return out;
    }
    function draw() {
      const all = [...rowsFor('localStorage', 'Kept until cleared'), ...rowsFor('sessionStorage', 'This tab only')].sort((a, b) => Number(ours(b.k)) - Number(ours(a.k)) || a.k.localeCompare(b.k));
      const mine = all.filter((r) => ours(r.k));
      sumOut.textContent = `${mine.length} item${mine.length === 1 ? '' : 's'} from this site, ${mine.reduce((n, r) => n + r.size, 0)} bytes. No cookies.`;
      list.replaceChildren(...(all.length ? all.map((r) => h('div.uhs-item', { 'data-search': `${r.k} ${knownText(r.k)} ${r.name}` },
        h('span.lamp' + (ours(r.k) ? '.on.amber' : '')), h('div.grow', h('b.mono', r.k), h('div.small.muted', ours(r.k) ? (knownText(r.k) || 'Saved by another part of this site.') : 'Not this site\'s: another page at the same web address saved it. Left alone.')),
        h('span.tag', `${r.name} · ${r.size} B`),
        ours(r.k) ? h('button.chip', { type: 'button', onclick: (e) => clearKey(r, e.currentTarget) }, ic('x', 14), 'Clear') : null)) : [h('p.small.muted', 'This site stores nothing in your browser right now.')]));
      list.parentElement.querySelector('.searchwrap')?._search?.refresh();
    }
    async function clearKey(r, anchor) {
      const ok = await confirmGate({ title: `Clear ${r.k}?`, what: `${knownText(r.k) || 'This item.'} It is deleted from this browser.`, detail: r.k === 'uh-locks' ? 'Every lock goes with it.' : r.k === 'uh-auth' ? 'Every authenticator secret goes with it. Keep another copy if an account still needs them.' : '', severity: r.k === 'uh-auth' || r.k === 'uh-locks' ? 'high' : 'medium', word: 'CLEAR', anchor });
      if (!ok) return;
      try { window[r.area].removeItem(r.k); } catch { /* blocked */ }
      if (r.k === 'man-site') { resetAllSettings(); try { localStorage.removeItem('man-site'); } catch { /* blocked */ } }
      if (r.k === 'uh-locks') { locks = []; applyLocks(); emitLocks(); }
      if (r.k === 'uh-lock-open') { openNow.clear(); applyLocks(); }
      notify('store.cleared', { key: r.k }, 'check'); draw();
    }
    document.getElementById('stored-refresh')?.addEventListener('click', draw);
    document.getElementById('stored-clearall')?.addEventListener('click', async (e) => {
      const keys = [...rowsFor('localStorage', ''), ...rowsFor('sessionStorage', '')].filter((r) => ours(r.k)); if (!keys.length) return;
      const ok = await confirmGate({ title: 'Clear everything this site stored?', what: `${keys.length} items are deleted from this browser: settings, locks, authenticator secrets, support drafts and the rest. Other sites at the same address are left alone.`, detail: 'The page reloads afterwards, like a first visit.', severity: 'high', word: 'CLEAR', anchor: e.currentTarget });
      if (!ok) return;
      keys.forEach((r) => { try { window[r.area].removeItem(r.k); } catch { /* blocked */ } });
      notify('store.allcleared', { n: keys.length }, 'check');
      setTimeout(() => { try { localStorage.removeItem('man-site'); } catch { /* blocked */ } location.reload(); }, 1400);
    });
    addEventListener('storage', draw); Site.on('changed', () => setTimeout(draw, 50));
    draw();
  }

  // =====================================================================================
  // Start
  // =====================================================================================
  let started = false;
  function start() {
    if (started) return; started = true;
    tagSettings(); applyLocks(); enforcePins(); offerImport(); wireExplains();
    if (page === 'support') { supportPage(); authenticatorPage(); pairPage(); ladderSection(); }
    if (page === 'pricing') storedPage();
  }
  // Every module script has run by the time the document finishes parsing, so their settings get tagged too.
  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', () => setTimeout(start, 0)); else setTimeout(start, 0);
})();
