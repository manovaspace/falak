"use client";

import { Button } from "@manovaspace/ui";
import Image from "next/image";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { type ReactNode, useEffect, useId, useRef, useState } from "react";

import { useAuth } from "@/components/auth/auth-provider";
import { useT } from "@/components/i18n/locale-provider";
import { resolveBackNav, resolveNavTab } from "@/components/ops/nav-tabs";
import { useOpsChrome } from "@/components/ops/ops-chrome";

function ArrowLeftIcon({ className = "" }: { className?: string }) {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth={2}
      strokeLinecap="round"
      strokeLinejoin="round"
      className={className}
    >
      <path d="m12 19-7-7 7-7" />
      <path d="M19 12H5" />
    </svg>
  );
}

function PlusIcon({ className = "" }: { className?: string }) {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth={2}
      strokeLinecap="round"
      strokeLinejoin="round"
      className={className}
    >
      <path d="M5 12h14" />
      <path d="M12 5v14" />
    </svg>
  );
}

function SearchIcon({ className = "" }: { className?: string }) {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth={2}
      strokeLinecap="round"
      strokeLinejoin="round"
      className={className}
    >
      <circle cx="11" cy="11" r="8" />
      <path d="m21 21-4.3-4.3" />
    </svg>
  );
}

function FilterIcon({ className = "" }: { className?: string }) {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth={2}
      strokeLinecap="round"
      strokeLinejoin="round"
      className={className}
    >
      <polygon points="22 3 2 3 10 12.46 10 19 14 21 14 12.46 22 3" />
    </svg>
  );
}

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
        <ArrowLeftIcon className="size-5 rtl:rotate-180" />
      </Link>
    </Button>
  );
}

function RoleChip() {
  const { session } = useAuth();
  const t = useT();
  const role =
    session?.role === "manager" ? t("roles.manager") : t("roles.staff");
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
        <PlusIcon className="size-5" />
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
          <SearchIcon className="size-5" />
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
          <FilterIcon className="size-5" />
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
    <header className="fixed inset-x-0 top-0 z-30 mx-auto flex w-full max-w-lg flex-col border-b border-border bg-background/95 backdrop-blur-md text-foreground">
      <div className="flex h-14 items-center justify-between px-4">
        <div className="flex items-center gap-2">
          {back ? <BackLink href={back.href} /> : <Mark />}
        </div>
        <h1 className="text-base font-bold truncate max-w-[200px] text-center">
          {title}
        </h1>
        <div className="flex items-center justify-end">
          <HeaderRight tabId={tab.id} />
        </div>
      </div>
      {showSearchField ? (
        <div className="border-t border-border px-4 py-2">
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
        </div>
      ) : null}
    </header>
  );
}
