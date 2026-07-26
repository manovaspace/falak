# syntax=docker/dockerfile:1
# Build context: clients/fryto/ops (pnpm monorepo). Coolify host port 16001.

FROM node:24-alpine AS builder
RUN corepack enable && corepack prepare pnpm@11.10.0 --activate
WORKDIR /app

COPY package.json pnpm-workspace.yaml pnpm-lock.yaml .npmrc ./
COPY apps ./apps
COPY packages ./packages

# Coolify build has no Manova workspace — swap link: for published @manovaspace/*
RUN node -e "\
const fs=require('fs');\
const p='apps/web/package.json';\
const j=JSON.parse(fs.readFileSync(p,'utf8'));\
j.dependencies['@manovaspace/tokens']='0.1.2';\
j.dependencies['@manovaspace/ui']='0.2.2';\
delete j.scripts.prebuild;\
delete j.scripts.predev;\
fs.writeFileSync(p, JSON.stringify(j,null,2)+'\\n');\
"

ENV NEXT_TELEMETRY_DISABLED=1
RUN pnpm install --no-frozen-lockfile && pnpm build

FROM node:24-alpine AS runner
ENV NODE_ENV=production
ENV NEXT_TELEMETRY_DISABLED=1
ENV PORT=3000
ENV HOSTNAME=0.0.0.0

RUN addgroup --system --gid 1001 nodejs \
  && adduser --system --uid 1001 nextjs \
  && mkdir -p apps/web/public

COPY --from=builder --chown=nextjs:nodejs /app/apps/web/.next/standalone ./
COPY --from=builder --chown=nextjs:nodejs /app/apps/web/.next/static ./apps/web/.next/static
# ponytail: no assets in public/ yet — mkdir above is enough for Next standalone

USER nextjs
EXPOSE 3000
CMD ["node", "apps/web/server.js"]
