"use client";

import type { RoleAssignmentScope } from "@falak/core/api/generated";
import { Alert, AlertDescription, Button, Field, Input } from "@manovaspace/ui";
import { Textarea } from "@manovaspace/ui/experimental";
import { useState } from "react";
import { useI18n } from "../lib/i18n";
import { opsApi } from "../shared/api";
import { isRateLimited } from "../shared/errors";
import ResponsiveSheet from "./Sheet";

export function RequestAccessDialog({
  open,
  permission,
  scope,
  onClose,
}: {
  open: boolean;
  permission: string;
  scope?: RoleAssignmentScope;
  onClose: () => void;
}) {
  const { t } = useI18n();
  const [note, setNote] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [submitted, setSubmitted] = useState(false);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  if (!open) return null;

  async function handleSubmit() {
    setSubmitting(true);
    setErrorMsg(null);
    try {
      await opsApi.createMyAccessRequest({
        permission,
        scope,
        note: note.trim() || undefined,
      });
      setSubmitted(true);
    } catch (err) {
      if (isRateLimited(err)) {
        setErrorMsg(t("accessRequestRateLimited"));
      } else {
        setErrorMsg(t("listLoadFailed"));
      }
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <ResponsiveSheet
      variant="bottom"
      title={t("accessRequestDialogTitle")}
      onClose={onClose}
      footer={
        <div className="flex w-full items-center justify-end gap-2">
          <Button type="button" variant="outline" onClick={onClose}>
            {submitted ? t("close") : t("cancel")}
          </Button>
          {!submitted && (
            <Button
              type="button"
              disabled={submitting}
              onClick={() => void handleSubmit()}
            >
              {t("accessRequestSubmit")}
            </Button>
          )}
        </div>
      }
    >
      <div className="space-y-4">
        {submitted ? (
          <Alert>
            <AlertDescription>{t("accessRequestSent")}</AlertDescription>
          </Alert>
        ) : (
          <>
            {errorMsg && (
              <Alert variant="destructive">
                <AlertDescription>{errorMsg}</AlertDescription>
              </Alert>
            )}
            <Field label={t("accessRequestPermissionLabel")}>
              <Input value={permission} readOnly dir="ltr" />
            </Field>
            <Field label={t("accessRequestNoteLabel")}>
              <Textarea
                value={note}
                onChange={(e) => setNote(e.target.value)}
                maxLength={500}
                rows={3}
                placeholder={t("accessRequestNotePlaceholder")}
              />
            </Field>
          </>
        )}
      </div>
    </ResponsiveSheet>
  );
}
