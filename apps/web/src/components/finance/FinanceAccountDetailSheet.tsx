"use client";

import { OpsApiError } from "@falak/core";
import { buttonVariants, cn } from "@manovaspace/ui";
import { useMinimumVisible } from "@manovaspace/ui/loading";
import Link from "next/link";
import { useEffect, useState } from "react";
import {
  type FinanceAccount,
  type FinanceAccountInput,
  useFinanceAccountDetail,
  useUpdateFinanceAccount,
} from "../../lib/data/finance-accounts";
import { useI18n } from "../../lib/i18n";
import Icon from "../Icon";
import { InlineLoadError } from "../InlineLoadError";
import { MIN_SKELETON_MS } from "../loading/min-skeleton";
import { useSavedNotice } from "../people/saved-notice";
import ResponsiveSheet from "../Sheet";
import { IconButton } from "../ui";
import {
  FinanceAccountForm,
  PartyFormFooter,
} from "../wizards/ExpensePartyForms";
import { PartyFact } from "./PartyFact";
import { PartyFactsSkeleton } from "./PartyFactsSkeleton";
import { PartyStatusToggle } from "./PartyStatusToggle";
import { PartySummaryCards } from "./PartySummaryCards";
import { type PartyDetailView, showsPartyEditPen } from "./party-detail-view";
import { financeAccountPatch } from "./party-patch";
import { partySummaryView } from "./party-summary";

const EDIT_FORM_ID = "finance-account-edit-form";

/**
 * Detail of one finance account in a full sheet: summary, facts, the expenses
 * that name it, activate or deactivate, and the edit view. The list row shows
 * at once; the detail request adds the summary. `accountId` null means closed.
 */
export function FinanceAccountDetailSheet({
  accountId,
  row,
  canWrite,
  onClose,
  onMissing,
}: {
  accountId: string | null;
  /** The account from the loaded list, shown before the detail arrives. */
  row: FinanceAccount | undefined;
  /** Holders of `finance.entries.write` see the edit pen and the activate toggle. */
  canWrite: boolean;
  onClose: () => void;
  /** The account does not exist any more: the page closes the sheet and drops `open`. */
  onMissing: () => void;
}) {
  const { t, localizeDigits } = useI18n();
  const detail = useFinanceAccountDetail(accountId ?? "", accountId !== null);
  const update = useUpdateFinanceAccount();
  const saved = useSavedNotice();
  const [view, setView] = useState<PartyDetailView>({ kind: "detail" });
  const [toggleFailed, setToggleFailed] = useState(false);
  const [editCanSave, setEditCanSave] = useState(false);

  const account: FinanceAccount | undefined = detail.data ?? row;
  const summary = detail.data?.summary;
  const summaryPending = accountId !== null && detail.isPending;
  // Deep link before the list loaded: no row yet, so the facts wait for the detail.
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

  const save = async (input: FinanceAccountInput) => {
    if (!account) return;
    const patch = financeAccountPatch(account, input);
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

  return (
    <ResponsiveSheet
      variant="full"
      title={account?.holderName ?? t("expenseAccount")}
      open={accountId !== null}
      onClose={handleClose}
      onBack={
        view.kind === "edit" ? () => setView({ kind: "detail" }) : undefined
      }
      actions={
        showsPartyEditPen(view, canWrite) ? (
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
        <FinanceAccountForm
          formId={EDIT_FORM_ID}
          idPrefix="finance-account-edit"
          initial={{
            holderName: account.holderName,
            bankName: account.bankName,
            accountRef: account.accountRef ?? "",
          }}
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

          <PartySummaryCards
            summary={summary}
            pending={summaryPending}
            failed={detail.isError}
            onRetry={() => void detail.refetch()}
          />

          {showFactsSkeleton ? (
            <PartyFactsSkeleton cells={["half", "half", "full", "full"]} />
          ) : account ? (
            <div className="grid grid-cols-2 gap-3 text-xs">
              <PartyFact label={t("accountHolder")}>
                {account.holderName}
              </PartyFact>
              <PartyFact label={t("bankLabel")}>{account.bankName}</PartyFact>
              <PartyFact
                label={t("accountRefLabel")}
                ltr
                className="col-span-2"
              >
                {account.accountRef ? localizeDigits(account.accountRef) : "—"}
              </PartyFact>
              <PartyFact label={t("status")} className="col-span-2">
                {account.isActive ? t("active") : t("inactive")}
              </PartyFact>
            </div>
          ) : (
            detail.isError && (
              <InlineLoadError
                message={t("partyLoadFailed")}
                onRetry={() => void detail.refetch()}
              />
            )
          )}

          {account &&
            summary &&
            (partySummaryView(summary).hasExpenses ? (
              <Link
                href={`/finance/expenses?account=${encodeURIComponent(account.id)}`}
                className={cn(buttonVariants(), "w-full min-h-11")}
              >
                {t("viewAccountExpenses")}
              </Link>
            ) : (
              <p className="m-0 text-center text-xs text-muted-foreground">
                {t("noAccountExpenses")}
              </p>
            ))}

          {canWrite && account && (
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
