import React from 'react';
import { useData } from './api.js';
import { Button, Modal, Note, useToast } from './ui.jsx';

// Connections that cannot be reached from outside (shared carrier address, or another router in
// front). The Internet page marks each one with a small badge that opens NatModal; the short form
// beside forwards and UPnP is one note naming every affected connection.
export function useNat() {
  const { data } = useData('/api/internet/nat', { topics: ['net.status'], every: 30000 });
  const bad = (data?.links || []).filter((l) => l.blocked);
  return { bad, byName: Object.fromEntries(bad.map((l) => [l.name, l])) };
}

export function NatBadge({ link, onClick }) {
  return <button type="button" className="pillbtn warn" onClick={onClick} title="Connections from outside cannot reach this one. Click to see why and what to do.">{link.class === 'cgnat' ? 'Shared provider address' : 'Behind another router'}</button>;
}

export function NatModal({ link: l, onClose }) {
  const toast = useToast();
  const copy = async (text) => {
    try { await navigator.clipboard.writeText(text); toast('Copied.'); } catch { toast('Could not copy. Select the text and copy it.', 'bad'); }
  };
  return (
    <Modal title={l.title} onClose={onClose} footer={<Button onClick={onClose}>Close</Button>}>
      <div className="stack">
        <span>{l.text}</span>
        {l.options?.length > 0 && <><strong>What you can do</strong><ul className="notes">{l.options.map((o, i) => <li key={i}>{o}</li>)}</ul></>}
        {l.forwards?.length > 0 && (
          <>
            <strong>Ports to open on the other router</strong>
            <ul className="notes">{l.forwards.map((f, i) => <li key={i}>{f.text}</li>)}</ul>
            <div><Button small onClick={() => copy(l.forwards.map((f) => f.text).join('\n'))}>Copy this list</Button></div>
          </>
        )}
      </div>
    </Modal>
  );
}

// One short note for forwards and UPnP, naming every affected connection.
export default function NatNotice() {
  const { bad } = useNat();
  if (!bad.length) return null;
  const names = bad.map((l) => `${l.name} (${l.class === 'cgnat' ? 'shared provider address' : 'behind another router'})`).join(', ');
  return (
    <Note tone="warn" title="Connections from outside cannot reach some of your connections">
      <span>Forwards and UPnP will not work from outside on: {names}. </span>
      <a href="#/internet">See the badge on the Internet page</a>
    </Note>
  );
}
