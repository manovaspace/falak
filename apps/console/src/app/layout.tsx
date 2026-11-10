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

const localeBootstrap = `(function(){try{var l=localStorage.getItem("falak_console_locale");if(l==="en"||l==="fa"){document.documentElement.lang=l;document.documentElement.dir=l==="fa"?"rtl":"ltr"}}catch(e){}})()`;

export const metadata: Metadata = {
  title: "کنسول مدیریت فلک | Falak Staff Console",
  description: "Platform Administration Console for Falak System Owners",
};

export const viewport: Viewport = {
  width: "device-width",
  initialScale: 1,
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
        {/* biome-ignore lint/security/noDangerouslySetInnerHtml: constant locale bootstrap script */}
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
