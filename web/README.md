# 生图网站前端

Nuxt 4 前端，包含落地页、用户端、代理商后台和管理员后台。

## 本地开发

```bash
cp .env.example .env
pnpm install
pnpm dev
```

默认访问：http://127.0.0.1:3000

## 生产构建

```bash
pnpm build
HOST=127.0.0.1 PORT=3000 node .output/server/index.mjs
```

关键变量：

- `NUXT_PUBLIC_API_BASE`：后端 API 地址
- `NUXT_PUBLIC_APP_NAME`：站点名称

## 验收

推荐从项目根目录运行：

```bash
bash scripts/verify-v1.sh
```
