import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "سرویس در دسترس نیست · Service unavailable",
  robots: { index: false },
};

/**
 * Served (with status 503) by the tenant proxy when the tenant lookup fails.
 * It never guesses a tenant.
 */
export default function TenantUnavailablePage() {
  return (
    <main className="login-page">
      <div className="login-panel">
        <h1 className="text-xl font-bold tracking-tight">
          فعلاً نمی‌توانیم این سازمان را باز کنیم
        </h1>
        <p className="text-sm text-muted-foreground">
          چند لحظه بعد دوباره تلاش کنید.
        </p>
        <p lang="en" dir="ltr" className="text-sm text-muted-foreground">
          We cannot open this organization right now. Try again in a moment.
        </p>
      </div>
    </main>
  );
}
