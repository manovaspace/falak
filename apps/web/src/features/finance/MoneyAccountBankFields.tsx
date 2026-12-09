"use client";

import { Input } from "@manovaspace/ui";
import type { Control } from "react-hook-form";
import { CapabilityFormField, FormControlField } from "../../components/forms";
import type { FieldMode } from "../../lib/capabilities";
import { useI18n } from "../../lib/i18n";
import type { MoneyAccountFields } from "./model/money-account-form";
import type { MoneyAccountInput } from "./model/money-accounts";
import { maskAccountIdentifier } from "./model/money-accounts";

type SensitiveBankFieldConfig = {
  name: "accountNumber" | "cardNumber" | "iban";
  labelKey: "accountNumberOptional" | "cardNumberOptional" | "ibanOptional";
  idSuffix: string;
  inputMode?: "numeric";
};

const SENSITIVE_BANK_FIELDS: readonly SensitiveBankFieldConfig[] = [
  {
    name: "accountNumber",
    labelKey: "accountNumberOptional",
    idSuffix: "account-number",
    inputMode: "numeric",
  },
  {
    name: "cardNumber",
    labelKey: "cardNumberOptional",
    idSuffix: "card-number",
    inputMode: "numeric",
  },
  {
    name: "iban",
    labelKey: "ibanOptional",
    idSuffix: "iban",
  },
];

/** The bank detail inputs of the money account form: bank, branch code, account, card and IBAN. */
export function MoneyAccountBankFields({
  control,
  idPrefix,
  initial,
  canReadSensitive,
  fieldModes,
}: {
  control: Control<MoneyAccountFields>;
  idPrefix: string;
  initial?: Partial<MoneyAccountInput>;
  canReadSensitive: boolean;
  fieldModes?: Record<string, FieldMode>;
}) {
  const { t, localizeDigits } = useI18n();
  const maskedPlaceholder = (raw?: string) =>
    !canReadSensitive ? maskAccountIdentifier(raw, false) : undefined;

  return (
    <>
      <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
        <FormControlField
          control={control}
          name="bankName"
          label={t("bankName")}
          htmlFor={`${idPrefix}-bank-name`}
        >
          {(field) => (
            <Input
              id={`${idPrefix}-bank-name`}
              type="text"
              size="touch"
              value={field.value}
              onChange={field.onChange}
              onBlur={field.onBlur}
            />
          )}
        </FormControlField>
        <FormControlField
          control={control}
          name="bankCode"
          label={t("accountBankCode")}
          htmlFor={`${idPrefix}-bank-code`}
        >
          {(field) => (
            <Input
              id={`${idPrefix}-bank-code`}
              type="text"
              size="touch"
              dir="ltr"
              value={field.value}
              onChange={field.onChange}
              onBlur={field.onBlur}
            />
          )}
        </FormControlField>
      </div>

      {SENSITIVE_BANK_FIELDS.map(({ name, labelKey, idSuffix, inputMode }) => {
        const raw = initial?.[name];
        const maskedDisplay = raw
          ? localizeDigits(maskAccountIdentifier(raw, false) ?? "")
          : undefined;
        const readonlyDisplay = raw ? localizeDigits(raw) : undefined;
        return (
          <CapabilityFormField
            key={name}
            mode={fieldModes?.[name] ?? "editable"}
            control={control}
            name={name}
            label={t(labelKey)}
            htmlFor={`${idPrefix}-${idSuffix}`}
            dir="ltr"
            maskedValue={maskedDisplay}
            readonlyValue={readonlyDisplay}
            hint={
              !canReadSensitive && raw
                ? t("accountSensitiveMaskedHint")
                : undefined
            }
          >
            {(field) => (
              <Input
                id={`${idPrefix}-${idSuffix}`}
                type="text"
                size="touch"
                dir="ltr"
                inputMode={inputMode}
                placeholder={maskedPlaceholder(raw)}
                value={field.value}
                onChange={field.onChange}
                onBlur={field.onBlur}
              />
            )}
          </CapabilityFormField>
        );
      })}
    </>
  );
}
