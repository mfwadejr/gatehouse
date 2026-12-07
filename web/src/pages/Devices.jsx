import { SkippingDns } from './DnsCheck.jsx';
import { TagChips, TagEditor, useSets } from '../sets.jsx';
import React, { useEffect, useMemo, useRef, useState } from 'react';
import { hashQuery, useHashTab } from '../hashtab.js';
import { del, get, patch, post, put, useData } from '../api.js';
import DeviceIcon, { ICON_LABELS } from '../DeviceIcon.jsx';
import { NewDevice } from '../AddrPicker.jsx';
import DeviceMap from './DeviceMap.jsx';
import { Chart } from '../charts.jsx';
import VirtualOverride from './VirtualOverride.jsx';
import Approval from './Approval.jsx';
import { BulkDialog, ExportDialog, UndoStrip } from '../BulkTools.jsx';
import ImportDevices from '../ImportDevices.jsx';
import { OpenPortModal } from './Forwards.jsx';
import Profiles, { pauseChoices, whenText } from './Profiles.jsx';
import { WhyBody } from './Why.jsx';
import { Button, Card, Empty, Field, Input, Modal, Note, Page, Pill, Segmented, Select, Tabs, ToggleRow, useAction, useToast, fmt, usePortNames } from '../ui.jsx';

const LEVEL_WORD = { off: 'No filtering', basic: 'Basic', enhanced: 'Enhanced', custom: 'Custom' };
const withLevel = (p) => (p ? `${p.name} (${LEVEL_WORD[p.level] || p.level})` : '');

// What "Follow its profile" means for this device right now: its own profile, else its network's, else the default.
function filteringChoices(info, groupId) {
  let follow = 'Follow its profile';
  if (info) {
    const own = groupId ? (info.profiles || []).find((g) => g.id === groupId) : null;
    if (own) follow = `Follow its profile: ${withLevel(own)}`;
    else if (info.network_profile) follow = `Follow the network's profile: ${withLevel(info.network_profile)}`;
    else if (info.default) follow = `Follow the default: ${LEVEL_WORD[info.default.level] || info.default.level}`;
    else follow = 'Follow its profile: none set';
  }
  return [{ value: 'filtered', label: follow }, { value: 'unfiltered', label: 'Never filter this device' }];
}

const bytes = (n) => {
  if (!n) return '0 B';
  const u = ['B', 'KB', 'MB', 'GB', 'TB'];
  let i = 0, v = n;
  while (v >= 1000 && i < u.length - 1) { v /= 1000; i++; }
  return `${v >= 100 || i === 0 ? Math.round(v) : v.toFixed(1)} ${u[i]}`;
};
const bits = (n) => {
  if (!n || n < 1000) return n ? '<1 kb/s' : '0';
  const u = ['kb/s', 'Mb/s', 'Gb/s'];
  let i = 0, v = n / 1000;
  while (v >= 1000 && i < u.length - 1) { v /= 1000; i++; }
  return `${v >= 100 ? Math.round(v) : v.toFixed(1)} ${u[i]}`;
};

const COLUMNS = [
  { id: 'vendor', label: 'Maker', show: (d) => d.vendor || '–' },
  { id: 'network', label: 'Network', show: (d) => d.network || '–' },
  { id: 'override', label: 'Override', show: (d) => d.override_network ? <Pill>{d.override_network}</Pill> : <span className="muted">–</span> },
  { id: 'conn', label: 'Connection', show: (d) => <Conn d={d} /> },
  { id: 'ip', label: 'Address', show: (d) => <span className="mono">{d.ip || '–'}</span> },
  { id: 'activity', label: 'Activity', show: (d) => d.online && (d.down_bps || d.up_bps) ? <span className="small">↓ {bits(d.down_bps)} · ↑ {bits(d.up_bps)}</span> : <span className="muted small">idle</span> },
  { id: 'today', label: 'Used today', show: (d) => d.today_down || d.today_up ? <span className="small">↓ {bytes(d.today_down)} · ↑ {bytes(d.today_up)}</span> : <span className="muted small">–</span> },
  { id: 'group', label: 'Profile', show: (d) => d.group || 'Default' },
  { id: 'internet', label: 'Internet', show: (d) => <Pill tone={d.internet ? 'good' : 'bad'}>{d.internet ? 'Allowed' : 'Paused'}</Pill> },
  { id: 'via', label: 'Sent through', show: (d) => d.via ? <span>{d.via}{d.via_state && d.via_state !== 'up' && <Pill tone="warn">VPN not working</Pill>}</span> : <span className="muted">–</span> },
  { id: 'seen', label: 'Seen', show: (d) => (d.online ? 'now' : fmt.ago(d.last_seen)) },
];
const DEFAULT_COLS = ['network', 'conn', 'ip', 'activity'];
const PAGE_SIZES = [10, 15, 25, 50, 100];

function Conn({ d }) {
  const pn = usePortNames();
  if (!d.conn) return <span className="muted">–</span>;
  if (d.conn === 'vpn') return <span>VPN</span>;
  return <span>Wired{d.port ? <span className="muted small"> · {pn(d.port)}</span> : ''}</span>;
}

function IconPicker({ d, onChanged }) {
  const [run, busy] = useAction();
  const file = useRef(null);
  const set = (body) => run(() => patch(`/api/devices/${d.id}`, body)).then(onChanged);
  const upload = async (f) => {
    if (!f) return;
    if (f.size > 100 * 1024) { await run(async () => { throw new Error('The picture is too big. Keep it under 100 KB.'); }); return; }
    const data = await new Promise((res, rej) => { const r = new FileReader(); r.onload = () => res(String(r.result).split(',')[1]); r.onerror = rej; r.readAsDataURL(f); });
    const r = await run(() => post('/api/device-icons', { name: f.name, data }));
    if (r) set({ icon_id: r.id });
  };
  return (
    <div className="stack">
      <div className="iconpick">
        {Object.entries(ICON_LABELS).map(([k, label]) => (
          <button key={k} type="button" title={label} aria-label={label} disabled={busy}
            className={!d.icon_id && (d.icon || d.icon_guess) === k ? 'on' : ''} onClick={() => set({ icon: k, icon_id: 0 })}>
            <DeviceIcon d={{ icon: k }} size={22} />
          </button>
        ))}
      </div>
      <div className="inline">
        <Button small onClick={() => file.current?.click()} disabled={busy}>Upload your own picture</Button>
        {d.icon_id > 0 && <Button small kind="danger" onClick={() => set({ icon_id: 0 })} disabled={busy}>Remove it</Button>}
        {(d.icon || d.icon_id > 0) && <Button small onClick={() => set({ icon: '', icon_id: 0 })} disabled={busy}>Let NopeWarden guess</Button>}
        <input ref={file} type="file" accept="image/png,image/jpeg,image/webp" hidden onChange={(e) => { upload(e.target.files?.[0]); e.target.value = ''; }} />
      </div>
      <span className="hint">PNG, JPEG or WebP, up to 100 KB.</span>
    </div>
  );
}

function Details({ d, groups, sets, onClose, onSaved, onManage }) {
  const pn = usePortNames();
  const toast = useToast();
  const [run, busy] = useAction();
  const { data: det, reload } = useData(`/api/devices/${d.id}/details`);
  const [f, setF] = useState({ name: d.name || '', group_id: d.group_id || 0, policy: d.policy || 'filtered', internet: d.internet, notes: d.notes || '' });
  const [fixIP, setFixIP] = useState('');
  const vpn = d.source === 'vpn';
  const speed = useMemo(() => [{ key: 'down', name: 'Download', color: 'var(--color-chart-traffic-down)', pts: (det?.traffic?.points || []).map((p) => [p.t, p.down]) }, { key: 'up', name: 'Upload', color: 'var(--color-chart-traffic-up)', pts: (det?.traffic?.points || []).map((p) => [p.t, p.up]) }], [det]);
  const save = async () => { if (await run(() => patch(`/api/devices/${d.id}`, f), 'Saved.')) { onSaved(); onClose(); } };
  const keep = (keepIt) => run(() => put(`/api/devices/${d.id}/reservation`, { keep: keepIt, ip: fixIP }), keepIt ? 'This device will always get this address.' : 'Address no longer fixed.').then(() => { reload(); onSaved(); });
  return (
    <Modal title={d.name || d.hostname || d.mac} onClose={onClose}
      footer={vpn ? <Button onClick={onClose}>Close</Button> : <><Button onClick={onClose}>Cancel</Button><Button kind="primary" disabled={busy} onClick={save}>Save</Button></>}>
      <div className="inline" style={{ gap: '.75rem' }}>
        <span className="devicon big"><DeviceIcon d={d} size={30} /></span>
        <div>
          <div className="small muted mono">{d.mac}</div>
          <div className="small">{[d.vendor, d.network, d.via ? `Sent through ${d.via}` : '', d.conn === 'wired' ? `Wired ${pn(d.port)}` : d.conn === 'vpn' ? 'VPN' : ''].filter(Boolean).join(' · ') || 'Not seen on the network yet'}</div>
        </div>
        <Pill tone={d.online ? 'good' : ''}>{d.online ? 'Online' : `Seen ${fmt.ago(d.last_seen)}`}</Pill>
      </div>
      {!vpn && (
        <>
          <Field label="Name"><Input value={f.name} onChange={(v) => setF({ ...f, name: v })} placeholder={d.hostname || 'Give it a friendly name'} /></Field>
          <Field label="Icon"><IconPicker d={d} onChanged={onSaved} /></Field>
          <Field label="Profile" hint={<>Decides which blocklists apply. <button type="button" className="link" onClick={onManage}>Manage profiles</button></>}><Select value={String(f.group_id)} onChange={(v) => setF({ ...f, group_id: Number(v) })} options={[{ value: '0', label: 'Default' }, ...groups.map((g) => ({ value: String(g.id), label: g.name }))]} /></Field>
          <Field label="DNS filtering" hint={f.policy === 'unfiltered' ? 'Nothing is blocked for this device. Its profile still controls Safe search and Internet off at set hours.' : 'The device setting beats its profile; the profile beats the network\'s.'}><Select value={f.policy} onChange={(v) => setF({ ...f, policy: v })} options={filteringChoices(det?.filtering, f.group_id)} /></Field>
          <Field label="Pause the internet" hint={whenText(det?.paused_until) || 'Cuts this device off from the internet for a while. It comes back by itself.'}>
            <div className="inline" style={{ gap: 'var(--space-1-5)', flexWrap: 'wrap' }}>
              {det?.paused_until * 1000 > Date.now()
                ? <Button small kind="primary" disabled={busy} onClick={() => run(() => post(`/api/devices/${d.id}/pause`, { minutes: 0 }), 'Resumed.').then(reload)}>Resume now</Button>
                : pauseChoices().map((c) => <Button key={c.m} small disabled={busy} onClick={() => run(() => post(`/api/devices/${d.id}/pause`, { minutes: c.m }), 'Paused.').then(reload)}>{c.t}</Button>)}
            </div>
          </Field>
          <ToggleRow title="Allowed online" desc="Turn off to pause this device without losing its settings." checked={f.internet} onChange={(v) => setF({ ...f, internet: v })} />
          <VirtualOverride d={d} onSaved={onSaved} />
          <Field label="Notes"><Input value={f.notes} onChange={(v) => setF({ ...f, notes: v })} /></Field>
          {d.mac && <Field label="Tags"><TagEditor tags={sets.tagsOf('device', d.mac)} known={sets.allTags} disabled={busy} onChange={(tags) => run(() => put('/api/tags', { kind: 'device', ref: d.mac, tags })).then(() => sets.reload())} /></Field>}

          <Field label="Fixed address" hint="Always hand this device the same address.">
            {det?.reservation ? (
              <div className="inline"><span className="mono">{det.reservation.ip}</span><Button small kind="danger" onClick={() => keep(false)} disabled={busy}>Stop fixing it</Button></div>
            ) : (
              <div className="inline"><Input value={fixIP} onChange={setFixIP} aria-label="Fixed address for this device" placeholder={d.ip || '192.168.1.50'} className="in mono" style={{ maxWidth: '12rem' }} /><Button small onClick={() => keep(true)} disabled={busy || (!fixIP && !d.ip)}>Always use {fixIP || d.ip || 'this address'}</Button></div>
            )}
          </Field>
        </>
      )}
      {!vpn && (
        <details className="more"><summary>Why can't it reach something?</summary><WhyBody device={d.id} /></details>
      )}
      {!vpn && d.ip && <SkippingDns ip={d.ip} />}
      {!vpn && d.ip && <div className="small"><a className="link" href={`#/diagnostics/find?src=${encodeURIComponent(d.ip)}&when=60`}>Trace this device's connections</a></div>}
      <Field label="Firewall rules that mention it">
        {det?.rules?.length ? <ul className="stack" style={{ margin: 0, paddingLeft: '1.2rem' }}>{det.rules.map((r) => <li key={r}>{r}</li>)}</ul> : <span className="muted small">None.</span>}
      </Field>
      {!vpn && (
        <Field label="Last 24 hours" hint={`Used today: ↓ ${bytes(d.today_down)} · ↑ ${bytes(d.today_up)}`}>
          <Chart series={speed} from={det?.traffic?.from || 0} to={det?.traffic?.to || 1} kind="bits" height={64} compact axes label="Device download and upload speed, last 24 hours" />
          <div className="small muted"><span className="dl">▼ Download</span> · <span className="ul">▲ Upload</span></div>
        </Field>
      )}
    </Modal>
  );
}

const shown0 = (rows, page, per) => rows.slice(page * per, page * per + per);

function Filters({ rows, f, setF, tags }) {
  const overs = [...new Set(rows.map((d) => d.override_network).filter(Boolean))].sort();
  const profiles = [...new Set(rows.map((d) => d.group || 'Default'))].sort();
  const count = (fn) => rows.filter(fn).length;
  const networks = [...new Set(rows.map((d) => d.network).filter(Boolean))].sort();
  const groups = [...new Set(rows.flatMap((d) => d.groups || []))].sort();
  const set = (k) => (v) => setF((x) => ({ ...x, [k]: v }));
  return (
    <div className="inline" style={{ marginBottom: 'var(--space-3)' }}>
      <Segmented value={f.state} onChange={set('state')} options={[
        { value: '', label: `All ${rows.length}` }, { value: 'online', label: `Online ${count((d) => d.online)}` }, { value: 'offline', label: `Offline ${count((d) => !d.online)}` }]} />
      <Segmented value={f.conn} onChange={set('conn')} options={[
        { value: '', label: 'Any connection' }, { value: 'wired', label: `Wired ${count((d) => d.conn === 'wired')}` },
        { value: 'vpn', label: `VPN ${count((d) => d.conn === 'vpn')}` }]} />
      {networks.length > 0 && <div style={{ width: '11rem' }}><Select value={f.network} onChange={set('network')} aria-label="Network" options={[{ value: '', label: 'All networks' }, ...networks.map((n) => ({ value: n, label: n }))]} /></div>}
      {(profiles.length > 1 || f.profile) && <div style={{ width: '11rem' }}><Select value={f.profile} onChange={set('profile')} aria-label="Profile" options={[{ value: '', label: 'All profiles' }, ...profiles.map((n) => ({ value: n, label: n }))]} /></div>}
      {groups.length > 0 && <div style={{ width: '11rem' }}><Select value={f.group} onChange={set('group')} aria-label="Group" options={[{ value: '', label: 'All groups' }, ...groups.map((g) => ({ value: g, label: g }))]} /></div>}
      {(tags.length > 0 || f.tag) && <div style={{ width: '11rem' }}><Select value={f.tag} onChange={set('tag')} aria-label="Tag" options={[{ value: '', label: 'Any tag' }, ...tags.map((t) => ({ value: t, label: t }))]} /></div>}
      {overs.length > 0 && <div style={{ width: '12rem' }}><Select value={f.override} onChange={set('override')} aria-label="Override" options={[{ value: '', label: 'Any override' }, { value: '__has', label: `Has an override ${count((d) => d.override_network)}` }, { value: '__none', label: `No override ${count((d) => d.source !== 'vpn' && !d.override_network)}` }, ...overs.map((n) => ({ value: n, label: `Overridden to ${n}` }))]} /></div>}
      {(f.state || f.conn || f.network || f.group || f.profile || f.tag || f.override) && <Button small onClick={() => setF({ state: '', conn: '', network: '', group: '', profile: '', tag: '', override: '' })}>Clear filters</Button>}
    </div>
  );
}

export default function Devices({ me }) {
  const { data, reload } = useData('/api/devices', { topics: ['dhcp.leases'], every: 6000 });
  const { data: groups } = useData('/api/dns/groups');
  const { data: prefs } = useData('/api/prefs/devices');
  const [run] = useAction();
  const { data: fwov } = useData('/api/fw/overview', { topics: ['fw.status'] });
  const { data: fwf, reload: reloadFwf } = useData('/api/fw/appforwards');
  const [opening, setOpening] = useState(null);
  const takeFind = () => { try { const v = sessionStorage.getItem('gh.find.device'); sessionStorage.removeItem('gh.find.device'); return v || ''; } catch { return ''; } };
  const [q, setQ] = useState(takeFind);
  useEffect(() => { const on = () => { const v = takeFind(); if (v) setQ(v); }; window.addEventListener('gh-find-device', on); return () => window.removeEventListener('gh-find-device', on); }, []);
  const [f, setF] = useState(() => ({ state: '', conn: '', network: '', group: '', profile: hashQuery('profile'), tag: hashQuery('tag'), override: '' }));
  const sets = useSets();
  const devTags = [...new Set(Object.entries(sets.tags).filter(([k]) => k.startsWith('device:')).flatMap(([, v]) => v))].sort();
  const [open, setOpen] = useState(null);
  const [adding, setAdding] = useState(false);
  const [cols, setCols] = useState(null);
  const [rowsPer, setRowsPer] = useState(null);
  const [page, setPage] = useState(0);
  const [pick, setPick] = useState(false);
  const [sel, setSel] = useState(() => new Set());
  const [bulk, setBulk] = useState(null);
  const [exporting, setExporting] = useState(false);
  const [importing, setImporting] = useState(false);
  const [undoTick, setUndoTick] = useState(0);
  const { data: appr } = useData('/api/approval');
  const [view, setView] = useState('list');
  const [tab, setTab] = useHashTab('devices', ['devices', 'profiles'], 'devices');

  const chosen = cols || prefs?.cols;
  const hasVia = (data?.devices || []).some((d) => d.via);
  const colIds = chosen || (hasVia ? [...DEFAULT_COLS, 'via'] : DEFAULT_COLS);
  const per = rowsPer || prefs?.rows || 15;
  const savePrefs = (c, r) => put('/api/prefs/devices', { cols: c, rows: r }).catch(() => {});
  // Speeds, once a second while this page is showing: three readings are averaged so a small
  // number does not flicker. The list itself refreshes more slowly.
  const [live, setLive] = useState({});
  const wantsLive = tab === 'devices' && (view === 'map' || colIds.includes('activity'));
  useEffect(() => {
    if (!wantsLive) return undefined;
    const recent = {};
    let stop = false;
    const tick = async () => {
      if (document.hidden) return;
      try {
        const r = await get('/api/devices/rates');
        if (stop) return;
        const next = {};
        for (const [ip, v] of Object.entries(r.rates || {})) {
          const h = [...(recent[ip] || []), v].slice(-3);
          recent[ip] = h;
          next[ip] = [h.reduce((a, x) => a + x[0], 0) / h.length, h.reduce((a, x) => a + x[1], 0) / h.length];
        }
        for (const ip of Object.keys(recent)) if (!r.rates?.[ip]) delete recent[ip];
        setLive(next);
      } catch { /* the slower refresh still runs */ }
    };
    tick();
    const t = setInterval(tick, 1000);
    return () => { stop = true; clearInterval(t); };
  }, [wantsLive]);
  const all = useMemo(() => (data?.devices || []).map((d) => {
    if (!d.online) return d;
    const v = live[d.ip];
    return v ? { ...d, down_bps: v[0], up_bps: v[1] } : { ...d, down_bps: wantsLive && Object.keys(live).length ? 0 : d.down_bps, up_bps: wantsLive && Object.keys(live).length ? 0 : d.up_bps };
  }), [data, live, wantsLive]);

  const rows = useMemo(() => {
    const s = q.trim().toLowerCase();
    return all.filter((d) => {
      if (f.state === 'online' && !d.online) return false;
      if (f.state === 'offline' && d.online) return false;
      if (f.conn && d.conn !== f.conn) return false;
      if (f.network && d.network !== f.network) return false;
      if (f.group && !d.groups?.includes(f.group)) return false;
      if (f.profile && (d.group || 'Default') !== f.profile) return false;
      if (f.override === '__has' && !d.override_network) return false;
      if (f.override === '__none' && (d.override_network || d.source === 'vpn')) return false;
      if (f.override && !f.override.startsWith('__') && d.override_network !== f.override) return false;
      if (f.tag && !sets.tagsOf('device', d.mac || '').includes(f.tag)) return false;
      return !s || [d.name, d.hostname, d.vendor, d.mac, d.ip, d.network, ...sets.tagsOf('device', d.mac || '')].some((x) => (x || '').toLowerCase().includes(s));
    });
  }, [all, q, f, sets.tags]);
  useEffect(() => setPage(0), [q, f, per]);
  const real = rows.filter((d) => d.source !== 'vpn');
  const pageReal = shown0(rows, page, per).filter((d) => d.source !== 'vpn');
  const pages = Math.max(1, Math.ceil(rows.length / per));
  const shown = rows.slice(page * per, page * per + per);
  const pageAll = pageReal.length > 0 && pageReal.every((d) => sel.has(d.id));
  const flip = (id) => setSel((s) => { const n = new Set(s); if (n.has(id)) n.delete(id); else n.add(id); return n; });
  const flipPage = () => setSel((s) => { const n = new Set(s); pageReal.forEach((d) => (pageAll ? n.delete(d.id) : n.add(d.id))); return n; });
  const picked = [...sel].filter((id) => all.some((d) => d.id === id));
  const nets = appr?.networks || [];
  const open1 = open && all.find((d) => d.id === open);

  return (
    <Page title="Devices & access" sub="Every device that has joined your network. Rename it, give it an icon, filter it, or pause its internet."
      actions={tab === 'devices' ? <><Segmented value={view} onChange={setView} options={[{ value: 'list', label: 'List' }, { value: 'map', label: 'Map' }]} /><Button onClick={() => setImporting(true)}>Import devices</Button><Button onClick={() => setExporting(true)}>Export devices</Button><Button icon="plus" onClick={() => setAdding(true)}>Add a device</Button></> : undefined}>
      <Tabs value={tab} onChange={setTab} tabs={[{ value: 'devices', label: 'Devices' }, { value: 'profiles', label: 'Profiles' }]} />
      {tab === 'profiles' && <Profiles part onShowDevices={(name) => { setF((x) => ({ ...x, profile: name })); setTab('devices'); }} />}
      {tab === 'devices' && <Approval />}
      {tab === 'devices' && view === 'map' && <DeviceMap devices={all} onOpen={setOpen} />}
      <div style={tab !== 'devices' || view === 'map' ? { display: 'none' } : undefined}>
        <Card actions={
          <div className="inline">
            <div style={{ width: '15rem' }}><Input value={q} onChange={setQ} placeholder="Search name, maker, address" aria-label="Search devices" /></div>
            <Button small onClick={() => setPick(true)}>Columns</Button>
          </div>}>
          <Filters rows={all} f={f} setF={setF} tags={devTags} />
          <UndoStrip tick={undoTick} onDone={() => { reload(); }} />
          {picked.length > 0 && (
            <div className="inline" style={{ marginBottom: 'var(--space-3)', flexWrap: 'wrap' }}>
              <strong>{picked.length} selected</strong>
              {nets.length > 0 && <Button small kind="primary" onClick={() => setBulk('move')}>Move to a network</Button>}
              <Button small kind="danger" onClick={() => setBulk('clear')}>Remove override</Button>
              <Button small onClick={() => setExporting(true)}>Export selected</Button>
              <Button small onClick={() => setSel(new Set())}>Clear selection</Button>
              {pageAll && real.length > picked.length && <Button small onClick={() => setSel(new Set(real.map((d) => d.id)))}>Select all {real.length} matching</Button>}
              {picked.length === real.length && real.length > pageReal.length && <span className="small muted">All {real.length} matching are selected, on every page.</span>}
            </div>
          )}
          <div className="scroll">
            <table className="table">
              <thead><tr><th style={{ width: '2rem' }}><input type="checkbox" aria-label="Select this page" checked={pageAll} onChange={flipPage} /></th><th>Device</th>{COLUMNS.filter((c) => colIds.includes(c.id)).map((c) => <th key={c.id}>{c.label}</th>)}<th /></tr></thead>
              <tbody>
                {shown.map((d) => (
                  <tr key={d.id} className="clickrow" onClick={() => setOpen(d.id)}>
                    <td onClick={(e) => e.stopPropagation()}>{d.source !== 'vpn' && <input type="checkbox" aria-label={`Select ${d.name || d.mac}`} checked={sel.has(d.id)} onChange={() => flip(d.id)} />}</td>
                    <td>
                      <div className="inline">
                        <span className={`devicon ${d.online ? '' : 'off'}`}><DeviceIcon d={d} /></span>
                        <div><div className="name">{d.name || d.hostname || <span className="muted">unnamed</span>}</div><div className="small muted mono">{d.mac || ''}</div>{d.mac && sets.tagsOf('device', d.mac).length > 0 && <div style={{ marginLeft: 'calc(var(--space-1-5) * -1)', marginTop: 'var(--space-1)' }}><TagChips tags={sets.tagsOf('device', d.mac)} onPick={(t) => setF((x) => ({ ...x, tag: t }))} /></div>}</div>
                      </div>
                    </td>
                    {COLUMNS.filter((c) => colIds.includes(c.id)).map((c) => <td key={c.id}>{c.show(d)}</td>)}
                    <td className="r" onClick={(e) => e.stopPropagation()}>
                      {d.source !== 'vpn' && (
                        <div className="actions endalign">
                          {d.mac && <Button small onClick={() => setOpening(d)}>Open a port</Button>}
                          {d.mac && (d.reserved
                            ? <Button small title="Stop handing this device the same address every time" onClick={() => run(() => put(`/api/devices/${d.id}/reservation`, { keep: false }), 'Address no longer fixed.').then(reload)}>Release address</Button>
                            : d.ip && <Button small title={`Always give this device ${d.ip}`} onClick={() => run(() => put(`/api/devices/${d.id}/reservation`, { keep: true, ip: d.ip }), `This device will always get ${d.ip}.`).then(reload)}>Keep address</Button>)}
                          <Button small onClick={() => run(() => patch(`/api/devices/${d.id}`, { internet: !d.internet }), d.internet ? 'Paused.' : 'Back online.').then(reload)}>{d.internet ? 'Pause' : 'Resume'}</Button>
                          {!d.online && (d.forgetting
                            ? <span className="pill warn" title="It is forgotten when the waiting changes are applied. Discard them on the Review page to keep it.">Forgetting…</span>
                            : <Button small kind="danger" icon="trash" onClick={() => run(() => del(`/api/devices/${d.id}`), 'Saved. It is forgotten when the change is applied.').then(reload)}>Forget</Button>)}
                        </div>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
            {!shown.length && <Empty>{all.length ? 'No device matches.' : 'No devices have joined yet.'}</Empty>}
          </div>
          {rows.length > per && (
            <div className="inline" style={{ justifyContent: 'space-between', marginTop: '.75rem' }}>
              <span className="muted small">{page * per + 1}–{Math.min(rows.length, page * per + per)} of {rows.length}</span>
              <div className="inline"><Button small disabled={page === 0} onClick={() => setPage(page - 1)}>Previous</Button><Button small disabled={page >= pages - 1} onClick={() => setPage(page + 1)}>Next</Button></div>
            </div>
          )}
        </Card>
      </div>
      {open1 && <Details d={open1} groups={groups || []} sets={sets} onClose={() => setOpen(null)} onSaved={reload} onManage={() => { setOpen(null); setTab('profiles'); }} />}
      {opening && <OpenPortModal preset={{ mac: opening.mac, ip: opening.ip, device_name: opening.name || opening.hostname || opening.mac }} apps={fwf?.apps || []} connections={fwf?.connections || []} existing={fwf?.forwards || []} onClose={() => setOpening(null)} onSaved={reloadFwf} reloadApps={reloadFwf} />}
      {bulk && <BulkDialog ids={picked} action={bulk} nets={nets} holding={appr?.holding} onClose={() => setBulk(null)} onDone={() => { reload(); setUndoTick((x) => x + 1); }} />}
      {importing && <ImportDevices onClose={() => setImporting(false)} onDone={reload} />}
      {exporting && <ExportDialog networks={[...new Set(all.map((d) => d.network).filter(Boolean))].sort()} selected={picked} matching={real.map((d) => d.id)} onClose={() => setExporting(false)} />}
      {adding && <NewDevice onClose={() => setAdding(false)} onCreated={reload} seen={all.filter((d) => d.mac && !d.name)} />}
      {pick && (
        <Modal title="Columns and rows" onClose={() => setPick(false)} footer={<Button kind="primary" onClick={() => setPick(false)}>Done</Button>}>
          <div className="stack">
            {COLUMNS.map((c) => (
              <ToggleRow key={c.id} title={c.label} checked={colIds.includes(c.id)}
                onChange={(on) => { const n = on ? [...colIds, c.id] : colIds.filter((x) => x !== c.id); setCols(n); savePrefs(n, per); }} />
            ))}
            <Field label="Rows per page"><Segmented value={String(per)} onChange={(v) => { setRowsPer(Number(v)); savePrefs(colIds, Number(v)); }} options={PAGE_SIZES.map((n) => ({ value: String(n), label: String(n) }))} /></Field>
            <Note>This is remembered for your account.</Note>
          </div>
        </Modal>
      )}
    </Page>
  );
}
