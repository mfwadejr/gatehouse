import React, { createContext, useContext, useEffect, useId, useMemo, useState, useCallback, useRef } from 'react';
import { HOW_PAGES } from './howpages.js';
import { get, post, refreshAll, useFailing, useData } from './api.js';
import { useAttention } from './attentionctx.js';

export const ICONS = {
  overview: 'M3 3h7v9H3zM14 3h7v5h-7zM14 12h7v9h-7zM3 16h7v5H3z',
  internet: 'M6.5 19a4.5 4.5 0 01-.4-8.98 6 6 0 0111.6-1.3A4.7 4.7 0 0117.5 19z',
  networks: 'M9 3h6v5H9zM12 8v3M5 11h14M5 11v3M19 11v3M2 14h6v6H2zM16 14h6v6h-6z',
  dns: 'M12 21a9 9 0 100-18 9 9 0 000 18zM3 12h18M12 3c3 3 3 15 0 18M12 3c-3 3-3 15 0 18',
  dhcp: 'M4 4h16v6H4zM4 14h16v6H4zM8 7h.01M8 17h.01',
  firewall: 'M3 5h18v14H3zM3 9.7h18M3 14.3h18M12 5v4.7M7.5 9.7v4.6M16.5 9.7v4.6M12 14.3V19',
  protection: 'M12 3l8 3v6c0 5-3.5 8-8 9-4.5-1-8-4-8-9V6zM8.5 12l2.5 2.5 4.5-5',
  threats: 'M2 12s4-7 10-7 10 7 10 7-4 7-10 7S2 12 2 12zM12 15a3 3 0 100-6 3 3 0 000 6z',
  services: 'M4 6h16M4 12h16M4 18h10M18 16v4M16 18h4',
  vpn: 'M6 11V8a6 6 0 1112 0v3M5 11h14v9H5zM12 15v2',
  devices: 'M3 5h14v10H3zM8 19h4M10 15v4M19 9h2v10h-2z',
  logs: 'M5 4h14v16H5zM9 9h6M9 13h6M9 17h3',
  diagnostics: 'M4 5h16v11H4zM8 20h8M12 16v4M8 9l2 2-2 2M12 13h4',
  settings: 'M4 7h10M18 7h2M4 17h2M10 17h10M14 5v4M6 15v4',
  updates: 'M12 4v11M7 11l5 5 5-5M5 20h14',
  check: 'M5 12l5 5 9-10',
  up: 'M12 19V5M5 12l7-7 7 7',
  down: 'M12 5v14M5 12l7 7 7-7',
  warn: 'M12 8v5M12 16.5h.01M10.3 3.9L2.4 18a2 2 0 001.7 3h15.8a2 2 0 001.7-3L13.7 3.9a2 2 0 00-3.4 0z',
  x: 'M6 6l12 12M18 6L6 18',
  plus: 'M12 5v14M5 12h14',
  trash: 'M4 7h16M10 11v6M14 11v6M6 7l1 13h10l1-13M9 7V4h6v3',
  edit: 'M4 20h4L19 9l-4-4L4 16zM13 7l4 4',
  refresh: 'M20 11a8 8 0 00-14-4M4 4v4h4M4 13a8 8 0 0014 4M20 20v-4h-4',
  routes: 'M5 5a2 2 0 100 4 2 2 0 000-4zM19 15a2 2 0 100 4 2 2 0 000-4zM7 7h6a4 4 0 014 4v2M12 17H9a4 4 0 01-4-4V9',
  search: 'M11 4a7 7 0 100 14 7 7 0 000-14zM21 21l-5-5',
  policies: 'M9 6h11M9 12h11M9 18h11M4.5 6h.01M4.5 12h.01M4.5 18h.01',
  sun: 'M12 8a4 4 0 100 8 4 4 0 000-8zM12 2v2M12 20v2M2 12h2M20 12h2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4',
  moon: 'M20 14.5A8 8 0 019.5 4a8 8 0 1010.5 10.5z',
  menu: 'M4 6h16M4 12h16M4 18h16',
  chevup: 'M6 15l6-6 6 6',
  chevdown: 'M6 9l6 6 6-6',
  logout: 'M9 21H5a2 2 0 01-2-2V5a2 2 0 012-2h4M16 17l5-5-5-5M21 12H9',
  logo: 'M12 3l8 3v6c0 5-3.5 8-8 9-4.5-1-8-4-8-9V6zM9 12h6',
};

export function Icon({ name, size = 18, d }) {
  return (
    <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d={d || ICONS[name]} />
    </svg>
  );
}

// enter: Enter in a text box of this card does what its one green button does. It is opt-in, so a
// card with a separate dangerous button (like "Update now") never fires it from an unrelated box.
// A link in one page can ask for a card in another page to be scrolled to and briefly highlighted when
// that page opens: setJump('disk-use') before navigating, jump="disk-use" on the card.
let pendingJump = '';
export const setJump = (id) => { pendingJump = id; };

// The one highlight for a place a link or a search result took you to. It stays at full strength
// until the first mouse move, click, key press or scroll after it has been on screen for 2 seconds,
// then fades over about a second. It always ends after 10 seconds. A new highlight replaces the old.
let endHighlight = null;
export function holdHighlight(el, cls) {
  if (!el) return;
  if (endHighlight) endHighlight(true);
  el.classList.add(cls);
  const events = ['mousemove', 'mousedown', 'keydown', 'wheel', 'touchstart', 'scroll'];
  let armed = false;
  let done = false;
  const timers = [];
  const finish = (now) => {
    if (done) return;
    done = true;
    timers.forEach(clearTimeout);
    events.forEach((e) => window.removeEventListener(e, onInput, true));
    if (endHighlight === finish) endHighlight = null;
    if (now) { el.classList.remove(cls, 'fading'); return; }
    el.classList.add('fading');
    setTimeout(() => el.classList.remove(cls, 'fading'), 1100);
  };
  const onInput = () => { if (armed) finish(false); };
  endHighlight = finish;
  timers.push(setTimeout(() => { armed = true; }, 2000));
  timers.push(setTimeout(() => finish(false), 10000));
  events.forEach((e) => window.addEventListener(e, onInput, true));
}

export function Card({ title, desc, actions, children, className = '', enter = false, jump = '' }) {
  const ref = useRef(null);
  useEffect(() => {
    if (!jump || pendingJump !== jump) return undefined;
    pendingJump = '';
    const el = ref.current;
    const t = setTimeout(() => {
      if (!el) return;
      el.scrollIntoView({ block: 'start', behavior: 'smooth' });
      holdHighlight(el, 'jumphit');
    }, 300);
    return () => clearTimeout(t);
  }, [jump]);
  return (
    <section className={`card ${className}`} ref={ref} onKeyDown={enter ? (e) => enterInScope(e, ref.current) : undefined}>
      {(title || actions) && (
        <div className="ch">
          <div>
            {title && <h2>{title}</h2>}
            {desc && <p className="desc">{desc}</p>}
          </div>
          {actions && <div className="actions">{actions}</div>}
        </div>
      )}
      {children}
    </section>
  );
}

const HELP_PAGES = ['overview', 'internet', 'networks', 'dns', 'dhcp', 'firewall', 'vpn', 'policies', 'review', 'devices', 'logs', 'protection', 'threats', 'diagnostics', 'updates', 'settings'];
// The page's technical chapter (docs/how), when one has been written.
function howPage() {
  const id = (window.location.hash.replace(/^#\/?/, '').split('?')[0] || 'overview').split('/')[0];
  return HOW_PAGES.includes(id) ? `${id}.html` : '';
}

// A small link from a setting to the exact section of its technical chapter that explains the value.
// It shows nothing until that chapter has been written, so no link ever opens an empty page.
export function HowLink({ page, section, children = 'Why this value?' }) {
  if (!HOW_PAGES.includes(page)) return null;
  return <a className="link small" href={`/help/how/${page}.html#${section}`} target="_blank" rel="noopener">{children}</a>;
}

// Where Help with this page points for the page that is open now.
export const helpHref = () => `/help/${helpPage()}`;

function helpPage() {
  const id = (window.location.hash.replace(/^#\/?/, '').split('?')[0] || 'overview').split('/')[0];
  return HELP_PAGES.includes(id) ? `${id}.html` : '';
}

// A page's content that is also one tab of a bigger page: with part set it drops the title and keeps the
// sentence and the buttons, so a page made of tabs shows one heading.
export function PageOrPart({ part, title, sub, actions, children }) {
  if (!part) return <Page title={title} sub={sub} actions={actions}>{children}</Page>;
  return (
    <>
      <div className="spread">
        <p className="sub" style={{ margin: 0 }}>{sub}</p>
        <div className="actions">{actions}</div>
      </div>
      {children}
    </>
  );
}

export function Page({ title, sub, actions, children }) {
  const stale = useFailing();
  return (
    <>
      <header className="head">
        <div>
          <h1>{title}</h1>
          {sub && <p className="sub">{sub}</p>}
        </div>
        <div className="actions">{actions}{howPage() && <a className="helplink small" href={`/help/how/${howPage()}`} target="_blank" rel="noopener">How it works</a>}</div>
      </header>
      {stale && (
        <div className="stalenote small" role="status">
          Some of what is shown here could not be refreshed just now, so it may be out of date. NopeWarden keeps trying.{' '}
          <button type="button" className="link" onClick={refreshAll}>Try again now</button>
        </div>
      )}
      {children}
    </>
  );
}

export function Button({ kind = '', small, icon, children, ...rest }) {
  return (
    <button type="button" className={`btn ${kind} ${small ? 'small' : ''}`} {...rest}>
      {icon && <Icon name={icon} size={16} />}
      {children}
    </button>
  );
}

export function Switch({ checked, onChange, label, disabled }) {
  return (
    <button type="button" role="switch" aria-checked={!!checked} aria-label={label} disabled={disabled}
      className="switch" onClick={() => onChange(!checked)} />
  );
}

export function ToggleRow({ title, desc, checked, onChange, disabled }) {
  return (
    <div className="toggle-row">
      <div>
        <div className="t">{title}</div>
        {desc && <div className="d">{desc}</div>}
      </div>
      <Switch checked={checked} onChange={onChange} label={title} disabled={disabled} />
    </div>
  );
}

// Long-list pattern: show the first n rows, with a button for the rest.
// A long list shown a page at a time, so the page keeps its height however many rows there are.
// Rows per page (10, 25 or 50) is remembered. The list goes back to page 1 when its length changes,
// and render gets each row's place in the whole list, not on the page.
const PER_PAGES = [10, 25, 50];
const readPer = (n) => { try { const v = Number(window.localStorage.getItem('nw.perpage')); if (PER_PAGES.includes(v)) return v; } catch { /* not remembered */ } return PER_PAGES.includes(n) ? n : 10; };
const pageNumbers = (page, pages) => {
  if (pages <= 7) return Array.from({ length: pages }, (_, i) => i);
  const out = [0];
  const lo = Math.max(1, page - 1), hi = Math.min(pages - 2, page + 1);
  if (lo > 1) out.push('gap-a');
  for (let i = lo; i <= hi; i++) out.push(i);
  if (hi < pages - 2) out.push('gap-b');
  out.push(pages - 1);
  return out;
};
export function Limited({ items, n = 10, render, noun = 'rows' }) {
  const [per, setPer] = useState(() => readPer(n));
  const [page, setPage] = useState(0);
  const total = items.length;
  useEffect(() => { setPage(0); }, [total]);
  const pages = Math.max(1, Math.ceil(total / per));
  const at = Math.min(page, pages - 1);
  const start = at * per;
  const choose = (v) => { setPer(v); setPage(0); try { window.localStorage.setItem('nw.perpage', String(v)); } catch { /* not remembered */ } };
  return (
    <>
      {items.slice(start, start + per).map((x, i) => render(x, start + i))}
      {total > PER_PAGES[0] && (
        <nav className="pager" aria-label={`Pages of ${noun}`}>
          <span className="small muted">{`Showing ${start + 1} to ${Math.min(start + per, total)} of ${total} ${noun}`}</span>
          <div className="pager-nav">
            <button type="button" className="btn small" disabled={at === 0} onClick={() => setPage(at - 1)}>Previous</button>
            {pageNumbers(at, pages).map((p) => (typeof p === 'string'
              ? <span key={p} className="pager-gap muted" aria-hidden="true">…</span>
              : <button key={p} type="button" className={`btn small pager-n ${p === at ? 'on' : ''}`} aria-current={p === at ? 'page' : undefined} aria-label={`Page ${p + 1} of ${pages}`} onClick={() => setPage(p)}>{p + 1}</button>))}
            <button type="button" className="btn small" disabled={at >= pages - 1} onClick={() => setPage(at + 1)}>Next</button>
          </div>
          <div className="inline"><span className="small muted">Rows per page</span><Segmented value={String(per)} onChange={(v) => choose(Number(v))} options={PER_PAGES.map((v) => ({ value: String(v), label: String(v) }))} /></div>
        </nav>
      )}
    </>
  );
}

export function Field({ label, hint, children }) {
  const id = useId();
  const child = React.isValidElement(children) && !children.props.id ? React.cloneElement(children, { id }) : children;
  return (
    <div className="field">
      {label && <label htmlFor={id}>{label}</label>}
      {child}
      {hint && <span className="hint">{hint}</span>}
    </div>
  );
}

// A text box always keeps its own look ("in"); a caller's class is added to it, never instead of it.
export const inClass = (extra) => ['in', ...String(extra || '').split(/\s+/).filter((c) => c && c !== 'in')].join(' ');

export function Input({ value, onChange, className, ...rest }) {
  return <input value={value ?? ''} onChange={(e) => onChange(e.target.value)} {...rest} className={inClass(className)} />;
}
// Keeps what is typed while it is being typed, so the box can be emptied and a new number entered.
// The value passed up is 0 for an empty box, as before.
export function NumberInput({ value, onChange, onBlur, className, ...rest }) {
  const [text, setText] = useState(null);
  const shown = text !== null && (text === '' ? 0 : Number(text)) === (value ?? 0) ? text : (value ?? '');
  return <input type="number" value={shown} onChange={(e) => { setText(e.target.value); onChange(e.target.value === '' ? 0 : Number(e.target.value)); }} onBlur={(e) => { setText(null); onBlur?.(e); }} {...rest} className={inClass(className)} />;
}
export { Select, TimeField, DateField, DateTimeField, DateRange } from './pickers.jsx';

export function Segmented({ value, onChange, options }) {
  return (
    <div className="seg" role="group">
      {options.map((o) => (
        <button key={o.value} type="button" disabled={o.disabled} className={value === o.value ? 'on' : ''} onClick={() => onChange(o.value)}>{o.label}</button>
      ))}
    </div>
  );
}

// A ticked list of the stages of something that takes a while (an install, a removal).
export function Steps({ steps, label = 'Progress' }) {
  const mark = { done: '✓', active: '●', pending: '○', failed: '✕' };
  return (
    <ol className="usteps" aria-label={label}>
      {steps.map((st) => (
        <li key={st.id} className={st.state}><span aria-hidden="true">{mark[st.state] || '○'}</span> {st.label}</li>
      ))}
    </ol>
  );
}

// A code of six digits typed into six boxes. It moves on by itself, takes a pasted code (or one a
// password manager fills in) across all six, shows the number keypad on a phone, and calls onComplete
// when the sixth digit arrives. A recovery code is not six digits, so unless `recovery` is false there
// is a link that swaps the boxes for one plain field.
export function CodeInput({ value, onChange, onComplete, autoFocus, recovery = true, invalid = false }) {
  const [alt, setAlt] = useState(false);
  const refs = useRef([]);
  const digits = String(value || '').replace(/\D/g, '').slice(0, 6);
  const put = (next, at) => {
    const code = next.slice(0, 6);
    onChange(code);
    const to = Math.min(at, 5);
    if (code.length < 6 && refs.current[to]) refs.current[to].focus();
    if (code.length === 6 && next !== digits && onComplete) onComplete(code);
  };
  const type = (i, raw) => {
    const d = raw.replace(/\D/g, '');
    if (!d) { put(digits.slice(0, i) + digits.slice(i + 1), i); return; }
    // One digit lands in its box; more than one (a paste, or a fill from a password manager) spreads out.
    put((digits.slice(0, i) + d + digits.slice(i + 1)).slice(0, 6), i + d.length);
  };
  const keys = (i, e) => {
    if (e.key === 'Backspace' && !digits[i] && i > 0) { e.preventDefault(); refs.current[i - 1]?.focus(); onChange(digits.slice(0, i - 1)); }
    else if (e.key === 'ArrowLeft' && i > 0) refs.current[i - 1]?.focus();
    else if (e.key === 'ArrowRight' && i < 5) refs.current[i + 1]?.focus();
  };
  const paste = (e) => {
    const d = (e.clipboardData?.getData('text') || '').replace(/\D/g, '');
    if (!d) return;
    e.preventDefault();
    put(d.slice(0, 6), d.length);
  };
  if (alt) {
    return (
      <div className="stack gap1">
        <Input className="codebox" value={value} onChange={onChange} autoComplete="one-time-code" autoFocus />
        <button type="button" className="link small leftalign" onClick={() => { onChange(''); setAlt(false); }}>Use the 6-digit code instead</button>
      </div>
    );
  }
  return (
    <div className="stack gap1">
      <div className="codeboxes" role="group" aria-label="6-digit code" onPaste={paste}>
        {[0, 1, 2, 3, 4, 5].map((i) => (
          <input key={i} ref={(el) => { refs.current[i] = el; }} className={`in codedigit ${invalid ? 'bad' : ''}`} value={digits[i] || ''} inputMode="numeric" pattern="[0-9]*"
            autoComplete={i === 0 ? 'one-time-code' : 'off'} autoFocus={autoFocus && i === 0} aria-label={`Digit ${i + 1} of 6`}
            onChange={(e) => type(i, e.target.value)} onKeyDown={(e) => keys(i, e)} onFocus={(e) => e.target.select()} />
        ))}
      </div>
      {recovery && <button type="button" className="link small leftalign" onClick={() => { onChange(''); setAlt(true); }}>Lost your phone? Use a recovery code</button>}
    </div>
  );
}

// A tab shows the same quiet dot as the left menu when something on it needs the person, in the same
// colour, so the dot in the menu leads to the tab that holds the reason.
const levelWords = { bad: 'Something is broken', warn: 'Needs you', info: 'A suggestion' };
export function Tabs({ value, onChange, tabs }) {
  const { byTab } = useAttention();
  const page = window.location.hash.replace(/^#\/?/, '').split('?')[0].split('/')[0];
  return (
    <div className="tabs" role="tablist">
      {tabs.map((t) => {
        const d = byTab[`${page}/${t.value}`];
        return (
          <button key={t.value} role="tab" aria-selected={value === t.value} className={`${value === t.value ? 'on' : ''} ${t.tone || ''}`.trim()} onClick={() => onChange(t.value)}>
            {t.label}
            {d && <span className={`navdot tabdot ${d.level}`} role="img" aria-label={`${levelWords[d.level]}: ${d.titles.join('. ')}`} title={d.titles.join('\n')} />}
          </button>
        );
      })}
    </div>
  );
}

export function Pill({ tone = '', children }) {
  return <span className={`pill ${tone}`}>{tone && <span className={`dot ${tone === 'good' ? '' : tone === 'warn' ? 'warn' : tone === 'info' ? 'info' : 'bad'}`} />}{children}</span>;
}

export function Note({ tone = '', title, children }) {
  return (
    <div className={`note ${tone}`} role={tone === 'bad' ? 'alert' : undefined}>
      {tone && <Icon name={tone === 'good' ? 'check' : tone === 'info' ? 'updates' : 'warn'} size={18} />}
      <div>
        {title && <strong>{title}</strong>}
        {children}
      </div>
    </div>
  );
}

export function Problems({ list }) {
  if (!list || !list.length) return null;
  return (
    <Note tone="bad" title={list.length > 1 ? 'Fix these first' : 'Fix this first'}>
      <ul>{list.map((p, i) => <li key={i}>{p}</li>)}</ul>
    </Note>
  );
}

export function Spark({ values = [], width = 88, height = 30, area = true, tone = '', fluid = false, ceil }) {
  const path = useMemo(() => {
    if (values.length < 2) return null;
    const max = ceil || Math.max(...values, 1), min = Math.min(...values, 0);
    const span = max - min || 1;
    const pts = values.map((v, i) => [(i / (values.length - 1)) * width, height - 2 - ((v - min) / span) * (height - 4)]);
    const line = pts.map((p, i) => `${i ? 'L' : 'M'}${p[0].toFixed(1)} ${p[1].toFixed(1)}`).join(' ');
    return { line, area: `${line} L${width} ${height} L0 ${height} Z` };
  }, [values, width, height, ceil]);
  const idle = !values.some((v) => v > 0);
  return (
    <svg className={`spark ${tone} ${fluid ? 'fluid' : ''} ${idle ? 'idle' : ''}`} {...(fluid ? {} : { width, height })} viewBox={`0 0 ${width} ${height}`} preserveAspectRatio={fluid ? 'none' : undefined} aria-hidden="true">
      <line className="gridline" x1="0" x2={width} y1={height - 0.5} y2={height - 0.5} />
      {path && area && <path className="area" d={path.area} />}
      {path && <path className="line" d={path.line} />}
    </svg>
  );
}

// A labelled chart: a scale on the left, time along the bottom, and a legend saying what the
// line is, so an empty or flat chart still reads as "nothing happened" rather than "broken".
// A span of seconds in the words people use ("30 min", "2 h").
const agoShort = (sec) => (sec < 90 ? `${Math.max(1, Math.round(sec))} s` : sec < 5400 ? `${Math.round(sec / 60)} min` : sec < 86400 * 2 ? `${Math.round(sec / 3600)} h` : `${Math.round(sec / 86400)} days`);

export function Trend({ values = [], unit = '', series = '', seconds = 60, height = 90, empty = 'Nothing in this period', dir = '' }) {
  const peak = Math.max(0, ...values);
  const top = peak === 0 ? 1 : peak < 10 ? Math.ceil(peak * 10) / 10 : Math.ceil(peak);
  const label = (n) => `${n % 1 ? n.toFixed(n < 1 ? 2 : 1) : n}${unit}`;
  return (
    <figure className={`trend-chart${dir ? ` tc-${dir}` : ''}`}>
      <div className="tc-body">
        <div className="tc-y" aria-hidden="true"><span>{label(top)}</span><span>{label(top / 2)}</span><span>0</span></div>
        <div className="tc-plot" style={{ height }}>
          <div className="tc-grid" aria-hidden="true"><i /><i /><i /></div>
          <Spark values={values} width={320} height={height} fluid ceil={top} />
          {peak === 0 && <span className="tc-empty">{empty}</span>}
        </div>
      </div>
      <div className="tc-x small muted" aria-hidden="true"><span>{agoShort(seconds)} ago</span><span>{agoShort(seconds / 2)}</span><span>now</span></div>
      {series && <figcaption className="tc-legend small muted"><span className="swatch" />{dir === 'down' ? '▼ ' : dir === 'up' ? '▲ ' : ''}{series}</figcaption>}
    </figure>
  );
}

export function Tile({ label, value, unit, foot, spark, tone }) {
  return (
    <div className="card tile">
      <span className="lbl">{label}</span>
      <div className="line">
        <div><span className="val">{value}</span>{unit && <span className="unit">{unit}</span>}</div>
        {spark && <Spark values={spark} tone={tone} />}
      </div>
      {foot && <span className="foot">{foot}</span>}
    </div>
  );
}

export function Bar({ pct, thin }) {
  return <div className={`bar ${thin ? 'thin' : ''}`} role="img" aria-label={`${Math.round(pct)} percent`}><i style={{ width: `${Math.min(100, Math.max(0, pct))}%` }} /></div>;
}

export function Empty({ children }) { return <div className="empty">{children}</div>; }
export function Loading() { return <div className="stack" aria-busy="true"><div className="skeleton" /><div className="skeleton" /></div>; }

// ---------- toasts ----------
const ToastCtx = createContext(() => {});
export const useToast = () => useContext(ToastCtx);
export function ToastHost({ children }) {
  const [items, setItems] = useState([]);
  // One message at a time: a new one replaces the old, so messages never pile up over the page.
  // A message can offer Undo for a few seconds (opts.undo).
  const push = useCallback((text, tone = '', opts = {}) => {
    const id = Math.random();
    setItems([{ id, text: liveSaid(text), tone, undo: opts.undo }]);
    setTimeout(() => setItems((x) => x.filter((i) => i.id !== id)), opts.undo ? 9000 : tone === 'bad' ? 8000 : 4000);
  }, []);
  const gone = (id) => setItems((x) => x.filter((t) => t.id !== id));
  return (
    <ToastCtx.Provider value={push}>
      {children}
      <DialogHost />
      <div className="toasts" role="status" aria-live="polite">
        {items.map((i) => (
          <div key={i.id} className={`toast ${i.tone}`} onClick={() => gone(i.id)} title="Click to dismiss">
            {i.text}
            {i.undo && <button type="button" className="link" style={{ marginLeft: 'var(--space-3)', fontWeight: 600 }} onClick={async (e) => { e.stopPropagation(); gone(i.id); try { await i.undo(); } catch (err) { push(err.message || 'Could not undo that.', 'bad'); } }}>Undo</button>}
          </div>
        ))}
      </div>
    </ToastCtx.Provider>
  );
}

// ---------- Enter key ----------
// Pressing Enter in a field, or anywhere on a dialog or step that has nothing focused, does what
// the green button does. A focused button, link or multi-line box keeps its own Enter.
export function enterToPrimary(e, root) {
  if (e.key !== 'Enter' || e.defaultPrevented || e.isComposing || e.shiftKey || !root) return;
  const t = e.target;
  const tag = t?.tagName;
  if (tag === 'BUTTON' || tag === 'A' || tag === 'TEXTAREA' || t?.closest?.('form')) return;
  if (tag === 'INPUT' && ['checkbox', 'radio'].includes(t.type)) return;
  const b = root.querySelector('.btn.primary:not([disabled])');
  if (b) { e.preventDefault(); b.click(); }
}

// Enter in a text box of a card or page (not in a dialog, which handles its own Enter) does what the
// card's one green button does. With no green button ready, or more than one, it does nothing, so a
// filter box or a half-filled form never fires something by accident.
export function enterInScope(e, root) {
  const t = e.target;
  if (e.key !== 'Enter' || e.defaultPrevented || e.isComposing || e.shiftKey || !root || t?.tagName !== 'INPUT') return;
  if (['checkbox', 'radio', 'search', 'file', 'button', 'submit'].includes(t.type) || t.dataset?.noenter != null) return;
  if (t.closest('.modal, [role="dialog"], form')) return;
  const ready = [...root.querySelectorAll('.btn.primary:not([disabled])')].filter((b) => !b.closest('.ch, .modal, [role="dialog"]'));
  if (ready.length !== 1) return;
  e.preventDefault();
  ready[0].click();
}

// A form whose Enter key submits it (see Button type="submit").
export function Form({ onSubmit, children, ...rest }) {
  return <form {...rest} onSubmit={(e) => { e.preventDefault(); onSubmit?.(e); }}>{children}</form>;
}

// ---------- modal ----------
export function Modal({ title, onClose, children, footer, wide }) {
  const ref = useRef(null);
  // The page behind a dialog refreshes itself and hands it a new onClose each time. The dialog must
  // not treat that as "opened again" (it would grab focus back from the field being typed in).
  const close = useRef(onClose);
  close.current = onClose;
  useEffect(() => {
    const prev = document.activeElement;
    const onKey = (e) => { if (e.key === 'Escape') close.current(); };
    document.addEventListener('keydown', onKey);
    ref.current?.querySelector('input,select,textarea,button')?.focus();
    return () => { document.removeEventListener('keydown', onKey); prev?.focus?.(); };
  }, []);
  return (
    <div className="overlay" role="dialog" aria-modal="true" aria-label={title}>
      <div className="scrim" onClick={onClose} />
      <div className={wide ? 'modal wide' : 'modal'} ref={ref} onKeyDown={(e) => enterToPrimary(e, ref.current)}>
        <h2>{title}</h2>
        {children}
        {footer && <div className="actions endalign">{footer}</div>}
      </div>
    </div>
  );
}

// ---------- confirm and notice dialogs ----------
// Used instead of the browser's grey pop-ups. They work from anywhere with `await confirmBox(text)`,
// which gives true or false, and `await noticeBox(text)`, which waits for OK. The first button is
// the safe one and has the focus, so a stray Enter never deletes anything.
let showDialog = null;
export function confirmBox(message, { title = 'Are you sure?', yes = 'Yes, do it', no = 'Cancel', danger = true } = {}) {
  if (!showDialog) return Promise.resolve(window.confirm(message));
  return new Promise((resolve) => showDialog({ kind: 'confirm', message, title, yes, no, danger, resolve }));
}
export function noticeBox(message, { title = 'Please note' } = {}) {
  if (!showDialog) { window.alert(message); return Promise.resolve(); }
  return new Promise((resolve) => showDialog({ kind: 'notice', message, title, resolve }));
}
function DialogHost() {
  const [d, setD] = useState(null);
  const queue = useRef([]);
  useEffect(() => {
    showDialog = (x) => setD((cur) => { if (cur) { queue.current.push(x); return cur; } return x; });
    return () => { showDialog = null; };
  }, []);
  if (!d) return null;
  const done = (v) => { d.resolve(v); const next = queue.current.shift(); setD(next || null); };
  return (
    <Modal title={d.title} onClose={() => done(false)}
      footer={d.kind === 'confirm'
        ? <><Button onClick={() => done(false)}>{d.no}</Button><Button kind={d.danger ? 'danger' : 'primary'} onClick={() => done(true)}>{d.yes}</Button></>
        : <Button kind="primary" onClick={() => done(true)}>OK</Button>}>
      {typeof d.message === 'string' ? String(d.message).split('\n').map((l, i) => <p key={i}>{l}</p>) : d.message}
    </Modal>
  );
}

// Runs an async action, shows its error as a toast, and tracks busy state.
// Saving something that goes live is applied straight away (see changes.jsx), so a message that
// still says "apply it" is turned into what actually happens.
export function liveSaid(text) {
  if (typeof text !== 'string' || !/\b(Apply it|Apply the firewall|Review and apply|review and apply)\b/.test(text)) return text;
  const head = text.split('.')[0];
  return `${head}. It goes live in a moment; if anything needs a look, it waits on the Review page.`;
}

// A long list that starts short. Shows the first few and a button for the rest, so a page does
// not run on for screens. children receives the items to draw.
export function Paged({ items, step = 15, children }) {
  const [count, setCount] = useState(step);
  const list = items || [];
  const left = list.length - count;
  return (
    <>
      {children(left > 0 ? list.slice(0, count) : list)}
      {left > 0 && (
        <div className="actions">
          <button type="button" className="btn" onClick={() => setCount((c) => c + step)}>Show {Math.min(step, left)} more ({left} left)</button>
        </div>
      )}
    </>
  );
}

// For a button that checks or fetches something and takes a moment: shows "working", then a green
// tick (or a red cross with the reason) next to the button, the same way an update shows its steps.
// run(fn, doneText) returns what fn returned, or undefined when it failed.
export function useCheck() {
  const [st, setSt] = useState({ phase: 'idle', msg: '' });
  const timer = useRef(null);
  useEffect(() => () => clearTimeout(timer.current), []);
  const go = useCallback(async (fn, workingText, doneText) => {
    clearTimeout(timer.current);
    setSt({ phase: 'working', msg: workingText });
    try {
      const r = await fn();
      if (r === false) { setSt({ phase: 'idle', msg: '' }); return r; }
      setSt({ phase: 'done', msg: typeof doneText === 'function' ? doneText(r) : doneText });
      timer.current = setTimeout(() => setSt({ phase: 'idle', msg: '' }), 20000);
      return r === undefined ? true : r;
    } catch (e) {
      setSt({ phase: 'failed', msg: e.message || 'Something went wrong.' });
      return undefined;
    }
  }, []);
  return [st, go];
}

export function CheckLine({ st }) {
  if (!st || st.phase === 'idle') return null;
  const mark = { working: '●', done: '✓', failed: '✕' }[st.phase];
  return <p className={`checkline ${st.phase}`} role="status" aria-live="polite"><span aria-hidden="true">{mark}</span> {st.msg}</p>;
}

export function useAction() {
  const toast = useToast();
  const [busy, setBusy] = useState(false);
  const run = useCallback(async (fn, okText) => {
    setBusy(true);
    try {
      const r = await fn();
      if (okText && r !== false) toast(liveSaid(okText));
      return r;
    } catch (e) { toast(e.message || 'Something went wrong.', 'bad'); return undefined; }
    finally { setBusy(false); }
  }, [toast]);
  return [run, busy];
}

export const fmt = {
  n: (v) => (v == null ? '–' : Number(v).toLocaleString()),
  d1: (v) => (v == null ? '–' : (Math.round(v * 10) / 10).toLocaleString()),
  ago: (ts) => {
    if (!ts) return 'never';
    const s = Math.max(0, Math.floor(Date.now() / 1000 - ts));
    if (s < 10) return 'now';
    if (s < 60) return `${s}s ago`;
    if (s < 3600) return `${Math.floor(s / 60)}m ago`;
    if (s < 86400) return `${Math.floor(s / 3600)}h ago`;
    return `${Math.floor(s / 86400)}d ago`;
  },
  time: (ts) => new Date(ts * 1000).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', second: '2-digit' }),
  dt: (ts) => new Date(ts * 1000).toLocaleString([], { dateStyle: 'medium', timeStyle: 'short' }),
};

// What to ask for before a serious action: the authenticator code when two-factor sign-in is on,
// the person's password when it is not. Routine changes ask for nothing (see useStepUp().everyday).
export function useStepUp() {
  const { data } = useData('/api/stepup');
  return data || { everyday: false, serious: 'password' };
}

export function stepReady(su, code, password) {
  return su.serious === 'code' ? (code || '').trim().length >= 6 : (password || '').length > 0;
}

export function StepUp({ su, code, setCode, password, setPassword, autoFocus }) {
  if (su.serious === 'code') {
    return <Field label="Code from your authenticator app"><CodeInput value={code} onChange={setCode} autoFocus={autoFocus} /></Field>;
  }
  return (
    <Field label="Your password" hint="Asked before serious changes. Turn on two-factor sign-in in Settings if you would rather use a code.">
      <Input type="password" value={password} onChange={setPassword} autoComplete="current-password" autoFocus={autoFocus} />
    </Field>
  );
}

// Both a password and, when two-factor is on, an authenticator code: asked every time, never remembered.
export function DangerStep({ su, code, setCode, pw, setPw }) {
  return (
    <>
      <Field label="Your password"><Input type="password" value={pw} onChange={setPw} autoComplete="current-password" autoFocus /></Field>
      {su.danger === 'both' && <Field label="Code from your authenticator app"><CodeInput value={code} onChange={setCode} /></Field>}
    </>
  );
}

// Delete something reversible at once and offer Undo, instead of asking "Are you sure?".
// remove() does the delete; restore() puts it back; refresh() reloads the page's list.
export function useUndoDelete() {
  const toast = useToast();
  return useCallback(async (what, remove, restore, refresh) => {
    // Some deletes only wait on the Review page. Undoing one of those cancels the waiting line, instead of
    // adding a second waiting change that puts the thing back.
    const lastLine = async () => { try { const s = await get('/api/staged'); return (s.items || []).at(-1)?.id || 0; } catch { return 0; } };
    const before = await lastLine();
    try { await remove(); } catch (e) { toast(e.message || 'Something went wrong.', 'bad'); return false; }
    const after = await lastLine();
    const staged = after && after !== before ? after : 0;
    refresh && refresh();
    toast(`${what} deleted.`, '', { undo: async () => {
      if (staged && (await lastLine()) === staged) await post('/api/staged/discard', { from: staged });
      else await restore();
      refresh && refresh();
      toast(`${what} is back.`);
    } });
    return true;
  }, [toast]);
}

// For things that cannot be put back once they are gone (a VPN with its keys, a backup file, a
// connection): the removal waits a few seconds with an Undo, then happens. Closing the page in that
// time cancels it, which is the safe way round.
export function useDelayedDelete(wait = 8) {
  const toast = useToast();
  return useCallback((what, remove, refresh, note = '') => {
    let cancelled = false;
    toast(`${what} will be removed in ${wait} seconds.${note ? ` ${note}` : ''}`, 'warn', { undo: async () => { cancelled = true; toast(`${what} was kept.`); } });
    setTimeout(async () => {
      if (cancelled) return;
      try { await remove(); } catch (e) { toast(e.message || 'Something went wrong.', 'bad'); return; }
      refresh && refresh();
      toast(`${what} removed.`);
    }, wait * 1000 - 500);
    return true;
  }, [toast, wait]);
}

// Shows what went wrong in one part of a screen and leaves the rest working. Without it, one part
// that cannot draw leaves a blank page.
export class Guard extends React.Component {
  constructor(p) { super(p); this.state = { err: null }; }
  static getDerivedStateFromError(err) { return { err }; }
  componentDidCatch(err) { try { console.error('Screen part failed:', err); } catch { /* nothing */ } }
  render() {
    if (!this.state.err) return this.props.children;
    return (
      <div className="note bad" role="alert" style={{ margin: 'var(--space-3) 0' }}>
        <div>
          <strong>{this.props.what ? `${this.props.what} could not be shown.` : 'This part of the screen could not be shown.'}</strong> The rest of NopeWarden is working. Reload the page; if it happens again, send this text to support: {String(this.state.err?.message || this.state.err).slice(0, 300)}
        </div>
      </div>
    );
  }
}

// usePasswordRules fetches the box's password rules and gives back a checker, so every place that asks
// for a new password shows the same rules the server enforces. problem(pw) is the first rule broken, or ''.
export function usePasswordRules() {
  const { data } = useData('/api/auth/password-rules');
  return useMemo(() => {
    const p = data?.policy || { min: 8, upper: false, lower: false, digit: false, symbol: false, common: true };
    const lines = (pw) => {
      const v = pw || '';
      const out = [{ ok: [...v].length >= p.min, text: `At least ${p.min} characters${v ? ` (${[...v].length} so far)` : ''}` }];
      if (p.upper) out.push({ ok: /\p{Lu}/u.test(v), text: 'A capital letter' });
      if (p.lower) out.push({ ok: /\p{Ll}/u.test(v), text: 'A small letter' });
      if (p.digit) out.push({ ok: /\p{Nd}/u.test(v), text: 'A number' });
      if (p.symbol) out.push({ ok: /[^\p{L}\p{Nd}]/u.test(v), text: 'A symbol such as ! or #' });
      return out;
    };
    const problem = (pw) => { const bad = lines(pw).find((l) => !l.ok); return bad ? bad.text : ''; };
    return { policy: p, text: data?.text || `at least ${p.min} characters`, lines, problem, ok: (pw) => !problem(pw) };
  }, [data]);
}

// PasswordRules shows the rules as a checklist that ticks off while the person types.
export function PasswordRules({ rules, pw }) {
  return (
    <ul className="small" style={{ listStyle: 'none', margin: 0, padding: 0 }} aria-live="polite">
      {rules.lines(pw).map((l) => (
        <li key={l.text} className={l.ok ? 'goodtext' : 'muted'}>{l.ok ? '\u2713' : '\u25CB'} {l.text}</li>
      ))}
      {rules.policy.common && <li className="muted">{'\u25CB'} Not one of the very common passwords</li>}
    </ul>
  );
}

// usePortNames gives back a function that turns a port name (enp0s20f0) into what the person
// called it, "T-Mobile gateway (enp0s20f0)", or the plain port name when it has no friendly name.
export function usePortNames() {
  const { data } = useData('/api/net/ports', { topics: ['net.status'], every: 30000 });
  return useMemo(() => {
    const m = {};
    (Array.isArray(data) ? data : []).forEach((p) => { if (p.label) m[p.name] = p.label; });
    const plain = (name) => (name && m[name] ? `${m[name]} (${name})` : name || '');
    // A VLAN port is named for the port it rides on and its number (enp4s0.2): say so in words.
    return (name) => {
      const v = !m[name] && /^(.+)\.(\d{1,4})$/.exec(name || '');
      return v ? `VLAN ${v[2]} on ${plain(v[1])}` : plain(name);
    };
  }, [data]);
}

// A connection and the port it uses share one name, so say it once: "T-Mobile (enp0s20f0)" when both
// are the same name, and "Name (port)" when they are not (a port with several connections).
export function connLabel(pn, w) {
  const p = pn(w.iface);
  return w.name && !p.startsWith(`${w.name} (`) ? `${w.name} (${p})` : p;
}

// Dots that count one, two, three, four and start again, to show something is still happening.
// The width is fixed so the text next to them does not move. With reduced motion they stay still.
export function Dots() {
  const [n, setN] = useState(1);
  const still = typeof window !== 'undefined' && window.matchMedia?.('(prefers-reduced-motion: reduce)').matches;
  useEffect(() => {
    if (still) return undefined;
    const t = setInterval(() => setN((x) => (x % 4) + 1), 450);
    return () => clearInterval(t);
  }, [still]);
  return <span className="dots" aria-hidden="true">{'.'.repeat(still ? 3 : n)}</span>;
}
