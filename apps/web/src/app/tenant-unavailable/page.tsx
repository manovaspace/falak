import { AlertTriangleIcon, iconProps } from "@manovaspace/ui";
import type { Metadata } from "next";
import { GateScreen } from "../../components/GateScreen";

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
    <main className="flex min-h-dvh flex-col items-center justify-center bg-background px-4 py-10 text-foreground">
      <GateScreen
        icon={
          <AlertTriangleIcon
            {...iconProps({ size: "xl" })}
            aria-hidden="true"
          />
        }
        title="فعلاً نمی‌توانیم این سازمان را باز کنیم"
        description={
          <>
            <span className="block">چند لحظه بعد دوباره تلاش کنید.</span>
            <span lang="en" dir="ltr" className="mt-2 block">
              We cannot open this organization right now. Try again in a moment.
            </span>
          </>
        }
      />
    </main>
  );
}
