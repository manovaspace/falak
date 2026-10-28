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
  /** Pinned below the scrolling body; only the `full` variant renders it. */
  footer?: ReactNode;
  /**
   * `modal` and `drawer` are the original centred and side panels. `bottom`
   * rises from the bottom edge at its content height; `full` fills the screen
   * on phones and becomes a tall bottom panel on larger screens.
   */
  variant?: "modal" | "drawer" | "bottom" | "full";
};

const FOCUSABLE =
  'button:not([disabled]), a[href], input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])';

const BACKDROP_CLASS = {
  modal: "dialog-backdrop",
  drawer: "dialog-backdrop dialog-backdrop--drawer",
  bottom: "dialog-backdrop dialog-backdrop--bottom",
  full: "dialog-backdrop dialog-backdrop--bottom",
} as const;

const SHEET_CLASS = {
  modal: "sheet",
  drawer: "sheet sheet--drawer",
  bottom: "sheet sheet--bottom",
  full: "sheet sheet--full",
} as const;

export default function Sheet({
  title,
  subtitle,
  onClose,
  children,
  footer,
  variant = "modal",
}: SheetProps) {
  const { t } = useI18n();
  const titleId = useId();
  const panelRef = useRef<HTMLDivElement>(null);
  // Read the latest close handler without re-running the focus setup on
  // every render, so callers do not need to memoize it.
  const closeRef = useRef(onClose);

  useEffect(() => {
    closeRef.current = onClose;
  });

  useEffect(() => {
    const returnFocus = document.activeElement as HTMLElement | null;
    panelRef.current?.querySelector<HTMLElement>(FOCUSABLE)?.focus();
    document.body.classList.add("dialog-open");

    const onKey = (event: KeyboardEvent) => {
      if (event.key === "Escape") {
        closeRef.current();
        return;
      }
      if (event.key !== "Tab" || !panelRef.current) return;
      const elements = [
        ...panelRef.current.querySelectorAll<HTMLElement>(FOCUSABLE),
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
      className={BACKDROP_CLASS[variant]}
      role="presentation"
      onMouseDown={(event) => event.target === event.currentTarget && onClose()}
    >
      <div
        className={SHEET_CLASS[variant]}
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
        {variant === "full" ? (
          <>
            <div className="sheet__body">{children}</div>
            {footer && <footer className="sheet__footer">{footer}</footer>}
          </>
        ) : (
          children
        )}
      </div>
    </div>,
    document.body,
  );
}
