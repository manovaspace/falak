import { BuildingOffice2Icon, iconProps } from "@manovaspace/ui";
import type { Metadata } from "next";
import { headers } from "next/headers";
import Link from "next/link";
import { GateScreen } from "../../components/GateScreen";
import { OpenWorkspaceForm } from "../../components/OpenWorkspaceForm";
import { productHost } from "../../lib/tenant/host";

export const metadata: Metadata = {
  title: "فلک · Falak",
};

/** Used when the request's host is not a product host (local development). */
const DEFAULT_SUFFIX = ".falak.manova.space";

/**
 * The workspace opener, served at "/" on the bare product host. The proxy
 * rewrites that one path here; a direct request to /falak-home on a product or
 * tenant host redirects to that host's root. It asks for a workspace address
 * and never signs anyone in.
 */
export default async function FalakHomePage() {
  const product = productHost((await headers()).get("host"));
  const suffix = product ? `.${product.bareHost}` : DEFAULT_SUFFIX;

  return (
    <main className="flex min-h-dvh flex-col items-center justify-center bg-background px-4 py-10 text-foreground">
      <GateScreen
        icon={
          <BuildingOffice2Icon
            {...iconProps({ size: "xl" })}
            aria-hidden="true"
          />
        }
        title="فضای کاری خود را باز کنید"
        description={
          <>
            <span className="block">
              نشانی فضای کاری سازمان‌تان را وارد کنید. اگر آن را نمی‌دانید، از
              مدیر سازمان بپرسید.
            </span>
            <span lang="en" dir="ltr" className="mt-2 block">
              Enter your organization's workspace address. If you don't know it,
              ask your organization's admin.
            </span>
          </>
        }
      >
        <OpenWorkspaceForm suffix={suffix} />
        <Link
          href="/privacy"
          className="text-xs text-muted-foreground underline underline-offset-2 min-h-11 inline-flex items-center"
        >
          حریم خصوصی
        </Link>
      </GateScreen>
    </main>
  );
}
