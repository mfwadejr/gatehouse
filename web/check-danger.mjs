// A button that deletes, removes or erases something must be red (kind="danger"), everywhere, so a
// destructive action always looks the same. This reads every <Button> in the pages and fails on one
// whose label starts with Delete, Remove, Erase, Forget or Revoke and is not red. Buttons that only
// drop unsaved edits or reset a view (Discard, Clear filters, Cancel) are deliberately not covered.
import { readFileSync, readdirSync, statSync } from 'node:fs';
import { join } from 'node:path';

const words = /^\W*(Delete|Remove|Erase|Forget|Revoke)\b/i;
const files = [];
const walk = (d) => { for (const n of readdirSync(d)) { const p = join(d, n); if (statSync(p).isDirectory()) walk(p); else if (p.endsWith('.jsx')) files.push(p); } };
walk('src');

const bad = [];
for (const f of files) {
  const s = readFileSync(f, 'utf8');
  let i = 0;
  for (;;) {
    const a = s.indexOf('<Button', i);
    if (a < 0) break;
    const b = s.indexOf('</Button>', a);
    if (b < 0) break;
    const seg = s.slice(a, b);
    let k = seg.length - 1;
    while (k > 0 && !(seg[k] === '>' && seg[k - 1] !== '=')) k--;
    const label = seg.slice(k + 1).trim().replace(/^\{?[`'"]?/, '');
    const attrs = seg.slice(0, k);
    if (words.test(label) && !/kind=("danger"|'danger'|\{[^}]*danger)/.test(attrs)) {
      bad.push(`${f}:${s.slice(0, a).split('\n').length}: ${label.slice(0, 40)}`);
    }
    i = b;
  }
}
if (bad.length) { console.error(`buttons that delete or remove but are not red (add kind="danger"):\n  ${bad.join('\n  ')}`); process.exit(1); }
console.log(`danger check ok (${files.length} files)`);
