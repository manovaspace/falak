"use client";

import {
  createContext,
  type ReactNode,
  useCallback,
  useContext,
  useEffect,
  useRef,
  useState,
} from "react";
import { createPortal } from "react-dom";
import { useI18n } from "../lib/i18n";
import Icon from "./Icon";
import { Button, IconButton } from "./ui";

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
  const panelRef = useRef<HTMLDivElement>(null);
  const returnFocus = useRef(document.activeElement as HTMLElement | null);

  useEffect(() => {
    const panel = panelRef.current;
    const first = panel?.querySelector<HTMLElement>("button");
    first?.focus();
    const onKey = (event: KeyboardEvent) => {
      if (event.key === "Escape") onClose(false);
      if (event.key === "Tab" && panel) {
        const elements = [...panel.querySelectorAll<HTMLElement>("button")];
        const firstElement = elements[0];
        const lastElement = elements[elements.length - 1];
        if (!firstElement || !lastElement) return;
        if (event.shiftKey && document.activeElement === firstElement) {
          event.preventDefault();
          lastElement.focus();
        } else if (!event.shiftKey && document.activeElement === lastElement) {
          event.preventDefault();
          firstElement.focus();
        }
      }
    };
    document.addEventListener("keydown", onKey);
    document.body.classList.add("dialog-open");
    return () => {
      document.removeEventListener("keydown", onKey);
      document.body.classList.remove("dialog-open");
      returnFocus.current?.focus();
    };
  }, [onClose]);

  if (typeof document === "undefined") return null;

  return createPortal(
    <div
      className="dialog-backdrop"
      role="presentation"
      onMouseDown={(event) =>
        event.target === event.currentTarget && onClose(false)
      }
    >
      <div
        className="dialog"
        role="alertdialog"
        aria-modal="true"
        aria-labelledby="dialog-title"
        aria-describedby="dialog-body"
        ref={panelRef}
      >
        <div
          className={`dialog__symbol dialog__symbol--${options.tone || "default"}`}
        >
          <Icon
            name={
              options.tone === "warning"
                ? "warning"
                : options.tone === "danger"
                  ? "waste"
                  : "check"
            }
          />
        </div>
        <IconButton
          icon="close"
          label={t("close")}
          className="dialog__close"
          onClick={() => onClose(false)}
        />
        <h2 id="dialog-title">{options.title}</h2>
        <p id="dialog-body">{options.body}</p>
        <div className="dialog__actions">
          <Button
            variant={options.tone === "danger" ? "danger" : "primary"}
            onClick={() => onClose(true)}
          >
            {options.confirmLabel || t("confirm")}
          </Button>
          <Button variant="secondary" onClick={() => onClose(false)}>
            {options.cancelLabel || t("cancel")}
          </Button>
        </div>
      </div>
    </div>,
    document.body,
  );
}

export function useDialog() {
  const value = useContext(DialogContext);
  if (!value) throw new Error("useDialog must be used inside DialogProvider");
  return value;
}
