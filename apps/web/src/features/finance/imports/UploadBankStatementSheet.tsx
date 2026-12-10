"use client";

import type { ImportBatchResult } from "@falak/core/api/generated";
import {
  Alert,
  AlertDescription,
  Button,
  Field,
  Input,
  SegmentedControl,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import { type ChangeEvent, useState } from "react";
import { OptionalWheelDatePicker } from "../../../components/OptionalWheelDatePicker";
import ResponsiveSheet from "../../../components/Sheet";
import { useI18n } from "../../../lib/i18n";
import { apiErrorMessageKey } from "../../../shared/errors";
import { useImportBankStatement } from "../api/imports";
import type { MoneyAccount } from "../model/money-accounts";

const UPLOAD_FORM_ID = "bank-statement-upload-form";

export function UploadBankStatementSheet({
  open,
  accounts,
  onClose,
  onImported,
}: {
  open: boolean;
  accounts: readonly MoneyAccount[];
  onClose: () => void;
  onImported: (result: ImportBatchResult) => void;
}) {
  const { t } = useI18n();
  const uploadMutation = useImportBankStatement();

  const [accountId, setAccountId] = useState("");
  const [periodStart, setPeriodStart] = useState("");
  const [periodEnd, setPeriodEnd] = useState("");
  const [amountUnit, setAmountUnit] = useState<"toman" | "rial">("toman");
  const [fileName, setFileName] = useState("");
  const [content, setContent] = useState("");
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  const activeAccounts = accounts.filter((a) => a.isActive);

  function resetAndClose() {
    setErrorMsg(null);
    setFileName("");
    setContent("");
    onClose();
  }

  async function handleFileChange(event: ChangeEvent<HTMLInputElement>) {
    const file = event.target.files?.[0];
    if (!file) {
      setFileName("");
      setContent("");
      return;
    }
    setFileName(file.name);
    setContent(await file.text());
    setErrorMsg(null);
  }

  async function handleSubmit(event: React.FormEvent) {
    event.preventDefault();
    if (!accountId || !periodStart || !periodEnd || !content.trim()) {
      setErrorMsg(t("financeImportsUploadRequired"));
      return;
    }
    setErrorMsg(null);
    try {
      const result = await uploadMutation.mutateAsync({
        account_id: accountId,
        period_start: periodStart,
        period_end: periodEnd,
        amount_unit: amountUnit,
        content,
      });
      setFileName("");
      setContent("");
      onImported(result);
    } catch (error) {
      setErrorMsg(t(apiErrorMessageKey(error)));
    }
  }

  return (
    <ResponsiveSheet
      variant="full"
      open={open}
      onClose={resetAndClose}
      title={t("financeImportsUploadTitle")}
      footer={
        <>
          <Button
            type="button"
            variant="outline"
            size="touch"
            onClick={resetAndClose}
            disabled={uploadMutation.isPending}
          >
            {t("cancel")}
          </Button>
          <Button
            type="submit"
            form={UPLOAD_FORM_ID}
            size="touch"
            disabled={uploadMutation.isPending}
          >
            {t("financeImportsSubmitAction")}
          </Button>
        </>
      }
    >
      <form
        id={UPLOAD_FORM_ID}
        onSubmit={handleSubmit}
        className="space-y-4"
        noValidate
      >
        {errorMsg ? (
          <Alert variant="destructive">
            <AlertDescription>{errorMsg}</AlertDescription>
          </Alert>
        ) : null}

        <Field
          label={t("financeImportsAccountLabel")}
          htmlFor="import-account-select"
          required
        >
          <Select value={accountId} onValueChange={setAccountId}>
            <SelectTrigger id="import-account-select" className="w-full">
              <SelectValue
                placeholder={t("financeImportsAccountPlaceholder")}
              />
            </SelectTrigger>
            <SelectContent>
              {activeAccounts.map((account) => (
                <SelectItem key={account.id} value={account.id}>
                  {account.label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </Field>

        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <Field
            label={t("financeImportsPeriodStartLabel")}
            htmlFor="import-period-start"
            required
          >
            <OptionalWheelDatePicker
              id="import-period-start"
              value={periodStart}
              onChange={setPeriodStart}
              placeholder={t("financeImportsPeriodPlaceholder")}
            />
          </Field>

          <Field
            label={t("financeImportsPeriodEndLabel")}
            htmlFor="import-period-end"
            required
          >
            <OptionalWheelDatePicker
              id="import-period-end"
              value={periodEnd}
              onChange={setPeriodEnd}
              placeholder={t("financeImportsPeriodPlaceholder")}
            />
          </Field>
        </div>

        <Field label={t("financeImportsAmountUnitLabel")}>
          <SegmentedControl
            size="lg"
            aria-label={t("financeImportsAmountUnitLabel")}
            value={amountUnit}
            onChange={(val) => setAmountUnit(val === "rial" ? "rial" : "toman")}
            options={[
              { value: "toman", label: t("financeImportsUnitToman") },
              { value: "rial", label: t("financeImportsUnitRial") },
            ]}
          />
        </Field>

        <Field
          label={t("financeImportsFileLabel")}
          htmlFor="import-statement-file"
          hint={t("financeImportsFileHint")}
          required
        >
          <Input
            id="import-statement-file"
            type="file"
            accept=".csv,.tsv,text/csv,text/tab-separated-values"
            onChange={handleFileChange}
          />
          {fileName ? (
            <p className="mt-1 text-xs text-muted-foreground">
              {t("financeImportsFileSelected").replace("{name}", fileName)}
            </p>
          ) : null}
        </Field>
      </form>
    </ResponsiveSheet>
  );
}
