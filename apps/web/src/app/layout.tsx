import {
  OrbitFontsHead,
  OrbitTokensHead,
  resolveInitialTokens,
} from "@manovaspace/ui/server";
import type { Metadata } from "next";

import { PersistentProviders } from "@/app/persistent-providers";

import "./globals.css";

export const metadata: Metadata = {
  title: "Fryto Ops",
  description: "Fryto restaurant inventory operations",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  const initialTokens = resolveInitialTokens();

  return (
    <html lang="en" dir="ltr" suppressHydrationWarning>
      <head>
        <OrbitFontsHead locale="en" />
      </head>
      <body suppressHydrationWarning>
        <OrbitTokensHead tokens={initialTokens} />
        <PersistentProviders initialTokens={initialTokens}>
          {children}
        </PersistentProviders>
      </body>
    </html>
  );
}
