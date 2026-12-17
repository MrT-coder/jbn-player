// jbn-player popup UI. Preact + htm (vendored), no build step.
// Go functions are exposed on window by the popup process (see island_windows.go).
const { html, render, useState, useEffect, useRef } = window.UI;

// ---------- Icons: one line style for everything, plus a few filled player glyphs ----------

const FILL = {
  play: 'M8 5v14l11-7z',
  pause: 'M6 5h4v14H6zM14 5h4v14h-4z',
  next: 'M6 18l8.5-6L6 6v12zM16 6v12h2V6h-2z',
  prev: 'M6 6h2v12H6zM9.5 12l8.5 6V6z',
  shuffle: 'M10.59 9.17L5.41 4 4 5.41l5.17 5.17 1.42-1.41zM14.5 4l2.04 2.04L4 18.59 5.41 20 17.96 7.46 20 9.5V4h-5.5zm.33 9.41l-1.41 1.41 3.13 3.13L14.5 20H20v-5.5l-2.04 2.04-3.13-3.13z',
  note: 'M12 3v10.55A4 4 0 1 0 14 17V7h4V3h-6z',
  volume: 'M3 9v6h4l5 5V4L7 9H3zm13.5 3A4.5 4.5 0 0 0 14 8v8a4.5 4.5 0 0 0 2.5-4zM14 3.2v2.1a7 7 0 0 1 0 13.4v2.1a9 9 0 0 0 0-17.6z',
};
const LINE = {
  albums: '<circle cx="12" cy="12" r="9"/><circle cx="12" cy="12" r="2.5"/>',
  songs: '<path d="M9 18V5l11-2v13"/><circle cx="6" cy="18" r="3"/><circle cx="17" cy="16" r="3"/>',
  playlists: '<path d="M4 6h12M4 12h12M4 18h7"/><path d="M19 9v7"/><circle cx="17" cy="17" r="2.2"/>',
  playing: '<path d="M6 20V10M12 20V4M18 20v-7"/>',
  mix: '<path d="M4 18c3 0 5-12 8-12s5 12 8 12"/><path d="M4 12h3M17 12h3"/>',
  nowifi: '<path d="M12 20h.01M8.5 16.4a5 5 0 0 1 7 0M5 12.9a10 10 0 0 1 5.2-2.7M19 12.9a10 10 0 0 0-2-1.5M2 8.8a15 15 0 0 1 4.2-2.6M22 8.8a15 15 0 0 0-11.3-3.8M2 2l20 20"/>',
  settings: '<path d="M4 7h9M17 7h3M4 17h3M11 17h9"/><circle cx="15" cy="7" r="2"/><circle cx="9" cy="17" r="2"/>',
  playnext: '<path d="M5 5l8 7-8 7z"/><path d="M18 5v14"/>',
  queueadd: '<path d="M4 6h11M4 12h11M4 18h7"/><path d="M18 14v6M15 17h6"/>',
  trash: '<path d="M4 7h16M10 11v6M14 11v6M6 7l1 13h10l1-13M9 7V4h6v3"/>',
  edit: '<path d="M4 20h4L19 9l-4-4L4 16v4z"/>',
  check: '<path d="M5 12l5 5 9-10"/>',
  back: '<path d="M15 5l-7 7 7 7"/>',
  close: '<path d="M6 6l12 12M18 6L6 18"/>',
  expand: '<path d="M14 4h6v6M20 4l-7 7M10 20H4v-6M4 20l7-7"/>',
  shrink: '<path d="M20 10h-6V4M14 10l7-7M4 14h6v6M10 14l-7 7"/>',
  sync: '<path d="M20 12a8 8 0 1 0-2.3 5.7M20 5v7h-7"/>', // centered on (12,12) so it turns around its middle
  search: '<circle cx="11" cy="11" r="7"/><path d="M20 20l-4-4"/>',
  download: '<path d="M12 4v11M7 11l5 5 5-5M5 20h14"/>',
  offlineon: '<circle cx="12" cy="12" r="9"/><path d="M8 12l3 3 5-6"/>',
  grip: '<g fill="currentColor" stroke="none"><circle cx="9" cy="6" r="1.5"/><circle cx="15" cy="6" r="1.5"/><circle cx="9" cy="12" r="1.5"/><circle cx="15" cy="12" r="1.5"/><circle cx="9" cy="18" r="1.5"/><circle cx="15" cy="18" r="1.5"/></g>',
};
const Icon = ({ name, size = 20 }) =>
  FILL[name]
    ? html`<svg viewBox="0 0 24 24" width=${size} height=${size} fill="currentColor" aria-hidden="true"><path d=${FILL[name]} /></svg>`
    : html`<svg viewBox="0 0 24 24" width=${size} height=${size} fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" dangerouslySetInnerHTML=${{ __html: LINE[name] }} />`;

// A button that is only an icon: the tooltip doubles as its accessible name.
const IconBtn = ({ name, title, onClick, cls = '', size = 18, disabled }) =>
  html`<button class=${'icon ghost ' + cls} title=${title} aria-label=${title} disabled=${disabled} onClick=${onClick}><${Icon} name=${name} size=${size} /></button>`;

// ---------- Look: accent color + surface tone ----------

const TONES = {
  graphite: { bg: '#14141a', card: '#1d1d26', 'card-hover': '#262633', line: '#2c2c3a', nav: '#101015', 'nav-hover': '#16161d', 'btn-hover': '#30303f', scroll: '#2f2f3f', 'scroll-hover': '#3d3d52', 'input-hover': '#3a3a4c', toast: '#2a2a38', grip: '#303046', 'grip-hover': '#4a4a66' },
  midnight: { bg: '#0e1320', card: '#172033', 'card-hover': '#1f2b42', line: '#263250', nav: '#0b0f1a', 'nav-hover': '#111827', 'btn-hover': '#2a3855', scroll: '#2a3855', 'scroll-hover': '#3a4b70', 'input-hover': '#364a74', toast: '#1f2b42', grip: '#2a3855', 'grip-hover': '#3a4b70' },
  black: { bg: '#000000', card: '#111114', 'card-hover': '#1a1a1f', line: '#232328', nav: '#000000', 'nav-hover': '#0b0b0e', 'btn-hover': '#26262c', scroll: '#26262c', 'scroll-hover': '#36363e', 'input-hover': '#34343c', toast: '#1a1a1f', grip: '#26262c', 'grip-hover': '#3a3a44' },
  warm: { bg: '#161310', card: '#201c18', 'card-hover': '#2a251f', line: '#35302a', nav: '#110e0b', 'nav-hover': '#181410', 'btn-hover': '#3a342c', scroll: '#3a342c', 'scroll-hover': '#4d463c', 'input-hover': '#4a433a', toast: '#2a251f', grip: '#3a342c', 'grip-hover': '#4d463c' },
};
const TONE_NAMES = { graphite: 'Graphite', midnight: 'Midnight', black: 'Black', warm: 'Warm' };
const ACCENTS = ['#2d7be0', '#8b5cf6', '#ec4899', '#ef4444', '#f59e0b', '#22c55e', '#14b8a6', '#06b6d4'];

function applyAppearance(a) {
  const root = document.documentElement.style;
  root.setProperty('--accent', a.accent);
  for (const [k, v] of Object.entries(TONES[a.surface] || TONES.graphite)) root.setProperty('--' + k, v);
}

// ---------- Helpers ----------

const fmt = (s) => {
  s = Math.max(0, Math.floor(s || 0));
  return Math.floor(s / 60) + ':' + String(s % 60).padStart(2, '0');
};
const ago = (iso) => {
  if (!iso) return 'never';
  const s = (Date.now() - new Date(iso).getTime()) / 1000;
  if (s < 60) return 'just now';
  if (s < 3600) return Math.floor(s / 60) + ' min ago';
  if (s < 86400) return Math.floor(s / 3600) + ' h ago';
  return Math.floor(s / 86400) + ' d ago';
};

const Cover = ({ src, cls }) =>
  src
    ? html`<img class=${'cover ' + cls} src=${src} loading="lazy" alt="" />`
    : html`<div class=${'cover ' + cls}><${Icon} name="note" /></div>`;

const SearchBox = ({ value, onInput, placeholder }) =>
  html`<div class="search"><${Icon} name="search" size=${16} /><input type="search" placeholder=${placeholder} value=${value} onInput=${onInput} /></div>`;

// ---------- Offline copies: the downloads run in the player process; this is a shared view of them ----------

const OFF = { ids: new Set(), status: { count: 0, bytes: 0, pending: 0, failed: 0, lastError: '', current: '' }, subs: new Set(), timer: 0 };
const offNotify = () => OFF.subs.forEach((f) => f());
function useOff() {
  const [, set] = useState(0);
  useEffect(() => { const f = () => set((n) => n + 1); OFF.subs.add(f); return () => OFF.subs.delete(f); }, []);
  return OFF;
}
// Reads the status and the stored songs; keeps polling every 1.5 s only while downloads are pending.
async function offRefresh() {
  clearTimeout(OFF.timer);
  const [st, ids] = await Promise.all([window.offlineStatus(), window.offlineIDs()]);
  if (!st.error) OFF.status = st;
  OFF.ids = new Set(ids.ids || []);
  offNotify();
  if (!st.error && st.pending > 0) OFF.timer = setTimeout(offRefresh, 1500);
}
// op: add | remove | clear. Returns '' or an error message.
async function offDo(op, req) {
  const r = await window.offlineDo(op, req);
  if (r.error) return r.error;
  OFF.status = r;
  offNotify();
  offRefresh();
  return '';
}
const MB = (b) => (b >= 1e9 ? (b / 1e9).toFixed(1) + ' GB' : Math.round(b / 1e6) + ' MB');
const offItems = (ts) => ts.map((t) => ({ id: t.id, title: t.title }));

// ---------- songkey: YouTube links downloaded into the library ----------
// The Go side talks to songkey (the token never reaches this page). Followed
// jobs are polled every few seconds while one is still in progress.

const SK = { cfg: null, lists: [], target: '', jobs: [], rev: 0, subs: new Set(), timer: 0, onFiled: null };
const skNotify = () => SK.subs.forEach((f) => f());
function useSk() {
  const [, set] = useState(0);
  useEffect(() => { const f = () => set((n) => n + 1); SK.subs.add(f); return () => SK.subs.delete(f); }, []);
  return SK;
}
const SK_DONE = new Set(['filed', 'failed', 'duplicate', 'expanded']);
const SK_LABEL = { filed: 'Added', received: 'Checking', queued: 'Downloading', downloaded: 'Adding to playlist', failed: 'Failed', duplicate: 'Already in library', expanded: 'Nothing new' };
// A retrying job waits from minutes to a day: say when instead of spinning.
function skLabel(j) {
  if (j.state !== 'retrying') return SK_LABEL[j.state] || j.state;
  const at = new Date(j.nextTry || NaN);
  if (!(at > Date.now())) return 'Retrying soon';
  const time = at.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
  return 'Retrying ' + (at.toDateString() === new Date().toDateString() ? 'at ' : at.toLocaleDateString([], { day: 'numeric', month: 'short' }) + ', ') + time;
}
function skTake(r) {
  SK.jobs = r.jobs || [];
  if (r.filed && r.filed.length) {
    if (r.refreshed) SK.rev++; // lists showing the library re-read it
    if (SK.onFiled) SK.onFiled(r.filed);
  }
  skNotify();
  clearTimeout(SK.timer);
  const open = SK.jobs.filter((j) => !SK_DONE.has(j.state));
  if (open.length) SK.timer = setTimeout(skPoll, open.every((j) => j.state === 'retrying') ? 60000 : 4000);
}
async function skPoll() { skTake(await window.songkeyJobs()); }
async function skLoad() {
  SK.cfg = await window.getSongkey();
  skNotify();
  if (!SK.cfg.configured) return;
  skPoll();
  // Playlists a link can also go to; none with a songkey that cannot do it.
  SK.lists = (await window.songkeyPlaylists()).items;
  if (!SK.lists.some((p) => p.id === SK.target)) SK.target = '';
  skNotify();
}

// One job: what it is, where it stands and what can be done about it.
const SkRow = ({ j, retry, dismiss }) => {
  const still = SK_DONE.has(j.state) || j.state === 'retrying';
  return html`<div class="skjob">
    <div class="grow"><div class="row-title">${j.title || j.id}</div>
      <div class="sub" title=${j.reason || ''}>${[j.artist, j.target && '→ ' + j.target, j.reason].filter(Boolean).join(' · ')}</div></div>
    <span class=${'skstate ' + j.state}>${still ? '' : html`<span class="ico spin"><${Icon} name="sync" size=${12} /></span>`}${skLabel(j)}</span>
    ${retry && (j.state === 'failed' || j.state === 'retrying') ? html`<${IconBtn} name="sync" title="Retry now" cls="sm" size=${14} onClick=${retry} />` : ''}
    ${dismiss && still ? html`<${IconBtn} name="close" title="Dismiss" cls="sm" size=${14} onClick=${dismiss} />` : ''}
  </div>`;
};

// Everything songkey is doing, not only what this window sent.
function Downloads({ toast }) {
  const sk = useSk();
  const [d, setD] = useState(null);
  const [busy, setBusy] = useState(false);
  const timer = useRef(0);
  const alive = useRef(true);
  const load = async () => {
    clearTimeout(timer.current);
    const r = await window.songkeyDownloads();
    if (!alive.current) return;
    setD((prev) => (r.error && !r.active ? { ...(prev || { active: [], failed: [], recent: [] }), error: r.error } : r));
    const moving = (r.active || []).some((j) => j.state !== 'retrying');
    clearTimeout(timer.current);
    timer.current = setTimeout(load, moving ? 5000 : 30000);
  };
  // A followed job that appears, moves or ends changes these lists too.
  const followed = sk.jobs.map((j) => j.id + j.state).join();
  useEffect(() => { load(); }, [followed]);
  useEffect(() => () => { alive.current = false; clearTimeout(timer.current); }, []);
  const retry = async (ids) => {
    if (busy) return;
    setBusy(true);
    const r = await window.songkeyRetry(ids);
    setBusy(false);
    skTake(r); // some may have started even if others could not
    load();
    toast(r.error || 'Trying again', r.error ? 'err' : 'ok');
  };
  const clear = async (what, jobs = []) => {
    if (busy) return;
    setBusy(true);
    const r = await window.songkeyClear(what, jobs.map((j) => j.id));
    setBusy(false);
    if (jobs.length) skPoll(); // their followed rows are gone too
    load();
    if (r.error) return toast(r.error, 'err');
    toast(jobs.length ? 'Cleared' : (r.cleared ? r.cleared + ' cleared' : 'Nothing to clear') + (r.kept ? ', ' + r.kept + ' still in use' : ''));
  };
  const list = (title, jobs, extra) => jobs.length ? html`<section class="card sk">
    <div class="row between"><h2>${title} <span class="sub">${jobs.length}</span></h2>${extra || ''}</div>
    <div class="skjobs all">${jobs.map((j) => html`<${SkRow} key=${j.id} j=${j} retry=${() => retry([j.id])} />`)}</div>
  </section>` : '';
  const failed = d ? d.failed : [];
  const recent = d ? d.recent.filter((j) => j.state !== 'failed') : []; // those are listed above
  return html`<main>
    <${SongkeyAdd} toast=${toast} list=${false} />
    ${d && d.error ? html`<div class="banner">${d.error}</div>` : ''}
    ${d && !d.error && !d.active.length && !failed.length && !recent.length ? html`<div class="empty">Nothing downloading right now.</div>` : ''}
    ${d ? html`<div class="skcols">
      ${list('In progress', d.active)}
      ${list('Failed', failed, html`<span class="row">
        <button class="sm" disabled=${busy} onClick=${() => retry(failed.map((j) => j.id))}>Retry all</button>
        <button class="sm" disabled=${busy} onClick=${() => clear('failed', failed)}>Clear</button></span>`)}
      ${list('Finished', recent, html`<button class="sm" disabled=${busy} onClick=${() => clear('finished', recent)}>Clear</button>`)}
    </div>` : ''}
    ${d && d.canClear ? html`<div class="sub" style="margin-top:4px"><button class="ghost sm" disabled=${busy} onClick=${() => clear('all')}>Clear MeTube's list</button></div>` : ''}
  </main>`;
}

function SongkeyAdd({ toast, list = true }) {
  const sk = useSk();
  const [link, setLink] = useState('');
  const [busy, setBusy] = useState(false);
  const [reply, setReply] = useState(null); // { kind, text }
  if (!sk.cfg || !sk.cfg.configured) return '';
  const submit = async (e) => {
    e.preventDefault();
    if (!link.trim() || busy) return;
    setBusy(true);
    const r = await window.songkeyAdd(link.trim(), sk.target);
    setBusy(false);
    if (r.error) return setReply({ kind: 'err', text: r.error });
    setLink('');
    setReply({ kind: r.result === 'already_have' ? 'info' : 'ok', text: r.message });
    if (r.refreshed) { SK.rev++; skNotify(); }
    if (r.job) skPoll();
  };
  return html`<div class="card sk">
    <form class="row" onSubmit=${submit}>
      <input class="grow" type="text" placeholder="Paste a YouTube link (song or playlist)" spellcheck="false" value=${link}
        aria-label="YouTube link" onInput=${(e) => setLink(e.target.value)} />
      <button type="submit" class="primary" disabled=${busy || !link.trim()}>${busy ? 'Sending…' : 'Add'}</button>
    </form>
    ${sk.lists.some((p) => !p.default) ? html`<label class="sktarget"><span>Also add to</span>
      <select value=${sk.target} onChange=${(e) => { SK.target = e.target.value; skNotify(); }}>
        <option value="">${'Only ' + ((sk.lists.find((p) => p.default) || {}).name || 'the library playlist')}</option>
        ${sk.lists.filter((p) => !p.default).map((p) => html`<option value=${p.id}>${p.name}</option>`)}
      </select></label>` : ''}
    ${reply ? html`<div class=${'skmsg ' + reply.kind}>${reply.text}<button class="icon ghost sm" title="Hide" aria-label="Hide" onClick=${() => setReply(null)}><${Icon} name="close" size=${13} /></button></div>` : ''}
    ${list && sk.jobs.length ? html`<div class="skjobs">${sk.jobs.map((j) => html`<${SkRow} key=${j.id} j=${j}
      dismiss=${async () => skTake(await window.songkeyDismiss(j.id))} />`)}</div>` : ''}
  </div>`;
}

function SongkeySettings({ toast }) {
  const sk = useSk();
  const cfg = sk.cfg || { url: '', hasToken: false, configured: false };
  const [url, setUrl] = useState(cfg.url);
  const [token, setToken] = useState('');
  const [status, setStatus] = useState({ kind: '', text: '' });
  const [busy, setBusy] = useState(false);
  const failedOnce = useRef(false);
  useEffect(() => { setUrl(cfg.url); }, [cfg.url]);
  const save = async (e, clear) => {
    e.preventDefault();
    setBusy(true);
    setStatus({ kind: 'busy', text: clear ? 'Removing…' : 'Connecting…' });
    const r = await window.saveSongkey(clear ? { url: '', token: '' } : { url, token, force: failedOnce.current });
    setBusy(false);
    if (r.error) { // an unreachable songkey must not block saving: pressing Save again keeps it
      failedOnce.current = true;
      return setStatus({ kind: 'err', text: r.error + ' — press Save again to keep it anyway' });
    }
    failedOnce.current = false;
    setToken('');
    setStatus({ kind: 'ok', text: clear ? 'Removed' : 'Connected' });
    skLoad();
    if (!clear) toast('songkey saved');
  };
  const edit = (set) => (e) => { failedOnce.current = false; set(e.target.value); };
  return html`<div class="card" style="margin-bottom:16px">
    <h2 style="margin-top:0">songkey</h2>
    <div class="sub" style="white-space:normal">Paste YouTube links in Playlists: songkey downloads the new songs into your library playlist.</div>
    <form autocomplete="off" novalidate onSubmit=${(e) => save(e, false)} style="margin-top:8px">
      <label>songkey URL<input placeholder="https://songkey.example.com" spellcheck="false" value=${url} onInput=${edit(setUrl)} /></label>
      <label>API token<input type="password" placeholder=${cfg.hasToken ? 'Unchanged' : ''} value=${token} onInput=${edit(setToken)} /></label>
      <div class=${'status ' + status.kind} role="status" aria-live="polite">${status.text ? html`<span class="dot"></span>${status.text}` : ''}</div>
      <div class="row">
        ${cfg.configured ? html`<button type="button" class="ghost danger" disabled=${busy} onClick=${(e) => save(e, true)}>Remove</button>` : ''}
        <span class="grow"></span>
        <button type="submit" class="primary" disabled=${busy || !url.trim()}>Save</button>
      </div>
    </form>
  </div>`;
}

// ---------- Shared: track rows and track lists ----------

// One big click target: clicking the row plays the song inside the current
// queue (it keeps what was queued and carries on with it afterwards; with an
// empty queue the list becomes the queue). Play next / add to queue / offline
// are icons that appear on hover; the offline mark stays visible.
function TrackRow({ t, n, tracks, start, act, toast, select }) {
  const off = useOff();
  const isOff = off.ids.has(t.id);
  // In select mode a click ticks the song instead of playing it.
  const play = () => (select ? select.toggle(t) : act('playnow', { tracks, start }));
  const add = async (e, op, msg) => { e.stopPropagation(); if (await act(op, { tracks: [t] })) toast(msg); };
  const [armed, arm, disarm] = useArm();
  const toggleOff = async (e) => {
    e.stopPropagation();
    if (isOff && !armed) { arm(); toast('Click again to delete the downloaded copy'); return; } // two-step delete
    disarm();
    const err = isOff ? await offDo('remove', { ids: [t.id] }) : await offDo('add', { items: offItems([t]) });
    if (err) toast(err, 'err'); else toast(isOff ? 'Downloaded copy deleted' : 'Downloading…');
  };
  return html`<div class="track clickable" tabindex="0" onClick=${play} onKeyDown=${(e) => { if (e.key === 'Enter') play(); }}>
    ${select
      ? html`<input type="checkbox" class="pick" checked=${select.checked(t)} tabindex="-1" aria-label=${'Select ' + t.title} />`
      : html`<span class="num"><span class="n">${n}</span><span class="p"><${Icon} name="play" size=${14} /></span></span>`}
    <div class="grow"><div class="row-title">${t.title}${isOff ? html`<span class="offmark" title="Available offline"><${Icon} name="offlineon" size=${13} /></span>` : ''}</div><div class="sub">${t.artist || ''}${t.duration ? ' · ' + fmt(t.duration) : ''}</div></div>
    ${select ? '' : html`<div class="acts">
      <${IconBtn} name=${isOff ? 'trash' : 'download'} title=${isOff ? (armed ? 'Click again to delete' : 'Delete downloaded copy') : 'Download for offline'}
        cls=${'sm' + (isOff ? ' danger' : '') + (armed ? ' armed' : '')} onClick=${toggleOff} />
      <${IconBtn} name="playnext" title="Play next" cls="sm" onClick=${(e) => add(e, 'playnext', 'Playing next')} />
      <${IconBtn} name="queueadd" title="Add to queue" cls="sm" onClick=${(e) => add(e, 'enqueue', 'Added to queue')} />
    </div>`}
  </div>`;
}

// Two-step confirm for buttons that delete: the first click arms it for 3 s,
// a second click inside that time does the deletion.
function useArm() {
  const [armed, setArmed] = useState(false);
  const timer = useRef(0);
  useEffect(() => () => clearTimeout(timer.current), []);
  const arm = () => { setArmed(true); clearTimeout(timer.current); timer.current = setTimeout(() => setArmed(false), 3000); };
  const disarm = () => { clearTimeout(timer.current); setArmed(false); };
  return [armed, arm, disarm];
}

// An album or a playlist: header + Play / Shuffle + secondary icons + tracks.
function TracksView({ head, load, onBack, act, toast, rev = 0 }) {
  const [res, setRes] = useState(null);
  useEffect(() => { load().then(setRes); }, [rev]);
  const tracks = res ? res.items : [];
  const none = !tracks.length;
  const all = async (op, msg) => { if (await act(op, { tracks })) toast(msg); };
  const off = useOff();
  const allOff = !none && tracks.every((t) => off.ids.has(t.id));
  const [armed, arm, disarm] = useArm();
  const toggleAllOff = async () => {
    if (allOff && !armed) { arm(); toast('Click again to delete ' + tracks.length + ' downloaded songs'); return; } // two-step delete
    disarm();
    const err = allOff ? await offDo('remove', { ids: tracks.map((t) => t.id) }) : await offDo('add', { items: offItems(tracks) });
    if (err) toast(err, 'err'); else toast(allOff ? 'Downloaded copies deleted' : 'Downloading ' + tracks.length + ' songs…');
  };
  return html`<main>
    <div class="row" style="margin-bottom:8px"><${IconBtn} name="back" title="Back" onClick=${onBack} /></div>
    <div class="row" style="gap:14px;align-items:flex-start">
      <${Cover} src=${head.cover} cls="m" />
      <div class="grow"><h1>${head.title}</h1><div class="sub">${head.sub}</div></div>
    </div>
    <div class="row" style="margin:14px 0">
      <button class="primary with-icon" disabled=${none} onClick=${() => act('play', { tracks, start: -1 })}><${Icon} name="play" size=${16} /> Play</button>
      <button class="with-icon" disabled=${none} onClick=${async () => { await act('shuffle', { on: true }); act('play', { tracks, start: -1 }); }}><${Icon} name="shuffle" size=${16} /> Shuffle</button>
      <span class="grow"></span>
      <${IconBtn} name=${allOff ? 'trash' : 'download'} title=${allOff ? (armed ? 'Click again to delete' : 'Delete downloaded copies') : 'Download for offline'}
        disabled=${none} cls=${(allOff ? 'danger' : '') + (armed ? ' armed' : '')} onClick=${toggleAllOff} />
      <${IconBtn} name="playnext" title="Play next" disabled=${none} onClick=${() => all('playnext', 'Playing next')} />
      <${IconBtn} name="queueadd" title="Add to queue" disabled=${none} onClick=${() => all('enqueue', 'Added to queue')} />
    </div>
    ${res && res.error ? html`<div class="banner">${res.error}</div>` : ''}
    ${!res ? html`<div class="empty">Loading…</div>` : ''}
    <div class="tracks">${tracks.map((t, i) => html`<${TrackRow} key=${t.id + ':' + i} t=${t} n=${i + 1} tracks=${tracks} start=${i} act=${act} toast=${toast} />`)}</div>
  </main>`;
}

// ---------- Sync ----------

function SyncBar({ sync }) {
  const { info, syncing, run } = sync;
  return html`<div class="syncbar">
    <div class="grow sub">${info && info.synced
      ? info.songs + ' songs · ' + info.playlists + ' playlists · synced ' + ago(info.at)
      : 'Not synced yet'}</div>
    <button class="icon ghost" title=${syncing ? 'Syncing…' : 'Sync library'} aria-label="Sync library" disabled=${syncing} onClick=${run}>
      <span class=${'ico' + (syncing ? ' spin' : '')}><${Icon} name="sync" size=${18} /></span></button>
  </div>`;
}

function NeedsSync({ sync }) {
  return html`<div class="empty">Sync your library to browse every song<br />and your playlists instantly.<br />
    <button class="primary with-icon" disabled=${sync.syncing} onClick=${sync.run}><${Icon} name="sync" size=${16} /> ${sync.syncing ? 'Syncing…' : 'Sync now'}</button></div>`;
}

// ---------- Albums (live from the server) ----------

const KINDS = [['newest', 'Newest'], ['random', 'Random'], ['alphabeticalByName', 'A–Z'], ['recent', 'Recent']];

// Offline (onOffline is called when a live request found the server gone), the
// list comes from the stored songs by name, so the kind chips are hidden.
function Albums({ act, toast, goSettings, offline, onOffline }) {
  const [kind, setKind] = useState('newest');
  const [albums, setAlbums] = useState([]);
  const [more, setMore] = useState(false);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [q, setQ] = useState('');
  const [results, setResults] = useState(null);
  const [album, setAlbum] = useState(null);
  const searchSeq = useRef(0);

  const load = async (reset) => {
    setLoading(true);
    const r = await window.albums(kind, reset ? 0 : albums.length);
    setLoading(false);
    if (r.offline && !offline) return onOffline();
    setError(r.error || '');
    setAlbums(reset ? r.items : albums.concat(r.items));
    setMore(r.items.length >= 30);
  };
  useEffect(() => { load(true); }, [kind]);

  useEffect(() => {
    const term = q.trim();
    if (!term) { setResults(null); return; }
    const seq = ++searchSeq.current;
    const id = setTimeout(async () => {
      const r = await window.searchLibrary(term);
      if (r.offline && !offline) onOffline();
      if (seq === searchSeq.current) setResults(r);
    }, 300);
    return () => clearTimeout(id);
  }, [q]);

  // One click on the round button plays the whole album, without opening it.
  const playAlbum = async (a) => {
    const r = await window.albumTracks(a.id);
    if (r.error) return toast(r.error, 'err');
    act('play', { tracks: r.items, start: -1 });
  };

  if (album) {
    return html`<${TracksView} head=${{ title: album.name, sub: album.artist + (album.year ? ' · ' + album.year : ''), cover: album.cover }}
      load=${() => window.albumTracks(album.id)} onBack=${() => setAlbum(null)} act=${act} toast=${toast} />`;
  }

  const grid = (list) => html`<div class="grid">${list.map((a, i) => html`
    <div class="album" key=${a.id} style=${{ animationDelay: Math.min(i, 12) * 25 + 'ms' }}>
      <button class="open" onClick=${() => setAlbum(a)}>
        <${Cover} src=${a.cover} cls="" />
        <div><div class="name">${a.name}</div><div class="sub">${a.artist}</div></div>
      </button>
      <button class="fab icon" title="Play" aria-label=${'Play ' + a.name} onClick=${() => playAlbum(a)}><${Icon} name="play" size=${20} /></button>
    </div>`)}</div>`;

  const noServer = error === 'no server configured';
  return html`<main>
    <${SearchBox} value=${q} onInput=${(e) => setQ(e.target.value)} placeholder="Search albums and songs" />
    ${noServer
      ? html`<div class="empty">No server configured yet.<br /><button class="primary" onClick=${goSettings}>Add a server</button></div>`
      : results
        ? html`
          ${results.error ? html`<div class="banner">${results.error}</div>` : ''}
          ${results.albums.length ? html`<h2>Albums</h2>${grid(results.albums)}` : ''}
          ${results.songs.length ? html`<h2>Songs</h2><div class="tracks">${results.songs.map((t, i) => html`<${TrackRow} key=${t.id} t=${t} n=${i + 1} tracks=${results.songs} start=${i} act=${act} toast=${toast} />`)}</div>` : ''}
          ${!results.error && !results.albums.length && !results.songs.length ? html`<div class="empty">No results.</div>` : ''}`
        : html`
          ${offline ? '' : html`<div class="chips">${KINDS.map(([k, label]) => html`<button class=${'chip' + (k === kind ? ' active' : '')} onClick=${() => setKind(k)}>${label}</button>`)}</div>`}
          ${error ? html`<div class="banner">${error}</div>` : ''}
          ${offline && !loading && !error && !albums.length ? html`<div class="empty">Nothing downloaded yet.</div>` : ''}
          ${grid(albums)}
          ${loading ? html`<div class="empty">Loading…</div>` : ''}
          ${!loading && more ? html`<div class="row" style="justify-content:center;margin-top:14px"><button onClick=${() => load(false)}>Load more</button></div>` : ''}`}
  </main>`;
}

// ---------- Songs: every track in one list (from the local copy) ----------

const SONGS_PAGE = 100;

// Mix: pick genres and/or decades; it plays every matching song in weighted
// order (favorites and often played songs first more often, recent ones rest).
function MixPanel({ act, toast, setPs, sync, onClose }) {
  const [opts, setOpts] = useState(null);
  const [genres, setGenres] = useState(new Set());
  const [decades, setDecades] = useState(new Set());
  const [count, setCount] = useState(null);
  useEffect(() => { window.mixOptions().then(setOpts); }, [sync.info && sync.info.at]);
  const filter = () => ({ genres: [...genres], decades: [...decades].map(Number) });
  useEffect(() => { window.mixCount(filter()).then((r) => setCount(r.error ? null : r.count)); }, [genres, decades]);
  const flip = (set, setter, v) => { const n = new Set(set); if (n.has(v)) n.delete(v); else n.add(v); setter(n); };
  const play = async () => {
    const r = await window.playMix(filter());
    if (r.error) return toast(r.error, 'err');
    setPs(r);
    toast('Playing a mix of ' + count + ' songs');
    onClose();
  };
  const chips = (list, set, setter, label) => html`<div class="chips mix">${list.map((c) => html`
    <button class=${'chip' + (set.has(c.name) ? ' active' : '')} key=${c.name} aria-pressed=${set.has(c.name)}
      title=${c.count + ' songs'} onClick=${() => flip(set, setter, c.name)}>${label(c.name)}</button>`)}</div>`;
  if (!opts) return html`<div class="mixpanel"><div class="sub">Loading…</div></div>`;
  if (opts.error) return html`<div class="mixpanel"><div class="banner">${opts.error}</div></div>`;
  return html`<div class="mixpanel">
    ${opts.needsSync
      ? html`<div class="sub">Sync the library once to get genres and years for mixes.</div>`
      : html`
        ${opts.genres.length ? html`<h3>Genres</h3>${chips(opts.genres, genres, setGenres, (n) => n)}` : ''}
        ${opts.decades.length ? html`<h3>Decades</h3>${chips(opts.decades, decades, setDecades, (n) => "'" + n.slice(2) + 's')}` : ''}
        <div class="row" style="margin-top:10px">
          <span class="sub grow">${genres.size || decades.size ? 'Any selected genre, and any selected decade' : 'Nothing selected: the whole library'}</span>
          <button class="primary sm with-icon" disabled=${!count} onClick=${play}><${Icon} name="play" size=${14} /> Play ${count == null ? '' : count + ' songs'}</button>
        </div>`}
  </div>`;
}

function Songs({ act, toast, sync, playAll, goSettings, setPs }) {
  const [q, setQ] = useState('');
  const [mixing, setMixing] = useState(false);
  const [items, setItems] = useState([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(true);
  const [synced, setSynced] = useState(true);
  const [error, setError] = useState('');
  const seq = useRef(0);
  const sentinel = useRef(null);
  const off = useOff();
  const [selecting, setSelecting] = useState(false);
  const [sel, setSel] = useState(new Map()); // id -> track, for "Download selected"
  const [armed, setArmed] = useState(false);
  const sk = useSk(); // songs songkey filed show up without a full sync

  const select = selecting ? {
    checked: (t) => sel.has(t.id),
    toggle: (t) => setSel((m) => { const n = new Map(m); if (n.has(t.id)) n.delete(t.id); else n.set(t.id, t); return n; }),
  } : null;
  const stopSelecting = () => { setSelecting(false); setSel(new Map()); };
  const downloadSelected = async () => {
    const fresh = [...sel.values()].filter((t) => !off.ids.has(t.id)); // never re-download what is stored
    const skipped = sel.size - fresh.length;
    stopSelecting();
    if (!fresh.length) return toast('Already offline');
    const err = await offDo('add', { items: offItems(fresh) });
    toast(err || 'Downloading ' + fresh.length + ' songs' + (skipped ? ' (' + skipped + ' already offline)' : ''), err ? 'err' : 'ok');
  };
  // One click on "Download all" only arms it (a big library is a lot of disk); the second one starts.
  const downloadAll = async () => {
    if (!armed) { setArmed(true); setTimeout(() => setArmed(false), 3000); return; }
    setArmed(false);
    const r = await window.offlineAll(q.trim());
    if (r.error) return toast(r.error, 'err');
    offRefresh();
    toast(r.queued ? 'Downloading ' + r.queued + ' songs' + (r.skipped ? ' (' + r.skipped + ' already offline)' : '') : 'Everything is already offline');
  };

  const load = async (reset) => {
    const my = ++seq.current;
    setLoading(true);
    const r = await window.songs(q.trim(), reset ? 0 : items.length, SONGS_PAGE);
    if (my !== seq.current) return; // a newer query superseded this one
    setLoading(false);
    setSynced(r.synced);
    setError(r.error || '');
    setTotal(r.total);
    setItems(reset ? r.items : items.concat(r.items));
  };
  // Reload on typing (debounced) and after a sync finishes.
  useEffect(() => {
    const id = setTimeout(() => load(true), q ? 250 : 0);
    return () => clearTimeout(id);
  }, [q, sync.info && sync.info.at, sk.rev]);

  // Infinite scroll: load the next page when the end of the list is visible.
  useEffect(() => {
    if (!sentinel.current) return;
    const io = new IntersectionObserver((e) => {
      if (e[0].isIntersecting && !loading && items.length < total) load(false);
    });
    io.observe(sentinel.current);
    return () => io.disconnect();
  }, [items.length, total, loading]);

  const searching = q.trim() !== '';
  return html`<main>
    <${SyncBar} sync=${sync} />
    ${error === 'no server configured'
      ? html`<div class="empty">No server configured yet.<br /><button class="primary" onClick=${goSettings}>Add a server</button></div>`
      : !synced && !loading
        ? html`<${NeedsSync} sync=${sync} />`
        : html`
          <${SearchBox} value=${q} onInput=${(e) => setQ(e.target.value)} placeholder="Search all songs" />
          ${selecting ? html`<div class="row" style="margin:12px 0">
            <span class="sub grow">${sel.size} selected</span>
            <button class="sm" onClick=${() => setSel(new Map(items.map((t) => [t.id, t])))}>Select shown</button>
            <button class="primary sm with-icon" disabled=${!sel.size} onClick=${downloadSelected}><${Icon} name="download" size=${14} /> Download</button>
            <button class="ghost sm" onClick=${stopSelecting}>Cancel</button>
          </div>` : html`${!searching ? html`<div class="row" style="margin:12px 0 4px">
            <button class="primary with-icon" disabled=${!total} onClick=${() => playAll(true)}
              title="Favorites and often played songs come first more often"><${Icon} name="shuffle" size=${16} /> Shuffle all</button>
              <button class=${'with-icon' + (mixing ? ' on' : '')} disabled=${!total} aria-expanded=${mixing} onClick=${() => setMixing(!mixing)}
              title="Play by genre and decade"><${Icon} name="mix" size=${16} /> Mix</button>
          </div>
          ${mixing ? html`<${MixPanel} act=${act} toast=${toast} setPs=${setPs} sync=${sync} onClose=${() => setMixing(false)} />` : ''}` : ''}<div class="row" style="margin:8px 0 12px">
            <span class="grow sub">${total} songs</span>
            <button class="sm" disabled=${!total} onClick=${() => setSelecting(true)}>Select</button>
            <button class=${'sm with-icon' + (armed ? ' danger' : '')} disabled=${!total} onClick=${downloadAll}
              title="Downloads the songs that are not offline yet"><${Icon} name="download" size=${14} />
              ${armed ? 'Sure?' : searching ? 'Download ' + total + ' found' : 'Download all'}</button>
          </div>`}
          ${error ? html`<div class="banner">${error}</div>` : ''}
          <div class="tracks">${items.map((t, i) => html`<${TrackRow} key=${t.id} t=${t} n=${i + 1} tracks=${items} start=${i} act=${act} toast=${toast} select=${select} />`)}</div>
          ${!loading && synced && !items.length ? html`<div class="empty">${searching ? 'No songs match.' : 'The library is empty.'}</div>` : ''}
          ${loading ? html`<div class="empty">Loading…</div>` : ''}
          <div ref=${sentinel} style="height:1px"></div>`}
  </main>`;
}

// ---------- Playlists (from the local copy) ----------

function Playlists({ act, toast, sync }) {
  const [res, setRes] = useState(null);
  const [open, setOpen] = useState(null);
  const sk = useSk(); // a song songkey filed changes the playlist: re-read
  useEffect(() => { window.playlists().then(setRes); }, [sync.info && sync.info.at, sk.rev]);

  const playPlaylist = async (e, p) => {
    e.stopPropagation();
    const r = await window.playlistTracks(p.id);
    if (r.error) return toast(r.error, 'err');
    act('play', { tracks: r.items, start: -1 });
  };

  if (open) {
    return html`<${TracksView} head=${{ title: open.name, sub: open.count + ' songs', cover: open.cover }}
      load=${() => window.playlistTracks(open.id)} onBack=${() => setOpen(null)} act=${act} toast=${toast} rev=${sk.rev} />`;
  }
  return html`<main>
    <${SyncBar} sync=${sync} />
    <${SongkeyAdd} toast=${toast} />
    ${res && res.error ? html`<div class="banner">${res.error}</div>` : ''}
    ${res && !res.synced && !res.error ? html`<${NeedsSync} sync=${sync} />` : ''}
    ${res && res.synced && !res.items.length ? html`<div class="empty">This server has no playlists.</div>` : ''}
    <div class="tracks">${(res ? res.items : []).map((p, i) => html`
      <div class="track clickable plitem" key=${p.id} style=${{ animationDelay: Math.min(i, 12) * 30 + 'ms' }} onClick=${() => setOpen(p)}>
        <${Cover} src=${p.cover} cls="s" />
        <div class="grow"><div class="row-title">${p.name}</div><div class="sub">${p.count} songs</div></div>
        <button class="fab icon" title="Play" aria-label=${'Play ' + p.name} onClick=${(e) => playPlaylist(e, p)}><${Icon} name="play" size=${16} /></button>
      </div>`)}</div>
  </main>`;
}

// ---------- Volume: the player's own, the Windows volume is untouched ----------

function Volume({ value, onChange }) {
  return html`<div class="volume">
    <${Icon} name="volume" size=${18} />
    <input type="range" min="0" max="100" step="1" value=${value} aria-label="Volume"
      onInput=${(e) => onChange(+e.target.value, false)} onChange=${(e) => onChange(+e.target.value, true)} />
    <span class="pct">${value}%</span>
  </div>`;
}

// ---------- Seek: drag to move inside the song ----------

// While dragging, the slider shows the dragged spot (the 1 s poll must not
// pull it back); after release it holds that spot until mpv has caught up.
function Seek({ position, duration, act }) {
  const [hold, setHold] = useState(null);
  const timer = useRef(0);
  useEffect(() => () => clearTimeout(timer.current), []);
  const v = hold !== null ? hold : position;
  const seek = (pos) => {
    setHold(pos);
    clearTimeout(timer.current);
    act('seek', { position: pos }).finally(() => { timer.current = setTimeout(() => setHold(null), 1200); });
  };
  return html`
    <input type="range" class="seek" min="0" max=${Math.max(1, Math.floor(duration))} step="1" value=${Math.floor(v)}
      disabled=${!(duration > 0)} aria-label="Seek" aria-valuetext=${fmt(v)}
      onInput=${(e) => { clearTimeout(timer.current); setHold(+e.target.value); }} onChange=${(e) => seek(+e.target.value)} />
    <div class="times"><span>${fmt(v)}</span><span>${fmt(duration)}</span></div>`;
}

// ---------- Now playing + the single queue ----------

const QUEUE_WINDOW = 150;

function NowPlaying({ ps, act, goLibrary, setVolume }) {
  const [page, setPage] = useState({ items: [], from: 0, total: 0 });
  const [over, setOver] = useState(-1); // queue position under the dragged row
  const dragFrom = useRef(-1);
  const from = Math.max(0, ps.index - 3);
  // The queue can hold thousands of tracks: fetch only a window of it, and
  // only when the list changed (version) or the current track moved.
  useEffect(() => {
    let alive = true;
    window.playerQueue(from, QUEUE_WINDOW).then((r) => { if (alive && !r.error) setPage(r); });
    return () => { alive = false; };
  }, [ps.version, from]);

  const cur = ps.current;
  if (!cur) {
    return html`<main><div class="empty">Nothing playing yet.<br /><button class="primary" onClick=${goLibrary}>Browse the library</button></div></main>`;
  }
  const upcoming = ps.queueLen - ps.index - 1;
  const hidden = page.total - (page.from + page.items.length);
  return html`<main>
    ${ps.cover ? html`<img class="cover xl" src=${ps.cover} alt="" />` : html`<div class="cover xl"><${Icon} name="note" size=${64} /></div>`}
    <div class="np-title">${cur.title}</div>
    <div class="np-sub">${cur.artist}${cur.album ? ' · ' + cur.album : ''}</div>
    <${Seek} position=${ps.position} duration=${ps.duration || cur.duration} act=${act} />
    <div class="controls">
      <button class=${'icon' + (ps.shuffle ? ' on' : '')} title=${ps.shuffle ? 'Shuffle: on' : 'Shuffle: off'} aria-pressed=${ps.shuffle} onClick=${() => act('shuffle', { on: !ps.shuffle })}><${Icon} name="shuffle" /></button>
      <button class="icon" title="Previous" onClick=${() => act('prev')}><${Icon} name="prev" size=${26} /></button>
      <button class="icon big" title=${ps.playing ? 'Pause' : 'Play'} onClick=${() => act('toggle')}><${Icon} name=${ps.playing ? 'pause' : 'play'} size=${30} /></button>
      <button class="icon" title="Next" onClick=${() => act('next')}><${Icon} name="next" size=${26} /></button>
      <span style="width:34px"></span>
    </div>
    <${Volume} value=${ps.volume} onChange=${setVolume} />
    <div class="row between"><h2 style="margin:18px 0 8px">Queue · ${ps.queueLen}</h2>
      ${upcoming > 0 ? html`<button class="ghost sm with-icon" onClick=${() => act('clear')}><${Icon} name="trash" size=${14} /> Clear upcoming</button>` : ''}</div>
    <div class="tracks">${page.items.map((t, k) => {
      const i = page.from + k; // absolute position in the queue
      return html`
      <div class=${'track clickable' + (i === ps.index ? ' current' : '') + (over === i ? ' over' : '')} key=${i + ':' + t.id}
        draggable="true"
        onDragStart=${(e) => { dragFrom.current = i; e.dataTransfer.effectAllowed = 'move'; e.dataTransfer.setData('text/plain', String(i)); }}
        onDragOver=${(e) => { e.preventDefault(); if (over !== i) setOver(i); }}
        onDragLeave=${() => setOver(-1)}
        onDrop=${(e) => { e.preventDefault(); const f = dragFrom.current; setOver(-1); dragFrom.current = -1; if (f >= 0 && f !== i) act('move', { from: f, to: i }); }}
        onDragEnd=${() => { setOver(-1); dragFrom.current = -1; }}
        onClick=${() => i !== ps.index && act('jump', { index: i })}>
        <span class="dragi" title="Drag to reorder"><${Icon} name="grip" size=${14} /></span>
        <${Cover} src=${t.cover} cls="s" />
        <div class="grow"><div class="row-title">${t.title}</div><div class="sub">${t.artist}</div></div>
        ${i === ps.index ? html`<span class="badge">${ps.playing ? 'Playing' : 'Paused'}</span>`
          : html`<div class="acts"><${IconBtn} name="close" title="Remove from queue" cls="sm danger" size=${14} onClick=${(e) => { e.stopPropagation(); act('remove', { index: i }); }} /></div>`}
      </div>`;
    })}</div>
    ${hidden > 0 ? html`<div class="sub" style="text-align:center;margin:10px 0">+ ${hidden} more in the queue</div>` : ''}
  </main>`;
}

function MiniPlayer({ ps, act, open }) {
  const cur = ps.current;
  if (!cur) return '';
  const dur = ps.duration || cur.duration;
  const pct = dur > 0 ? Math.min(100, (ps.position / dur) * 100) : 0;
  return html`<div class="mini" onClick=${open}>
    <div class="prog" aria-hidden="true"><div style=${{ width: pct + '%' }}></div></div>
    <${Cover} src=${cur.cover} cls="s" />
    <div class="t"><div class="title row-title">${cur.title}</div><div class="sub">${cur.artist}</div></div>
    <button class="icon" title=${ps.playing ? 'Pause' : 'Play'} onClick=${(e) => { e.stopPropagation(); act('toggle'); }}><${Icon} name=${ps.playing ? 'pause' : 'play'} /></button>
    <button class="icon" title="Next" onClick=${(e) => { e.stopPropagation(); act('next'); }}><${Icon} name="next" /></button>
  </div>`;
}

// ---------- Settings: appearance, audio, servers ----------

function AppearanceSettings({ ap, setAp }) {
  return html`<div class="card" style="margin-bottom:16px">
    <h2 style="margin-top:0">Appearance</h2>
    <div class="sub">Accent color</div>
    <div class="swatches">
      ${ACCENTS.map((c) => html`<button class=${'swatch' + (ap.accent === c ? ' on' : '')} key=${c} style=${{ '--c': c }} title=${c} aria-label=${'Accent ' + c} aria-pressed=${ap.accent === c} onClick=${() => setAp({ ...ap, accent: c })}></button>`)}
      <input type="color" value=${ap.accent} title="Pick any color" aria-label="Custom accent color" onInput=${(e) => setAp({ ...ap, accent: e.target.value })} />
    </div>
    <div class="sub" style="margin-bottom:8px">Background</div>
    <div class="tones">
      ${Object.keys(TONES).map((t) => html`<button class=${'tone' + (ap.surface === t ? ' on' : '')} key=${t} style=${{ '--c': TONES[t].bg }} aria-pressed=${ap.surface === t} onClick=${() => setAp({ ...ap, surface: t })}><span class="dot2"></span>${TONE_NAMES[t]}</button>`)}
    </div>
  </div>`;
}

const BAND_LABELS = ['31', '62', '125', '250', '500', '1k', '2k', '4k', '8k', '16k'];

function AudioSettings({ toast, setVolume, volume }) {
  const [a, setA] = useState(null);
  const [eq, setEq] = useState(null); // local copy while the sliders move
  useEffect(() => { window.audioInfo().then((r) => { setA(r); setEq(r.eq); }); }, []);
  if (!a) return html`<div class="card"><div class="sub">Loading audio…</div></div>`;
  if (a.error) return html`<div class="banner">Audio: ${a.error}</div>`;

  const apply = async (op, req) => {
    const r = await window.audioDo(op, req);
    if (r.error) { toast(r.error, 'err'); return; }
    setA(r); setEq(r.eq);
  };
  const sendEq = (next) => { setEq(next); return apply('eq', { eq: next }); };
  const setGain = (i, v) => { const gains = eq.gains.slice(); gains[i] = v; setEq({ ...eq, gains, preset: 'custom' }); };

  return html`<div class="card" style="margin-bottom:16px">
    <h2 style="margin-top:0">Audio</h2>
    <label>Output device
      <select value=${a.device} onChange=${(e) => apply('device', { name: e.target.value })}>
        ${a.devices.map((d) => html`<option value=${d.name} key=${d.name}>${d.name === 'auto' ? 'System default' : d.description}</option>`)}
      </select>
    </label>
    <div style="margin-top:12px"><${Volume} value=${volume} onChange=${setVolume} /></div>

    <div class="row between" style="margin:16px 0 8px">
      <label class="check"><input type="checkbox" checked=${eq.enabled} onChange=${(e) => sendEq({ ...eq, enabled: e.target.checked })} /> Equalizer</label>
      <select class="auto" disabled=${!eq.enabled} value=${eq.preset}
        onChange=${(e) => { const n = e.target.value; if (a.presets[n]) sendEq({ ...eq, preset: n, gains: a.presets[n] }); }}>
        ${a.presetOrder.map((n) => html`<option value=${n} key=${n}>${n[0].toUpperCase() + n.slice(1)}</option>`)}
        ${eq.preset === 'custom' ? html`<option value="custom">Custom</option>` : ''}
      </select>
    </div>
    <div class=${'eq' + (eq.enabled ? '' : ' off')}>
      ${eq.gains.map((g, i) => html`<div class="band" key=${i}>
        <span class="db">${g > 0 ? '+' : ''}${g}</span>
        <input type="range" class="vslider" min="-12" max="12" step="1" value=${g} disabled=${!eq.enabled} aria-label=${BAND_LABELS[i] + ' Hz'}
          onInput=${(e) => setGain(i, +e.target.value)} onChange=${(e) => { const gains = eq.gains.slice(); gains[i] = +e.target.value; sendEq({ ...eq, gains, preset: 'custom' }); }} />
        <span class="hz">${BAND_LABELS[i]}</span>
      </div>`)}
    </div>
    <div class="sub" style="margin-top:8px">${eq.enabled ? 'Uses a little extra CPU while on.' : 'Off: no filter runs, no extra CPU.'}
      ${eq.enabled ? html`<button class="ghost sm" onClick=${() => sendEq({ ...eq, preset: 'flat', gains: a.presets.flat })}>Reset</button>` : ''}</div>
  </div>`;
}

function ServerForm({ server, canCancel, onDone, onCancel }) {
  const [f, setF] = useState({
    id: server ? server.id : '', type: server ? server.type : 'subsonic', name: server ? server.name : '',
    url: server ? server.url : '', user: server ? server.user : '', password: '',
  });
  const [status, setStatus] = useState({ kind: '', text: '' });
  const [busy, setBusy] = useState(false);
  const failedOnce = useRef(false);
  const set = (k) => (e) => { failedOnce.current = false; setF({ ...f, [k]: e.target.value }); };

  const test = async () => {
    setStatus({ kind: 'busy', text: 'Connecting…' });
    setBusy(true);
    const err = await window.testServer(f);
    setBusy(false);
    setStatus(err ? { kind: 'err', text: err } : { kind: 'ok', text: 'Connected' });
    return err;
  };
  const submit = async (e) => {
    e.preventDefault();
    if (!failedOnce.current) {
      const err = await test();
      if (err) { // an offline server must not block saving: pressing Save again keeps it
        failedOnce.current = true;
        setStatus({ kind: 'err', text: err + ' — press Save again to keep it anyway' });
        return;
      }
    }
    failedOnce.current = false;
    const err = await window.saveServer(f);
    if (err) return setStatus({ kind: 'err', text: err });
    onDone();
  };

  return html`<main>
    <h1>${server ? 'Edit server' : 'Add server'}</h1>
    <p class="hint">${server ? '' : 'Connect jbn-player to your music server to start listening.'}</p>
    <form autocomplete="off" novalidate onSubmit=${submit}>
      <label>Type
        <select value=${f.type} onChange=${set('type')}><option value="subsonic">Subsonic API (Navidrome, Airsonic, ...)</option></select>
      </label>
      <label>Name (optional)<input placeholder="Home server" value=${f.name} onInput=${set('name')} /></label>
      <label>Server URL<input placeholder="https://music.example.com" spellcheck="false" value=${f.url} onInput=${set('url')} /></label>
      <label>Username<input spellcheck="false" value=${f.user} onInput=${set('user')} /></label>
      <label>Password<input type="password" placeholder=${server && server.hasPassword ? 'Unchanged' : ''} value=${f.password} onInput=${set('password')} /></label>
      <div class=${'status ' + status.kind} role="status" aria-live="polite">${status.text ? html`<span class="dot"></span>${status.text}` : ''}</div>
      <div class="row">
        <button type="button" disabled=${busy} onClick=${test}>Test connection</button>
        <span class="grow"></span>
        ${canCancel ? html`<button type="button" class="ghost" onClick=${onCancel}>Cancel</button>` : ''}
        <button type="submit" class="primary" disabled=${busy}>Save</button>
      </div>
    </form>
  </main>`;
}

function OfflineSettings({ toast }) {
  const off = useOff();
  const [armed, setArmed] = useState(false);
  const s = off.status;
  const [dir, setDir] = useState('');
  const setFolder = async (value) => {
    const err = await offDo('setdir', { name: value });
    if (err) return toast(err, 'err');
    setDir('');
    toast(value ? 'Offline folder changed' : 'Using the default folder');
  };
  const clear = async () => {
    if (!armed) { setArmed(true); setTimeout(() => setArmed(false), 3000); return; } // two-step delete
    setArmed(false);
    const err = await offDo('clear', {});
    if (err) toast(err, 'err'); else toast('Offline copies removed');
  };
  return html`<div class="card" style="margin-bottom:16px">
    <div class="row between"><h2 style="margin:0">Offline</h2>
      ${s.count ? (armed
        ? html`<button class="ghost danger sm" onClick=${clear}>Sure?</button>`
        : html`<${IconBtn} name="trash" title="Remove all offline copies" cls="danger" onClick=${clear} />`) : ''}</div>
    <div class="sub">${s.count} songs stored · ${MB(s.bytes)}</div>
    ${s.pending ? html`<div class="row" style="margin-top:6px"><div class="sub grow">Downloading ${s.pending} left${s.current ? ' · ' + s.current : ''}</div>
      <button class="sm" onClick=${() => offDo('cancel', {})}>Stop</button></div>` : ''}
    ${s.failed ? html`<div class="banner" style="margin-top:8px">${s.failed} failed: ${s.lastError}</div>` : ''}
    <div class="sub" style="margin-top:10px">Folder${s.customDir ? '' : ' (default)'}: <span style="word-break:break-all">${s.dir || '—'}</span></div>
    <div class="row" style="margin-top:6px">
      <input class="grow" type="text" placeholder="D:\\Music\\offline" value=${dir} onInput=${(e) => setDir(e.target.value)} aria-label="Offline folder" />
      <button class="sm" disabled=${!dir.trim()} onClick=${() => setFolder(dir.trim())}>Use</button>
      ${s.customDir ? html`<button class="ghost sm" onClick=${() => setFolder('')}>Default</button>` : ''}
    </div>
    <div class="sub" style="margin-top:6px">Songs already downloaded stay in the old folder. Downloaded songs play without the server; removing them never touches the server.</div>
  </div>`;
}

// The global shortcut that opens this window (the player process registers it).
// While a new one is recorded the player releases the current one, so pressing
// it reaches this page instead of closing the window.
const MOD_KEYS = new Set([16, 17, 18, 91, 92]); // Shift, Ctrl, Alt, Win
function comboOf(e) {
  const k = e.keyCode; // the Windows virtual-key code, which is what RegisterHotKey takes
  let key = '';
  if ((k >= 65 && k <= 90) || (k >= 48 && k <= 57)) key = String.fromCharCode(k);
  else if (k >= 112 && k <= 123) key = 'F' + (k - 111);
  if (!key) return { error: 'Use a letter, a digit or F1-F12' };
  if (!e.ctrlKey && !e.altKey) return { error: 'Hold Ctrl or Alt too' };
  return { combo: [e.ctrlKey && 'Ctrl', e.altKey && 'Alt', e.shiftKey && 'Shift', key].filter(Boolean).join('+') };
}

// On Linux the desktop owns the keys (GlobalShortcuts portal): the window shows
// what the desktop assigned and opens the desktop's dialog to change it.
function DesktopShortcut({ st, setSt, toast }) {
  const [hint, setHint] = useState('');
  const run = async (op, value, done) => {
    const r = await window.hotkeyDo(op, value);
    if (r.error) { setHint(r.error); return; }
    setSt(r); setHint(''); if (done) toast(done);
  };
  const keys = st.off ? 'Off'
    : st.hotkey || (st.active || st.failure ? 'No keys assigned' : 'Waiting for the desktop…');
  return html`<div class="card" style="margin-bottom:16px">
    <h2 style="margin-top:0">Shortcut</h2>
    <div class="sub" style="white-space:normal">Opens and closes this window from anywhere, even inside a game.</div>
    <div class="row" style="margin-top:8px">
      <span class="kbd grow">${keys}</span>
      ${st.off
        ? html`<button class="sm" onClick=${() => run('set', st.default, 'Shortcut turned on')}>Turn on</button>`
        : st.configurable ? html`<button class="sm" onClick=${() => run('configure', '')}>Change</button>` : ''}
    </div>
    ${hint ? html`<div class="banner" style="margin:8px 0 0">${hint}</div>` : ''}
    ${!st.off ? html`<div class="row" style="margin-top:6px">
      <button class="ghost sm" onClick=${() => run('set', '', 'Shortcut turned off')}>Turn off</button>
    </div>` : ''}
    <div class="sub" style="white-space:normal;margin-top:6px">Your desktop keeps the keys. You can also change them in its settings (KDE: System Settings › Shortcuts › jbn-player); press Apply there to save.</div>
  </div>`;
}

function ShortcutSettings({ toast }) {
  const [st, setSt] = useState(null);
  const [rec, setRec] = useState(false);
  const [hint, setHint] = useState('');
  const btn = useRef(null);
  useEffect(() => { window.getHotkey().then(setSt); }, []);
  useEffect(() => { if (rec && btn.current) btn.current.focus(); }, [rec]);
  if (!st) return html`<div class="card" style="margin-bottom:16px"><div class="sub">Loading shortcut…</div></div>`;
  if (st.unsupported) return html`<div class="card" style="margin-bottom:16px">
    <h2 style="margin-top:0">Shortcut</h2>
    <div class="sub" style="white-space:normal">This system does not let apps register global shortcuts. Add one in your desktop settings (KDE: System Settings › Shortcuts › Add New › Command) that runs:</div>
    <div class="row" style="margin-top:8px"><span class="kbd grow">jbn-player --toggle</span></div>
  </div>`;
  if (st.desktop) return html`<${DesktopShortcut} st=${st} setSt=${setSt} toast=${toast} />`;

  const start = async () => { setHint(''); setRec(true); await window.hotkeyDo('suspend', ''); };
  const stop = async () => { setRec(false); setHint(''); setSt(await window.hotkeyDo('resume', '')); };
  const save = async (value, done) => {
    const r = await window.hotkeyDo('set', value);
    if (r.error) { setHint(r.error); return false; }
    setSt(r); setRec(false); setHint(''); toast(done);
    return true;
  };
  const onKey = async (e) => {
    e.preventDefault();
    e.stopPropagation(); // Escape must not close the window here
    if (e.keyCode === 27) return stop();
    if (MOD_KEYS.has(e.keyCode)) return;
    const c = comboOf(e);
    if (c.error) return setHint(c.error);
    await save(c.combo, 'Shortcut set to ' + c.combo);
  };
  const reset = () => save(st.default, 'Shortcut set to ' + st.default);
  const turnOff = () => save('', 'Shortcut turned off');

  const taken = st.hotkey && !st.active && !rec;
  return html`<div class="card" style="margin-bottom:16px">
    <h2 style="margin-top:0">Shortcut</h2>
    <div class="sub" style="white-space:normal">Opens and closes this window from anywhere, even inside a game.</div>
    <div class="row" style="margin-top:8px">
      ${rec
        ? html`<button ref=${btn} class="kbd rec grow" onKeyDown=${onKey} onBlur=${stop}>Press the new shortcut…</button>`
        : html`<span class="kbd grow">${st.hotkey || 'Off'}</span>`}
      ${rec
        ? html`<button class="ghost sm" onMouseDown=${(e) => e.preventDefault()} onClick=${stop}>Cancel</button>`
        : html`<button class="sm" onClick=${start}>Change</button>`}
    </div>
    ${hint ? html`<div class="banner" style="margin:8px 0 0">${hint}</div>` : ''}
    ${taken ? html`<div class="banner" style="margin:8px 0 0">${st.hotkey} is in use by another application. Pick another one.</div>` : ''}
    ${!rec ? html`<div class="row" style="margin-top:6px">
      ${st.hotkey !== st.default ? html`<button class="ghost sm" onClick=${reset}>Use ${st.default}</button>` : ''}
      ${st.hotkey ? html`<button class="ghost sm" onClick=${turnOff}>Turn off</button>` : ''}
    </div>` : ''}
    <div class="sub" style="white-space:normal;margin-top:6px">Windows refuses a shortcut another app already registered, and you will see why. Shortcuts a game uses only inside itself cannot be detected: this one takes the keys first, so pick one the game does not use.</div>
  </div>`;
}

// ---------- Updates ----------

// installUpdate starts the installer; it stops and restarts jbn-player.
async function installUpdate(toast) {
  const r = await window.updateDo('install', '');
  if (r.error) { toast(r.error, 'err'); return; }
  toast('Updating… jbn-player restarts in a moment');
}

// UpdateNotice: a newer release is out and the user has not said "Later" to it.
function UpdateNotice({ upd, setUpd, toast }) {
  if (!upd || !upd.available || upd.dismissed) return '';
  const later = async () => {
    await window.updateDo('dismiss', upd.latest);
    setUpd({ ...upd, dismissed: true });
  };
  return html`<div class="update" role="status">
    <span>jbn-player ${upd.latest} is available.${upd.canInstall ? '' : ' Run the install command again to update.'}</span>
    ${upd.canInstall ? html`<button class="primary sm" onClick=${() => installUpdate(toast)}>Update</button>` : ''}
    <button class="ghost sm" onClick=${later}>Later</button>
  </div>`;
}

function AboutSettings({ upd, setUpd, toast }) {
  const [checking, setChecking] = useState(false);
  if (!upd) return '';
  const check = async () => {
    setChecking(true);
    const r = await window.updateInfo(true);
    setChecking(false);
    setUpd(r);
    if (r.error) toast('Could not check: ' + r.error, 'err');
    else if (!r.available) toast('jbn-player is up to date');
  };
  const dev = !/^v\d/.test(upd.current);
  return html`<div class="card" style="margin-bottom:16px">
    <h2 style="margin-top:0">About</h2>
    <div class="row">
      <span class="grow">jbn-player ${upd.current}</span>
      ${!dev ? html`<button class="sm" disabled=${checking} onClick=${check}>${checking ? 'Checking…' : 'Check now'}</button>` : ''}
    </div>
    ${upd.available ? html`<div class="row" style="margin-top:8px">
      <span class="grow">${upd.latest} is available.${upd.canInstall ? '' : ' Run the install command again to update.'}</span>
      ${upd.canInstall ? html`<button class="primary sm" onClick=${() => installUpdate(toast)}>Update</button>` : ''}
    </div>` : ''}
    ${dev ? html`<div class="sub" style="white-space:normal;margin-top:6px">A development build does not look for updates.</div>` : ''}
  </div>`;
}

function Settings({ onChanged, toast, setVolume, volume, ap, setAp, upd, setUpd }) {
  const [list, setList] = useState(null);
  const [form, setForm] = useState(null); // null = list, {} = new, server = edit
  const [armed, setArmed] = useState('');
  const load = async () => {
    const l = await window.getServers();
    setList(l);
    if (l.length === 0) setForm({}); // first run goes straight to the setup form
  };
  useEffect(() => { load(); }, []);
  if (list === null) return html`<main></main>`;

  const changed = async () => { setForm(null); await load(); onChanged(); };
  if (form) {
    return html`<${ServerForm} server=${form.id ? form : null} canCancel=${list.length > 0} onDone=${changed} onCancel=${() => setForm(null)} />`;
  }
  const del = async (s) => {
    if (armed !== s.id) { setArmed(s.id); setTimeout(() => setArmed(''), 3000); return; } // two-step delete
    await window.deleteServer(s.id); setArmed(''); changed();
  };
  return html`<main>
    <${AppearanceSettings} ap=${ap} setAp=${setAp} />
    <${AudioSettings} toast=${toast} setVolume=${setVolume} volume=${volume} />
    <${ShortcutSettings} toast=${toast} />
    <${OfflineSettings} toast=${toast} />
    <${SongkeySettings} toast=${toast} />
    <${AboutSettings} upd=${upd} setUpd=${setUpd} toast=${toast} />
    <div class="row between" style="margin-bottom:12px"><h2 style="margin:0">Servers</h2><button class="primary" onClick=${() => setForm({})}>+ Add server</button></div>
    <ul class="servers">${list.map((s, i) => html`
      <li class=${'server' + (s.active ? ' active' : '')} key=${s.id} style=${{ animationDelay: i * 40 + 'ms' }}>
        <div class="row"><span class="name">${s.name}</span>${s.active ? html`<span class="badge">In use</span>` : ''}</div>
        <div class="sub">${s.user} @ ${s.url}</div>
        <div class="actions">
          ${!s.active ? html`<${IconBtn} name="check" title="Use this server" onClick=${async () => { await window.setActive(s.id); changed(); }} />` : ''}
          <${IconBtn} name="edit" title="Edit" onClick=${() => setForm(s)} />
          ${armed === s.id
            ? html`<button class="ghost danger sm" onClick=${() => del(s)}>Sure?</button>`
            : html`<${IconBtn} name="trash" title="Delete" cls="danger" onClick=${() => del(s)} />`}
        </div>
      </li>`)}</ul>
  </main>`;
}

// ---------- App shell ----------

const EMPTY_PS = { queueLen: 0, version: 0, index: 0, current: null, playing: false, shuffle: false, position: 0, duration: 0, volume: 100, cover: '', error: '' };
let initialAppearance = { accent: '#2d7be0', surface: 'graphite' };

const WIDE = window.matchMedia('(min-width: 640px)'); // settings.WideFrom

function App() {
  const [tab, setTab] = useState('albums');
  const [ps, setPs] = useState(EMPTY_PS);
  const [toastMsg, setToastMsg] = useState(null);
  const [libKey, setLibKey] = useState(0); // bump after server changes
  const [info, setInfo] = useState(null);
  const [syncing, setSyncing] = useState(false);
  const [ap, setApState] = useState(initialAppearance);
  const [upd, setUpd] = useState(null); // update notice (update.go)
  const toastTimer = useRef(0);
  const volTouched = useRef(0); // while the slider is being used, polled volumes must not move it back
  const volTimer = useRef(0);
  const apTimer = useRef(0);

  const toast = (text, kind = 'ok') => {
    setToastMsg({ text, kind });
    clearTimeout(toastTimer.current);
    toastTimer.current = setTimeout(() => setToastMsg(null), 2200);
  };

  // Colors change at once; they are saved a moment after the last change.
  const setAp = (next) => {
    setApState(next);
    applyAppearance(next);
    clearTimeout(apTimer.current);
    apTimer.current = setTimeout(() => window.setAppearance({ accent: next.accent, surface: next.surface }), 400);
  };

  // Poll the light player state while the window is open (nothing runs once it is closed).
  useEffect(() => {
    let alive = true;
    const tick = async () => {
      if (document.visibilityState === 'hidden') return;
      const r = await window.playerState();
      if (alive) setPs((prev) => (Date.now() - volTouched.current < 1500 ? { ...r, volume: prev.volume } : r));
    };
    tick();
    const id = setInterval(tick, 1000);
    return () => { alive = false; clearInterval(id); };
  }, []);

  const act = async (op, req = {}) => {
    const r = await window.playerDo(op, req);
    if (r.error) { toast(r.error, 'err'); return false; }
    setPs(r);
    return true;
  };

  // Offline mode: the server is asked on open and every 30 s while the window
  // is open. When the answer changes, every view reloads with what is available.
  const [offline, setOffline] = useState(false);
  const offlineRef = useRef(false);
  const goOffline = (on) => {
    if (on === offlineRef.current) return;
    offlineRef.current = on;
    setOffline(on);
    setLibKey((k) => k + 1);
  };
  const checkServer = async () => { const r = await window.serverStatus(); goOffline(!!r.offline); };
  useEffect(() => {
    checkServer();
    const id = setInterval(checkServer, 30000);
    return () => clearInterval(id);
  }, []);

  // Plays the whole library: this replaces THE queue, it never makes another one.
  const playAll = async (shuffle) => {
    const r = await window.playAll(shuffle);
    if (r.error) return toast(r.error, 'err');
    setPs(r);
    toast(shuffle ? 'Shuffling all songs' : 'Playing all songs');
  };

  // The slider moves at once; the player is told at most every 100 ms, and at the end.
  const setVolume = (level, final) => {
    volTouched.current = Date.now();
    setPs((p) => ({ ...p, volume: level }));
    clearTimeout(volTimer.current);
    volTimer.current = setTimeout(() => window.audioDo('volume', { level }), final ? 0 : 100);
  };

  useEffect(() => { window.syncInfo().then(setInfo); offRefresh(); }, [libKey]);
  // songkey: follow the jobs while the window is open; say when a song reached the playlist.
  useEffect(() => {
    SK.onFiled = (names) => toast(names.length === 1 ? 'Added to the playlist: ' + names[0] : names.length + ' songs added to the playlist');
    skLoad();
    return () => { SK.onFiled = null; clearTimeout(SK.timer); };
  }, [libKey]);
  const runSync = async () => {
    if (syncing) return;
    setSyncing(true);
    const r = await window.syncLibrary();
    setSyncing(false);
    if (r.error) return toast(r.error, 'err');
    setInfo(r);
    toast('Synced ' + r.songs + ' songs, ' + r.playlists + ' playlists');
  };
  const sync = { info, syncing, run: runSync };

  // The wide layout (style.css) starts at the width where the window stays open.
  const [wide, setWide] = useState(WIDE.matches);
  useEffect(() => { const f = () => setWide(WIDE.matches); WIDE.addEventListener('change', f); return () => WIDE.removeEventListener('change', f); }, []);

  // At most once a day the popup asks GitHub for a newer release.
  useEffect(() => { window.updateInfo(false).then(setUpd); }, []);

  // First run: no server yet means the setup form comes first.
  useEffect(() => { window.getServers().then((l) => { if (l.length === 0) setTab('settings'); }); }, []);

  const sk = useSk(); // without songkey there is nothing to download from
  const tabs = [['albums', 'Albums', 'albums'], ['songs', 'Songs', 'songs'], ['playlists', 'Playlists', 'playlists'],
    ...(sk.cfg && sk.cfg.configured ? [['downloads', 'Downloads', 'download']] : []), ['now', 'Playing', 'playing'], ['settings', 'Settings', 'settings']];
  return html`
    <div class="grip" title="Drag to move" onMouseDown=${() => window.startDrag()}></div>
    ${['n', 's', 'e', 'w', 'ne', 'nw', 'se', 'sw'].map((e) => html`<div class=${'rz ' + e} onMouseDown=${(ev) => { if (ev.button === 0) { ev.preventDefault(); window.startResize(e); } }}></div>`)}
    <div class="corner">
    ${offline ? html`<button class="offline-badge" title="Offline: showing downloaded music only. Click to check the server again."
      aria-label="Offline mode. Check the server again" onClick=${checkServer}><${Icon} name="nowifi" size=${15} /></button>` : ''}
      <${IconBtn} name=${wide ? 'shrink' : 'expand'} title=${(wide ? 'Compact' : 'Wide') + ' window (Ctrl+E)'} cls="win" size=${14} onClick=${() => window.toggleWide()} />
      ${wide ? html`<${IconBtn} name="close" title="Close (Esc)" cls="win" size=${14} onClick=${() => window.closeIsland()} />` : ''}
    </div>
    ${tab === 'albums' ? html`<${Albums} key=${libKey} act=${act} toast=${toast} goSettings=${() => setTab('settings')} offline=${offline} onOffline=${() => goOffline(true)} />` : ''}
    ${tab === 'songs' ? html`<${Songs} key=${libKey} act=${act} toast=${toast} sync=${sync} playAll=${playAll} goSettings=${() => setTab('settings')} setPs=${setPs} />` : ''}
    ${tab === 'playlists' ? html`<${Playlists} key=${libKey} act=${act} toast=${toast} sync=${sync} />` : ''}
    ${tab === 'downloads' ? html`<${Downloads} key=${libKey} toast=${toast} />` : ''}
    ${tab === 'now' ? html`<${NowPlaying} ps=${ps} act=${act} goLibrary=${() => setTab('albums')} setVolume=${setVolume} />` : ''}
    ${tab === 'settings' ? html`<${Settings} onChanged=${() => setLibKey(libKey + 1)} toast=${toast} setVolume=${setVolume} volume=${ps.volume} ap=${ap} setAp=${setAp} upd=${upd} setUpd=${setUpd} />` : ''}
    ${tab !== 'settings' ? html`<${UpdateNotice} upd=${upd} setUpd=${setUpd} toast=${toast} />` : ''}
    ${ps.error && tab !== 'settings' ? html`<div class="banner" style="margin:0 16px 8px">${ps.error}</div>` : ''}
    ${tab !== 'now' ? html`<${MiniPlayer} ps=${ps} act=${act} open=${() => setTab('now')} />` : ''}
    ${toastMsg ? html`<div class=${'toast ' + toastMsg.kind}>${toastMsg.text}</div>` : ''}
    <nav>${tabs.map(([k, label, icon]) => html`<button class=${tab === k ? 'active' : ''} onClick=${() => setTab(k)}><${Icon} name=${icon} size=${20} /><span>${label}</span></button>`)}</nav>`;
}

// The window has no title bar: Esc closes it (clicking elsewhere does too,
// unless it is wide) and Ctrl+E switches between compact and wide.
window.addEventListener('keydown', (e) => {
  if (e.key === 'Escape') window.closeIsland();
  if (e.ctrlKey && !e.altKey && !e.shiftKey && e.key.toLowerCase() === 'e') { e.preventDefault(); window.toggleWide(); }
});

// Apply the saved colors before the first paint so the window never flashes the default look.
window.getAppearance()
  .then((a) => { if (a && !a.error) { initialAppearance = { accent: a.accent, surface: a.surface }; applyAppearance(initialAppearance); } })
  .catch(() => {})
  .finally(() => render(html`<${App} />`, document.getElementById('app')));
