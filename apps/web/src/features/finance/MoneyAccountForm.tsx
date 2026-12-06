"use client";

import {
  Checkbox,
  Combobox,
  Field,
  Input,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import { Textarea } from "@manovaspace/ui/experimental";
import { type FormEvent, useEffect, useMemo, useState } from "react";
import type { SiteOption } from "../../lib/data/iam";
import {
  canSaveMoneyAccount,
  MONEY_ACCOUNT_KINDS,
  type MoneyAccountInput,
  type MoneyAccountKind,
  maskAccountIdentifier,
  requiresHolderBinding,
  requiresSiteBinding,
} from "../../lib/data/money-accounts";
import type { PartyOption } from "../../lib/data/parties";
import { type MessageKey, useI18n } from "../../lib/i18n";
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
  const [kind, setKind] = useState<MoneyAccountKind>(
    initial?.kind ?? "bank_account",
  );
  const [label, setLabel] = useState(initial?.label ?? "");
  const [notes, setNotes] = useState(initial?.notes ?? "");
  const [siteId, setSiteId] = useState(initial?.siteId ?? "");
  const [holderPartyId, setHolderPartyId] = useState(
    initial?.holderPartyId ?? "",
  );
  const [isTipBox, setIsTipBox] = useState(Boolean(initial?.isTipBox));
  const [bankName, setBankName] = useState(initial?.bankName ?? "");
  const [bankCode, setBankCode] = useState(initial?.bankCode ?? "");
  const [accountNumber, setAccountNumber] = useState(
    canReadSensitive ? (initial?.accountNumber ?? "") : "",
  );
  const [cardNumber, setCardNumber] = useState(
    canReadSensitive ? (initial?.cardNumber ?? "") : "",
  );
  const [iban, setIban] = useState(
    canReadSensitive ? (initial?.iban ?? "") : "",
  );
  const [errorKey, setErrorKey] = useState<MessageKey | null>(null);

  const siteRequired = requiresSiteBinding(
    kind,
    kind === "cash_box" && isTipBox,
  );
  const holderRequired = requiresHolderBinding(kind);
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

  const canSave = canSaveMoneyAccount({
    kind,
    label,
    siteId,
    holderPartyId,
    isTipBox,
  });

  useEffect(() => {
    onCanSaveChange?.(canSave);
  }, [canSave, onCanSaveChange]);

  const handleKindChange = (next: MoneyAccountKind) => {
    setKind(next);
    if (next !== "cash_box") {
      setIsTipBox(false);
    }
  };

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (!canSave || pending) return;
    setErrorKey(null);
    try {
      await onSubmit({
        kind,
        label,
        notes,
        siteId,
        holderPartyId,
        bankName,
        bankCode,
        accountNumber,
        cardNumber,
        iban,
        isTipBox: kind === "cash_box" ? isTipBox : false,
      });
    } catch (error) {
      setErrorKey(moneyAccountErrorKey(error));
    }
  };

  const maskedPlaceholder = (raw?: string) =>
    !canReadSensitive ? maskAccountIdentifier(raw, false) : undefined;

  return (
    <form id={formId} onSubmit={submit} className="flex flex-col gap-3">
      <Field label={t("accountKind")} htmlFor={`${idPrefix}-kind`} required>
        <Select
          value={kind}
          onValueChange={(value) => handleKindChange(value as MoneyAccountKind)}
        >
          <SelectTrigger
            id={`${idPrefix}-kind`}
            size="touch"
            className="w-full"
          >
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {MONEY_ACCOUNT_KINDS.map((k) => (
              <SelectItem key={k} value={k}>
                {t(MONEY_ACCOUNT_KIND_LABEL_KEYS[k])}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </Field>

      <Field label={t("accountLabel")} htmlFor={`${idPrefix}-label`} required>
        <Input
          id={`${idPrefix}-label`}
          type="text"
          size="touch"
          value={label}
          onChange={(event) => setLabel(event.target.value)}
          required
        />
      </Field>

      {kind === "cash_box" && (
        <div className="flex items-start gap-3 rounded-lg border border-border p-3">
          <Checkbox
            id={`${idPrefix}-tip-box`}
            checked={isTipBox}
            onCheckedChange={(checked) => setIsTipBox(checked === true)}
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

      {(canReadSites || siteId !== "") && (
        <Field
          label={t("accountSite")}
          htmlFor={`${idPrefix}-site`}
          required={siteRequired}
        >
          <Select
            value={siteId || (siteRequired ? "" : NO_SITE_VALUE)}
            onValueChange={(next) =>
              setSiteId(next === NO_SITE_VALUE ? "" : next)
            }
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
                    : t("expenseSiteWholeOrg")
                }
              />
            </SelectTrigger>
            <SelectContent>
              {!siteRequired && (
                <SelectItem value={NO_SITE_VALUE}>
                  {t("expenseSiteWholeOrg")}
                </SelectItem>
              )}
              {visibleSites.map((site) => (
                <SelectItem key={site.id} value={site.id}>
                  {site.name}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </Field>
      )}

      {(canReadParties || holderPartyId !== "") && (
        <Field
          label={t("accountHolderParty")}
          htmlFor={`${idPrefix}-holder`}
          required={holderRequired}
        >
          <Combobox
            id={`${idPrefix}-holder`}
            trigger="button"
            size="touch"
            locale={locale === "fa" ? "fa-IR" : "en-US"}
            options={holderOptions}
            value={holderPartyId || (holderRequired ? "" : NO_HOLDER_VALUE)}
            onChange={(next) =>
              setHolderPartyId(next === NO_HOLDER_VALUE ? "" : next)
            }
            placeholder={
              holderRequired
                ? t("accountHolderPartyRequired")
                : t("accountNoHolder")
            }
            searchPlaceholder={t("searchPartiesPlaceholder")}
            emptyText={t("noPartiesFound")}
            disabled={!canReadParties && holderOptions.length === 0}
          />
        </Field>
      )}

      {showBankFields && (
        <>
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <Field label={t("bankName")} htmlFor={`${idPrefix}-bank-name`}>
              <Input
                id={`${idPrefix}-bank-name`}
                type="text"
                size="touch"
                value={bankName}
                onChange={(event) => setBankName(event.target.value)}
              />
            </Field>
            <Field
              label={t("accountBankCode")}
              htmlFor={`${idPrefix}-bank-code`}
            >
              <Input
                id={`${idPrefix}-bank-code`}
                type="text"
                size="touch"
                dir="ltr"
                value={bankCode}
                onChange={(event) => setBankCode(event.target.value)}
              />
            </Field>
          </div>

          <Field
            label={t("accountNumberOptional")}
            htmlFor={`${idPrefix}-account-number`}
            hint={
              !canReadSensitive && initial?.accountNumber
                ? t("accountSensitiveMaskedHint")
                : undefined
            }
          >
            <Input
              id={`${idPrefix}-account-number`}
              type="text"
              size="touch"
              dir="ltr"
              inputMode="numeric"
              placeholder={maskedPlaceholder(initial?.accountNumber)}
              value={accountNumber}
              onChange={(event) => setAccountNumber(event.target.value)}
            />
          </Field>

          <Field
            label={t("cardNumberOptional")}
            htmlFor={`${idPrefix}-card-number`}
            hint={
              !canReadSensitive && initial?.cardNumber
                ? t("accountSensitiveMaskedHint")
                : undefined
            }
          >
            <Input
              id={`${idPrefix}-card-number`}
              type="text"
              size="touch"
              dir="ltr"
              inputMode="numeric"
              placeholder={maskedPlaceholder(initial?.cardNumber)}
              value={cardNumber}
              onChange={(event) => setCardNumber(event.target.value)}
            />
          </Field>

          <Field
            label={t("ibanOptional")}
            htmlFor={`${idPrefix}-iban`}
            hint={
              !canReadSensitive && initial?.iban
                ? t("accountSensitiveMaskedHint")
                : undefined
            }
          >
            <Input
              id={`${idPrefix}-iban`}
              type="text"
              size="touch"
              dir="ltr"
              placeholder={maskedPlaceholder(initial?.iban)}
              value={iban}
              onChange={(event) => setIban(event.target.value)}
            />
          </Field>
        </>
      )}

      <Field label={t("accountNotesOptional")} htmlFor={`${idPrefix}-notes`}>
        <Textarea
          id={`${idPrefix}-notes`}
          size="touch"
          value={notes}
          onChange={(event) => setNotes(event.target.value)}
        />
      </Field>

      {errorKey && (
        <p role="alert" className="text-xs text-destructive">
          {t(errorKey)}
        </p>
      )}
    </form>
  );
}
