# syntax=docker/dockerfile:1
# Build context: clients/fryto/ops (Bun monorepo). Host port 16001.

FROM node:24-alpine AS builder
COPY --from=oven/bun:1.4.0-alpine /usr/local/bin/bun /usr/local/bin/bun
WORKDIR /app
ARG API_INTERNAL_URL=http://api:16000
ENV API_INTERNAL_URL=${API_INTERNAL_URL}

COPY package.json bun.lock bunfig.toml .npmrc ./
COPY apps ./apps
COPY packages ./packages

# packages/versioning and packages/core are self-contained in repo
ENV NEXT_TELEMETRY_DISABLED=1
RUN bun install --frozen-lockfile && bun run build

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
