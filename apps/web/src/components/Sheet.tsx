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
import { type ReactNode, useEffect, useRef } from "react";
import { useI18n } from "../lib/i18n";
import { BackButton, IconButton } from "./ui";

const FOCUSABLE_SELECTOR =
  'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])';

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
  const focusKeyRef = useRef(focusKey);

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
    // Read-only panels have nothing to tab to; the heading then takes focus.
    if (content && !content.querySelector(FOCUSABLE_SELECTOR)) {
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
            <SheetHeader className="flex-1">
              <SheetTitle ref={headingRef} tabIndex={-1}>
                {title}
              </SheetTitle>
              {subtitle && <SheetDescription>{subtitle}</SheetDescription>}
            </SheetHeader>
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
    const pinned = full || Boolean(footer);
    return (
      <SheetRoot open={open} onOpenChange={onOpenChange}>
        <SheetContent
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
          <div className="flex items-start justify-between gap-4 border-b border-border px-5 pt-5 pb-3">
            {full && onBack && (
              <BackButton
                label={t("back")}
                onClick={onBack}
                className="size-11 shrink-0 shadow-none border-0 bg-transparent hover:bg-muted"
              />
            )}
            <div
              data-slot="sheet-header"
              className="flex flex-1 flex-col gap-1 text-start"
            >
              <SheetTitle ref={headingRef} tabIndex={-1}>
                {title}
              </SheetTitle>
              {subtitle && <SheetDescription>{subtitle}</SheetDescription>}
            </div>
            {full && actions && (
              <div className="flex items-center gap-1">{actions}</div>
            )}
            {closeButton}
          </div>
          {pinned ? (
            <>
              <section
                ref={bodyRef}
                aria-label={title}
                // biome-ignore lint/a11y/noNoninteractiveTabindex: the scroll region must be keyboard-focusable so keyboard users can scroll content with no focusable children (axe scrollable-region-focusable).
                tabIndex={0}
                className="min-h-0 flex-1 overflow-y-auto overscroll-contain p-5"
              >
                {children}
              </section>
              {footer && (
                <div
                  data-slot="sheet-footer"
                  className="mt-auto flex flex-row gap-2 border-t border-border bg-card p-3 pb-[max(0.75rem,env(safe-area-inset-bottom))] [&>button]:min-h-11 [&>button:only-child]:flex-1 [&>button:not(:only-child):not(:last-child)]:flex-1 [&>button:not(:only-child):last-child]:flex-2"
                >
                  {footer}
                </div>
              )}
            </>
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
          <DialogHeader className="flex-1">
            <DialogTitle ref={headingRef} tabIndex={-1}>
              {title}
            </DialogTitle>
            {subtitle && <DialogDescription>{subtitle}</DialogDescription>}
          </DialogHeader>
          {closeButton}
        </div>
        <div className="min-h-0 flex-1 overflow-y-auto overscroll-contain">
          {children}
        </div>
      </DialogContent>
    </Dialog>
  );
}
