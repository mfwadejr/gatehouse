import React, { useEffect, useMemo, useRef, useState } from 'react';
import { post, saveFile, sendFile } from './api.js';
import { Button, Modal, Note, Pill, Segmented, Select, useAction } from './ui.jsx';

// Import devices from a CSV or Excel file: choose the file, match its columns, check what would happen
// (nothing is changed yet), then import. What was imported can be undone for half an hour.

const STEPS = ['Choose the file', 'Match the columns', 'Check', 'Done'];
const ST = { add: ['good', 'Will be added'], update: ['good', 'Will be updated'], same: ['', 'Already matches'], skip: ['warn', 'Left alone'], problem: ['bad', 'Needs a look'] };
const csvCell = (v) => `"${String(v ?? '').replace(/"/g, '""')}"`;
const saveText = (name, lines) => {
  const u = URL.createObjectURL(new Blob([lines.map((l) => l.map(csvCell).join(',')).join('\n')], { type: 'text/csv;charset=utf-8' }));
  const a = document.createElement('a');
  a.href = u; a.download = name; document.body.appendChild(a); a.click(); a.remove();
  setTimeout(() => URL.revokeObjectURL(u), 10000);
};
const memKey = (cols) => `gh.import.map.${cols.join('|')}`;

function Steps({ at }) {
  return (
    <div className="inline" style={{ flexWrap: 'wrap' }}>
      {STEPS.map((s, i) => <Pill key={s} tone={i === at ? 'good' : ''}>{i + 1}. {s}</Pill>)}
    </div>
  );
}

export default function ImportDevices({ onClose, onDone }) {
  const [step, setStep] = useState(0);
  const [file, setFile] = useState(null);
  const [fname, setFname] = useState('');
  const [fields, setFields] = useState([]);
  const [map, setMap] = useState({});
  const [mode, setMode] = useState('update');
  const [fixes, setFixes] = useState({});
  const [plan, setPlan] = useState(null);
  const [view, setView] = useState('all');
  const [report, setReport] = useState(null);
  const [undone, setUndone] = useState(null);
  const [err, setErr] = useState('');
  const [run, busy] = useAction();
  const pick = useRef(null);

  const upload = (f) => run(async () => {
    setErr('');
    const r = await sendFile('/api/devices/import/parse', f);
    let saved = {};
    try { saved = JSON.parse(localStorage.getItem(memKey(r.file.columns)) || '{}'); } catch { saved = {}; }
    const m = {};
    for (const h of r.file.columns) m[h] = saved[h] !== undefined ? saved[h] : (r.file.guess[h] || '');
    setFile({ ...r.file, sure: r.file.sure || {}, remembered: Object.keys(saved).length > 0 });
    setFields(r.fields);
    setMap(m);
    setFname(f.name);
    setStep(1);
  }).catch((e) => setErr(e.message));

  const req = useMemo(() => {
    if (!file) return null;
    return {
      mode,
      rows: file.rows.map((r, i) => {
        const cells = {};
        file.columns.forEach((h, j) => { if (map[h]) cells[map[h]] = (r[j] ?? ''); });
        Object.assign(cells, fixes[i + 2] || {});
        return { n: i + 2, cells };
      }),
    };
  }, [file, map, mode, fixes]);

  useEffect(() => {
    if (step !== 2 || !req) return undefined;
    let stop = false;
    setPlan(null); setErr('');
    post('/api/devices/import/check', req).then((p) => { if (!stop) setPlan(p); }).catch((e) => { if (!stop) setErr(e.message); });
    return () => { stop = true; };
  }, [step, req]);

  const hasMac = Object.values(map).includes('mac');
  const goCheck = () => {
    try { localStorage.setItem(memKey(file.columns), JSON.stringify(map)); } catch { /* not remembered */ }
    setStep(2);
  };
  const doImport = () => run(async () => { setReport(await post('/api/devices/import/apply', req)); setStep(3); }).then(() => onDone && onDone());
  const undo = () => run(async () => { setUndone(await post('/api/devices/import/undo', { id: report.undo })); }).then(() => onDone && onDone());
  const fieldOpts = [{ value: '', label: "Don't import" }, ...fields.map((f) => ({ value: f.key, label: f.label + (f.group === 'required' ? ' (required)' : '') }))];
  const rows = plan ? plan.rows.filter((r) => view === 'all' || (view === 'add' && r.status === 'add') || (view === 'update' && r.status === 'update') || (view === 'problem' && r.status === 'problem')) : [];
  const problemsCsv = (list) => saveText('devices-to-fix.csv', [['Row', 'Hardware address', 'Name', 'Network', 'Reserved address', 'Why'], ...list.filter((r) => r.status === 'problem').map((r) => [r.n, r.mac, r.name, r.network, r.reserved, r.note])]);
  const useFix = (r) => setFixes((x) => ({ ...x, [r.n]: { ...(x[r.n] || {}), [r.fix.field]: r.fix.value } }));

  const footer = (
    <>
      {step === 3 && !undone && report?.undo && <Button disabled={busy} onClick={undo}>Undo this import</Button>}
      {step === 3 && <Button onClick={() => saveText('import-report.csv', [['Row', 'Hardware address', 'Name', 'Network', 'Reserved address', 'What happened', 'Note'], ...report.rows.map((r) => [r.n, r.mac, r.name, r.network, r.reserved, r.status, r.note])])}>Download report</Button>}
      {step === 3 && report?.problems > 0 && <Button onClick={() => problemsCsv(report.rows)}>Download the skipped rows</Button>}
      {step === 3 && <Button onClick={() => { setStep(0); setFile(null); setReport(null); setUndone(null); setFixes({}); }}>Import another file</Button>}
      {step === 1 && <Button onClick={() => setStep(0)}>Back</Button>}
      {step === 2 && <Button onClick={() => setStep(1)}>Back</Button>}
      {step < 3 && <Button onClick={onClose}>Cancel</Button>}
      {step === 1 && <Button kind="primary" disabled={!hasMac} onClick={goCheck}>Check the file</Button>}
      {step === 2 && <Button kind="primary" disabled={busy || !plan || plan.add + plan.update === 0} onClick={doImport}>{plan ? `Import ${plan.add + plan.update} device${plan.add + plan.update === 1 ? '' : 's'}${plan.problem ? ` and skip ${plan.problem}` : ''}` : 'Import'}</Button>}
      {step === 3 && <Button kind="primary" onClick={onClose}>Close</Button>}
    </>
  );

  return (
    <Modal wide title="Import devices" onClose={onClose} footer={footer}>
      <div className="stack">
        <Steps at={step} />
        {err && <Note tone="warn" title="Cannot go on">{err}</Note>}

        {step === 0 && (
          <div className="stack">
            <p className="muted">Choose a CSV or Excel file with one device on each row and a heading row on top, up to 5,000 devices. Devices are matched by hardware address.</p>
            <div className="inline" style={{ flexWrap: 'wrap' }}>
              <input ref={pick} type="file" accept=".csv,.xlsx,.txt" aria-label="Choose a file" onChange={(e) => e.target.files?.[0] && upload(e.target.files[0])} />
            </div>
            <div className="inline" style={{ flexWrap: 'wrap' }}>
              <Button small onClick={() => run(() => saveFile('GET', '/api/devices/import/template?format=xlsx', undefined, 'devices-template.xlsx'))}>Template (Excel)</Button>
              <Button small onClick={() => run(() => saveFile('GET', '/api/devices/import/template?format=csv', undefined, 'devices-template.csv'))}>Template (CSV)</Button>
              <Button small onClick={() => run(() => saveFile('POST', '/api/devices/export', { format: 'xlsx', scope: 'all', preset: 'import' }, 'devices-current.xlsx'))}>My current devices</Button>
            </div>
            <div className="scroll">
              <table className="table">
                <thead><tr><th>Column</th><th>What it does</th></tr></thead>
                <tbody>
                  <tr><td className="name">Hardware address</td><td>Required. aa:bb:cc:dd:ee:ff, aa-bb-cc-dd-ee-ff, aabb.ccdd.eeff or aabbccddeeff.</td></tr>
                  <tr><td className="name">Name</td><td>The alias shown in the list.</td></tr>
                  <tr><td className="name">Network</td><td>Places the device on that VLAN network, the same as an override.</td></tr>
                  <tr><td className="name">Profile</td><td>The device's profile. Default or empty means the default profile.</td></tr>
                  <tr><td className="name">Device groups</td><td>Several, separated by semicolons.</td></tr>
                  <tr><td className="name">Reserved address</td><td>A fixed address inside that network's address pool.</td></tr>
                  <tr><td className="name">Notes</td><td>Free text.</td></tr>
                </tbody>
              </table>
            </div>
            <div className="stack">
              <span className="label">Devices that are already in the list</span>
              <label className="inline"><input type="radio" name="imode" checked={mode === 'update'} onChange={() => setMode('update')} /> <span><span className="name">Update only what the file fills in</span> <span className="small muted">Recommended</span></span></label>
              <label className="inline"><input type="radio" name="imode" checked={mode === 'clear'} onChange={() => setMode('clear')} /> <span className="name">Let blank cells clear the value</span></label>
              <label className="inline"><input type="radio" name="imode" checked={mode === 'skip'} onChange={() => setMode('skip')} /> <span className="name">Skip devices that already exist</span></label>
            </div>
          </div>
        )}

        {step === 1 && file && (
          <div className="stack">
            <p className="muted">{fname}: {file.count} devices, {file.columns.length} columns. {file.remembered ? 'Matched the way you did last time. ' : ''}Check each column and change it if it is wrong.</p>
            <div className="scroll">
              <table className="table">
                <thead><tr><th>Column in the file</th><th>First rows</th><th>Import it as</th><th /></tr></thead>
                <tbody>
                  {file.columns.map((h, j) => (
                    <tr key={h}>
                      <td className="name">{h}</td>
                      <td className="small muted">{file.rows.slice(0, 3).map((r) => r[j]).filter(Boolean).join(' · ') || '–'}</td>
                      <td style={{ width: '16rem' }}><Select value={map[h] || ''} onChange={(v) => setMap((m) => ({ ...m, [h]: v }))} options={fieldOpts} aria-label={`Import ${h} as`} /></td>
                      <td>{map[h] ? <Pill tone="good">{file.sure[h] === 'guessed' ? 'Guessed' : 'Matched'}</Pill> : <Pill>Not imported</Pill>}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
            {!hasMac && <Note tone="warn" title="One column must be the hardware address">Choose which column holds it.</Note>}
          </div>
        )}

        {step === 2 && !plan && !err && <p className="muted">Checking the file. Nothing is changed yet.</p>}
        {step === 2 && plan && (
          <div className="stack">
            <div className="inline" style={{ flexWrap: 'wrap' }}>
              <Pill tone="good">{plan.add} to add</Pill>
              <Pill tone="good">{plan.update} to update</Pill>
              {plan.same > 0 && <Pill>{plan.same} already match</Pill>}
              {plan.skip > 0 && <Pill tone="warn">{plan.skip} left alone</Pill>}
              {plan.problem > 0 && <Pill tone="bad">{plan.problem} with a problem</Pill>}
            </div>
            {(plan.reservations > 0 || plan.placements > 0) && <Note title="Also created">{plan.placements} network placement{plan.placements === 1 ? '' : 's'} and {plan.reservations} reserved address{plan.reservations === 1 ? '' : 'es'}.</Note>}
            {plan.problem > 0 && <Note tone="warn" title="Rows with a problem are never imported">Fix them below where a fix is offered, or download them, fix them in a spreadsheet and import them on their own.</Note>}
            <div className="inline" style={{ flexWrap: 'wrap' }}>
              <Segmented value={view} onChange={setView} options={[{ value: 'all', label: 'All' }, { value: 'add', label: 'To add' }, { value: 'update', label: 'To update' }, { value: 'problem', label: 'Problems' }]} />
              {plan.problem > 0 && <Button small onClick={() => problemsCsv(plan.rows)}>Download problem rows</Button>}
            </div>
            <div className="scroll">
              <table className="table">
                <thead><tr><th>Row</th><th>Hardware address</th><th>Name</th><th>Network</th><th>Reserved</th><th>What happens</th></tr></thead>
                <tbody>
                  {rows.slice(0, 200).map((r) => (
                    <tr key={r.n}>
                      <td>{r.n}</td><td className="mono">{r.mac || '–'}</td><td>{r.name || '–'}</td><td>{r.network || '–'}</td><td className="mono">{r.reserved || '–'}</td>
                      <td><Pill tone={ST[r.status][0]}>{ST[r.status][1]}</Pill>{r.note && <div className="small muted">{r.note}</div>}{r.fix && <div><Button small onClick={() => useFix(r)}>{r.fix.label}</Button></div>}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
              {rows.length > 200 && <p className="small muted">Showing the first 200 of {rows.length}.</p>}
            </div>
          </div>
        )}

        {step === 3 && report && (
          <div className="stack">
            {undone
              ? <Note tone="good" title="Undone">{undone.restored} device{undone.restored === 1 ? '' : 's'} put back. {undone.changed ? `${undone.changed} changed again since and were left alone.` : ''}</Note>
              : <Note tone="good" title={report.label}>{report.added} added, {report.updated} updated, {report.reservations} reserved address{report.reservations === 1 ? '' : 'es'}{report.same ? `, ${report.same} already matched` : ''}{report.skipped ? `, ${report.skipped} left alone` : ''}{report.problems ? `, ${report.problems} skipped for a problem` : ''}. You can undo this for 30 minutes.</Note>}
          </div>
        )}
      </div>
    </Modal>
  );
}
