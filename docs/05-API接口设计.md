# API / 接口设计文档

## 1. 通用约定

### 1.1 Base URL

- 本地 API：`http://127.0.0.1:8081`
- 前端通过 `NUXT_PUBLIC_API_BASE` 配置。

### 1.2 统一响应

```json
{
  "code": 0,
  "message": "ok",
  "data": {}
}
```

错误响应：

```json
{
  "code": 40001,
  "message": "未登录或登录已失效",
  "data": null
}
```

### 1.3 鉴权

- Token 名称：`image_site_token`。
- 前端可存在 cookie/localStorage。
- 生产优先 HttpOnly + Secure Cookie。
- 管理员接口必须通过 `RequireAdmin`。
- 超级管理员接口必须通过 `RequireSuperAdmin`。

### 1.4 状态码

| HTTP | 说明 |
| --- | --- |
| 200 | 成功 |
| 400 | 参数错误 |
| 401 | 未登录或 token 无效 |
| 403 | 权限不足 |
| 404 | 资源不存在 |
| 409 | 状态冲突/重复操作 |
| 429 | 频率限制 |
| 500 | 服务端错误 |

## 2. 公共接口

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/api/health` | 健康检查 |
| GET | `/api/public/config` | 公开站点配置 |
| GET | `/api/public/runtime-status` | 运行状态 |
| GET | `/api/payment/channels` | 支付渠道 |
| GET | `/api/payment/plans` | 套餐列表 |
| GET/POST | `/api/payment/callback/:provider` | 支付回调 |
| GET | `/api/membership/tiers` | 会员档位 |
| GET | `/api/membership/me` | 当前会员权益 |
| POST | `/api/membership/subscribe` | 订阅会员 |
| GET | `/api/realname/status` | 实名状态 |
| POST | `/api/realname/verify` | 实名验证 |

## 3. 初始化接口

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/api/setup/status` | 初始化状态 |
| POST | `/api/setup/test-database` | 测试数据库 |
| POST | `/api/setup/test-redis` | 测试 Redis |
| POST | `/api/setup/complete` | 完成初始化 |

## 4. 鉴权接口

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/api/auth/captcha/config` | 验证码配置 |
| POST | `/api/auth/captcha/verify` | 验证码校验 |
| POST | `/api/auth/register` | 注册 |
| POST | `/api/auth/login/email` | 邮箱登录 |
| POST | `/api/auth/login/phone` | 手机登录 |
| POST | `/api/auth/login/wechat` | 微信登录 |
| POST | `/api/auth/forgot-password` | 发送找回密码 |
| POST | `/api/auth/reset-password` | 重置密码 |
| POST | `/api/auth/logout` | 登出 |

生产要求：

- 注册、登录、找回密码必须接真实验证码/人机验证策略。
- 微信登录不能使用 mock。
- 找回密码 token 只保存哈希。
- 封禁用户和 token version 变更必须立即生效。

## 5. 用户账户接口

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/api/me/profile` | 个人资料 |
| PUT | `/api/me/profile` | 更新资料 |
| PUT | `/api/me/avatar` | 更新头像 |
| GET | `/api/me/wallet` | 钱包 |
| GET | `/api/me/wallet/transactions` | 钱包流水 |
| GET | `/api/me/recharge-orders` | 充值订单 |
| POST | `/api/me/recharge-orders` | 创建充值订单 |
| GET | `/api/me/works` | 我的作品 |
| GET | `/api/me/works/:id` | 作品详情 |
| POST | `/api/me/works/:task_id/favorite` | 收藏/取消收藏 |
| POST | `/api/me/works/:task_id/publish` | 发布作品 |
| DELETE | `/api/me/works/:task_id` | 删除作品 |
| GET | `/api/me/favorites` | 我的收藏 |
| GET | `/api/me/settings` | 偏好设置 |
| PUT | `/api/me/settings` | 更新设置 |
| GET | `/api/me/security/mfa` | MFA 状态 |
| PUT | `/api/me/security/mfa` | MFA 设置 |
| GET | `/api/me/external-keys` | 外部密钥列表 |
| POST | `/api/me/external-keys` | 创建密钥 |
| PUT | `/api/me/external-keys/:id` | 更新密钥 |
| POST | `/api/me/external-keys/:id/check` | 检测密钥 |
| DELETE | `/api/me/external-keys/:id` | 删除密钥 |

## 6. 用户工作台接口

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/api/user/tools` | 工具列表 |
| GET | `/api/user/models` | 可用模型 |
| GET | `/api/user/prompt-library` | 提示词库 |
| POST | `/api/user/prompt-library/favorite` | 收藏提示词 |
| GET | `/api/works` | 用户作品 |
| GET | `/api/works/:id` | 作品详情 |
| POST | `/api/works/:id/favorite` | 收藏作品 |
| POST | `/api/works/:id/reuse` | 复用参数 |
| GET | `/api/wallet/ledger` | 积分流水 |
| GET | `/api/orders` | 订单列表 |

## 7. 生成任务接口

| 方法 | 路径 | 类型 |
| --- | --- | --- |
| POST | `/api/image/generate` | 图片生成 |
| POST | `/api/image/image-to-image` | 图像生图 |
| POST | `/api/image/ecommerce` | 电商商品图 |
| POST | `/api/image/edit` | 图像编辑 |
| POST | `/api/image/inpaint` | 局部重绘 |
| POST | `/api/image/upscale` | 高清放大 |
| POST | `/api/image/repair` | 图像修复 |
| POST | `/api/image/restore` | 图像修复别名 |
| POST | `/api/image/remove-background` | 背景移除 |
| POST | `/api/image/background-replace` | 背景替换别名 |
| POST | `/api/video/generate` | 视频生成 |
| POST | `/api/text/generate` | 文字生成 |
| POST | `/api/web/generate` | 网站生成 |
| GET | `/api/tasks` | 任务列表 |
| POST | `/api/tasks` | 创建通用任务 |
| GET | `/api/tasks/:id` | 任务详情 |
| GET | `/api/tasks/:id/media` | 任务媒体 |
| GET | `/api/tasks/:id/download` | 下载结果 |
| POST | `/api/tasks/:id/retry` | 重试 |

创建任务请求建议：

```json
{
  "prompt": "商业女装主图，干净背景",
  "negative_prompt": "低清晰度，变形",
  "model_id": "image-pro",
  "resolution": "1024x1024",
  "generate_count": 1,
  "params": {
    "aspect_ratio": "1:1",
    "quality": "2K",
    "style": "轻奢电商"
  }
}
```

## 8. 媒体接口

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| POST | `/api/media/upload` | 上传图片/素材 |

生产要求：

- 限制大小。
- 校验扩展名和 magic bytes。
- 禁止 SVG 脚本风险。
- 生成安全访问 URL。

## 9. 市场生态接口

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/api/market/agents` | 智能体市场 |
| GET | `/api/market/tools` | 工具市场 |
| GET | `/api/market/skills` | 技能市场 |
| GET | `/api/market/models` | 模型市场 |
| GET | `/api/market/prompts` | 提示词市场 |
| GET | `/api/market/templates` | 模板市场 |
| GET | `/api/market/recent` | 最近使用 |
| POST | `/api/market/items/:id/favorite` | 收藏市场项 |
| POST | `/api/market/items/:id/use` | 使用市场项 |
| GET | `/api/user/agents` | 用户智能体 |
| POST | `/api/user/agents/:id/run` | 运行智能体 |
| GET | `/api/user/skills` | 用户技能 |
| POST | `/api/user/skills/:id/run` | 运行技能 |
| GET | `/api/rewards/programs` | 奖励计划 |
| POST | `/api/rewards/submissions` | 投稿 |
| GET | `/api/user/reward-submissions` | 我的投稿 |
| GET | `/api/client/releases` | 客户端版本 |

## 10. 代理接口

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/api/agent/overview` | 代理概览 |
| GET | `/api/agent/applications` | 申请记录 |
| POST | `/api/agent/applications` | 提交申请 |
| GET | `/api/agent/customers` | 客户列表 |
| GET | `/api/agent/customer-works` | 客户作品 |
| GET | `/api/agent/domains` | 域名列表 |
| POST | `/api/agent/domains` | 添加域名 |
| PUT | `/api/agent/profile` | 代理资料 |
| PUT | `/api/agent/branding` | 品牌设置 |
| PUT | `/api/agent/pricing` | 定价设置 |
| GET | `/api/agent/settlements` | 结算记录 |
| GET | `/api/agent/promo-assets` | 推广素材 |
| POST | `/api/agent/promo-assets` | 新增素材 |
| POST | `/api/agent/promo-assets/:id/track` | 素材追踪 |
| GET | `/api/agent/invites/qrcode` | 邀请二维码 |
| GET | `/api/affiliate/overview` | 返佣概览 |
| GET | `/api/affiliate/records` | 返佣记录 |
| GET | `/api/affiliate/invites` | 邀请链接 |
| POST | `/api/affiliate/withdraw` | 提现申请 |

## 11. 管理员接口

所有 `/api/admin/*` 都必须管理员权限。

| 模块 | 关键接口 |
| --- | --- |
| 设置 | `/api/admin/settings/public`、`/api/admin/settings/ai-label`、`/api/admin/settings/model-routing`、`/api/admin/settings/operations` |
| 配置中心 | `/api/admin/config-center`、draft、publish、versions、rollback、audit、validate、test、reset、export、import |
| 上线体检 | `/api/admin/onboarding`、`/api/admin/launch-readiness`、`/api/admin/launch-readiness/preflight` |
| 外部服务 | `/api/admin/external-services`、test、payment/sandbox-order、payment/simulate-callback、payment/orders |
| UAT | `/api/admin/uat`、consistency、prepare、cleanup、repair-ledger、report、acceptance-report、acceptance-bundle |
| 运营 | dashboard、users、orders、wallet-transactions、payment-callbacks、model-calls、notifications、logs |
| 任务 | `/api/admin/tasks`、export、`/api/admin/tasks/:id/retry` |
| 代理 | agents、agent-applications、agent-applications/:id/review、agent-domains |
| 返佣 | affiliate/records、affiliate/rules、affiliate/withdraws、withdraws/:id/review |
| 市场 | market 管理、connectors、reward-submissions |
| 模板模型 | templates、providers、models |
| 权限风控 | roles、risk-control、backups、artifacts/verification |

## 12. API 验收要求

1. 未登录访问用户接口返回 401。
2. 普通用户访问管理员接口返回 403。
3. 无效 token 返回 401。
4. 被封禁用户登录和接口访问失败。
5. 支付回调验签失败不入账。
6. 重复支付回调幂等。
7. 任务失败回滚积分或记录失败原因。
8. 上传非图片或伪装文件被拒绝。
9. 所有列表接口有分页或限制。
10. 所有敏感字段脱敏返回。

