import { BuildingOffice2Icon, iconProps } from "@manovaspace/ui";
import type { Metadata } from "next";
import { GateScreen } from "../../components/GateScreen";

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
    <main className="flex min-h-dvh flex-col items-center justify-center bg-background px-4 py-10 text-foreground">
      <GateScreen
        icon={
          <BuildingOffice2Icon
            {...iconProps({ size: "xl" })}
            aria-hidden="true"
          />
        }
        title="این نشانی به هیچ سازمانی تعلق ندارد"
        description={
          <>
            <span className="block">
              نشانی را بررسی کنید یا از مدیر سازمان خود نشانی درست را بگیرید.
            </span>
            <span lang="en" dir="ltr" className="mt-2 block">
              This address does not belong to any organization. Check the
              address, or ask your organization's admin for the right one.
            </span>
          </>
        }
      />
    </main>
  );
}
