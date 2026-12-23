// The README's pictures: straight captures of the live demo, nothing drawn on top.
//
//   make shots                         builds the demo (make pages), installs playwright, runs this
//   node shots.cjs [the demo's folder] the same without the build (defaults to ../../../pages)
//   ONLY=hero,social node shots.cjs    only those pictures
//
// Every picture is the live demo in a headless Chromium: the page with the engine as WebAssembly, in the
// page's own dark theme and its light theme. Each picture loads the demo afresh, so each starts from the
// same pretend machine, and the demo's own switches are pressed to change it. The browser's clock starts
// at one fixed moment (NOW), which is the pretend machine's clock too, so every build shows the same
// dates. Afterwards the corners are rounded and a hairline in GitHub's border colour is drawn on the
// edge; everything outside it is transparent.
//
//   hero      the whole window, 1200 x 760 at 2x. A loop: the API is stopped, started and stopped again
//             with the demo's own switch, and the page's animations are stepped by hand, so every build
//             photographs the same moments.
//   recall    the ledger and the recall pane after Go was upgraded, cropped from a 1280 px window at 2x.
//   proof     a fact that holds, opened on a phone (390 x 844 at 3x).
//   blocked   a fact the policy stopped, opened on a phone.
//   social    social.png, 1280 x 640: the name, the promise and one capture, on the page's ground colour.
//
// Needs: a Chromium that playwright can launch (npx playwright install chromium) and ImageMagick 7 (magick).
const { chromium } = require('playwright');
const { execFileSync } = require('child_process');
const http = require('http'), os = require('os'), path = require('path'), fs = require('fs');

const SITE = path.resolve(process.argv[2] || path.join(__dirname, '..', '..', '..', 'pages'));
const NOW = '2026-03-14T10:24:00Z';
const OUT = path.resolve(__dirname, '..');
const WEB = path.resolve(__dirname, '..', '..', '..', 'web');
const ONLY = process.env.ONLY ? process.env.ONLY.split(',') : ['hero', 'recall', 'proof', 'blocked', 'social'];
const SCHEMES = ['dark', 'light'];
const HAIRLINE = { dark: '#30363d', light: '#d0d7de' };      // GitHub's border colour in each theme
const DESK = { dpr: 2, radius: 10 }, PHONE = { width: 390, height: 844, dpr: 3, radius: 28 };
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const magick = (...args) => execFileSync('magick', args.map(String), { stdio: ['ignore', 'ignore', 'inherit'] });

// ---------- the demo ----------
// The demo is a folder of static files, so a few lines serve it on a free port of this machine.
const TYPES = { '.html': 'text/html; charset=utf-8', '.js': 'text/javascript', '.css': 'text/css', '.wasm': 'application/wasm', '.svg': 'image/svg+xml', '.woff2': 'font/woff2', '.png': 'image/png' };
function serve(dir) {
  const server = http.createServer((req, res) => {
    const name = decodeURIComponent(new URL(req.url, 'http://x').pathname);
    const file = path.join(dir, path.normalize(name === '/' ? '/index.html' : name));
    if (!file.startsWith(dir + path.sep) || !fs.existsSync(file) || !fs.statSync(file).isFile()) { res.writeHead(404).end(); return; }
    res.writeHead(200, { 'content-type': TYPES[path.extname(file)] || 'application/octet-stream' }).end(fs.readFileSync(file));
  });
  return new Promise((done) => server.listen(0, '127.0.0.1', () => done({ url: `http://127.0.0.1:${server.address().port}/`, close: () => server.close() })));
}
let site;
// A page with the demo loaded and at rest. `use` gets the page and returns what the caller wants from it.
async function onDemo(browser, scheme, view, use, extra = {}) {
  const common = { colorScheme: scheme, reducedMotion: 'reduce', timezoneId: 'UTC', locale: 'en-GB', ...extra };
  const ctx = await browser.newContext(view === PHONE
    ? { viewport: { width: PHONE.width, height: PHONE.height }, deviceScaleFactor: PHONE.dpr, isMobile: true, hasTouch: true, ...common }
    : { viewport: { width: view.width, height: view.height }, deviceScaleFactor: DESK.dpr, ...common });
  try {
    const page = await ctx.newPage();
    await page.clock.install({ time: new Date(NOW) });
    await page.goto(site.url);
    await page.waitForSelector('.row');
    await page.evaluate(() => document.fonts.ready);
    return await use(page);
  } finally { await ctx.close(); }
}

// ---------- what a person would do on the page ----------
const tab = (page, n) => page.click(`.tabs button:nth-child(${n})`);      // a phone shows one column at a time: 1 ledger, 2 machine, 3 recall
async function flip(page, phone, ...labels) {
  if (phone) await tab(page, 2);
  for (const label of labels) {
    await page.locator('.switch button', { hasText: label }).first().click();
    await page.waitForFunction(() => !document.querySelector('.switch.is-busy'));
    await page.waitForTimeout(600);
  }
  if (phone) await tab(page, 1);
}
async function open(page, claim) {
  await page.locator('.row', { hasText: claim }).first().locator('.row-main').click();
  await page.waitForTimeout(500);
}
// Read from the top, with nothing hovered and nothing focused.
async function settle(page, phone) {
  await page.evaluate(() => {
    for (const el of document.querySelectorAll('.rail, .ledger, .pane')) el.scrollTop = 0;
    window.scrollTo(0, 0);
    if (document.activeElement instanceof HTMLElement) document.activeElement.blur();
  });
  if (!phone) await page.mouse.move(2, 2);
  await page.waitForTimeout(400);
}

// ---------- the edge ----------
// Round the corners of a capture and draw the hairline on its edge, both in capture pixels.
function edge(png, scheme, dpr, radius) {
  const [w, h] = execFileSync('magick', ['identify', '-format', '%w %h', png], { encoding: 'utf8' }).split(' ').map(Number);
  const r = radius * dpr, b = dpr, half = (b - 1) / 2;
  magick(png, '-alpha', 'set',
    '(', '-size', `${w}x${h}`, 'xc:none', '-fill', 'white', '-draw', `roundrectangle 0,0 ${w - 1},${h - 1} ${r},${r}`, ')',
    '-compose', 'DstIn', '-composite',
    '(', '-size', `${w}x${h}`, 'xc:none', '-fill', 'none', '-stroke', HAIRLINE[scheme], '-strokewidth', b,
    '-draw', `roundrectangle ${half},${half} ${w - 1 - half},${h - 1 - half} ${r - b / 2},${r - b / 2}`, ')',
    '-compose', 'Over', '-composite', '-strip', png);
}
const lossless = (png, webp) => magick(png, '-define', 'webp:lossless=true', '-define', 'webp:method=6', webp);

// ---------- the stills ----------
const STILLS = {
  // What a notes file answers beside what Holdfast answers, with the fact that broke on the left.
  recall: {
    view: { width: 1280, height: 1000 },
    async prepare(page) {
      await flip(page, false, 'Upgrade Go to 1.25');
      await settle(page, false);
      return page.evaluate(() => {
        const ledger = document.querySelector('.ledger').getBoundingClientRect();
        const answer = document.querySelector('.said-holdfast').getBoundingClientRect();
        // down to the first row that ends below the answer, so no row is cut through
        const rows = [...document.querySelectorAll('.ledger .row')].map((r) => r.getBoundingClientRect().bottom);
        const bottom = rows.find((y) => y >= answer.bottom + 12) ?? answer.bottom + 24;
        return { x: ledger.left, y: ledger.top, width: innerWidth - ledger.left, height: bottom - ledger.top };
      });
    },
  },
  proof: {
    view: PHONE,
    async prepare(page) {
      await flip(page, true, 'Stop the API', 'Start the API again');
      await open(page, 'health endpoint');
      await settle(page, true);
    },
  },
  blocked: {
    view: PHONE,
    async prepare(page) {
      await open(page, 'billing service');
      await settle(page, true);
    },
  },
};
async function still(browser, tmp, name) {
  const { view, prepare } = STILLS[name];
  for (const scheme of SCHEMES) {
    const png = path.join(tmp, `${name}-${scheme}.png`);
    await onDemo(browser, scheme, view, async (page) => {
      const clip = await prepare(page);
      await page.screenshot({ path: png, ...(clip ? { clip } : {}) });
    });
    const phone = view === PHONE;
    edge(png, scheme, phone ? PHONE.dpr : DESK.dpr, phone ? PHONE.radius : DESK.radius);
    lossless(png, path.join(OUT, `${name}-${scheme}.webp`));
    console.log(`${name}-${scheme}.webp`);
  }
}

// ---------- the hero ----------
// The whole window while the demo's switch is pressed. It opens on "2 facts are no longer true.", with the
// API stopped; the API is started again and every check holds; it is stopped and the two facts break,
// which is the first frame again. The page's clock is held and its animations (rows gliding to where they
// belong, the strike through a broken claim, the bar of states) are stepped by hand, STEP ms a frame, so
// every build photographs the same moments.
const HERO = { view: { width: 1200, height: 760 }, turn: 12, step: 80, hold: [3000, 2400] };
async function hero(browser, tmp, scheme) {
  const frames = [];      // [file, how long it stays on screen in ms]
  await onDemo(browser, scheme, HERO.view, async (page) => {
    const press = (label) => page.evaluate((label) => {      // a press with no pointer, so nothing is left hovered
      [...document.querySelectorAll('.rail button')].find((b) => b.textContent.includes(label)).click();
    }, label);
    const state = () => page.evaluate(() => document.querySelector('.headline').textContent + '|' +
      [...document.querySelectorAll('.ledger .row')].map((r) => r.dataset.flip + r.className).join() + '|' + !!document.querySelector('.switch.is-busy'));
    const pressed = async (label) => {
      const was = await state();
      await press(label);
      for (let i = 0; i < 400; i++) { const now = await state(); if (now !== was && now.endsWith('false')) return; await sleep(20); }
      throw new Error(`"${label}" changed nothing`);
    };
    const finish = () => page.evaluate(() => { for (const a of document.getAnimations()) { try { a.finish(); } catch { /* one that never ends */ } } });
    // let a press come to rest: end what is moving, let the page clear its marks, and stay inside "just now"
    const rest = async () => { await finish(); await page.clock.runFor(1700); await finish(); await page.waitForTimeout(150); };
    const shot = async (ms) => {
      const file = path.join(tmp, `hero-${scheme}-${String(frames.length).padStart(2, '0')}.png`);
      await page.screenshot({ path: file });
      frames.push([file, ms]);
    };
    await page.mouse.move(2, 2);
    await page.clock.pauseAt(await page.evaluate(() => Date.now() + 100));
    await pressed('Stop the API');
    await rest();
    const says = [await page.locator('.headline').textContent()];
    await shot(HERO.hold[0]);
    const presses = ['Start the API again', 'Stop the API'];
    for (const [n, label] of presses.entries()) {
      await pressed(label);
      for (let i = 0; i < HERO.turn; i++) {
        await page.evaluate((t) => {
          for (const a of document.getAnimations()) { if (a.t0 === undefined) a.t0 = t; a.pause(); a.currentTime = t - a.t0; }
        }, i * HERO.step);
        await shot(HERO.step);
        await page.clock.runFor(HERO.step);
      }
      await rest();
      says.push(await page.locator('.headline').textContent());
      if (n < presses.length - 1) await shot(HERO.hold[n + 1]);      // the last press comes to rest on the first frame
    }
    console.log(`hero-${scheme}: ${frames.length} frames; ${says.join(' / ')}`);
  }, { reducedMotion: 'no-preference' });
  for (const [file] of frames) edge(file, scheme, DESK.dpr, DESK.radius);
  const args = ['-loop', '0'];
  for (const [file, ms] of frames) args.push('(', '-delay', `${ms}x1000`, file, ')');
  magick(...args, '-define', 'webp:lossless=true', '-define', 'webp:method=6', path.join(OUT, `hero-${scheme}.webp`));
  console.log(`hero-${scheme}.webp`);
}

// ---------- the social card ----------
// 1280 x 640 for the repository's social preview and the demo's link card: the page's ground colour, the
// name and the promise in the page's own typeface, and the top of the ledger as a phone shows it.
async function social(browser, tmp) {
  const shot = path.join(tmp, 'social-ledger.png');
  let size;
  await onDemo(browser, 'dark', PHONE, async (page) => {
    await flip(page, true, 'Stop the API', 'Upgrade Go to 1.25');
    await settle(page, true);
    // from the headline down to the end of the second fact, so no row is cut through
    const [top, bottom] = await page.evaluate(() => [document.querySelector('.summary').getBoundingClientRect().top,
      document.querySelectorAll('.ledger .row')[1].getBoundingClientRect().bottom]);
    size = { width: PHONE.width, height: Math.round(bottom - top) };
    await page.screenshot({ path: shot, clip: { x: 0, y: top, ...size } });
  });
  const data = (file, type) => `data:${type};base64,${fs.readFileSync(file).toString('base64')}`;
  // the mark's own strokes, from the favicon, drawn in the page's text colour
  const strokes = fs.readFileSync(path.join(WEB, 'public', 'favicon.svg'), 'utf8').match(/<path [^>]*>/g).join('');
  const mark = `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round">${strokes}</svg>`;
  const zoom = Math.min(1.36, 512 / size.height);
  const html = `<!doctype html><meta charset="utf-8"><style>
    @font-face { font-family: Archivo; src: url(${data(path.join(WEB, 'src', 'assets', 'fonts', 'archivo-latin.woff2'), 'font/woff2')}); font-weight: 100 900; font-stretch: 62% 125%; }
    html, body { margin: 0; }
    body { width: 1280px; height: 640px; background: oklch(0.17 0.012 230); color: oklch(0.95 0.005 230); font-family: Archivo, sans-serif; display: grid; grid-template-columns: 1fr auto; align-items: center; column-gap: 64px; padding: 0 72px; box-sizing: border-box; }
    .name { display: flex; align-items: center; gap: 18px; font-size: 68px; font-weight: 660; font-stretch: 84%; letter-spacing: -0.012em; line-height: 1; }
    .name svg { width: 62px; height: 62px; }
    p { margin: 30px 0 0; font-size: 35px; line-height: 1.24; font-weight: 450; color: oklch(0.78 0.008 230); text-wrap: balance; }
    img { display: block; width: ${size.width * zoom}px; height: ${size.height * zoom}px; border-radius: 10px; box-shadow: 0 0 0 1px #30363d; }
  </style>
  <div><div class="name">${mark}<span>Holdfast</span></div>
  <p>A memory for coding agents in which every fact carries a check that proves it.</p></div>
  <img src="${data(shot, 'image/png')}" alt="">`;
  const ctx = await browser.newContext({ viewport: { width: 1280, height: 640 }, deviceScaleFactor: 1 });
  try {
    const page = await ctx.newPage();
    await page.setContent(html);
    await page.evaluate(() => document.fonts.ready);
    await page.screenshot({ path: path.join(OUT, 'social.png') });
  } finally { await ctx.close(); }
  magick(path.join(OUT, 'social.png'), '-strip', '-define', 'png:compression-level=9', path.join(OUT, 'social.png'));
  console.log('social.png');
}

(async () => {
  if (!fs.existsSync(path.join(SITE, 'holdfast.wasm'))) throw new Error(`no demo in ${SITE}: run \`make pages\` first`);
  site = await serve(SITE);
  const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'holdfast-shots-'));
  const browser = await chromium.launch();
  try {
    if (ONLY.includes('hero')) for (const scheme of SCHEMES) await hero(browser, tmp, scheme);
    for (const name of Object.keys(STILLS)) if (ONLY.includes(name)) await still(browser, tmp, name);
    if (ONLY.includes('social')) await social(browser, tmp);
  } finally {
    await browser.close();
    site.close();
    fs.rmSync(tmp, { recursive: true, force: true });
  }
})().catch((e) => { console.error(e); process.exit(1); });
