# AGENTS.md — 像素工坊 开发规范（必读）

> 任何 AI/工程师在本仓库改代码前，必须先读完本文件并严格遵守。
> 这是设计系统、保留项、已知坑、工作方式与完成定义的**单一事实来源**。

## 1. 项目是什么

- 产品：**像素工坊**（品牌名）；公司：昆明像素群岛网络科技有限公司。
- 定位：**AI 全能创作平台**——图像 / 视频 / 网站代码 生成，面向**中国商业用户**（电商、服饰、家装、广告、影楼、房旅等）。
- 目标：把这个**已接近完整**的产品**硬化到可商用上线**（不是从零开发）。

## 2. 仓库结构与命令

| 目录 | 内容 | 关键命令 |
| --- | --- | --- |
| `web/` | 前端：Nuxt 4 + Vue 3 `<script setup>` + Tailwind 4 + `lucide-vue-next` | 开发 `pnpm --dir web dev`（:3000）；构建 `pnpm --dir web build` |
| `server/` | 后端：Go + Gin，`cmd/api`（API）+ `cmd/worker`（任务）；Postgres 迁移在 `server/migrations`（部分业务仍是 `app_runtime_documents` JSONB） | `cd server && go test ./...`；`go run ./cmd/api` |
| `deploy/` | Docker Compose（dev / preprod） | `deploy/preprod.sh` |
| `scripts/` | 验收脚本 + 截图脚本 | `scripts/verify-v1.sh`、`scripts/e2e-smoke.sh`、`scripts/shot-one.cjs` |
| `docs/` | 文档（含 `24-现状盘点`、`25-里程碑计划`） | — |

- 单页截图（自测必备）：`NODE_PATH=<playwright> node scripts/shot-one.cjs <route> <light|dark> <token> <out.jpg>`。

## 3. 设计系统（硬性，UI 不达标 = 未完成）

- **基准页**：以 `LandingPage.vue`（首页）与**市场三页** `/market/{agents,tools,skills}` 为审美与代码基准，所有新页面必须同档次（大厂质感、克制留白、清晰层级）。
- **设计令牌**：颜色一律用 `--ds-*`（`--ds-bg/surface/surface-2/border/border-strong/heading/text/muted/accent/accent-soft/accent-strong/primary/primary-text` 等），**禁止硬编码颜色**。主色为**暖金**。
- **圆角**：全站统一 **12px 小倒角**；导航栏 16px 例外；圆形头像 / 圆点 / 药丸（`rounded-full`/999px）保留。新代码沿用，别再用大圆角。
- **图标**：统一 `lucide-vue-next`。
- **品牌**：用 `AppBrand` 组件（勿手搓 logo/品牌名）。
- **明暗**：用 `useThemeMode`（`theme` + `toggleTheme`）；明暗双色都要正确，注意旧色残留。
- **禁止**：引入与现有风格不一致的第三方 UI 套件或新设计语言。

## 4. 用户视角（每页必做）

- **四态齐全**：加载 / 空 / 错误 / 无权限。
- **移动端自适应**（首页、工作台、市场、登录、订单、admin 关键页）。
- 关键操作有反馈；纯图标按钮加 `aria-label` 或 tooltip。
- 中文文案地道、面向中国用户；控制台 0 错误、无横向滚动。

## 5. 明确保留、不要破坏

- 首页**顶部主导航**（含工作台/市场二级菜单、主题切换嵌入顶栏）。
- 首页**六大能力入口**小图标卡。
- 用户**工作台左侧栏**结构与图标（`PixelSidebar`）。
- 已上线的**落地页与市场三页**的视觉与逻辑。

## 6. 本仓库已知的坑（务必避开）

1. **级联层陷阱**：`main.css` 经 `@import ... layer(legacy)` 引入且含大量 `!important`。普通(无 `!important`)的 scoped 声明会被 legacy 的 `!important` 压过；改样式后**用浏览器实测 computed 值**，别假设生效。`:where()` 是 0 特异度。
2. **公开页 vs 登录态壳**：`PixelShell variant="user"` 是登录态 app 壳（带侧栏）。**公开页**（市场、案例库等免登录页）要用自带的公开壳（参考 `EcosystemMarketplace.vue` 的 `.mk-bar` 顶栏）。
3. **CJK 中点豆腐块**：加粗的 中文+拉丁 混排里别用 U+00B7「·」中点（渲染成豆腐块），改用 `/`。
4. **市场组件回退数据**：`EcosystemMarketplace.vue` 内置 `SEED` 精选内容，是公开市场的展示来源；接真实后端时让 API 数据优先、失败静默回退，**不要在生产路径暴露假数据**。

## 7. 工作方式（长任务铁律）

- **一次只做一个完整功能闭环**，做完→自测→提交，再做下一个，不堆积。
- 每个功能顺序：**后端模型/接口 → 前端接入 → UI 四态 → 权限/错误 → 浏览器验收(截图) → commit**。
- **自验证（必做）**：起 dev server 确认编译 0 报错、控制台 0 错误；Playwright 对关键页面/各状态截图，对照基准页自查；跑通 happy path + ≥1 个边界。不达标不进入下一项。
- **生产路径禁止** mock / 假数据 / 无提示 fallback。
- **沙箱可保留，但必须明确标注为沙箱**，不得伪装成生产能力（真实支付/真实模型/短信需密钥，未配置时明确提示）。
- **不臆造**：拿不准的需求做合理产品决策并写进提交信息；优先读现有代码而不是猜。
- **不可逆操作**（删库、删文件、破坏性 schema 改动）先说明再做。

## 8. 后端约定

- API 统一响应：`{ code, message, data }`。
- 鉴权：`image_site_token`（cookie / localStorage）；前端用 `useApiClient().apiFetch`，登录态判断用 `useAuthToken().hasToken()`。
- 任务状态机：`pending / processing / succeeded / failed / canceled / retrying`。
- 订单状态机：`pending / paid / closed / canceled / refunded / exception`。
- 积分流水覆盖：充值 / 扣减 / 赠送 / 退款 / 失败回滚 / 人工修正；支付沙箱入账须**幂等**。
- 权限：普通用户/代理访问管理员 API 必须 403；敏感字段（密钥）脱敏返回、加密存储、不入日志。

## 9. 完成定义（Definition of Done）

- 所有相关路由可达且功能可用；前后端打通无 mock。
- `pnpm --dir web build` 通过；`cd server && go test ./...` 通过；浏览器控制台 0 错误。
- 明暗 + 移动端 OK；四态齐全。
- 涉及的核心链路跑通（如：注册→登录→选工具→建任务→扣点→看结果→保存作品→下载/收藏）。
- 沙箱能力清晰标注；关键路径有测试。
- 每个里程碑/功能独立 git 提交，提交信息清晰，结尾带：
  `Co-Authored-By: Claude Opus 4.8 (1M context) <noreply@anthropic.com>`

## 10. 里程碑顺序

见 `docs/08-开发路线图与任务拆解.md`：M0 基线清理和文档重建 → M1 安全与账号硬化 → M2 用户核心创作闭环 → M3 商业化闭环 → M4 市场生态闭环 → M5 代理商闭环 → M6 管理后台硬化 → M7 部署上线 → M8 移动端/iPad。逐个里程碑验收后再推进，不跳跃。
