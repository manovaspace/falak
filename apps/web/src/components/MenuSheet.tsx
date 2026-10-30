"use client";

import { Button, NavMobileSheet } from "@manovaspace/ui";
import { SystemVersion } from "@manovaspace/versioning";
import { useState } from "react";
import { useI18n } from "../lib/i18n";
import type { User } from "../lib/store";
import Icon, { type IconName } from "./Icon";

export type MenuTarget =
  | "profile"
  | "reports"
  | "catalog"
  | "team"
  | "people"
  | "settings";

export type CatalogSection = "items" | "locations" | "categories" | "reasons";

export const CATALOG_SECTIONS: readonly CatalogSection[] = [
  "items",
  "locations",
  "categories",
  "reasons",
];

export type MenuItemEntry = {
  target: MenuTarget;
  icon: IconName;
  labelKey:
    | "profile"
    | "reports"
    | "catalog"
    | "team"
    | "peopleTitle"
    | "settings";
  // A group has no page of its own: it only expands to its sections.
  sections?: readonly CatalogSection[];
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
            sections: CATALOG_SECTIONS,
          },
          {
            target: "team" as const,
            icon: "users" as const,
            labelKey: "team" as const,
          },
          {
            target: "people" as const,
            icon: "users" as const,
            labelKey: "peopleTitle" as const,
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
  onSelectCatalog?: (section: CatalogSection) => void;
  activeCatalogSection?: CatalogSection | null;
  onLogout?: () => void;
};

export default function MenuSheet({
  open,
  onOpenChange,
  user,
  onSelect,
  onSelectCatalog,
  activeCatalogSection,
  onLogout,
}: MenuSheetProps) {
  const { locale, t } = useI18n();
  const entries = getMenuEntries(user.role);
  const [catalogOpen, setCatalogOpen] = useState(!!activeCatalogSection);

  const initial = user.name[locale].trim().charAt(0);

  return (
    <NavMobileSheet
      open={open}
      onOpenChange={onOpenChange}
      title={t("menu")}
      className="bg-[var(--surface)] text-[var(--ink)]"
      userCard={
        <button
          type="button"
          className="menu-identity"
          onClick={() => {
            onOpenChange(false);
            onSelect("profile");
          }}
        >
          <span className="menu-identity__avatar" aria-hidden="true">
            {initial}
          </span>
          <span className="menu-identity__copy">
            <strong>{user.name[locale]}</strong>
            <small>{t(user.role)}</small>
          </span>
          <Icon name="chevron" className="menu-row__chevron" />
        </button>
      }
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
            fetchOnOpen
            locale={locale === "fa" ? "fa-IR" : "en-US"}
            persianDigits={locale === "fa"}
            packageVersion="0.1.0"
          />
        </div>
      }
    >
      <nav className="menu-list" aria-label={t("menu")}>
        {entries
          .filter((entry) => entry.target !== "profile")
          .map((entry) =>
            entry.sections ? (
              <div key={entry.target} className="menu-group">
                <button
                  type="button"
                  className="menu-row"
                  aria-expanded={catalogOpen}
                  aria-controls="menu-group-catalog"
                  onClick={() => setCatalogOpen((v) => !v)}
                >
                  <span className="menu-row__icon">
                    <Icon name={entry.icon} />
                  </span>
                  <span className="menu-row__label">{t(entry.labelKey)}</span>
                  <Icon
                    name="chevron"
                    className="menu-row__chevron menu-row__chevron--group"
                  />
                </button>
                <div
                  id="menu-group-catalog"
                  className="menu-sublist-wrap"
                  data-open={catalogOpen}
                >
                  <div className="menu-sublist" inert={!catalogOpen}>
                    {entry.sections.map((section) => (
                      <button
                        key={section}
                        type="button"
                        className="menu-subrow"
                        aria-current={
                          activeCatalogSection === section ? "page" : undefined
                        }
                        onClick={() => {
                          onOpenChange(false);
                          onSelectCatalog?.(section);
                        }}
                      >
                        {t(section)}
                      </button>
                    ))}
                  </div>
                </div>
              </div>
            ) : (
              <button
                key={entry.target}
                type="button"
                className="menu-row"
                onClick={() => {
                  onOpenChange(false);
                  onSelect(entry.target);
                }}
              >
                <span className="menu-row__icon">
                  <Icon name={entry.icon} />
                </span>
                <span className="menu-row__label">{t(entry.labelKey)}</span>
                <Icon name="chevron" className="menu-row__chevron" />
              </button>
            ),
          )}
      </nav>
    </NavMobileSheet>
  );
}
