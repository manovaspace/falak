"use client";

import type { ReactNode } from "react";
import { MobileNav } from "./MobileNav";
import { NavRail } from "./NavRail";
import { ShellHeader } from "./ShellHeader";
import { StaffAuthGate } from "./StaffAuthGate";

export function ConsoleShell({ children }: { children: ReactNode }) {
  return (
    <StaffAuthGate>
      <div className="flex min-h-screen flex-col bg-background text-foreground">
        <ShellHeader />
        <div className="flex flex-1">
          <NavRail />
          <main className="flex-1 overflow-x-hidden p-4 pb-20 sm:p-6 lg:p-8 lg:pb-8">
            <div className="mx-auto max-w-7xl">{children}</div>
          </main>
        </div>
        <MobileNav />
      </div>
    </StaffAuthGate>
  );
}
