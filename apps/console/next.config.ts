import path from "node:path";
import { fileURLToPath } from "node:url";
import type { NextConfig } from "next";

const monorepoRoot = path.join(
  path.dirname(fileURLToPath(import.meta.url)),
  "../..",
);

const nextConfig: NextConfig = {
  env: {
    NEXT_PUBLIC_IS_VERCEL: process.env.VERCEL ? "true" : "false",
    NEXT_PUBLIC_VERCEL_ENV: process.env.VERCEL_ENV || "",
  },
  output:
    process.env.NEXT_STANDALONE === "1" && !process.env.VERCEL
      ? "standalone"
      : undefined,
  outputFileTracingRoot: monorepoRoot,
  async redirects() {
    return [
      {
        source: "/",
        destination: "/tenants",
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
};

export default nextConfig;
