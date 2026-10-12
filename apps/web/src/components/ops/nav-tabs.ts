import type { MessageKey } from "@/i18n";

export type NavTabId =
  | "home"
  | "balance"
  | "move"
  | "audit"
  | "receipts"
  | "settings";

export type NavTab = {
  id: NavTabId;
  href: string;
  labelKey: MessageKey;
  match: (pathname: string) => boolean;
};

export const NAV_TABS: NavTab[] = [
  {
    id: "home",
    href: "/",
    labelKey: "nav.home",
    match: (p) => p === "/",
  },
  {
    id: "balance",
    href: "/balances",
    labelKey: "nav.balance",
    match: (p) => p === "/balances" || p.startsWith("/balances/"),
  },
  {
    id: "move",
    href: "/movements",
    labelKey: "nav.move",
    match: (p) => p === "/movements" || p.startsWith("/movements/"),
  },
  {
    id: "audit",
    href: "/audit",
    labelKey: "nav.audit",
    match: (p) => p === "/audit" || p.startsWith("/audit/"),
  },
  {
    id: "receipts",
    href: "/receipts",
    labelKey: "nav.receipts",
    match: (p) => p === "/receipts" || p.startsWith("/receipts/"),
  },
  {
    id: "settings",
    href: "/settings",
    labelKey: "nav.settings",
    match: (p) =>
      p === "/settings" ||
      p.startsWith("/settings/") ||
      p === "/catalog" ||
      p.startsWith("/catalog/") ||
      p === "/locations" ||
      p.startsWith("/locations/") ||
      p === "/data" ||
      p.startsWith("/data/") ||
      p === "/alerts" ||
      p.startsWith("/alerts/") ||
      p === "/people" ||
      p.startsWith("/people/"),
  },
];

export function resolveNavTab(pathname: string): NavTab {
  return NAV_TABS.find((tab) => tab.match(pathname)) ?? NAV_TABS[0]!;
}

/** Parent “up” link for nested routes (settings kids, movement types). */
export type BackNav = {
  href: string;
  titleKey: MessageKey;
};

const BACK_NAV: Array<{ match: (pathname: string) => boolean } & BackNav> = [
  {
    match: (p) => p === "/receipts" || p.startsWith("/receipts/"),
    href: "/",
    titleKey: "receipts.title",
  },
  {
    match: (p) => p === "/alerts" || p.startsWith("/alerts/"),
    href: "/settings",
    titleKey: "alerts.title",
  },
  {
    match: (p) => p === "/catalog" || p.startsWith("/catalog/"),
    href: "/settings",
    titleKey: "settings.catalog",
  },
  {
    match: (p) => p === "/locations" || p.startsWith("/locations/"),
    href: "/settings",
    titleKey: "settings.locations",
  },
  {
    match: (p) => p === "/data" || p.startsWith("/data/"),
    href: "/settings",
    titleKey: "settings.data",
  },
  {
    match: (p) => p === "/people/config" || p.startsWith("/people/config/"),
    href: "/people",
    titleKey: "people.config",
  },
  {
    match: (p) => /^\/people\/[^/]+/.test(p),
    href: "/people",
    titleKey: "people.detail",
  },
  {
    match: (p) => p === "/people" || p.startsWith("/people/"),
    href: "/settings",
    titleKey: "settings.people",
  },
  {
    match: (p) =>
      p === "/movements/receive" || p.startsWith("/movements/receive/"),
    href: "/movements",
    titleKey: "movement.receive",
  },
  {
    match: (p) =>
      p === "/movements/transfer" || p.startsWith("/movements/transfer/"),
    href: "/movements",
    titleKey: "movement.transfer",
  },
  {
    match: (p) => p === "/movements/waste" || p.startsWith("/movements/waste/"),
    href: "/movements",
    titleKey: "movement.waste",
  },
  {
    match: (p) =>
      p === "/movements/adjust" || p.startsWith("/movements/adjust/"),
    href: "/movements",
    titleKey: "movement.adjust",
  },
  {
    match: (p) => p === "/movements/issue" || p.startsWith("/movements/issue/"),
    href: "/movements",
    titleKey: "movement.issue",
  },
];

export function resolveBackNav(pathname: string): BackNav | null {
  return BACK_NAV.find((entry) => entry.match(pathname)) ?? null;
}
