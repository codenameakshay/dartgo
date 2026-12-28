import * as THREE from 'three';
import { $, $$, initPage } from './page';
import { kinds, projects, rows, tick, time, type Kind } from './facts';
import { canvasTexture, clamp, createStage, damp, lerp, onFont, rng, still, sun } from './stage';

initPage();

const L = 21; // start to finish
const LANE = 1.25;
const W = LANE * 9;
const X0 = -6.2; // the lane names sit before the start line
const X1 = L + 5.4; // finish times sit after the finish line
const heats: Kind[] = ['cold', 'edit', 'test', 'format'];
const names = projects.map((p) => p.name);

let kind: Kind = 'cold';
let clock = -1; // race seconds; negative while waiting for the start
let speed = 1;
let slowest = 1;
let finished = new Set<string>();

const output = $('.clock output');
const pace = $('.clock span');

function runner(color: number) {
  const g = new THREE.Group();
  const mat = new THREE.MeshPhysicalMaterial({ color, roughness: 0.35, clearcoat: 0.6 });
  const dark = new THREE.MeshStandardMaterial({ color: 0x071a52, roughness: 0.4 });
  const body = new THREE.Mesh(new THREE.CapsuleGeometry(0.3, 0.42, 8, 24), mat);
  body.position.y = 0.88;
  const eye = new THREE.SphereGeometry(0.05, 12, 12);
  for (const z of [-0.11, 0.11]) {
    const e = new THREE.Mesh(eye, dark);
    e.position.set(0.27, 0.2, z);
    body.add(e);
  }
  const legs = [-0.13, 0.13].map((z) => {
    const hip = new THREE.Group();
    hip.position.set(0, 0.52, z);
    const leg = new THREE.Mesh(new THREE.CapsuleGeometry(0.075, 0.26, 4, 10), mat);
    leg.position.y = -0.2;
    const shoe = new THREE.Mesh(new THREE.SphereGeometry(0.12, 14, 10), dark);
    shoe.scale.set(1.5, 0.75, 1);
    shoe.position.set(0.06, -0.42, 0);
    hip.add(leg, shoe);
    return hip;
  });
  g.add(body, ...legs);
  g.traverse((o) => ((o as THREE.Mesh).isMesh ? (o.castShadow = true) : 0));
  return { g, body, legs };
}

const laneZ = (i: number) => (i - 4) * LANE;

createStage($<HTMLCanvasElement>('.hero canvas'), { fov: 24, env: 0.55 }, ({ scene, camera, pointer, render }) => {
  sun(scene, [-9, 16, 9], 2.4, 18);
  const PX = 118;
  const { texture, redraw } = canvasTexture(Math.round((X1 - X0) * PX), Math.round(W * PX), (c, w, h) => {
    const x = (u: number) => (u - X0) * PX;
    c.fillStyle = '#1450e6';
    c.fillRect(0, 0, w, h);
    c.fillStyle = '#fff';
    for (let i = 0; i <= 9; i++) c.fillRect(0, i * LANE * PX - 4, w, 8);
    c.fillRect(x(0) - 8, 0, 16, h);
    const q = 0.21 * PX;
    for (let col = 0; col < 3; col++)
      for (let r = 0; r * q < h; r++) if ((r + col) % 2) c.fillRect(x(L) + col * q, r * q, q, q);
    c.textBaseline = 'middle';
    const byName = new Map(rows(kind).map((r) => [r.name, r]));
    names.forEach((n, i) => {
      const y = (i + 0.54) * LANE * PX;
      c.font = `800 ${0.56 * PX}px Anybody`;
      c.textAlign = 'right';
      c.fillStyle = byName.has(n) ? '#fff' : '#dce7ff';
      c.fillText(n, x(-1), y, 5 * PX);
      c.textAlign = 'left';
      const r = byName.get(n);
      c.font = `800 ${0.5 * PX}px Anybody`;
      if (!r) {
        c.fillText('no tests', x(L + 1), y);
        return;
      }
      if (finished.has(`d${n}`)) {
        c.fillStyle = '#ffd60a';
        c.fillText(time(r.dartgo), x(L + 1), y, 1.65 * PX);
      }
      if (finished.has(`s${n}`)) {
        c.fillStyle = '#fff';
        c.fillText(time(r.stock), x(L + 2.85), y, 2 * PX);
      }
    });
  });
  const track = new THREE.Mesh(
    new THREE.PlaneGeometry(X1 - X0, W),
    new THREE.MeshStandardMaterial({ map: texture, roughness: 0.9, envMapIntensity: 0.3 }),
  );
  track.rotation.x = -Math.PI / 2;
  track.position.set((X0 + X1) / 2, 0, 0);
  track.receiveShadow = true;
  scene.add(track);
  // The running surface carries on past both edges and down under the controls.
  const surface = new THREE.MeshStandardMaterial({ color: 0x1450e6, roughness: 0.9, envMapIntensity: 0.3 });
  const line = new THREE.MeshStandardMaterial({ color: 0xffffff, roughness: 0.9, envMapIntensity: 0.6 });
  const slab = (x: number, z: number, w: number, d: number, m: THREE.Material, y = -0.02) => {
    const s = new THREE.Mesh(new THREE.PlaneGeometry(w, d), m);
    s.rotation.x = -Math.PI / 2;
    s.position.set(x, y, z);
    s.receiveShadow = true;
    scene.add(s);
    return s;
  };
  slab((X0 + X1) / 2, 20 - W / 2, 120, 40, surface);
  // Seen from behind in portrait, the surface goes on to the left as well.
  const left = slab((X0 + X1) / 2, -20 - W / 2, 120, 40, surface);
  for (let i = 0; i <= 9; i++) slab((X0 + X1) / 2, i * LANE - W / 2, 120, 0.068, line, -0.01);
  onFont('800 60px Anybody', () => {
    redraw();
    if (still) render();
  });

  const rand = rng(4);
  const runners = names.flatMap((name, i) =>
    (['d', 's'] as const).map((side) => {
      const r = runner(side === 'd' ? 0xffd60a : 0xffffff);
      r.g.position.z = laneZ(i) + (side === 'd' ? 0.28 : -0.28);
      scene.add(r.g);
      return { ...r, name, side, id: side + name, phase: rand() * 6, x: 0, rest: 0.6 + rand() * 0.3 };
    }),
  );
  let times = new Map<string, number>();
  let portrait = false;
  const look = new THREE.Vector3();

  const updateRunners = (dt: number, t: number) => {
    if (clock < slowest && !still) clock = Math.min(slowest, clock + dt * speed);
    output.textContent = tick(clock, slowest);
    let dirty = false;
    for (const r of runners) {
      if (!r.g.visible) continue;
      const T = times.get(r.id)!;
      const k = clamp(clock / T);
      const done = clock >= T;
      if (done && !finished.has(r.id)) {
        finished.add(r.id);
        dirty = true;
      }
      // Finishers jog on past the line, then bounce on the spot next to their time.
      const goal = done ? L - r.rest : L * k - r.rest * k;
      r.x = still ? goal : done ? damp(r.x, goal, 6, dt) : goal;
      const running = clock > 0 && !done;
      const rate = running ? 13 : 5;
      const swing = still ? 0 : running ? Math.sin(t * rate + r.phase) : 0;
      r.legs[0].rotation.z = swing * 0.95;
      r.legs[1].rotation.z = -swing * 0.95;
      const hop = still ? 0 : running ? Math.abs(Math.cos(t * rate + r.phase)) * 0.12 : done ? Math.abs(Math.sin(t * 5 + r.phase)) * (r.side === 'd' ? 0.32 : 0.05) : Math.abs(Math.sin(t * 6 + r.phase)) * 0.05;
      r.body.rotation.z = still ? 0 : damp(r.body.rotation.z, running ? -0.24 : 0, 8, dt);
      r.g.position.set(r.x - 0.5, hop, r.g.position.z);
    }
    if (dirty) redraw();
  };

  const start = (k: Kind) => {
    kind = k;
    const r = rows(k);
    times = new Map(r.flatMap((x) => [[`d${x.name}`, x.dartgo], [`s${x.name}`, x.stock]] as [string, number][]));
    slowest = Math.max(0.001, ...times.values());
    speed = slowest / 9; // every heat takes about nine seconds to watch
    finished = new Set();
    clock = -0.9 * speed;
    if (still) {
      clock = slowest;
      finished = new Set(times.keys());
    }
    runners.forEach((q) => {
      q.g.visible = times.has(q.id);
      q.x = 0;
      q.body.rotation.z = 0;
      q.legs[0].rotation.z = 0;
      q.legs[1].rotation.z = 0;
    });
    output.textContent = tick(clock, slowest);
    pace.textContent = still
      ? 'final times'
      : speed >= 1
        ? `shown ${speed.toFixed(0)}× faster than real time`
        : `shown ${(1 / speed).toFixed(1)}× slower than real time`;
    $$('.heats button').forEach((b) => b.setAttribute('aria-pressed', String(b.dataset.k === k)));
    redraw();
    updateRunners(0, 0);
    if (still) render();
  };
  $('.heats').append(
    ...heats.map((k) => {
      const b = document.createElement('button');
      b.type = 'button';
      b.dataset.k = k;
      b.textContent = kinds[k].label;
      b.addEventListener('click', () => start(k));
      return b;
    }),
  );
  $('.go').addEventListener('click', () => start(kind));
  start('cold');

  return {
    restore: redraw,
    resize(w, h) {
      portrait = matchMedia('(max-width: 900px)').matches;
      left.visible = portrait;
      if (!portrait) {
        camera.fov = 24;
        const need = (X1 - X0) / (2 * Math.tan(THREE.MathUtils.degToRad(12)) * (w / h));
        // Account for the front lane being closer to the camera so finish times stay inside the frame.
        const d = Math.max(need * 1.03 + 6, 26);
        const cx = (X0 + X1) / 2;
        camera.position.set(cx, d * 0.6, d * 0.8);
        look.set(cx, 0, -d * 0.105);
      } else {
        // Portrait: the runners head up the screen.
        camera.fov = 30;
        const d = Math.max((W * 1.08) / (2 * Math.tan(THREE.MathUtils.degToRad(15)) * (w / h)), (X1 - X0) * 2.02);
        look.set((X0 + X1) / 2 - 0.4, 0, 0);
        camera.position.set(look.x - d * 0.4, d * 0.91, 0);
      }
      camera.lookAt(look);
      camera.userData.base = camera.position.clone();
    },
    frame(dt, t) {
      updateRunners(dt, t);
      const b: THREE.Vector3 | undefined = camera.userData.base;
      if (b && !portrait) {
        camera.position.x = lerp(b.x, b.x + 1.2, pointer.x);
        camera.position.y = b.y + pointer.y * 0.7;
        camera.lookAt(look);
      }
    },
  };
});
