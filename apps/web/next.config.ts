import type { NextConfig } from "next";

// ponytail: webpack — Turbopack fails on link:/workspace packages (vercel/next.js#92060)
const nextConfig: NextConfig = {
  output: "standalone",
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
