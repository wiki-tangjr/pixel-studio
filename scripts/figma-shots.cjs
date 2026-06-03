/**
 * Figma 全量集成截图与巡检脚本
 * 用最新 build 产物 (.output) 预览，遍历所有页面：
 *  - 截图归档到 output/playwright/figma-full-integration/<theme>/
 *  - 检测横向滚动 (scrollWidth > clientWidth)
 *  - 收集控制台 error / pageerror
 *  - 检测登录守卫重定向
 * 运行：NODE_PATH=<playwright node_modules> node scripts/figma-shots.cjs
 * 环境：WEB_BASE, API_BASE, SHOT_THEME(light|dark), OUT_DIR
 */
const fs = require('fs')
const path = require('path')
const { chromium } = require('playwright')

const WEB = process.env.WEB_BASE || 'http://127.0.0.1:3000'
const API = process.env.API_BASE || 'http://127.0.0.1:8081'
const THEME = process.env.SHOT_THEME || 'light'
const OUT = path.resolve(process.env.OUT_DIR || 'output/playwright/figma-full-integration', THEME)

const GROUPS = {
  guest: ['/', '/about', '/help', '/privacy', '/terms', '/product-rules', '/industry-selection',
    '/login', '/register',
    '/market', '/market/agents', '/market/tools', '/market/skills', '/market/models', '/market/prompts', '/market/templates',
    '/rewards', '/client', '/docs', '/showcases'],
  user: ['/workspace', '/works', '/projects', '/favorites', '/billing', '/orders', '/account', '/security',
    '/external-keys', '/affiliate', '/repair', '/upscale', '/industry-tools', '/industry-workspace'],
  agent: ['/agent', '/agent/apply', '/agent/customers', '/agent/invites', '/agent/earnings',
    '/agent/settlements', '/agent/assets', '/agent/settings', '/agent/industry-data'],
  admin: ['/admin', '/admin/dashboard', '/admin/tasks', '/admin/onboarding', '/admin/launch-readiness',
    '/admin/external-services', '/admin/market', '/admin/connectors', '/admin/reward-submissions',
    '/admin/core-workflow', '/admin/uat', '/admin/config-center', '/admin/model-routing', '/admin/models',
    '/admin/site-settings', '/admin/operations', '/admin/users', '/admin/orders', '/admin/plans',
    '/admin/agents', '/admin/affiliate', '/admin/industry-scenes', '/admin/prompt-strategy',
    '/admin/ai-label', '/admin/roles', '/admin/backups', '/admin/logs', '/admin/risk-control',
    '/admin/industry-analytics']
}

async function login(email, password) {
  try {
    const res = await fetch(`${API}/api/auth/login/email`, {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ email, password })
    })
    const j = await res.json()
    return j.data?.login?.access_token || j.data?.access_token || ''
  } catch (e) { return '' }
}

function fileFor(route) {
  const name = route === '/' ? 'home' : route.replace(/^\//, '').replace(/\//g, '_')
  return path.join(OUT, `${name}.jpg`)
}

;(async () => {
  fs.mkdirSync(OUT, { recursive: true })
  const userToken = await login('creator@example.com', 'pixel123456')
  const adminToken = await login('admin@example.com', 'pixel123456')
  console.log(`tokens: user=${userToken ? 'ok' : 'MISSING'} admin=${adminToken ? 'ok' : 'MISSING'}`)

  const browser = await chromium.launch({ headless: true, channel: 'chrome' })
  const report = []

  async function shootGroup(routes, token) {
    const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 }, deviceScaleFactor: 1 })
    if (token) {
      await ctx.addCookies([{ name: 'image_site_token', value: token, url: WEB }])
    }
    const page = await ctx.newPage()
    let consoleErrs = []
    page.on('console', (m) => { if (m.type() === 'error') consoleErrs.push(m.text().slice(0, 120)) })
    page.on('pageerror', (e) => consoleErrs.push('pageerror: ' + e.message.slice(0, 120)))

    await page.goto(`${WEB}/`, { waitUntil: 'domcontentloaded' }).catch(() => {})
    await page.evaluate(({ token, theme }) => {
      try { if (token) localStorage.setItem('image_site_token', token) } catch (e) {}
      try { localStorage.setItem('pixel-studio-theme', theme) } catch (e) {}
    }, { token, theme: THEME })

    for (const route of routes) {
      consoleErrs = []
      const entry = { route, group: token ? (token === adminToken ? 'admin' : 'user') : 'guest' }
      try {
        await page.goto(`${WEB}${route}`, { waitUntil: 'load', timeout: 25000 })
        await page.evaluate((theme) => document.documentElement.setAttribute('data-theme', theme), THEME)
        await page.waitForTimeout(700)
        const m = await page.evaluate(() => ({
          path: location.pathname,
          sw: document.documentElement.scrollWidth,
          cw: document.documentElement.clientWidth
        }))
        entry.path = m.path
        entry.overflowX = m.sw > m.cw + 2
        entry.scrollW = m.sw
        entry.redirected = m.path !== route
        entry.console = consoleErrs.slice(0, 3)
        await page.screenshot({ path: fileFor(route), fullPage: true, type: 'jpeg', quality: 62 })
      } catch (e) {
        entry.error = String(e.message || e).slice(0, 140)
        entry.console = consoleErrs.slice(0, 3)
      }
      report.push(entry)
    }
    await ctx.close()
  }

  await shootGroup(GROUPS.guest, '')
  await shootGroup(GROUPS.user, userToken)
  await shootGroup(GROUPS.agent, userToken)
  await shootGroup(GROUPS.admin, adminToken)

  await browser.close()
  fs.writeFileSync(path.join(OUT, `_report.json`), JSON.stringify(report, null, 2))

  const issues = report.filter((r) => r.error || r.overflowX || r.redirected || (r.console && r.console.length))
  console.log(`\n===== ${THEME}: ${report.length} 页, ${issues.length} 项需关注 =====`)
  for (const r of issues) {
    const tags = []
    if (r.error) tags.push('ERR:' + r.error)
    if (r.overflowX) tags.push('横向滚动 sw=' + r.scrollW)
    if (r.redirected) tags.push('重定向→' + r.path)
    if (r.console && r.console.length) tags.push('console:' + r.console[0])
    console.log(`[!] ${r.route}  ${tags.join(' | ')}`)
  }
  console.log(`\n[OK ${report.length - issues.length} 页] ` + report.filter((r) => !r.error && !r.overflowX && !r.redirected && !(r.console && r.console.length)).map((r) => r.route).join(' '))
})().catch((e) => { console.error(e.stack || e.message); process.exit(1) })
