"use client";

import { Button, FieldMessage } from "@manovaspace/ui";
import { type FormEvent, useEffect, useRef, useState } from "react";
import { PasswordField } from "../../components/auth/PasswordField";
import { LoadingSpinner } from "../../components/loading/LoadingSpinner";
import ResponsiveSheet from "../../components/Sheet";
import { type MessageKey, useI18n } from "../../lib/i18n";
import { checkNewPassword } from "../../lib/invite-acceptance";
import { passwordErrorKey } from "../../lib/sign-in-methods";
import { opsApi } from "../../shared/api";

/** Sets a password, or changes it with the current one. A Google-only account sets one without a current password. */
export function PasswordSheet({
  hasPassword,
  onClose,
  onSaved,
}: {
  hasPassword: boolean;
  onClose: () => void;
  onSaved: () => void;
}) {
  const { t } = useI18n();
  const [current, setCurrent] = useState("");
  const [next, setNext] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<MessageKey | null>(null);
  const errorRef = useRef<HTMLParagraphElement>(null);
  const currentRef = useRef<HTMLInputElement>(null);
  const nextRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    if (error) errorRef.current?.focus();
  }, [error]);

  const save = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (busy) return;
    if (hasPassword && current.length === 0) {
      setError("invitePasswordRequired");
      currentRef.current?.focus();
      return;
    }
    const problem = checkNewPassword(next);
    if (problem) {
      setError(
        problem === "required"
          ? "invitePasswordRequired"
          : "invitePasswordShort",
      );
      nextRef.current?.focus();
      return;
    }
    setBusy(true);
    setError(null);
    try {
      await opsApi.changePassword(
        hasPassword
          ? { current_password: current, new_password: next }
          : { new_password: next },
      );
      onSaved();
    } catch (failure) {
      setBusy(false);
      setError(passwordErrorKey(failure));
    }
  };

  const title = hasPassword
    ? t("passwordChangeAction")
    : t("passwordSetAction");

  return (
    <ResponsiveSheet variant="bottom" title={title} onClose={onClose}>
      <form
        onSubmit={(event) => void save(event)}
        noValidate
        className="grid gap-4"
      >
        {hasPassword && (
          <div className="space-y-1.5">
            <PasswordField
              id="me-password-current"
              label={t("passwordCurrentLabel")}
              inputRef={currentRef}
              value={current}
              onValueChange={(value) => {
                setCurrent(value);
                setError(null);
              }}
              autoComplete="current-password"
              aria-describedby={error ? "me-password-error" : undefined}
            />
          </div>
        )}
        <div className="space-y-1.5">
          <PasswordField
            id="me-password-new"
            label={t("passwordNewLabel")}
            inputRef={nextRef}
            value={next}
            onValueChange={(value) => {
              setNext(value);
              setError(null);
            }}
            autoComplete="new-password"
            aria-describedby="me-password-help"
          />
          <p
            id="me-password-help"
            className="m-0 text-sm text-muted-foreground"
          >
            {t("passwordHelp")}
          </p>
        </div>
        {error && (
          <FieldMessage
            id="me-password-error"
            ref={errorRef}
            tabIndex={-1}
            variant="error"
            role="alert"
          >
            {t(error)}
          </FieldMessage>
        )}
        <div className="flex flex-col gap-2">
          <Button
            type="submit"
            className="min-h-11 w-full font-bold"
            disabled={busy}
            aria-busy={busy || undefined}
          >
            {busy && (
              <LoadingSpinner size="sm" tone="inverse" className="me-2" />
            )}
            {title}
          </Button>
          <Button
            type="button"
            variant="ghost"
            className="min-h-11 w-full"
            onClick={onClose}
          >
            {t("cancel")}
          </Button>
        </div>
      </form>
    </ResponsiveSheet>
  );
}
