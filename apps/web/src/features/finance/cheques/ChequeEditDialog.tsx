"use client";

import type { Cheque } from "@falak/core/api/generated";
import {
  Alert,
  AlertDescription,
  Button,
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  Field,
  FieldMessage,
  Input,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import { Textarea } from "@manovaspace/ui/experimental";
import { useEffect, useState } from "react";
import { OptionalWheelDatePicker } from "../../../components/OptionalWheelDatePicker";
import { useI18n } from "../../../lib/i18n";
import { minorUnitsToToman } from "../../../lib/payment-rules";
import { usePartyOptions } from "../api/parties";
import { useUpdateChequeDraft } from "./api/cheques";
import {
  isValidSayad16,
  normalizeDigits,
  transitionErrorKey,
} from "./model/transitions";

export type ChequeEditDialogProps = {
  cheque: Cheque | null;
  onClose: () => void;
};

/**
 * Dialog to fill in or edit a `drafted` (issued cheque-book leaf) or `received`
 * payment cheque before it is registered or linked to a payment.
 */
export function ChequeEditDialog({ cheque, onClose }: ChequeEditDialogProps) {
  const { t } = useI18n();
  const [amountToman, setAmountToman] = useState("");
  const [dueDate, setDueDate] = useState("");
  const [issueDate, setIssueDate] = useState("");
  const [payeePartyId, setPayeePartyId] = useState("");
  const [sayadId, setSayadId] = useState("");
  const [branch, setBranch] = useState("");
  const [note, setNote] = useState("");
  const [fieldError, setFieldError] = useState<string | null>(null);
  const [submitError, setSubmitError] = useState<string | null>(null);

  const parties = usePartyOptions({ enabled: Boolean(cheque) });
  const update = useUpdateChequeDraft(cheque?.id ?? "");

  useEffect(() => {
    if (!cheque) return;
    const toman = minorUnitsToToman(cheque.amount_minor_units);
    setAmountToman(toman > 0 ? String(toman) : "");
    setDueDate(cheque.due_date ?? "");
    setIssueDate(cheque.issue_date ?? "");
    setPayeePartyId(cheque.payee_party_id ?? "");
    setSayadId(cheque.sayad_id ?? "");
    setBranch(cheque.branch ?? "");
    setNote(cheque.note ?? "");
    setFieldError(null);
    setSubmitError(null);
  }, [cheque]);

  if (!cheque) return null;

  const isPending = update.isPending;

  async function handleSubmit() {
    if (!cheque || isPending) return;
    setFieldError(null);
    setSubmitError(null);

    const normalizedAmount = normalizeDigits(amountToman.trim());
    const tomanValue =
      normalizedAmount === "" ? 0 : Number(normalizedAmount.replace(/,/g, ""));
    if (!Number.isFinite(tomanValue) || tomanValue < 0) {
      setFieldError(t("chequesFormAmountInvalid"));
      return;
    }
    if (issueDate && dueDate && dueDate < issueDate) {
      setFieldError(t("chequesFormDueBeforeIssue"));
      return;
    }
    const normalizedSayad = normalizeDigits(sayadId.trim());
    if (normalizedSayad && !isValidSayad16(normalizedSayad)) {
      setFieldError(t("chequesFormSayadInvalid"));
      return;
    }

    try {
      await update.mutateAsync({
        amount_minor_units: Math.round(tomanValue * 10),
        ...(issueDate ? { issue_date: issueDate } : {}),
        ...(dueDate ? { due_date: dueDate } : {}),
        payee_party_id: payeePartyId || null,
        sayad_id: normalizedSayad || null,
        branch: branch.trim() || null,
        note: note.trim() || null,
        expected_version: cheque.version,
      });
      onClose();
    } catch (err) {
      setSubmitError(t(transitionErrorKey(err)) || t("chequesEditFailed"));
    }
  }

  return (
    <Dialog
      open
      onOpenChange={(open) => {
        if (!open && !isPending) onClose();
      }}
    >
      <DialogContent className="max-w-lg">
        <DialogHeader>
          <DialogTitle>
            {t("chequesEditTitle")} · {cheque.serial}
          </DialogTitle>
        </DialogHeader>

        <div className="flex flex-col gap-3">
          {submitError && (
            <Alert variant="destructive">
              <AlertDescription>{submitError}</AlertDescription>
            </Alert>
          )}
          {fieldError && (
            <Alert variant="destructive">
              <AlertDescription>{fieldError}</AlertDescription>
            </Alert>
          )}

          <Field
            label={t("chequesFormAmount")}
            htmlFor="cheque-edit-amount"
            required
          >
            <Input
              id="cheque-edit-amount"
              dir="ltr"
              inputMode="numeric"
              value={amountToman}
              onChange={(e) => {
                setAmountToman(e.target.value);
                setFieldError(null);
              }}
            />
          </Field>

          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <Field label={t("chequesFormIssueDate")}>
              <OptionalWheelDatePicker
                value={issueDate}
                placeholder={t("chequesFormIssueDate")}
                onChange={(next) => {
                  setIssueDate(next);
                  setFieldError(null);
                }}
              />
            </Field>
            <Field label={t("chequesFormDueDate")}>
              <OptionalWheelDatePicker
                value={dueDate}
                placeholder={t("chequesFormDueDate")}
                onChange={(next) => {
                  setDueDate(next);
                  setFieldError(null);
                }}
              />
            </Field>
          </div>

          <Field label={t("chequesEditPayee")}>
            <Select
              value={payeePartyId || "__none__"}
              onValueChange={(v) => setPayeePartyId(v === "__none__" ? "" : v)}
            >
              <SelectTrigger>
                <SelectValue placeholder={t("chequesPartyNone")} />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="__none__">
                  {t("chequesPartyNone")}
                </SelectItem>
                {(parties.parties ?? []).map((p) => (
                  <SelectItem key={p.id} value={p.id}>
                    {p.displayName}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </Field>

          <Field label={t("chequesFormSayadId")} htmlFor="cheque-edit-sayad">
            <Input
              id="cheque-edit-sayad"
              dir="ltr"
              inputMode="numeric"
              maxLength={16}
              value={sayadId}
              placeholder={t("chequesSayadPlaceholder")}
              onChange={(e) => {
                setSayadId(e.target.value);
                setFieldError(null);
              }}
            />
            {sayadId && !isValidSayad16(sayadId) && (
              <FieldMessage variant="error">
                {t("chequesFormSayadInvalid")}
              </FieldMessage>
            )}
          </Field>

          <Field label={t("chequesFormBranch")} htmlFor="cheque-edit-branch">
            <Input
              id="cheque-edit-branch"
              maxLength={120}
              value={branch}
              onChange={(e) => setBranch(e.target.value)}
            />
          </Field>

          <Field label={t("chequesFieldNote")} htmlFor="cheque-edit-note">
            <Textarea
              id="cheque-edit-note"
              rows={2}
              maxLength={2000}
              value={note}
              onChange={(e) => setNote(e.target.value)}
            />
          </Field>
        </div>

        <DialogFooter>
          <Button
            type="button"
            variant="secondary"
            disabled={isPending}
            onClick={onClose}
          >
            {t("cancel")}
          </Button>
          <Button
            type="button"
            disabled={isPending}
            onClick={() => void handleSubmit()}
          >
            {t("chequesEditSave")}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
