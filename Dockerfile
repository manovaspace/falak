# syntax=docker/dockerfile:1
# Build context: clients/fryto/ops (Bun monorepo). Host port 16001.

FROM node:24-alpine AS builder
COPY --from=oven/bun:1.4.0-alpine /usr/local/bin/bun /usr/local/bin/bun
WORKDIR /app

COPY package.json bun.lock .npmrc ./
COPY apps ./apps
COPY packages ./packages

# Isolated VPS build has no Manova workspace — swap workspace dependencies for published packages
RUN bun -e "\
const fs=require('fs');\
const p='apps/web/package.json';\
const j=JSON.parse(fs.readFileSync(p,'utf8'));\
j.dependencies['@manovaspace/tokens']='^0.1.3';\
j.dependencies['@manovaspace/ui']='^0.4.0';\
j.dependencies['@orbit/versioning']='^0.2.0';\
delete j.scripts.prebuild;\
delete j.scripts.predev;\
fs.writeFileSync(p, JSON.stringify(j,null,2)+'\\n');\
"

ENV NEXT_TELEMETRY_DISABLED=1
RUN --mount=type=secret,id=NPM_TOKEN,env=NPM_TOKEN \
    bun install --no-frozen-lockfile && bun run build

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
