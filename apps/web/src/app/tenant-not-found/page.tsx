import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "سازمان پیدا نشد · Organization not found",
  robots: { index: false },
};

/**
 * Served (with status 404) by the tenant proxy for a host whose slug no
 * organization holds. It never falls back to a default tenant.
 */
export default function TenantNotFoundPage() {
  return (
    <main className="login-page">
      <div className="login-panel">
        <h1 className="text-xl font-bold tracking-tight">
          این نشانی به هیچ سازمانی تعلق ندارد
        </h1>
        <p className="text-sm text-muted-foreground">
          نشانی را بررسی کنید یا از مدیر سازمان خود نشانی درست را بگیرید.
        </p>
        <p lang="en" dir="ltr" className="text-sm text-muted-foreground">
          This address does not belong to any organization. Check the address,
          or ask your organization's admin for the right one.
        </p>
      </div>
    </main>
  );
}
