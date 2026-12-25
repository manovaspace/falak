# syntax=docker/dockerfile:1
# Build context: repository root (Falak Bun monorepo). Host port 10102.

FROM node:26.13.1-alpine AS builder
COPY --from=oven/bun:1.5.0-alpine /usr/local/bin/bun /usr/local/bin/bun
WORKDIR /app
ARG API_INTERNAL_URL=http://api:10101
ARG NEXT_PUBLIC_BUILD_ID=""
ARG NEXT_PUBLIC_APP_VERSION=""
ENV API_INTERNAL_URL=${API_INTERNAL_URL}
ENV NEXT_PUBLIC_BUILD_ID=${NEXT_PUBLIC_BUILD_ID}
ENV NEXT_PUBLIC_APP_VERSION=${NEXT_PUBLIC_APP_VERSION}

COPY package.json bun.lock bunfig.toml ./
COPY apps ./apps
COPY packages ./packages

# packages/versioning and packages/core are self-contained in repo
ENV NEXT_TELEMETRY_DISABLED=1
# Self-contained server for this image; host builds use plain `next start`.
ENV NEXT_STANDALONE=1
RUN bun install --frozen-lockfile && bun run build

FROM node:26.13.1-alpine AS runner
ARG NEXT_PUBLIC_BUILD_ID=""
ARG NEXT_PUBLIC_APP_VERSION=""
ENV NODE_ENV=production
ENV NEXT_TELEMETRY_DISABLED=1
ENV PORT=3000
ENV HOSTNAME=0.0.0.0
ENV NEXT_PUBLIC_BUILD_ID=${NEXT_PUBLIC_BUILD_ID}
ENV NEXT_PUBLIC_APP_VERSION=${NEXT_PUBLIC_APP_VERSION}

RUN addgroup --system --gid 1001 nodejs \
  && adduser --system --uid 1001 nextjs

COPY --from=builder --chown=nextjs:nodejs /app/apps/web/.next/standalone ./
COPY --from=builder --chown=nextjs:nodejs /app/apps/web/.next/static ./apps/web/.next/static
# Standalone does not copy public/; the brand icon, favicon and theme.json live there.
COPY --from=builder --chown=nextjs:nodejs /app/apps/web/public ./apps/web/public

USER nextjs
EXPOSE 3000
CMD ["node", "apps/web/server.js"]
