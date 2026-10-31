import { Button } from "@manovaspace/ui";
import type { Metadata } from "next";
import Link from "next/link";
import BrandMark from "../components/BrandMark";

export const metadata: Metadata = {
  title: "صفحه پیدا نشد · فرایتو",
};

/**
 * Root 404. It renders inside the root layout only, so it must not depend on
 * the ops shell or the i18n provider: the copy is static, with a Mazandarani
 * heading and Persian actions.
 */
export default function NotFound() {
  return (
    <main className="flex min-h-dvh flex-col items-center justify-center bg-background px-6 py-16">
      <div className="flex w-full max-w-xl flex-col items-center gap-8 text-center sm:gap-10">
        <div className="flex items-center gap-2">
          <BrandMark className="size-9" />
          <span className="text-sm font-bold tracking-tight text-foreground">
            فرایتو
          </span>
        </div>

        <div className="flex flex-col items-center gap-4 sm:gap-5">
          <p
            aria-hidden="true"
            className="text-7xl font-bold leading-none tracking-tighter text-primary sm:text-8xl md:text-9xl"
          >
            ۴۰۴
          </p>
          <h1
            lang="mzn"
            className="text-2xl font-bold tracking-tight text-foreground sm:text-3xl"
          >
            این بلگه پیدا نبیّه
          </h1>
        </div>

        <div className="flex w-full flex-col gap-3 sm:w-auto sm:flex-row sm:items-center sm:gap-4">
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
