"use client";

import { OpsApiError } from "@falak/core";
import { Skeleton, Stat } from "@manovaspace/ui";
import { useMinimumVisible } from "@manovaspace/ui/loading";
import { useEffect, useState } from "react";
import Icon from "../../components/Icon";
import { InlineLoadError } from "../../components/InlineLoadError";
import { MIN_SKELETON_MS } from "../../components/loading/min-skeleton";
import ResponsiveSheet from "../../components/Sheet";
import { IconButton } from "../../components/ui";
import { usePermissions } from "../../lib/auth";
import { useI18n } from "../../lib/i18n";
import { formatDateTime } from "../../shared/format-date";
import { useSavedNotice } from "../../shared/saved-notice";
import type { SiteOption } from "../org";
import {
  useMoneyAccountDetail,
  useUpdateMoneyAccount,
} from "./api/money-accounts";
import type { PartyOption } from "./api/parties";
import { PartyFormFooter } from "./expenses/ExpensePartyForms";
import { MoneyAccountForm } from "./MoneyAccountForm";
import {
  canEditMoneyAccount,
  canReadSensitiveAccountFields,
  type MoneyAccount,
  type MoneyAccountInput,
  maskAccountIdentifier,
  moneyAccountPatch,
} from "./model/money-accounts";
import {
  MONEY_ACCOUNT_KIND_LABEL_KEYS,
  MoneyAccountBalance,
} from "./money-account-helpers";
import { PartyFact } from "./PartyFact";
import { PartyFactsSkeleton } from "./PartyFactsSkeleton";
import { PartyStatusToggle } from "./PartyStatusToggle";
import { type PartyDetailView, showsPartyEditPen } from "./party-detail-view";

const EDIT_FORM_ID = "money-account-edit-form";

/**
 * Detail of one typed money account in a full sheet: derived balance, last
 * reconciliation, kind/site/holder facts, sensitive-field masking, activate or
 * deactivate, and the edit view. `accountId` null means closed.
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
  const { t, locale, localizeDigits } = useI18n();
  const permissions = usePermissions();
  const canReadSensitive = canReadSensitiveAccountFields(permissions);
  const detail = useMoneyAccountDetail(accountId ?? "", accountId !== null);
  const update = useUpdateMoneyAccount();
  const saved = useSavedNotice();
  const [view, setView] = useState<PartyDetailView>({ kind: "detail" });
  const [toggleFailed, setToggleFailed] = useState(false);
  const [editCanSave, setEditCanSave] = useState(false);

  const account: MoneyAccount | undefined = detail.data ?? row;
  const canEdit = canEditMoneyAccount(permissions, account);
  const balancePending =
    account === undefined && accountId !== null && detail.isPending;
  const showBalanceSkeleton = useMinimumVisible(
    balancePending,
    MIN_SKELETON_MS,
  );
  const factsPending =
    account === undefined && accountId !== null && detail.isPending;
  const showFactsSkeleton = useMinimumVisible(factsPending, MIN_SKELETON_MS);

  useEffect(() => {
    if (detail.error instanceof OpsApiError && detail.error.status === 404) {
      onMissing();
    }
  }, [detail.error, onMissing]);

  const handleClose = () => {
    setView({ kind: "detail" });
    setToggleFailed(false);
    onClose();
  };

  const save = async (input: MoneyAccountInput) => {
    if (!account) return;
    const patch = moneyAccountPatch(account, input, { canReadSensitive });
    if (Object.keys(patch).length === 0) {
      setView({ kind: "detail" });
      return;
    }
    await update.mutateAsync({ id: account.id, patch });
    setView({ kind: "detail" });
    saved.show(t("expenseSavedNotice"));
  };

  const toggle = (isActive: boolean) => {
    if (!account) return;
    setToggleFailed(false);
    update
      .mutateAsync({ id: account.id, patch: { isActive } })
      .catch(() => setToggleFailed(true));
  };

  const siteLabel = account
    ? account.siteId
      ? (sites.find((s) => s.id === account.siteId)?.name ??
        t("accountBindingUnavailable"))
      : t("expenseSiteWholeOrg")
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

  return (
    <ResponsiveSheet
      variant="full"
      title={account?.label ?? t("expenseAccount")}
      open={accountId !== null}
      onClose={handleClose}
      onBack={
        view.kind === "edit" ? () => setView({ kind: "detail" }) : undefined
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
      footer={
        view.kind === "edit" ? (
          <PartyFormFooter
            formId={EDIT_FORM_ID}
            submitLabel={t("save")}
            disabled={!editCanSave || update.isPending}
            onCancel={() => setView({ kind: "detail" })}
          />
        ) : undefined
      }
      focusKey={view.kind}
    >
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

          {showBalanceSkeleton ? (
            <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
              <div className="flex h-24 items-start rounded-xl bg-muted/40 p-3">
                <div className="flex h-4 w-1/2">
                  <Skeleton className="w-full" />
                </div>
              </div>
              <div className="flex h-24 items-start rounded-xl bg-muted/40 p-3">
                <div className="flex h-4 w-1/2">
                  <Skeleton className="w-full" />
                </div>
              </div>
            </div>
          ) : account ? (
            <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
              <Stat
                label={t("accountBalance")}
                value={
                  <MoneyAccountBalance
                    balanceMinorUnits={account.balanceMinorUnits}
                    currency={account.currency}
                    locale={locale}
                  />
                }
                description={t("moneyAccountReadOnlySummaryNote")}
              />
              <Stat
                label={t("lastReconciled")}
                value={
                  account.lastReconciledAt
                    ? formatDateTime(account.lastReconciledAt, locale, {
                        time: false,
                        short: true,
                      })
                    : t("notReconciledYet")
                }
                description={
                  account.lastReconciledDiffMinor !== undefined &&
                  account.lastReconciledDiffMinor !== 0 ? (
                    <span className="inline-flex items-center gap-1">
                      <span>{t("reconciledDiff")}:</span>
                      <MoneyAccountBalance
                        balanceMinorUnits={account.lastReconciledDiffMinor}
                        currency={account.currency}
                        locale={locale}
                      />
                    </span>
                  ) : undefined
                }
              />
            </div>
          ) : (
            detail.isError && (
              <InlineLoadError
                message={t("partySummaryFailed")}
                onRetry={() => void detail.refetch()}
              />
            )
          )}

          {showFactsSkeleton ? (
            <PartyFactsSkeleton
              cells={["half", "half", "half", "half", "full"]}
            />
          ) : account ? (
            <div className="grid grid-cols-2 gap-3 text-xs">
              <PartyFact label={t("accountKind")}>
                {t(MONEY_ACCOUNT_KIND_LABEL_KEYS[account.kind])}
                {account.isTipBox ? ` · ${t("accountTipBox")}` : ""}
              </PartyFact>
              <PartyFact label={t("status")}>
                {account.isActive ? t("active") : t("inactive")}
              </PartyFact>
              <PartyFact label={t("accountSite")}>{siteLabel ?? "—"}</PartyFact>
              <PartyFact label={t("accountHolderParty")}>
                {holderLabel ?? "—"}
              </PartyFact>
              {account.bankName && (
                <PartyFact label={t("bankLabel")}>{account.bankName}</PartyFact>
              )}
              {account.bankCode && (
                <PartyFact label={t("accountBankCodeLabel")} ltr>
                  {localizeDigits(account.bankCode)}
                </PartyFact>
              )}
              {maskedAccountNumber && (
                <PartyFact
                  label={t("accountNumberLabel")}
                  ltr
                  className="col-span-2"
                >
                  {localizeDigits(maskedAccountNumber)}
                </PartyFact>
              )}
              {maskedCardNumber && (
                <PartyFact
                  label={t("cardNumberLabel")}
                  ltr
                  className="col-span-2"
                >
                  {localizeDigits(maskedCardNumber)}
                </PartyFact>
              )}
              {maskedIban && (
                <PartyFact label={t("ibanLabel")} ltr className="col-span-2">
                  {localizeDigits(maskedIban)}
                </PartyFact>
              )}
              {account.notes && (
                <PartyFact
                  label={t("accountNotesLabel")}
                  className="col-span-2"
                >
                  {account.notes}
                </PartyFact>
              )}
            </div>
          ) : (
            detail.isError && (
              <InlineLoadError
                message={t("partyLoadFailed")}
                onRetry={() => void detail.refetch()}
              />
            )
          )}

          {canEdit && account && (
            <>
              <PartyStatusToggle
                isActive={account.isActive}
                pending={update.isPending}
                deactivateLabel={t("deactivateAccount")}
                activateLabel={t("activateAccount")}
                deactivateBody={t("deactivateAccountBody")}
                onChange={toggle}
              />
              {toggleFailed && (
                <p role="alert" className="m-0 text-xs text-destructive">
                  {t("partySaveFailed")}
                </p>
              )}
            </>
          )}
        </div>
      )}
    </ResponsiveSheet>
  );
}
