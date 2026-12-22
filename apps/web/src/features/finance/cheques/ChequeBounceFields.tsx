"use client";

import type { Cheque } from "@falak/core/api/generated";
import {
  AmountInput,
  Button,
  Field,
  FieldMessage,
  Input,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import { Textarea, WheelDatePicker } from "@manovaspace/ui/experimental";
import { useRef } from "react";
import { useI18n } from "../../../lib/i18n";
import { useCan } from "../../../shared/capabilities";
import { useTransactionCategories } from "../api/categories";
import { useMoneyAccounts } from "../api/money-accounts";
import { useUploadChequeAttachment } from "./api/cheques";
import { todayTehranIsoDate } from "./ChequeTransferPaymentFields";
import { normalizeDigits } from "./model/transitions";

export type BounceFormState = {
  bounceDate: string;
  certificateId: string;
  feeToman: string;
  feeCategoryId: string;
  feeAccountId: string;
  followUpNote: string;
  followUpOn: string;
};

export function createInitialBounceState(
  cheque: Cheque | null,
): BounceFormState {
  return {
    bounceDate: todayTehranIsoDate(),
    certificateId: cheque?.non_payment_certificate_attachment_id ?? "",
    feeToman: "",
    feeCategoryId: "",
    feeAccountId: "",
    followUpNote: cheque?.follow_up_note ?? "",
    followUpOn: cheque?.follow_up_on ?? "",
  };
}

export function buildBouncePayload(bounce: BounceFormState) {
  const feeNum = Number(normalizeDigits(bounce.feeToman || "0"));
  return {
    bounce_date: bounce.bounceDate || null,
    non_payment_certificate_attachment_id: bounce.certificateId || null,
    follow_up_note: bounce.followUpNote.trim() || null,
    follow_up_on: bounce.followUpOn || null,
    ...(feeNum > 0 ? { bank_fee_minor_units: Math.round(feeNum * 10) } : {}),
    ...(bounce.feeCategoryId
      ? { bank_fee_category_id: bounce.feeCategoryId }
      : {}),
    ...(bounce.feeAccountId
      ? { bank_fee_money_account_id: bounce.feeAccountId }
      : {}),
  };
}

export type ChequeBounceFieldsProps = {
  cheque: Cheque;
  state: BounceFormState;
  onChange: (patch: Partial<BounceFormState>) => void;
  /** When true, shows only follow-up note, date and certificate (for PATCH follow-up). */
  followUpOnly?: boolean;
};

/** Optional bounce and follow-up fields for `bounce`, `reverse_bounce`, and `follow_up`. */
export function ChequeBounceFields({
  cheque,
  state,
  onChange,
  followUpOnly = false,
}: ChequeBounceFieldsProps) {
  const { locale, t, localizeDigits } = useI18n();
  const can = useCan();
  const canPickAccount = can("finance.accounts.read");
  const kitLocale = locale === "fa" ? "fa-IR" : "en-US";
  const pickerLocale = locale === "fa" ? "fa" : undefined;
  const fileInputRef = useRef<HTMLInputElement | null>(null);
  const upload = useUploadChequeAttachment(cheque.id);
  const categories = useTransactionCategories();
  const accounts = useMoneyAccounts({
    enabled: canPickAccount && !followUpOnly,
  });

  const certs = (cheque.attachments ?? []).filter(
    (a) => a.kind === "non_payment_certificate",
  );

  async function handleFileSelect(file: File | undefined) {
    if (!file) return;
    const uploaded = await upload.mutateAsync({
      file,
      kind: "non_payment_certificate",
    });
    onChange({ certificateId: uploaded.id });
  }

  return (
    <div className="flex flex-col gap-3">
      {!followUpOnly && (
        <Field label={t("chequesBounceDate")}>
          <WheelDatePicker
            value={state.bounceDate}
            onValueChange={(next) => onChange({ bounceDate: next ?? "" })}
            locale={pickerLocale}
            size="touch"
            className="w-full"
          />
        </Field>
      )}

      <Field label={t("chequesBounceCert")}>
        <div className="flex flex-col gap-2">
          <div className="flex flex-wrap items-center gap-2">
            <Input
              ref={fileInputRef}
              type="file"
              accept="application/pdf,image/*"
              className="hidden"
              onChange={(e) => {
                const file = e.target.files?.[0];
                e.target.value = "";
                void handleFileSelect(file);
              }}
            />
            <Button
              type="button"
              variant="outline"
              size="touch"
              disabled={upload.isPending}
              onClick={() => fileInputRef.current?.click()}
            >
              {upload.isPending
                ? t("chequesBounceCertUploading")
                : t("chequesBounceCertUpload")}
            </Button>
          </div>
          {certs.length > 0 && (
            <Select
              value={state.certificateId || "__none__"}
              onValueChange={(v) =>
                onChange({ certificateId: v === "__none__" ? "" : v })
              }
            >
              <SelectTrigger>
                <SelectValue placeholder={t("chequesBounceCertNone")} />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="__none__">
                  {t("chequesBounceCertNone")}
                </SelectItem>
                {certs.map((c) => (
                  <SelectItem key={c.id} value={c.id}>
                    {c.original_filename || c.id}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          )}
          <FieldMessage>{t("chequesBounceCertNote")}</FieldMessage>
        </div>
      </Field>

      {!followUpOnly && (
        <>
          <Field label={t("chequesBounceFeeAmount")} htmlFor="bounce-fee">
            <AmountInput
              id="bounce-fee"
              mode="digits"
              value={state.feeToman}
              onValueChange={(next) => onChange({ feeToman: next })}
              unit={t("toman")}
              locale={kitLocale}
              words={false}
              size="touch"
              placeholder={localizeDigits("0")}
            />
          </Field>

          <Field label={t("chequesBounceFeeCategory")}>
            <Select
              value={state.feeCategoryId || "__default__"}
              onValueChange={(v) =>
                onChange({ feeCategoryId: v === "__default__" ? "" : v })
              }
            >
              <SelectTrigger>
                <SelectValue
                  placeholder={t("chequesBounceFeeCategoryDefault")}
                />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="__default__">
                  {t("chequesBounceFeeCategoryDefault")}
                </SelectItem>
                {(categories.data ?? []).map((cat) => (
                  <SelectItem key={cat.id} value={cat.id}>
                    {locale === "fa" ? cat.name_fa : cat.name_en}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </Field>

          {canPickAccount && (
            <Field label={t("chequesBounceFeeAccount")}>
              <Select
                value={state.feeAccountId || "__none__"}
                onValueChange={(v) =>
                  onChange({ feeAccountId: v === "__none__" ? "" : v })
                }
              >
                <SelectTrigger>
                  <SelectValue
                    placeholder={t("chequesDepositAccountPlaceholder")}
                  />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="__none__">—</SelectItem>
                  {(accounts.data ?? []).map((acc) => (
                    <SelectItem key={acc.id} value={acc.id}>
                      {acc.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </Field>
          )}
        </>
      )}

      <Field label={t("chequesFollowUpNoteLabel")} htmlFor="bounce-followup">
        <Textarea
          id="bounce-followup"
          rows={2}
          maxLength={1000}
          value={state.followUpNote}
          onChange={(e) => onChange({ followUpNote: e.target.value })}
        />
      </Field>

      <Field label={t("chequesFollowUpDateLabel")}>
        <WheelDatePicker
          value={state.followUpOn}
          onValueChange={(next) => onChange({ followUpOn: next ?? "" })}
          locale={pickerLocale}
          size="touch"
          className="w-full"
        />
      </Field>
    </div>
  );
}
