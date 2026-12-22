"use client";

import { Alert, AlertDescription, Button } from "@manovaspace/ui";
import { LoadingSpinner } from "../../components/loading/LoadingSpinner";
import ResponsiveSheet from "../../components/Sheet";
import { EntityPickerSheet } from "../../components/wizards/EntityPicker";
import { canClose } from "../../lib/submit-phase";
import { matchesPickerQuery } from "./model/payment-picker-options";
import { PaymentPendingAttachmentsPicker } from "./payments/PaymentPendingAttachmentsPicker";
import {
  RecordPaymentCounterpartyDateFields,
  RecordPaymentDetailMethodFields,
  RecordPaymentDirectionAmountFields,
  RecordPaymentReferenceNoteFields,
} from "./RecordFinancePaymentFields";
import { RecordPaymentSpread } from "./RecordFinancePaymentSpread";
import {
  type RecordFinancePaymentInitial,
  useRecordFinancePaymentSheet,
} from "./use-record-finance-payment-sheet";

export function RecordFinancePaymentSheet({
  open,
  onOpenChange,
  onRecorded,
  initial,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onRecorded?: (paymentId: string) => void;
  initial?: RecordFinancePaymentInitial;
}) {
  const sheet = useRecordFinancePaymentSheet({
    open,
    onOpenChange,
    onRecorded,
    initial,
  });
  const {
    t,
    phase,
    requestClose,
    canSubmit,
    handleSubmit,
    error,
    counterpartyId,
    accountPickerOpen,
    setAccountPickerOpen,
    accountQuery,
    setAccountQuery,
    activeAccounts,
    accountsQuery,
    moneyAccountId,
    setMoneyAccountId,
    counterpartyPickerOpen,
    setCounterpartyPickerOpen,
    counterpartyQuery,
    setCounterpartyQuery,
    counterpartyOptions,
    canReadParties,
    partiesQuery,
    providersQuery,
    setCounterpartyId,
    setPaymentDetailId,
    setSpreadRows,
    setSpreadLoaded,
    detailPickerOpen,
    setDetailPickerOpen,
    detailQuery,
    setDetailQuery,
    activeDetails,
    detailsQuery,
    paymentDetailId,
    pendingFiles,
    setPendingFiles,
    savedPaymentId,
  } = sheet;

  return (
    <ResponsiveSheet
      variant="full"
      title={t("recordStandalonePayment")}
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
            onClick={() => void handleSubmit()}
          >
            {phase.kind === "submitting" && (
              <LoadingSpinner size="sm" tone="inverse" />
            )}
            <span>
              {savedPaymentId
                ? t("paymentAttachRetry")
                : t("recordStandalonePayment")}
            </span>
          </Button>
        </>
      }
    >
      <div className="space-y-4">
        <RecordPaymentDirectionAmountFields sheet={sheet} />

        <RecordPaymentCounterpartyDateFields sheet={sheet} />

        <RecordPaymentDetailMethodFields sheet={sheet} />

        {counterpartyId && <RecordPaymentSpread sheet={sheet} />}

        <RecordPaymentReferenceNoteFields sheet={sheet} />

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
      <EntityPickerSheet
        open={accountPickerOpen}
        onClose={() => setAccountPickerOpen(false)}
        title={t("transactionAccount")}
        searchPlaceholder={t("searchFinanceAccounts")}
        query={accountQuery}
        onQueryChange={setAccountQuery}
        options={activeAccounts
          .filter((a) =>
            matchesPickerQuery(`${a.label} ${a.bankName ?? ""}`, accountQuery),
          )
          .map((a) => ({
            id: a.id,
            label: a.label,
            description: a.bankName,
            icon: "wallet",
          }))}
        isLoading={accountsQuery.isPending}
        isError={accountsQuery.isError}
        onRetry={() => void accountsQuery.refetch()}
        selectedId={moneyAccountId || null}
        onSelect={(id) => {
          setMoneyAccountId(id ?? "");
          setAccountPickerOpen(false);
        }}
      />

      <EntityPickerSheet
        open={counterpartyPickerOpen}
        onClose={() => setCounterpartyPickerOpen(false)}
        title={t("paymentCounterparty")}
        searchPlaceholder={t("searchProviders")}
        query={counterpartyQuery}
        onQueryChange={setCounterpartyQuery}
        options={counterpartyOptions.filter((opt) =>
          matchesPickerQuery(
            `${opt.label} ${opt.description ?? ""}`,
            counterpartyQuery,
          ),
        )}
        isLoading={
          (canReadParties && partiesQuery.isPending) || providersQuery.isPending
        }
        isError={false}
        onRetry={() => {
          void providersQuery.refetch();
          if (canReadParties) void partiesQuery.refetch();
        }}
        selectedId={counterpartyId || null}
        onSelect={(id) => {
          setCounterpartyId(id ?? "");
          setPaymentDetailId("");
          setSpreadRows([]);
          setSpreadLoaded(false);
          setCounterpartyPickerOpen(false);
        }}
        noneOption={{ label: t("noCounterparty") }}
      />

      <EntityPickerSheet
        open={detailPickerOpen}
        onClose={() => setDetailPickerOpen(false)}
        title={t("paymentDetailLabel")}
        searchPlaceholder={t("search")}
        query={detailQuery}
        onQueryChange={setDetailQuery}
        options={activeDetails
          .filter((d) =>
            matchesPickerQuery(
              `${d.value} ${d.holder_name ?? ""}`,
              detailQuery,
            ),
          )
          .map((d) => ({
            id: d.id,
            label: d.value,
            description: d.holder_name,
            icon: "wallet",
          }))}
        isLoading={detailsQuery.isPending}
        isError={detailsQuery.isError}
        onRetry={() => void detailsQuery.refetch()}
        selectedId={paymentDetailId || null}
        onSelect={(id) => {
          setPaymentDetailId(id ?? "");
          setDetailPickerOpen(false);
        }}
        noneOption={{ label: t("noPaymentDetail") }}
      />
    </ResponsiveSheet>
  );
}
