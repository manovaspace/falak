"use client";

import type { ReconcileMoneyAccountInput } from "@falak/core/api/generated";
import { Alert, AlertDescription, Button } from "@manovaspace/ui";
import { useDelayedLoading } from "@manovaspace/ui/loading";
import Link from "next/link";
import { type ReactNode, useEffect, useRef, useState } from "react";
import Icon from "../../components/Icon";
import { InlineLoadError } from "../../components/InlineLoadError";
import { SKELETON_DELAY_MS } from "../../components/loading/min-skeleton";
import ResponsiveSheet from "../../components/Sheet";
import { IconButton } from "../../components/ui";
import { useI18n } from "../../lib/i18n";
import { useCan } from "../../shared/capabilities";
import { isNotFound } from "../../shared/errors";
import { useSavedNotice } from "../../shared/saved-notice";
import type { SiteOption } from "../org";
import { AccountBalanceStats, AccountFacts } from "./AccountFacts";
import {
  ReconcileSavedNotice,
  ReconciliationHistorySection,
  TipBoxReconcileNotice,
} from "./AccountReconcileParts";
import {
  useMoneyAccountDetail,
  useUpdateMoneyAccount,
} from "./api/money-accounts";
import type { PartyOption } from "./api/parties";
import { EntityStatusField, EntityStatusSheet } from "./EntityStatusSheet";
import { MoneyAccountForm } from "./MoneyAccountForm";
import {
  canEditMoneyAccount,
  canReadSensitiveAccountFields,
  type MoneyAccount,
  type MoneyAccountInput,
  maskAccountIdentifier,
  moneyAccountPatch,
} from "./model/money-accounts";
import { PartyFactsSkeleton } from "./PartyFactsSkeleton";
import { type PartyDetailView, showsPartyEditPen } from "./party-detail-view";
import { ReconcileAccountView } from "./ReconcileAccountView";
import { PartyFormFooter } from "./transactions/TransactionPartyForms";
import { useAccountReconcile } from "./use-account-reconcile";

const EDIT_FORM_ID = "money-account-edit-form";
const RECONCILE_FORM_ID = "money-account-reconcile-form";
const ACCOUNT_STATUS_RADIO_NAME = "money-account-status";

/**
 * Detail of one typed money account in a full sheet: derived balance, last
 * reconciliation, facts, reconciliation history, the reconcile view for
 * non-tip-box accounts, sensitive-field masking, activate or deactivate, and
 * the edit view. `accountId` null means closed.
 */
export function FinanceAccountDetailSheet({
  accountId,
  row,
  sites,
  parties,
  canReadSites,
  canReadParties,
  onClose,
  onMissing,
}: {
  accountId: string | null;
  /** The account from the loaded list, shown before the detail arrives. */
  row: MoneyAccount | undefined;
  sites: readonly SiteOption[];
  parties: readonly PartyOption[];
  canReadSites: boolean;
  canReadParties: boolean;
  onClose: () => void;
  /** The account does not exist any more: the page closes the sheet and drops `open`. */
  onMissing: () => void;
}) {
  const { t } = useI18n();
  const can = useCan();
  const canReadSensitive = canReadSensitiveAccountFields(can);
  const detail = useMoneyAccountDetail(accountId ?? "", accountId !== null);
  const update = useUpdateMoneyAccount();
  const saved = useSavedNotice();
  const [view, setView] = useState<PartyDetailView>({ kind: "detail" });
  const [statusSheetOpen, setStatusSheetOpen] = useState(false);
  const [editCanSave, setEditCanSave] = useState(false);
  const statusTriggerRef = useRef<HTMLButtonElement | null>(null);

  const account: MoneyAccount | undefined = detail.data ?? row;
  const canEdit = canEditMoneyAccount(can, account);
  const reconcile = useAccountReconcile({
    account,
    accountId,
    historyEnabled: view.kind === "detail",
  });
  const canReadDiscrepancies = can("discrepancies.read");
  const canReadCheques = can("finance.cheques.read");
  const isBankAccount =
    account?.kind === "bank_account" || account?.kind === "bank_card";
  const balancePending =
    account === undefined && accountId !== null && detail.isPending;
  const showBalanceSkeleton = useDelayedLoading(
    balancePending,
    SKELETON_DELAY_MS,
  );
  const factsPending =
    account === undefined && accountId !== null && detail.isPending;
  const showFactsSkeleton = useDelayedLoading(factsPending, SKELETON_DELAY_MS);

  useEffect(() => {
    if (isNotFound(detail.error)) {
      onMissing();
    }
  }, [detail.error, onMissing]);

  const handleClose = () => {
    setView({ kind: "detail" });
    setStatusSheetOpen(false);
    reconcile.reset();
    onClose();
  };

  const startReconcile = () => {
    reconcile.start();
    setView({ kind: "reconcile" });
  };

  const submitReconcile = (body: ReconcileMoneyAccountInput) =>
    reconcile.submit(body, () => setView({ kind: "detail" }));

  const save = async (input: MoneyAccountInput) => {
    if (!account) return;
    const patch = moneyAccountPatch(account, input, { canReadSensitive });
    if (Object.keys(patch).length === 0) {
      setView({ kind: "detail" });
      return;
    }
    await update.mutateAsync({ id: account.id, patch });
    setView({ kind: "detail" });
    saved.show(t("transactionSavedNotice"));
  };

  const saveStatus = async (isActive: boolean) => {
    if (!account) return;
    await update.mutateAsync({ id: account.id, patch: { isActive } });
    setStatusSheetOpen(false);
    saved.show(
      t(
        isActive
          ? "accountStatusActivatedNotice"
          : "accountStatusDeactivatedNotice",
      ),
    );
  };

  const siteLabel = account
    ? account.siteId
      ? (sites.find((s) => s.id === account.siteId)?.name ??
        t("accountBindingUnavailable"))
      : t("transactionSiteWholeOrg")
    : undefined;
  const holderLabel = account
    ? account.holderPartyId
      ? (parties.find((p) => p.id === account.holderPartyId)?.displayName ??
        t("accountBindingUnavailable"))
      : "—"
    : undefined;

  const maskedAccountNumber = account
    ? maskAccountIdentifier(account.accountNumber, canReadSensitive)
    : undefined;
  const maskedCardNumber = account
    ? maskAccountIdentifier(account.cardNumber, canReadSensitive)
    : undefined;
  const maskedIban = account
    ? maskAccountIdentifier(account.iban, canReadSensitive)
    : undefined;

  let footer: ReactNode;
  if (view.kind === "edit") {
    footer = (
      <PartyFormFooter
        formId={EDIT_FORM_ID}
        submitLabel={t("save")}
        disabled={!editCanSave || update.isPending}
        onCancel={() => setView({ kind: "detail" })}
      />
    );
  } else if (view.kind === "reconcile" && account) {
    footer = (
      <PartyFormFooter
        formId={RECONCILE_FORM_ID}
        submitLabel={t("reconcileSubmitAction")}
        disabled={!reconcile.canSubmit || reconcile.pending}
        onCancel={() => setView({ kind: "detail" })}
      />
    );
  } else if (view.kind === "detail" && reconcile.canReconcile) {
    footer = (
      <>
        <Button
          type="button"
          variant="secondary"
          size="touch"
          onClick={handleClose}
        >
          {t("cancel")}
        </Button>
        <Button type="button" size="touch" onClick={startReconcile}>
          {t("reconcileStartAction")}
        </Button>
      </>
    );
  }

  return (
    <ResponsiveSheet
      variant="full"
      title={
        view.kind === "reconcile"
          ? t("reconcileSheetTitle")
          : (account?.label ?? t("transactionAccount"))
      }
      open={accountId !== null}
      onClose={handleClose}
      onBack={
        view.kind === "edit" || view.kind === "reconcile"
          ? () => setView({ kind: "detail" })
          : undefined
      }
      actions={
        showsPartyEditPen(view, canEdit) ? (
          <IconButton
            type="button"
            icon="edit"
            label={t("edit")}
            disabled={!account}
            className="size-11 shrink-0 shadow-none border-0 bg-transparent hover:bg-muted"
            onClick={() => setView({ kind: "edit" })}
          />
        ) : undefined
      }
      footer={footer}
      focusKey={view.kind}
    >
      {reconcile.error && (
        <Alert variant="destructive" role="alert" className="mb-3">
          <AlertDescription>{t(reconcile.error)}</AlertDescription>
        </Alert>
      )}

      {view.kind === "reconcile" && account && (
        <ReconcileAccountView
          account={account}
          formId={RECONCILE_FORM_ID}
          pending={reconcile.pending}
          onCanSubmitChange={reconcile.setCanSubmit}
          onSubmit={submitReconcile}
        />
      )}

      {view.kind === "edit" && account && (
        <MoneyAccountForm
          formId={EDIT_FORM_ID}
          idPrefix="money-account-edit"
          initial={{
            kind: account.kind,
            label: account.label,
            notes: account.notes,
            siteId: account.siteId,
            holderPartyId: account.holderPartyId,
            bankCode: account.bankCode,
            bankName: account.bankName,
            accountNumber: account.accountNumber,
            cardNumber: account.cardNumber,
            iban: account.iban,
            isTipBox: account.isTipBox,
          }}
          sites={sites}
          parties={parties}
          canReadSites={canReadSites}
          canReadParties={canReadParties}
          canReadSensitive={canReadSensitive}
          pending={update.isPending}
          onCanSaveChange={setEditCanSave}
          onSubmit={save}
        />
      )}

      {view.kind === "detail" && (
        <div className="space-y-4">
          {reconcile.saved && (
            <ReconcileSavedNotice
              saved={reconcile.saved}
              canReadDiscrepancies={canReadDiscrepancies}
            />
          )}

          {saved.notice && (
            <p
              role="status"
              aria-live="polite"
              className="m-0 text-xs font-medium text-success-ink"
            >
              <span className="inline-flex items-center gap-1.5">
                <Icon name="check" className="size-4" />
                {saved.notice.message}
              </span>
            </p>
          )}

          {account?.isTipBox && <TipBoxReconcileNotice />}

          <AccountBalanceStats
            account={account}
            showSkeleton={showBalanceSkeleton}
            loadFailed={detail.isError}
            onRetry={() => void detail.refetch()}
          />

          {showFactsSkeleton ? (
            <PartyFactsSkeleton
              cells={["half", "half", "half", "half", "full"]}
            />
          ) : account ? (
            <AccountFacts
              account={account}
              siteLabel={siteLabel}
              holderLabel={holderLabel}
              maskedAccountNumber={maskedAccountNumber}
              maskedCardNumber={maskedCardNumber}
              maskedIban={maskedIban}
              statusField={
                <EntityStatusField
                  isActive={account.isActive}
                  editable={canEdit}
                  triggerRef={statusTriggerRef}
                  onOpen={() => setStatusSheetOpen(true)}
                />
              }
            />
          ) : (
            detail.isError && (
              <InlineLoadError
                message={t("partyLoadFailed")}
                onRetry={() => void detail.refetch()}
              />
            )
          )}

          {account && isBankAccount && canReadCheques && (
            <div className="flex flex-wrap items-center gap-2">
              <Button asChild variant="outline" size="touch">
                <Link href={`/finance/cheques/calendar?account=${account.id}`}>
                  {t("chequeCalendarTitle")}
                </Link>
              </Button>
              <Button asChild variant="outline" size="touch">
                <Link href="/finance/cheques/books">
                  {t("chequeBooksLink")}
                </Link>
              </Button>
            </div>
          )}

          {account && (
            <ReconciliationHistorySection
              rows={reconcile.history.data}
              currency={account.currency}
              isLoading={reconcile.history.isPending}
              isError={reconcile.history.isError}
              canReadDiscrepancies={canReadDiscrepancies}
              onRetry={() => void reconcile.history.refetch()}
            />
          )}

          {canEdit && account && (
            <EntityStatusSheet
              open={statusSheetOpen}
              radioName={ACCOUNT_STATUS_RADIO_NAME}
              title={t("accountStatusTitle")}
              entityName={account.label}
              isActive={account.isActive}
              pending={update.isPending}
              activeDescription={t("accountStatusActiveDesc")}
              inactiveDescription={t("accountStatusInactiveDesc")}
              deactivateBody={t("deactivateAccountBody")}
              reactivateHint={t("accountStatusReactivateHint")}
              activateLabel={t("activateAccount")}
              deactivateLabel={t("deactivateAccount")}
              returnFocus={statusTriggerRef}
              onClose={() => setStatusSheetOpen(false)}
              onSubmit={saveStatus}
            />
          )}
        </div>
      )}
    </ResponsiveSheet>
  );
}
