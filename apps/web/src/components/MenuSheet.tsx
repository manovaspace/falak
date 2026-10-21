"use client";

import { NavMobileSheet } from "@manovaspace/ui";
import { useI18n } from "../lib/i18n";
import type { User } from "../lib/store";
import Icon, { type IconName } from "./Icon";

export type MenuTarget =
  | "profile"
  | "catalog"
  | "team"
  | "settings"
  | "home"
  | "operations"
  | "inventory"
  | "activity"
  | "adjust";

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
  const isAdmin = user.role === "admin";

  const entries: {
    target: MenuTarget;
    icon: IconName;
    label: string;
    hint?: string;
  }[] = [
    {
      target: "profile",
      icon: "user",
      label: t("profile"),
      hint: user.name[locale],
    },
    ...(isAdmin
      ? [
          {
            target: "catalog" as const,
            icon: "list" as const,
            label: t("catalog"),
          },
        ]
      : []),
    ...(isAdmin
      ? [{ target: "team" as const, icon: "users" as const, label: t("team") }]
      : []),
    { target: "settings", icon: "settings", label: t("settings") },
    { target: "home", icon: "home", label: t("home") },
    { target: "operations", icon: "plus", label: t("operations") },
    { target: "inventory", icon: "box", label: t("inventory") },
    { target: "activity", icon: "history", label: t("activity") },
    ...(isAdmin
      ? [
          {
            target: "adjust" as const,
            icon: "adjust" as const,
            label: t("adjust"),
          },
        ]
      : []),
  ];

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
              <strong>{entry.label}</strong>
              {entry.hint && <small>{entry.hint}</small>}
            </span>
          </button>
        ))}
      </nav>
    </NavMobileSheet>
  );
}
