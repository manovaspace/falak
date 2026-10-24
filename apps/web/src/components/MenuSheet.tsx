"use client";

import { NavMobileSheet } from "@manovaspace/ui";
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
  const isPrivileged = role === "admin" || role === "system_admin";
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
};

export default function MenuSheet({
  open,
  onOpenChange,
  user,
  onSelect,
}: MenuSheetProps) {
  const { locale, t } = useI18n();
  const entries = getMenuEntries(user.role);

  return (
    <NavMobileSheet
      open={open}
      onOpenChange={onOpenChange}
      title={t("menu")}
      className="bg-[var(--surface)] text-[var(--ink)]"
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
