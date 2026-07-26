import type { NextConfig } from "next";

// ponytail: webpack — same Turbopack + link: CSS issue as prose (vercel/next.js#92060)
const nextConfig: NextConfig = {
  output: "standalone",
  transpilePackages: ["@manovaspace/ui", "@manovaspace/tokens"],
  allowedDevOrigins: ["127.0.0.1"],
  images: {
    formats: ["image/avif", "image/webp"],
    deviceSizes: [384, 640, 750, 828, 1080],
    imageSizes: [48, 64, 96, 128, 256],
    minimumCacheTTL: 60 * 60 * 24 * 30,
  },
  webpack(config) {
    config.module.rules.push({
      test: /\.woff2$/i,
      type: "asset/resource",
    });
    return config;
  },
};

export default nextConfig;
