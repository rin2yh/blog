// トップページの夜空。見た目は一枚絵のまま、つかむと 360 度回り、
// 触れたあたりの星座だけが浮かび上がる。
import { MarkersPlugin, Viewer } from './vendor/photo-sphere-viewer.js';
import { figures, panorama } from '@params';

const container = document.getElementById('sky');
const wide = matchMedia('(min-width: 760px)').matches;
const calm = matchMedia('(prefers-reduced-motion: reduce)').matches;

const degrees = ([yaw, pitch]) => ({ yaw: `${yaw}deg`, pitch: `${pitch}deg` });

// 星座ひとつにつき、見える線、触れる範囲を広げる透明な太い線、名前を置く
const markers = figures.flatMap(({ name, lines }, figure) => {
  const data = { figure };
  // 真北（±180 度）をまたぐ星座でも右端を選べるよう、最初の点からの差で比べる
  const [[[origin]]] = lines;
  const offset = ([yaw]) => ((yaw - origin + 540) % 360) - 180;
  const right = lines.flat().reduce((a, b) => (offset(b) > offset(a) ? b : a));
  return [
    ...lines.flatMap((line, i) => {
      const points = line.map(([yaw, pitch]) => [`${yaw}deg`, `${pitch}deg`]);
      return [
        { id: `${figure}-line-${i}`, polyline: points, className: 'figure figure--line', data },
        { id: `${figure}-touch-${i}`, polyline: points, className: 'figure--touch', data },
      ];
    }),
    { id: `${figure}-name`, position: degrees(right), html: name, anchor: 'center left', className: 'figure figure--name', data },
  ];
});

const viewer = new Viewer({
  container,
  panorama,
  defaultYaw: wide ? '-22deg' : '-4deg', // 南を 0、東をマイナスとする
  defaultPitch: wide ? '32deg' : '36deg',
  minFov: 77,
  maxFov: 78,
  defaultZoomLvl: 0,
  moveInertia: !calm,
  mousewheel: false,
  keyboard: false,
  navbar: false,
  canvasBackground: 'transparent',
  plugins: [[MarkersPlugin, { markers }]],
});
viewer.addEventListener('ready', () => container.classList.add('is-ready'), { once: true });

// 触れた星座を光らせる
const plugin = viewer.getPlugin(MarkersPlugin);
let timer;
const light = (figure) => {
  clearTimeout(timer);
  for (const marker of plugin.getMarkers()) {
    marker.domElement.classList.toggle('is-lit', marker.data.figure === figure);
  }
};
plugin.addEventListener('enter-marker', ({ marker }) => light(marker.data.figure));
plugin.addEventListener('leave-marker', () => light(null));
plugin.addEventListener('select-marker', ({ marker }) => {
  light(marker.data.figure);
  timer = setTimeout(light, 2600, null); // タップには「離れる」がないので、しばらくして消す
});

// ビューアは指の動きをすべて受け取るため、縦の動きはページのスクロールへ返す。
// 二本指なら上下にも動かせる。ページの一番上で下へなぞったときは、返しても
// ページが動かないので一本指でも空を見上げる。
let start, owner;
container.addEventListener('touchstart', ({ touches }) => {
  start = touches[0];
  owner = touches.length > 1 ? 'sky' : undefined;
}, { passive: true });
container.addEventListener('touchmove', (event) => {
  const [t] = event.touches;
  const x = Math.abs(t.clientX - start.clientX);
  const y = t.clientY - start.clientY;
  if (!owner && Math.max(x, Math.abs(y)) >= 4) { // 触れた直後のわずかな揺れでは決めない
    owner = Math.abs(y) < x || (y > 0 && scrollY <= 0) ? 'sky' : 'page';
  }
  if (owner !== 'sky') event.stopPropagation();
}, { passive: true });
