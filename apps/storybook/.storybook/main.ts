import path from "node:path";
import { fileURLToPath } from "node:url";
import type { StorybookConfig } from "@storybook/react-vite";
import tailwindcss from "@tailwindcss/vite";
import { mergeConfig } from "vite";

const storybookDir = path.dirname(fileURLToPath(import.meta.url));
const appDir = path.resolve(storybookDir, "..");
const webSrcDir = path.resolve(storybookDir, "../../web/src");
const consoleSrcDir = path.resolve(storybookDir, "../../console/src");

const config: StorybookConfig = {
  stories: ["../src/**/*.stories.@(ts|tsx)", "../src/**/*.mdx"],
  staticDirs: ["../../web/public"],
  typescript: {
    reactDocgen: "react-docgen-typescript",
  },
  addons: [
    getAbsolutePath("@storybook/addon-docs"),
    getAbsolutePath("@storybook/addon-a11y"),
    getAbsolutePath("@storybook/addon-themes"),
  ],
  framework: {
    name: getAbsolutePath("@storybook/react-vite"),
    options: {},
  },
  async viteFinal(config) {
    return mergeConfig(config, {
      base: process.env.STORYBOOK_BASE ?? "/",
      plugins: [tailwindcss()],
      // apps/web uses jsx: "preserve" for Next.js; Vite compiles it directly.
      oxc: { jsx: { runtime: "automatic" } },
      resolve: {
        alias: [
          { find: "@falak/web", replacement: webSrcDir },
          { find: "@falak/console", replacement: consoleSrcDir },
          {
            find: "next/link",
            replacement: path.join(appDir, "src/shims/next-link.tsx"),
          },
          {
            find: "next/navigation",
            replacement: path.join(appDir, "src/shims/next-navigation.ts"),
          },
          {
            find: "next/font/google",
            replacement: path.join(appDir, "src/shims/next-font.ts"),
          },
        ],
        dedupe: ["react", "react-dom", "@tanstack/react-query"],
      },
    });
  },
};

export default config;

function getAbsolutePath(value: string): string {
  return path.dirname(
    fileURLToPath(import.meta.resolve(`${value}/package.json`)),
  );
}
