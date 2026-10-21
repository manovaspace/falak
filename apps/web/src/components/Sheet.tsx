"use client";

import { type ReactNode, useEffect, useId, useRef } from "react";
import { createPortal } from "react-dom";
import { useI18n } from "../lib/i18n";
import { IconButton } from "./ui";

type SheetProps = {
  title: string;
  subtitle?: string;
  onClose: () => void;
  children: ReactNode;
  variant?: "modal" | "drawer";
};

export default function Sheet({
  title,
  subtitle,
  onClose,
  children,
  variant = "modal",
}: SheetProps) {
  const { t } = useI18n();
  const titleId = useId();
  const panelRef = useRef<HTMLDivElement>(null);
  // Read the latest close handler without re-running the focus setup on
  // every render, so callers do not need to memoize it.
  const closeRef = useRef(onClose);
  const isDrawer = variant === "drawer";

  useEffect(() => {
    closeRef.current = onClose;
  });

  useEffect(() => {
    const returnFocus = document.activeElement as HTMLElement | null;
    panelRef.current?.querySelector<HTMLElement>("button")?.focus();
    document.body.classList.add("dialog-open");

    const onKey = (event: KeyboardEvent) => {
      if (event.key === "Escape") {
        closeRef.current();
        return;
      }
      if (event.key !== "Tab" || !panelRef.current) return;
      const elements = [
        ...panelRef.current.querySelectorAll<HTMLElement>("button"),
      ];
      const first = elements[0];
      const last = elements[elements.length - 1];
      if (!first || !last) return;
      if (event.shiftKey && document.activeElement === first) {
        event.preventDefault();
        last.focus();
      } else if (!event.shiftKey && document.activeElement === last) {
        event.preventDefault();
        first.focus();
      }
    };

    document.addEventListener("keydown", onKey);
    return () => {
      document.removeEventListener("keydown", onKey);
      document.body.classList.remove("dialog-open");
      returnFocus?.focus();
    };
  }, []);

  if (typeof document === "undefined") return null;

  return createPortal(
    <div
      className={
        isDrawer ? "dialog-backdrop dialog-backdrop--drawer" : "dialog-backdrop"
      }
      role="presentation"
      onMouseDown={(event) => event.target === event.currentTarget && onClose()}
    >
      <div
        className={isDrawer ? "sheet sheet--drawer" : "sheet"}
        role="dialog"
        aria-modal="true"
        aria-labelledby={titleId}
        ref={panelRef}
      >
        <header className="sheet__header">
          <div>
            <h2 id={titleId}>{title}</h2>
            {subtitle && <p>{subtitle}</p>}
          </div>
          <IconButton icon="close" label={t("close")} onClick={onClose} />
        </header>
        {children}
      </div>
    </div>,
    document.body,
  );
}
