import { TokenProvider } from "@manovaspace/ui";
import { OrbitTokensHead } from "@manovaspace/ui/server";
import type { Metadata, Viewport } from "next";
import { Vazirmatn } from "next/font/google";
import { DEFAULT_BRAND_PRIMARY } from "../lib/branding/palette";
import { brandTokens } from "../lib/tokens.generated";
import "./globals.css";
import { Providers } from "../shared/providers";

const vazirmatn = Vazirmatn({
  subsets: ["arabic", "latin"],
  display: "swap",
  variable: "--font-vazirmatn",
});

// The locale lives in localStorage, so the server cannot know it without a
// cookie or middleware. Apply it during HTML parsing, before the first paint,
// and let the client provider keep it in sync afterwards.
const localeBootstrap = `(function(){try{var l=localStorage.getItem("falak-locale");if(l==="en"||l==="fa"){document.documentElement.lang=l;document.documentElement.dir=l==="fa"?"rtl":"ltr"}}catch(e){}})()`;

// The cached tenant palette is a per-viewer convenience for the first paint.
// The script only accepts the exact declaration shape the theme writer emits,
// so a stale localStorage value cannot become arbitrary CSS.
const brandingBootstrap = String.raw`(function(){try{var o=localStorage.getItem("falak-branding:last");if(!o)return;var r=localStorage.getItem("falak-branding:"+o);if(!r)return;var c=JSON.parse(r).css;var ok=/^:root:root\{(?:--[a-z0-9-]+:#[0-9a-f]{6};)+\}\n\.dark\.dark\{(?:--[a-z0-9-]+:#[0-9a-f]{6};)+\}$/;if(typeof c!=="string"||!ok.test(c))return;var s=document.getElementById("falak-tenant-branding");if(!s){s=document.createElement("style");s.id="falak-tenant-branding";document.head.appendChild(s)}s.textContent=c}catch(e){}})()`;

export const metadata: Metadata = {
  title: "فلک · انبار، ساده و دقیق | Falak",
  description: "Falak Operations & Inventory Management System",
  icons: {
    icon: "/brand/falak-favicon.svg",
  },
};

export const viewport: Viewport = {
  width: "device-width",
  initialScale: 1,
  viewportFit: "cover",
  interactiveWidget: "resizes-content",
  themeColor: DEFAULT_BRAND_PRIMARY,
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
      <head>
        {/* Static strings, no user input: locale and cached tenant palette before paint. */}
        {/* biome-ignore lint/security/noDangerouslySetInnerHtml: the locale bootstrap is a constant script, not interpolated content. */}
        <script dangerouslySetInnerHTML={{ __html: localeBootstrap }} />
        {/* biome-ignore lint/security/noDangerouslySetInnerHtml: the branding bootstrap validates its cached CSS before applying it. */}
        <script dangerouslySetInnerHTML={{ __html: brandingBootstrap }} />
      </head>
      <body className={vazirmatn.className}>
        <OrbitTokensHead tokens={brandTokens} />
        <TokenProvider
          brandTokens={brandTokens}
          overridePath="/brand.tokens.json"
        >
          <Providers>{children}</Providers>
        </TokenProvider>
      </body>
    </html>
  );
}
