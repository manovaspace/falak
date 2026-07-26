"use client";

import { usePathname } from "next/navigation";
import type { ReactNode } from "react";

import { BottomTabBar } from "@/components/ops/bottom-tab-bar";
import { resolveNavTab } from "@/components/ops/nav-tabs";
import { useOpsChrome } from "@/components/ops/ops-chrome";
import { OpsHeader } from "@/components/ops/ops-header";

export function AppShell({ children }: { children: ReactNode }) {
  const pathname = usePathname();
  const tab = resolveNavTab(pathname);
  const { searchOpen } = useOpsChrome();
  const searchExtra =
    tab.id === "balance" && searchOpen
      ? "3.25rem" /* search field row */
      : "0px";

  return (
    <div
      className="fryto-ops mx-auto flex min-h-dvh w-full max-w-lg flex-col px-4 pb-[calc(4.5rem+env(safe-area-inset-bottom,0px))]"
      style={{
        paddingTop: `calc(3.5rem + env(safe-area-inset-top, 0px) + ${searchExtra})`,
      }}
    >
      <OpsHeader />
      <div className="mt-4 flex flex-1 flex-col gap-4">{children}</div>
      <BottomTabBar />
    </div>
  );
}
