import * as THREE from 'three';
import { RoomEnvironment } from 'three/addons/environments/RoomEnvironment.js';

export const still = matchMedia('(prefers-reduced-motion: reduce)').matches;
export const clamp = (v: number, a = 0, b = 1) => Math.min(b, Math.max(a, v));
export const lerp = THREE.MathUtils.lerp;
export const damp = THREE.MathUtils.damp;
/** Repeatable random numbers, so a layout looks the same on every load. */
export function rng(seed: number) {
  return () => {
    seed = (seed + 0x6d2b79f5) | 0;
    let t = Math.imul(seed ^ (seed >>> 15), 1 | seed);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

export interface Stage {
  scene: THREE.Scene;
  camera: THREE.PerspectiveCamera;
  renderer: THREE.WebGLRenderer;
  /** Pointer in -1..1, eased. Stays 0,0 on touch and with reduced motion. */
  pointer: THREE.Vector2;
  size: { w: number; h: number };
  render: () => void;
}

/**
 * Starts a scene on `canvas` and draws only while it is on screen.
 * Returns null without WebGL; pages keep all their content in HTML for that case.
 */
export function createStage(
  canvas: HTMLCanvasElement,
  opts: { fov?: number; env?: number; exposure?: number; shadows?: boolean },
  build: (s: Stage) => { frame: (dt: number, t: number) => void; resize?: (w: number, h: number) => void; restore?: () => void },
): Stage | null {
  let renderer: THREE.WebGLRenderer;
  const scene = new THREE.Scene();
  const setEnv = () => {
    const prev = scene.environment;
    const room = new RoomEnvironment();
    const pm = new THREE.PMREMGenerator(renderer);
    try {
      scene.environment = pm.fromScene(room, 0.04).texture;
      scene.environmentIntensity = opts.env ?? 0.5;
    } finally {
      pm.dispose();
      room.dispose();
    }
    prev?.dispose();
  };
  try {
    renderer = new THREE.WebGLRenderer({ canvas, antialias: true, alpha: true, powerPreference: 'high-performance' });
    renderer.toneMapping = THREE.NeutralToneMapping;
    renderer.toneMappingExposure = opts.exposure ?? 1;
    renderer.shadowMap.enabled = opts.shadows ?? true;
    renderer.shadowMap.type = THREE.PCFShadowMap;
    setEnv();
  } catch {
    document.documentElement.classList.add('no-webgl');
    return null;
  }

  let lost = false;
  const camera = new THREE.PerspectiveCamera(opts.fov ?? 30, 1, 0.1, 200);
  const render = () => {
    if (!lost) renderer.render(scene, camera);
  };
  const stage: Stage = { scene, camera, renderer, pointer: new THREE.Vector2(), size: { w: 1, h: 1 }, render };
  const { frame, resize, restore } = build(stage);

  const target = new THREE.Vector2();
  if (!still && matchMedia('(hover: hover)').matches) {
    addEventListener('pointermove', (e) =>
      target.set((e.clientX / innerWidth) * 2 - 1, 1 - (e.clientY / innerHeight) * 2),
    );
  }

  const fit = () => {
    const w = canvas.clientWidth || 1;
    const h = canvas.clientHeight || 1;
    stage.size.w = w;
    stage.size.h = h;
    renderer.setPixelRatio(Math.min(devicePixelRatio, w < 700 ? 2 : 1.75));
    renderer.setSize(w, h, false);
    camera.aspect = w / h;
    resize?.(w, h);
    camera.updateProjectionMatrix();
  };
  new ResizeObserver(() => {
    fit();
    render();
  }).observe(canvas);
  fit();
  frame(0, 0);
  render();

  let raf = 0;
  let last = 0;
  let t = 0;
  let onScreen = true;
  const tick = (now: number) => {
    raf = requestAnimationFrame(tick);
    const dt = Math.min(0.1, last ? (now - last) / 1000 : 1 / 60);
    last = now;
    t += dt;
    stage.pointer.x = damp(stage.pointer.x, target.x, 4, dt);
    stage.pointer.y = damp(stage.pointer.y, target.y, 4, dt);
    frame(dt, t);
    renderer.render(scene, camera);
  };
  const sync = () => {
    cancelAnimationFrame(raf);
    last = 0;
    if (!still && onScreen && !document.hidden && !lost) raf = requestAnimationFrame(tick);
  };
  new IntersectionObserver((es) => {
    onScreen = es[es.length - 1].isIntersecting;
    sync();
  }).observe(canvas);
  document.addEventListener('visibilitychange', sync);
  canvas.addEventListener('webglcontextlost', (e) => {
    e.preventDefault();
    lost = true;
    sync();
    document.documentElement.classList.add('webgl-lost');
  });
  canvas.addEventListener('webglcontextrestored', () => {
    document.documentElement.classList.remove('webgl-lost');
    lost = false;
    setEnv();
    renderer.shadowMap.needsUpdate = true;
    restore?.();
    fit();
    frame(0, t);
    render();
    sync();
  });
  return stage;
}

/** A canvas-backed texture. Call `redraw` after changing what `draw` depends on. */
export function canvasTexture(
  w: number,
  h: number,
  draw: (c: CanvasRenderingContext2D, w: number, h: number) => void,
) {
  const canvas = document.createElement('canvas');
  canvas.width = w;
  canvas.height = h;
  const c = canvas.getContext('2d')!;
  const texture = new THREE.CanvasTexture(canvas);
  texture.colorSpace = THREE.SRGBColorSpace;
  texture.anisotropy = 8;
  const redraw = () => {
    c.clearRect(0, 0, w, h);
    draw(c, w, h);
    texture.needsUpdate = true;
  };
  redraw();
  return { texture, redraw };
}

/** Redraw canvas text once its web font has arrived. */
export const onFont = (font: string, cb: () => void) =>
  document.fonts.load(font).then(cb, () => undefined);

export function sun(scene: THREE.Scene, pos: [number, number, number], intensity = 2.5, span = 10, color = 0xffffff) {
  const l = new THREE.DirectionalLight(color, intensity);
  l.position.set(...pos);
  l.castShadow = true;
  l.shadow.mapSize.set(2048, 2048);
  l.shadow.camera.left = l.shadow.camera.bottom = -span;
  l.shadow.camera.right = l.shadow.camera.top = span;
  l.shadow.camera.far = 80;
  l.shadow.radius = 5;
  l.shadow.normalBias = 0.03;
  scene.add(l, l.target);
  return l;
}
