import React, { useState } from 'react';
import { post, useData } from '../api.js';
import { Button, Empty, Modal, Note, Pill, Segmented, useAction, fmt } from '../ui.jsx';

// The lists NopeWarden suggests adding. The catalog is built in and checked, so nothing outside is
// contacted until Preview or Add is pressed. Preview downloads a list and says how many names it
// would add beyond what is already blocked, without turning anything on.
const GROUPS = { malware: 'Malware and scams', trackers: 'Trackers and spying', ads: 'Ads' };

export default function BrowseLists({ onClose, onAdded }) {
  const { data, reload } = useData('/api/dns/catalog');
  const [cat, setCat] = useState('malware');
  const [look, setLook] = useState({});
  const [run, busy] = useAction();
  const lists = (data?.lists || []).filter((l) => l.category === cat);
  const preview = async (l) => {
    setLook((x) => ({ ...x, [l.key]: { working: true } }));
    try { const r = await post('/api/dns/catalog/preview', { key: l.key }); setLook((x) => ({ ...x, [l.key]: r })); }
    catch (e) { setLook((x) => ({ ...x, [l.key]: { error: e.message } })); }
  };
  const add = async (l) => {
    if (await run(() => post('/api/dns/catalog/add', { key: l.key }), `${l.name} added. Downloading now.`)) { reload(); onAdded?.(); }
  };
  return (
    <Modal title="Browse lists" onClose={onClose} footer={<Button kind="primary" onClick={onClose}>Done</Button>}>
      <div className="stack">
        <Note tone="info">Each extra list can block something you want, so add only what you need. Your starting lists already cover most ads. These fill the gaps: scams, malware, spying and trackers that ordinary ad lists miss.</Note>
        <Segmented value={cat} onChange={setCat} options={(data?.categories || []).map((c) => ({ value: c.key, label: GROUPS[c.key] || c.name }))} />
        <div className="list">
          {lists.map((l) => {
            const p = look[l.key];
            return (
              <div className="item" key={l.key}>
                <div className="fill">
                  <div className="name">{l.name} {l.firebog && <Pill tone="good">Recommended by Firebog</Pill>} {l.added && <Pill>Added</Pill>}</div>
                  <div className="meta">{l.descr}</div>
                  <div className="meta">{l.size}. Source: <a href={l.source_url} target="_blank" rel="noopener noreferrer">{l.source}</a></div>
                  {l.warn && <div className="small" style={{ color: 'var(--color-status-warning)' }}>{l.warn}</div>}
                  {p?.working && <div className="small muted">Downloading it to take a look...</div>}
                  {p?.error && <div className="small errtext">{p.error}</div>}
                  {p?.names > 0 && <div className="small">{p.new > 0 ? <>Would add <b>{fmt.n(p.new)}</b> names you do not block now</> : <>Adds nothing new: you already block all of it</>} (the list has {fmt.n(p.names)}).</div>}
                </div>
                <div className="actions">
                  {!l.added && <Button small disabled={p?.working} onClick={() => preview(l)}>Preview</Button>}
                  {!l.added && <Button small kind="primary" disabled={busy} onClick={() => add(l)}>Add</Button>}
                </div>
              </div>
            );
          })}
          {data && !lists.length && <Empty>Nothing in this group.</Empty>}
        </div>
        {data?.sources?.length > 0 && (
          <p className="small muted">These lists come from: {data.sources.map((s, i) => <React.Fragment key={s.url}>{i > 0 && ', '}<a href={s.url} target="_blank" rel="noopener noreferrer">{s.name}</a></React.Fragment>)}. The picks follow the green ticks on <a href="https://firebog.net" target="_blank" rel="noopener noreferrer">firebog.net</a>, a collection of blocklists. You can still add any list by its web address with Add list.</p>
        )}
      </div>
    </Modal>
  );
}
