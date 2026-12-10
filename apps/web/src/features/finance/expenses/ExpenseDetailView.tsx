"use client";

import type { EntryInstallment } from "@falak/core/api/generated";
import {
  Alert,
  AlertDescription,
  Badge,
  Button,
  DataValue,
  Row,
  RowList,
} from "@manovaspace/ui";
import { useQuery } from "@tanstack/react-query";
import { useMemo, useState } from "react";
import Icon from "../../../components/Icon";
import { PriceValue } from "../../../components/PriceValue";
import { SheetFooterSlot } from "../../../components/Sheet";
import {
  canAttachToEntry,
  canOverrideEntryRate,
  canVoidEntry,
  isValidVoidReason,
} from "../../../lib/entry-rules";
import { formatExpenseDueDate } from "../../../lib/expense-payments";
import { type MessageKey, useI18n } from "../../../lib/i18n";
import type { ExpenseId } from "../../../lib/list";
import { minorUnitsToToman } from "../../../lib/payment-rules";
import type { Expense, ExpensePayment } from "../../../lib/store";
import { opsApi } from "../../../shared/api";
import { useCan } from "../../../shared/capabilities";
import { apiErrorMessageKey } from "../../../shared/errors";
import { formatDateTime } from "../../../shared/format-date";
import { useSiteOptions } from "../../org";
import { useExpenseCategories } from "../api/categories";
import { useEntryCreditAllocations } from "../api/credit-allocations";
import { useVoidEntry } from "../api/entries";
import { useFinanceAccounts } from "../api/finance-accounts";
import { expenseKeys } from "../api/keys";
import { useMoneyAccounts } from "../api/money-accounts";
import { CreditAllocationSheet } from "../CreditAllocationSheet";
import { entryRowStatus } from "../model/entry-row";
import {
  accountRefEnding,
  financeAccountLabel,
} from "../model/finance-accounts";
import { EntryPurchaseLinesSection } from "./EntryPurchaseLinesSection";
import { EntryValuationsSection } from "./EntryValuationsSection";
import { ExpenseDetailAttachment } from "./ExpenseDetailAttachment";
import { ExpenseDetailMeta } from "./ExpenseDetailMeta";
import { ExpenseDetailSummary } from "./ExpenseDetailSummary";
import { ExpenseLightbox } from "./ExpenseLightbox";
import { ExpensePaymentsTimeline } from "./ExpensePaymentsTimeline";
import { visibleExpenseSites } from "./ExpenseSiteField";
import { ExpenseVoidDialog } from "./ExpenseVoidDialog";
import { StatusPill } from "./StatusPill";

const ENTRY_TYPE_BADGE_KEYS: Record<
  NonNullable<Expense["type"]>,
  MessageKey
> = {
  out: "entryTypeOut",
  in: "entryTypeIn",
  transfer: "entryTypeTransfer",
  opening: "entryTypeOpening",
  adjustment: "entryTypeAdjustment",
  reversal: "entryTypeReversal",
};

const INSTALLMENT_STATUS_META: Record<
  EntryInstallment["status"],
  {
    variant: "default" | "secondary" | "outline" | "destructive";
    labelKey: MessageKey;
  }
> = {
  paid: { variant: "default", labelKey: "statusPaid" },
  partial: { variant: "secondary", labelKey: "statusPartial" },
  unpaid: { variant: "outline", labelKey: "statusUnpaid" },
  overdue: { variant: "destructive", labelKey: "expenseStatusOverdue" },
};

export type ExpenseDetailViewProps = {
  expense: Expense;
  categoryName: string | undefined;
  uploaderName: string;
  canRecord: boolean;
  detailStatus: "disabled" | "loading" | "ready" | "error";
  /** Inline confirmation of the last save or restore; null when none is showing. */
  notice: string | null;
  onRetryDetail: () => void;
  onRecordPayment: () => void;
  onVoid: (payment: ExpensePayment) => void;
};

/** Read-only expense: status, photo, money, ledger, metadata and notes, with the payment action. */
export function ExpenseDetailView({
  expense,
  categoryName,
  uploaderName,
  canRecord,
  detailStatus,
  notice,
  onRetryDetail,
  onRecordPayment,
  onVoid,
}: ExpenseDetailViewProps) {
  const { locale, t, localizeDigits } = useI18n();
  const can = useCan();
  const voidEntryMutation = useVoidEntry();
  const [imageOpen, setImageOpen] = useState(false);
  const [voidOpen, setVoidOpen] = useState(false);
  const [voidReason, setVoidReason] = useState("");
  const [voidError, setVoidError] = useState<string | null>(null);
  const [creditAllocOpen, setCreditAllocOpen] = useState(false);
  const { data: categories = [] } = useExpenseCategories();
  const { data: accounts } = useFinanceAccounts({ includeInactive: true });
  const { data: moneyAccounts } = useMoneyAccounts({ includeInactive: true });
  const { sites } = useSiteOptions(can("structure.sites.read"));
  const isTransfer = expense.type === "transfer";
  const category = categories.find((c) => c.id === expense.categoryId);
  const multiSiteOptions = visibleExpenseSites(sites, expense.siteId);
  const siteLabel =
    multiSiteOptions.length > 0
      ? expense.siteId
        ? (multiSiteOptions.find((site) => site.id === expense.siteId)?.name ??
          "—")
        : t("expenseSiteWholeOrg")
      : undefined;
  // Prefer M1 money account label when available; fall back to legacy account or snapshot name.
  const moneyAcc = expense.accountId
    ? moneyAccounts?.find((row) => row.id === expense.accountId)
    : undefined;
  const legacyAccount = expense.accountId
    ? accounts?.find((row) => row.id === expense.accountId)
    : undefined;
  const accountText = moneyAcc
    ? moneyAcc.label
    : legacyAccount
      ? [
          financeAccountLabel(legacyAccount),
          legacyAccount.accountRef
            ? `${t("accountEndingIn")} ${localizeDigits(accountRefEnding(legacyAccount.accountRef))}`
            : undefined,
        ]
          .filter(Boolean)
          .join(" · ")
      : (expense.moneyAccountName ?? expense.accountName);
  const toAccountText = expense.toMoneyAccountId
    ? (moneyAccounts?.find((row) => row.id === expense.toMoneyAccountId)
        ?.label ?? expense.toMoneyAccountName)
    : expense.toMoneyAccountName;
  const pillStatus = entryRowStatus(expense);
  const canAttach = canAttachToEntry(can, expense, category);
  const canOverrideRate = canOverrideEntryRate(can, expense);
  const canVoidThisEntry = canVoidEntry(can, expense);
  const canVoidPayments = can("finance.payments.void");
  const partyId = expense.counterpartyPartyId ?? expense.providerId;
  const partyLabel = expense.counterpartyName ?? expense.providerName;

  const directInstallments = (
    expense as Expense & { installments?: EntryInstallment[] }
  ).installments;
  const installmentsQuery = useQuery({
    queryKey: [...expenseKeys.detail(expense.id as ExpenseId), "installments"],
    queryFn: async () => {
      const entry = await opsApi.getEntry(expense.id);
      return entry.installments ?? [];
    },
    enabled:
      directInstallments === undefined &&
      detailStatus === "ready" &&
      !isTransfer &&
      Boolean(expense.id),
  });
  const installments = useMemo(() => {
    const list = directInstallments ?? installmentsQuery.data ?? [];
    return [...list].sort((a, b) => a.installment_no - b.installment_no);
  }, [directInstallments, installmentsQuery.data]);

  const creditAllocationsQuery = useEntryCreditAllocations(
    expense.id,
    !isTransfer && detailStatus !== "disabled",
  );
  const creditAllocations = creditAllocationsQuery.data?.items ?? [];
  const canAllocateCredit =
    expense.type === "in" &&
    expense.recordStatus !== "void" &&
    Boolean(expense.counterpartyPartyId) &&
    expense.remaining > 0 &&
    (can("finance.entries.write") || can("finance.payments.record"));

  async function confirmVoidEntry() {
    if (!isValidVoidReason(voidReason)) {
      setVoidError(t("voidReasonTooShort"));
      return;
    }
    setVoidError(null);
    try {
      await voidEntryMutation.mutateAsync({
        id: expense.id,
        expectedVersion: expense.version,
        reason: voidReason.trim(),
      });
      setVoidOpen(false);
      setVoidReason("");
    } catch (failure) {
      setVoidError(t(apiErrorMessageKey(failure)));
    }
  }

  return (
    <>
      <div className="space-y-4">
        {notice && (
          <p
            role="status"
            aria-live="polite"
            className="m-0 text-xs font-medium text-success-ink"
          >
            <span className="inline-flex items-center gap-1.5">
              <Icon name="check" className="size-4" />
              {notice}
            </span>
          </p>
        )}

        {/* Entry type, payment status, due date and overdue/void flags */}
        <div className="flex flex-wrap items-center gap-2">
          {expense.type && (
            <Badge variant="secondary">
              {t(ENTRY_TYPE_BADGE_KEYS[expense.type])}
            </Badge>
          )}
          {pillStatus && <StatusPill status={pillStatus} />}
          {!isTransfer && expense.dueOn && (
            <span className="text-xs text-muted-foreground">
              {t("dueDate")}:{" "}
              <span className="font-semibold text-foreground tabular-nums">
                {formatExpenseDueDate(expense.dueOn, locale)}
              </span>
            </span>
          )}
        </div>

        {expense.recordStatus === "void" && expense.voidReason && (
          <Alert variant="destructive">
            <AlertDescription>
              {t("voidEntryReasonLabel")}: {expense.voidReason}
            </AlertDescription>
          </Alert>
        )}

        {/* Attachments (multi-file for M1 entries, legacy fallback when attachments is undefined) */}
        <ExpenseDetailAttachment
          expense={expense}
          isTransfer={isTransfer}
          canAttach={canAttach}
          setImageOpen={setImageOpen}
        />

        {/* Financial summary */}
        <ExpenseDetailSummary
          expense={expense}
          isTransfer={isTransfer}
          accountText={accountText}
          toAccountText={toAccountText}
        />

        {/* USD and 18k Gold Valuation Snapshots */}
        <EntryValuationsSection
          entryId={expense.id}
          valuations={expense.valuations ?? []}
          canOverride={canOverrideRate}
        />

        {/* Bill lines: bill-first receive allocations and receive-first receipt links */}
        <EntryPurchaseLinesSection expense={expense} />

        {/* Payment ledger */}
        {!isTransfer && (
          <ExpensePaymentsTimeline
            expense={expense}
            canVoid={canVoidPayments}
            onVoid={onVoid}
            loading={detailStatus === "loading"}
            error={detailStatus === "error"}
            onRetry={onRetryDetail}
          />
        )}

        {/* Installment schedule */}
        {installments.length > 0 && (
          <section className="space-y-2">
            <div className="flex items-center justify-between gap-2">
              <h3 className="m-0 text-xs font-semibold text-muted-foreground">
                {t("installmentScheduleTitle")}
              </h3>
              <span className="text-xs text-muted-foreground tabular-nums">
                {localizeDigits(String(installments.length))}
              </span>
            </div>
            <RowList variant="inset">
              {installments.map((inst) => {
                const statusMeta = INSTALLMENT_STATUS_META[inst.status];
                const amountToman = minorUnitsToToman(inst.amount_minor_units);
                const paidToman = minorUnitsToToman(inst.paid_minor_units);
                const remainingToman = minorUnitsToToman(
                  inst.remaining_minor_units,
                );
                return (
                  <Row
                    key={inst.id}
                    trailing={
                      <span className="shrink-0 text-xs font-bold tabular-nums text-foreground">
                        <PriceValue amount={amountToman} locale={locale} />{" "}
                        {t("toman")}
                      </span>
                    }
                  >
                    <div className="min-w-0 space-y-1">
                      <div className="flex flex-wrap items-center gap-1.5">
                        <span className="text-xs font-semibold text-foreground tabular-nums">
                          {t("installmentNumberPrefix")}{" "}
                          {localizeDigits(String(inst.installment_no))}
                        </span>
                        <span className="text-xs text-muted-foreground tabular-nums">
                          <DataValue
                            dir="auto"
                            locale={locale === "fa" ? "fa-IR" : "en-US"}
                          >
                            {formatExpenseDueDate(inst.due_on, locale)}
                          </DataValue>
                        </span>
                        <Badge variant={statusMeta.variant}>
                          {t(statusMeta.labelKey)}
                        </Badge>
                      </div>
                      <div className="flex flex-wrap items-center gap-3 text-xs text-muted-foreground tabular-nums">
                        <span>
                          {t("installmentPaidLabel")}:{" "}
                          <PriceValue amount={paidToman} locale={locale} />{" "}
                          {t("toman")}
                        </span>
                        <span>
                          {t("installmentRemainingLabel")}:{" "}
                          <PriceValue amount={remainingToman} locale={locale} />{" "}
                          {t("toman")}
                        </span>
                      </div>
                    </div>
                  </Row>
                );
              })}
            </RowList>
          </section>
        )}

        {/* Credit allocations */}
        {(creditAllocations.length > 0 || canAllocateCredit) && (
          <section className="space-y-2">
            <div className="flex items-center justify-between gap-2">
              <h3 className="m-0 text-xs font-semibold text-muted-foreground">
                {t("creditAllocationsTitle")}
              </h3>
              {canAllocateCredit && (
                <Button
                  type="button"
                  variant="outline"
                  size="touch"
                  onClick={() => setCreditAllocOpen(true)}
                >
                  {t("allocateCreditToBill")}
                </Button>
              )}
            </div>
            {creditAllocations.length > 0 && (
              <RowList variant="inset">
                {creditAllocations.map((alloc) => {
                  const isSourceCredit = alloc.credit_entry_id === expense.id;
                  const amountToman = minorUnitsToToman(
                    alloc.amount_minor_units,
                  );
                  return (
                    <Row
                      key={alloc.id}
                      trailing={
                        <span className="shrink-0 text-xs font-bold tabular-nums text-foreground">
                          <PriceValue amount={amountToman} locale={locale} />{" "}
                          {t("toman")}
                        </span>
                      }
                    >
                      <div className="min-w-0 space-y-0.5">
                        <p className="m-0 text-xs font-semibold text-foreground">
                          {isSourceCredit
                            ? t("creditAllocatedToBill")
                            : t("creditAllocatedFromEntry")}
                        </p>
                        <p className="m-0 text-xs text-muted-foreground tabular-nums">
                          {formatDateTime(alloc.created_at, locale)}
                        </p>
                      </div>
                    </Row>
                  );
                })}
              </RowList>
            )}
          </section>
        )}

        {/* Metadata Key-Value Grid */}
        <ExpenseDetailMeta
          expense={expense}
          isTransfer={isTransfer}
          categoryName={categoryName}
          uploaderName={uploaderName}
          siteLabel={siteLabel}
          accountText={accountText}
          toAccountText={toAccountText}
          partyId={partyId}
          partyLabel={partyLabel}
        />
      </div>

      {/* Footer holds only the entry's primary/void actions */}
      {((canRecord &&
        !isTransfer &&
        expense.recordStatus !== "void" &&
        expense.remaining > 0) ||
        canVoidThisEntry) && (
        <SheetFooterSlot>
          {canVoidThisEntry && (
            <Button
              type="button"
              variant="destructive"
              size="touch"
              onClick={() => {
                setVoidError(null);
                setVoidReason("");
                setVoidOpen(true);
              }}
            >
              {t("voidEntryAction")}
            </Button>
          )}
          {canRecord &&
            !isTransfer &&
            expense.recordStatus !== "void" &&
            expense.remaining > 0 && (
              <Button
                type="button"
                size="touch"
                onClick={onRecordPayment}
                className="gap-1.5"
              >
                <Icon name="plus" />
                <span>{t("recordPayment")}</span>
              </Button>
            )}
        </SheetFooterSlot>
      )}

      <ExpenseVoidDialog
        voidOpen={voidOpen}
        setVoidOpen={setVoidOpen}
        voidReason={voidReason}
        setVoidReason={setVoidReason}
        voidError={voidError}
        isPending={voidEntryMutation.isPending}
        onConfirm={confirmVoidEntry}
      />

      {canAllocateCredit && (
        <CreditAllocationSheet
          open={creditAllocOpen}
          onClose={() => setCreditAllocOpen(false)}
          creditEntry={expense}
        />
      )}

      {expense.attachments === undefined &&
        expense.mediaType?.startsWith("image/") && (
          <ExpenseLightbox
            expense={expense}
            open={imageOpen}
            onOpenChange={setImageOpen}
          />
        )}
    </>
  );
}
