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
        <TokenProvider initialTokens={tokens} overridePath="/theme.json">
          <Providers>{children}</Providers>
        </TokenProvider>
      </body>
    </html>
  );
}
