import { Badge, Button } from "@manovaspace/ui";
import type { Metadata } from "next";
import Link from "next/link";

export const metadata: Metadata = {
  title: "صفحه پیدا نشد · کنسول مدیریت فلک",
};

/**
 * Root 404 for the staff console. It renders inside RootLayout and remains a
 * server component with static copy, adhering to console branding and design tokens.
 */
export default function NotFound() {
  return (
    <main className="flex min-h-[70vh] flex-col items-center justify-center bg-background px-6 py-16">
      <div className="flex w-full max-w-xl flex-col items-center gap-8 text-center sm:gap-10">
        <div className="flex items-center gap-2">
          <span className="text-sm font-bold tracking-tight text-foreground">
            کنسول مدیریت فلک
          </span>
          <Badge variant="outline" className="text-xs font-medium">
            پرسنل پلتفرم
          </Badge>
        </div>

        <div className="flex flex-col items-center gap-4 sm:gap-5">
          <p
            aria-hidden="true"
            className="text-7xl font-bold leading-none tracking-tighter text-primary sm:text-8xl md:text-9xl"
          >
            ۴۰۴
          </p>
          <h1 className="text-2xl font-bold tracking-tight text-foreground sm:text-3xl">
            صفحه مورد نظر پیدا نشد
          </h1>
          <p className="max-w-md text-sm text-muted-foreground">
            نشانی وارد شده در کنسول مدیریت معتبر نیست یا به مسیر دیگری منتقل شده
            است.
          </p>
        </div>

        <div className="flex w-full flex-col gap-3 sm:w-auto sm:flex-row sm:items-center sm:gap-4">
          <Button asChild className="min-h-11">
            <Link href="/">بازگشت به خانه</Link>
          </Button>
          <Button asChild variant="secondary" className="min-h-11">
            <Link href="/tenants">فهرست مستأجران</Link>
          </Button>
        </div>
      </div>
    </main>
  );
}
