"use client";

import { Button, NavMobileSheet } from "@manovaspace/ui";
import { SystemVersion } from "@manovaspace/versioning";
import { useI18n } from "../lib/i18n";
import type { User } from "../lib/store";
import Icon, { type IconName } from "./Icon";

export type MenuTarget =
  | "profile"
  | "reports"
  | "catalog"
  | "team"
  | "settings";

export type MenuItemEntry = {
  target: MenuTarget;
  icon: IconName;
  labelKey: "profile" | "reports" | "catalog" | "team" | "settings";
};

export function getMenuEntries(role: User["role"]): MenuItemEntry[] {
  const isPrivileged = role === "admin" || role === "developer";
  return [
    {
      target: "profile",
      icon: "user",
      labelKey: "profile",
    },
    ...(isPrivileged
      ? [
          {
            target: "reports" as const,
            icon: "chart" as const,
            labelKey: "reports" as const,
          },
          {
            target: "catalog" as const,
            icon: "list" as const,
            labelKey: "catalog" as const,
          },
          {
            target: "team" as const,
            icon: "users" as const,
            labelKey: "team" as const,
          },
        ]
      : []),
    { target: "settings", icon: "settings", labelKey: "settings" },
  ];
}

type MenuSheetProps = {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  user: User;
  onSelect: (target: MenuTarget) => void;
  onLogout?: () => void;
};

export default function MenuSheet({
  open,
  onOpenChange,
  user,
  onSelect,
  onLogout,
}: MenuSheetProps) {
  const { locale, t } = useI18n();
  const entries = getMenuEntries(user.role);

  return (
    <NavMobileSheet
      open={open}
      onOpenChange={onOpenChange}
      title={t("menu")}
      className="bg-[var(--surface)] text-[var(--ink)]"
      footer={
        <div className="w-full space-y-3">
          {onLogout && (
            <Button
              type="button"
              variant="outline"
              className="w-full gap-2 text-destructive hover:bg-destructive/10 hover:text-destructive"
              onClick={() => {
                onOpenChange(false);
                onLogout();
              }}
            >
              <Icon name="logout" />
              <span>{t("logout")}</span>
            </Button>
          )}
          <SystemVersion
            placement="inline"
            locale={locale === "fa" ? "fa-IR" : "en-US"}
            packageVersion="0.1.0"
          />
        </div>
      }
    >
      <nav className="sheet-list" aria-label={t("menu")}>
        {entries.map((entry) => (
          <button
            key={entry.target}
            type="button"
            className="sheet-option"
            onClick={() => {
              onOpenChange(false);
              onSelect(entry.target);
            }}
          >
            <span className="sheet-option__icon sheet-option__icon--neutral">
              <Icon name={entry.icon} />
            </span>
            <span className="sheet-option__copy">
              <strong>{t(entry.labelKey)}</strong>
              {entry.target === "profile" && <small>{user.name[locale]}</small>}
            </span>
          </button>
        ))}
      </nav>
    </NavMobileSheet>
  );
}
