import React, { useEffect, useMemo, useState } from 'react';
import { get, post, saveFile } from './api.js';
import { Button, Modal, Note, Pill, Segmented, Select, useAction, useToast } from './ui.jsx';

// Working on many devices at once. The server works out what would happen (Check), shows it, and only
// then does it (Apply) in one go. What was changed can be undone for half an hour.

const STATUS = { change: ['good', 'Will change'], skip: ['warn', 'Left alone'], same: ['', 'Already there'], problem: ['bad', 'Needs a look'] };

function download(name, text) {
  const u = URL.createObjectURL(new Blob([text], { type: 'text/csv;charset=utf-8' }));
  const a = document.createElement('a');
  a.href = u; a.download = name; document.body.appendChild(a); a.click(); a.remove();
  setTimeout(() => URL.revokeObjectURL(u), 10000);
}
const csvCell = (v) => `"${String(v ?? '').replace(/"/g, '""')}"`;

function PlanTable({ rows, limit = 8, done }) {
  const [all, setAll] = useState(false);
  const shown = all ? rows : rows.slice(0, limit);
  return (
    <div className="stack">
      <div className="scroll">
        <table className="table">
          <thead><tr><th>Device</th><th>Now</th><th>After</th><th>What happens</th></tr></thead>
          <tbody>
            {shown.map((r) => (
              <tr key={r.id}>
                <td><div className="name">{r.name || r.mac}</div><div className="small muted mono">{r.mac}</div></td>
                <td>{r.now || '–'}</td>
                <td>{r.after || '–'}</td>
                <td>{STATUS[r.status] ? <Pill tone={STATUS[r.status][0]}>{done && r.status === 'change' ? 'Changed' : STATUS[r.status][1]}</Pill> : r.status}{r.note && <div className="small muted">{r.note}</div>}{r.reserved && <div className="small muted">Keeps its reserved address {r.reserved} on its old network.</div>}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      {rows.length > limit && <div><Button small onClick={() => setAll(!all)}>{all ? 'Show fewer' : `Show all ${rows.length}`}</Button></div>}
    </div>
  );
}

// The dialog for move, remove override, allow, block and place. `action` says which.
export function BulkDialog({ ids, action, nets, holding, onClose, onDone }) {
  const [network, setNetwork] = useState(() => (action === 'place' || action === 'move') ? (nets.find((n) => n.iface !== holding)?.iface || '') : '');
  const [existing, setExisting] = useState('skip');
  const [plan, setPlan] = useState(null);
  const [report, setReport] = useState(null);
  const [err, setErr] = useState('');
  const [run, busy] = useAction();
  const needsNet = action === 'move' || action === 'place';
  const body = { ids, action, network, existing };
  useEffect(() => {
    if (needsNet && !network) { setPlan(null); return undefined; }
    let stop = false;
    setErr('');
    post('/api/devices/bulk/check', body).then((p) => { if (!stop) setPlan(p); }).catch((e) => { if (!stop) { setPlan(null); setErr(e.message); } });
    return () => { stop = true; };
  }, [network, existing, action, ids.length]); // eslint-disable-line react-hooks/exhaustive-deps
  const title = { move: 'Move devices to a network', clear: 'Remove the override', allow: 'Allow waiting devices', block: 'Block waiting devices', place: 'Place waiting devices' }[action];
  const verb = { move: 'Move', clear: 'Remove override from', allow: 'Allow', block: 'Block', place: 'Allow and place' }[action];
  const apply = () => run(async () => { setReport(await post('/api/devices/bulk/apply', body)); }).then(() => onDone && onDone());
  const undo = () => run(async () => {
    const r = await post('/api/devices/bulk/undo', { id: report.undo });
    setReport({ ...report, undone: r });
  }).then(() => onDone && onDone());
  const saveReport = () => {
    const head = ['Name', 'Hardware address', 'Now', 'After', 'What happened', 'Note'];
    download('bulk-report.csv', [head, ...report.rows.map((r) => [r.name, r.mac, r.now, r.after, r.status, r.note])].map((l) => l.map(csvCell).join(',')).join('\n'));
  };

  if (report) {
    const u = report.undone;
    return (
      <Modal wide title={u ? 'Put back' : 'Done'} onClose={onClose} footer={<>
        {!u && report.undo && <Button disabled={busy} onClick={undo}>Undo this</Button>}
        <Button onClick={saveReport}>Download report</Button>
        <Button kind="primary" onClick={onClose}>Close</Button></>}>
        <div className="stack">
          {u
            ? <Note tone="good" title="Undone">{u.restored} device{u.restored === 1 ? '' : 's'} put back. {u.changed ? `${u.changed} changed again since and were left alone.` : ''}</Note>
            : <Note tone="good" title={report.label}>{report.done} changed{report.renewed ? `, ${report.renewed} online now and moving at once` : ''}{report.waiting ? `, ${report.waiting} not connected and moving when they next connect` : ''}{report.skipped ? `, ${report.skipped} left alone` : ''}{report.problems ? `, ${report.problems} need a look` : ''}. You can undo this for 30 minutes.</Note>}
          <PlanTable rows={report.rows} done />
        </div>
      </Modal>
    );
  }
  return (
    <Modal wide title={title} onClose={onClose} footer={<>
      <Button onClick={onClose}>Cancel</Button>
      <Button kind={action === 'clear' || action === 'block' ? 'danger' : 'primary'} disabled={busy || !plan || plan.change === 0} onClick={apply}>{plan ? `${verb} ${plan.change} device${plan.change === 1 ? '' : 's'}` : verb}</Button></>}>
      <div className="stack">
        <p className="muted">{ids.length} device{ids.length === 1 ? '' : 's'} selected. Nothing changes until you press the button below.</p>
        {needsNet && (
          <label className="field"><span className="label">{action === 'place' ? 'Place them on' : 'Move them to'}</span>
            <Select value={network} onChange={setNetwork} options={[{ value: '', label: 'Choose a network' }, ...nets.filter((n) => action !== 'place' || n.iface !== holding).map((n) => ({ value: n.iface, label: `${n.network} (VLAN ${n.vid})` }))]} />
          </label>
        )}
        {action === 'move' && plan && plan.overridden > 0 && (
          <div className="stack">
            <Note tone="warn" title={`${plan.overridden} of these already ${plan.overridden === 1 ? 'has' : 'have'} an override`}>Currently on: {(plan.override_on || []).join(', ')}.</Note>
            <label className="inline"><input type="radio" name="existing" checked={existing === 'skip'} onChange={() => setExisting('skip')} /> <span><span className="name">Leave them where you put them</span> <span className="small muted">Recommended</span></span></label>
            <label className="inline"><input type="radio" name="existing" checked={existing === 'replace'} onChange={() => setExisting('replace')} /> <span className="name">Move them too</span></label>
          </div>
        )}
        {err && <Note tone="warn" title="Cannot do this">{err}</Note>}
        {plan && (
          <>
            <div className="inline">
              <Pill tone="good">{plan.change} will change</Pill>
              {plan.skip > 0 && <Pill tone="warn">{plan.skip} left alone</Pill>}
              {plan.same > 0 && <Pill>{plan.same} already there</Pill>}
              {plan.problem > 0 && <Pill tone="bad">{plan.problem} need a look</Pill>}
            </div>
            {plan.reserved > 0 && <Note title="Reserved addresses">{plan.reserved} of these keep a reserved address on their old network. That reservation stays where it is; set a new one on the new network if you want a fixed address there.</Note>}
            <PlanTable rows={plan.rows} />
          </>
        )}
      </div>
    </Modal>
  );
}

// What was last changed, with a button to put it back, while it is still possible.
export function UndoStrip({ tick, onDone }) {
  const [u, setU] = useState(null);
  const [run, busy] = useAction();
  const toast = useToast();
  useEffect(() => { get('/api/devices/bulk/undo').then(setU).catch(() => setU(null)); }, [tick]);
  if (!u || !u.available) return null;
  return (
    <Note tone="info" title={u.label}>
      <div className="inline">
        <span>{u.count} device{u.count === 1 ? '' : 's'}, by {u.by}. You can put them back until {new Date(u.expires * 1000).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })}.</span>
        <Button small disabled={busy} onClick={() => run(async () => { const r = await post('/api/devices/bulk/undo', { id: u.id }); toast(`${r.restored} put back.`); }).then(() => { setU(null); onDone && onDone(); })}>Undo</Button>
      </div>
    </Note>
  );
}

const PRESETS = [
  { value: 'everything', label: 'Everything' }, { value: 'inventory', label: 'Inventory' },
  { value: 'import', label: 'Same as Import' }, { value: 'address', label: 'Name and address' },
];
const FORMATS = [
  { value: 'xlsx', label: 'Excel' }, { value: 'csv', label: 'CSV' }, { value: 'pdf', label: 'PDF' }, { value: 'json', label: 'JSON' },
];

// Export the devices: which ones, which columns, which kind of file.
export function ExportDialog({ networks, selected, matching, onClose }) {
  const [meta, setMeta] = useState(null);
  const [scope, setScope] = useState(selected.length ? 'ids' : 'all');
  const [chosen, setChosen] = useState([]);
  const [format, setFormat] = useState('xlsx');
  const [preset, setPreset] = useState('everything');
  const [cols, setCols] = useState(null);
  const [run, busy] = useAction();
  useEffect(() => { get('/api/devices/export/columns').then(setMeta).catch(() => {}); }, []);
  const all = meta?.columns || [];
  useEffect(() => {
    if (!meta) return;
    const keys = meta.presets?.[preset];
    setCols(new Set(keys && keys.length ? keys : all.map((c) => c.key)));
  }, [meta, preset]); // eslint-disable-line react-hooks/exhaustive-deps
  const groups = useMemo(() => [...new Set(all.map((c) => c.group))], [all]);
  const toggle = (k) => setCols((s) => { const n = new Set(s); if (n.has(k)) n.delete(k); else n.add(k); return n; });
  const ids = scope === 'filter' ? matching : selected;
  const go = () => run(async () => {
    const body = { format, scope: scope === 'networks' ? 'networks' : scope === 'all' ? 'all' : 'ids', networks: chosen, ids, columns: all.filter((c) => cols.has(c.key)).map((c) => c.key) };
    await saveFile('POST', '/api/devices/export', body, `devices.${format}`);
  }, 'Saved.').then(onClose);
  const scopes = [
    { value: 'all', label: 'All networks' },
    { value: 'networks', label: 'Chosen networks' },
    ...(selected.length ? [{ value: 'ids', label: `The ${selected.length} selected` }] : []),
    { value: 'filter', label: `What the filters show (${matching.length})` },
  ];
  return (
    <Modal wide title="Export devices" onClose={onClose} footer={<><Button onClick={onClose}>Cancel</Button><Button kind="primary" disabled={busy || !cols || !cols.size || (scope === 'networks' && !chosen.length)} onClick={go}>Export</Button></>}>
      <div className="stack">
        <div className="stack">
          <span className="label">Which devices</span>
          {scopes.map((s) => <label key={s.value} className="inline"><input type="radio" name="scope" checked={scope === s.value} onChange={() => setScope(s.value)} /> <span className="name">{s.label}</span></label>)}
          {scope === 'networks' && (
            <div className="inline" style={{ flexWrap: 'wrap' }}>
              {networks.map((n) => <label key={n} className="inline"><input type="checkbox" checked={chosen.includes(n)} onChange={() => setChosen((c) => c.includes(n) ? c.filter((x) => x !== n) : [...c, n])} /> {n}</label>)}
            </div>
          )}
        </div>
        <div className="stack">
          <span className="label">Which columns</span>
          <div className="inline" style={{ flexWrap: 'wrap' }}>
            {PRESETS.map((p) => <Button key={p.value} small kind={preset === p.value ? 'primary' : undefined} onClick={() => setPreset(p.value)}>{p.label}</Button>)}
          </div>
          {cols && groups.map((g) => (
            <div key={g} className="inline" style={{ flexWrap: 'wrap' }}>
              <span className="small muted" style={{ width: '5rem' }}>{g}</span>
              {all.filter((c) => c.group === g).map((c) => <label key={c.key} className="inline"><input type="checkbox" checked={cols.has(c.key)} onChange={() => toggle(c.key)} /> {c.label}</label>)}
            </div>
          ))}
        </div>
        <div className="stack">
          <span className="label">File type</span>
          <div><Segmented value={format} onChange={setFormat} options={FORMATS} /></div>
          {format === 'xlsx' && <p className="small muted">One sheet for every device, then one sheet for each network.</p>}
          {format === 'pdf' && <p className="small muted">A page fits eight columns. Use Excel or CSV to get more.</p>}
          {format === 'csv' && <p className="small muted">A Network column is added so one file holds every network.</p>}
        </div>
      </div>
    </Modal>
  );
}
