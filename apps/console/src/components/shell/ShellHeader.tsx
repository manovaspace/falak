"use client";

import {
  ArrowRightOnRectangleIcon,
  Avatar,
  AvatarFallback,
  Badge,
  Button,
  GlobeAltIcon,
  ShellHeader as KitShellHeader,
  NavMobileSheet,
} from "@manovaspace/ui";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@manovaspace/ui/experimental";
import { useStaffSession } from "../../lib/auth";
import { useI18n } from "../../lib/i18n";
import { ConsoleNavTree } from "./NavRail";

function getInitials(name?: string | null): string {
  if (!name) return "S";
  const parts = name.trim().split(/\s+/).filter(Boolean);
  const first = parts[0];
  const last = parts[parts.length - 1];
  if (!first) return "S";
  if (parts.length === 1) return first.slice(0, 2).toUpperCase();
  return `${first[0] ?? ""}${last?.[0] ?? ""}`.toUpperCase();
}

export function ShellHeader({
  menuOpen,
  onMenuOpenChange,
}: {
  menuOpen: boolean;
  onMenuOpenChange: (open: boolean) => void;
}) {
  const { locale, setLocale, t } = useI18n();
  const { session, logout } = useStaffSession();

  const env =
    process.env.NEXT_PUBLIC_VERCEL_ENV || process.env.NODE_ENV === "production"
      ? "prod"
      : "dev";

  const toggleLocale = () => {
    setLocale(locale === "fa" ? "en" : "fa");
  };

  const displayName = session?.name || session?.subject || t("app_badge");
  const initials = getInitials(session?.name);

  const accountMenu = session ? (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button
          variant="ghost"
          size="sm"
          className="min-h-10 gap-2 px-2"
          aria-label={t("account_menu_label")}
        >
          <Avatar className="size-7">
            <AvatarFallback className="text-xs font-medium">
              {initials}
            </AvatarFallback>
          </Avatar>
          <span className="max-w-36 truncate text-sm font-medium">
            {displayName}
          </span>
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="w-56">
        <DropdownMenuLabel className="flex flex-col gap-0.5">
          <span className="truncate text-sm font-semibold text-foreground">
            {displayName}
          </span>
          <span className="truncate text-xs font-normal text-muted-foreground">
            {t("app_badge")}
          </span>
        </DropdownMenuLabel>
        <DropdownMenuSeparator />
        <DropdownMenuItem onSelect={toggleLocale}>
          <GlobeAltIcon className="size-4" />
          <span>{t("lang_switch_label")}</span>
        </DropdownMenuItem>
        <DropdownMenuSeparator />
        <DropdownMenuItem onSelect={logout}>
          <ArrowRightOnRectangleIcon className="size-4" />
          <span>{t("logout")}</span>
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  ) : null;

  return (
    <KitShellHeader
      variant="default"
      titleAs="span"
      title={t("app_title")}
      openMenuLabel={t("open_menu_label")}
      menuOpen={menuOpen}
      onMenuOpenChange={onMenuOpenChange}
      menuSheetId="console-mobile-nav"
      className="sticky top-0 z-30"
      headerActions={
        <div className="hidden items-center gap-2 sm:flex">
          <Badge variant="neutral">{t("app_badge")}</Badge>
          <Badge
            variant={env === "prod" ? "neutral" : "warning"}
            className="uppercase"
          >
            {env}
          </Badge>
        </div>
      }
      userCard={accountMenu}
      menuSheet={
        <NavMobileSheet
          id="console-mobile-nav"
          open={menuOpen}
          onOpenChange={onMenuOpenChange}
          title={t("app_title")}
          description={t("app_badge")}
          userCard={
            session ? (
              <div className="flex items-center gap-2.5">
                <Avatar className="size-8">
                  <AvatarFallback className="text-xs font-medium">
                    {initials}
                  </AvatarFallback>
                </Avatar>
                <span className="truncate text-sm font-medium text-foreground">
                  {displayName}
                </span>
              </div>
            ) : null
          }
          footer={
            <div className="flex flex-col gap-1.5">
              <Button
                variant="ghost"
                size="sm"
                onClick={toggleLocale}
                className="justify-start gap-2"
              >
                <GlobeAltIcon className="size-4" />
                {t("lang_switch_label")}
              </Button>
              {session ? (
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={logout}
                  className="justify-start gap-2"
                >
                  <ArrowRightOnRectangleIcon className="size-4" />
                  {t("logout")}
                </Button>
              ) : null}
            </div>
          }
        >
          <ConsoleNavTree onNavigate={() => onMenuOpenChange(false)} />
        </NavMobileSheet>
      }
    />
  );
}
