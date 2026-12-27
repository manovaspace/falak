"use client";

import { useShellMenuState } from "@manovaspace/ui";
import type { ReactNode } from "react";
import { NavRail } from "./NavRail";
import { ShellHeader } from "./ShellHeader";
import { StaffAuthGate } from "./StaffAuthGate";

export function ConsoleShell({ children }: { children: ReactNode }) {
  const [menuOpen, setMenuOpen] = useShellMenuState(false);

  return (
    <StaffAuthGate>
      <div className="flex min-h-screen flex-col bg-background text-foreground">
        <ShellHeader menuOpen={menuOpen} onMenuOpenChange={setMenuOpen} />
        <div className="flex min-h-0 flex-1">
          <NavRail />
          <main className="min-w-0 flex-1 overflow-x-hidden p-4 sm:p-6 lg:p-8">
            <div className="mx-auto max-w-6xl">{children}</div>
          </main>
        </div>
      </div>
    </StaffAuthGate>
  );
}
