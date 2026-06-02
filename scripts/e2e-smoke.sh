#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
WEB_BASE="${WEB_BASE:-http://127.0.0.1:3000}"
API_BASE="${API_BASE:-http://127.0.0.1:8081}"
WEB_PORT="${WEB_PORT:-3000}"
DEV_ADMIN_ACCESS_TOKEN="${DEV_ADMIN_ACCESS_TOKEN:-dev-access-token}"
DEV_USER_ACCESS_TOKEN="${DEV_USER_ACCESS_TOKEN:-dev-user-token}"
NODE_PATH="${NODE_PATH:-$HOME/.npm/_npx/31e32ef8478fbf80/node_modules}"

export NO_PROXY="127.0.0.1,localhost,::1${NO_PROXY:+,$NO_PROXY}"
export no_proxy="$NO_PROXY"

log() {
  printf "\n[e2e] %s\n" "$1"
}

fail() {
  printf "[e2e][fail] %s\n" "$1" >&2
  exit 1
}

local_curl() {
  curl --noproxy "*" "$@"
}

assert_status() {
  local expected="$1"
  local url="$2"
  local label="$3"
  shift 3
  local status
  status="$(local_curl -sS -o /tmp/image-site-e2e-response.txt -w "%{http_code}" "$@" "$url")"
  if [[ "$status" != "$expected" ]]; then
    cat /tmp/image-site-e2e-response.txt >&2 || true
    fail "$label expected $expected got $status"
  fi
  printf "[ok] %s %s\n" "$label" "$status"
}

restart_web_preview() {
  local pids
  pids="$(lsof -tiTCP:"$WEB_PORT" -sTCP:LISTEN 2>/dev/null || true)"
  if [[ -n "$pids" ]]; then
    printf "[e2e] restart web preview on port %s\n" "$WEB_PORT"
    kill $pids >/dev/null 2>&1 || true
    sleep 1
  fi
  cd "$ROOT_DIR/web"
  nohup env \
    HOST=127.0.0.1 \
    PORT="$WEB_PORT" \
    NUXT_PUBLIC_API_BASE="$API_BASE" \
    node .output/server/index.mjs > /tmp/image-site-web.log 2>&1 &
  sleep 2
}

ensure_fresh_web_preview() {
  local manifest_url status
  manifest_url="$(web_manifest_url)"
  if [[ -z "$manifest_url" ]]; then
    return
  fi
  status="$(local_curl -sS -o /tmp/image-site-e2e-manifest.txt -w "%{http_code}" "$manifest_url" || true)"
  if [[ "$status" == "200" ]]; then
    printf "[ok] web build manifest 200\n"
    return
  fi
  printf "[e2e] web build manifest returned %s, restarting preview\n" "$status"
  restart_web_preview
  manifest_url="$(web_manifest_url)"
  if [[ -z "$manifest_url" ]]; then
    return
  fi
  status="$(local_curl -sS -o /tmp/image-site-e2e-manifest.txt -w "%{http_code}" "$manifest_url" || true)"
  if [[ "$status" != "200" ]]; then
    fail "web build manifest expected 200 after restart, got $status"
  fi
  printf "[ok] web build manifest 200 after restart\n"
}

web_manifest_url() {
  local html marker rest manifest_path
  html="$(local_curl -fsS "$WEB_BASE/" || true)"
  marker="_nuxt/builds/meta/"
  rest="${html#*$marker}"
  if [[ "$rest" == "$html" ]]; then
    return
  fi
  manifest_path="$marker${rest%%.json*}.json"
  printf "%s/%s" "${WEB_BASE%/}" "$manifest_path"
}

if ! NODE_PATH="$NODE_PATH" node -e "require('playwright');" >/dev/null 2>&1; then
  fail "Playwright not found. Set NODE_PATH to a node_modules directory containing playwright."
fi

log "service health"
assert_status 200 "$API_BASE/api/health" "api health"
assert_status 200 "$WEB_BASE/" "web home"
ensure_fresh_web_preview

log "browser smoke"
NODE_PATH="$NODE_PATH" WEB_BASE="$WEB_BASE" API_BASE="$API_BASE" DEV_ADMIN_ACCESS_TOKEN="$DEV_ADMIN_ACCESS_TOKEN" DEV_USER_ACCESS_TOKEN="$DEV_USER_ACCESS_TOKEN" node <<'NODE'
const { chromium } = require('playwright');

const webBase = process.env.WEB_BASE;
const apiBase = process.env.API_BASE;
const adminToken = process.env.DEV_ADMIN_ACCESS_TOKEN;
const userToken = process.env.DEV_USER_ACCESS_TOKEN;

function assert(condition, message) {
  if (!condition) throw new Error(message);
}

async function checkPage(page, route, label, token = '') {
  if (token) await ensureToken(page, token);
  await page.goto(`${webBase}${route}`, { waitUntil: 'networkidle' });
  await page.waitForTimeout(250);
  let metrics = await page.evaluate(() => {
    const doc = document.documentElement;
    return {
      path: location.pathname,
      scrollWidth: doc.scrollWidth,
      clientWidth: doc.clientWidth
    };
  });
  if (token && metrics.path !== route) {
    await ensureToken(page, token);
    await page.goto(`${webBase}${route}`, { waitUntil: 'networkidle' });
    await page.waitForTimeout(250);
    metrics = await page.evaluate(() => {
      const doc = document.documentElement;
      return {
        path: location.pathname,
        scrollWidth: doc.scrollWidth,
        clientWidth: doc.clientWidth
      };
    });
  }
  assert(metrics.path === route, `${label} path expected ${route} got ${metrics.path}`);
  assert(metrics.scrollWidth <= metrics.clientWidth + 2, `${label} horizontal overflow ${JSON.stringify(metrics)}`);
  console.log(`[ok] ${label} ${route}`);
}

async function clickButton(page, name) {
  const button = page.getByRole('button', { name }).first();
  await button.waitFor({ state: 'visible', timeout: 12000 });
  const handle = await button.elementHandle();
  await page.waitForFunction((node) => !node.disabled, handle, { timeout: 12000 });
  await button.scrollIntoViewIfNeeded();
  await button.click();
  await page.waitForTimeout(500);
}

async function confirmAppDialog(page, confirmName) {
  const dialog = page.locator('.app-confirm[role="dialog"]').first();
  await dialog.waitFor({ state: 'visible', timeout: 12000 });
  const button = dialog.getByRole('button', { name: confirmName }).first();
  await button.waitFor({ state: 'visible', timeout: 12000 });
  await button.click();
  await dialog.waitFor({ state: 'hidden', timeout: 12000 });
  await page.waitForTimeout(500);
}

async function clickButtonAndConfirm(page, actionName, confirmName) {
  await clickButton(page, actionName);
  await confirmAppDialog(page, confirmName);
}

async function ensureToken(page, token) {
  await page.evaluate((value) => localStorage.setItem('image_site_token', value), token);
}

async function checkConsole(page, consoleIssues, label) {
  const severe = consoleIssues.filter((item) => !item.includes('Sourcemap'));
  assert(severe.length === 0, `${label} console issues: ${severe.join('\n')}`);
  console.log(`[ok] ${label} console clean`);
}

(async () => {
  const browser = await chromium.launch({ headless: true });
  const userContext = await browser.newContext({ viewport: { width: 1280, height: 900 } });
  const page = await userContext.newPage();
  const consoleIssues = [];
  page.on('console', (msg) => {
    if (['error', 'warning'].includes(msg.type())) {
      consoleIssues.push(`${msg.type()}: ${msg.text()}`);
    }
  });
  page.on('pageerror', (error) => consoleIssues.push(`pageerror: ${error.message}`));

  for (const route of ['/', '/login', '/register']) {
    await checkPage(page, route, `desktop ${route}`);
    await page.setViewportSize({ width: 390, height: 844 });
    await checkPage(page, route, `mobile ${route}`);
    await page.setViewportSize({ width: 1280, height: 900 });
  }

  for (const route of ['/workspace', '/billing', '/orders', '/works', '/account', '/agent', '/agent/invites']) {
    await checkPage(page, route, `user ${route}`, userToken);
  }
  await checkConsole(page, consoleIssues, 'user pages');
  await userContext.close();

  const adminContext = await browser.newContext({ viewport: { width: 1280, height: 900 } });
  const adminPage = await adminContext.newPage();
  const adminConsole = [];
  adminPage.on('console', (msg) => {
    if (['error', 'warning'].includes(msg.type())) {
      adminConsole.push(`${msg.type()}: ${msg.text()}`);
    }
  });
  adminPage.on('pageerror', (error) => adminConsole.push(`pageerror: ${error.message}`));
  await adminPage.goto(`${webBase}/`, { waitUntil: 'domcontentloaded' });
  await ensureToken(adminPage, adminToken);

  for (const route of ['/admin/config-center', '/admin/onboarding', '/admin/launch-readiness', '/admin/external-services', '/admin/core-workflow', '/admin/uat', '/admin/backups', '/admin/dashboard', '/admin/tasks', '/admin/users', '/admin/orders', '/admin/agents', '/admin/roles']) {
    await checkPage(adminPage, route, `admin ${route}`, adminToken);
  }

  await checkPage(adminPage, '/admin/launch-readiness', 'admin launch readiness actions', adminToken);
  await adminPage.locator('.persistence-card').getByRole('heading', { name: '数据持久化' }).waitFor({ state: 'visible', timeout: 12000 });
  const deployCommands = await adminPage.locator('.deploy-card pre').innerText();
  assert(deployCommands.includes('preprod.sh init-env'), 'launch readiness deploy commands should use init-env');
  assert(deployCommands.includes('preprod.sh migrate-check'), 'launch readiness deploy commands should include migrate-check');
  assert(deployCommands.includes('preprod.sh uat-smoke'), 'launch readiness deploy commands should include uat-smoke');
  assert(!deployCommands.includes('cp .env.preprod.example .env.preprod'), 'launch readiness deploy commands should not suggest copying placeholder env');
  await clickButton(adminPage, '支付预检');
  await clickButton(adminPage, '模型预检');
  await clickButton(adminPage, '存储预检');

  await checkPage(adminPage, '/admin/external-services', 'admin external services actions', adminToken);
  await adminPage.locator('.credential-card').getByRole('heading', { name: '沙箱参数' }).waitFor({ state: 'visible', timeout: 12000 });
  await adminPage.locator('.credential-card').getByText(/支付沙箱|模型沙箱|对象存储沙箱/).first().waitFor({ state: 'visible', timeout: 12000 });
  await adminPage.locator('.credential-handoff-card').getByRole('heading', { name: '待提供参数' }).waitFor({ state: 'visible', timeout: 12000 });
  await adminPage.getByText('接入清单').first().waitFor({ state: 'visible', timeout: 12000 });
  await adminPage.getByText(/项待补|项可选|已齐/).first().waitFor({ state: 'visible', timeout: 12000 });
  for (const name of ['支付测试', '模型探测', '存储检查', 'SMTP 测试', '短信测试', '错误追踪', '统计检查', '创建沙箱单', '模拟回调']) {
    await clickButton(adminPage, name);
  }

  await checkPage(adminPage, '/admin/core-workflow', 'admin core workflow actions', adminToken);
  await clickButton(adminPage, '一键沙箱演练');
  await adminPage.getByText('订单状态机').waitFor({ state: 'visible', timeout: 12000 });
  await adminPage.getByText('模型调用').waitFor({ state: 'visible', timeout: 12000 });

  await checkPage(adminPage, '/admin/uat', 'admin uat actions', adminToken);
  await clickButton(adminPage, '重新检查');
  await clickButton(adminPage, '一键演练');
  const uatArtifactCard = adminPage.locator('.artifact-card');
  await uatArtifactCard.getByRole('heading', { name: '归档校验' }).waitFor({ state: 'visible', timeout: 12000 });
  await uatArtifactCard.getByText(/Manifest|备份|验收包|Smoke/).first().waitFor({ state: 'visible', timeout: 12000 });
  await uatArtifactCard.getByText(/体检\s+\d+/).first().waitFor({ state: 'visible', timeout: 12000 });
  await uatArtifactCard.getByText(/迁移\s+\d+/).first().waitFor({ state: 'visible', timeout: 12000 });
  await uatArtifactCard.getByText(/CI\s+\d+/).first().waitFor({ state: 'visible', timeout: 12000 });
  await adminPage.locator('.handoff-card').getByRole('heading', { name: '交接指南' }).waitFor({ state: 'visible', timeout: 12000 });
  await adminPage.getByText(/准备预生产环境|补齐沙箱配置/).first().waitFor({ state: 'visible', timeout: 12000 });
  await adminPage.locator('.runbook-card').getByRole('heading', { name: '操作手册' }).waitFor({ state: 'visible', timeout: 12000 });
  await adminPage.locator('.runbook-card').getByText(/migrate-check|verify-artifacts/).first().waitFor({ state: 'visible', timeout: 12000 });
  await adminPage.locator('.evidence-card').getByRole('heading', { name: '证据矩阵' }).waitFor({ state: 'visible', timeout: 12000 });
  await adminPage.locator('.evidence-card').getByText(/核心业务链路|备份和回滚|真实沙箱服务/).first().waitFor({ state: 'visible', timeout: 12000 });
  await adminPage.locator('.credential-card').getByRole('heading', { name: '沙箱参数' }).waitFor({ state: 'visible', timeout: 12000 });
  await adminPage.locator('.credential-card').getByText(/支付沙箱|SMTP 沙箱|错误追踪/).first().waitFor({ state: 'visible', timeout: 12000 });
  await adminPage.locator('.sandbox-handoff-card').getByRole('heading', { name: '待提供参数' }).waitFor({ state: 'visible', timeout: 12000 });
  await adminPage.locator('.delivery-card').getByRole('heading', { name: '交付清单' }).waitFor({ state: 'visible', timeout: 12000 });
  await adminPage.locator('.delivery-card').getByText(/可交付|项待处理|项阻断/).first().waitFor({ state: 'visible', timeout: 12000 });
  await adminPage.getByRole('heading', { name: '一致性检查' }).waitFor({ state: 'visible', timeout: 12000 });
  const repairButton = adminPage.getByRole('button', { name: '修复账务' });
  if (await repairButton.count()) {
    await repairButton.first().click();
    await confirmAppDialog(adminPage, '修复');
  }
  await clickButton(adminPage, '导出报告');
  await clickButton(adminPage, '导出JSON');
  await clickButton(adminPage, '导出验收包');
  await clickButtonAndConfirm(adminPage, '清理测试数据', '清理');
  await adminPage.getByRole('heading', { name: '验收清单' }).waitFor({ state: 'visible', timeout: 12000 });

  await checkPage(adminPage, '/admin/backups', 'admin backups actions', adminToken);
  await clickButton(adminPage, '刷新');
  await clickButton(adminPage, '校验归档');
  await adminPage.getByText('归档校验').waitFor({ state: 'visible', timeout: 12000 });
  await adminPage.getByText(/校验通过|有提醒|需处理/).first().waitFor({ state: 'visible', timeout: 12000 });
  await clickButtonAndConfirm(adminPage, '创建备份', '创建');
  await adminPage.locator('.status-copy').filter({ hasText: '备份已创建' }).waitFor({ state: 'visible', timeout: 12000 });
  await clickButton(adminPage, '校验归档');
  await adminPage.locator('.metric-card').filter({ hasText: '备份' }).waitFor({ state: 'visible', timeout: 12000 });
  await adminPage.locator('.metric-card').filter({ hasText: 'CI' }).waitFor({ state: 'visible', timeout: 12000 });

  await adminPage.setViewportSize({ width: 390, height: 844 });
  for (const route of ['/admin/onboarding', '/admin/launch-readiness', '/admin/external-services', '/admin/core-workflow', '/admin/uat', '/admin/backups', '/admin/config-center', '/admin/dashboard']) {
    await checkPage(adminPage, route, `mobile admin ${route}`, adminToken);
  }
  await checkConsole(adminPage, adminConsole, 'admin pages');
  await adminContext.close();
  await browser.close();
})().catch((error) => {
  console.error(error.stack || error.message);
  process.exit(1);
});
NODE

log "api permission boundary"
assert_status 403 "$API_BASE/api/admin/dashboard" "ordinary token blocked" -H "Authorization: Bearer ${DEV_USER_ACCESS_TOKEN}"
assert_status 403 "$API_BASE/api/admin/backups" "ordinary token blocked backups" -H "Authorization: Bearer ${DEV_USER_ACCESS_TOKEN}"
assert_status 403 "$API_BASE/api/admin/artifacts/verification" "ordinary token blocked artifact verification" -H "Authorization: Bearer ${DEV_USER_ACCESS_TOKEN}"
assert_status 403 "$API_BASE/api/admin/config-center" "ordinary token blocked config center" -H "Authorization: Bearer ${DEV_USER_ACCESS_TOKEN}"
assert_status 403 "$API_BASE/api/admin/onboarding" "ordinary token blocked onboarding" -H "Authorization: Bearer ${DEV_USER_ACCESS_TOKEN}"
assert_status 403 "$API_BASE/api/admin/launch-readiness" "ordinary token blocked launch readiness" -H "Authorization: Bearer ${DEV_USER_ACCESS_TOKEN}"
assert_status 403 "$API_BASE/api/admin/persistence-health" "ordinary token blocked persistence health" -H "Authorization: Bearer ${DEV_USER_ACCESS_TOKEN}"
assert_status 403 "$API_BASE/api/admin/external-services" "ordinary token blocked external services" -H "Authorization: Bearer ${DEV_USER_ACCESS_TOKEN}"
assert_status 403 "$API_BASE/api/admin/core-workflow" "ordinary token blocked core workflow" -H "Authorization: Bearer ${DEV_USER_ACCESS_TOKEN}"
assert_status 403 "$API_BASE/api/admin/uat" "ordinary token blocked uat" -H "Authorization: Bearer ${DEV_USER_ACCESS_TOKEN}"
assert_status 401 "$API_BASE/api/admin/dashboard" "invalid token rejected" -H "Authorization: Bearer invalid-token"

printf "\n[e2e] smoke checks passed\n"
