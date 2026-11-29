import React from 'react';
import { Pill } from './ui.jsx';

// What the Overview tile and the Settings Hardware card both say about temperatures and fans. The
// words (Operational, Degraded, Failed, "running at 51 %", the cooling tag) are written once, on the
// server, and drawn here: the two screens cannot word a fan differently, and neither shows an rpm,
// because the speed a board reports can be off by a factor.

export const toUnit = (c, unit) => (unit === 'F' ? Math.round((c * 9) / 5 + 32) : Math.round(c));
export const fmtTemp = (c, unit) => `${toUnit(c, unit)} °${unit === 'F' ? 'F' : 'C'}`;
export const TEMP_TONE = { ok: 'good', warm: 'warn', hot: 'bad' };
export const TEMP_WORD = { ok: 'Fine', warm: 'Warm', hot: 'Hot' };

// The word for a fan in its state colour.
export function FanWord({ fan }) {
  const cls = { good: 'fw-good', warn: 'fw-warn', bad: 'fw-bad' }[fan.tone] || 'fw-good';
  return <span className={`fanword ${cls}`}>{fan.word}</span>;
}

export function FanPill({ fan }) {
  return <Pill tone={fan.tone}>{fan.word}</Pill>;
}

// "Processor 30 °C, 3 of 3 fans operational".
export function coolingLine(hw) {
  const cpu = (hw?.temps || []).find((t) => t.kind === 'cpu');
  const fans = hw?.has_fans ? hw.fans || [] : [];
  const parts = [];
  if (cpu) parts.push(`Processor ${fmtTemp(cpu.c, hw.unit)}`);
  if (fans.length) {
    const ok = fans.filter((f) => f.state === 'operational').length;
    parts.push(`${ok} of ${fans.length} fan${fans.length === 1 ? '' : 's'} operational`);
  }
  if (cpu && (cpu.state === 'warm' || cpu.state === 'hot')) parts.push('running warm');
  return parts.join(', ');
}
