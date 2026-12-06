"use client";

import { Input } from "@manovaspace/ui";
import type { Control } from "react-hook-form";
import { FormControlField } from "../../components/forms";
import { useI18n } from "../../lib/i18n";
import type { MoneyAccountFields } from "./model/money-account-form";
import type { MoneyAccountInput } from "./model/money-accounts";
import { maskAccountIdentifier } from "./model/money-accounts";

/** The bank detail inputs of the money account form: bank, branch code, account, card and IBAN. */
export function MoneyAccountBankFields({
  control,
  idPrefix,
  initial,
  canReadSensitive,
}: {
  control: Control<MoneyAccountFields>;
  idPrefix: string;
  initial?: Partial<MoneyAccountInput>;
  canReadSensitive: boolean;
}) {
  const { t } = useI18n();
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

      <FormControlField
        control={control}
        name="accountNumber"
        label={t("accountNumberOptional")}
        htmlFor={`${idPrefix}-account-number`}
        hint={
          !canReadSensitive && initial?.accountNumber
            ? t("accountSensitiveMaskedHint")
            : undefined
        }
      >
        {(field) => (
          <Input
            id={`${idPrefix}-account-number`}
            type="text"
            size="touch"
            dir="ltr"
            inputMode="numeric"
            placeholder={maskedPlaceholder(initial?.accountNumber)}
            value={field.value}
            onChange={field.onChange}
            onBlur={field.onBlur}
          />
        )}
      </FormControlField>

      <FormControlField
        control={control}
        name="cardNumber"
        label={t("cardNumberOptional")}
        htmlFor={`${idPrefix}-card-number`}
        hint={
          !canReadSensitive && initial?.cardNumber
            ? t("accountSensitiveMaskedHint")
            : undefined
        }
      >
        {(field) => (
          <Input
            id={`${idPrefix}-card-number`}
            type="text"
            size="touch"
            dir="ltr"
            inputMode="numeric"
            placeholder={maskedPlaceholder(initial?.cardNumber)}
            value={field.value}
            onChange={field.onChange}
            onBlur={field.onBlur}
          />
        )}
      </FormControlField>

      <FormControlField
        control={control}
        name="iban"
        label={t("ibanOptional")}
        htmlFor={`${idPrefix}-iban`}
        hint={
          !canReadSensitive && initial?.iban
            ? t("accountSensitiveMaskedHint")
            : undefined
        }
      >
        {(field) => (
          <Input
            id={`${idPrefix}-iban`}
            type="text"
            size="touch"
            dir="ltr"
            placeholder={maskedPlaceholder(initial?.iban)}
            value={field.value}
            onChange={field.onChange}
            onBlur={field.onBlur}
          />
        )}
      </FormControlField>
    </>
  );
}
