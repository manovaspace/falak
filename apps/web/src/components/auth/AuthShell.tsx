"use client";

import type { ReactNode } from "react";
import TenantLogo from "../TenantLogo";
import { OrbitMotif } from "./OrbitMotif";

export type AuthShellProps = {
  /** The tenant of the host the page was opened on; null shows the Falak mark. */
  tenant: { name: string; logoUrl: string | null } | null;
  title: ReactNode;
  description?: ReactNode;
  children: ReactNode;
  /** Quiet footer below the content, such as the language switch. */
  footer?: ReactNode;
  /** A page-level alert above the content, such as a refused Google sign-in. */
  notice?: ReactNode;
};

/**
 * The one column the sign-in and invitation pages share: a brand mark, a
 * start-aligned title, the page content and a footer. It starts near the top on
 * phones, so the keyboard never covers the submit button, and is centred on sm+.
 */
export function AuthShell({
  tenant,
  title,
  description,
  children,
  footer,
  notice,
}: AuthShellProps) {
  return (
    <main className="relative flex min-h-dvh flex-col overflow-clip bg-muted px-4 pt-16 pb-8 text-start text-foreground sm:justify-center sm:py-12">
      <OrbitMotif />
      <div className="relative z-10 mx-auto flex w-full max-w-sm flex-col items-start gap-6">
        {/* The title names the tenant or the product, so the mark is decorative. */}
        {tenant ? (
          <TenantLogo
            logoUrl={tenant.logoUrl}
            displayName={tenant.name}
            className="size-12 text-lg"
          />
        ) : (
          <img src="/brand/falak-app-icon.svg" alt="" className="size-12" />
        )}

        <div className="w-full space-y-2">
          <h1 className="text-3xl font-bold tracking-tight sm:text-4xl">
            {title}
          </h1>
          {description && (
            <div className="text-muted-foreground">{description}</div>
          )}
        </div>

        {notice && <div className="w-full">{notice}</div>}

        <div className="w-full">{children}</div>

        {footer && <div className="w-full">{footer}</div>}
      </div>
    </main>
  );
}

export default AuthShell;
