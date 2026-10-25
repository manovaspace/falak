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
  useState,
} from "react";
import { useI18n } from "../lib/i18n";
import Icon from "./Icon";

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

  return (
    <AlertDialog
      open={true}
      onOpenChange={(open: boolean) => {
        if (!open) onClose(false);
      }}
    >
      <AlertDialogContent className="rounded-2xl border border-border bg-card p-6 shadow-xl max-w-md">
        <AlertDialogHeader className="space-y-3">
          <div
            className={`mx-auto flex h-12 w-12 items-center justify-center rounded-xl ${
              options.tone === "danger"
                ? "bg-destructive/10 text-destructive"
                : options.tone === "warning"
                  ? "bg-amber-500/10 text-amber-500"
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
          <AlertDialogTitle className="text-center text-lg font-bold text-foreground">
            {options.title}
          </AlertDialogTitle>
          <AlertDialogDescription className="text-center text-sm text-muted-foreground">
            {options.body}
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter className="mt-6 flex-row gap-2 sm:gap-2 justify-center">
          <AlertDialogAction
            className={`flex-1 ${
              options.tone === "danger"
                ? "bg-destructive text-white hover:bg-destructive-hover font-semibold"
                : options.tone === "warning"
                  ? "bg-amber-600 hover:bg-amber-700 text-white font-semibold"
                  : ""
            }`}
            onClick={() => onClose(true)}
          >
            {options.confirmLabel || t("confirm")}
          </AlertDialogAction>
          <AlertDialogCancel className="flex-1" onClick={() => onClose(false)}>
            {options.cancelLabel || t("cancel")}
          </AlertDialogCancel>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}

export function useDialog() {
  const value = useContext(DialogContext);
  if (!value) throw new Error("useDialog must be used inside DialogProvider");
  return value;
}
