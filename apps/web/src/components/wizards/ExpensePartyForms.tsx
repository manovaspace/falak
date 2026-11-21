"use client";

import { Button } from "@manovaspace/ui";
import { type FormEvent, useState } from "react";
import {
  type FinanceAccount,
  useCreateFinanceAccount,
} from "../../lib/data/finance-accounts";
import { type Provider, useCreateProvider } from "../../lib/data/providers";
import { useI18n } from "../../lib/i18n";

const INPUT_CLASS =
  "w-full min-h-11 px-3 text-xs sm:text-sm rounded-lg border border-border bg-card text-foreground placeholder:text-muted-foreground focus:outline-none focus:border-primary transition-all";

function PartyTextField({
  id,
  label,
  value,
  onChange,
  required,
  ltr,
  inputMode,
}: {
  id: string;
  label: string;
  value: string;
  onChange: (value: string) => void;
  required?: boolean;
  autoFocus?: boolean;
  ltr?: boolean;
  inputMode?: "text" | "numeric" | "tel";
}) {
  return (
    <div className="flex flex-col gap-1.5">
      <label htmlFor={id} className="text-xs font-semibold text-foreground">
        <span>{label}</span>
        {required && <span className="text-destructive ms-1">*</span>}
      </label>
      <input
        id={id}
        type="text"
        value={value}
        onChange={(event) => onChange(event.target.value)}
        required={required}
        dir={ltr ? "ltr" : undefined}
        inputMode={inputMode}
        className={INPUT_CLASS}
      />
    </div>
  );
}

function FormActions({
  canSave,
  pending,
  onCancel,
}: {
  canSave: boolean;
  pending: boolean;
  onCancel: () => void;
}) {
  const { t } = useI18n();
  return (
    <div className="flex items-center gap-2">
      <Button
        type="button"
        variant="outline"
        onClick={onCancel}
        className="min-h-11 flex-1"
      >
        {t("cancel")}
      </Button>
      <Button
        type="submit"
        disabled={!canSave || pending}
        className="min-h-11 flex-1"
      >
        {t("save")}
      </Button>
    </div>
  );
}

/** Inline form that adds a finance account and hands it back selected. */
export function FinanceAccountCreateForm({
  onCancel,
  onCreated,
}: {
  onCancel: () => void;
  onCreated: (account: FinanceAccount) => void;
}) {
  const { t } = useI18n();
  const create = useCreateFinanceAccount();
  const [holderName, setHolderName] = useState("");
  const [bankName, setBankName] = useState("");
  const [accountRef, setAccountRef] = useState("");
  const canSave = Boolean(holderName.trim() && bankName.trim());

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (!canSave || create.isPending) return;
    const created = await create
      .mutateAsync({ holderName, bankName, accountRef })
      .catch(() => null);
    if (created) onCreated(created);
  };

  return (
    <form onSubmit={submit} className="flex flex-col gap-3">
      <PartyTextField
        id="wizard-account-holder"
        label={t("holderName")}
        value={holderName}
        onChange={setHolderName}
        required
      />
      <PartyTextField
        id="wizard-account-name"
        label={t("bankName")}
        value={bankName}
        onChange={setBankName}
        required
      />
      <PartyTextField
        id="wizard-account-ref"
        label={t("accountRefOptional")}
        value={accountRef}
        onChange={setAccountRef}
        ltr
        inputMode="numeric"
      />
      {create.isError && (
        <p role="alert" className="text-xs text-destructive">
          {t("partySaveFailed")}
        </p>
      )}
      <FormActions
        canSave={canSave}
        pending={create.isPending}
        onCancel={onCancel}
      />
    </form>
  );
}

/** Inline form that adds a provider and hands it back selected. */
export function ProviderCreateForm({
  onCancel,
  onCreated,
}: {
  onCancel: () => void;
  onCreated: (provider: Provider) => void;
}) {
  const { t } = useI18n();
  const create = useCreateProvider();
  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [phone, setPhone] = useState("");
  const canSave = Boolean(name.trim());

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (!canSave || create.isPending) return;
    const created = await create
      .mutateAsync({ name, description, phone })
      .catch(() => null);
    if (created) onCreated(created);
  };

  return (
    <form onSubmit={submit} className="flex flex-col gap-3">
      <PartyTextField
        id="wizard-provider-name"
        label={t("providerName")}
        value={name}
        onChange={setName}
        required
      />
      <PartyTextField
        id="wizard-provider-description"
        label={t("providerDescription")}
        value={description}
        onChange={setDescription}
      />
      <PartyTextField
        id="wizard-provider-phone"
        label={t("providerPhone")}
        value={phone}
        onChange={setPhone}
        ltr
        inputMode="tel"
      />
      {create.isError && (
        <p role="alert" className="text-xs text-destructive">
          {t("partySaveFailed")}
        </p>
      )}
      <FormActions
        canSave={canSave}
        pending={create.isPending}
        onCancel={onCancel}
      />
    </form>
  );
}
