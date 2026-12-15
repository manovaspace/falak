"use client";

import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  SheetContent,
  SheetDescription,
  SheetHeader,
  Sheet as SheetRoot,
  SheetTitle,
} from "@manovaspace/ui";
import {
  createContext,
  type ReactNode,
  useContext,
  useEffect,
  useRef,
  useState,
} from "react";
import { createPortal } from "react-dom";
import { useI18n } from "../lib/i18n";
import { BackButton, IconButton } from "./ui";

const FOCUSABLE_SELECTOR =
  'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])';

const SheetFooterContext = createContext<HTMLDivElement | null>(null);

/**
 * Renders footer actions into the enclosing `ResponsiveSheet`'s pinned footer
 * slot when mounted inside one, or inline when mounted standalone (e.g. tests).
 */
export function SheetFooterSlot({ children }: { children: ReactNode }) {
  const target = useContext(SheetFooterContext);
  if (target) return createPortal(children, target);
  return (
    <div
      data-slot="sheet-footer"
      className="mt-auto flex flex-row gap-2 border-t border-border bg-card p-3 pb-[max(0.75rem,env(safe-area-inset-bottom))] [&>button]:min-h-11 [&>button:only-child]:flex-1 [&>button:not(:only-child):not(:last-child)]:flex-1 [&>button:not(:only-child):last-child]:flex-2"
    >
      {children}
    </div>
  );
}

type ResponsiveSheetProps = {
  title: string;
  subtitle?: string;
  onClose: () => void;
  children: ReactNode;
  /**
   * Pinned below the scrolling body. `full` always renders it; `bottom` renders
   * it when given, and then the body scrolls above a fixed footer (used by the
   * multi-select picker). Pass the secondary action first and the primary
   * action last: the footer sizes them 1:2 (a lone button fills the row), so
   * callers add no width classes.
   */
  footer?: ReactNode;
  /**
   * `bottom` only: forces the pinned-header/scrolling-body flex layout even
   * without a footer.
   */
  pinned?: boolean;
  /**
   * `bottom` / `full` only (when `pinned` or `footer` is set): rendered above
   * the scrolling body so search/filter controls stay visible while the list scrolls.
   */
  stickySubheader?: ReactNode;
  /**
   * `bottom` only: locks the opened sheet height (at most 85% of the visible
   * viewport) and adjusts to `visualViewport` so an on-screen keyboard does not
   * collapse or cover the list.
   */
  lockHeight?: boolean;
  /** Delays locking the opened height until initial async options have arrived. */
  lockReady?: boolean;
  /**
   * Controls initial focus when the sheet opens. `"heading"` focuses the
   * dialog heading instead of the first input (used on touch devices to avoid
   * opening the software keyboard).
   */
  initialFocusTarget?: "default" | "heading";
  /**
   * `modal` and `drawer` are the original centred and side panels. `bottom`
   * rises from the bottom edge at its content height; `full` fills the screen
   * on phones and becomes a tall bottom panel on larger screens.
   */
  variant?: "modal" | "drawer" | "bottom" | "full";
  /**
   * Defaults to true. Keep the sheet mounted and toggle this to close it, so
   * Radix can play the exit animation before removing the content.
   */
  open?: boolean;
  /** `full` only: shows a back control at the start of the header. */
  onBack?: () => void;
  /** `full` only: rendered in the header row before the close button. */
  actions?: ReactNode;
  /**
   * `full` only: when this value changes while open (not on mount), the heading
   * takes focus and the body scrolls to top.
   */
  focusKey?: string | number;
};

// The kit exports the Radix Sheet root only; this composes the app panel and its variants.
// Radix handles focus, Escape and outside clicks, and reports them through
// onOpenChange. Callers that mount this only while open skip the exit animation.
export default function ResponsiveSheet({
  title,
  subtitle,
  onClose,
  children,
  footer,
  pinned: pinnedProp = false,
  stickySubheader,
  lockHeight = false,
  lockReady = true,
  initialFocusTarget = "default",
  variant = "modal",
  open = true,
  onBack,
  actions,
  focusKey,
}: ResponsiveSheetProps) {
  const { t, locale } = useI18n();
  // Callers open and close this component through `open`, with no Radix trigger
  // for Radix to restore focus to, so remember the element that had focus.
  const restoreFocusRef = useRef<HTMLElement | null>(null);
  const headingRef = useRef<HTMLHeadingElement | null>(null);
  const bodyRef = useRef<HTMLElement | null>(null);
  const contentRef = useRef<HTMLDivElement | null>(null);
  const lockedHeightRef = useRef<number | null>(null);
  const focusKeyRef = useRef(focusKey);
  const [footerNode, setFooterNode] = useState<HTMLDivElement | null>(null);

  useEffect(() => {
    const el = contentRef.current;
    if (!open || !lockHeight || variant !== "bottom") {
      lockedHeightRef.current = null;
      if (el) {
        el.style.height = "";
        el.style.maxHeight = "";
        el.style.bottom = "";
      }
      return;
    }

    const syncViewport = () => {
      const node = contentRef.current;
      if (!node) return;
      const vv = window.visualViewport;
      const vvHeight = vv?.height ?? window.innerHeight;
      const maxVisible = Math.floor(vvHeight * 0.85);
      const inset = vv
        ? Math.max(0, window.innerHeight - vv.height - vv.offsetTop)
        : 0;

      if (lockReady && lockedHeightRef.current === null) {
        const measured = node.getBoundingClientRect().height;
        if (measured > 0) {
          lockedHeightRef.current = Math.min(measured, maxVisible);
        }
      }

      node.style.maxHeight = `${maxVisible}px`;
      node.style.bottom = inset > 0 ? `${inset}px` : "";
      if (lockedHeightRef.current !== null) {
        node.style.height = `${Math.min(lockedHeightRef.current, maxVisible)}px`;
      }
    };

    const raf = window.requestAnimationFrame(syncViewport);
    const vv = window.visualViewport;
    vv?.addEventListener("resize", syncViewport);
    vv?.addEventListener("scroll", syncViewport);
    window.addEventListener("resize", syncViewport);

    return () => {
      window.cancelAnimationFrame(raf);
      vv?.removeEventListener("resize", syncViewport);
      vv?.removeEventListener("scroll", syncViewport);
      window.removeEventListener("resize", syncViewport);
    };
  }, [open, lockHeight, lockReady, variant]);

  // A changed focusKey while open moves focus to the heading and resets the body
  // scroll. The first render and changes made while closed are recorded but skipped.
  useEffect(() => {
    if (Object.is(focusKeyRef.current, focusKey)) return;
    focusKeyRef.current = focusKey;
    if (!open) return;
    bodyRef.current?.scrollTo({ top: 0 });
    headingRef.current?.focus();
  }, [focusKey, open]);

  const onOpenAutoFocus = (event: Event) => {
    const content = event.currentTarget as HTMLElement | null;
    const active = document.activeElement;
    // A StrictMode remount finds focus already inside; keep the original target.
    if (active instanceof HTMLElement && !content?.contains(active)) {
      restoreFocusRef.current = active;
    }
    // Read-only panels (or touch pickers that must not open the keyboard) focus the heading.
    if (
      initialFocusTarget === "heading" ||
      (content && !content.querySelector(FOCUSABLE_SELECTOR))
    ) {
      event.preventDefault();
      headingRef.current?.focus();
    }
  };

  const onCloseAutoFocus = (event: Event) => {
    const target = restoreFocusRef.current;
    restoreFocusRef.current = null;
    if (!target?.isConnected) return;
    event.preventDefault();
    target.focus();
  };

  const onOpenChange = (nextOpen: boolean) => {
    if (!nextOpen) onClose();
  };
  // The library close button has an English-only label, so the app renders its own.
  const closeButton = (
    <IconButton
      icon="close"
      label={t("close")}
      onClick={onClose}
      className="size-11 shrink-0 shadow-none border-0 bg-transparent hover:bg-muted"
    />
  );

  if (variant === "drawer") {
    return (
      <SheetRoot open={open} onOpenChange={onOpenChange}>
        <SheetContent
          side={locale === "fa" ? "left" : "right"}
          showCloseButton={false}
          aria-modal="true"
          onOpenAutoFocus={onOpenAutoFocus}
          onCloseAutoFocus={onCloseAutoFocus}
        >
          <div className="flex items-start justify-between gap-4">
            <div className="flex min-h-11 flex-1 flex-col justify-center">
              <SheetHeader>
                <SheetTitle ref={headingRef} tabIndex={-1}>
                  {title}
                </SheetTitle>
                {subtitle && <SheetDescription>{subtitle}</SheetDescription>}
              </SheetHeader>
            </div>
            {closeButton}
          </div>
          <div className="min-h-0 flex-1 overflow-y-auto overscroll-contain">
            {children}
          </div>
        </SheetContent>
      </SheetRoot>
    );
  }

  if (variant === "bottom" || variant === "full") {
    const full = variant === "full";
    // A pinned footer needs the body to scroll on its own, so the bottom sheet
    // becomes a flex column capped at 85dvh instead of scrolling as a whole.
    const pinned = full || pinnedProp || Boolean(footer);
    return (
      <SheetRoot open={open} onOpenChange={onOpenChange}>
        <SheetContent
          ref={contentRef}
          side="bottom"
          showCloseButton={false}
          aria-modal="true"
          onOpenAutoFocus={onOpenAutoFocus}
          onCloseAutoFocus={onCloseAutoFocus}
          className={
            full
              ? "flex h-[min(100dvh,52rem)] flex-col gap-0 max-md:h-dvh"
              : pinned
                ? "flex max-h-[85dvh] flex-col gap-0 overflow-hidden"
                : "max-h-[85dvh] gap-0 overflow-y-auto"
          }
        >
          <div className="flex items-start justify-between gap-3 border-b border-border px-5 pt-4 pb-3">
            {full && onBack && (
              <BackButton
                label={t("back")}
                onClick={onBack}
                className="size-11 shrink-0 shadow-none border-0 bg-transparent hover:bg-muted"
              />
            )}
            <div
              data-slot="sheet-header"
              className="flex min-h-11 flex-1 flex-col justify-center gap-1 text-start"
            >
              <SheetTitle ref={headingRef} tabIndex={-1}>
                {title}
              </SheetTitle>
              {subtitle && <SheetDescription>{subtitle}</SheetDescription>}
            </div>
            <div className="flex shrink-0 items-center gap-1">
              {full && actions}
              {closeButton}
            </div>
          </div>
          {pinned ? (
            <SheetFooterContext.Provider value={footerNode}>
              {stickySubheader && (
                <div className="shrink-0 px-5 pt-4 pb-2">{stickySubheader}</div>
              )}
              <section
                ref={bodyRef}
                aria-label={title}
                // biome-ignore lint/a11y/noNoninteractiveTabindex: the scroll region must be keyboard-focusable so keyboard users can scroll content with no focusable children (axe scrollable-region-focusable).
                tabIndex={0}
                className={
                  stickySubheader
                    ? "min-h-0 flex-1 overflow-y-auto overscroll-contain px-5 pb-5 pt-2"
                    : "min-h-0 flex-1 overflow-y-auto overscroll-contain p-5"
                }
              >
                {children}
              </section>
              <div
                ref={setFooterNode}
                data-slot="sheet-footer"
                className="mt-auto empty:hidden flex flex-row gap-2 border-t border-border bg-card p-3 pb-[max(0.75rem,env(safe-area-inset-bottom))] [&>button]:min-h-11 [&>button:only-child]:flex-1 [&>button:not(:only-child):not(:last-child)]:flex-1 [&>button:not(:only-child):last-child]:flex-2"
              >
                {footer}
              </div>
            </SheetFooterContext.Provider>
          ) : (
            <div className="p-5">{children}</div>
          )}
        </SheetContent>
      </SheetRoot>
    );
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent
        showCloseButton={false}
        aria-modal="true"
        onOpenAutoFocus={onOpenAutoFocus}
        onCloseAutoFocus={onCloseAutoFocus}
      >
        <div className="flex items-start justify-between gap-4">
          <div className="flex min-h-11 flex-1 flex-col justify-center">
            <DialogHeader>
              <DialogTitle ref={headingRef} tabIndex={-1}>
                {title}
              </DialogTitle>
              {subtitle && <DialogDescription>{subtitle}</DialogDescription>}
            </DialogHeader>
          </div>
          {closeButton}
        </div>
        <div className="min-h-0 flex-1 overflow-y-auto overscroll-contain">
          {children}
        </div>
      </DialogContent>
    </Dialog>
  );
}
