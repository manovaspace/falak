import { Button } from "@manovaspace/ui";
import type { Metadata } from "next";
import Link from "next/link";
import BrandMark from "../components/BrandMark";

export const metadata: Metadata = {
  title: "صفحه پیدا نشد · فرایتو",
};

/**
 * Root 404. It renders inside the root layout only, so it must not depend on
 * the ops shell or the i18n provider: the copy is static and bilingual.
 */
export default function NotFound() {
  return (
    <main className="flex min-h-dvh flex-col items-center justify-center bg-background px-6 py-16">
      <div className="flex w-full max-w-xl flex-col items-center gap-6 text-center">
        <div className="flex items-center gap-2">
          <BrandMark className="size-9" />
          <span className="text-sm font-bold tracking-tight text-foreground">
            فرایتو
          </span>
        </div>

        <div className="flex flex-col items-center gap-3">
          <p
            aria-hidden="true"
            className="text-7xl font-bold leading-none tracking-tighter text-primary sm:text-8xl md:text-9xl"
          >
            ۴۰۴
          </p>
          <h1
            lang="mzn"
            className="text-xl font-bold tracking-tight text-foreground sm:text-2xl"
          >
            این بلگه پیدا نبیّه
          </h1>
          <p lang="fa" className="text-base font-medium text-foreground">
            این صفحه پیدا نشد
          </p>
          <p
            dir="ltr"
            lang="en"
            className="max-w-md text-sm text-muted-foreground"
          >
            Page not found. Check the address and try again.
          </p>
          <p lang="fa" className="max-w-md text-sm text-muted-foreground">
            نشانی را بررسی کنید، یا از یکی از مسیرهای زیر ادامه دهید.
          </p>
        </div>

        <div className="flex w-full flex-col gap-3 sm:w-auto sm:flex-row sm:items-center">
          <Button asChild className="min-h-11">
            <Link href="/">بازگشت به خانه</Link>
          </Button>
          <Button asChild variant="secondary" className="min-h-11">
            <Link href="/activity">رفتن به تاریخچه</Link>
          </Button>
        </div>
      </div>
    </main>
  );
}
