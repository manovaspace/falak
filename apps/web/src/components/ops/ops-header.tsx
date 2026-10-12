"use client";

import {
  ArrowLeftIcon,
  Button,
  FunnelIcon,
  iconProps,
  MagnifyingGlassIcon,
  MobileTopBar,
  PlusIcon,
} from "@manovaspace/ui";
import Image from "next/image";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { type ReactNode, useEffect, useId, useRef, useState } from "react";

import { useAuth } from "@/components/auth/auth-provider";
import { useT } from "@/components/i18n/locale-provider";
import { resolveBackNav, resolveNavTab } from "@/components/ops/nav-tabs";
import { useOpsChrome } from "@/components/ops/ops-chrome";

const MOVEMENT_OPTIONS = [
  { href: "/movements/receive", typeKey: "movement.receive" as const },
  { href: "/movements/transfer", typeKey: "movement.transfer" as const },
  { href: "/movements/waste", typeKey: "movement.waste" as const },
  { href: "/movements/adjust", typeKey: "movement.adjust" as const },
  { href: "/movements/issue", typeKey: "movement.issue" as const },
] as const;

function Mark() {
  const t = useT();
  return (
    <Link
      href="/"
      className="flex h-9 shrink-0 items-center gap-1.5"
      aria-label={t("header.homeAria")}
    >
      <Image
        src="/brand/fryto-mark.webp"
        alt=""
        width={36}
        height={36}
        className="size-9 object-contain"
        priority
      />
      <span className="fryto-ops-mark-word" aria-hidden>
        ops
      </span>
    </Link>
  );
}

function BackLink({ href }: { href: string }) {
  const t = useT();
  return (
    <Button asChild variant="ghost" size="icon" className="text-foreground">
      <Link href={href} aria-label={t("header.back")}>
        <ArrowLeftIcon
          {...iconProps({ size: "md", className: "rtl:rotate-180" })}
        />
      </Link>
    </Button>
  );
}

function RoleChip() {
  const { session } = useAuth();
  const t = useT();
  const role =
    session?.role === "admin"
      ? t("roles.admin")
      : session?.role === "manager"
        ? t("roles.manager")
        : t("roles.staff");
  return (
    <span className="rounded-full bg-primary px-2.5 py-1 text-xs font-semibold tracking-wide text-primary-foreground">
      {role}
    </span>
  );
}

function IconButton({
  label,
  onClick,
  pressed,
  children,
}: {
  label: string;
  onClick: () => void;
  pressed?: boolean;
  children: ReactNode;
}) {
  return (
    <Button
      type="button"
      variant="ghost"
      size="icon"
      className="text-foreground"
      aria-label={label}
      aria-pressed={pressed}
      onClick={onClick}
    >
      {children}
    </Button>
  );
}

function MovePlusMenu() {
  const t = useT();
  const [open, setOpen] = useState(false);
  const menuId = useId();
  const rootRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!open) return;
    function onPointerDown(e: PointerEvent) {
      if (!rootRef.current?.contains(e.target as Node)) {
        setOpen(false);
      }
    }
    function onKey(e: KeyboardEvent) {
      if (e.key === "Escape") setOpen(false);
    }
    document.addEventListener("pointerdown", onPointerDown);
    document.addEventListener("keydown", onKey);
    return () => {
      document.removeEventListener("pointerdown", onPointerDown);
      document.removeEventListener("keydown", onKey);
    };
  }, [open]);

  return (
    <div className="relative" ref={rootRef}>
      <IconButton
        label={t("header.logMovement")}
        pressed={open}
        onClick={() => setOpen((v) => !v)}
      >
        <PlusIcon {...iconProps({ size: "md" })} />
      </IconButton>
      {open ? (
        <div
          id={menuId}
          className="absolute top-full end-0 z-50 mt-2 min-w-40 overflow-hidden rounded-md border border-border bg-background shadow-sm"
        >
          {MOVEMENT_OPTIONS.map((opt) => (
            <Link
              key={opt.href}
              href={opt.href}
              className="block px-4 py-2.5 text-sm font-medium text-foreground hover:bg-accent-hover"
              onClick={() => setOpen(false)}
            >
              {t(opt.typeKey)}
            </Link>
          ))}
        </div>
      ) : null}
    </div>
  );
}

function HeaderRight({ tabId }: { tabId: string }) {
  const t = useT();
  const { toggleSearch, searchOpen, toggleFilters, filtersOpen } =
    useOpsChrome();

  switch (tabId) {
    case "home":
      return <RoleChip />;
    case "balance":
      return (
        <IconButton
          label={t("header.searchBalances")}
          pressed={searchOpen}
          onClick={toggleSearch}
        >
          <MagnifyingGlassIcon {...iconProps({ size: "md" })} />
        </IconButton>
      );
    case "move":
      return <MovePlusMenu />;
    case "audit":
      return (
        <IconButton
          label={t("header.filterAudit")}
          pressed={filtersOpen}
          onClick={toggleFilters}
        >
          <FunnelIcon {...iconProps({ size: "md" })} />
        </IconButton>
      );
    default:
      return <span className="size-9" aria-hidden />;
  }
}

export function OpsHeader() {
  const pathname = usePathname();
  const tab = resolveNavTab(pathname);
  const back = resolveBackNav(pathname);
  const t = useT();
  const { searchOpen, searchQuery, setSearchQuery } = useOpsChrome();
  const showSearchField = tab.id === "balance" && searchOpen;
  const title = back ? t(back.titleKey) : t(tab.labelKey);

  return (
    <MobileTopBar
      className="border-border bg-background text-foreground"
      start={back ? <BackLink href={back.href} /> : <Mark />}
      title={title}
      end={<HeaderRight tabId={tab.id} />}
      below={
        showSearchField ? (
          <>
            <label className="sr-only" htmlFor="ops-balance-search">
              {t("header.searchBalances")}
            </label>
            <input
              id="ops-balance-search"
              type="search"
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              placeholder={t("header.searchPlaceholder")}
              className="w-full rounded-md border border-input bg-background px-3 py-2 text-base text-foreground outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50"
            />
          </>
        ) : undefined
      }
    />
  );
}
