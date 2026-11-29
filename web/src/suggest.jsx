import React, { useEffect, useMemo, useRef, useState } from 'react';
import { Input } from './ui.jsx';

// A text box that offers matching devices, networks and places as you type, and still takes anything
// typed by hand. Picking a device fills in its address, so a spelling difference cannot make the search
// miss. Used by Find traffic. Items are { label, note, value, group }.

export function SuggestInput({ value, onChange, items, placeholder, max = 8, ...rest }) {
  const [open, setOpen] = useState(false);
  const [at, setAt] = useState(-1);
  const box = useRef(null);
  const shown = useMemo(() => {
    const q = (value || '').trim().toLowerCase();
    const hit = (it) => !q || `${it.label} ${it.note || ''} ${it.value}`.toLowerCase().includes(q);
    const out = [];
    ['Networks', 'Devices'].forEach((g) => {
      const list = items.filter((it) => it.group === g && hit(it));
      out.push(...list.slice(0, g === 'Devices' ? max : 20));
    });
    return out;
  }, [items, value, max]);
  useEffect(() => {
    if (!open) return undefined;
    const away = (e) => { if (box.current && !box.current.contains(e.target)) setOpen(false); };
    document.addEventListener('mousedown', away);
    return () => document.removeEventListener('mousedown', away);
  }, [open]);
  const pick = (it) => { onChange(it.value); setOpen(false); setAt(-1); };
  const key = (e) => {
    if (e.key === 'Escape') { setOpen(false); return; }
    if (!open && (e.key === 'ArrowDown' || e.key === 'ArrowUp')) { setOpen(true); return; }
    if (!open || !shown.length) return;
    if (e.key === 'ArrowDown') { e.preventDefault(); setAt((at + 1) % shown.length); }
    else if (e.key === 'ArrowUp') { e.preventDefault(); setAt((at - 1 + shown.length) % shown.length); }
    else if (e.key === 'Enter' && at >= 0) { e.preventDefault(); pick(shown[at]); }
  };
  return (
    <div className="suggest" ref={box}>
      <Input value={value} onChange={(v) => { onChange(v); setOpen(true); setAt(-1); }} onFocus={() => setOpen(true)} onKeyDown={key}
        placeholder={placeholder} autoComplete="off" role="combobox" aria-expanded={open} aria-autocomplete="list" {...rest} />
      {open && shown.length > 0 && (
        <ul className="suggestlist" role="listbox">
          {shown.map((it, i) => (
            <li key={`${it.group}${it.value}${it.label}`} role="option" aria-selected={i === at} className={i === at ? 'on' : ''}
              onMouseDown={(e) => { e.preventDefault(); pick(it); }} onMouseEnter={() => setAt(i)}>
              <span>{it.label}</span>{it.note && <span className="muted mono small">{it.note}</span>}
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
