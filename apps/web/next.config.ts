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

const nextConfig: NextConfig = {
  env: {
    NEXT_PUBLIC_IS_VERCEL: process.env.VERCEL ? "true" : "false",
    NEXT_PUBLIC_VERCEL_ENV: process.env.VERCEL_ENV || "",
  },
  // Standalone output is only for the container image, which sets
  // NEXT_STANDALONE=1. Host builds use plain `next start`, which Next rejects
  // when standalone output is enabled.
  output:
    process.env.NEXT_STANDALONE === "1" && !process.env.VERCEL
      ? "standalone"
      : undefined,
  outputFileTracingRoot: monorepoRoot,
  async rewrites() {
    const apiOrigin = (
      process.env.API_INTERNAL_URL || "http://localhost:16000"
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
    "ops.fryto.localhost",
    "*.fryto.localhost",
    "*.localhost",
    "fryto-ops.demo.manova.space",
    "fryto.falak.demo.manova.space",
    "*.falak.demo.manova.space",
    "*.falak.manova.space",
    "127.0.0.1",
    "localhost",
    "192.168.1.121",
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
