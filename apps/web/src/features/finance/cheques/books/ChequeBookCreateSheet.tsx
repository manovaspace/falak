"use client";

import {
  Alert,
  AlertDescription,
  Button,
  Card,
  CardContent,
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
import { useMemo, useState } from "react";
import { OptionalWheelDatePicker } from "../../../../components/OptionalWheelDatePicker";
import ResponsiveSheet from "../../../../components/Sheet";
import { useI18n } from "../../../../lib/i18n";
import { apiErrorCode } from "../../../../shared/errors";
import { useMoneyAccounts } from "../../api/money-accounts";
import type { MoneyAccount } from "../../model/money-accounts";
import { useCreateChequeBook } from "../api/books";
import { computeLastSerial } from "./model/book-helpers";

export function ChequeBookCreateSheet({
  open,
  onCreated,
  onClose,
}: {
  open: boolean;
  onCreated: (bookId: string) => void;
  onClose: () => void;
}) {
  const { t, localizeDigits } = useI18n();
  const accountsQuery = useMoneyAccounts({ enabled: open });
  const createBook = useCreateChequeBook();

  const activeAccounts = useMemo(
    () => (accountsQuery.data ?? []).filter((a: MoneyAccount) => a.isActive),
    [accountsQuery.data],
  );

  const [accountId, setAccountId] = useState("");
  const [bankCode, setBankCode] = useState("");
  const [series, setSeries] = useState("");
  const [firstSerial, setFirstSerial] = useState("");
  const [leafCount, setLeafCount] = useState("50");
  const [receivedOn, setReceivedOn] = useState("");
  const [branch, setBranch] = useState("");
  const [note, setNote] = useState("");
  const [serialError, setSerialError] = useState<string | null>(null);
  const [submitError, setSubmitError] = useState<string | null>(null);

  if (!open) return null;

  const lastSerial = computeLastSerial(firstSerial, leafCount);

  function handleAccountChange(nextId: string) {
    setAccountId(nextId);
    const acc = activeAccounts.find((a) => a.id === nextId);
    if (acc?.bankName && !bankCode.trim()) {
      setBankCode(acc.bankName);
    }
  }

  async function handleSubmit() {
    setSerialError(null);
    setSubmitError(null);
    const first = Number.parseInt(firstSerial, 10);
    const count = Number.parseInt(leafCount, 10);
    if (!accountId || !series.trim()) {
      setSubmitError(t("listLoadFailed"));
      return;
    }
    if (!Number.isFinite(first) || first < 1) {
      setSerialError(t("chequeBooksFirstSerialMin"));
      return;
    }
    if (!Number.isFinite(count) || count < 1 || count > 1000) {
      setSerialError(t("chequeBooksLeafCountRange"));
      return;
    }

    try {
      const created = await createBook.mutateAsync({
        money_account_id: accountId,
        bank_code: bankCode.trim() || undefined,
        series: series.trim(),
        first_serial: first,
        leaf_count: count,
        received_on: receivedOn || undefined,
        branch: branch.trim() || undefined,
        note: note.trim() || undefined,
      });
      onCreated(created.id);
    } catch (err) {
      const code = apiErrorCode(err);
      if (code === "cheque_book_serial_overlap") {
        setSerialError(t("chequeBooksSerialOverlap"));
      } else if (code === "cheque_book_bank_code_required") {
        setSubmitError(t("chequeBooksBankCodeRequired"));
      } else {
        setSubmitError(t("listLoadFailed"));
      }
    }
  }

  return (
    <ResponsiveSheet
      variant="full"
      title={t("chequeBooksNew")}
      onClose={onClose}
      footer={
        <div className="flex w-full items-center justify-between gap-2">
          <Button
            type="button"
            variant="outline"
            size="touch"
            onClick={onClose}
          >
            {t("cancel")}
          </Button>
          <Button
            type="button"
            size="touch"
            disabled={createBook.isPending || !accountId || !series.trim()}
            onClick={() => void handleSubmit()}
          >
            {t("save")}
          </Button>
        </div>
      }
    >
      <div className="space-y-4">
        {submitError && (
          <Alert variant="destructive">
            <AlertDescription>{submitError}</AlertDescription>
          </Alert>
        )}

        <Card>
          <CardContent>
            <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
              <Field label={t("chequeBooksAccount")}>
                <Select value={accountId} onValueChange={handleAccountChange}>
                  <SelectTrigger aria-label={t("chequeBooksAccount")}>
                    <SelectValue placeholder={t("chequeBooksAccount")} />
                  </SelectTrigger>
                  <SelectContent>
                    {activeAccounts.map((acc) => (
                      <SelectItem key={acc.id} value={acc.id}>
                        {acc.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </Field>

              <Field label={t("chequeBooksBankCode")}>
                <Input
                  value={bankCode}
                  onChange={(e) => setBankCode(e.target.value)}
                  maxLength={32}
                />
              </Field>

              <Field label={t("chequeBooksSeries")}>
                <Input
                  value={series}
                  onChange={(e) => setSeries(e.target.value)}
                  maxLength={64}
                  dir="ltr"
                />
              </Field>

              <Field label={t("chequeBooksReceivedOn")}>
                <OptionalWheelDatePicker
                  value={receivedOn}
                  onChange={setReceivedOn}
                  placeholder={t("chequeBooksReceivedOn")}
                />
              </Field>

              <Field label={t("chequeBooksFirstSerial")}>
                <Input
                  type="number"
                  min={1}
                  value={firstSerial}
                  onChange={(e) => setFirstSerial(e.target.value)}
                  dir="ltr"
                />
              </Field>

              <Field label={t("chequeBooksLeafCount")}>
                <Input
                  type="number"
                  min={1}
                  max={1000}
                  value={leafCount}
                  onChange={(e) => setLeafCount(e.target.value)}
                  dir="ltr"
                />
                {lastSerial !== null && (
                  <FieldMessage>
                    {t("chequeBooksLastSerialPreview").replace(
                      "{serial}",
                      localizeDigits(String(lastSerial)),
                    )}
                  </FieldMessage>
                )}
              </Field>
            </div>

            {serialError && (
              <Alert variant="destructive" className="mt-3">
                <AlertDescription>{serialError}</AlertDescription>
              </Alert>
            )}

            <div className="mt-4 grid grid-cols-1 gap-4">
              <Field label={t("chequeBooksBranch")}>
                <Input
                  value={branch}
                  onChange={(e) => setBranch(e.target.value)}
                  maxLength={120}
                />
              </Field>
              <Field label={t("chequeBooksNote")}>
                <Textarea
                  value={note}
                  onChange={(e) => setNote(e.target.value)}
                  maxLength={2000}
                  rows={3}
                />
              </Field>
            </div>
          </CardContent>
        </Card>
      </div>
    </ResponsiveSheet>
  );
}
