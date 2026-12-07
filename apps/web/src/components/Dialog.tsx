"use client";

import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@manovaspace/ui";
import {
  createContext,
  type ReactNode,
  useCallback,
  useContext,
  useRef,
  useState,
} from "react";
import { useI18n } from "../lib/i18n";
import Icon from "./Icon";

const FOCUSABLE_SELECTOR =
  'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])';

type DialogOptions = {
  title: string;
  body: string;
  confirmLabel?: string;
  cancelLabel?: string;
  tone?: "default" | "danger" | "warning";
};

type DialogContextValue = {
  confirm: (options: DialogOptions) => Promise<boolean>;
};

const DialogContext = createContext<DialogContextValue | null>(null);

export function DialogProvider({ children }: { children: ReactNode }) {
  const [request, setRequest] = useState<
    | (DialogOptions & {
        resolve: (value: boolean) => void;
      })
    | null
  >(null);

  const confirm = useCallback((options: DialogOptions) => {
    return new Promise<boolean>((resolve) =>
      setRequest({ ...options, resolve }),
    );
  }, []);

  const close = (result: boolean) => {
    request?.resolve(result);
    setRequest(null);
  };

  return (
    <DialogContext.Provider value={{ confirm }}>
      {children}
      {request && <ConfirmDialog options={request} onClose={close} />}
    </DialogContext.Provider>
  );
}

function ConfirmDialog({
  options,
  onClose,
}: {
  options: DialogOptions;
  onClose: (result: boolean) => void;
}) {
  const { t } = useI18n();
  // The dialog is rendered from a promise rather than a Radix trigger, so
  // remember the element that opened it and put focus back there on close.
  const restoreFocusRef = useRef<HTMLElement | null>(null);
  const titleRef = useRef<HTMLHeadingElement | null>(null);

  const onOpenAutoFocus = (event: Event) => {
    const content = event.currentTarget as HTMLElement | null;
    const active = document.activeElement;
    // A StrictMode remount finds focus already inside; keep the original target.
    if (active instanceof HTMLElement && !content?.contains(active)) {
      restoreFocusRef.current = active;
    }
    if (content && !content.querySelector(FOCUSABLE_SELECTOR)) {
      event.preventDefault();
      titleRef.current?.focus();
    }
  };

  const onCloseAutoFocus = (event: Event) => {
    const target = restoreFocusRef.current;
    restoreFocusRef.current = null;
    if (!target?.isConnected) return;
    event.preventDefault();
    target.focus();
  };

  return (
    <AlertDialog
      open={true}
      onOpenChange={(open: boolean) => {
        if (!open) onClose(false);
      }}
    >
      <AlertDialogContent
        aria-modal="true"
        onOpenAutoFocus={onOpenAutoFocus}
        onCloseAutoFocus={onCloseAutoFocus}
        className="rounded-2xl border-border bg-card shadow-xl max-w-md"
      >
        <div className="grid gap-4 p-6">
          <AlertDialogHeader className="space-y-3">
            <div
              className={`mx-auto flex h-12 w-12 items-center justify-center rounded-xl ${
                options.tone === "danger"
                  ? "bg-destructive/10 text-destructive"
                  : options.tone === "warning"
                    ? "bg-status-warning/10 text-status-warning"
                    : "bg-primary/10 text-primary"
              }`}
            >
              <Icon
                name={
                  options.tone === "warning"
                    ? "warning"
                    : options.tone === "danger"
                      ? "warning"
                      : "check"
                }
              />
            </div>
            <AlertDialogTitle ref={titleRef} tabIndex={-1}>
              <span className="block text-center font-bold text-foreground">
                {options.title}
              </span>
            </AlertDialogTitle>
            <AlertDialogDescription>
              <span className="block text-center">{options.body}</span>
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter className="mt-6 flex-row gap-2 sm:gap-2 justify-center">
            <AlertDialogCancel
              className="flex-1"
              onClick={() => onClose(false)}
            >
              {options.cancelLabel || t("cancel")}
            </AlertDialogCancel>
            <AlertDialogAction
              className={`flex-1 ${
                options.tone === "danger"
                  ? "bg-destructive text-white hover:bg-destructive-hover font-semibold"
                  : options.tone === "warning"
                    ? "bg-status-warning text-status-warning-foreground hover:bg-status-warning/90 font-semibold"
                    : ""
              }`}
              onClick={() => onClose(true)}
            >
              {options.confirmLabel || t("confirm")}
            </AlertDialogAction>
          </AlertDialogFooter>
        </div>
      </AlertDialogContent>
    </AlertDialog>
  );
}

export function useDialog() {
  const value = useContext(DialogContext);
  if (!value) throw new Error("useDialog must be used inside DialogProvider");
  return value;
}
