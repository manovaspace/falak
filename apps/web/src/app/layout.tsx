import { readFileSync } from "node:fs";
import { join } from "node:path";
import {
  defaultTokensRaw,
  mergeTokenOverridesRaw,
  parseTokenOverridePayload,
  tokensToRuntimeCss,
} from "@manovaspace/tokens";
import { TokenProvider } from "@manovaspace/ui";
import type { Metadata, Viewport } from "next";
import { Vazirmatn } from "next/font/google";
import "./globals.css";
import { Providers } from "./providers";

// The brand lives in public/theme.json. Resolving it here renders the variables
// server-side so the first paint is already branded, with no flash of defaults.
const tokens = mergeTokenOverridesRaw(
  defaultTokensRaw,
  parseTokenOverridePayload(
    JSON.parse(
      readFileSync(join(process.cwd(), "public", "theme.json"), "utf8"),
    ),
  ),
);

const vazirmatn = Vazirmatn({
  subsets: ["arabic", "latin"],
  display: "swap",
  variable: "--font-vazirmatn",
});

export const metadata: Metadata = {
  title: "فرایـتو · انبار، ساده و دقیق | Fryto Ops",
  description: "Fryto Operations & Inventory Management System",
  icons: {
    icon: "/favicon.svg",
  },
};

export const viewport: Viewport = {
  width: "device-width",
  initialScale: 1,
  maximumScale: 1,
  themeColor: "#b82132",
};

export default function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <html
      lang="fa"
      dir="rtl"
      suppressHydrationWarning
      className={vazirmatn.variable}
    >
      <body className={vazirmatn.className}>
        <style
          id="orbit-tokens-runtime"
          suppressHydrationWarning
          // biome-ignore lint/security/noDangerouslySetInnerHtml: the CSS is generated from the repo's own public/theme.json at build time, never from user input.
          dangerouslySetInnerHTML={{ __html: tokensToRuntimeCss(tokens) }}
        />
        <TokenProvider initialTokens={tokens} overridePath="/theme.json">
          <Providers>{children}</Providers>
        </TokenProvider>
      </body>
    </html>
  );
}
