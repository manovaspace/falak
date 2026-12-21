"use client";

import type {
  Cheque,
  ChequeTransferSupplierPaymentInput,
} from "@falak/core/api/generated";
import { Checkbox, Field, FieldMessage, Input } from "@manovaspace/ui";
import { Textarea, WheelDatePicker } from "@manovaspace/ui/experimental";
import { useI18n } from "../../../lib/i18n";

export type TransferPaymentFormState = {
  enabled: boolean;
  paidAtDate: string;
  reference: string;
  note: string;
  idempotencyKey: string;
};

export function todayTehranIsoDate(): string {
  return new Date().toLocaleDateString("en-CA", { timeZone: "Asia/Tehran" });
}

export function createInitialTransferPaymentState(): TransferPaymentFormState {
  return {
    enabled: false,
    paidAtDate: todayTehranIsoDate(),
    reference: "",
    note: "",
    idempotencyKey: crypto.randomUUID(),
  };
}

function minorUnitsToExactToman(minor: number): string {
  const whole = Math.trunc(minor / 10);
  const rem = Math.abs(minor % 10);
  return rem === 0 ? `${whole}` : `${whole}.${rem}`;
}

export function buildTransferSupplierPayment(
  cheque: Cheque,
  state: TransferPaymentFormState,
  transferPartyId: string,
): ChequeTransferSupplierPaymentInput | undefined {
  if (!state.enabled) return undefined;
  const reference = state.reference.trim();
  const note = state.note.trim();
  return {
    amount: minorUnitsToExactToman(cheque.amount_minor_units),
    idempotency_key: state.idempotencyKey,
    ...(transferPartyId ? { counterparty_party_id: transferPartyId } : {}),
    ...(state.paidAtDate
      ? { paid_at: `${state.paidAtDate}T12:00:00+03:30` }
      : {}),
    ...(reference ? { reference } : {}),
    ...(note ? { note } : {}),
  };
}

export type ChequeTransferPaymentFieldsProps = {
  state: TransferPaymentFormState;
  onChange: (patch: Partial<TransferPaymentFormState>) => void;
};

/** Optional atomic outgoing supplier payment fields when endorsing a received cheque. */
export function ChequeTransferPaymentFields({
  state,
  onChange,
}: ChequeTransferPaymentFieldsProps) {
  const { locale, t } = useI18n();
  const pickerLocale = locale === "fa" ? "fa" : undefined;

  return (
    <div className="flex flex-col gap-3 rounded-lg border border-border p-3">
      <div className="flex flex-col gap-1">
        <label
          htmlFor="transfer-record-payment"
          className="flex cursor-pointer items-center gap-2 text-sm font-medium"
        >
          <Checkbox
            id="transfer-record-payment"
            checked={state.enabled}
            onCheckedChange={(checked) =>
              onChange({ enabled: checked === true })
            }
          />
          <span>{t("chequesTransferRecordPayment")}</span>
        </label>
        <FieldMessage>{t("chequesTransferPaymentHint")}</FieldMessage>
      </div>

      {state.enabled && (
        <div className="flex flex-col gap-3">
          <Field label={t("chequesTransferPaymentDate")}>
            <WheelDatePicker
              value={state.paidAtDate}
              onValueChange={(next) => onChange({ paidAtDate: next ?? "" })}
              locale={pickerLocale}
              size="touch"
              className="w-full"
            />
          </Field>

          <Field
            label={t("chequesTransferPaymentReference")}
            htmlFor="transfer-payment-reference"
          >
            <Input
              id="transfer-payment-reference"
              maxLength={120}
              value={state.reference}
              placeholder={t("chequesTransferPaymentReferencePlaceholder")}
              onChange={(e) => onChange({ reference: e.target.value })}
            />
          </Field>

          <Field
            label={t("chequesTransferPaymentNote")}
            htmlFor="transfer-payment-note"
          >
            <Textarea
              id="transfer-payment-note"
              rows={2}
              maxLength={1000}
              value={state.note}
              placeholder={t("chequesTransferPaymentNotePlaceholder")}
              onChange={(e) => onChange({ note: e.target.value })}
            />
          </Field>
        </div>
      )}
    </div>
  );
}
