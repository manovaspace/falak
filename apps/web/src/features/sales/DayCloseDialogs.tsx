"use client";

import {
  AlertDialog,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  Button,
  Field,
  FieldMessage,
} from "@manovaspace/ui";
import { Textarea } from "@manovaspace/ui/experimental";
import { type MessageKey, useI18n } from "../../lib/i18n";
import type { FinalizeWarning } from "./model/day-close-math";
import { minorToToman } from "./model/money";

export type FinalizeDialogProps = {
  open: boolean;
  warning: FinalizeWarning;
  note: string;
  onNoteChange: (note: string) => void;
  /** Set after a confirm that the note did not satisfy. */
  noteError: boolean;
  pending: boolean;
  onCancel: () => void;
  onConfirm: () => void;
};

/** Warning before a close with a cash or tip-box difference: names the difference and needs a note. */
export function FinalizeDialog({
  open,
  warning,
  note,
  onNoteChange,
  noteError,
  pending,
  onCancel,
  onConfirm,
}: FinalizeDialogProps) {
  const { t, localizeDigits } = useI18n();
  const amount = (minor: number) =>
    localizeDigits(
      String(minorToToman(Math.abs(minor)).toLocaleString("en-US")),
    );
  return (
    <AlertDialog
      open={open}
      onOpenChange={(next) => (next ? undefined : onCancel())}
    >
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>
            {t("dayCloseFinalizeWarningTitle")}
          </AlertDialogTitle>
          <AlertDialogDescription>
            {t("dayCloseFinalizeWarningBody")}
          </AlertDialogDescription>
        </AlertDialogHeader>
        <div className="flex flex-col gap-2 text-sm">
          {warning.cashDifference !== 0 && (
            <p className="font-semibold">
              {t("dayCloseCashDifferenceLine").replace(
                "{amount}",
                amount(warning.cashDifference),
              )}
            </p>
          )}
          {warning.tipBoxDifference !== 0 && (
            <p className="font-semibold">
              {t("dayCloseTipDifferenceLine").replace(
                "{amount}",
                amount(warning.tipBoxDifference),
              )}
            </p>
          )}
        </div>
        <Field
          label={t("dayCloseDifferenceNoteLabel")}
          htmlFor="day-close-difference-note"
          required
        >
          <Textarea
            id="day-close-difference-note"
            rows={3}
            value={note}
            placeholder={t("dayCloseDifferenceNotePlaceholder")}
            onChange={(event) => onNoteChange(event.target.value)}
            aria-invalid={noteError || undefined}
            aria-required="true"
          />
        </Field>
        {noteError && (
          <FieldMessage variant="error">
            {t("dayCloseDifferenceNoteRequired")}
          </FieldMessage>
        )}
        <AlertDialogFooter>
          <Button
            type="button"
            variant="secondary"
            size="touch"
            onClick={onCancel}
          >
            {t("cancel")}
          </Button>
          <Button
            type="button"
            size="touch"
            disabled={pending}
            aria-busy={pending || undefined}
            onClick={onConfirm}
          >
            {t("dayCloseCloseAction")}
          </Button>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}

export type ReopenDialogProps = {
  open: boolean;
  reason: string;
  onReasonChange: (reason: string) => void;
  reasonError: boolean;
  pending: boolean;
  errorKey: MessageKey | null;
  onCancel: () => void;
  onConfirm: () => void;
};

/** Reopen confirmation: the reason is required; cancel first, confirm last. */
export function ReopenDialog({
  open,
  reason,
  onReasonChange,
  reasonError,
  pending,
  errorKey,
  onCancel,
  onConfirm,
}: ReopenDialogProps) {
  const { t } = useI18n();
  return (
    <AlertDialog
      open={open}
      onOpenChange={(next) => (next ? undefined : onCancel())}
    >
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{t("dayCloseReopenTitle")}</AlertDialogTitle>
          <AlertDialogDescription>
            {t("dayCloseReopenBody")}
          </AlertDialogDescription>
        </AlertDialogHeader>
        <Field
          label={t("dayCloseReopenReasonLabel")}
          htmlFor="day-close-reopen-reason"
          required
        >
          <Textarea
            id="day-close-reopen-reason"
            rows={3}
            value={reason}
            placeholder={t("dayCloseReopenReasonPlaceholder")}
            onChange={(event) => onReasonChange(event.target.value)}
            aria-invalid={reasonError || undefined}
            aria-required="true"
          />
        </Field>
        {reasonError && (
          <FieldMessage variant="error">
            {t("dayCloseReopenReasonRequired")}
          </FieldMessage>
        )}
        {errorKey && <FieldMessage variant="error">{t(errorKey)}</FieldMessage>}
        <AlertDialogFooter>
          <Button
            type="button"
            variant="secondary"
            size="touch"
            onClick={onCancel}
          >
            {t("cancel")}
          </Button>
          <Button
            type="button"
            variant="destructive"
            size="touch"
            disabled={pending}
            aria-busy={pending || undefined}
            onClick={onConfirm}
          >
            {t("dayCloseReopenConfirm")}
          </Button>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
