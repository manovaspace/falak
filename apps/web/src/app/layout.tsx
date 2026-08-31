import {
  OrbitFontsHead,
  OrbitTokensHead,
  resolveInitialTokens,
} from "@manovaspace/ui/server";
import type { Metadata } from "next";
import { Silkscreen } from "next/font/google";
import { estedadFontClass } from "@/styles/fonts";

import { PersistentProviders } from "@/app/persistent-providers";

import "./globals.css";

const frytoPixel = Silkscreen({
  weight: "400",
  subsets: ["latin"],
  variable: "--fryto-font-pixel",
  display: "swap",
});

export const metadata: Metadata = {
  title: "Fryto Ops",
  description: "Fryto restaurant inventory operations",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  const initialTokens = resolveInitialTokens({ overrideFile: "theme.json" });

  return (
    <html
      lang="fa"
      dir="rtl"
      className={frytoPixel.variable}
      suppressHydrationWarning
    >
      <head>
        <OrbitFontsHead locale="en" />
        <OrbitFontsHead locale="fa" />
      </head>
      <body className={estedadFontClass} suppressHydrationWarning>
        <OrbitTokensHead tokens={initialTokens} />
        <PersistentProviders initialTokens={initialTokens}>
          {children}
        </PersistentProviders>
      </body>
    </html>
  );
}
