'use strict';
// Deployment app UI: instances, the deploy wizard, targets, bundled source, settings, help.
(function () {
  const hashToken = (location.hash.match(/t=([0-9a-f]+)/) || [])[1];
  if (hashToken) { sessionStorage.setItem('t', hashToken); history.replaceState(null, '', location.pathname); }
  const TOKEN = sessionStorage.getItem('t') || '';
  const $ = (s, r = document) => r.querySelector(s);
  const esc = (s) => String(s == null ? '' : s).replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
  const view = $('#view');
  let S = null;
  let route = 'instances';
  let timer = null;
  const searches = {};
  const wiz = { step: 0, target: 'local', name: '', port: '', lan: false, source: 'registry', ssh: { host: '', user: '', port: 22 }, errors: {}, job: null };

  async function api(path, body) {
    const opts = { headers: { 'x-app-token': TOKEN } };
    if (body !== undefined) { opts.method = 'POST'; opts.headers['content-type'] = 'application/json'; opts.body = JSON.stringify(body); }
    const r = await fetch(path, opts);
    const data = await r.json().catch(() => ({ error: 'No answer.' }));
    if (r.status === 401) toast('This window lost its sign-in. Close and open the app again.');
    return Object.assign({ status: r.status }, data);
  }

  function toast(text) {
    const t = document.createElement('div');
    t.className = 'toast'; t.textContent = text;
    $('#toasts').appendChild(t);
    setTimeout(() => t.remove(), 5000);
  }

  function applyPrefs() {
    const p = (S && S.prefs) || {};
    document.documentElement.classList.toggle('light', p.theme === 'light');
    document.documentElement.classList.toggle('calm', p.motion === 'reduced');
    document.documentElement.classList.toggle('compact', p.density === 'compact');
  }

  async function load(fresh) {
    S = await api('/api/state' + (fresh ? '?fresh=1' : ''));
    applyPrefs();
    strip();
    $('#foot').textContent = `Version ${S.version || ''}` + (S.source && S.source.present ? ` · source ${S.source.short}` : '');
  }

  function lamp(text, tone) { return `<span class="lamp ${tone || ''}">${esc(text)}</span>`; }
  function seg(v, l) { return `<div class="seg7"><span class="digits">${esc(v)}</span><span class="lbl">${esc(l)}</span></div>`; }
  function strip() {
    const e = S.env || {};
    const running = (S.instances || []).filter((i) => i.state === 'running').length;
    $('#strip').innerHTML = seg(String((S.instances || []).length).padStart(2, '0'), 'Instances') + seg(String(running).padStart(2, '0'), 'Running')
      + `<div class="annun">${lamp('Docker', e.docker ? 'ok' : 'err')}${lamp('Engine', e.daemon ? 'ok' : (e.docker ? 'warn' : ''))}${lamp('Compose', e.compose ? 'ok' : '')}${lamp('SSH', e.ssh ? 'ok' : '')}${lamp('Source', S.source && S.source.present ? 'ok' : 'warn')}</div>`;
  }

  // ---------- search with regex builder ----------
  function searchBar(key, placeholder) {
    const s = searches[key] || (searches[key] = { q: '', rx: false, cs: false });
    return `<div class="searchwrap" data-search="${key}"><div class="searchx"><span aria-hidden="true">&#128269;</span><input type="search" aria-label="${esc(placeholder)}" placeholder="${esc(placeholder)}" value="${esc(s.q)}">`
      + `<button class="rxkey" data-k="cs" type="button" aria-pressed="${s.cs}" title="Match case">Aa</button><button class="rxkey" data-k="rx" type="button" aria-pressed="${s.rx}" title="Use a regular expression">.*  Regex</button></div>`
      + `<button class="btn outlined" data-rxb="${key}" type="button">Regex builder</button><span class="rxerr" role="alert"></span></div>`;
  }
  function matcher(key) {
    const s = searches[key] || { q: '' };
    if (!s.q) return () => true;
    if (s.rx) { try { const re = new RegExp(s.q, s.cs ? '' : 'i'); return (t) => re.test(t); } catch { return null; } }
    const q = s.cs ? s.q : s.q.toLowerCase();
    return (t) => (s.cs ? t : t.toLowerCase()).includes(q);
  }
  function wireSearch(key, redraw) {
    const box = view.querySelector(`[data-search="${key}"]`);
    if (!box) return;
    const input = box.querySelector('input');
    const err = box.querySelector('.rxerr');
    const check = () => { err.textContent = matcher(key) ? '' : 'That regular expression is not valid.'; };
    input.addEventListener('input', () => { searches[key].q = input.value; check(); redraw(); });
    box.querySelectorAll('.rxkey').forEach((b) => b.addEventListener('click', () => { searches[key][b.dataset.k] = !searches[key][b.dataset.k]; b.setAttribute('aria-pressed', searches[key][b.dataset.k]); check(); redraw(); }));
    box.querySelector('[data-rxb]').addEventListener('click', () => regexBuilder(key, () => { input.value = searches[key].q; box.querySelector('[data-k=rx]').setAttribute('aria-pressed', 'true'); check(); redraw(); }));
    check();
  }
  function regexBuilder(key, done) {
    const parts = [];
    const pieces = [['Starts with', (v) => '^' + escRe(v)], ['Contains', (v) => escRe(v)], ['Ends with', (v) => escRe(v) + '$'], ['Any digits', () => '\\d+'], ['Any text', () => '.*'], ['One of (a,b,c)', (v) => '(' + v.split(',').map((x) => escRe(x.trim())).filter(Boolean).join('|') + ')']];
    const dlg = $('#dlg');
    const render = () => {
      const pat = parts.join('');
      let ok = true; try { new RegExp(pat); } catch { ok = false; }
      dlg.innerHTML = `<h2 style="margin-top:0">Regex builder</h2><div class="rxb"><div class="field">Text for the next piece<input id="rxv" placeholder="for example nuke-"></div>
        <div class="pieces">${pieces.map((p, i) => `<button class="btn tonal" data-p="${i}" type="button">${esc(p[0])}</button>`).join('')}</div>
        <div class="field">Pattern<input id="rxp" class="mono" value="${esc(pat)}"></div><div class="${ok ? 'muted small' : 'rxerr'}">${ok ? 'Valid pattern.' : 'Not a valid pattern yet.'}</div>
        <div class="row tight" style="justify-content:flex-end"><button class="btn text" data-x="clear" type="button">Clear</button><button class="btn outlined" data-x="cancel" type="button">Cancel</button><button class="btn filled" data-x="use" type="button" ${ok ? '' : 'disabled'}>Use this pattern</button></div></div>`;
      dlg.querySelectorAll('[data-p]').forEach((b) => b.addEventListener('click', () => { parts.push(pieces[b.dataset.p][1]($('#rxv', dlg).value || '')); render(); }));
      $('#rxp', dlg).addEventListener('change', (e) => { parts.length = 0; parts.push(e.target.value); render(); });
      dlg.querySelector('[data-x=clear]').onclick = () => { parts.length = 0; render(); };
      dlg.querySelector('[data-x=cancel]').onclick = () => dlg.close();
      dlg.querySelector('[data-x=use]').onclick = () => { searches[key].q = $('#rxp', dlg).value; searches[key].rx = true; dlg.close(); done(); };
    };
    render(); dlg.showModal();
  }
  const escRe = (s) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');

  // ---------- views ----------
  const TITLES = { instances: ['Instances', 'Every web app this app deployed, in one place'], deploy: ['New instance', 'Pick a target, set it up, deploy with one click'], targets: ['Targets', 'Where an instance can run, and what each one needs'], source: ['Bundled source', 'The exact source this app was built from'], settings: ['Settings', 'Appearance, motion and help'], help: ['Help', 'How deploying works'] };

  function go(r) {
    route = r;
    document.querySelectorAll('.nav').forEach((n) => n.classList.toggle('on', n.dataset.go === r));
    $('#title').textContent = TITLES[r][0]; $('#sub').textContent = TITLES[r][1];
    clearInterval(timer);
    render();
    if (r === 'instances') timer = setInterval(async () => { await load(); if (route === 'instances' && !$('#dlg').open) render(); }, 6000);
    view.focus();
  }

  function render() { ({ instances, deploy, targets, source, settings, help })[route](); }

  function stateTone(i) { return i.state === 'running' ? (i.health && i.health !== 'healthy' ? 'warn' : 'ok') : i.state === 'exited' ? '' : i.state === 'missing' ? 'err' : 'warn'; }

  function instances() {
    const list = S.instances || [];
    const f = searches.inst ? searches.inst.filter || 'all' : 'all';
    view.innerHTML = searchBar('inst', 'Search instances by name, target or address')
      + `<div class="row tight" role="group" aria-label="Filter">${['all', 'running', 'stopped', 'local', 'ssh'].map((k) => `<button class="btn ${f === k ? 'tonal' : 'text'}" data-f="${k}" type="button">${esc({ all: 'All', running: 'Running', stopped: 'Stopped', local: 'This computer', ssh: 'SSH' }[k])}</button>`).join('')}</div>`
      + `<div class="card" id="instcard"></div>`;
    const draw = () => {
      const m = matcher('inst');
      const rows = list.filter((i) => m && m(`${i.name} ${i.target} ${i.address} ${i.image}`)).filter((i) => f === 'all' || (f === 'running' ? i.state === 'running' : f === 'stopped' ? i.state !== 'running' : i.target === f));
      $('#instcard').innerHTML = !list.length ? `<h2>No instances yet</h2><p class="muted">Deploy the web app to this computer or another one in a few clicks.</p><button class="btn filled" data-go2="deploy" type="button">New instance</button>`
        : `<table><thead><tr><th>Name</th><th>Target</th><th>Address</th><th>Image</th><th>State</th><th><span class="sr">Actions</span></th></tr></thead><tbody>${rows.map((i) => `<tr>
          <td><span class="led ${stateTone(i)}" aria-hidden="true"></span> <b>${esc(i.name)}</b></td><td>${esc(i.target === 'ssh' ? `SSH ${i.ssh.user}@${i.ssh.host}` : 'This computer')}</td>
          <td class="mono">${esc(i.address)}</td><td class="mono small">${esc(i.source === 'bundled' ? 'built from source' : 'published image')}</td>
          <td><span class="pill ${stateTone(i)}">${esc(i.state)}${i.health ? ' · ' + esc(i.health) : ''}</span></td>
          <td><div class="row tight"><button class="btn tonal" data-open="${i.id}" type="button">Open</button>${i.state === 'running' ? `<button class="btn text" data-a="stop" data-id="${i.id}" type="button">Stop</button>` : `<button class="btn text" data-a="start" data-id="${i.id}" type="button">Start</button>`}<button class="btn text" data-a="update" data-id="${i.id}" type="button">Update</button><button class="btn text" data-logs="${i.id}" type="button">Logs</button><button class="btn text" data-rm="${i.id}" type="button">Remove</button></div></td></tr>`).join('') || '<tr><td colspan="6" class="muted">Nothing matches this search.</td></tr>'}</tbody></table>
          <p class="muted small">Only instances this app created are listed and changed. Each has its own name, port and data volume.</p>`;
      wireRows();
    };
    wireSearch('inst', draw);
    view.querySelectorAll('[data-f]').forEach((b) => b.addEventListener('click', () => { searches.inst.filter = b.dataset.f; instances(); }));
    draw();
  }

  function wireRows() {
    view.querySelectorAll('[data-go2]').forEach((b) => b.addEventListener('click', () => go(b.dataset.go2)));
    view.querySelectorAll('[data-open]').forEach((b) => b.addEventListener('click', () => { const i = S.instances.find((x) => x.id === b.dataset.open); window.open(i.address, '_blank'); }));
    view.querySelectorAll('[data-a]').forEach((b) => b.addEventListener('click', async () => { const r = await api(`/api/instances/${b.dataset.id}/${b.dataset.a}`, {}); if (r.error) toast(r.error); else jobDialog(r.job); }));
    view.querySelectorAll('[data-logs]').forEach((b) => b.addEventListener('click', async () => { const r = await api(`/api/instances/${b.dataset.logs}/logs`); const dlg = $('#dlg'); dlg.innerHTML = `<h2 style="margin-top:0">Logs</h2><div class="console" style="max-height:60vh">${esc(r.text || r.error || 'No output.').replace(/\n/g, '<br>')}</div><div class="row tight" style="justify-content:flex-end;margin-top:12px"><button class="btn filled" type="button">Close</button></div>`; dlg.querySelector('button').onclick = () => dlg.close(); dlg.showModal(); }));
    view.querySelectorAll('[data-rm]').forEach((b) => b.addEventListener('click', () => removeDialog(S.instances.find((x) => x.id === b.dataset.rm))));
  }

  function removeDialog(i) {
    const dlg = $('#dlg');
    dlg.innerHTML = `<h2 style="margin-top:0">Remove ${esc(i.name)}?</h2><p class="muted">The container stops and is removed. Its data stays unless you also delete it.</p>
      <label class="switch"><input type="checkbox" id="deldata"><span class="track"><i class="lever"></i></span><span>Also delete its data (accounts, history, settings)</span></label>
      <div class="field" style="margin-top:14px">Type ${esc(i.name)} to confirm<input id="cfm" autocomplete="off"></div>
      <div class="row tight" style="justify-content:flex-end;margin-top:14px"><button class="btn outlined" data-x="c" type="button">Cancel</button><button class="btn danger hold" data-x="go" type="button" disabled><span class="hf"></span><span class="hl">Remove</span></button></div>`;
    const go = dlg.querySelector('[data-x=go]');
    const upd = () => { go.disabled = $('#cfm', dlg).value !== i.name; go.querySelector('.hl').textContent = $('#deldata', dlg).checked ? 'Hold to remove and delete data' : 'Remove'; };
    $('#cfm', dlg).addEventListener('input', upd); $('#deldata', dlg).addEventListener('change', upd);
    dlg.querySelector('[data-x=c]').onclick = () => dlg.close();
    const fire = async () => { const r = await api(`/api/instances/${i.id}/remove`, { confirm: $('#cfm', dlg).value, deleteData: $('#deldata', dlg).checked }); dlg.close(); if (r.error) toast(r.error); else jobDialog(r.job); };
    let t0 = 0; let raf = 0;
    const tick = () => { const p = Math.min(1, (Date.now() - t0) / 1500); go.querySelector('.hf').style.width = p * 100 + '%'; if (p >= 1) { stop(); fire(); } else raf = requestAnimationFrame(tick); };
    const stop = () => { cancelAnimationFrame(raf); go.querySelector('.hf').style.width = '0'; t0 = 0; };
    go.addEventListener('pointerdown', () => { if (go.disabled) return; if (!$('#deldata', dlg).checked) { fire(); return; } t0 = Date.now(); raf = requestAnimationFrame(tick); });
    go.addEventListener('pointerup', stop); go.addEventListener('pointerleave', stop);
    go.addEventListener('keydown', (e) => { if ((e.key === 'Enter' || e.key === ' ') && !go.disabled && !$('#deldata', dlg).checked) fire(); });
    dlg.showModal();
  }

  function jobPanel(j) {
    const t = (s) => (s.started ? Math.round(((s.ended || Date.now()) - s.started) / 1000) + ' s' : '');
    return `<div class="segbar" role="progressbar" aria-valuemin="0" aria-valuemax="100" aria-valuenow="${j.pct}" aria-label="${esc(j.title)}">${j.steps.map((s) => `<i class="${s.state}"><b></b></i>`).join('')}</div>
      <ul class="joblist">${j.steps.map((s) => `<li><span class="led ${s.state === 'done' ? 'ok' : s.state === 'failed' ? 'err' : s.state === 'running' ? 'warn' : ''}" aria-hidden="true"></span><span style="flex:1">${esc(s.name)}${s.note ? ` <span class="muted small mono">${esc(s.note)}</span>` : ''}</span><span class="muted small">${esc(s.state === 'waiting' ? 'Waiting' : t(s))}</span></li>`).join('')}</ul>
      ${j.error ? `<p class="rxerr" role="alert">${esc(j.error)}</p>` : ''}<div class="console" role="log" aria-label="Output">${j.lines.slice(-200).map((l) => `<div><span class="t">${new Date(l.t).toLocaleTimeString()}</span>${esc(l.line)}</div>`).join('') || '<div class="muted">Waiting for output</div>'}</div>`;
  }

  async function follow(j, paint) {
    let cur = j;
    const lines = j.lines.slice();
    while (cur.status === 'running') {
      await new Promise((r) => setTimeout(r, 1000));
      const n = await api(`/api/jobs/${j.id}?from=${lines.length}`);
      if (n.error) break;
      lines.push(...n.lines); n.lines = lines; cur = n;
      paint(cur);
    }
    return cur;
  }

  function jobDialog(j) {
    const dlg = $('#dlg');
    const paint = (x) => { dlg.innerHTML = `<h2 style="margin-top:0">${esc(x.title)}</h2>${jobPanel(x)}<div class="row tight" style="justify-content:flex-end;margin-top:12px">${x.status === 'running' ? '<button class="btn outlined" data-x="cancel" type="button">Cancel</button>' : ''}<button class="btn filled" data-x="close" type="button">${x.status === 'running' ? 'Hide' : 'Close'}</button></div>`;
      const c = dlg.querySelector('[data-x=cancel]'); if (c) c.onclick = () => api(`/api/jobs/${x.id}/cancel`, {});
      dlg.querySelector('[data-x=close]').onclick = () => dlg.close(); const con = dlg.querySelector('.console'); con.scrollTop = con.scrollHeight; };
    paint(j); if (!dlg.open) dlg.showModal();
    follow(j, (x) => dlg.open && paint(x)).then(async (x) => { if (dlg.open) paint(x); toast(`${x.title}: ${x.status === 'done' ? 'finished' : x.status}`); await load(); if (route === 'instances') render(); });
  }

  function deploy() {
    const steps = ['Target', 'Settings', 'Review', 'Deploy'];
    const ready = (S.targets || []).filter((t) => t.ready);
    if (!wiz.port) wiz.port = String(S.suggestedPort || 8740);
    let body = '';
    if (wiz.step === 0) {
      body = `<h2>Step 1 of 4: where should it run?</h2><div class="tgts">${S.targets.map((t) => `<button type="button" class="tgt${wiz.target === t.id ? ' on' : ''}" data-t="${t.id}" aria-pressed="${wiz.target === t.id}" ${t.ready ? '' : 'aria-disabled="true"'}><span class="row tight"><span class="led ${t.ready ? 'ok' : ''}" aria-hidden="true"></span><b style="flex:1">${esc(t.name)}</b><span class="pill ${t.ready ? 'ok' : ''}">${t.ready ? 'Ready' : 'Planned'}</span></span><span class="muted small">${esc(t.text)}</span>${t.reason ? `<span class="small" style="color:var(--warn)">${esc(t.reason)}</span>` : ''}</button>`).join('')}</div>`;
    } else if (wiz.step === 1) {
      const e = wiz.errors;
      const f = (id, label, val, extra = '') => `<label class="field">${esc(label)}<input id="${id}" value="${esc(val)}" ${extra}>${e[id] ? `<span class="err">${esc(e[id])}</span>` : ''}</label>`;
      body = `<h2>Step 2 of 4: settings</h2><div class="grid3">${f('name', 'Instance name', wiz.name, 'placeholder="nuke-web" autocomplete="off"')}${f('port', 'Port', wiz.port, 'inputmode="numeric"')}
        <label class="field">Image<select id="source"><option value="registry" ${wiz.source === 'registry' ? 'selected' : ''}>Published image (download)</option><option value="bundled" ${wiz.source === 'bundled' ? 'selected' : ''} ${S.source.present ? '' : 'disabled'}>Build from bundled source ${esc(S.source.short || '')}</option></select>${e.source ? `<span class="err">${esc(e.source)}</span>` : ''}</label></div>
        ${wiz.target === 'ssh' ? `<h2 style="margin-top:16px">The other computer</h2><div class="grid3">${f('host', 'Host name or address', wiz.ssh.host, 'autocomplete="off"')}${f('user', 'User name', wiz.ssh.user, 'autocomplete="off"')}${f('sshPort', 'SSH port', wiz.ssh.port, 'inputmode="numeric"')}</div><p class="muted small">Uses SSH key sign-in. This app never asks for or stores an SSH password.</p>` : ''}
        <div style="margin-top:14px"><label class="switch"><input type="checkbox" id="lan" ${wiz.lan ? 'checked' : ''}><span class="track"><i class="lever"></i></span><span>Reachable from my network (otherwise ${wiz.target === 'ssh' ? 'that computer' : 'this computer'} only)</span></label></div>`;
    } else if (wiz.step === 2) {
      const t = S.targets.find((x) => x.id === wiz.target);
      body = `<h2>Step 3 of 4: review</h2><table><tbody><tr><th>Target</th><td>${esc(t.name)}${wiz.target === 'ssh' ? ' · ' + esc(`${wiz.ssh.user}@${wiz.ssh.host}:${wiz.ssh.port}`) : ''}</td></tr><tr><th>Name</th><td>${esc(wiz.name)}</td></tr><tr><th>Address</th><td class="mono">http://${esc(wiz.target === 'ssh' ? wiz.ssh.host : (wiz.lan ? 'this-computer' : '127.0.0.1'))}:${esc(wiz.port)}</td></tr><tr><th>Image</th><td>${wiz.source === 'bundled' ? `Built here from bundled source ${esc(S.source.short)}` : 'Published image from GitHub Container Registry'}</td></tr><tr><th>Cost</th><td>Free. Nothing is created in AWS.</td></tr></tbody></table>`
        + (!S.env.daemon && wiz.target === 'local' ? '<p class="rxerr">Docker is not running on this computer. Start it, or install it from Targets.</p>' : '');
    } else {
      body = `<h2>Step 4 of 4: deploying</h2><div id="jobbox">${wiz.job ? jobPanel(wiz.job) : ''}</div>`;
    }
    view.innerHTML = `<div class="card"><div class="steps" aria-hidden="true">${steps.map((_, k) => `<i class="${k < wiz.step ? 'done' : k === wiz.step ? 'on' : ''}"></i>`).join('')}</div>${body}
      <div class="row tight" style="justify-content:flex-end;margin-top:18px">${wiz.step > 0 && wiz.step < 3 ? '<button class="btn outlined" data-w="back" type="button">Back</button>' : ''}${wiz.step < 2 ? '<button class="btn filled" data-w="next" type="button">Next</button>' : ''}${wiz.step === 2 ? '<button class="btn filled" data-w="deploy" type="button">Deploy</button>' : ''}${wiz.step === 3 && wiz.job && wiz.job.status !== 'running' ? `<button class="btn outlined" data-w="again" type="button">Deploy another</button>${wiz.job.status === 'done' ? '<button class="btn filled" data-w="open" type="button">Open it</button>' : '<button class="btn filled" data-w="back" type="button">Back to settings</button>'}` : ''}</div></div>`;
    view.querySelectorAll('[data-t]').forEach((b) => b.addEventListener('click', () => { if (b.getAttribute('aria-disabled') === 'true') { toast(S.targets.find((t) => t.id === b.dataset.t).reason); return; } wiz.target = b.dataset.t; deploy(); }));
    const keep = () => { for (const k of ['name', 'port']) if ($('#' + k)) wiz[k] = $('#' + k).value.trim(); if ($('#source')) wiz.source = $('#source').value; if ($('#lan')) wiz.lan = $('#lan').checked; if ($('#host')) Object.assign(wiz.ssh, { host: $('#host').value.trim(), user: $('#user').value.trim(), port: Number($('#sshPort').value) || 22 }); };
    const W = (k, fn) => { const b = view.querySelector(`[data-w=${k}]`); if (b) b.onclick = fn; };
    W('back', () => { keep(); wiz.step = wiz.step === 3 ? 1 : wiz.step - 1; deploy(); });
    W('next', () => { keep(); if (wiz.step === 1 && !wiz.name) { wiz.errors = { name: 'Give the instance a name.' }; deploy(); return; } wiz.errors = {}; wiz.step++; deploy(); });
    W('again', () => { Object.assign(wiz, { step: 0, name: '', port: '', job: null, errors: {} }); load().then(deploy); });
    W('open', () => window.open(wiz.job.result.address, '_blank'));
    W('deploy', async () => {
      const r = await api('/api/instances', { name: wiz.name, target: wiz.target, port: Number(wiz.port), lan: wiz.lan, source: wiz.source, ssh: wiz.ssh });
      if (r.errors) { wiz.errors = r.errors; wiz.step = 1; deploy(); toast('Some settings need a change.'); return; }
      wiz.job = r.job; wiz.step = 3; deploy();
      wiz.job = await follow(r.job, (x) => { wiz.job = x; const box = $('#jobbox'); if (box && route === 'deploy') box.innerHTML = jobPanel(x); });
      await load(); if (route === 'deploy') deploy();
      toast(wiz.job.status === 'done' ? `${wiz.name} is running at ${wiz.job.result.address}` : `Deploy ${wiz.job.status}`);
    });
  }

  function gauge(val, max, label) { const deg = -90 + Math.min(1, val / max) * 180; return `<div class="gauge" role="meter" aria-label="${esc(label)}" aria-valuenow="${val}" aria-valuemin="0" aria-valuemax="${max}"><div class="arc"></div><div class="needle" style="transform:rotate(${deg}deg)"></div><div class="v">${esc(val)}</div><div class="l">${esc(label)}</div></div>`; }

  function targets() {
    const e = S.env;
    view.innerHTML = `<div class="row"><div class="col"><div class="card"><h2>This computer</h2><div class="row tight" style="gap:28px;margin-bottom:22px">${gauge((S.instances || []).length, 10, 'Instances')}${gauge((S.instances || []).filter((i) => i.state === 'running').length, 10, 'Running')}</div>
      <table><tbody><tr><th>Docker</th><td>${e.docker ? esc(e.docker) : '<span class="pill err">Not found</span>'}</td></tr><tr><th>Docker engine</th><td>${e.daemon ? esc(e.daemon) : '<span class="pill warn">Not running</span>'}</td></tr><tr><th>Compose</th><td>${e.compose ? esc(e.compose) : '<span class="pill">Not found</span>'}</td></tr><tr><th>SSH</th><td>${e.ssh ? esc(e.ssh) : '<span class="pill">Not found</span>'}</td></tr></tbody></table>
      <div class="row tight" style="margin-top:12px">${!e.docker ? `<button class="btn filled" id="instdock" type="button">Install Docker</button>` : ''}<button class="btn outlined" id="recheck" type="button">Check again</button></div><p class="muted small">${esc(S.install.text)}</p></div></div></div>
      ${searchBar('tgt', 'Search targets')}<div class="tgts" id="tgts"></div>`;
    const draw = () => { const m = matcher('tgt'); $('#tgts').innerHTML = S.targets.filter((t) => m && m(`${t.name} ${t.text}`)).map((t) => `<div class="tgt" style="cursor:default"><span class="row tight"><span class="led ${t.ready ? 'ok' : ''}" aria-hidden="true"></span><b style="flex:1">${esc(t.name)}</b><span class="pill ${t.ready ? 'ok' : ''}">${t.ready ? 'Ready' : 'Planned'}</span></span><span class="muted small">${esc(t.text)}</span>${t.reason ? `<span class="small" style="color:var(--warn)">${esc(t.reason)}</span>` : ''}</div>`).join('') || '<p class="muted">Nothing matches this search.</p>'; };
    wireSearch('tgt', draw); draw();
    $('#recheck').onclick = async () => { await load(true); targets(); toast('Checked again.'); };
    const ib = $('#instdock');
    if (ib) ib.onclick = async () => { const r = await api('/api/docker/install', {}); if (r.url) { window.open(r.url, '_blank'); toast(r.text); } else if (r.job) jobDialog(r.job); };
  }

  function source() {
    const s = S.source;
    view.innerHTML = !s.present ? `<div class="card"><h2>No bundled source in this copy</h2><p class="muted">Release builds carry the exact source they were built from. A copy run from a checkout uses the checkout instead: run <span class="mono">npm run bundle-source</span> in the deploy folder.</p></div>`
      : `<div class="row"><div class="col"><div class="card"><h2>Source inside this app</h2><table><tbody><tr><th>Commit</th><td class="mono">${esc(s.commit)}</td></tr><tr><th>Archive</th><td class="mono">${esc(s.file)}</td></tr><tr><th>SHA-256</th><td class="mono small" style="word-break:break-all">${esc(s.sha256)}</td></tr><tr><th>Size</th><td>${(s.size / 1048576).toFixed(1)} MB</td></tr><tr><th>Image tag</th><td class="mono">${esc(s.tag)}</td></tr></tbody></table>
        <div class="row tight" style="margin-top:12px"><button class="btn filled" id="bsrc" type="button">Build the image here</button><button class="btn outlined" id="vsrc" type="button">Check archive</button><button class="btn text" id="ssrc" type="button">Save the source</button></div><p id="vres" class="muted small" role="status"></p></div></div>
        <div class="col"><div class="card"><h2>Why it is here</h2><p class="muted">The web app image can be built on this computer from exactly the source this app was released with, with no download of the project source. The archive is checked against its SHA-256 before every build.</p></div></div></div>`;
    if (!s.present) return;
    $('#vsrc').onclick = async () => { $('#vres').textContent = 'Checking'; const r = await api('/api/source/verify', {}); $('#vres').textContent = r.ok ? 'Checksum matches.' : r.reason; };
    $('#bsrc').onclick = async () => { const r = await api('/api/source/build', {}); if (r.error) toast(r.error); else jobDialog(r.job); };
    $('#ssrc').onclick = async () => { const r = await api('/api/source/save', {}); toast(r.path ? `Saved to ${r.path}` : r.error); };
  }

  function settings() {
    const p = S.prefs;
    const sw = (k, label, on) => `<label class="switch"><input type="checkbox" data-pref="${k}" ${on ? 'checked' : ''}><span class="track"><i class="lever"></i></span><span>${esc(label)}</span></label>`;
    view.innerHTML = searchBar('set', 'Search settings') + `<div id="sets" class="row"></div>`;
    const cards = [
      ['Appearance', [sw('theme', 'Light theme', p.theme === 'light'), sw('density', 'Compact spacing', p.density === 'compact')]],
      ['Motion', [sw('motion', 'Reduce motion and animation', p.motion === 'reduced')]],
      ['Help', ['<button class="btn outlined" id="retour" type="button">Take the tour again</button>', '<p class="muted small">Press Ctrl+Shift+F anywhere for the command palette.</p>']],
    ];
    const draw = () => { const m = matcher('set'); $('#sets').innerHTML = cards.filter(([t, items]) => m && m(t + ' ' + items.join(' ').replace(/<[^>]+>/g, ' '))).map(([t, items]) => `<div class="col"><div class="card"><h2>${esc(t)}</h2><div style="display:grid;gap:12px">${items.join('')}</div></div></div>`).join('') || '<p class="muted">Nothing matches this search.</p>';
      view.querySelectorAll('[data-pref]').forEach((c) => c.addEventListener('change', async () => { const k = c.dataset.pref; const v = { theme: c.checked ? 'light' : 'dark', density: c.checked ? 'compact' : 'comfortable', motion: c.checked ? 'reduced' : 'full' }[k]; const r = await api('/api/prefs', { [k]: v }); S.prefs = r.prefs; applyPrefs(); }));
      const rt = $('#retour'); if (rt) rt.onclick = () => tour(true); };
    wireSearch('set', draw); draw();
  }

  function help() {
    view.innerHTML = `<div class="row"><div class="col"><div class="card"><h2>How deploying works</h2><ol class="muted" style="line-height:1.8;margin:0;padding-left:20px"><li>Pick a target. This computer and SSH are ready today; the others are planned.</li><li>Give the instance a name and a port. The app suggests a free port.</li><li>Pick the published image, or build it here from the bundled source.</li><li>Deploy. The app writes a compose file, starts the container and waits until the web app answers.</li><li>The first person to open the web app creates the owner account.</li></ol></div></div>
      <div class="col"><div class="card"><h2>What this app never does</h2><ul class="muted" style="line-height:1.8;margin:0;padding-left:20px"><li>Change or remove containers it did not create</li><li>Ask for or store SSH passwords or AWS keys</li><li>Create anything in AWS without showing the monthly cost first</li><li>Pick a drive for you when writing an appliance image</li></ul></div></div></div>`;
  }

  // ---------- command palette (Ctrl+Shift+F) ----------
  function palette() {
    const items = [...Object.keys(TITLES).map((k) => ({ label: `Go to ${TITLES[k][0]}`, run: () => go(k) })),
      { label: 'Toggle light theme', run: async () => { const r = await api('/api/prefs', { theme: S.prefs.theme === 'light' ? 'dark' : 'light' }); S.prefs = r.prefs; applyPrefs(); } },
      { label: 'Toggle reduced motion', run: async () => { const r = await api('/api/prefs', { motion: S.prefs.motion === 'reduced' ? 'full' : 'reduced' }); S.prefs = r.prefs; applyPrefs(); } },
      { label: 'Check Docker again', run: async () => { await load(true); render(); } },
      { label: 'Take a tour', run: () => tour(true) },
      ...(S.instances || []).map((i) => ({ label: `Open ${i.name} (${i.address})`, run: () => window.open(i.address, '_blank') }))];
    const wrap = document.createElement('div'); wrap.className = 'pal'; wrap.setAttribute('role', 'dialog'); wrap.setAttribute('aria-label', 'Command palette');
    wrap.innerHTML = `<div class="box"><div class="searchx"><input aria-label="Type a command" placeholder="Type a command or a destination"></div><ul role="listbox"></ul></div>`;
    document.body.appendChild(wrap);
    const input = $('input', wrap); const ul = $('ul', wrap); let sel = 0; let shown = items;
    const draw = () => { const q = input.value.toLowerCase(); shown = items.filter((i) => i.label.toLowerCase().includes(q)); sel = Math.min(sel, Math.max(0, shown.length - 1)); ul.innerHTML = shown.map((i, k) => `<li><button type="button" role="option" aria-selected="${k === sel}" data-k="${k}">${esc(i.label)}</button></li>`).join(''); ul.querySelectorAll('button').forEach((b) => b.onclick = () => pick(+b.dataset.k)); };
    const close = () => wrap.remove();
    const pick = (k) => { close(); if (shown[k]) shown[k].run(); };
    input.addEventListener('input', () => { sel = 0; draw(); });
    wrap.addEventListener('keydown', (e) => { if (e.key === 'Escape') close(); else if (e.key === 'ArrowDown') { sel = Math.min(shown.length - 1, sel + 1); draw(); e.preventDefault(); } else if (e.key === 'ArrowUp') { sel = Math.max(0, sel - 1); draw(); e.preventDefault(); } else if (e.key === 'Enter') pick(sel); });
    wrap.addEventListener('click', (e) => { if (e.target === wrap) close(); });
    draw(); input.focus();
  }

  // ---------- guided tour ----------
  const TOUR = [['.rail', 'Every destination is here: instances, the deploy wizard, targets, the bundled source and settings.'], ['#strip', 'The status console shows how many instances run and whether Docker, Compose, SSH and the bundled source are ready.'], ['[data-go="deploy"]', 'Start here to deploy the web app. Four steps, one click at the end.'], ['#palbtn', 'Ctrl+Shift+F opens the command palette from anywhere.']];
  function tour(force) {
    if (!force && S.prefs.tourSeen) return;
    const box = $('#tour'); let k = 0;
    const show = () => {
      const [sel, text] = TOUR[k]; const el = $(sel); const r = el.getBoundingClientRect();
      box.hidden = false;
      box.innerHTML = `<div class="ring" style="left:${r.left - 6}px;top:${r.top - 6}px;width:${r.width + 12}px;height:${r.height + 12}px"></div><div class="coach" role="dialog" aria-label="Tour" style="left:${Math.min(innerWidth - 340, r.right + 16)}px;top:${Math.min(innerHeight - 200, Math.max(16, r.top))}px"><div class="muted small">Step ${k + 1} of ${TOUR.length}</div><p>${esc(text)}</p><div class="row tight" style="justify-content:flex-end">${k > 0 ? '<button class="btn text" data-x="b" type="button">Back</button>' : ''}<button class="btn text" data-x="s" type="button">Skip this step</button><button class="btn filled" data-x="n" type="button">${k === TOUR.length - 1 ? 'Done' : 'Next'}</button><button class="btn text" data-x="c" type="button" aria-label="Close the tour">&#10005;</button></div></div>`;
      const end = () => { box.hidden = true; box.innerHTML = ''; api('/api/prefs', { tourSeen: true }).then((r) => { S.prefs = r.prefs; }); };
      box.querySelector('[data-x=n]').onclick = () => { if (k === TOUR.length - 1) end(); else { k++; show(); } };
      box.querySelector('[data-x=s]').onclick = () => { if (k === TOUR.length - 1) end(); else { k++; show(); } };
      const b = box.querySelector('[data-x=b]'); if (b) b.onclick = () => { k--; show(); };
      box.querySelector('[data-x=c]').onclick = end;
      box.querySelector('[data-x=n]').focus();
    };
    show();
  }

  document.querySelectorAll('.nav').forEach((n) => n.addEventListener('click', () => go(n.dataset.go)));
  $('#palbtn').onclick = palette; $('#tourbtn').onclick = () => tour(true);
  document.addEventListener('keydown', (e) => { if (e.ctrlKey && e.shiftKey && (e.key === 'F' || e.key === 'f')) { e.preventDefault(); if (!$('.pal')) palette(); } });
  load().then(() => { go((S.instances || []).length ? 'instances' : 'deploy'); setTimeout(() => tour(false), 600); });
})();
