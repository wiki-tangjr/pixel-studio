/**
 * 单页截图脚本（配合 Bash 常驻 dev 使用）
 * 用法: NODE_PATH=<playwright> node scripts/shot-one.cjs <route> <theme> <token> <out>
 */
const { chromium } = require('playwright')

const route = process.argv[2] || '/login'
const theme = process.argv[3] || 'light'
const token = process.argv[4] || ''
const out = process.argv[5] || 'output/shot.jpg'
const BASE = 'http://127.0.0.1:3000'

;(async () => {
  const browser = await chromium.launch({ headless: true, channel: 'chrome' })
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } })
  if (token) await ctx.addCookies([{ name: 'image_site_token', value: token, url: BASE }])
  const page = await ctx.newPage()
  const errs = []
  page.on('console', (m) => { if (m.type() === 'error') errs.push(m.text().slice(0, 160)) })
  page.on('pageerror', (e) => errs.push('pageerror: ' + e.message.slice(0, 160)))

  await page.goto(`${BASE}/`, { waitUntil: 'domcontentloaded' }).catch(() => {})
  await page.evaluate(({ t, tk }) => {
    try { localStorage.setItem('pixel-studio-theme', t); if (tk) localStorage.setItem('image_site_token', tk) } catch (e) {}
  }, { t: theme, tk: token })

  await page.goto(`${BASE}${route}`, { waitUntil: 'load', timeout: 45000 })
  await page.evaluate((t) => document.documentElement.setAttribute('data-theme', t), theme)
  await page.waitForTimeout(900)
  const m = await page.evaluate(() => ({
    sw: document.documentElement.scrollWidth,
    cw: document.documentElement.clientWidth,
    path: location.pathname
  }))
  await page.screenshot({ path: out, fullPage: true, type: 'jpeg', quality: 72 })
  console.log(JSON.stringify({ route, path: m.path, overflowX: m.sw > m.cw + 2, scrollW: m.sw, errors: errs.slice(0, 5) }))
  await browser.close()
})().catch((e) => { console.error(e.stack || e.message); process.exit(1) })
