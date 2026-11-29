import React, { useState } from 'react';
import { del, post, put, useData } from '../api.js';
import { PauseMenu } from '../policykit.jsx';
import { Button, Card, Field, Input, Modal, Note, PageOrPart, Pill, Segmented, Select, TimeField, ToggleRow, useAction , useDelayedDelete } from '../ui.jsx';

// Profiles: a name for a kind of person or device (Kids, Guests, Smart home, Work) with how much to
// filter, safe search, hours when the internet is off, and a Pause button. Devices join a profile on
// the Devices page.

const DAYS = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'];
const LEVELS = [
  { value: 'off', label: 'Off' },
  { value: 'basic', label: 'Basic' },
  { value: 'enhanced', label: 'Enhanced' },
  { value: 'custom', label: 'Custom' },
];
const levelText = {
  off: 'No filtering.',
  basic: 'Blocks ads, trackers, malware and phishing.',
  enhanced: 'Also blocks adult content and gambling.',
  custom: 'Blocks the categories you pick.',
};

export function pauseChoices() {
  return [{ m: 30, t: '30 minutes' }, { m: 60, t: '1 hour' }, { m: 120, t: '2 hours' }, { m: -1, t: 'Until I resume' }];
}

export function whenText(until) {
  if (!until || until * 1000 < Date.now()) return '';
  if (until * 1000 - Date.now() > 5 * 365 * 864e5) return 'Paused until you resume';
  return `Paused until ${new Date(until * 1000).toLocaleTimeString([], { hour: 'numeric', minute: '2-digit' })}`;
}

function Editor({ init, data, onClose, onSaved }) {
  const [p, setP] = useState(init);
  const [run, busy] = useAction();
  const { data: allLists } = useData('/api/dns/lists');
  const own = (allLists || []).filter((l) => !String(l.name).startsWith('Category: '));
  const [more, setMore] = useState((init.lists || []).length > 0);
  const set = (k, v) => setP((x) => ({ ...x, [k]: v }));
  const setH = (k, v) => set('hours', { ...p.hours, [k]: v });
  const toggleDay = (d) => setH('days', p.hours.days.includes(d) ? p.hours.days.filter((x) => x !== d) : [...p.hours.days, d].sort());
  const toggleCat = (k) => set('categories', p.categories.includes(k) ? p.categories.filter((x) => x !== k) : [...p.categories, k]);
  const save = async () => {
    const body = { id: p.id, name: p.name, description: p.description || '', preset: p.preset || '', level: p.level, categories: p.categories, lists: p.lists, safe_search: p.safe_search, hours: p.hours };
    const r = await run(() => put('/api/profiles', body), 'Profile saved.');
    if (r) { onSaved(); onClose(); }
  };
  return (
    <Modal title={p.id ? `Edit ${init.name}` : 'New profile'} onClose={onClose}
      footer={<><Button onClick={onClose}>Cancel</Button><Button kind="primary" onClick={save} disabled={busy || !p.name.trim()}>Save</Button></>}>
      <div className="stack">
        <Field label="Name" hint="For example Kids, Guests, Smart home."><Input value={p.name} onChange={(v) => set('name', v)} /></Field>
        <Field label="How much to filter" hint={levelText[p.level]}>
          <Segmented value={p.level} onChange={(v) => set('level', v)} options={LEVELS} />
        </Field>
        {p.level === 'custom' && (
          <div className="stack">
            {data.categories.map((c) => (
              <ToggleRow key={c.key} title={c.name} desc={c.descr} checked={p.categories.includes(c.key)} onChange={() => toggleCat(c.key)} />
            ))}
          </div>
        )}
        {p.level !== 'off' && own.length > 0 && (
          <div className="stack">
            <Button small onClick={() => setMore(!more)}>{more ? 'Hide advanced' : 'Advanced: pick block lists'}</Button>
            {more && (
              <>
                <span className="small muted">Block lists from the DNS page, Blocking tab. A list ticked here applies to this profile as well as the level above.</span>
                {own.map((l) => (
                  <ToggleRow key={l.id} title={l.name} desc={`${l.entries ? `${l.entries.toLocaleString()} names` : 'Not downloaded yet'}`} checked={(p.lists || []).includes(l.id)}
                    onChange={(v) => set('lists', v ? [...(p.lists || []), l.id] : (p.lists || []).filter((x) => x !== l.id))} />
                ))}
              </>
            )}
          </div>
        )}
        <ToggleRow title="Safe search" desc="Makes Google, Bing, DuckDuckGo and YouTube hide adult results. It works for browsers that use NopeWarden for DNS (turn on Forced DNS for devices that do not)." checked={p.safe_search} onChange={(v) => set('safe_search', v)} />
        <ToggleRow title="Internet off at set hours" desc="For example a bedtime. Devices keep their local network, but cannot reach the internet." checked={p.hours.on} onChange={(v) => setH('on', v)} />
        {p.hours.on && (
          <div className="stack">
            <div className="row" style={{ gap: 'var(--space-1-5)', flexWrap: 'wrap' }}>
              {DAYS.map((d, i) => <Button key={d} small kind={p.hours.days.includes(i) ? 'primary' : ''} onClick={() => toggleDay(i)}>{d}</Button>)}
            </div>
            <div className="formgrid">
              <Field label="Off from"><TimeField value={p.hours.from} onChange={(v) => setH('from', v)} /></Field>
              <Field label="Back on at"><TimeField value={p.hours.to} onChange={(v) => setH('to', v)} /></Field>
            </div>
            <span className="small muted">If the second time is earlier, the window runs past midnight and belongs to the day it starts on.</span>
          </div>
        )}
      </div>
    </Modal>
  );
}

// Filtering per network: a network can carry a profile. Devices on it that have no profile of their
// own use it, so "Guests get Enhanced filtering and safe search" is one choice.
function PerNetwork({ profiles }) {
  const { data, reload } = useData('/api/netfilters');
  const [run] = useAction();
  if (!data || data.length === 0) return null;
  const set = (zone, v) => run(async () => { await put('/api/netfilters', { zone, group_id: Number(v) }); reload(); }, 'Saved.');
  return (
    <Card title="Filtering per network" desc="Choose a profile for a whole network. Devices on it that have a profile of their own keep theirs.">
      <div className="list">
        {data.map((n) => (
          <div className="item" key={n.zone}>
            <div className="name">{n.zone}</div>
            <div style={{ minWidth: '14rem' }}><Select value={String(n.group_id)} onChange={(v) => set(n.zone, v)} options={[{ value: '0', label: 'No profile (each device uses its own)' }, ...profiles.map((p) => ({ value: String(p.id), label: `${p.name}: ${LEVELS.find((l) => l.value === p.level)?.label} filtering${p.safe_search ? ', safe search' : ''}${p.hours.on ? `, off ${p.hours.from}-${p.hours.to}` : ''}` }))]} /></div>
          </div>
        ))}
      </div>
    </Card>
  );
}

export default function Profiles({ part, onShowDevices }) {
  const delayedDelete = useDelayedDelete();
  const { data, reload } = useData('/api/profiles', { every: 15000 });
  const [edit, setEdit] = useState(null);
  const [run] = useAction();
  if (!data) return <PageOrPart part={part} title="Profiles"><Card title="Profiles"><span className="muted">Loading…</span></Card></PageOrPart>;
  const blank = { id: 0, name: '', description: '', preset: '', level: 'basic', categories: [], lists: [], safe_search: false, hours: { on: false, days: [0, 1, 2, 3, 4, 5, 6], from: '21:00', to: '07:00' } };
  const fromPreset = (s) => ({ ...blank, name: s.name, preset: s.key, level: s.level, categories: s.categories || [], safe_search: s.safe_search, hours: s.hours.on ? s.hours : blank.hours });
  const have = new Set(data.profiles.map((x) => x.preset));
  const pause = (id, minutes, text) => run(async () => { await post(`/api/profiles/${id}/pause`, { minutes }); reload(); }, text);
  const remove = (x) => delayedDelete(`The profile ${x.name}`, () => del(`/api/profiles/${x.id}`), reload, 'Its devices go back to the Default profile.');
  return (
    <PageOrPart part={part} title="Profiles" sub="Group people and devices by what they should be able to do, then give each group a filtering level, safe search and off-hours.">
      <div className="stack">
        {data.profiles.map((x) => (
          <Card key={x.id} title={x.name} desc={x.description || levelText[x.level]}
            actions={<><PauseMenu until={x.paused_until} name={x.name} onPause={(m) => pause(x.id, m, m === 0 ? `${x.name} resumed.` : `${x.name} paused.`)} /><Button small onClick={() => setEdit({ ...x, hours: { ...x.hours } })}>Edit</Button>{x.name !== 'Default' && x.name !== 'Trusted' && <Button small kind="danger" onClick={() => remove(x)}>Delete</Button>}</>}>
            <div className="row" style={{ gap: 'var(--space-2)', flexWrap: 'wrap' }}>
              <a href={`#/devices?profile=${encodeURIComponent(x.name)}`} title="Show these devices" style={{ textDecoration: 'none' }} onClick={onShowDevices ? (e) => { e.preventDefault(); onShowDevices(x.name); } : undefined}><Pill>{x.devices} device{x.devices === 1 ? '' : 's'}</Pill></a>
              <Pill tone={x.level === 'off' ? '' : 'good'}>{x.level === 'custom' ? `Custom filtering, ${x.categories.length} categor${x.categories.length === 1 ? 'y' : 'ies'}` : `${LEVELS.find((l) => l.value === x.level)?.label} filtering`}{x.lists?.length ? ` + ${x.lists.length} list${x.lists.length === 1 ? '' : 's'}` : ''}</Pill>
              {x.safe_search && <Pill tone="good">Safe search</Pill>}
              {x.hours.on && <Pill>Off {x.hours.from}–{x.hours.to}</Pill>}
              {x.off_now && <Pill tone="warn">{whenText(x.paused_until) || 'Internet off now'}</Pill>}
            </div>
          </Card>
        ))}
        <PerNetwork profiles={data.profiles} />
        <Card title="Add a profile" desc="Start from a preset, then change anything.">
          <div className="row" style={{ gap: 'var(--space-2)', flexWrap: 'wrap' }}>
            {data.presets.filter((s) => !have.has(s.key)).map((s) => <Button key={s.key} onClick={() => setEdit(fromPreset(s))} title={s.descr}>{s.name}</Button>)}
            <Button kind="primary" onClick={() => setEdit(blank)}>Blank profile</Button>
          </div>
        </Card>
        <Note title="Good to know">Put a device in a profile on the Devices tab. To use a collection of devices in firewall rules instead, see <a href="#/firewall/groups">Firewall, Device groups</a>. Category lists download the first time you use them, so a new category can take a minute to start working. Filtering works through NopeWarden's DNS, so a device that uses its own DNS or an encrypted-DNS setting can skip it; Forced DNS and the DoH option under Firewall close that gap.</Note>
      </div>
      {edit && <Editor init={edit} data={data} onClose={() => setEdit(null)} onSaved={reload} />}
    </PageOrPart>
  );
}

