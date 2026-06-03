# Figma《网站设计稿制作》全量落地 Checklist

> 目标：把 Figma 设计稿的**结构 / 节奏 / 卡片质感 / 表单 / 动效 / 工作区组织**迁移到当前 Nuxt 前端，
> 同时**保留低饱和金色品牌基调（#8f6b34）+ 米白底（#f1efe9）**，不丢任何现有功能、不改后端接口与数据结构。
>
> 备份：tag `backup-pre-figma-full-20260602`（指向 c2d39db）。回滚：`git reset --hard backup-pre-figma-full-20260602`。

## 全局约束（每页都要守）
- 不删核心功能入口；Figma 漏画的功能必须补回。
- 不改后端接口协议、数据结构、业务逻辑。
- 不真实扣款、不调真实生产模型、不上传隐私文件到外部。
- 强保留：① 首页顶部主导航 ② 首页六大能力入口小图标 ③ 用户工作台左侧栏结构与图标。
- 不要紫色、不要赛博霓虹、不要玻璃拟态、不要花哨动画。动效 120–220ms、克制顺滑。
- 桌面端优先；模块宽度统一对齐顶部导航隐藏容器宽度；不允许横向滚动。

---

## 阶段 0 · 设计系统底座（Design System）
- [ ] 0.1 圆角引入轻度梯度（pill / control 8、card 12、modal 14），替代当前全 10px
- [ ] 0.2 收敛过重排版：`.px-eyebrow` 字重/字距、`.px-page-head h1` 最大字号，向 Linear 克制风格靠拢
- [ ] 0.3 清理 main.css 重复/冲突段（167–415 vs 1129–1520）
- [ ] 0.4 统一按钮系统：primary/secondary/ghost/danger × sm/md/lg × hover/active/focus/disabled/loading
- [ ] 0.5 统一卡片系统：基础卡 + hover 浮起 + 可点态
- [ ] 0.6 统一表单系统：input/textarea/select/label/help/error + focus ring（金色）
- [ ] 0.7 统一表格系统：表头/行 hover/斑马/空状态/分页/对齐
- [ ] 0.8 统一 chip / tag / badge / 状态点（成功/进行/失败/告警）
- [ ] 0.9 统一 tabs / segmented control（克制下划线或胶囊）
- [ ] 0.10 统一 dropdown / popover 展开动效（150ms scale+fade）
- [ ] 0.11 统一 modal / dialog / confirm 动效（180ms）
- [ ] 0.12 统一 toast（复用 useAppFeedback）出现/消失动效
- [ ] 0.13 tooltip 规范 + 纯图标按钮一律加 aria-label
- [ ] 0.14 统一 skeleton / loading / progress
- [ ] 0.15 定义统一容器宽度变量（`--ds-container`），与顶部导航容器一致

## 阶段 1 · 首页（重点）
- [ ] 1.1 移除"双 Hero"，确立单一 Hero = 左文案 + 右体验面板
- [ ] 1.2 体验面板保留全部功能：工具切换/提示词/负向/上传参考/提示词优化/清晰度/画幅/张数/生成/预览
- [ ] 1.3 保留顶部主导航（强保留），仅微调质感/动效
- [ ] 1.4 保留六大能力入口（强保留），统一卡片质感与间距
- [ ] 1.5 stats 数据条（企业用户/生成量/稳定性/速度）
- [ ] 1.6 案例画廊（marquee / 行业网格节奏，复用 generated-showcases 图）
- [ ] 1.7 features 图文交错分区
- [ ] 1.8 industries 行业场景网格
- [ ] 1.9 pricing 套餐区（3 档，中间高亮）
- [ ] 1.10 faq 折叠区
- [ ] 1.11 cta 收尾区
- [ ] 1.12 所有模块宽度对齐导航容器；首页入场/hover/滚动动效统一

## 阶段 2 · 登录 / 注册 / 找回密码
- [ ] 2.1 登录页左右分栏（品牌区 + 表单区）按设计稿比例重构
- [ ] 2.2 保留登录方式开关（邮箱/手机/微信）、验证码、人机验证、后台配置化逻辑
- [ ] 2.3 注册页对齐同一视觉语言
- [ ] 2.4 找回密码页对齐
- [ ] 2.5 表单微交互：focus / error / loading / 验证码倒计时

## 阶段 3 · 用户工作台
- [ ] 3.1 保留左侧栏结构/分组/图标（强保留），仅统一质感
- [ ] 3.2 右侧操作区重构：输入区 + 参数区 + 预览区 + 任务进度 + 结果操作 五段式
- [ ] 3.3 图片生成 / 文字生图 / 图像生图 / 电商商品图 工具操作区完整
- [ ] 3.4 图像修复 / 高清放大 / 背景移除 / 视频生成 工具操作区完整
- [ ] 3.5 结果画廊：图片作品成为视觉主角，hover 出操作（预览/下载/收藏/复用）
- [ ] 3.6 任务进度 + 最近任务列表（状态点）

## 阶段 4 · 用户资源与资产
- [ ] 4.1 模型库 / 提示词库（卡片网格 + 搜索）
- [ ] 4.2 作品列表 / 作品详情
- [ ] 4.3 项目库 / 收藏夹
- [ ] 4.4 任务记录 / 下载记录
- [ ] 4.5 充值套餐 / 订单 / 积分流水
- [ ] 4.6 个人设置 / 账号安全

## 阶段 5 · 市场生态
- [ ] 5.1 /market 总览卡片市场
- [ ] 5.2 /market/agents /tools /skills /models /prompts /templates
- [ ] 5.3 统一市场卡片：图标/名称/标签/状态/说明/操作
- [ ] 5.4 搜索 / 分类 / 筛选 / 排序 / 收藏 / 使用 / 查看详情
- [ ] 5.5 /rewards /client /docs

## 阶段 6 · 代理商后台
- [ ] 6.1 代理首页 + 收益快报卡片
- [ ] 6.2 客户/邀请/收益/结算/素材/行业数据/设置 视觉统一
- [ ] 6.3 统一表格/筛选/弹窗/空状态

## 阶段 7 · 管理员后台
- [ ] 7.1 数据大盘（KPI 卡 + 趋势图 + 系统状态 + 告警）
- [ ] 7.2 各管理页视觉统一（用户/订单/任务/模型/套餐/日志/角色/配置中心/站点/运营…）
- [ ] 7.3 初始化向导 / 上线体检 / UAT 引导式空状态，"小白一眼知道下一步"
- [ ] 7.4 统一表格/筛选/弹窗/空状态/Toast

## 阶段 8 · 全站 UI/UX 巡检 + 验收
- [ ] 8.1 巡检：拥挤/错位/边界不齐/文字重叠/模块重叠/横向滚动
- [ ] 8.2 巡检：按钮/圆角/图标一致；选中态边距均衡；状态（hover/active/focus/disabled/loading）完整
- [ ] 8.3 `pnpm --dir web build`
- [ ] 8.4 `cd server && go test ./...`
- [ ] 8.5 关键页面 HTTP 200 + 关键 API 200
- [ ] 8.6 Playwright 桌面端截图/点击；Light + Dark；控制台无报错；无横向滚动
- [ ] 8.7 截图归档 `output/playwright/figma-full-integration/`

---

## 进度日志
- 2026-06-02：完成项目摸底、设计稿分析、当前前端分析；建立备份 tag 与本 checklist。
- 2026-06-02：阶段1 首页核心完成 —— 用 `--shell-w` 统一全部模块宽度；插入 stats 分区消除"双 Hero"相邻感、studio 展示降高降级；补 industries/faq/cta/footer 设计稿节奏；主标题 82→62px 两行收敛。强保留项（导航/六大入口/体验面板）全保留，零功能删减。Light/Dark 双主题、无横向滚动、无控制台报错（截图已确认）。
- 2026-06-02：阶段2 登录页 login.vue 按设计稿重写 —— 左深色品牌区（金色氛围+引言+数据条）+ 右浅色表单（label/金色 focus ring/loading 态），保留 authSettings 开关/验证码/人机验证/submitAuth/forgotPassword 全部逻辑。
- ⚠️ 技术债（阶段0待处理）：`main.css:1662` 有 `:where(h1,h2,h3,h4,strong,...) { color: var(--ds-heading) !important }`，会把**深色区域的 strong/标题强制成深色**。深色区文字需 scoped `!important` 覆盖；后续工作台/后台深色块都要注意。建议阶段0去掉该 `!important` 或缩小选择器范围。
- 2026-06-02：前端 `pnpm --dir web build` 通过、后端 `go test ./...` 通过。
- 2026-06-02：阶段3 用户工作台核查 —— 右侧操作区五段式（输入/参数/预览/进度·最近任务/结果操作）此前已完整实现，工具切换与专属字段（电商类目·输出类型、视频时长·运镜等）正常、左侧栏强保留、作品为视觉主角。本次收敛 `.studio-head h1`（48→30px）使内页标题克制。无横向滚动/控制台报错。
- 2026-06-02：**Playwright 全量巡检** —— 写 `scripts/figma-shots.cjs`，用 build 产物预览遍历 **72 个页面**：全部无横向滚动、无控制台错误、无异常重定向（仅 `/industry-selection` 因需登录被守卫重定向，非 bug）。截图归档 `output/playwright/figma-full-integration/light/`。
- 2026-06-02：阶段4 资产页 —— works/billing/account/orders 视觉确认良好；修复 **billing/account/orders 钱包余额浮点显示 bug**（`14352.39999999998` → `formatPoints` 千分位+1位小数 → `14,352.4`）。其余资产页（projects/favorites/security/external-keys/affiliate/repair/upscale）走统一 `px-*` 组件、巡检健康。
- 2026-06-02：阶段5/6/7 代表页确认专业统一 —— 市场（`EcosystemMarketplace`：搜索/5分类筛选/卡片[图标·状态·分类·名称·描述·标签·积分·收藏·使用]/空状态/skeleton，符合"成熟卡片市场"）；代理商（KPI+渠道图+渠道站点+权限边界+收益概览）；管理员（大盘 KPI+趋势+告警+排行；初始化向导 PROGRESS 9/10+分步卡片，符合"小白一眼知道下一步"；配置中心 9 tab 完整）。强保留左侧栏在所有内页均在。
- 2026-06-02：**dark 全量巡检** 72 页同样全部健康（无横向滚动/重定向/控制台错误），截图归档 `dark/`；余额修复在 dark 下验证（account/workspace 显示 14,352.4）。
- 2026-06-02：**最终验收通过** —— `pnpm --dir web build` ✅、`go test ./...` ✅；关键 API 200（health/config/creator-tools/payment-plans/scenes）；关键页面 200（/ /login /register /market /showcases /docs）；Playwright light+dark 各 72 页截图归档 `output/playwright/figma-full-integration/`。阶段 1-8 全部完成。

## 方向调整（2026-06-02 晚）：全站 1:1 Figma 重做
- 用户最新决策：整个前端 **1:1 还原 Figma**（视觉随 Figma：暖金 #B07A1E + 近白；但**保留工作台左侧栏 + 首页六大入口**；Figma 没画的页面套同款设计系统；不丢功能）。
- ✅ 接入 **Tailwind 4**（`@tailwindcss/vite`）+ 移植 Figma 设计系统到 `app/assets/css/tailwind.css`（金/stone 全色阶 + 语义 token + `@theme`，dark 桥接到项目 `data-theme`）。
- ✅ **CSS @layer 共存架构**：`main.css` 归入 `legacy` 层（高于 preflight 保护旧页面 class、低于 utilities 让 Figma 类生效）——新旧页面共存不互相破坏（已截图验证旧首页正常）。
- ✅ **登录页/注册页完成 1:1 Figma**（Tailwind 类直接复用、Motion→CSS 动画、保留真实登录/注册逻辑与三种登录方式/验证码/人机验证）。
- ⚠️ 运行方式变更：因 pnpm store 不一致，**preview MCP 不可用**；改用 Bash 常驻 `./node_modules/.bin/nuxt dev`（端口 3000）+ `scripts/shot-one.cjs`（Playwright 单页截图）验证。`web/.npmrc` 已固定 store-dir。
- ✅ 2026-06-03：**修复 preview MCP**。根因：`web/pnpm-workspace.yaml` 的 `allowBuilds` 里 `@tailwindcss/oxide` 写的是占位符 `set this to true or false` 而非 `true`，pnpm 11 拦截该原生包构建脚本并以 `ERR_PNPM_IGNORED_BUILDS` 退出码 1，致 preview 的 `pnpm install` 失败。改为 `@tailwindcss/oxide: true`（连同 `@parcel/watcher`/`esbuild` 全 `true`）后 `pnpm install` 退出 0、oxide 构建成功。`.claude/launch.json`（name `web` → `pnpm --dir web dev`，端口 3000）已可用，`preview_start` 正常启动。**两种验证方式现都可用**：preview MCP（`preview_start`/`preview_logs`/`preview_screenshot` 等）或 Bash dev + `shot-one.cjs`（带 token 截需登录页：`dev-access-token`）。注意：preview 与 Bash dev 都占 3000，二选一，启 preview 前先 `lsof -ti tcp:3000 | xargs kill`。
- 待办（逐页 1:1）：~~首页 Landing~~（✅）、~~工作台 Workspace~~（✅ 保留旧侧栏）、~~WorkspaceHome~~（⏭️ 见下，不单独拆路由）、~~MyWorks~~（✅ /works）、~~WorkDetail~~（✅ /works/:id）、~~Gallery~~（✅ /gallery）、~~Billing/Orders/Profile~~（✅）、Agent×3、Admin×9、错误页；之后 Figma 未画的 ~48 页套用同款设计系统。
- ✅ 全站 `--ds-*` token 覆盖为 Figma 暖金/近白（light+dark），**72 页全部已是 Figma 配色**（含未迁移页）。
- ✅ 修复 pnpm store 折腾导致的 node_modules 损坏（`pnpm install --force`，lru-cache/pkg-types 入口已恢复），dev 稳定。
- 2026-06-03：**首页 Landing 1:1 完成** —— `LandingPage.vue` 按 `Landing.tsx` 重写：固定深色导航（4 锚点+主题切换+登录+免费试用）、3D 浮卡 Hero、stats 数字滚动、双行 marquee、features 图文交错、industries 网格、pricing 三档（中间高亮）、faq 折叠、cta、footer。Motion→CSS、lucide-vue-next、根 `fx`。接真实逻辑：锚点平滑滚动、主题切换接 `useThemeMode`、`app_name` 取 `/api/public/config`、CTA/footer 走真实路由。**强保留**：新增「六大能力入口」分区（真实路由 /workspace /repair /upscale /projects /works /billing）。配图复用本地 `generated-showcases`（在地化、无外网依赖）。
  - 踩坑记录（后续页通用）：① **legacy 强制标题色**——`tailwind.css` 的 `@layer base` 内加 `.fx-dark :is(h1,h2,h3,h4,strong){color:#fff!important}` 覆盖 `main.css:1661` 的 `:where(...){color:var(--ds-heading)!important}`（base 层早于 legacy，important 下更早 layer 优先），深色分区标题加 `.fx-dark`，渐变文字用子级 `<span class="text-transparent">` 不受影响。② **别用 Vue scoped `:global(.x) [y]`**——会被误编译成 `.x`（丢后代），我把类加在 `<html>` 上直接令整页 `opacity:0` 全白；改用元素自身 class。③ **滚动入场要对截图友好**——改为「默认可见 + IntersectionObserver 触发一次性入场动画」、数字默认即最终值（仅真实滚动进入视口才归零+滚动）；不要「先隐藏再用定时器显示」，否则与 `shot-one.cjs` 固定 900ms 截图窗口竞态（表现为 dark 偏暗/空白）。Hero 入场是纯 CSS（首帧即起，不等 onMounted），缩到 ≤0.5s 即可在 900ms 内落定。
  - 验收：`shot-one.cjs` light+dark 全页——无横向滚动、无控制台报错、深色区白标题正确、6 张 3D 卡与各分区完整；截图归档 `output/figma-landing/`。
- 2026-06-03：**工作台 Workspace generate 视图 1:1 完成** —— `UserCreativeWorkspace.vue` 主工具视图按 `Workspace.tsx` 改成 Figma 2 栏：左=单一参数面板（提示词+字数/可用·沙箱 pill/工具专属字段[电商 类目·输出类型、视频 时长·运镜、需上传时上传区]/行业场景 chips/负向/模型卡含算力 badge/清晰度/画幅/数量 1·2·4·8/风格/高级参数 折叠 质量·步数）+ 底部 预计消耗·开始生成；右=结果区(结果预览·N张/空·生成中·已生成 网格 hover 操作[查看·下载·收藏·复用]/重新生成·下载·高清放大)+底部 最近任务(彩色状态点)。**强保留** `PixelShell` 侧栏。资源视图（模型库/提示词库/任务/下载/流水）保留并改为全宽（移除旧右侧 aside）。
  - 实现方式（低风险）：**只动 `<template>` 的生成分支 + 追加 ws-* 样式 + 少量脚本增补**（新增 `industry` 字段并入 `buildPrompt`、`showAdvanced/advStrength/advSteps`、`industries/countOptions`、`taskDotClass`；图标增 ChevronRight/Maximize2/Sliders、删未用 ListChecks），**全部真实逻辑/API（submitTool·selectModel·uploadAsset·refreshStudioData·useFetch 数据源）原样未改**。`.studio-grid` 由两列改单列。旧生成分支的 `.tool-workspace/.studio-label/...` 等样式变为无用但无冲突（保留）。
  - 验收：带 `dev-access-token`（本地 `POST /api/auth/login/email` 任意账号即得）`shot-one.cjs` 截 `/workspace`(light+dark)、`?tool=ecommerce`、`?tool=models`——2 栏布局、真实余额 5,467 点·真实模型·真实任务 #327-331·真实结果图；电商专属字段与按钮文案随工具切换正确；模型库全宽卡片市场正常；无横向滚动/控制台报错。截图归档 `output/figma-landing/workspace-*.jpg`。
- 2026-06-03：**作品页 MyWorks 1:1 完成** —— `web/app/pages/works.vue` 按 `MyWorks.tsx` 重写：头部(我的作品+总数+继续创作)、tabs(全部/收藏/最近)、工具栏(搜索+场景 chips+网格·列表切换)、批量条(选中时 下载/收藏/取消)、网格(4 列卡片：勾选框+hover 操作 下载·收藏·复用+信息 标题·场景·尺寸·日期+收藏点)、列表(表格 名称·行业·模型·尺寸·日期·操作)、空状态。保留 `PixelShell` 侧栏、auth 守卫、真实 `/api/me/works` 数据与 favorite API、`studioSceneLabel`。lucide-vue-next + scoped CSS（`--ds-*` token，未用 Tailwind 工具类，避免 fx 包裹背景问题）。卡片点击暂为开图预览（详情页 WorkDetail 接好后切到 `/works/:id`）。批量删除/加项目暂缺后端接口，以 下载/收藏 替代。
  - 验收：`shot-one.cjs` `/works`(light+dark) + 交互(列表视图/勾选批量条)——15 件真实作品、真实图/场景/尺寸/日期、网格列表两视图、批量条正常；无横向滚动/控制台报错。截图归档 `output/figma-landing/works-*.jpg`。
- 2026-06-03：**账户组 Billing/Orders/Profile 1:1 完成**（均 PixelShell 侧栏 + 真实 API）。
  - `billing.vue`（Billing.tsx）：余额卡(真实钱包 5,467)、tabs 订阅套餐/购买积分、积分包用真实 `/api/payment/plans`、支付方式用真实 `enabledProviders`、购买/订阅走真实 `POST /api/me/recharge-orders`(订阅价当充值)、套餐权益对比表(静态)；创建后跳 `/orders` 完成沙箱支付。
  - `orders.vue`（Orders.tsx）：汇总卡(余额/累计消费/流水 真实计算)、搜索+状态筛选、订单表(真实单号/状态徽章/可展开详情)+ **沙箱支付** `POST /api/payment/orders/:no/sandbox-pay`、分页(首屏 12)、下方保留**积分流水**(真实 `/api/wallet/transactions`)。
  - `account.vue`（Profile.tsx）：4 tab——基本信息(真实 `/api/me/profile` nickname/avatar/bio/locale/theme + `PUT` 保存)、账号安全(卡片链到真实 `/security`)、API Key(指向真实 `/external-keys`，不伪造密钥)、通知设置(本地开关，UI-only)。
  - ⚙️ **验证方式说明**：preview MCP 在 3000 跑的是带网关代理，直连 curl/Playwright 会被 426 拒；批量验证仍用「Bash 常驻 `nuxt dev` + `shot-one.cjs`」（含 token/主题/全页/溢出/报错检测），与 preview 互斥（都占 3000）。本组 light/dark 截图归档 `output/figma-landing/{billing,orders,account}-*.jpg`，无横向滚动/控制台报错。
- 2026-06-03：**works 组 1:1 完成**（含路由）。`works.vue` → `works/index.vue`（MyWorks，卡片点击进详情 `/works/:id`；注意移动后 utils 导入要从 `../utils` 改 `../../utils`）；新增 `works/[id].vue`（WorkDetail：从 `/api/me/works` 按 id 取真实作品，图+下载/收藏/分享/再次生成、正向提示词复制、生成参数[模型/场景/画幅/任务#/积分]、图像工具链到 /upscale·/repair·/workspace、同类作品）；新增 `gallery.vue`（Gallery 案例广场：本地 `generated-showcases` 灵感网格 + 标签/搜索，PixelShell+auth）。验证 `/works`、`/works/331`、`/gallery` light/dark 全部 errors:[]、无横向滚动；截图归档 `output/figma-landing/{workdetail,gallery}-*.jpg`。
- 2026-06-03：**agent 组 Overview/Clients/Earnings 1:1 完成**（agent 侧栏强保留 + 真实 API）。`agent/index.vue`（AgentOverview 业务概览）：4 KPI(真实 `/api/agent/overview` profile+customers)、收益趋势 **SVG 面积图**、推广绩效进度条、最新客户表(真实 customers nickname/recharge/task)、快捷入口。`agent/customers.vue`（AgentClients 客户管理）：3 KPI、搜索、客户表(真实字段 nickname/recharge_amount/task_count，不伪造 email/佣金)。`agent/earnings.vue`（AgentEarnings 收益统计）：4 KPI(真实 records 聚合 待结算/已结算)、月度 **CSS 柱图**、佣金明细表(真实 `/api/affiliate/records` from_user/commission/status/level)、结算 CTA。recharts→CSS/SVG 图表。验证 light/dark errors:[]，截图 `output/figma-landing/agent-*.jpg`。其余 agent 子页(invites/settlements/assets/industry-data/settings)保持同款设计系统。
- 2026-06-03：**WorkspaceHome 不单独拆路由（决策）**。Figma 中 `/workspace`=仪表盘、`/workspace/generate`=工作室；本项目 `/workspace`=工作室（**强保留**侧栏 + 全套 `?tool=` 工具导航 + 落地页/六大入口 CTA 均指向它）。拆成 `workspace/index.vue`(仪表盘)+`workspace/generate.vue`(工作室) 会牵动共享 `pixelNav` 侧栏链接与大量入口、风险高且易破坏强保留流；其快捷入口/模板/统计/最近作品也已被 Landing + 工作室 + /works 覆盖。故保持 `/workspace`=工作室不动。若需要仪表盘，可后续显式拆分并同步更新 pixelNav 与所有 `/workspace` 链接。

- 2026-06-03：**admin 组进度（5/9 1:1）+ 错误页完成**。
  - ✅ 数据大盘 `admin/dashboard.vue`（AdminOverview）：4 KPI(真实 `/api/admin/dashboard` overview)、7 日趋势 **SVG 双线图**、模型调用分布(真实 `model_routing_preview` 权重)、系统状态、最近告警、快捷入口。
  - ✅ `admin/users.vue`（UserManagement）：4 KPI(真实统计)、搜索/语言筛选、用户表(真实 `/api/admin/users`：头像/昵称/邮箱/手机/语言/注册时间)。
  - ✅ `admin/orders.vue`（OrderManagement）：4 KPI(真实聚合)、搜索/状态筛选、订单表(真实 `/api/admin/orders`：单号/用户/渠道/金额/积分/状态/时间)+分页。
  - ✅ `admin/tasks.vue`（TaskRecords）：4 KPI(成功率)、类型/状态筛选、任务表(真实 `/api/admin/tasks`：#id+提示词/类型/节点/张数/分辨率/状态/时间)+分页。
  - ✅ `admin/logs.vue`（SystemLog）：3 KPI、模块筛选、日志表(真实 `/api/admin/logs`：时间/操作人/操作/模块/IP)+分页。
  - ✅ 追加完成 `admin/plans.vue`（PlanConfig：静态订阅档位卡 + **真实 `/api/payment/plans` 积分包表** + 统计 + 新增弹窗，写入提示走运营设置/后端，不伪造）、`admin/roles.vue`（RolePermission：**真实 `/api/admin/roles`** 角色列表 + 权限矩阵按域分组中文标签 check/×）、`admin/models.vue`（ModelConfig：**真实 `/api/admin/models` 节点卡**含接入类型/代号/权重/超时/重试/能力，toggle/添加提示走模型路由/后端）。→ **admin 8/9 1:1 完成**（dashboard/users/orders/tasks/logs/plans/roles/models）。
  - ⏭️ **`config-center`（配置中心）刻意保留现有实现，不做 1:1**：当前是 1291 行的关键配置工具，含 **draft/publish/validate/test/reset/rollback/versions/audit** 完整生命周期；Figma 的 ConfigCenter 只是简化静态表单（无此生命周期）。强行 1:1 会**丢失发布/回滚等关键功能，违反「不丢功能」铁律**，故保留（其已使用 Figma 设计 token）。其余 ~19 个 admin 子页本就 Figma 未画，保持同款设计系统。
  - ✅ **错误页**：`[...slug].vue`（404 catch-all）与 `app/error.vue`（按 statusCode 切 404/403/500/503）均按 `states/ErrorPages.tsx` 还原（大号错误码 + 图标 + 双按钮）。
  - ✅ **生产构建通过** `pnpm --dir web build`（BUILD_EXIT=0），覆盖全部已改页面。

- 2026-06-03：**首页导航按用户偏好换回原 `proto-nav`**。`LandingPage.vue` 保留 Figma 的 Hero/分区，但顶部导航从 Figma 固定深色条改回原来的**圆角磨砂悬浮栏**（logo+副标题 + 工作台/市场[mega-menu 智能体·工具·技能]/案例库/奖励/客户端/文档 图标链接 + 登录/开始创作）。从 git `HEAD:web/app/components/LandingPage.vue`(c2d39db) 取回精确 proto-* 模板与样式，包进 `.lp-navwrap`(fixed 居中悬浮) 叠在深色 Hero 上；链接对接现路由（工作台→/workspace、案例库→/showcases、市场→/market 及子页、奖励/客户端/文档）。移除 Figma 版的主题切换按钮（全站已有 `AppThemeToggle` 悬浮按钮）。**+ 智能隐藏**：`navHidden` ref + passive scroll(rAF 节流) 监听滚动方向——下滑收起(`.lp-navwrap--hidden` translateY(-130%))、上滑/近顶(<80px)出现，0.32s 过渡；onBeforeUnmount 清理监听。light/dark + 下滑/上滑交互截图验证通过、无报错。

- 2026-06-03：**滚动卡顿根因修复 = 图片体积**（用户反馈「滑动快了卡卡的、不丝滑」）。诊断：`web/public/generated-showcases/*-hero.png` 单张约 **2.1MB**（46 张共 99MB），首页/案例库/市场会一次性加载 25~30 张，几十 MB 的解码/绘制压垮滚动帧——非用户电脑问题。
  - **缩略图**：`sips -Z 1000 -s format jpeg -s formatOptions 80` 生成 `generated-showcases/thumb/*-hero.jpg`（46 张，单张 **~139KB**，共 6.3MB；缩 15×、降 93%），覆盖全部 hero 名称。
  - **统一改指缩略图**：`LandingPage.vue`(`showcase()`)、`utils/studioCatalog.ts`(36 处)、`pages/{gallery,account,projects}.vue` 共 39 处 `{name}-hero.png` → `thumb/{name}-hero.jpg`；版本化集 `generatedShowcaseGallery.ts` 非 `-hero` 故不动。全站已无原图 `-hero.png` 引用。1000px JPEG 在卡片/marquee/详情显示尺寸下仍清晰。
  - **其余降帧开销**：内容图加 `decoding="async"`；导航磨砂 `backdrop-filter` 18px→12px、市场菜单→10px；Hero/CTA 光晕模糊 130/120px→100/90px。
  - **未采用 `content-visibility:auto`**：会让离屏重区块按需渲染、快速滚动时动态改变滚动高度反而更跳（正是用户痛点），且破坏全页截图与本文件「默认可见」约定；根因已由缩略图解决，故移除。
  - 验证：首页滚动加载后全部缩略图清晰渲染（marquee 16 + features 3 + industries 6）；`/showcases` 30+ 卡片缩略图正常；`errors:[]`、无横向滚动。截图 `output/figma-landing/{home-scrolled,showcases-thumb}.jpg`。

### 如何继续逐页 1:1（交接指引）
0. **起后端（admin/需登录页必需，进程在会话间会被终止需重启）**：`cd server && APP_ENV=local APP_PORT=8081 AUTH_LOCAL_DEV_ENABLED=true PAYMENT_SANDBOX_ENABLED=true MODEL_SERVICE_ENABLED=true APP_E2E_RATE_LIMIT_BYPASS=true nohup go run ./cmd/api > /tmp/image-site-api.log 2>&1 &`（健康检查 `curl 127.0.0.1:8081/api/health`；`/api/auth/me` 带 `Authorization: Bearer dev-access-token` 应返回 roles 含 admin）。
1. 起 dev：`cd web && CI=true nohup ./node_modules/.bin/nuxt dev --port 3000 --host 127.0.0.1 > /tmp/nuxt-dev.log 2>&1 &`（**不要用 preview MCP**，pnpm 不兼容）。
2. 截图验证：`NODE_PATH=/Users/tangjr/.npm/_npx/31e32ef8478fbf80/node_modules node scripts/shot-one.cjs <route> <light|dark> <token> <out.jpg>`
3. 转换模式：照 `web/app/pages/login.vue`、`register.vue`（已完成的 1:1 样板）。Figma 源码在 `网站设计稿制作/src/app/pages/`。Tailwind 类直接复用，根容器加 `fx` class，Motion→CSS，lucide-react→lucide-vue-next，保留现有 `<script setup>` 的真实 API 逻辑，带侧栏的页面用现有 `<PixelShell>`。
4. 需要登录的页面：先用真实 API 登录拿 token（`POST /api/auth/login/email`，本地任意账号），写入 cookie/localStorage `image_site_token`。
</content>
</invoke>
