import React from 'react';
import { get } from './api.js';
import { confirmBox, noticeBox } from './ui.jsx';

// Asks before a network is removed, and says in plain words everything that goes with it, so
// nothing is left behind and nothing disappears without the person knowing: the network's name in
// bold, how many devices are on it, then one bullet for each thing that happens.
// url is the removal summary of the network; lead is the fallback first line; name is the network's name.
const h = React.createElement;

export async function confirmRemoval(url, lead, { zoneRemoval = false, name = '' } = {}) {
  let imp = null;
  try { imp = await get(url); } catch { /* the summary is a courtesy; the question is still asked */ }
  if (imp?.refuse) { await noticeBox(imp.refuse, { title: 'This network cannot be removed yet' }); return false; }
  const bullets = [];
  if (imp) {
    (imp.scopes || []).forEach((s) => bullets.push(`The address range ${s.range ? `${s.range}` : s.subnet} (${s.name}) is removed.`));
    if (imp.remove_zone && imp.zone) bullets.push(`The firewall network "${imp.zone}" is removed.`);
    if (imp.rules > 0) bullets.push(`${imp.rules} exception rule${imp.rules === 1 ? '' : 's'} that mention it ${imp.rules === 1 ? 'is' : 'are'} removed.`);
    if (imp.blocks?.length) bullets.push(`These blocks no longer include it: ${imp.blocks.join(', ')}.`);
    if (imp.kept) bullets.push(imp.kept);
    if (zoneRemoval && !imp.management && imp.other_ports?.length) bullets.push(`${imp.other_ports.join(', ')} keeps its address but is no longer part of any firewall network.`);
    if (zoneRemoval && imp.management) bullets.push('This network can manage NopeWarden, so its address range stays and devices on it keep working.');
  }
  const shown = imp?.name || name;
  const devices = imp?.devices || 0;
  const online = imp?.devices_online || 0;
  const body = h('div', { className: 'removal' },
    shown ? h('p', null, 'Remove ', h('b', null, shown), '?') : h('p', null, lead),
    devices > 0
      ? h('p', null, `${devices} device${devices === 1 ? '' : 's'} ${devices === 1 ? 'is' : 'are'} on it${online ? ` (${online} online now)` : ''} and will lose their connection.`)
      : h('p', null, 'No devices are using it right now.'),
    bullets.length ? h('p', null, 'This will happen:') : null,
    bullets.length ? h('ul', { className: 'removalbullets' }, bullets.map((b, i) => h('li', { key: i }, b))) : null);
  return confirmBox(body, { title: 'Remove this network?', yes: 'Remove' });
}
