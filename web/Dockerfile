FROM node:22-alpine AS deps

WORKDIR /src
RUN corepack enable
COPY package.json pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile

FROM node:22-alpine AS builder

WORKDIR /src
RUN corepack enable
ARG NUXT_PUBLIC_API_BASE=http://127.0.0.1:8081
ENV NUXT_PUBLIC_API_BASE=$NUXT_PUBLIC_API_BASE
COPY --from=deps /src/node_modules ./node_modules
COPY . .
RUN pnpm build

FROM node:22-alpine AS runner

WORKDIR /app
RUN addgroup -S app && adduser -S app -G app
COPY --from=builder /src/.output ./.output

ENV HOST=0.0.0.0
ENV PORT=3000
ENV NODE_ENV=production

USER app
EXPOSE 3000

CMD ["node", ".output/server/index.mjs"]
