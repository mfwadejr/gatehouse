import React, { useEffect, useMemo, useRef, useState } from 'react';
import { useData, useStream, useThroughput, put, post } from '../api.js';
import { Button, Card, Empty, Icon, Note, Page, Pill, Segmented, setJump, fmt, Bar, useAction, usePortNames, connLabel } from '../ui.jsx';
import { go } from '../App.jsx';
import { COUNTRIES, MAP_H, MAP_W } from '../worldmap.js';
import { centreOf } from '../mapgeo.js';
import { Chart, fmtBits, fmtBytes } from '../charts.jsx';
import { linkMeasure, linkState } from '../linkstate.js';
import { PRESET_KEY } from './Logs.jsx';
import { WhatsNewCard } from '../whatsnew.jsx';
import { FanWord, coolingLine, fmtTemp, toUnit } from '../hardware.jsx';
import { morningSummary } from '../morning.js';
import { SNOOZES, pageLabel, useAttention, useAttentionChoices } from '../attention.jsx';

const regionName = (cc) => { try { return new Intl.DisplayNames(undefined, { type: 'region' }).of(cc); } catch { return cc; } };
const SERIES = ['var(--color-chart-series-1)', 'var(--color-chart-series-2)', 'var(--color-chart-series-3)', 'var(--color-chart-series-4)'];
const EVERY = { '1h': 30000, '24h': 300000, '7d': 600000, '30d': 900000 };
// The short windows come from the live feed, which keeps the last fifteen minutes.
const LIVE = { live: 60, '5m': 300, '15m': 900 };
const RANGES = ['live', '5m', '15m', '1h', '24h', '7d', '30d'];

// A number that counts up once when it first appears, then simply follows the value. It does not
// move for people who ask their browser for less motion.
function CountUp({ value, format = (n) => n.toLocaleString() }) {
  const [shown, setShown] = useState(null);
  const first = React.useRef(true);
  useEffect(() => {
    const v = Number(value) || 0;
    const calm = typeof window.matchMedia === 'function' && window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    if (!first.current || calm || v === 0) { first.current = false; setShown(v); return undefined; }
    first.current = false;
    const t0 = performance.now();
    let raf;
    const step = (t) => {
      const k = Math.min(1, (t - t0) / 800);
      setShown(Math.round(v * (1 - (1 - k) ** 3)));
      if (k < 1) raf = requestAnimationFrame(step);
    };
    raf = requestAnimationFrame(step);
    return () => cancelAnimationFrame(raf);
  }, [value]);
  return <>{format(shown == null ? 0 : shown)}</>;
}

// "updated 3 s ago", ticking each second, so a quiet page still shows it is alive.
function UpdatedAgo({ stamp }) {
  const [, tick] = useState(0);
  useEffect(() => { const t = setInterval(() => tick((n) => n + 1), 1000); return () => clearInterval(t); }, []);
  if (!stamp) return null;
  const age = Math.max(0, Math.round((Date.now() - stamp) / 1000));
  return <span className="small muted">updated {age < 2 ? 'just now' : `${age} s ago`}</span>;
}

// Says nothing while data keeps arriving, and shows a grey "Reconnecting" when it stops.
function LiveDot({ stamp }) {
  const [, tick] = useState(0);
  useEffect(() => { const t = setInterval(() => tick((n) => n + 1), 1000); return () => clearInterval(t); }, []);
  const age = stamp ? Math.round((Date.now() - stamp) / 1000) : null;
  const stale = age == null || age > 15;
  if (!stale) return null; // while data keeps arriving there is nothing to say
  return (
    <span className="livedot small stale" role="status">
      <i />{age == null ? 'Loading…' : 'Reconnecting…'}
    </span>
  );
}

// ---------------------------------------------------------------- internet hero

function lastOf(arr, n = 2) {
  if (!arr?.length) return 0;
  const t = arr.slice(-n);
  return t.reduce((a, b) => a + b, 0) / t.length;
}

function Hero({ wanList, links, thr, onStamp }) {
  const pn = usePortNames();
  const [dir, setDir] = useState('both');
  // Opens on Live and remembers the last choice made in this browser.
  const [range, setRangeNow] = useState(() => {
    try { const v = localStorage.getItem('nw.ov.range'); if (RANGES.includes(v)) return v; } catch (e) { /* no storage */ }
    return 'live';
  });
  const setRange = (v) => { setRangeNow(v); try { localStorage.setItem('nw.ov.range', v); } catch (e) { /* no storage */ } };
  const { data: hist } = useData(`/api/overview/history?range=${LIVE[range] ? '1h' : range}`, { every: EVERY[LIVE[range] ? '1h' : range], enabled: !LIVE[range] });
  const enabled = wanList.filter((w) => w.enabled);
  const states = enabled.map((w) => ({ w, l: links[w.name], s: linkState(links[w.name]) }));
  const working = states.filter((x) => x.s.health === 'working');
  const active = states.find((x) => x.l?.active) || working[0];
  const primary = enabled[0];
  let head = { tone: '', text: 'Checking the internet connection…', sub: '' };
  if (!enabled.length) head = { tone: 'bad', text: 'No internet connection is set up', sub: 'Add one so devices can get online.' };
  else if (working.length) {
    const backup = enabled.length > 1 && active && primary && active.w.name !== primary.name;
    head = backup
      ? { tone: 'warn', text: `Internet is working on the backup`, sub: `Using ${active.w.name}${active.l?.since ? ` since ${new Date(active.l.since).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })}` : ''} · ${primary.name} is not available` }
      : { tone: 'good', text: 'Internet is working', sub: enabled.length > 1 ? `${enabled.length} connections · main and backup` : '1 connection' };
  } else if (states.every((x) => x.s.health === 'unknown' || x.s.health === 'none')) head = { tone: '', text: 'Checking the internet connection…', sub: 'Waiting for the first answer.' };
  else head = { tone: 'bad', text: 'Internet is down', sub: states[0].s.detail };

  const now = Math.floor(Date.now() / 1000);
  const key = dir;
  const DOWN = 'var(--color-chart-traffic-down)', UP = 'var(--color-chart-traffic-up)';
  // Both: one green Download line and one blue Upload line, each the total of every connection.
  const sumPts = (lists) => { const m = new Map(); lists.forEach((l) => l.forEach(([t, v]) => m.set(t, (m.get(t) || 0) + v))); return [...m.entries()].sort((a, b) => a[0] - b[0]); };
  const build = () => {
    if (dir === 'both') {
      const per = (k) => (LIVE[range]
        ? enabled.map((w) => { const iv = thr?.interval || 1; const arr = (thr?.links?.[w.name]?.[k] || []).slice(-LIVE[range] / iv); return arr.map((v, j) => [Math.round(now - (arr.length - 1 - j) * iv), v]); })
        : enabled.map((w) => (hist?.series?.[`wan.${w.name}.${k}`] || [])));
      const from = LIVE[range] ? now - LIVE[range] : (hist || { from: now - 3600 }).from;
      const to = LIVE[range] ? now : (hist || { to: now }).to;
      return { from, to, series: [{ key: 'rx', name: 'Download', color: DOWN, pts: sumPts(per('rx')) }, { key: 'tx', name: 'Upload', color: UP, pts: sumPts(per('tx')) }] };
    }
    if (LIVE[range]) {
      const iv = thr?.interval || 1;
      return { from: now - LIVE[range], to: now, series: enabled.map((w, i) => {
        const arr = (thr?.links?.[w.name]?.[key] || []).slice(-LIVE[range] / iv);
        return { key: w.name, name: w.name, color: SERIES[i % 4], pts: arr.map((v, j) => [now - (arr.length - 1 - j) * iv, v]) };
      }) };
    }
    const h = hist || { from: now - 3600, to: now, series: {} };
    return { from: h.from, to: h.to, series: enabled.map((w, i) => ({ key: w.name, name: w.name, color: enabled.length === 1 ? (dir === 'rx' ? 'var(--color-chart-traffic-down)' : 'var(--color-chart-traffic-up)') : SERIES[i % 4], pts: h.series?.[`wan.${w.name}.${key}`] || [] })) };
  };
  const ch = build();
  // A connection that was up and went down in this range gets a marker.
  const marks = [];
  if (!LIVE[range] && hist) {
    enabled.forEach((w) => {
      const up = hist.series?.[`wan.${w.name}.up`] || [];
      for (let i = up.length - 1; i > 0; i -= 1) if (up[i - 1][1] >= 0.5 && up[i][1] < 0.5) { marks.push({ t: up[i][0], label: `${w.name} went down` }); break; }
    });
  }
  const sum = (k) => enabled.reduce((a, w) => a + lastOf(thr?.links?.[w.name]?.[k]), 0);
  // Average and busiest over the range that is shown, so the big "now" number and the chart agree.
  const seriesOf = (w, k) => (LIVE[range] ? (thr?.links?.[w.name]?.[k] || []).slice(-LIVE[range] / (thr?.interval || 1)) : (hist?.series?.[`wan.${w.name}.${k}`] || []).map((p) => p[1]));
  const avgOf = (k) => enabled.reduce((a, w) => { const v = seriesOf(w, k); return a + (v.length ? v.reduce((x, y) => x + y, 0) / v.length : 0); }, 0);
  const peakOf = (k) => enabled.reduce((a, w) => Math.max(a, ...seriesOf(w, k), 0), 0);
  const RANGE_WORDS = { live: 'the last minute', '5m': 'the last 5 minutes', '15m': 'the last 15 minutes', '1h': 'the last hour', '24h': 'the last 24 hours', '7d': 'the last 7 days', '30d': 'the last 30 days' };
  const tone = head.tone;
  return (
    <Card className="ov-hero">
      <div className="ov-hero-l">
        <div className={`ov-state ${tone}`}><i className="dot" />{head.text}</div>
        <div className="small muted" style={{ marginBottom: 'var(--space-3)' }}>{head.sub}</div>
        <div className="ov-big">{fmtBits(sum('rx')).split(' ')[0]}<span className="unit">{fmtBits(sum('rx')).split(' ')[1]} download · now</span></div>
        <div className="ov-big">{fmtBits(sum('tx')).split(' ')[0]}<span className="unit">{fmtBits(sum('tx')).split(' ')[1]} upload · now</span></div>
        <div className="ov-avg small">
          <span className="muted ov-avg-h">Over {RANGE_WORDS[range]}</span>
          <span className="muted">Average</span>
          <span className="dl">▼ {fmtBits(avgOf('rx'))} down</span>
          <span className="ul">▲ {fmtBits(avgOf('tx'))} up</span>
          <span className="muted">Busiest</span>
          {dir === 'both' ? <><span className="dl">▼ {fmtBits(peakOf('rx'))} down</span><span className="ul">▲ {fmtBits(peakOf('tx'))} up</span></> : <span className={dir === 'rx' ? 'dl' : 'ul'}>{dir === 'rx' ? '▼' : '▲'} {fmtBits(peakOf(dir))} {dir === 'rx' ? 'down' : 'up'}</span>}
        </div>
        <div className="ov-wans">
          {states.map((x, i) => {
            const m = linkMeasure(x.l);
            const rx = lastOf(thr?.links?.[x.w.name]?.rx), tx = lastOf(thr?.links?.[x.w.name]?.tx);
            return (
              <div className={`ov-wan ${x.l?.active ? '' : 'dim'}`} key={x.w.name}>
                <i className="k" style={{ background: SERIES[i % 4] }} />
                <div>
                  <b>{x.w.name}</b>{' '}
                  <Pill tone={x.s.tone}>{x.s.health === 'working' ? (x.l?.active ? 'Working · in use' : 'Standing by') : x.s.text}</Pill>
                  <div className="small muted">{[pn(x.w.iface).startsWith(`${x.w.name} (`) ? x.w.iface : pn(x.w.iface), x.w.addr && x.w.addr !== 'dhcp' ? x.w.addr.split('/')[0] : '', m].filter(Boolean).join(' · ')}</div>
                </div>
                <div className="num small">{x.l?.active || thr?.links?.[x.w.name] ? <>{fmtBits(rx)} ↓<br />{fmtBits(tx)} ↑</> : '–'}</div>
              </div>
            );
          })}
        </div>
      </div>
      <div style={{ minWidth: 0 }}>
        <div className="spread" style={{ flexWrap: 'wrap' }}>
          <div className="inline">
            <Segmented value={dir} onChange={setDir} options={[{ value: 'rx', label: 'Download' }, { value: 'tx', label: 'Upload' }, { value: 'both', label: 'Both' }]} />
            {range === 'live' && <span className="livedot small pulse" role="status"><i />Live</span>}
            <span className="small sec inline">{dir === 'both' ? <><span className="dl">▼ Download</span> <span className="ul">▲ Upload</span></> : enabled.map((w, i) => <span key={w.name}><i className="sw" style={{ background: SERIES[i % 4], display: 'inline-block', width: '.65rem', height: '.65rem', borderRadius: 'var(--radius-xs)', marginRight: 'var(--space-1)' }} />{w.name}</span>)}</span>
          </div>
          <Segmented value={range} onChange={setRange} options={[{ value: 'live', label: 'Live' }, { value: '5m', label: '5 min' }, { value: '15m', label: '15 min' }, { value: '1h', label: '1 hour' }, { value: '24h', label: '24 hours' }, { value: '7d', label: '7 days' }, { value: '30d', label: '30 days' }]} />
        </div>
        <Chart series={ch.series} from={ch.from} to={ch.to} kind="bits" height={220} marks={marks} label={dir === 'both' ? 'Download and upload speed of all internet connections' : `${dir === 'rx' ? 'Download' : 'Upload'} speed of each internet connection`} />
      </div>
    </Card>
  );
}

// ---------------------------------------------------------------- tiles

function Tile({ title, pill, tone, big, unit, sub, children, chart, to, caption }) {
  return (
    <Card className="tile ov-tile">
      <div className="spread"><span className="lbl">{title}</span>{pill && <Pill tone={tone}>{pill}</Pill>}</div>
      <div><span className="val">{big}</span>{unit && <span className="unit">{unit}</span>}</div>
      {sub && <div className="small muted ov-sub">{sub}</div>}
      {children}
      <div className="ov-bottom">
        {chart}
        {caption && <div className="small muted">{caption}</div>}
        {to && <button type="button" className="link small leftalign" onClick={() => go(to)}>Open →</button>}
      </div>
    </Card>
  );
}

const miniSeries = (h, key, scale = 1) => [{ key, name: '', color: /\.down$/.test(key) ? 'var(--color-chart-traffic-down)' : /\.up$/.test(key) ? 'var(--color-chart-traffic-up)' : 'var(--color-chart-series-1)', pts: (h?.series?.[key] || []).map((p) => [p[0], p[1] * scale]) }];

function DevicesTile({ d, h }) {
  const online = d?.online ?? 0;
  const sub = d ? (
    <>
      {d.wired} wired{d.vpn ? ` · ${d.vpn} VPN` : ''}
      {d.new > 0 && <> · <button type="button" className="sublink warn" onClick={() => go('devices')}>{d.new} new today</button></>}
      {d.unnamed > 0 && <> · <button type="button" className="sublink" onClick={() => go('devices')}>{d.unnamed} unnamed</button></>}
    </>
  ) : '';
  return (
    <Tile title="Devices" pill={`${online} online`} tone="good" big={<CountUp value={online} />} to="devices" sub={sub}
      chart={<Chart series={miniSeries(h, 'devices.online')} from={h?.from || 0} to={h?.to || 1} unit="devices" height={56} compact axes label="Devices online, last hour" />}
      caption="Devices online · last hour" />
  );
}

function DnsTile({ dns, h }) {
  const st = dns?.stats;
  const ups = dns?.upstreams || [];
  const ok = ups.filter((u) => u.state === 'healthy').length;
  const down = ups.filter((u) => u.state === 'down').length;
  // Slow is not dead: only when every server is down does the tile say nothing is answering.
  const pill = !ups.length ? '' : ok === ups.length ? 'Working' : down === ups.length ? 'No server answering' : down ? `${down} down` : `${ups.length - ok} slow`;
  const tone = !ups.length ? '' : ok === ups.length ? 'good' : down === ups.length ? 'bad' : 'warn';
  return (
    <Tile title="DNS" pill={pill} tone={tone} big={<CountUp value={st?.hour_total ?? 0} />} unit="lookups in the last hour" to="dns"
      sub={`${fmt.d1(st?.qps)}/s now · ${ups.length} server${ups.length === 1 ? '' : 's'} · ${fmt.d1(st?.blocked_pct)} % blocked · ${fmt.d1(st?.cached_pct)} % cached`}
      chart={<Chart series={miniSeries(h, 'dns.qps')} from={h?.from || 0} to={h?.to || 1} unit="queries/s" height={56} compact axes label="DNS queries per second, last hour" />}
      caption="Lookups per second · last hour" />
  );
}

function DhcpTile({ util, h }) {
  const list = util || [];
  const used = list.reduce((a, s) => a + s.active, 0), size = list.reduce((a, s) => a + s.size, 0);
  const full = list.filter((s) => s.size && s.active / s.size > 0.8);
  return (
    <Tile title="DHCP" pill={!list.length ? 'No scope' : full.length ? `${full[0].name} nearly full` : 'Serving'} tone={!list.length ? 'warn' : full.length ? 'warn' : 'good'}
      big={<CountUp value={used} />} unit={size ? `of ${size} addresses` : 'leases'} to="dhcp"
      chart={<Chart series={miniSeries(h, 'dhcp.used')} from={h?.from || 0} to={h?.to || 1} unit="addresses" height={56} compact axes label="Addresses in use, last hour" />}
      caption="Addresses in use · last hour" />
  );
}

function SecurityTile({ sec, fw, h }) {
  const bad = fw?.status?.pending || fw?.status?.dirty;
  const alerts = sec?.threat_alerts_24h ?? 0;
  const threat = !sec ? '' : !sec.threat_on ? 'Threat watching is off' : alerts ? `Threat watching on · ${alerts} alert${alerts === 1 ? '' : 's'} today` : 'Threat watching on · no alerts today';
  return (
    <Tile title="Protection" pill={!fw ? '' : !fw.zones?.length ? 'Not set up' : bad ? 'Changes waiting' : alerts ? `${alerts} alert${alerts === 1 ? '' : 's'}` : 'Protected'} tone={!fw ? '' : !fw.zones?.length ? 'warn' : bad || alerts ? 'warn' : 'good'}
      big={<CountUp value={sec?.blocked_24h ?? 0} format={fmt.n} />} unit="blocked in 24 h" to="protection"
      sub={`${sec?.open_ports ? `${sec.open_ports} port${sec.open_ports === 1 ? '' : 's'} open to the internet` : 'No ports open to the internet'}`}
      chart={<Chart series={miniSeries(h, 'fw.blocked', 60)} from={h?.from || 0} to={h?.to || 1} unit="blocked/min" height={56} compact axes label="Blocked connections per minute, last hour" />}
      caption={threat || 'Blocked connections per minute · last hour'} />
  );
}

// ---------------------------------------------------------------- world map

// Colour for a country: grey for none, then blue, then green for the busiest going out; amber then
// orange for what comes in. The square root keeps one huge country from hiding all the others.
function mapFill(dir, t, share = 0, floor = 35) {
  const base = mapBase(dir, t);
  // Red for what was blocked: the larger the blocked share of a country, the redder it is. On one direction
  // a little blocked traffic still shows (floor); in Both the share is used as it is, so a few blocked
  // attempts do not tint a country whose outgoing traffic is almost all let through.
  return share > 0 ? `color-mix(in srgb, var(--color-status-blocked) ${Math.round(Math.max(floor, share * 100))}%, ${base})` : base;
}
function mapBase(dir, t) {
  const pct = (x) => Math.round(Math.max(0, Math.min(1, x)) * 100);
  if (dir === 'out') {
    return t < 0.5
      ? `color-mix(in srgb, var(--color-chart-series-1) ${Math.max(22, pct(t * 2))}%, var(--color-border-strong))`
      : `color-mix(in srgb, var(--color-chart-series-3) ${pct((t - 0.5) * 2)}%, var(--color-chart-series-1))`;
  }
  return t < 0.5
    ? `color-mix(in srgb, var(--color-status-warning) ${Math.max(22, pct(t * 2))}%, var(--color-border-strong))`
    : `color-mix(in srgb, var(--color-status-bad) ${pct((t - 0.5) * 2)}%, var(--color-status-warning))`;
}
const mapLegend = (dir) => (dir === 'out'
  ? 'linear-gradient(90deg, var(--color-border-strong), var(--color-chart-series-1), var(--color-chart-series-3))'
  : 'linear-gradient(90deg, var(--color-border-strong), var(--color-status-warning), var(--color-status-bad))');

const RANGE_HOURS = { '5m': '1', '15m': '1', '1h': '1', '24h': '24', '7d': '168', '30d': '720' };

function WorldCard() {
  const [dir, setDir] = useState('both'); // out, in, or both
  const [range, setRange] = useState('15m');
  const every = range === '5m' || range === '15m' ? 10000 : 60000;
  const { data: dOut } = useData(`/api/overview/map?dir=out&range=${range}`, { every, enabled: dir !== 'in' });
  const { data: dIn } = useData(`/api/overview/map?dir=in&range=${range}`, { every, enabled: dir !== 'out' });
  const both = dir === 'both';
  const { data: geo, reload: reloadGeo } = useData('/api/fw/geo', { every: 5000 });
  const [dl, dlBusy] = useAction();
  const [hover, setHover] = useState(null);
  const [mouse, setMouse] = useState(null); // where the pointer is inside the map, so the details sit next to it
  const { data: homePt } = useData('/api/overview/home');
  const byOut = useMemo(() => Object.fromEntries((dOut?.countries || []).map((c) => [c.country, c])), [dOut]);
  const byIn = useMemo(() => Object.fromEntries((dIn?.countries || []).map((c) => [c.country, c])), [dIn]);
  // What the map and the list show for one country. Both adds the two directions together.
  const stat = (cc) => {
    const o = dir !== 'in' ? byOut[cc] : null, i = dir !== 'out' ? byIn[cc] : null;
    if (!o && !i) return null;
    return { country: cc, n: (o?.n || 0) + (i?.n || 0), nOut: o?.n || 0, nIn: i?.n || 0, blocked: (o?.blocked || 0) + (i?.blocked || 0), allowed: (o?.allowed || 0) + (i?.allowed || 0), up: o?.up || 0, down: o?.down || 0 };
  };
  const list = useMemo(() => {
    const ccs = new Set([...(dir !== 'in' ? Object.keys(byOut) : []), ...(dir !== 'out' ? Object.keys(byIn) : [])]);
    return [...ccs].map(stat).filter(Boolean).sort((x, y) => y.n - x.n);
  }, [byOut, byIn, dir]); // eslint-disable-line react-hooks/exhaustive-deps
  const top = list[0]?.n || 0;
  const loaded = dir === 'out' ? !!dOut : dir === 'in' ? !!dIn : !!(dOut && dIn);
  const word = dir === 'out' ? 'connections' : dir === 'in' ? 'attempts' : 'connections and attempts';
  const open = (cc) => {
    try { sessionStorage.setItem(PRESET_KEY, JSON.stringify({ flt: both ? { country: cc } : { country: cc, direction: dir === 'out' ? 'outbound' : 'inbound' }, hours: RANGE_HOURS[range] })); } catch { /* ignore */ }
    go('logs');
  };
  const rows = list.slice(0, 8);
  const tip = hover && stat(hover);
  // Where "you" are: the place set in Settings, else the middle of the country the browser is set to.
  const home = useMemo(() => {
    if (homePt?.set) return [homePt.x, homePt.y];
    const region = (navigator.language || '').split('-')[1]?.toUpperCase();
    return (region && centreOf(region)) || null;
  }, [homePt]);
  const arcsFor = (d, rowsOf) => {
    if (!home) return [];
    return (rowsOf?.countries || []).slice(0, 6).map((c) => ({ c, d, to: centreOf(c.country) })).filter((x) => x.to && Math.hypot(x.to[0] - home[0], x.to[1] - home[1]) > 14).slice(0, 5);
  };
  const arcs = useMemo(() => [...(dir !== 'in' ? arcsFor('out', dOut) : []), ...(dir !== 'out' ? arcsFor('in', dIn) : [])], [dOut, dIn, dir, home]); // eslint-disable-line react-hooks/exhaustive-deps
  const topOf = (d) => (d === 'out' ? dOut : dIn)?.top || 0;
  const fillFor = (st) => {
    const t = Math.sqrt(st.n / Math.max(1, top));
    // Both: one scale for the two added together; the colour follows whichever direction is busier there.
    const d = both ? (st.nOut >= st.nIn ? 'out' : 'in') : dir;
    return { t, d, fill: mapFill(d, t, st.blocked / Math.max(1, st.n), both ? 0 : 35) };
  };
  const dirWord = { out: 'Outgoing connections', in: 'Incoming attempts', both: 'Outgoing connections and incoming attempts' }[dir];
  return (
    <div className="ov-gm">
      <Card title="Where connections go"
        desc={dir === 'out' ? 'Where your devices are connecting' : dir === 'in' ? 'Where connection attempts from the internet come from' : 'Where your devices connect and attempts come from'}
        actions={<div className="inline"><Segmented value={dir} onChange={setDir} options={[{ value: 'out', label: 'Outgoing' }, { value: 'in', label: 'Incoming' }, { value: 'both', label: 'Both' }]} /><Segmented value={range} onChange={setRange} options={[{ value: '5m', label: '5 min' }, { value: '15m', label: '15 min' }, { value: '1h', label: '1 h' }, { value: '24h', label: '24 h' }, { value: '7d', label: '7 d' }, { value: '30d', label: '30 d' }]} /></div>}>
        {geo && !geo.ready && (
          <Note tone={geo.error ? 'warn' : ''} title="Country data not downloaded yet">
            {geo.busy ? 'Downloading the country address lists now. The map fills in once they arrive.' : geo.error ? 'Country data could not be downloaded. NopeWarden will try again; you can try now.' : 'NopeWarden needs the country address lists to place connections on the map.'}
            {' '}<Button small disabled={geo.busy || dlBusy} onClick={() => dl(async () => { await post('/api/fw/geo/refresh', {}); reloadGeo(); })}>{geo.busy ? 'Downloading…' : 'Download now'}</Button>
            {geo.error && <details className="small muted"><summary>Show details</summary>{geo.error}</details>}
          </Note>
        )}
        <div className="ov-map" onMouseLeave={() => { setHover(null); setMouse(null); }} onMouseMove={(e) => { const r = e.currentTarget.getBoundingClientRect(); setMouse({ x: e.clientX - r.left, y: e.clientY - r.top, w: r.width, h: r.height }); }}>
          <svg viewBox={`0 0 ${MAP_W} ${MAP_H}`} role="img" aria-label={`${dirWord} by country`}>
            {Object.entries(COUNTRIES).filter(([cc]) => cc !== 'AQ').map(([cc, c]) => {
              const st = stat(cc);
              const f = st && st.n ? fillFor(st) : null;
              return <path key={cc} d={c.d} className={`${f ? 'hit' : ''} ${f && f.t > 0.45 ? `hot ${f.d}` : ''}`} style={f ? { fill: f.fill } : undefined} onMouseEnter={() => setHover(cc)} onClick={f ? () => open(cc) : undefined} />;
            })}
            {home && arcs.map(({ c, d: ad, to }, i) => {
              const mx = (home[0] + to[0]) / 2, my = Math.min(home[1], to[1]) - Math.abs(to[0] - home[0]) * 0.22 - 18;
              const d = ad === 'out' ? `M${home[0]},${home[1]} Q${mx},${my} ${to[0]},${to[1]}` : `M${to[0]},${to[1]} Q${mx},${my} ${home[0]},${home[1]}`;
              const w = 0.8 + 2.2 * Math.sqrt(c.n / Math.max(1, topOf(ad)));
              return (
                <g key={`${ad}-${c.country}`} className={`ov-arc ${ad}`} pointerEvents="none">
                  <path d={d} strokeWidth={w} />
                  <circle className="ov-travel" r={w + 1.1}><animateMotion dur={`${3 + i * 0.6}s`} repeatCount="indefinite" path={d} /></circle>
                </g>
              );
            })}
            {home && (
              <g className={`ov-home ${both ? 'out' : dir}`} pointerEvents="none">
                <circle className="ov-ping" cx={home[0]} cy={home[1]} r="4" />
                <circle className="ov-pin" cx={home[0]} cy={home[1]} r="4.5" />
              </g>
            )}
          </svg>
          {tip && (
            <div className="ov-maptip small" style={mouse ? { left: mouse.x, top: mouse.y, transform: `translate(${mouse.x > mouse.w * 0.6 ? 'calc(-100% - 14px)' : '14px'}, ${mouse.y > mouse.h * 0.6 ? 'calc(-100% - 14px)' : '14px'})`, maxWidth: '16rem' } : undefined}>
              <b>{regionName(hover)}</b><br />
              {both ? <>{fmt.n(tip.nOut)} outgoing connections<br />{fmt.n(tip.nIn)} incoming attempts</> : <>{fmt.n(tip.n)} {word}</>}
              {tip.up + tip.down > 0 ? <><br />{fmtBytes(tip.up)} sent · {fmtBytes(tip.down)} received</> : null}
              <><br />{fmt.n(tip.blocked || 0)} blocked · {fmt.n(tip.allowed || 0)} allowed</>
              <br /><span className="muted">Click to see them</span>
            </div>
          )}
        </div>
        {!homePt?.set && <p className="small muted" style={{ margin: 0 }}>Lines start from {home ? 'the middle of your country' : 'you'}. {home ? 'To place yourself exactly, ' : 'To show where you are, '}<button type="button" className="link" onClick={() => go('settings')}>set your location in Settings</button>.</p>}
        <div className="ov-scale small muted">
          {both
            ? <><span>None</span><i style={{ background: mapLegend('out') }} /><span>Outgoing</span><i style={{ background: mapLegend('in') }} /><span>Incoming · deeper is busier, up to {fmt.n(top)}</span></>
            : <><span>None</span><i style={{ background: mapLegend(dir) }} /><span>{fmt.n(top)} {word}</span></>}
          <span><i className="sw" style={{ background: 'var(--color-status-blocked)', display: 'inline-block', width: '.65rem', height: '.65rem', borderRadius: 'var(--radius-full)' }} /> Red: blocked</span>
          <span className="grow" />
          <span>The country is approximate for CDN, cloud and VPN traffic.</span>
        </div>
      </Card>
      <Card title={dir === 'out' ? 'Top countries (outgoing)' : dir === 'in' ? 'Top countries (incoming)' : 'Top countries (outgoing and incoming)'} desc={dir === 'out' ? 'By connections, with the data sent and received · your devices talking out' : dir === 'in' ? 'Attempts from the internet' : 'Each country once, outgoing and incoming added together'}>
        {!rows.length ? <Empty>{loaded ? 'Nothing recorded in this time.' : 'Loading…'}</Empty> : (
          <div className="stack gap2">
            {rows.map((c) => (
              <button type="button" className="ov-cr" key={c.country} onClick={() => open(c.country)}>
                <span className="muted small">{c.country}</span>
                <span><span className="name">{regionName(c.country)}</span><Bar pct={(100 * c.n) / (rows[0].n || 1)} thin /></span>
                {both
                  ? <span className="num">{fmt.n(c.nOut)} out<span className="small muted"> · {fmt.n(c.nIn)} in</span></span>
                  : <span className="num">{fmt.n(c.n)}{c.up + c.down > 0 && <span className="small muted"> · {fmtBytes(c.up + c.down)}</span>}</span>}
              </button>
            ))}
          </div>
        )}
      </Card>
    </div>
  );
}

// ---------------------------------------------------------------- lower cards

function NetworksCard({ fw, wanList, links, devs, h24 }) {
  const pn = usePortNames();
  const { data: speed } = useData('/api/net/zone-speed', { every: 1000 });
  const order = (fw?.matrix_zones || []).map((z) => z.name);
  const stored = (fw?.zones || []).filter((z) => z.kind !== 'wan');
  const zones = [...stored].sort((a, b) => (order.indexOf(a.name) < 0 ? 999 : order.indexOf(a.name)) - (order.indexOf(b.name) < 0 ? 999 : order.indexOf(b.name)));
  const enabled = wanList.filter((w) => w.enabled);
  const states = enabled.map((w) => linkState(links[w.name]));
  const ok = states.filter((s) => s.health === 'working').length;
  return (
    <Card title="Your networks" desc="Same order as Who can reach whom. Speeds update every second. How to read the chart: each line is that network’s download speed over the last hour, oldest on the left and now on the right, scaled to its own busiest moment, which is printed underneath.">
      <div className="scroll"><table className="table">
          <thead><tr><th>Network</th><th>Ports</th><th className="num">Devices</th><th className="num dl">▼ Download now</th><th className="num ul">▲ Upload now</th><th>Last hour</th></tr></thead>
          <tbody>
            {zones.map((z) => {
              const sp = speed?.zones?.[z.name];
              return (
                <tr key={z.id}>
                  <td><b>{z.name}</b></td>
                  <td className="small muted">{z.ifaces?.length ? z.ifaces.map(pn).join(', ') : 'no ports yet'}</td>
                  <td className="num">{devs?.by_network?.[z.name] ?? 0}</td>
                  <td className="num">{sp ? fmtBits(sp.down) : '–'}</td>
                  <td className="num">{sp ? fmtBits(sp.up) : '–'}</td>
                  <td style={{ minWidth: '9rem' }}>
                    <Chart series={miniSeries(h24, `net.${z.name}.down`)} from={h24?.from || 0} to={h24?.to || 1} kind="bits" height={30} compact label={`Download speed of ${z.name}, last hour`} />
                    <div className="small muted">{(() => { const pk = Math.max(0, ...(h24?.series?.[`net.${z.name}.down`] || []).map((p) => p[1])); return pk > 0 ? `Peak ${fmtBits(pk)}` : 'No traffic yet'; })()}</div>
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table></div>
      <div className="ov-net mt3">
          <div className="spread"><b>Internet</b>{enabled.length ? <Pill tone={ok ? 'good' : states.every((s) => s.health === 'unknown' || s.health === 'none') ? '' : 'bad'}>{ok ? (enabled.length > 1 ? `${ok} of ${enabled.length} working` : 'Connected') : states.every((s) => s.health === 'unknown' || s.health === 'none') ? 'Checking…' : 'Down'}</Pill> : <Pill>Not set up</Pill>}</div>
          <div className="small muted">{enabled.map((w) => (w.name ? connLabel(pn, w) : pn(w.iface))).join(', ') || 'no port yet'} · managed automatically</div>
        </div>
      <button type="button" className="link small leftalign" onClick={() => go('networks')}>Open networks →</button>
    </Card>
  );
}

// "Your VPNs": the busiest few, never more than five rows however many tunnels there are. The rest are
// one click away on the VPN page, where each has its own speed, graph and totals.
const VPN_ROWS = 5;
function VpnsCard({ h24 }) {
  const { data } = useData('/api/vpn', { topics: ['vpn.status'], every: 15000 });
  const { data: sp } = useData('/api/vpn/speed', { every: 2000 });
  const all = (data?.vpns || []).filter((v) => !v.site);
  if (!all.length) return null;
  const rate = (v) => sp?.vpns?.[String(v.id)] || { down: 0, up: 0 };
  const rows = [...all].sort((a, b) => (b.enabled - a.enabled) || ((rate(b).down + rate(b).up) - (rate(a).down + rate(a).up)));
  const shown = rows.slice(0, VPN_ROWS);
  const quiet = (v) => v.enabled && v.state === 'up' && rate(v).down + rate(v).up < 1000;
  return (
    <Card title="Your VPNs" desc={`${all.filter((v) => v.enabled && v.state === 'up').length} of ${all.length} connected. Speeds update every couple of seconds; the line is the last hour.`}>
      <div className="scroll"><table className="table">
        <thead><tr><th>VPN</th><th className="num dl">▼ Download now</th><th className="num ul">▲ Upload now</th><th>Last hour</th></tr></thead>
        <tbody>
          {shown.map((v) => {
            const r = rate(v);
            const st = !v.enabled ? <Pill>Off</Pill> : v.state !== 'up' ? <Pill tone="bad">{v.state === 'connecting' ? 'Connecting' : 'Down'}</Pill> : quiet(v) ? <Pill>Idle</Pill> : <Pill tone="good">Active</Pill>;
            return (
              <tr key={v.id}>
                <td><b>{v.label}</b> {st}<div className="small muted">{v.role === 'server' ? 'Connect from outside' : 'Through a VPN provider'}</div></td>
                <td className="num">{v.enabled && v.state === 'up' ? fmtBits(r.down) : '–'}</td>
                <td className="num">{v.enabled && v.state === 'up' ? fmtBits(r.up) : '–'}</td>
                <td style={{ minWidth: '9rem' }}><Chart series={miniSeries(h24, `vpn.${v.id}.down`)} from={h24?.from || 0} to={h24?.to || 1} kind="bits" height={30} compact label={`Download speed of ${v.label}, last hour`} /></td>
              </tr>
            );
          })}
        </tbody>
      </table></div>
      <button type="button" className="link small leftalign" onClick={() => go('vpn')}>{rows.length > shown.length ? `Show all ${rows.length} VPNs →` : 'Open VPN →'}</button>
    </Card>
  );
}

function BusiestCard({ rows }) {
  const max = rows?.[0]?.total || 1;
  return (
    <Card title="Busiest devices" desc="Data used, last 24 hours">
      {!rows?.length ? <Empty>No data used yet today.</Empty> : (
        <div className="stack gap2">
          {rows.map((r) => (
            <div className="ov-bd" key={r.mac}>
              <span><span className="name">{r.name || r.mac}</span><Bar pct={(100 * r.total) / max} thin /></span>
              <span className="num small" title={`${fmtBytes(r.down)} down · ${fmtBytes(r.up)} up`}>{fmtBytes(r.total)}</span>
            </div>
          ))}
        </div>
      )}
    </Card>
  );
}

// The Logs range that reaches back far enough to include an event of this age.
const logHoursFor = (ts) => { const age = (Date.now() / 1000 - ts) / 3600; return age < 0.9 ? '1' : age < 23 ? '24' : age < 167 ? '168' : '720'; };
const openInLogs = (spec) => { try { sessionStorage.setItem('gh.logs.preset', JSON.stringify(spec)); } catch (e) { /* no storage */ } go('logs'); };

function HappenedCard({ items }) {
  return (
    <Card title="What happened" desc="Newest first. Repeats are folded together.">
      {!items?.length ? <Empty>Nothing has happened yet.</Empty> : (
        <div className="ov-evs">
          {items.map((e, i) => (
            <div className={`ov-ev ${e.severity === 'warning' ? 'warn' : ''}`} key={i}>
              <time className="muted small">{new Date(e.ts * 1000).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })}</time>
              <span><button type="button" className="link leftalign" onClick={() => openInLogs({ kind: 'event', q: e.title, hours: logHoursFor(e.ts) })}>{e.title}</button>{e.detail && <span className="muted small"> · {e.detail}</span>}{e.to && <> <button type="button" className="link small leftalign" onClick={() => go(e.to)}>Open →</button></>}</span>
              {e.count > 1 ? <Pill>×{e.count}</Pill> : e.tag ? <Pill>{e.tag}</Pill> : <span />}
            </div>
          ))}
        </div>
      )}
      <button type="button" className="link small leftalign" onClick={() => openInLogs({ kind: 'event', hours: '24' })}>Open logs →</button>
    </Card>
  );
}

const upText = (s) => { const d = Math.floor(s / 86400), h = Math.floor((s % 86400) / 3600), m = Math.floor((s % 3600) / 60); return d ? `${d} d ${h} h` : h ? `${h} h ${m} min` : `${m} min`; };

// A fan, drawn as a fan: it turns faster when the board asks for more, slowly when it is degraded, and
// stands still when it has failed or the board has it off.
function FanIcon({ pct, state, tone }) {
  const dur = state === 'failed' || pct === 0 ? 0 : state === 'degraded' ? 3.2 : pct > 0 ? Math.max(0.5, 2.4 - (pct / 100) * 1.9) : 1.6;
  return (
    <svg className={`fanicon ${tone}`} viewBox="0 0 48 48" aria-hidden="true">
      <circle cx="24" cy="24" r="22" fill="none" stroke="currentColor" strokeOpacity=".35" strokeWidth="2" />
      <g className={dur ? 'spin' : ''} style={dur ? { animationDuration: `${dur}s` } : undefined} fill="currentColor">
        <path d="M24 24 C22 12 26 5 33 6 C38 8 36 17 24 24Z" /><path d="M24 24 C36 22 43 26 42 33 C40 38 31 36 24 24Z" />
        <path d="M24 24 C26 36 22 43 15 42 C10 40 12 31 24 24Z" /><path d="M24 24 C12 26 5 22 6 15 C8 10 17 12 24 24Z" />
      </g>
      <circle cx="24" cy="24" r="4" fill="var(--color-bg-surface)" />
    </svg>
  );
}

// "What's using it?" under the Disk gauge: free space first, then the biggest places, in a small popout
// that opens on a click and closes on Escape or a click outside.
function DiskPopout({ free, total }) {
  const [open, setOpen] = useState(false);
  const box = useRef(null);
  useEffect(() => {
    if (!open) return undefined;
    const key = (e) => { if (e.key === 'Escape') setOpen(false); };
    const away = (e) => { if (box.current && !box.current.contains(e.target)) setOpen(false); };
    document.addEventListener('keydown', key);
    document.addEventListener('mousedown', away);
    return () => { document.removeEventListener('keydown', key); document.removeEventListener('mousedown', away); };
  }, [open]);
  return (
    <div className="popwrap" ref={box}>
      <button type="button" className="linkbtn small" aria-expanded={open} onClick={() => setOpen(!open)}>What's using it?</button>
      {open && (
        <div className="popout" role="dialog" aria-label="What is using the disk">
          {total > 0 && <div className="prow"><span>Free</span><b>{fmtBytes(free)} of {fmtBytes(total)}</b></div>}
          <DiskParts />
          <button type="button" className="linkbtn small" onClick={() => { setOpen(false); setJump('disk-use'); go('diagnostics/services'); }}>See the full breakdown</button>
        </div>
      )}
    </div>
  );
}
function DiskParts() {
  const { data } = useData('/api/system/disk');
  if (!data) return <span className="small muted">Working it out…</span>;
  if (!data.parts?.length) return <span className="small muted">Could not work that out.</span>;
  return <>{data.parts.slice(0, 3).map((p) => <div className="prow" key={p.name}><span>{p.name}</span><span className="muted">{fmtBytes(p.bytes)}</span></div>)}</>;
}

function MachineCard({ sys, upd }) {
  const { data: hw } = useData('/api/hardware', { every: 5000 });
  const gb = (n) => (n >= 1e11 ? Math.round(n / 1e9) : Math.round(n / 1e8) / 10);
  // Each value has a long form and shorter ones; the narrowest that still fits is shown (by the
  // container's width, in CSS), so a value never wraps and every bar sits on the same line.
  const g = (label, v, forms, title, extra) => (
    <div key={label} title={title} className={`gauge ${forms[0].length > 19 ? 'lg' : ''}`}>
      <div className="gaugehead small"><span>{label}</span><b><span className="f1">{forms[0]}</span><span className="f2">{forms[1]}</span><span className="f3">{forms[2]}</span></b></div>
      <div className={`bar ${v > 85 ? 'warnbar' : ''}`}><i style={{ width: `${Math.min(100, v || 0)}%` }} /></div>
      {extra}
    </div>
  );
  const pct = (v) => `${Math.round(v || 0)} %`;
  const forms = (v, used, total, unit) => (total ? [`${pct(v)} · ${gb(used || 0)} of ${gb(total)} ${unit}`, `${pct(v)} · ${gb(used || 0)}/${gb(total)} ${unit}`, pct(v)] : [pct(v), pct(v), pct(v)]);
  const cpuForms = sys?.cores ? [`${pct(sys.cpu)} · ${sys.cores} core${sys.cores === 1 ? '' : 's'}`, pct(sys.cpu), pct(sys.cpu)] : [pct(sys?.cpu), pct(sys?.cpu), pct(sys?.cpu)];
  const loadTip = sys?.cores ? `${sys.cores} core${sys.cores === 1 ? '' : 's'}. Load average: ${sys.load1?.toFixed(2)} (1 min) · ${sys.load5?.toFixed(2)} (5 min) · ${sys.load15?.toFixed(2)} (15 min). Around ${sys.cores} or less is comfortable.` : undefined;
  const cpu = (hw?.temps || []).find((t) => t.kind === 'cpu');
  const temp = cpu ? cpu.c : sys?.temp;
  const high = cpu ? cpu.high : 80;
  const unit = hw?.unit || 'C';
  const tstate = !(temp > 0) ? '' : temp >= high ? 'hot' : temp >= high - 10 ? 'warm' : 'ok';
  const fans = hw?.has_fans ? hw.fans || [] : null;
  const tempBlock = temp > 0 && (
    <div key="Temperature" className="gauge" title={`Warm from ${fmtTemp(high - 10, unit)}, hot from ${fmtTemp(high, unit)}`}>
      <div className="gaugehead small"><span>Temperature</span><b>{fmtTemp(temp, unit)}</b></div>
      <div className="tempwrap">
        <div className="bar"><i className={{ ok: 't-ok', warm: 't-warm', hot: 't-hot' }[tstate]} style={{ width: `${Math.min(100, (temp / 100) * 100)}%` }} /></div>
        <span className="tick" style={{ left: `${high - 10}%` }} /><span className="tick hi" style={{ left: `${high}%` }} />
      </div>
      <div className="tempcap small muted"><span>cool</span><span>warm {toUnit(high - 10, unit)} · hot {toUnit(high, unit)}</span></div>
    </div>
  );
  return (
    <Card title="This machine" desc={`NopeWarden ${upd?.current || ''}${upd?.needs_reboot ? ' · restart needed' : ''}${sys?.uptime ? ` · up ${upText(sys.uptime)}` : ''}`}>
      <div className="ov-gauges">
        {g('Processor', sys?.cpu, cpuForms, loadTip)}
        {g('Memory', sys?.mem, forms(sys?.mem, sys?.mem_used, sys?.mem_total, 'GB'), 'Memory in use, not counting what the system keeps as a speed-up cache')}
        {g('Disk', sys?.disk, forms(sys?.disk, sys?.disk_used, sys?.disk_size, 'GB'), undefined, (
          <DiskPopout free={Math.max(0, (sys?.disk_size || 0) - (sys?.disk_used || 0))} total={sys?.disk_size || 0} />
        ))}
        {tempBlock}
      </div>
      {(fans || temp > 0) && (
        <div className="cooling">
          {fans && (
            <>
              <h3 className="coolhead small muted">Cooling</h3>
              <div className="fanrow">
                {fans.map((f) => (
                  <div className={`fan ${f.state}`} key={f.key}>
                    <FanIcon pct={f.pct} state={f.state} tone={f.tone === 'bad' ? 'bad' : f.tone === 'warn' ? 'warm' : tstate === 'hot' || tstate === 'warm' ? 'warm' : 'ok'} />
                    <div><b>{f.name}</b><div className="small muted"><FanWord fan={f} /> · {f.line}</div></div>
                  </div>
                ))}
                {!fans.length && <span className="small muted">No fan on this board is reporting a speed.</span>}
              </div>
            </>
          )}
          {hw?.cooling && (
            <div className="coolsum"><Pill tone={hw.cooling.tone}>{hw.cooling.word}</Pill>
              <span className="small muted">{coolingLine(hw)}{hw.learning ? ' · still learning what is normal for each fan' : ''}</span></div>
          )}
        </div>
      )}
    </Card>
  );
}

// ---------------------------------------------------------------- the page


// The "needs you" status line and the box under it. The line is always true and is the way back to every
// item: one item links straight to its page, several show the first and "and N more", which opens the box.
// The box has two lists (what needs you, and suggestions), can be collapsed, and the person's choices
// (collapsed, dismissed suggestions, "remind me later") are kept under their account. Broken things can
// never be dismissed or snoozed, and the dots in the left menu never hide.
// Updates have their own banner at the top of the page, so their rows are left out of the lists here;
// a restart or a failed update still counts in the status line, so the line is never "all good" while a banner says otherwise.
const UPDATE_IDS = ['updates', 'reboot', 'update-failed'];
const notUpdate = (x) => !UPDATE_IDS.includes(x.id);

// When nothing needs attention the Daily summary folds into the status line: its toggle sits at the right
// end of the line and yesterday's sentences open from there. The full card comes back when something
// needs a look.
function FoldedSummary({ items }) {
  const { data: y } = useData('/api/overview/yesterday', { every: 600000 });
  const m = useMemo(() => morningSummary(items, y), [items, y]);
  const lines = [...m.lines, ...(m.suggest ? [m.suggest] : [])];
  return (
    <Card className="ov-attn calm" title="Daily summary" desc={new Date().toLocaleDateString(undefined, { weekday: 'long', day: 'numeric', month: 'long' })}>
      {lines.length ? <ul className="plain">{lines.map((l) => <li key={l}>{l}</li>)}</ul> : <p className="small muted">Nothing to report from yesterday yet.</p>}
    </Card>
  );
}

function AttentionArea({ c, stamp, fold, items }) {
  const [showDismissed, setShowDismissed] = useState(false);
  const [sumOpen, setSumOpen] = useState(false);
  const [asking, setAsking] = useState(null);
  const needs = c.needs.filter(notUpdate);
  const snoozed = c.snoozed.filter(notUpdate);
  const suggestions = c.suggestions.filter(notUpdate);
  const dismissed = c.dismissed.filter(notUpdate);
  const rows = needs.length + snoozed.length + suggestions.length + dismissed.length;
  const all = c.needs;
  const tone = !all.length ? 'good' : all.some((x) => x.level === 'bad') ? 'bad' : 'warn';
  const first = all[0];
  const n = (k, one, many) => `${k} ${k === 1 ? one : many}`;
  const text = all.length ? `${all.length === 1 ? '1 thing needs' : `${all.length} things need`} your attention` : snoozed.length ? 'Nothing needs you right now' : 'Everything is working';
  const row = (a, actions) => (
    <div className="spread" key={a.id} style={{ alignItems: 'flex-start' }}>
      <div className="inline" style={{ alignItems: 'flex-start', flexWrap: 'nowrap' }}><i className={`navdot ${a.level}`} style={{ marginLeft: 0, marginTop: '.4rem', animation: 'none' }} /><div><div className="name">{a.t}</div><div className="small muted">{a.s}</div></div></div>
      <div className="inline" style={{ flexWrap: 'wrap', justifyContent: 'flex-end' }}>{actions}</div>
    </div>
  );
  const open = (a) => <button key="o" className="btn small" onClick={() => go(a.to)}>Open</button>;
  const when = (t) => new Date(t).toLocaleString([], { weekday: 'short', hour: 'numeric', minute: '2-digit' });
  return (
    <>
      <div className="ov-statusline">
        <span className={`ov-state ${tone}`}><i className="dot" />{text}</span>
        {all.length === 1 && <button type="button" className="link" onClick={() => go(first.to)}>Open {pageLabel[String(first.to).split('/')[0]] || 'it'} →</button>}
        {all.length > 1 && <button type="button" className="link" onClick={() => go(first.to)}>{first.t} →</button>}
        {all.length > 1 && !c.open && needs.length > 1 && <button type="button" className="link" onClick={() => c.setOpen(true)}>and {all.length - 1} more</button>}
        {!all.length && !c.open && suggestions.length > 0 && <button type="button" className="link" onClick={() => c.setOpen(true)}>{n(suggestions.length, 'suggestion', 'suggestions')}</button>}
        {!c.open && snoozed.length > 0 && <button type="button" className="link muted" onClick={() => c.setOpen(true)}>{snoozed.length} snoozed</button>}
        <UpdatedAgo stamp={stamp} />
        {rows > 0 && <button type="button" className="chevbtn" onClick={() => c.setOpen(!c.open)} aria-expanded={c.open} aria-label={c.open ? 'Hide the list' : 'Show the list'} title={c.open ? 'Hide the list' : 'Show the list'} style={{ transform: c.open ? 'none' : 'rotate(-90deg)' }}><Icon d="M6 9l6 6 6-6" size={16} /></button>}
        {fold && <button type="button" className="link" style={{ marginLeft: 'auto' }} onClick={() => setSumOpen(!sumOpen)} aria-expanded={sumOpen}>Daily summary <span aria-hidden="true">{sumOpen ? '▾' : '▸'}</span></button>}
      </div>
      {fold && sumOpen && <FoldedSummary items={items} />}
      {rows > 0 && c.open && (
        <Card className={`ov-attn ${all.length ? '' : 'calm'}`}>
          <div className="stack gap2">
            {needs.length > 0 && <div className="attnlabel">Needs your attention</div>}
            {needs.map((a) => row(a, <>
              {open(a)}
              {a.act === 'inline-off' && <button className="btn small" onClick={() => put('/api/threat/settings', { mode: 'watch' }).catch(() => {})}>Back to Watch only</button>}
              {a.level === 'warn' && (asking === a.id
                ? <><button className="btn small" onClick={() => { c.snooze(a, SNOOZES.day); setAsking(null); }}>In a day</button><button className="btn small" onClick={() => { c.snooze(a, SNOOZES.week); setAsking(null); }}>In a week</button></>
                : <button className="btn small" onClick={() => setAsking(a.id)}>Remind me later</button>)}
            </>))}
            {snoozed.length > 0 && <div className="attnlabel">Reminding you later</div>}
            {snoozed.map((a) => row(a, <><span className="small muted">Back {when(a.until)}</span><button className="btn small" onClick={() => c.bringBack(a)}>Remind me now</button></>))}
            {suggestions.length > 0 && <div className="attnlabel">Suggestions</div>}
            {suggestions.map((a) => row(a, <>{open(a)}<button className="btn small" onClick={() => c.dismiss(a)}>Dismiss</button></>))}
            {dismissed.length > 0 && <button type="button" className="link small leftalign" onClick={() => setShowDismissed(!showDismissed)}>{showDismissed ? 'Hide' : 'Show'} {n(dismissed.length, 'dismissed suggestion', 'dismissed suggestions')}</button>}
            {showDismissed && dismissed.map((a) => row(a, <button className="btn small" onClick={() => c.bringBack(a)}>Bring back</button>))}
          </div>
        </Card>
      )}
    </>
  );
}

// The update notice at the top of the page. Blue: an update is ready (it can be put off until tomorrow, or
// dismissed for that version). Yellow: a restart is needed. Red: the last update did not work. The yellow and
// red ones cannot be put away; they go when the restart happens or the next update works.
function tomorrowMorning() {
  const t = new Date();
  t.setDate(t.getDate() + 1);
  t.setHours(8, 0, 0, 0);
  return t.getTime() - Date.now();
}

function UpdateBanner({ c }) {
  const it = c.suggestions.find((x) => x.id === 'updates');
  const warn = c.needs.find((x) => x.id === 'reboot');
  const bad = c.needs.find((x) => x.id === 'update-failed');
  const [more, setMore] = useState(false);
  if (!it && !warn && !bad) return null;
  return (
    <div className="stack">
      {bad && (
        <Note tone="bad" title={bad.t}>
          {bad.s}
          <div className="actions"><Button kind="primary" small onClick={() => go('updates')}>Open Updates</Button></div>
        </Note>
      )}
      {warn && (
        <Note tone="warn" title={warn.t}>
          {warn.s} Pick a moment that suits you; the network is down for about a minute.
          <div className="actions"><Button kind="primary" small onClick={() => go('updates')}>Open Updates</Button></div>
        </Note>
      )}
      {it && (
        <Note tone="info" title={it.t}>
          {it.s}
          {more && it.notes && <div className="small" style={{ whiteSpace: 'pre-wrap', marginTop: 'var(--space-2)' }}>{it.notes}</div>}
          <div className="actions">
            <Button kind="primary" small onClick={() => go('updates')}>Update now</Button>
            <Button small onClick={() => (it.notes ? setMore(!more) : go('updates/whatsnew'))}>{more ? 'Hide details' : "What's new"}</Button>
            <Button small onClick={() => c.snooze(it, tomorrowMorning())}>Remind me later</Button>
            <Button small onClick={() => c.dismiss(it)}>Dismiss</Button>
          </div>
        </Note>
      )}
    </div>
  );
}

// Cards a person can hide from their own Overview. The hidden list is remembered per person.
const HIDEABLE = [
  { id: 'morning', label: 'Daily summary' },
  { id: 'world', label: 'Where connections go' },
  { id: 'happened', label: 'What happened' },
  { id: 'busiest', label: 'Busiest devices' },
  { id: 'machine', label: 'This machine' },
  { id: 'networks', label: 'Your networks' },
  { id: 'vpns', label: 'Your VPNs' },
];

function CardChooser({ hidden, setHidden }) {
  const [open, setOpen] = useState(false);
  return (
    <div className="stack">
      <div><button type="button" className="linkbtn small" onClick={() => setOpen(!open)}>{open ? 'Done' : `Hide or show cards${hidden.length ? ` (${hidden.length} hidden)` : ''}`}</button></div>
      {open && (
        <div className="inline">
          {HIDEABLE.map((c) => (
            <label key={c.id} className="small" style={{ display: 'flex', gap: 'var(--space-2)', alignItems: 'center' }}>
              <input type="checkbox" checked={!hidden.includes(c.id)} onChange={(e) => setHidden(e.target.checked ? hidden.filter((x) => x !== c.id) : [...hidden, c.id])} /> {c.label}
            </label>
          ))}
        </div>
      )}
    </div>
  );
}

export default function Overview() {
  const { data: prefs } = useData('/api/prefs/overview');
  const [mine, setMine] = useState(null);
  const hidden = mine || prefs?.hidden || [];
  const setHidden = (h) => { setMine(h); put('/api/prefs/overview', { hidden: h }).catch(() => {}); };
  const show = (id) => !hidden.includes(id);
  const { data: dns, setData: setDns, updatedAt: dnsAt } = useData('/api/dns/summary', { every: 5000 });
  useStream(['dns.stats'], (t, p) => p && setDns((d) => (d ? { ...d, stats: p } : d)));
  const { data: net, updatedAt: netAt } = useData('/api/net/status', { topics: ['net.status'], every: 5000 });
  const { data: wans } = useData('/api/net/wans', { topics: ['net.status'] });
  const { data: thr, updatedAt: thrAt } = useThroughput(1000);
  const { data: util } = useData('/api/dhcp/utilisation', { topics: ['dhcp.utilisation', 'dhcp.leases'], every: 10000 });
  const { data: devs } = useData('/api/overview/devices', { topics: ['dhcp.leases'], every: 10000 });
  const { data: fw } = useData('/api/fw/overview', { topics: ['fw.status'] });
  const { data: upd } = useData('/api/system/update', { every: 300000 });
  const { data: sec } = useData('/api/overview/security', { every: 10000 });
  const { data: h1 } = useData('/api/overview/history?range=1h', { every: 30000 });
  const { data: busiest } = useData('/api/overview/busiest', { every: 30000 });
  const { data: sys } = useData('/api/system/health', { every: 5000 });
  const { data: happened } = useData('/api/overview/happened', { topics: ['events', 'threat'], every: 20000 });

  const links = net?.links || {};
  const wanList = wans?.wans || [];
  const { items: attention } = useAttention();
  const choices = useAttentionChoices(attention);
  const stamp = Math.max(thrAt || 0, netAt || 0, dnsAt || 0) || null;

  return (
    <Page title="Overview"
      sub={`${devs?.online ?? 0} device${devs?.online === 1 ? '' : 's'} online`}
      actions={<LiveDot stamp={stamp} />}>
      <UpdateBanner c={choices} />
      <AttentionArea c={choices} stamp={stamp} fold={show('morning')} items={attention} />
      <WhatsNewCard current={upd?.current} />
      <Hero wanList={wanList} links={links} thr={thr} />
      <section className="ov-g4" aria-label="Status">
        <DevicesTile d={devs} h={h1} />
        <DnsTile dns={dns} h={h1} />
        <DhcpTile util={util} h={h1} />
        <SecurityTile sec={sec} fw={fw} h={h1} />
      </section>
      {show('world') && <WorldCard />}
      {(show('happened') || show('busiest') || show('machine')) && (
        <section className="ov-g3">
          {show('happened') && <HappenedCard items={happened} />}
          {show('busiest') && <BusiestCard rows={busiest} />}
          {show('machine') && <MachineCard sys={sys} upd={upd} />}
        </section>
      )}
      {show('networks') && <NetworksCard fw={fw} wanList={wanList} links={links} devs={devs} h24={h1} />}
      {show('vpns') && <VpnsCard h24={h1} />}
      <CardChooser hidden={hidden} setHidden={setHidden} />
    </Page>
  );
}
