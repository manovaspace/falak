import path from "node:path";
import { fileURLToPath } from "node:url";

import type { NextConfig } from "next";

const monorepoRoot = path.join(path.dirname(fileURLToPath(import.meta.url)), "../..");

// ponytail: webpack — Turbopack fails on link:/workspace packages (vercel/next.js#92060)
const nextConfig: NextConfig = {
  output: "standalone",
  outputFileTracingRoot: monorepoRoot,
  transpilePackages: [
    "@fryto/ops-core",
    "@manovaspace/ui",
    "@manovaspace/tokens",
  ],
  allowedDevOrigins: ["127.0.0.1"],
  webpack(config) {
    config.module.rules.push({
      test: /\.woff2$/i,
      type: "asset/resource",
    });
    return config;
  },
};

export default nextConfig;
