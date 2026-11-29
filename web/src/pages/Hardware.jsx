import React, { useEffect, useState } from 'react';
import { post, put, useData } from '../api.js';
import { Button, Card, Modal, Pill, Segmented, confirmBox, useAction } from '../ui.jsx';
import { FanPill, TEMP_TONE, TEMP_WORD, fmtTemp } from '../hardware.jsx';

// Temperatures and fans, where the box has a fan chip. A box that reports nothing shows no card, and a
// box with no fan chip says nothing about fans. The fan words come from the same place as the
// Overview tile's (web/src/hardware.jsx and the server), so the two always agree. No speed in rpm is
// shown: the figure a board gives can be off by a factor, so fans are judged against their own normal.

function FanTest({ onClose, onDone }) {
  const { data } = useData('/api/hardware/fantest', { every: 1000 });
  const [run, busy] = useAction();
  const [seen, setSeen] = useState(false);
  useEffect(() => { if (data?.running) setSeen(true); }, [data]);
  useEffect(() => { if (seen && data && !data.running && data.done) onDone(); }, [seen, data, onDone]);
  const finished = seen && data && !data.running;
  return (
    <Modal title="Testing the fans" onClose={finished ? onClose : () => {}}
      footer={finished ? <Button kind="primary" onClick={onClose}>Done</Button> : <Button disabled={busy} onClick={() => run(() => post('/api/hardware/fantest/stop'))}>Stop the test</Button>}>
      {!finished && (
        <>
          <p>Step {Math.max(1, data?.step || 1)} of {data?.steps || 5}: the fans are at {data?.pct ? `${data.pct} %` : 'their lowest speed'}. The board takes them back when the test ends, or if you stop it.</p>
          {data?.cpu > 0 && <p className="small muted">The processor is being watched every second. The test ends by itself if it gets warm.</p>}
        </>
      )}
      {finished && (
        <p>{data.stopped ? `The test ended early because ${data.stopped}. The board has the fans back.` : 'The test is finished and the board has the fans back. The results are on the card.'}</p>
      )}
    </Modal>
  );
}

export default function Hardware() {
  const { data, reload } = useData('/api/hardware', { every: 5000 });
  const [run, busy] = useAction();
  const [all, setAll] = useState(false);
  const [testing, setTesting] = useState(false);
  if (!data || (!data.temps?.length && !data.has_fans)) return null;
  const unit = data.unit || 'C';
  const cpu = data.temps.filter((t) => t.kind === 'cpu');
  const board = data.temps.filter((t) => t.kind === 'board').sort((a, b) => b.c - a.c);
  const shown = [...cpu, ...board.slice(0, 1)];
  const rest = board.slice(1);
  const row = (t) => (
    <div className="item" key={t.name}>
      <div><div className="name">{t.name}{t === board[0] ? ' (hottest)' : ''}</div><div className="meta">Warm from {fmtTemp(t.high - 10, unit)}, hot from {fmtTemp(t.high, unit)}{t.crit ? `, shuts down near ${fmtTemp(t.crit, unit)}` : ''}.</div></div>
      <div className="spread"><b>{fmtTemp(t.c, unit)}</b><Pill tone={TEMP_TONE[t.state]}>{TEMP_WORD[t.state]}</Pill></div>
    </div>
  );
  const start = async () => {
    if (!(await confirmBox('The fans will run from their lowest speed up to full speed for about a minute, so they get loud for a short while. The processor is watched the whole time, and the test stops by itself if it gets warm. The board takes the fans back afterwards.', { title: 'Test the fans?', yes: 'Start the test', danger: false }))) return;
    if ((await run(() => post('/api/hardware/fantest'))) !== undefined) setTesting(true);
  };
  const hasFans = data.has_fans && data.fans.length > 0;
  return (
    <Card title="Hardware" desc="Temperatures and fans, read from this machine. You are told in the Logs if the processor runs hot or a fan fails or slows down."
      actions={<Segmented value={unit} onChange={(v) => run(() => put('/api/hardware/unit', { unit: v })).then(reload)} options={[{ value: 'C', label: '°C' }, { value: 'F', label: '°F' }]} />}>
      <div className="list">
        {shown.map(row)}
        {rest.length > 0 && (
          <div className="item"><div><button type="button" className="linkbtn small" onClick={() => setAll(!all)}>{all ? 'Hide the other sensors' : `Show all sensors (${rest.length} more)`}</button></div></div>
        )}
        {all && rest.map(row)}
        {data.has_fans && data.fans.map((f) => (
          <div className="item" key={f.key}>
            <div>
              <div className="name">{f.name}</div>
              <div className="meta">{f.word === 'Operational' ? 'Operational' : f.word}: {f.line}.{f.test ? ` Last test: ${f.test}.` : ''}</div>
            </div>
            <div className="spread"><FanPill fan={f} /></div>
          </div>
        ))}
        {data.has_fans && !data.fans.length && <div className="item"><div><div className="name">Fans</div><div className="meta">None of the fans on this board are reporting a speed.</div></div></div>}
      </div>
      {hasFans && (
        <div className="stack" style={{ marginTop: 'var(--space-3)' }}>
          <div className="actions">
            <Button disabled={busy || testing} onClick={start}>Test the fans</Button>
            <span className="small muted">{data.last_test ? `Last tested ${new Date(data.last_test.at * 1000).toLocaleString()}${data.last_test.stopped ? ` (ended early: ${data.last_test.stopped})` : ''}.` : 'Never tested.'} {data.learning ? 'Still learning what is normal for each fan.' : ''}</span>
          </div>
          <div className="small muted">The test shows whether each fan speeds up with the board's setting and keeps turning at low speed. It does not measure true speed.</div>
        </div>
      )}
      {testing && <FanTest onClose={() => { setTesting(false); reload(); }} onDone={reload} />}
    </Card>
  );
}
