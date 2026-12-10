"use client";

import { Button } from "@manovaspace/ui";
import { type FormEvent, useMemo, useState } from "react";
import {
  FormPasswordField,
  FormRootError,
  useFormRootMessage,
} from "../../components/forms";
import { LoadingSpinner } from "../../components/loading/LoadingSpinner";
import ResponsiveSheet from "../../components/Sheet";
import { useI18n } from "../../lib/i18n";
import { passwordErrorKey } from "../../lib/sign-in-methods";
import { opsApi } from "../../shared/api";
import { useZodForm } from "../../shared/forms";
import {
  PASSWORD_FORM_FIELDS,
  passwordFormSchema,
} from "./model/password-form";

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
  const [busy, setBusy] = useState(false);
  const schema = useMemo(() => passwordFormSchema(hasPassword), [hasPassword]);
  const { form, submit } = useZodForm(schema, {
    defaultValues: {
      [PASSWORD_FORM_FIELDS.current]: "",
      [PASSWORD_FORM_FIELDS.next]: "",
    },
    // Errors appear on submit only. Typing clears them (see clearErrors below).
    reValidateMode: "onSubmit",
  });
  const message = useFormRootMessage(form.control);

  const save = submit(
    async (values) => {
      setBusy(true);
      try {
        await opsApi.changePassword(
          hasPassword
            ? {
                current_password: values[PASSWORD_FORM_FIELDS.current],
                new_password: values[PASSWORD_FORM_FIELDS.next],
              }
            : { new_password: values[PASSWORD_FORM_FIELDS.next] },
        );
        onSaved();
      } catch (failure) {
        setBusy(false);
        form.setError("root", {
          type: "server",
          message: passwordErrorKey(failure),
        });
      }
    },
    (errors) => {
      form.setError("root", {
        type: "validation",
        message:
          errors[PASSWORD_FORM_FIELDS.current]?.message ??
          errors[PASSWORD_FORM_FIELDS.next]?.message,
      });
    },
  );

  const clearErrors = () => form.clearErrors();

  const title = hasPassword
    ? t("passwordChangeAction")
    : t("passwordSetAction");

  return (
    <ResponsiveSheet variant="bottom" title={title} onClose={onClose}>
      <form
        onSubmit={(event: FormEvent<HTMLFormElement>) => {
          event.preventDefault();
          if (busy) return;
          void save(event);
        }}
        noValidate
        className="grid gap-4"
      >
        {hasPassword && (
          <FormPasswordField
            control={form.control}
            name={PASSWORD_FORM_FIELDS.current}
            id="me-password-current"
            label={t("passwordCurrentLabel")}
            autoComplete="current-password"
            showError={false}
            aria-describedby={message ? "me-password-error" : undefined}
            onValueChange={clearErrors}
            className="block gap-0 space-y-1.5"
          />
        )}
        <FormPasswordField
          control={form.control}
          name={PASSWORD_FORM_FIELDS.next}
          id="me-password-new"
          label={t("passwordNewLabel")}
          autoComplete="new-password"
          showError={false}
          aria-describedby="me-password-help"
          onValueChange={clearErrors}
          className="block gap-0 space-y-1.5"
        >
          <p
            id="me-password-help"
            className="m-0 text-sm text-muted-foreground"
          >
            {t("passwordHelp")}
          </p>
        </FormPasswordField>
        <FormRootError
          control={form.control}
          id="me-password-error"
          focusOnShow
        />
        <div className="flex flex-col gap-2">
          <Button
            type="submit"
            size="touch"
            className="w-full"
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
            size="touch"
            className="w-full"
            onClick={onClose}
          >
            {t("cancel")}
          </Button>
        </div>
      </form>
    </ResponsiveSheet>
  );
}
