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
import type { ReactNode } from "react";
import { useI18n } from "../lib/i18n";
import { IconButton } from "./ui";

type SheetProps = {
  title: string;
  subtitle?: string;
  onClose: () => void;
  children: ReactNode;
  variant?: "modal" | "drawer";
};

// Callers mount this only while it is open. Radix handles focus, Escape and
// outside clicks, and reports them through onOpenChange.
export default function Sheet({
  title,
  subtitle,
  onClose,
  children,
  variant = "modal",
}: SheetProps) {
  const { t } = useI18n();
  const onOpenChange = (open: boolean) => {
    if (!open) onClose();
  };
  // The library close button has an English-only label, so the app renders its own.
  const closeButton = (
    <IconButton icon="close" label={t("close")} onClick={onClose} />
  );

  if (variant === "drawer") {
    return (
      <SheetRoot open onOpenChange={onOpenChange}>
        <SheetContent side="right" showCloseButton={false}>
          <div className="flex items-start justify-between gap-4">
            <SheetHeader className="flex-1">
              <SheetTitle>{title}</SheetTitle>
              {subtitle && <SheetDescription>{subtitle}</SheetDescription>}
            </SheetHeader>
            {closeButton}
          </div>
          {children}
        </SheetContent>
      </SheetRoot>
    );
  }

  return (
    <Dialog open onOpenChange={onOpenChange}>
      <DialogContent showCloseButton={false}>
        <div className="flex items-start justify-between gap-4">
          <DialogHeader className="flex-1">
            <DialogTitle>{title}</DialogTitle>
            {subtitle && <DialogDescription>{subtitle}</DialogDescription>}
          </DialogHeader>
          {closeButton}
        </div>
        {children}
      </DialogContent>
    </Dialog>
  );
}
