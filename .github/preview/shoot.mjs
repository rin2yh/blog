// public/ をローカル配信し、変更された記事ページを Playwright (Chromium) でスクショする。
// デスクトップ/モバイル幅の PNG と、それを並べた report.md を OUT_DIR/<slug>/ に書き出す。
import { createServer } from 'node:http';
import { appendFile, mkdir, writeFile } from 'node:fs/promises';
import { join } from 'node:path';

// env vars
const URL = process.env.URL;
const PUBLIC_DIR = process.env.PUBLIC_DIR || 'public';
const PORT = Number(process.env.PORT || 1313);
const OUT_DIR = process.env.OUT_DIR;
const GITHUB_OUTPUT = process.env.GITHUB_OUTPUT;
const HEAD_SHA = process.env.HEAD_SHA || '';

// sub functions
async function startServer() {
  const { default: sirv } = await import('sirv');
  const serve = sirv(PUBLIC_DIR, { dev: true });
  const server = createServer((req, res) =>
    serve(req, res, () => {
      res.statusCode = 404;
      res.end('Not Found');
    })
  );
  return new Promise((ready) => server.listen(PORT, '127.0.0.1', () => ready(server)));
}

function getSlugFromUrl(u) {
  // /post/foo/ -> foo
  return u.split('/').filter(Boolean).at(-1) || 'index';
}

async function captureScreenshot(browser, target, dir, viewport) {
  const page = await browser.newPage({ viewport: { width: viewport.width, height: viewport.height } });
  try {
    const resp = await page.goto(target, { waitUntil: 'load', timeout: 30000 });
    if (!resp?.ok()) {
      throw new Error(`Failed to load ${target}: ${resp?.status()}`);
    }

    await page.screenshot({ path: join(dir, `${viewport.key}.png`), fullPage: true });
    console.log(`Shot: ${target} (${viewport.label})`);
  } finally {
    await page.close();
  }
}

function buildReport(viewports) {
  // 画像は report.md からの相対パスで参照する（gh pr-artifact の --attach で差し替わる）
  const sections = viewports.map((v) => `## ${v.label}\n\n![${v.label}](./${v.key}.png)\n`);
  return [
    `# 📝 ${URL}\n`,
    ...sections,
    `<sub>下書き・未来日付の記事も含めてビルドしています。コミット \`${HEAD_SHA.slice(0, 7)}\` 時点のプレビューです。</sub>\n`,
  ].join('\n');
}

// main
const { chromium } = await import('playwright');
const server = await startServer();
const browser = await chromium.launch();
const slug = getSlugFromUrl(URL);
const dir = join(OUT_DIR, slug);
await mkdir(dir, { recursive: true });
const target = `http://127.0.0.1:${PORT}${URL}`;

const VIEWPORTS = [
  { key: 'desktop', label: 'Desktop', width: 1280, height: 900 },
  { key: 'mobile', label: 'Mobile', width: 390, height: 844 },
];

try {
  for (const viewport of VIEWPORTS) {
    await captureScreenshot(browser, target, dir, viewport);
  }
  await writeFile(join(dir, 'report.md'), buildReport(VIEWPORTS));
  await appendFile(GITHUB_OUTPUT, `slug=${slug}\ndir=${dir}\n`);
} finally {
  await browser.close();
  server.close();
}
