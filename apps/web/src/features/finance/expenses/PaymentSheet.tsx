"use client";

import { apiErrorCode } from "@falak/core";
import type { Cheque, ClosedPaymentMethod } from "@falak/core/api/generated";
import { Alert, AlertDescription, Button, Field } from "@manovaspace/ui";
import {
  PickerTrigger,
  WheelDateTimePicker,
} from "@manovaspace/ui/experimental";
import {
  useCallback,
  useEffect,
  useMemo,
  useReducer,
  useRef,
  useState,
} from "react";
import Icon from "../../../components/Icon";
import { LoadingSpinner } from "../../../components/loading/LoadingSpinner";
import { PriceValue } from "../../../components/PriceValue";
import ResponsiveSheet from "../../../components/Sheet";
import { useI18n } from "../../../lib/i18n";
import type { Expense } from "../../../lib/store";
import {
  canClose,
  canSubmit as canSubmitPhase,
  reduceSubmit,
  type SubmitEvent,
  type SubmitPhase,
} from "../../../lib/submit-phase";
import { apiErrorKind } from "../../../shared/errors";
import { useMoneyAccounts } from "../api/money-accounts";
import { uploadPendingPaymentAttachments } from "../api/payment-attachments";
import type { PaymentInput } from "../model/entry-input";
import {
  buildPaymentInput,
  defaultPaymentMethodForAccount,
  paymentSubmitErrorKey,
  pickInitialPaymentAccount,
  readRecentPaymentAccountIds,
  recordRecentPaymentAccountId,
} from "../model/payment-account-defaults";
import { PaymentPendingAttachmentsPicker } from "../payments/PaymentPendingAttachmentsPicker";
import { PaymentAccountPickerSheet } from "./PaymentAccountPickerSheet";
import { PaymentAmountField } from "./PaymentAmountField";
import { PaymentChequePicker } from "./PaymentChequePicker";
import { PaymentMethodFields } from "./PaymentMethodFields";

const IDLE_PHASE: SubmitPhase = { kind: "idle" };

export type PaymentSheetProps = {
  expense: Expense;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  /** Records the payment; a rejected promise keeps the sheet open with its message.
   * When it returns `{ id }`, any queued receipt files are uploaded right after. */
  onSubmit: (
    input: PaymentInput,
  ) => Promise<{ id?: string } | undefined> | Promise<void>;
};

/** Bottom sheet that records one payment against an expense. */
export function PaymentSheet({
  expense,
  open,
  onOpenChange,
  onSubmit,
}: PaymentSheetProps) {
  const { locale, t } = useI18n();
  const moneyAccountsQuery = useMoneyAccounts({
    includeInactive: false,
    enabled: open,
  });
  const activeAccounts = useMemo(
    () => moneyAccountsQuery.data ?? [],
    [moneyAccountsQuery.data],
  );
  const [amount, setAmount] = useState("");
  const [paidAt, setPaidAt] = useState(() => new Date().toISOString());
  const [moneyAccountId, setMoneyAccountId] = useState("");
  const [accountPickerOpen, setAccountPickerOpen] = useState(false);
  const [accountQuery, setAccountQuery] = useState("");
  const [method, setMethod] = useState<ClosedPaymentMethod>("cash");
  const [recentAccountIds, setRecentAccountIds] = useState<string[]>([]);
  const methodTouched = useRef(false);
  const [selectedCheque, setSelectedCheque] = useState<Cheque | null>(null);
  const [reference, setReference] = useState("");
  const [note, setNote] = useState("");
  const [pendingFiles, setPendingFiles] = useState<File[]>([]);
  const [savedPaymentId, setSavedPaymentId] = useState<string | null>(null);
  const [touched, setTouched] = useState(false);
  const [phase, dispatch] = useReducer(reduceSubmit, IDLE_PHASE);
  const phaseRef = useRef<SubmitPhase>(IDLE_PHASE);
  const idempotencyKey = useRef("");
  const wasOpen = useRef(false);

  const send = useCallback((event: SubmitEvent) => {
    phaseRef.current = reduceSubmit(phaseRef.current, event);
    dispatch(event);
  }, []);

  useEffect(() => {
    if (!open) {
      wasOpen.current = false;
      return;
    }
    if (wasOpen.current) return;
    wasOpen.current = true;
    send({ type: "reset" });
    // A reset is ignored while a request is in flight: keep the fields, the
    // phase and the key so the in-flight payment cannot be sent again.
    if (phaseRef.current.kind === "submitting") return;
    setAmount(
      expense.remaining > 0 ? String(Math.round(expense.remaining)) : "",
    );
    setPaidAt(new Date().toISOString());
    setMoneyAccountId(expense.accountId ?? "");
    setMethod("cash");
    methodTouched.current = false;
    setRecentAccountIds(readRecentPaymentAccountIds());
    setSelectedCheque(null);
    setReference("");
    setNote("");
    setPendingFiles([]);
    setSavedPaymentId(null);
    setTouched(false);
    idempotencyKey.current = crypto.randomUUID();
  }, [open, expense.remaining, expense.accountId, send]);

  useEffect(() => {
    if (!open || activeAccounts.length === 0) return;
    if (moneyAccountId && activeAccounts.some((a) => a.id === moneyAccountId)) {
      return;
    }
    const picked = pickInitialPaymentAccount(activeAccounts, expense.accountId);
    setMoneyAccountId(picked?.id ?? "");
    if (picked && !methodTouched.current) {
      setMethod(defaultPaymentMethodForAccount(picked.kind));
    }
  }, [open, activeAccounts, moneyAccountId, expense.accountId]);

  const error = phase.kind === "failed" ? phase.error : null;
  const value = Number(amount || "0");
  const exceeds = value > expense.remaining;
  const empty = value <= 0;
  const requiresMoneyAccount = activeAccounts.length > 0;
  const chequeLocked = method === "cheque" && Boolean(selectedCheque);
  const canSubmit =
    canSubmitPhase(phase) &&
    (savedPaymentId !== null
      ? pendingFiles.length > 0
      : !empty &&
        !exceeds &&
        Boolean(paidAt) &&
        (!requiresMoneyAccount || Boolean(moneyAccountId)) &&
        (method !== "cheque" || Boolean(selectedCheque)) &&
        expense.remaining > 0);

  function applyAmount(next: number) {
    const bounded = Math.min(expense.remaining, Math.max(0, Math.round(next)));
    setAmount(bounded > 0 ? String(bounded) : "");
    setTouched(true);
    send({ type: "edited" });
  }

  // Closing is refused while a request is in flight, so its outcome always
  // lands on a sheet the operator can still see.
  function requestClose() {
    if (canClose(phaseRef.current)) onOpenChange(false);
  }

  async function uploadQueuedFiles(paymentId: string) {
    const failed = await uploadPendingPaymentAttachments(
      paymentId,
      pendingFiles,
    );
    if (failed.length > 0) {
      setPendingFiles(failed);
      send({ type: "failed", error: t("paymentSavedAttachFailed") });
      return;
    }
    setPendingFiles([]);
    send({ type: "succeeded" });
    onOpenChange(false);
  }

  async function handleSubmit() {
    if (!canSubmit || !canSubmitPhase(phaseRef.current)) return;
    send({ type: "submit" });
    if (savedPaymentId) {
      await uploadQueuedFiles(savedPaymentId);
      return;
    }
    try {
      const created = await onSubmit(
        buildPaymentInput({
          amount: value,
          paidAt,
          method,
          chequeId: selectedCheque?.id,
          moneyAccountId,
          counterpartyPartyId: expense.providerId,
          reference,
          note,
          idempotencyKey: idempotencyKey.current,
        }),
      );
      if (moneyAccountId) {
        recordRecentPaymentAccountId(moneyAccountId);
      }
      if (created?.id && pendingFiles.length > 0) {
        setSavedPaymentId(created.id);
        await uploadQueuedFiles(created.id);
        return;
      }
      send({ type: "succeeded" });
      onOpenChange(false);
    } catch (failure) {
      // A 409 keeps the sheet open so the operator can lower the amount or pick another cheque.
      const code = apiErrorCode(failure);
      if (code === "payment_idempotency_key_conflict") {
        idempotencyKey.current = crypto.randomUUID();
      }
      send({
        type: "failed",
        error: t(paymentSubmitErrorKey(code, apiErrorKind(failure))),
      });
    }
  }

  return (
    <ResponsiveSheet
      variant="full"
      title={t("paymentSheetTitle")}
      subtitle={t("paymentSheetSubtitle")}
      open={open}
      onClose={requestClose}
      footer={
        <>
          <Button
            type="button"
            variant="secondary"
            disabled={!canClose(phase)}
            onClick={requestClose}
          >
            {t("cancel")}
          </Button>
          <Button
            type="button"
            disabled={!canSubmit}
            aria-busy={phase.kind === "submitting" || undefined}
            onClick={handleSubmit}
          >
            {phase.kind === "submitting" && (
              <LoadingSpinner size="sm" tone="inverse" />
            )}
            <span>
              {savedPaymentId ? (
                t("paymentAttachRetry")
              ) : value > 0 ? (
                <>
                  {t("submitPayment")}{" "}
                  <PriceValue amount={value} locale={locale} /> {t("toman")}
                </>
              ) : (
                t("submitPayment")
              )}
            </span>
          </Button>
        </>
      }
    >
      <div className="flex flex-col gap-4">
        <PaymentAmountField
          expense={expense}
          amount={amount}
          setAmount={setAmount}
          value={value}
          exceeds={exceeds}
          empty={empty}
          touched={touched}
          setTouched={setTouched}
          error={null}
          send={send}
          applyAmount={applyAmount}
          locked={chequeLocked}
        />

        <Field
          label={t("expenseAccount")}
          htmlFor="payment-money-account"
          required={requiresMoneyAccount}
        >
          <PickerTrigger
            id="payment-money-account"
            size="touch"
            icon={<Icon name="wallet" className="size-3" />}
            label={
              selectedCheque?.money_account_label ??
              activeAccounts.find((a) => a.id === moneyAccountId)?.label
            }
            placeholder={t("selectAccount")}
            changeLabel={t("change")}
            disabled={chequeLocked}
            onClick={() => {
              setAccountQuery("");
              setAccountPickerOpen(true);
            }}
          />
        </Field>

        <Field label={t("paymentDate")}>
          <WheelDateTimePicker
            placeholder={t("paymentDate")}
            value={paidAt}
            onValueChange={(next) => {
              if (next) setPaidAt(next);
            }}
            locale={locale}
            timeZone="Asia/Tehran"
            size="touch"
            className="w-full"
          />
        </Field>

        <PaymentMethodFields
          method={method}
          setMethod={(next) => {
            methodTouched.current = true;
            setMethod(next);
            if (next !== "cheque") {
              setSelectedCheque(null);
            }
            send({ type: "edited" });
          }}
          reference={reference}
          setReference={setReference}
          note={note}
          setNote={setNote}
        />

        {method === "cheque" && (
          <PaymentChequePicker
            selectedCheque={selectedCheque}
            onSelect={(cheque) => {
              setSelectedCheque(cheque);
              const toman = Math.round(Number(cheque.amount_minor_units) / 10);
              if (toman > 0) {
                setAmount(String(toman));
                setTouched(true);
              }
              if (cheque.money_account_id) {
                setMoneyAccountId(cheque.money_account_id);
              }
              send({ type: "edited" });
            }}
          />
        )}

        <PaymentPendingAttachmentsPicker
          files={pendingFiles}
          onChange={setPendingFiles}
          disabled={phase.kind === "submitting" || savedPaymentId !== null}
        />

        {error && (
          <Alert variant="destructive" role="alert">
            <AlertDescription>{error}</AlertDescription>
          </Alert>
        )}
      </div>
      <PaymentAccountPickerSheet
        open={accountPickerOpen}
        onClose={() => setAccountPickerOpen(false)}
        query={accountQuery}
        onQueryChange={setAccountQuery}
        accounts={activeAccounts}
        preferredAccountId={expense.accountId}
        recentAccountIds={recentAccountIds}
        selectedId={moneyAccountId}
        onSelect={(id) => {
          setMoneyAccountId(id);
          if (!methodTouched.current) {
            const acc = activeAccounts.find((a) => a.id === id);
            setMethod(defaultPaymentMethodForAccount(acc?.kind));
          }
        }}
        isLoading={moneyAccountsQuery.isPending}
        isError={moneyAccountsQuery.isError}
        onRetry={() => void moneyAccountsQuery.refetch()}
      />
    </ResponsiveSheet>
  );
}
