// GitHub の草を星に見立てた流星群。画面に入ると、はじめはぽつぽつと、
// ひと呼吸おいて一斉に流星が降り、通った日の星が灯る。
import { days, start } from '@params';

const sky = document.getElementById('contributions');
const canvas = sky.querySelector('canvas');
const tip = sky.querySelector('.contributions__tip');
const ctx = canvas.getContext('2d');
const calm = matchMedia('(prefers-reduced-motion: reduce)').matches;

const style = getComputedStyle(sky);
const EDGE = parseFloat(style.getPropertyValue('--edge')); // 左右へはみ出した幅
const TINTS = [[158, 188, 255], [170, 200, 255], [214, 228, 255], [255, 200, 140]]; // 濃さ 1〜4 の色
const SIZES = [1.3, 2.2, 3.3, 4.8]; // 濃さ 1〜4 のにじみの直径（1 日のマスを 1 とする）
const WHITE = [255, 255, 255];
const TRACE = 420; // なぞった跡が消えるまでのミリ秒

const clamp = (v, min = 0, max = 1) => Math.min(max, Math.max(min, v));
const mix = (a, b, t) => a.map((v, i) => v + (b[i] - v) * clamp(t));
const between = (min, max) => min + Math.random() * (max - min);

// 日曜始まりの週を左から並べる。日付は時差の影響を受けないよう UTC で数える
const first = new Date(`${start}T00:00:00Z`);
const stars = days.map(([count, level], i) => {
  const date = new Date(first);
  date.setUTCDate(date.getUTCDate() + i);
  const index = i + first.getUTCDay();
  return {
    count, level, date,
    week: Math.floor(index / 7),
    row: index % 7,
    shiftX: between(-0.15, 0.15), // マスから少しずらして星空らしくする
    shiftY: between(-0.15, 0.15),
    phase: between(0, 7),
    lit: undefined, // 灯った時刻
    hit: undefined, // 最後に光が触れた時刻
  };
});
const weeks = stars.at(-1).week + 1;

// 星は点像。中心は白く飽和し、裾に色が残る
const sprites = TINTS.map((tint, i) => {
  const size = 96;
  const sprite = document.createElement('canvas');
  sprite.width = sprite.height = size;
  const c = sprite.getContext('2d');
  const image = c.createImageData(size, size);
  for (let y = 0; y < size; y++) {
    for (let x = 0; x < size; x++) {
      const r = Math.hypot(x + 0.5 - size / 2, y + 0.5 - size / 2) / (size / 2);
      const core = Math.exp(-((r / (0.06 + i * 0.004)) ** 2));
      const halo = (0.12 + 0.035 * i) * Math.exp(-r * 6.5) + 0.03 * Math.max(0, 1 - r) ** 3;
      const white = clamp(core * 1.4);
      const at = (y * size + x) * 4;
      for (let k = 0; k < 3; k++) image.data[at + k] = tint[k] + (255 - tint[k]) * white;
      image.data[at + 3] = clamp(core * 1.3 + halo * 2.2) * 255;
    }
  }
  c.putImageData(image, 0, 0);
  return sprite;
});

let width, height, cell, left, top, columns, months;
let visible = []; // 画面の幅に収まる日
let shower; // { from, end, meteors, origin, litAt }
let done = false; // 流星群が降り終えたか
let train; // 火球のあとに残る痕
let trace = []; // なぞった跡

const layout = () => {
  const ratio = Math.min(devicePixelRatio || 1, 2);
  width = sky.clientWidth;
  height = sky.clientHeight;
  canvas.width = width * ratio;
  canvas.height = height * ratio;
  ctx.setTransform(ratio, 0, 0, ratio, 0, 0);

  columns = Math.min(weeks, width < 600 ? 26 : 53); // 狭い画面では直近の半年
  cell = (width - EDGE * 2) / columns;
  left = EDGE + cell / 2;
  top = height - 40 - cell * 6.5;
  const firstWeek = weeks - columns;
  visible = stars.filter((s) => s.week >= firstWeek);
  months = [];
  for (const s of visible) {
    s.x = left + (s.week - firstWeek + s.shiftX) * cell;
    s.y = top + (s.row + s.shiftY) * cell;

    // 月の名前は、その月の最初の日曜を含む週に合わせる
    const x = EDGE + (s.week - firstWeek) * cell;
    if (s.row !== 0 || s.date.getUTCDate() > 7 || x - (months.at(-1)?.x ?? -Infinity) < 36 || x > width - EDGE - 28) continue;
    months.push({ x, name: `${s.date.getUTCMonth() + 1}月` });
  }
};

// 流星は右上の一点（放射点）から広がる。それぞれが草の一帯を受け持つ
const createShower = (now) => {
  const middle = top + cell * 3;
  const origin = { x: Math.max(width * 1.12, width * 0.5 + height * 1.3), y: -height * 0.9 };
  const count = Math.max(13, Math.round(width / 50));
  const begin = left - cell;
  const gap = (columns * cell + cell) / count;

  const few = Math.max(3, Math.round(count * 0.2)); // 静かに降る数
  const burst = few * 850 + 500; // 一斉に降り始める時刻
  const surge = 1100; // 降り続く長さ

  const order = Array.from({ length: count }, (_, i) => i);
  for (let i = count - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1));
    [order[i], order[j]] = [order[j], order[i]];
  }
  const near = [];
  order.forEach((band, i) => {
    const late = (i - few) / (count - few);
    const fireball = i === few + Math.floor((count - few) * 0.6);
    const x = begin + (band + 0.5) * gap;
    const angle = Math.atan2(middle - origin.y, x - origin.x);
    const distance = (y) => (y - origin.y) / Math.sin(angle);
    near[band] = {
      x, angle, fireball,
      at: i < few ? i * 850 + between(0, 260) : burst + surge * late ** 0.8 + between(0, 90),
      from: distance(between(0.1, 0.75) * top),
      to: distance(top + cell * between(7, 8.5)),
      speed: fireball ? 0.62 : between(0.75, 1.1),
      power: fireball ? 1.9 : 0.55 + Math.random() ** 2 * 0.75,
      phase: between(0, 7),
    };
  });
  // 草に触れず遠くを流れる、かすかな流星
  const far = Array.from({ length: Math.round(12 + width / 40) }, (_, i) => {
    const x = between(-0.1, 1) * width;
    const y = between(0.15, 0.9) * top;
    const from = Math.hypot(x - origin.x, y - origin.y);
    return {
      angle: Math.atan2(y - origin.y, x - origin.x),
      at: i < 2 ? 500 + i * 1500 : burst - 150 + (Math.random() + Math.random()) / 2 * (surge + 700),
      from,
      to: from + between(50, 170),
      speed: between(0.55, 0.9),
      power: 0.22 + Math.random() ** 2 * 0.5,
      phase: between(0, 7),
    };
  });

  return {
    from: now + 250,
    end: burst + surge + 1500,
    origin,
    meteors: [...near, ...far],
    litAt: ({ x, y }) => {
      const across = origin.x + (x - origin.x) * (middle - origin.y) / (y - origin.y);
      const band = clamp(Math.floor((across - begin) / gap), 0, count - 1);
      const m = near[band];
      const reach = Math.max(0, Math.hypot(x - origin.x, y - origin.y) - m.from) / m.speed;
      return m.at + reach + 110 + Math.abs(across - m.x) * 9;
    },
  };
};

// 道のりの 7 割あたりで最も明るくなり、燃え尽きる。火球は終わり際に強く光る
const brightness = (u, { fireball, phase }) => {
  if (u <= 0 || u >= 1) return 0;
  const p = u / 0.72;
  const base = (p * Math.exp(1 - p)) ** 1.5 * Math.min(1, (1 - u) / 0.16) ** 0.8;
  const flicker = 0.8 + 0.2 * Math.sin(u * 23 + phase) * Math.sin(u * 41 + phase * 2);
  const flare = fireball ? 0.9 * Math.exp(-(((u - 0.8) / 0.022) ** 2)) + 0.35 * Math.exp(-(((u - 0.63) / 0.016) ** 2)) : 0;
  return base * flicker + flare;
};

// 淡い緑から白へ、消え際はわずかに赤い
const HUES = [[0, [120, 205, 190]], [0.45, [176, 238, 216]], [0.72, [255, 255, 250]], [0.9, [255, 232, 205]], [1, [255, 170, 130]]];
const hue = (u) => {
  const i = Math.max(1, HUES.findIndex(([at]) => u <= at));
  const [[a, from], [b, to]] = [HUES[i - 1], HUES[i]];
  return mix(from, to, (u - a) / (b - a));
};

// 光る塊を動かすのではなく、通った場所がその場で光って消えていくように描く
const drawMeteor = (m, origin, t, now) => {
  const length = m.to - m.from;
  const span = length / m.speed;
  const keep = m.fireball ? 210 : 75 + m.power * 60; // 残像の長さ
  if (t < 0 || t > span + keep * 5) return;

  const x = origin.x + Math.cos(m.angle) * m.from;
  const y = origin.y + Math.sin(m.angle) * m.from;
  const head = Math.min(1, t / span);
  if (m.fireball && head === 1) train ??= { x, y, angle: m.angle, length, phase: m.phase, at: now };
  const tail = Math.max(0, (t - keep * 5) / span);
  if (head - tail < 0.004) return;

  const steps = 36;
  const points = Array.from({ length: steps + 1 }, (_, i) => {
    const u = tail + (head - tail) * i / steps;
    const light = brightness(u, m) * Math.exp(-(t - u * span) / keep) * m.power;
    const color = hue(u);
    return { u, light, glow: color.map(Math.round), core: mix(color, WHITE, light * 0.45).map(Math.round) };
  });
  ctx.save();
  ctx.translate(x, y);
  ctx.rotate(m.angle);
  // 外側の淡いにじみから細い芯へ重ねる
  for (const [spread, alpha] of [[4.4, 0.018], [3.5, 0.025], [2.7, 0.04], [2, 0.07], [1.5, 0.14], [1, 1]]) {
    const half = (light) => clamp(0.3 + light * 0.62, 0.32, m.fireball ? 1.3 : 1.05) * spread;
    const gradient = ctx.createLinearGradient(tail * length, 0, head * length, 0);
    points.forEach(({ light, glow, core }, i) => {
      gradient.addColorStop(i / steps, `rgba(${spread === 1 ? core : glow},${clamp(light * alpha * 1.25).toFixed(3)})`);
    });
    ctx.fillStyle = gradient;
    ctx.beginPath();
    for (const { u, light } of points) ctx.lineTo(u * length, -half(light));
    ctx.arc(head * length, 0, half(points[steps].light), -Math.PI / 2, Math.PI / 2);
    for (const { u, light } of points.toReversed()) ctx.lineTo(u * length, half(light));
    ctx.fill();
  }
  ctx.restore();
};

// 火球の痕は、上空の風でゆがみながら薄れる
const drawTrain = (now) => {
  const life = 4200;
  if (!train || now - train.at >= life) return;
  const { x, y, angle, length, phase, at } = train;
  const age = (now - at) / 1000;
  const fade = (1 - (now - at) / life) ** 2;
  const steps = 26;
  const point = (i) => [length * i / steps, (Math.sin(i / 5 + phase) + 0.5 * Math.sin(i / 2.4 + phase * 2)) * age * 1.6];
  ctx.strokeStyle = '#a9e2d2';
  ctx.save();
  ctx.translate(x, y);
  ctx.rotate(angle);
  for (let i = 1; i <= steps; i++) {
    for (const [w, alpha] of [[1.2 + age * 0.7, 0.3], [4 + age * 2.6, 0.09]]) {
      ctx.globalAlpha = alpha * fade * Math.sin(Math.PI * (i / steps) ** 1.5) ** 2;
      ctx.lineWidth = w;
      ctx.beginPath();
      ctx.moveTo(...point(i - 1));
      ctx.lineTo(...point(i));
      ctx.stroke();
    }
  }
  ctx.restore();
};

const drawTrace = (now) => {
  trace = trace.filter(({ at }) => now - at < TRACE);
  for (const [w, alpha, color] of [[9, 0.07, '#8fb8ff'], [4, 0.14, '#a9e2d2'], [1.7, 0.8, '#f2f7ff']]) {
    ctx.strokeStyle = color;
    for (let i = 1; i < trace.length; i++) {
      if (trace[i].first) continue;
      const fade = 1 - (now - trace[i].at) / TRACE;
      ctx.globalAlpha = fade ** 2.4 * alpha;
      ctx.lineWidth = Math.max(0.3, fade * w);
      ctx.beginPath();
      ctx.moveTo(trace[i - 1].x, trace[i - 1].y);
      ctx.lineTo(trace[i].x, trace[i].y);
      ctx.stroke();
    }
  }
  ctx.globalAlpha = 1;
};

const drawMonths = () => {
  ctx.fillStyle = style.color;
  ctx.font = `13px ${style.fontFamily}`;
  for (const { x, name } of months) ctx.fillText(name, x, top + cell * 6.5 + 22);
};

const drawStars = (now) => {
  for (const s of visible) {
    if (!s.level || s.lit === undefined) {
      ctx.globalAlpha = s.level ? 0.4 : 0.24;
      ctx.fillStyle = '#9fb2dc';
      ctx.beginPath();
      ctx.arc(s.x, s.y, 0.8, 0, Math.PI * 2);
      ctx.fill();
      continue;
    }
    // じわりと灯り、明るい余韻から落ち着く。瞬きは大気のゆらぎのように不規則
    const age = now - s.hit;
    const rise = calm || s.hit > s.lit ? 1 : 1 - Math.exp(-age / 110);
    const glow = calm ? 0 : Math.exp(-age / 620) * rise;
    const twinkle = calm ? 1 : 1 - (0.05 + 0.035 * s.level) *
      (0.5 + 0.5 * Math.sin(now / 173 + s.phase * 3) * Math.sin(now / 291 + s.phase) + 0.3 * Math.sin(now / 97 + s.phase * 5));
    const size = Math.max(cell, 13) * SIZES[s.level - 1] * (1 + glow * 0.5);
    ctx.globalAlpha = clamp((0.6 + s.level * 0.11) * rise * twinkle * (1 + glow));
    ctx.drawImage(sprites[s.level - 1], s.x - size / 2, s.y - size / 2, size, size);
  }
  ctx.globalAlpha = 1;
};

const draw = (now) => {
  ctx.clearRect(0, 0, width, height);
  drawMonths();
  ctx.globalCompositeOperation = 'lighter';
  drawStars(now);
  drawTrain(now);
  if (shower) for (const m of shower.meteors) drawMeteor(m, shower.origin, now - shower.from - m.at, now);
  drawTrace(now);
  ctx.globalCompositeOperation = 'source-over';
};

const light = (s, now) => { s.lit ??= s.hit = now; };
const finish = (now) => {
  for (const s of stars) light(s, now); // 狭い画面で隠れている日も灯し、幅が変わっても抜けを作らない
  shower = undefined;
  done = true;
};

let frame;
const tick = (now) => {
  if (shower) {
    const t = now - shower.from;
    for (const s of visible) if (s.lit === undefined && t >= shower.litAt(s)) light(s, now);
    if (t > shower.end) finish(now);
  }
  draw(now);
  frame = requestAnimationFrame(tick);
};

// なぞると光の跡が残り、触れた星が明るくなって、その日の件数が出る
let previous;
const point = (event) => {
  const box = canvas.getBoundingClientRect();
  const now = performance.now();
  const at = { x: event.clientX - box.left, y: event.clientY - box.top };
  const from = previous ?? at;
  if (!calm) trace.push({ ...at, at: now, first: !previous });
  previous = at;

  const [dx, dy] = [at.x - from.x, at.y - from.y];
  const span = dx * dx + dy * dy || 1;
  let nearest;
  let best = Math.max(cell * 0.8, 12);
  for (const s of visible) {
    const u = clamp(((s.x - from.x) * dx + (s.y - from.y) * dy) / span);
    const passed = Math.hypot(s.x - from.x - dx * u, s.y - from.y - dy * u) < 16;
    if (passed && s.lit !== undefined && now - s.hit > 500) s.hit = now;
    const distance = Math.hypot(s.x - at.x, s.y - at.y);
    if (distance < best) [best, nearest] = [distance, s];
  }
  tip.hidden = !nearest;
  if (!nearest) return;
  tip.textContent = `${nearest.date.getUTCMonth() + 1}/${nearest.date.getUTCDate()} ${nearest.count} 件`;
  tip.style.left = `${clamp(nearest.x - tip.offsetWidth / 2, EDGE, width - tip.offsetWidth - EDGE)}px`;
  tip.style.top = `${top - cell / 2 - 34}px`;
};
const leave = () => {
  previous = undefined;
  tip.hidden = true;
};
canvas.addEventListener('pointerdown', (event) => {
  previous = undefined;
  point(event);
});
canvas.addEventListener('pointermove', point);
canvas.addEventListener('pointerleave', leave);
canvas.addEventListener('pointercancel', leave);

if (calm) finish(performance.now());
// 監視を始めると最初に一度呼ばれるので、初回の描画も兼ねる
new ResizeObserver(() => {
  layout();
  draw(performance.now());
}).observe(sky);

// 見えている間だけ描く。流星群は、大部分が画面に入ったときに一度だけ降る
if (!calm) {
  new IntersectionObserver(([entry]) => {
    cancelAnimationFrame(frame);
    if (!entry.isIntersecting) return;
    if (!shower && entry.intersectionRatio >= 0.6 && !done) {
      shower = createShower(performance.now());
    }
    frame = requestAnimationFrame(tick);
  }, { threshold: [0, 0.6] }).observe(sky);
}
