import {
  AmountInput,
  Button,
  Field,
  FieldMessage,
  Input,
  SegmentedControl,
} from "@manovaspace/ui";
import {
  PickerTrigger,
  Textarea,
  WheelDateTimePicker,
} from "@manovaspace/ui/experimental";
import Icon from "../../components/Icon";
import { GENERAL_PAYMENT_METHODS } from "../../lib/payment-rules";
import { paymentMethodLabelKeys } from "../../lib/transaction-payments";
import { paymentDetailLabel } from "./model/payment-picker-options";
import { PaymentChequePicker } from "./transactions/PaymentChequePicker";
import type { RecordFinancePaymentState } from "./use-record-finance-payment-sheet";

/** The direction switch, the amount and the money account. */
export function RecordPaymentDirectionAmountFields({
  sheet,
}: {
  sheet: RecordFinancePaymentState;
}) {
  const {
    t,
    localizeDigits,
    kitLocale,
    direction,
    setDirection,
    setSpreadRows,
    setSpreadLoaded,
    amount,
    setAmount,
    send,
    activeAccounts,
    moneyAccountId,
    setAccountQuery,
    setAccountPickerOpen,
  } = sheet;
  return (
    <>
      <Field label={t("paymentDirectionLabel")}>
        <SegmentedControl
          size="lg"
          aria-label={t("paymentDirectionLabel")}
          value={direction}
          onChange={(val) => {
            const next = val === "in" ? "in" : "out";
            setDirection(next);
            setSpreadRows([]);
            setSpreadLoaded(false);
          }}
          options={[
            { value: "out", label: t("paymentDirectionOut") },
            { value: "in", label: t("paymentDirectionIn") },
          ]}
        />
      </Field>

      <div className="grid grid-cols-1 gap-3.5 sm:grid-cols-2">
        <Field label={t("amount")} htmlFor="standalone-payment-amount" required>
          <AmountInput
            id="standalone-payment-amount"
            mode="digits"
            value={amount}
            onValueChange={(v) => {
              setAmount(v);
              setSpreadRows([]);
              setSpreadLoaded(false);
              send({ type: "edited" });
            }}
            unit={t("toman")}
            locale={kitLocale}
            words={false}
            size="touch"
            placeholder={localizeDigits("0")}
            aria-required="true"
          />
        </Field>

        <Field
          label={t("transactionAccount")}
          htmlFor="standalone-payment-account"
          required
        >
          <PickerTrigger
            id="standalone-payment-account"
            size="touch"
            icon={<Icon name="wallet" className="size-3" />}
            label={activeAccounts.find((a) => a.id === moneyAccountId)?.label}
            placeholder={t("selectAccount")}
            changeLabel={t("change")}
            onClick={() => {
              setAccountQuery("");
              setAccountPickerOpen(true);
            }}
          />
        </Field>
      </div>
    </>
  );
}

/** The counterparty and the payment date. */
export function RecordPaymentCounterpartyDateFields({
  sheet,
}: {
  sheet: RecordFinancePaymentState;
}) {
  const {
    t,
    locale,
    counterpartyId,
    counterpartyOptions,
    setCounterpartyQuery,
    setCounterpartyPickerOpen,
    paidAt,
    setPaidAt,
  } = sheet;
  return (
    <div className="grid grid-cols-1 gap-3.5 sm:grid-cols-2">
      <Field
        label={t("paymentCounterparty")}
        htmlFor="standalone-payment-counterparty"
      >
        <PickerTrigger
          id="standalone-payment-counterparty"
          size="touch"
          icon={<Icon name="users" className="size-3" />}
          label={
            counterpartyOptions.find((p) => p.id === counterpartyId)?.label
          }
          placeholder={t("selectCounterparty")}
          changeLabel={t("change")}
          onClick={() => {
            setCounterpartyQuery("");
            setCounterpartyPickerOpen(true);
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
    </div>
  );
}

/** The counterparty payment detail (when the counterparty has any) and the payment method. */
export function RecordPaymentDetailMethodFields({
  sheet,
}: {
  sheet: RecordFinancePaymentState;
}) {
  const {
    t,
    counterpartyId,
    activeDetails,
    paymentDetailId,
    setDetailQuery,
    setDetailPickerOpen,
    method,
    setMethod,
    selectedCheque,
    selectCheque,
  } = sheet;
  return (
    <>
      {counterpartyId && activeDetails.length > 0 && (
        <Field
          label={t("paymentDetailLabel")}
          htmlFor="standalone-payment-detail"
        >
          <PickerTrigger
            id="standalone-payment-detail"
            size="touch"
            icon={<Icon name="wallet" className="size-3" />}
            label={(() => {
              const det = activeDetails.find((d) => d.id === paymentDetailId);
              return det ? paymentDetailLabel(det) : undefined;
            })()}
            placeholder={t("noPaymentDetail")}
            changeLabel={t("change")}
            onClick={() => {
              setDetailQuery("");
              setDetailPickerOpen(true);
            }}
          />
        </Field>
      )}

      <fieldset className="flex flex-col gap-1.5 border-0 p-0 m-0">
        <legend className="mb-1.5 p-0 text-xs font-semibold text-foreground">
          {t("paymentMethod")}
        </legend>
        <div className="flex flex-wrap items-center gap-1.5">
          {GENERAL_PAYMENT_METHODS.map((option) => (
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
      {method === "cheque" && (
        <PaymentChequePicker
          selectedCheque={selectedCheque}
          onSelect={selectCheque}
        />
      )}
    </>
  );
}

/** The payment reference and note, with the allocation error when the spread is invalid. */
export function RecordPaymentReferenceNoteFields({
  sheet,
}: {
  sheet: RecordFinancePaymentState;
}) {
  const { t, validation, reference, setReference, note, setNote } = sheet;
  return (
    <>
      {validation.allocations && (
        <FieldMessage variant="error">{t(validation.allocations)}</FieldMessage>
      )}

      <Field label={t("paymentReference")} htmlFor="standalone-payment-ref">
        <Input
          id="standalone-payment-ref"
          size="touch"
          value={reference}
          onChange={(e) => setReference(e.target.value)}
          placeholder={t("paymentReferencePlaceholder")}
        />
      </Field>

      <Field label={t("paymentNote")} htmlFor="standalone-payment-note">
        <Textarea
          id="standalone-payment-note"
          rows={2}
          value={note}
          onChange={(e) => setNote(e.target.value)}
          placeholder={t("paymentNotePlaceholder")}
        />
      </Field>
    </>
  );
}
