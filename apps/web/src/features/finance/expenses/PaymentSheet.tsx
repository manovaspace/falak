"use client";

import { apiErrorCode } from "@falak/core";
import type { ClosedPaymentMethod } from "@falak/core/api/generated";
import {
  AmountInput,
  Button,
  Field,
  FieldMessage,
  Input,
} from "@manovaspace/ui";
import {
  PickerTrigger,
  Textarea,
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
import { EntityPickerSheet } from "../../../components/wizards/EntityPicker";
import type { PaymentInput } from "../../../lib/data/expenses";
import { useMoneyAccounts } from "../../../lib/data/money-accounts";
import { paymentMethodLabelKeys } from "../../../lib/expense-payments";
import { useI18n } from "../../../lib/i18n";
import { CLOSED_PAYMENT_METHODS } from "../../../lib/payment-rules";
import type { Expense } from "../../../lib/store";
import {
  canClose,
  canSubmit as canSubmitPhase,
  reduceSubmit,
  type SubmitEvent,
  type SubmitPhase,
} from "../../../lib/submit-phase";
import { apiErrorKind } from "../../../shared/errors";

const IDLE_PHASE: SubmitPhase = { kind: "idle" };

const PLUS_ONE_MILLION = 1_000_000;

const paymentErrorKeys = {
  conflict: "paymentConflict",
  invalid: "paymentInvalid",
  failed: "paymentFailed",
} as const;

export type PaymentSheetProps = {
  expense: Expense;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  /** Records the payment; a rejected promise keeps the sheet open with its message. */
  onSubmit: (input: PaymentInput) => Promise<void>;
};

/** Bottom sheet that records one payment against an expense. */
export function PaymentSheet({
  expense,
  open,
  onOpenChange,
  onSubmit,
}: PaymentSheetProps) {
  const { locale, t, localizeDigits } = useI18n();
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
  const [reference, setReference] = useState("");
  const [note, setNote] = useState("");
  const [touched, setTouched] = useState(false);
  const [phase, dispatch] = useReducer(reduceSubmit, IDLE_PHASE);
  // Read synchronously: state is a render late, so a second click in the same
  // tick would otherwise still see the sheet as idle and send a second payment.
  const phaseRef = useRef<SubmitPhase>(IDLE_PHASE);
  // One key per opening. A retry after a failure reuses it; a reopen after a
  // success or a dismissal gets a new one; a request in flight keeps its key.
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
    setReference("");
    setNote("");
    setTouched(false);
    idempotencyKey.current = crypto.randomUUID();
  }, [open, expense.remaining, expense.accountId, send]);

  useEffect(() => {
    if (!open || activeAccounts.length === 0) return;
    if (moneyAccountId && activeAccounts.some((a) => a.id === moneyAccountId)) {
      return;
    }
    const matching = expense.accountId
      ? activeAccounts.find((a) => a.id === expense.accountId)
      : undefined;
    if (matching) {
      setMoneyAccountId(matching.id);
    } else if (activeAccounts.length === 1 && activeAccounts[0]) {
      setMoneyAccountId(activeAccounts[0].id);
    } else {
      setMoneyAccountId("");
    }
  }, [open, activeAccounts, moneyAccountId, expense.accountId]);

  const error = phase.kind === "failed" ? phase.error : null;
  const value = Number(amount || "0");
  const exceeds = value > expense.remaining;
  const empty = value <= 0;
  const requiresMoneyAccount = activeAccounts.length > 0;
  const canSubmit =
    canSubmitPhase(phase) &&
    !empty &&
    !exceeds &&
    Boolean(paidAt) &&
    (!requiresMoneyAccount || Boolean(moneyAccountId)) &&
    expense.remaining > 0;
  // The messages below the amount describe the field while they are shown.
  const amountErrorId = "payment-amount-error";
  const amountRequiredId = "payment-amount-required";
  const amountDescribedBy =
    [
      exceeds ? amountErrorId : null,
      touched && empty && !exceeds ? amountRequiredId : null,
    ]
      .filter(Boolean)
      .join(" ") || undefined;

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

  async function handleSubmit() {
    if (!canSubmit || !canSubmitPhase(phaseRef.current)) return;
    send({ type: "submit" });
    try {
      const trimmedReference = reference.trim();
      const trimmedNote = note.trim();
      await onSubmit({
        amount: value,
        paidAt,
        method,
        ...(moneyAccountId ? { moneyAccountId } : {}),
        ...(expense.providerId
          ? { counterpartyPartyId: expense.providerId }
          : {}),
        ...(trimmedReference ? { reference: trimmedReference } : {}),
        ...(trimmedNote ? { note: trimmedNote } : {}),
        idempotencyKey: idempotencyKey.current,
      });
      send({ type: "succeeded" });
      onOpenChange(false);
    } catch (failure) {
      // A 409 keeps the sheet open so the operator can lower the amount.
      const exceedsRemaining =
        apiErrorCode(failure) === "payment_exceeds_remaining";
      send({
        type: "failed",
        error: t(
          exceedsRemaining
            ? "paymentExceedsRemaining"
            : paymentErrorKeys[apiErrorKind(failure)],
        ),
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
              {value > 0 ? (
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
        <div className="flex flex-col gap-1.5">
          <Field label={t("paymentAmount")} htmlFor="payment-amount" required>
            <AmountInput
              id="payment-amount"
              mode="digits"
              value={amount}
              onValueChange={(next) => {
                setAmount(next);
                setTouched(true);
                send({ type: "edited" });
              }}
              unit={t("toman")}
              locale={locale === "fa" ? "fa-IR" : "en-US"}
              words={false}
              size="touch"
              placeholder={localizeDigits("0")}
              aria-required="true"
              aria-invalid={exceeds || undefined}
              aria-describedby={amountDescribedBy}
            />
          </Field>
          <div className="flex flex-wrap items-center gap-1.5">
            <Button
              type="button"
              variant="secondary"
              size="touch"
              onClick={() => applyAmount(expense.remaining)}
            >
              {t("paymentChipFull")}
            </Button>
            <Button
              type="button"
              variant="secondary"
              size="touch"
              onClick={() => applyAmount(expense.remaining / 2)}
            >
              {t("paymentChipHalf")}
            </Button>
            <Button
              type="button"
              variant="secondary"
              size="touch"
              onClick={() => applyAmount(value + PLUS_ONE_MILLION)}
            >
              {t("paymentChipPlusMillion")}
            </Button>
          </div>
          <p className="m-0 flex items-center justify-between gap-2 text-xs text-muted-foreground">
            <span>{t("paymentRemainingHint")}</span>
            <span className="font-semibold tabular-nums text-foreground">
              <PriceValue amount={expense.remaining} locale={locale} />{" "}
              {t("toman")}
            </span>
          </p>
          {exceeds && (
            <FieldMessage variant="error" id={amountErrorId}>
              {t("paymentExceedsRemaining")}
            </FieldMessage>
          )}
          {touched && empty && !exceeds && (
            <FieldMessage variant="warning" id={amountRequiredId}>
              {t("paymentAmountRequired")}
            </FieldMessage>
          )}
          {error && <FieldMessage variant="error">{error}</FieldMessage>}
        </div>

        <Field
          label={t("expenseAccount")}
          htmlFor="payment-money-account"
          required={requiresMoneyAccount}
        >
          <PickerTrigger
            id="payment-money-account"
            size="touch"
            icon={<Icon name="wallet" className="size-3" />}
            label={activeAccounts.find((a) => a.id === moneyAccountId)?.label}
            placeholder={t("selectAccount")}
            changeLabel={t("change")}
            aria-required={requiresMoneyAccount || undefined}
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

        <fieldset className="flex flex-col gap-1.5 border-0 p-0 m-0">
          <legend className="mb-1.5 p-0 text-xs font-semibold text-foreground">
            {t("paymentMethod")}
          </legend>
          <div className="flex flex-wrap items-center gap-1.5">
            {CLOSED_PAYMENT_METHODS.map((option) => (
              <Button
                key={option}
                type="button"
                variant={method === option ? "default" : "secondary"}
                size="touch"
                aria-pressed={method === option}
                onClick={() => setMethod(option)}
              >
                {t(paymentMethodLabelKeys[option])}
              </Button>
            ))}
          </div>
        </fieldset>

        <Field label={t("paymentReference")} htmlFor="payment-reference">
          <Input
            id="payment-reference"
            type="text"
            size="touch"
            value={reference}
            onChange={(event) => setReference(event.target.value)}
            placeholder={t("paymentReferencePlaceholder")}
          />
        </Field>

        <Field label={t("paymentNote")} htmlFor="payment-note">
          <Textarea
            id="payment-note"
            rows={2}
            value={note}
            onChange={(event) => setNote(event.target.value)}
            placeholder={t("paymentNotePlaceholder")}
          />
        </Field>
      </div>
      <EntityPickerSheet
        open={accountPickerOpen}
        onClose={() => setAccountPickerOpen(false)}
        title={t("expenseAccount")}
        searchPlaceholder={t("searchFinanceAccounts")}
        query={accountQuery}
        onQueryChange={setAccountQuery}
        options={activeAccounts
          .filter((acc) => {
            const q = accountQuery.trim().toLowerCase();
            if (!q) return true;
            return `${acc.label} ${acc.bankName ?? ""}`
              .toLowerCase()
              .includes(q);
          })
          .map((acc) => ({
            id: acc.id,
            label: acc.label,
            description: acc.bankName,
            icon: "wallet",
          }))}
        selectedId={moneyAccountId || null}
        onSelect={(id) => {
          setMoneyAccountId(id ?? "");
          setAccountPickerOpen(false);
        }}
        isLoading={moneyAccountsQuery.isPending}
        isError={moneyAccountsQuery.isError}
        onRetry={() => void moneyAccountsQuery.refetch()}
      />
    </ResponsiveSheet>
  );
}
