import React, { useEffect, useRef, useState } from 'react';
import { del, leaveBeacon, post, put, useData } from '../api.js';
import { Button, Card, Modal, Note, Pill, confirmBox, useAction, useStepUp, stepReady, StepUp } from '../ui.jsx';

// A command line on the firewall, in the browser. Off until the owner switches it on, asks for the
// password or code when switched on and again when opened unless confirmed in the last 15 minutes, ends by itself when idle, and each open and close is
// recorded in the Logs (what is typed is not). It cannot touch traffic by itself. The terminal
// emulator runs in its own page (terminal.html) shown here in a frame, because it needs a looser
// style rule than the rest of the console.
//
// Two terminals at most can be open on the box at once, whoever opened them. Every open one is listed
// here with who opened it, from where and how long ago, and any of them can be closed by hand. A
// reload reconnects to the terminal that was open; leaving for another page closes it, and closing the
// tab tells the server, which closes it after a short wait unless the page comes back.

function Session({ id, onEnd }) {
  useEffect(() => {
    const on = (e) => { if (e.origin === window.location.origin && e.data?.nopewardenTerminal === 'ended') onEnd(true); };
    window.addEventListener('message', on);
    return () => window.removeEventListener('message', on);
  }, [onEnd]);
  return <iframe className="termhost" title="Terminal" src={`/terminal.html?id=${encodeURIComponent(id)}`} />;
}

const KEEP = 'nw.term.id';
const remember = (v) => { try { if (v) sessionStorage.setItem(KEEP, v); else sessionStorage.removeItem(KEEP); } catch { /* ignore */ } };
const remembered = () => { try { return sessionStorage.getItem(KEEP) || ''; } catch { return ''; } };
const span = (s) => { s = Math.max(0, Math.round(s)); return s < 90 ? `${s} seconds` : s < 5400 ? `${Math.round(s / 60)} minutes` : `${Math.round(s / 3600)} hours`; };

export default function TerminalTab() {
  const { data, reload } = useData('/api/term');
  const { data: sessions, reload: reloadSessions } = useData('/api/term/sessions', { every: 5000, enabled: !!data?.enabled });
  const [run, busy] = useAction();
  const su = useStepUp();
  const [ask, setAsk] = useState(null); // 'on' | 'open'
  const [code, setCode] = useState('');
  const [pw, setPw] = useState('');
  const [id, setId] = useState(null);
  const [ended, setEnded] = useState(false);
  const idRef = useRef(null);
  idRef.current = id && !ended ? id : null;
  useEffect(() => {
    const gone = () => { if (idRef.current) leaveBeacon(`/api/term/${idRef.current}/leave`); };
    window.addEventListener('pagehide', gone);
    return () => {
      window.removeEventListener('pagehide', gone);
      if (idRef.current) { del(`/api/term/${idRef.current}`).catch(() => {}); remember(''); }
    };
  }, []);
  useEffect(() => {
    const want = remembered();
    if (want && !id && sessions?.some((x) => x.id === want && x.mine)) { setEnded(false); setId(want); }
  }, [sessions, id]);
  useEffect(() => { remember(id && !ended ? id : ''); }, [id, ended]);
  if (!data) return null;
  const ready = stepReady(su, code, pw);
  const reset = () => { setAsk(null); setCode(''); setPw(''); };
  const openNow = async (c = '', p = '') => {
    const r = await run(() => post('/api/term/open', { rows: 24, cols: 80, code: c, password: p }));
    if (r?.id) { reset(); setEnded(false); setId(r.id); } else { reset(); }
    reloadSessions();
  };
  const go = async () => {
    if (ask === 'on') {
      if (await run(() => put('/api/term', { enabled: true, code, password: pw }), 'The terminal is on.')) { reset(); reload(); }
    } else {
      await openNow(code, pw);
    }
  };
  const close = async () => { const cur = id; setId(null); if (cur && !ended) await run(() => del(`/api/term/${cur}`)); setEnded(false); reloadSessions(); };
  const closeOther = async (x) => {
    const whose = x.mine ? 'your own' : x.user ? `${x.user}'s` : 'an unowned';
    if (!(await confirmBox(`Close ${whose} terminal${x.ip ? ` (opened from ${x.ip})` : ''}? Whatever is running in it stops. The Logs record that you closed it.`, { title: 'Close this terminal?', yes: 'Close it' }))) return;
    if (x.id === id) { setId(null); setEnded(false); }
    await run(() => post(`/api/term/sessions/${x.id}/close`), 'Closed.');
    reloadSessions();
  };
  return (
    <Card title="Terminal" desc="A command line on the firewall, for when something needs looking at by hand."
      actions={<Pill tone={data.enabled ? 'good' : ''}>{data.enabled ? 'On' : 'Off'}</Pill>}>
      <div className="stack">
        <Note tone="warn" title="Read this first">{data.warning}</Note>
        {!data.enabled && <div className="actions"><Button kind="primary" disabled={busy} onClick={() => setAsk('on')}>Switch the terminal on</Button></div>}
        {data.enabled && !id && (
          <div className="actions">
            <Button kind="primary" disabled={busy} onClick={() => (data.confirmed ? openNow() : setAsk('open'))}>Open a terminal</Button>
            <Button disabled={busy} onClick={() => run(() => put('/api/term', { enabled: false }), 'The terminal is off.').then(reload)}>Switch the terminal off</Button>
          </div>
        )}
        {data.enabled && (sessions || []).length > 0 && (
          <div className="stack">
            <h3 className="small muted" style={{ margin: 0 }}>Open now ({sessions.length} of 2 allowed)</h3>
            <div className="list">
              {sessions.map((x) => (
                <div className="item" key={x.id}>
                  <div>
                    <div className="name">{x.mine ? 'Yours' : x.user ? x.user : 'Opened before the console last restarted'}{x.id === id ? ' (shown below)' : ''}</div>
                    <div className="meta">{x.ip ? `From ${x.ip}. ` : ''}Open for {span(Date.now() / 1000 - x.started)}, nobody has typed for {span(x.idle)}. It closes by itself after 10 minutes without typing.</div>
                  </div>
                  <div className="actions">
                    {x.mine && x.id !== id && !id && <Button small kind="primary" onClick={() => { setEnded(false); setId(x.id); }}>Reconnect</Button>}
                    <Button small kind="danger" disabled={busy} onClick={() => closeOther(x)}>Close</Button>
                  </div>
                </div>
              ))}
            </div>
          </div>
        )}
        {id && (
          <>
            <Session id={id} onEnd={setEnded} />
            <div className="actions"><Button disabled={busy} onClick={close}>{ended ? 'Done' : 'Close the terminal'}</Button></div>
          </>
        )}
      </div>
      {ask && (
        <Modal title={ask === 'on' ? 'Switch the terminal on?' : 'Open a terminal?'} onClose={reset}
          footer={<><Button onClick={reset}>Cancel</Button><Button kind="primary" disabled={busy || !ready} onClick={go}>{ask === 'on' ? 'Switch on' : 'Open'}</Button></>}>
          <p>{ask === 'on' ? 'Administrators will be able to open a command line on the firewall with full rights.' : 'This opens a command line on the firewall with full rights. It is recorded in the Logs that you opened it.'}</p>
          <StepUp su={su} code={code} setCode={setCode} password={pw} setPassword={setPw} autoFocus />
        </Modal>
      )}
    </Card>
  );
}
