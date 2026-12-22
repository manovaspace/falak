import { execFileSync } from "node:child_process";
import { createRequire } from "node:module";
import path from "node:path";
import { fileURLToPath } from "node:url";

import type { NextConfig } from "next";

const require = createRequire(import.meta.url);
const reactQueryDir = path.dirname(
  require.resolve("@tanstack/react-query/package.json"),
);
const queryCoreDir = path.dirname(
  require.resolve("@tanstack/query-core/package.json", {
    paths: [reactQueryDir],
  }),
);

const monorepoRoot = path.join(
  path.dirname(fileURLToPath(import.meta.url)),
  "../..",
);

const webPackageVersion: string = (
  require("./package.json") as { version: string }
).version;

function readGitShortSha(): string | undefined {
  try {
    const sha = execFileSync("git", ["rev-parse", "--short=7", "HEAD"], {
      cwd: monorepoRoot,
      stdio: ["ignore", "pipe", "ignore"],
      encoding: "utf8",
    }).trim();
    return sha || undefined;
  } catch {
    return undefined;
  }
}

// Build identity, computed once when the config loads.
const buildId: string | undefined =
  process.env.NEXT_PUBLIC_BUILD_ID?.trim() ||
  process.env.VERCEL_GIT_COMMIT_SHA?.slice(0, 7) ||
  readGitShortSha();
const buildTime: string =
  process.env.NEXT_PUBLIC_BUILD_TIME?.trim() || new Date().toISOString();
// Undefined means the runtime NODE_ENV rule applies.
const deployEnv: string | undefined =
  process.env.NEXT_PUBLIC_DEPLOY_ENV?.trim() ||
  (process.env.VERCEL_ENV === "production"
    ? "production"
    : process.env.VERCEL_ENV === "preview"
      ? "staging"
      : undefined);
const appVersion: string =
  process.env.NEXT_PUBLIC_APP_VERSION?.trim() || webPackageVersion;

const nextConfig: NextConfig = {
  env: {
    NEXT_PUBLIC_IS_VERCEL: process.env.VERCEL ? "true" : "false",
    NEXT_PUBLIC_VERCEL_ENV: process.env.VERCEL_ENV || "",
    NEXT_PUBLIC_APP_VERSION: appVersion,
    NEXT_PUBLIC_BUILD_TIME: buildTime,
    ...(buildId ? { NEXT_PUBLIC_BUILD_ID: buildId } : {}),
    ...(deployEnv ? { NEXT_PUBLIC_DEPLOY_ENV: deployEnv } : {}),
  },
  // Standalone output is only for the container image, which sets
  // NEXT_STANDALONE=1. Host builds use plain `next start`, which Next rejects
  // when standalone output is enabled.
  output:
    process.env.NEXT_STANDALONE === "1" && !process.env.VERCEL
      ? "standalone"
      : undefined,
  outputFileTracingRoot: monorepoRoot,
  // Pages moved into the module structure. Temporary (307) redirects keep old
  // bookmarks working while the new routes settle. Specific sources come first,
  // and the `:id` patterns exclude the names that now have pages of their own.
  async redirects() {
    return [
      {
        source: "/activity",
        destination: "/inventory/history",
        permanent: false,
      },
      {
        source: "/activity/items",
        destination: "/inventory/history",
        permanent: false,
      },
      {
        source: "/activity/:id((?!items$)[^/]+)",
        destination: "/inventory/history/:id",
        permanent: false,
      },
      {
        // The item filter is a sheet on /inventory/history now (manovaspace/falak#412).
        source: "/inventory/history/items",
        destination: "/inventory/history",
        permanent: false,
      },
      {
        source: "/catalog",
        destination: "/inventory/catalog/items",
        permanent: false,
      },
      {
        source: "/catalog/:kind",
        destination: "/inventory/catalog/:kind",
        permanent: false,
      },
      {
        source: "/receipts",
        destination: "/finance/transactions",
        permanent: false,
      },
      {
        source: "/finance/receipts",
        destination: "/finance/transactions",
        permanent: false,
      },
      {
        source: "/finance/expenses",
        destination: "/finance/transactions",
        permanent: false,
      },
      {
        // Tips moved into a sheet on /sales/day-closes (manovaspace/falak#1447).
        source: "/finance/tips",
        destination: "/sales/day-closes",
        permanent: false,
      },
      {
        source: "/reports",
        destination: "/inventory/reports",
        permanent: false,
      },
      { source: "/team", destination: "/org/members", permanent: false },
      { source: "/settings", destination: "/me", permanent: false },
      {
        source: "/settings/users",
        destination: "/org/members",
        permanent: false,
      },
      {
        source: "/settings/roles",
        destination: "/org/roles",
        permanent: false,
      },
      {
        source: "/settings/activity",
        destination: "/org/audit",
        permanent: false,
      },
      {
        source: "/settings/brand",
        destination: "/org/brand",
        permanent: false,
      },
      { source: "/profile", destination: "/me", permanent: false },
      {
        source: "/people/config",
        destination: "/people/kpi",
        permanent: false,
      },
      {
        source: "/people/:id((?!staff$|payroll$|kpi$|config$)[^/]+)",
        destination: "/people/staff/:id",
        permanent: false,
      },
    ];
  },
  async rewrites() {
    const apiOrigin = (
      process.env.API_INTERNAL_URL || "http://localhost:10101"
    ).replace(/\/$/, "");
    return [
      { source: "/api/v1/:path*", destination: `${apiOrigin}/api/v1/:path*` },
    ];
  },
  transpilePackages: [
    "@manovaspace/ui",
    "@manovaspace/tokens",
    "@manovaspace/versioning",
    "@falak/core",
    "@tanstack/react-query",
  ],
  // LAN phones/tablets hit via host IP (not localhost); wildcards avoid per-network edits
  allowedDevOrigins: [
    "*.fryto.localhost",
    "*.localhost",
    "fryto.falak.demo.manova.space",
    "*.falak.demo.manova.space",
    "*.falak.manova.space",
    "127.0.0.1",
    "localhost",
    "192.168.*.*",
    "10.*.*.*",
    "172.16.*.*",
    "172.17.*.*",
    "172.18.*.*",
    "172.19.*.*",
    "172.20.*.*",
    "172.21.*.*",
    "172.22.*.*",
    "172.23.*.*",
    "172.24.*.*",
    "172.25.*.*",
    "172.26.*.*",
    "172.27.*.*",
    "172.28.*.*",
    "172.29.*.*",
    "172.30.*.*",
    "172.31.*.*",
  ],
  turbopack: {
    root: monorepoRoot,
    resolveAlias: {
      "@tanstack/react-query": reactQueryDir,
      "@tanstack/query-core": queryCoreDir,
    },
  },
};

export default nextConfig;
