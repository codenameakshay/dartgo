export interface Pair { stock: number; dartgo: number }
export interface Project {
  name: string;
  cold: Pair;
  edit: Pair;
  format: Pair;
  test: Pair | null;
  testWarm: Pair | null;
}
/** Benchmark medians, put in by vite.config.ts. */
declare const __PROJECTS__: Project[];
export const projects = __PROJECTS__;

export type Kind = 'cold' | 'edit' | 'test' | 'testWarm' | 'format';
export const kinds: Record<Kind, { label: string; stock: string; dartgo: string; note: string }> = {
  cold: { label: 'Analyze in CI', stock: 'flutter analyze', dartgo: 'dartgo analyze', note: 'Nothing cached. One cold flutter run per project; dartgo is the median of five.' },
  edit: { label: 'Analyze after an edit', stock: 'flutter analyze', dartgo: 'dartgo analyze', note: 'One new comment line in the largest file of lib/, with both tools warm.' },
  test: { label: 'Test, first run', stock: 'flutter test', dartgo: 'dartgo test', note: 'A fresh checkout, one run per tool. gallery is slower with dartgo; wonderous has no tests.' },
  testWarm: { label: 'Test, repeat runs', stock: 'flutter test', dartgo: 'dartgo test', note: 'Median of runs two and three. wonderous has no tests.' },
  format: { label: 'Format', stock: 'dart format', dartgo: 'dartgo format', note: 'Median of five runs with the format cache off.' },
};

/** 17.68 -> "17.7 s", 0.1079 -> "108 ms" */
export const time = (s: number) => (s < 1 ? `${Math.round(s * 1000)} ms` : `${s.toFixed(1)} s`);

/** A running clock in the unit its final time will use. */
export function tick(now: number, total: number): string {
  const v = Math.min(Math.max(0, now), total);
  return total < 1 ? `${Math.round(v * 1000)} ms` : `${v.toFixed(1)} s`;
}
function ratio(p: Pair): string {
  const r = p.stock / p.dartgo;
  return `${r >= 10 ? r.toFixed(0) : r.toFixed(r < 2 ? 2 : 1)}×`;
}
export function rows(kind: Kind) {
  return projects.flatMap((p) => {
    const v = p[kind];
    return v ? [{ name: p.name, stock: v.stock, dartgo: v.dartgo, ratio: ratio(v), slower: v.dartgo > v.stock }] : [];
  });
}
