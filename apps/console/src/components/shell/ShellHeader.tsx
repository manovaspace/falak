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
    <header className="sticky top-0 z-30 flex h-16 w-full items-center justify-between border-b border-border bg-card px-4 lg:px-6">
      {/* Brand & Badge */}
      <div className="flex items-center gap-3">
        <div className="flex items-center gap-2">
          <span className="text-lg font-bold tracking-tight text-foreground">
            {t("app_title")}
          </span>
          <Badge variant="outline" className="text-xs font-medium">
            {t("app_badge")}
          </Badge>
        </div>

        {/* Environment Indicator */}
        <Badge
          variant={env === "prod" ? "default" : "secondary"}
          className="text-xs uppercase"
        >
          {env}
        </Badge>
      </div>

      {/* Utilities: Language + Profile */}
      <div className="flex items-center gap-2">
        <Button
          variant="ghost"
          size="sm"
          onClick={toggleLocale}
          className="flex h-9 items-center gap-1.5 px-2.5 text-xs font-medium"
          aria-label="Toggle language"
        >
          <GlobeAltIcon className="size-4" />
          <span>{locale === "fa" ? "English" : "فارسی"}</span>
        </Button>

        {session && (
          <div className="flex items-center gap-2 ps-2 border-s border-border">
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
              className="h-9 px-3 text-xs"
            >
              <UserIcon className="size-3.5 me-1.5" />
              {t("logout")}
            </Button>
          </div>
        )}
      </div>
    </header>
  );
}
