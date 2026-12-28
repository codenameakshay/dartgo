import './style.css';
import { kinds, rows, time, type Kind } from './facts';

export const $ = <T extends HTMLElement = HTMLElement>(s: string, el: ParentNode = document) => {
  const found = el.querySelector<T>(s);
  if (!found) throw new Error(`missing ${s}`);
  return found;
};
export const $$ = <T extends HTMLElement = HTMLElement>(s: string, el: ParentNode = document) => [
  ...el.querySelectorAll<T>(s),
];

const copyIcon =
  '<svg viewBox="0 0 20 20" width="18" height="18" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linejoin="round" aria-hidden="true"><rect x="7" y="7" width="10" height="10" rx="2"/><path d="M13 7V5a2 2 0 0 0-2-2H5a2 2 0 0 0-2 2v6a2 2 0 0 0 2 2h2"/></svg>';

function addCopy(el: HTMLElement) {
  const pre = $('pre', el);
  const target = pre.getAttribute('aria-label');
  const setLabel = (verb: string) => {
    label.textContent = verb;
    btn.setAttribute('aria-label', target ? `${verb} ${target}` : verb);
  };
  const btn = document.createElement('button');
  btn.type = 'button';
  btn.innerHTML = `${copyIcon}<span>Copy</span>`;
  const label = $('span', btn);
  setLabel('Copy');
  let timer = 0;
  btn.addEventListener('click', async () => {
    try {
      await navigator.clipboard.writeText(pre.textContent ?? '');
      setLabel('Copied');
    } catch {
      // No clipboard permission: select it so the visitor can copy by hand.
      getSelection()?.selectAllChildren(pre);
      setLabel('Selected');
    }
    clearTimeout(timer);
    timer = window.setTimeout(() => setLabel('Copy'), 1600);
  });
  el.append(btn);
}

const escText = (s: string) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');

/** <div data-bench="cold edit test"> becomes tabs plus a real table. */
function bench(el: HTMLElement) {
  const list = (el.dataset.bench ?? '').trim().split(/\s+/).filter((k): k is Kind => k in kinds);
  if (!list.length) return;
  const tabs = document.createElement('div');
  tabs.className = 'bench-tabs';
  tabs.setAttribute('role', 'group');
  tabs.setAttribute('aria-label', 'Benchmark');
  const out = document.createElement('div');
  out.className = 'bench-scroll';
  const show = (k: Kind) => {
    $$('button', tabs).forEach((b) => b.setAttribute('aria-pressed', String(b.dataset.k === k)));
    const r = rows(k);
    const max = Math.max(0, ...r.flatMap((x) => [x.stock, x.dartgo])) || 1;
    out.innerHTML = `<table><caption>${escText(kinds[k].note)}</caption><thead><tr><th scope="col">Project</th><th scope="col">${escText(kinds[k].stock)}</th><th scope="col">${escText(kinds[k].dartgo)}</th><th scope="col">Speed-up</th></tr></thead><tbody>${r
      .map(
        (x) =>
          `<tr style="--s:${x.stock / max};--d:${x.dartgo / max}"><th scope="row">${escText(x.name)}</th><td>${time(x.stock)}</td><td class="mine">${time(x.dartgo)}</td><td>${x.ratio}</td></tr>`,
      )
      .join('')}</tbody></table>`;
  };
  for (const k of list) {
    const b = document.createElement('button');
    b.type = 'button';
    b.dataset.k = k;
    b.textContent = kinds[k].label;
    b.addEventListener('click', () => show(k));
    tabs.append(b);
  }
  el.classList.add('bench');
  el.append(tabs, out);
  show(list[0]);
}

export function initPage() {
  $$('.snippet').forEach(addCopy);
  $$('[data-bench]').forEach(bench);
}
