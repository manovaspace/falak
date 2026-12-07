"use client";

import { Badge, Button, GlobeAltIcon, UserIcon } from "@manovaspace/ui";
import { useStaffSession } from "../../lib/auth";
import { useI18n } from "../../lib/i18n";

export function ShellHeader() {
  const { locale, setLocale, t } = useI18n();
  const { session, logout } = useStaffSession();

  const env =
    process.env.NEXT_PUBLIC_VERCEL_ENV || process.env.NODE_ENV === "production"
      ? "prod"
      : "dev";

  const toggleLocale = () => {
    setLocale(locale === "fa" ? "en" : "fa");
  };

  return (
    <header className="sticky top-0 z-30 flex h-16 w-full items-center justify-between gap-2 border-b border-border bg-card px-3 sm:px-4 lg:px-6">
      {/* Brand & Badge */}
      <div className="flex min-w-0 items-center gap-2 sm:gap-3">
        <div className="flex min-w-0 items-center gap-2">
          <span className="truncate text-base sm:text-lg font-bold text-foreground">
            {t("app_title")}
          </span>
          <Badge
            variant="outline"
            className="hidden sm:inline-flex shrink-0 text-xs font-medium"
          >
            {t("app_badge")}
          </Badge>
        </div>

        {/* Environment Indicator */}
        <Badge
          variant={env === "prod" ? "default" : "secondary"}
          className="hidden md:inline-flex shrink-0 text-xs uppercase"
        >
          {env}
        </Badge>
      </div>

      {/* Utilities: Language + Profile */}
      <div className="flex shrink-0 items-center gap-1.5 sm:gap-2">
        <Button
          variant="ghost"
          size="sm"
          onClick={toggleLocale}
          className="flex min-h-11 shrink-0 items-center gap-1.5 px-2.5 text-xs font-medium"
          aria-label={t("lang_switch_label")}
        >
          <GlobeAltIcon className="size-4 shrink-0" />
          <span className="whitespace-nowrap">{t("lang_switch_label")}</span>
        </Button>

        {session && (
          <div className="flex shrink-0 items-center gap-2 ps-2 border-s border-border">
            <div className="hidden sm:flex flex-col text-end">
              <span className="text-xs font-semibold text-foreground">
                {session.name || session.subject}
              </span>
              <span className="text-[10px] text-muted-foreground">
                {session.subject}
              </span>
            </div>
            <Button
              variant="outline"
              size="sm"
              onClick={logout}
              className="min-h-11 shrink-0 px-2.5 sm:px-3 text-xs whitespace-nowrap"
            >
              <UserIcon className="size-3.5 me-1.5 shrink-0" />
              {t("logout")}
            </Button>
          </div>
        )}
      </div>
    </header>
  );
}
