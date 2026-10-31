import { TokenProvider } from "@manovaspace/ui";
import type { Metadata, Viewport } from "next";
import { Vazirmatn } from "next/font/google";
import { tokens } from "../lib/tokens.generated";
import "./globals.css";
import { Providers } from "./providers";

const vazirmatn = Vazirmatn({
  subsets: ["arabic", "latin"],
  display: "swap",
  variable: "--font-vazirmatn",
});

// The locale lives in localStorage, so the server cannot know it without a
// cookie or middleware. Apply it during HTML parsing, before the first paint,
// and let the client provider keep it in sync afterwards.
const localeBootstrap = `(function(){try{var l=localStorage.getItem("fryto-locale");if(l==="en"||l==="fa"){document.documentElement.lang=l;document.documentElement.dir=l==="fa"?"rtl":"ltr"}}catch(e){}})()`;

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
      <head>
        {/* Static string, no user input: applies the stored locale before paint. */}
        {/* biome-ignore lint/security/noDangerouslySetInnerHtml: the locale bootstrap is a constant script, not interpolated content. */}
        <script dangerouslySetInnerHTML={{ __html: localeBootstrap }} />
      </head>
      <body className={vazirmatn.className}>
        <TokenProvider initialTokens={tokens} overridePath="/theme.json">
          <Providers>{children}</Providers>
        </TokenProvider>
      </body>
    </html>
  );
}
