"use client";

import {
  Input,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import { Textarea } from "@manovaspace/ui/experimental";
import { useEffect, useMemo } from "react";
import { useWatch } from "react-hook-form";
import {
  FormCheckbox,
  FormControlField,
  FormPicker,
  FormSelect,
  useFormRootMessage,
} from "../../components/forms";
import { fieldModes, payloadWithoutUnwritable } from "../../lib/form-fields";
import { type MessageKey, useI18n } from "../../lib/i18n";
import { useCapabilities } from "../../shared/capabilities";
import { useZodForm } from "../../shared/forms";
import type { SiteOption } from "../org";
import type { PartyOption } from "./api/parties";
import { MoneyAccountBankFields } from "./MoneyAccountBankFields";
import {
  MONEY_ACCOUNT_CAPABILITY_FIELDS,
  type MoneyAccountFields,
  moneyAccountFormDefaults,
  moneyAccountFormSchema,
  toMoneyAccountInput,
} from "./model/money-account-form";
import {
  CREATABLE_MONEY_ACCOUNT_KINDS,
  type MoneyAccountInput,
  type MoneyAccountKind,
  requiresHolderBinding,
  requiresSiteBinding,
} from "./model/money-accounts";
import {
  MONEY_ACCOUNT_KIND_LABEL_KEYS,
  moneyAccountErrorKey,
} from "./money-account-helpers";

const NO_SITE_VALUE = "__whole_org__";
const NO_HOLDER_VALUE = "__no_holder__";

const BANK_DETAIL_KINDS = new Set<MoneyAccountKind>([
  "bank_account",
  "bank_card",
  "pos_terminal",
  "personal",
]);

export type MoneyAccountFormProps = {
  formId: string;
  idPrefix: string;
  initial?: Partial<MoneyAccountInput>;
  sites: readonly SiteOption[];
  parties: readonly PartyOption[];
  canReadSites: boolean;
  canReadParties: boolean;
  canReadSensitive: boolean;
  pending: boolean;
  onSubmit: (input: MoneyAccountInput) => Promise<void>;
  onCanSaveChange?: (canSave: boolean) => void;
};

/**
 * Create/edit form for a typed M1 money account. Enforces kind-specific
 * site/holder invariants and avoids overwriting masked sensitive values when
 * the caller lacks `parties.sensitive.read`.
 */
export function MoneyAccountForm({
  formId,
  idPrefix,
  initial,
  sites,
  parties,
  canReadSites,
  canReadParties,
  canReadSensitive,
  pending,
  onSubmit,
  onCanSaveChange,
}: MoneyAccountFormProps) {
  const { t, locale } = useI18n();
  const { manifest } = useCapabilities();
  const capabilityModes = fieldModes(manifest, MONEY_ACCOUNT_CAPABILITY_FIELDS);
  const { form, submit } = useZodForm(moneyAccountFormSchema, {
    defaultValues: moneyAccountFormDefaults(initial, canReadSensitive),
    reValidateMode: "onSubmit",
  });
  const values = useWatch({ control: form.control }) as MoneyAccountFields;
  const message = useFormRootMessage(form.control);
  const { kind, siteId, holderPartyId, isTipBox, isPettyCash } = values;

  const siteRequired = requiresSiteBinding(
    kind,
    kind === "cash_box" && isTipBox,
  );
  const holderRequired = requiresHolderBinding(
    kind,
    (kind === "bank_account" || kind === "cash_box") && isPettyCash,
  );
  const kindOptions = useMemo(() => {
    const base: MoneyAccountKind[] = [...CREATABLE_MONEY_ACCOUNT_KINDS];
    if (initial?.kind && !base.includes(initial.kind)) {
      base.unshift(initial.kind);
    }
    return base;
  }, [initial?.kind]);
  const showBankFields =
    BANK_DETAIL_KINDS.has(kind) ||
    Boolean(
      initial?.bankName ||
        initial?.bankCode ||
        initial?.accountNumber ||
        initial?.cardNumber ||
        initial?.iban,
    );

  const visibleSites = useMemo(() => {
    const active = sites.filter((s) => s.active);
    if (siteId && !active.some((s) => s.id === siteId)) {
      const current = sites.find((s) => s.id === siteId);
      if (current) return [current, ...active];
    }
    return active;
  }, [sites, siteId]);

  const holderOptions = useMemo(() => {
    const active = parties.filter((p) => p.isActive);
    const list =
      holderPartyId && !active.some((p) => p.id === holderPartyId)
        ? [...active, ...parties.filter((p) => p.id === holderPartyId)]
        : active;
    const mapped = list.map((p) => ({
      value: p.id,
      label: p.displayName,
    }));
    if (!holderRequired) {
      return [
        { value: NO_HOLDER_VALUE, label: t("accountNoHolder") },
        ...mapped,
      ];
    }
    return mapped;
  }, [parties, holderPartyId, holderRequired, t]);

  const canSave = moneyAccountFormSchema.safeParse(values).success;

  useEffect(() => {
    onCanSaveChange?.(canSave);
  }, [canSave, onCanSaveChange]);

  const save = submit(async (fields) => {
    try {
      const payload = payloadWithoutUnwritable(
        toMoneyAccountInput(fields),
        MONEY_ACCOUNT_CAPABILITY_FIELDS,
        manifest,
      ) as MoneyAccountInput;
      await onSubmit(payload);
    } catch (error) {
      form.setError("root", {
        type: "server",
        message: moneyAccountErrorKey(error),
      });
    }
  });

  return (
    <form
      id={formId}
      onSubmit={(event) => {
        event.preventDefault();
        if (!canSave || pending) return;
        void save(event);
      }}
      className="flex flex-col gap-3"
    >
      <FormSelect
        control={form.control}
        name="kind"
        label={t("accountKind")}
        htmlFor={`${idPrefix}-kind`}
        required
        onValueChange={(next) => {
          if (next !== "cash_box") form.setValue("isTipBox", false);
          if (next !== "bank_account" && next !== "cash_box") {
            form.setValue("isPettyCash", next === "petty_cash");
          }
        }}
      >
        <SelectTrigger id={`${idPrefix}-kind`} size="touch" className="w-full">
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          {kindOptions.map((k) => (
            <SelectItem key={k} value={k}>
              {t(MONEY_ACCOUNT_KIND_LABEL_KEYS[k])}
            </SelectItem>
          ))}
        </SelectContent>
      </FormSelect>

      <FormControlField
        control={form.control}
        name="label"
        label={t("accountLabel")}
        htmlFor={`${idPrefix}-label`}
        required
      >
        {(field) => (
          <Input
            id={`${idPrefix}-label`}
            type="text"
            size="touch"
            ref={field.ref}
            value={field.value}
            onChange={field.onChange}
            onBlur={field.onBlur}
            required
          />
        )}
      </FormControlField>

      {kind === "cash_box" && (
        <div className="flex items-start gap-3 rounded-lg border border-border p-3">
          <FormCheckbox
            control={form.control}
            name="isTipBox"
            id={`${idPrefix}-tip-box`}
          />
          <label
            htmlFor={`${idPrefix}-tip-box`}
            className="flex min-w-0 flex-1 cursor-pointer flex-col gap-0.5 text-start"
          >
            <span className="text-sm font-medium text-foreground">
              {t("accountTipBox")}
            </span>
            <span className="text-xs text-muted-foreground">
              {t("accountTipBoxHint")}
            </span>
          </label>
        </div>
      )}

      {(kind === "bank_account" || kind === "cash_box") && (
        <div className="flex items-start gap-3 rounded-lg border border-border p-3">
          <FormCheckbox
            control={form.control}
            name="isPettyCash"
            id={`${idPrefix}-petty-cash`}
          />
          <label
            htmlFor={`${idPrefix}-petty-cash`}
            className="flex min-w-0 flex-1 cursor-pointer flex-col gap-0.5 text-start"
          >
            <span className="text-sm font-medium text-foreground">
              {t("accountPettyCash")}
            </span>
            <span className="text-xs text-muted-foreground">
              {t("accountPettyCashHint")}
            </span>
          </label>
        </div>
      )}

      {(canReadSites || siteId !== "") && (
        <FormSelect
          control={form.control}
          name="siteId"
          label={t("accountSite")}
          htmlFor={`${idPrefix}-site`}
          required={siteRequired}
          displayValue={(value) => value || (siteRequired ? "" : NO_SITE_VALUE)}
          fromDisplay={(next) => (next === NO_SITE_VALUE ? "" : next)}
          disabled={!canReadSites && visibleSites.length === 0}
        >
          <SelectTrigger
            id={`${idPrefix}-site`}
            size="touch"
            className="w-full"
          >
            <SelectValue
              placeholder={
                siteRequired
                  ? t("accountSiteRequired")
                  : t("transactionSiteWholeOrg")
              }
            />
          </SelectTrigger>
          <SelectContent>
            {!siteRequired && (
              <SelectItem value={NO_SITE_VALUE}>
                {t("transactionSiteWholeOrg")}
              </SelectItem>
            )}
            {visibleSites.map((site) => (
              <SelectItem key={site.id} value={site.id}>
                {site.name}
              </SelectItem>
            ))}
          </SelectContent>
        </FormSelect>
      )}

      {(canReadParties || holderPartyId !== "") && (
        <FormPicker
          control={form.control}
          name="holderPartyId"
          label={t("accountHolderParty")}
          htmlFor={`${idPrefix}-holder`}
          required={holderRequired}
          id={`${idPrefix}-holder`}
          trigger="button"
          size="touch"
          locale={locale === "fa" ? "fa-IR" : "en-US"}
          options={holderOptions}
          displayValue={(value) =>
            value || (holderRequired ? "" : NO_HOLDER_VALUE)
          }
          fromDisplay={(next) => (next === NO_HOLDER_VALUE ? "" : next)}
          placeholder={
            holderRequired
              ? t("accountHolderPartyRequired")
              : t("accountNoHolder")
          }
          searchPlaceholder={t("searchPartiesPlaceholder")}
          emptyText={t("noPartiesFound")}
          disabled={!canReadParties && holderOptions.length === 0}
        />
      )}

      {showBankFields && (
        <MoneyAccountBankFields
          control={form.control}
          idPrefix={idPrefix}
          initial={initial}
          canReadSensitive={canReadSensitive}
          fieldModes={capabilityModes}
        />
      )}

      <FormControlField
        control={form.control}
        name="notes"
        label={t("accountNotesOptional")}
        htmlFor={`${idPrefix}-notes`}
      >
        {(field) => (
          <Textarea
            id={`${idPrefix}-notes`}
            size="touch"
            value={field.value}
            onChange={field.onChange}
            onBlur={field.onBlur}
          />
        )}
      </FormControlField>

      {message && (
        <p role="alert" className="text-xs text-destructive">
          {t(message as MessageKey)}
        </p>
      )}
    </form>
  );
}
