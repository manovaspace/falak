"use client";

import { Button, buttonVariants, cn } from "@manovaspace/ui";
import { useDelayedLoading } from "@manovaspace/ui/loading";
import Link from "next/link";
import { useEffect, useRef, useState } from "react";
import Icon from "../../components/Icon";
import { InlineLoadError } from "../../components/InlineLoadError";
import { SKELETON_DELAY_MS } from "../../components/loading/min-skeleton";
import { PriceValue } from "../../components/PriceValue";
import ResponsiveSheet from "../../components/Sheet";
import { IconButton, ToneBadge } from "../../components/ui";
import { useI18n } from "../../lib/i18n";
import { minorUnitsToToman } from "../../lib/payment-rules";
import { isNotFound } from "../../shared/errors";
import { useSavedNotice } from "../../shared/saved-notice";
import { findPartyBalance, usePartyBalances } from "./api/party-balances";
import { useProviderDetail, useUpdateProvider } from "./api/providers";
import { CounterpartyChequeLinks } from "./CounterpartyChequeLinks";
import type { Provider, ProviderInput } from "./model/providers";
import { PartyFact } from "./PartyFact";
import { PartyFactsSkeleton } from "./PartyFactsSkeleton";
import { ProviderStatusSheet } from "./ProviderStatusSheet";
import { type PartyDetailView, showsPartyEditPen } from "./party-detail-view";
import { providerPatch } from "./party-patch";
import { partySummaryView } from "./party-summary";
import {
  PartyFormFooter,
  ProviderForm,
} from "./transactions/TransactionPartyForms";

const EDIT_FORM_ID = "provider-edit-form";

/**
 * Detail of one provider in a full sheet: summary, facts, the transactions that
 * name it, activate or deactivate, and the edit view. The list row shows at
 * once; the detail request adds the summary. `providerId` null means closed.
 */
export function ProviderDetailSheet({
  providerId,
  row,
  canWrite,
  onClose,
  onMissing,
}: {
  providerId: string | null;
  /** The provider from the loaded list, shown before the detail arrives. */
  row: Provider | undefined;
  /** Holders of `finance.entries.write` see the edit pen and the activate toggle. */
  canWrite: boolean;
  onClose: () => void;
  /** The provider does not exist any more: the page closes the sheet and drops `open`. */
  onMissing: () => void;
}) {
  const { t, locale, localizeDigits } = useI18n();
  const detail = useProviderDetail(providerId ?? "", providerId !== null);
  const partyBalances = usePartyBalances(providerId !== null);
  const update = useUpdateProvider();
  const saved = useSavedNotice();
  const [view, setView] = useState<PartyDetailView>({ kind: "detail" });
  const [statusSheetOpen, setStatusSheetOpen] = useState(false);
  const [editCanSave, setEditCanSave] = useState(false);
  const statusTriggerRef = useRef<HTMLButtonElement | null>(null);

  const provider: Provider | undefined = detail.data ?? row;
  const summary = detail.data?.summary;
  const summaryView = summary ? partySummaryView(summary) : undefined;
  const partyBalance = findPartyBalance(partyBalances.data?.items, providerId);
  const openUnpaidCount = summaryView?.unpaidCount ?? 0;
  const payableToman = partyBalance
    ? minorUnitsToToman(partyBalance.payable_minor_units)
    : 0;
  const openRemainingToman =
    summaryView && summaryView.remaining > 0
      ? summaryView.remaining
      : Math.max(payableToman, 0);
  // Deep link before the list loaded: no row yet, so the facts wait for the detail.
  const factsPending =
    provider === undefined && providerId !== null && detail.isPending;
  const showFactsSkeleton = useDelayedLoading(factsPending, SKELETON_DELAY_MS);

  useEffect(() => {
    if (isNotFound(detail.error)) {
      onMissing();
    }
  }, [detail.error, onMissing]);

  const handleClose = () => {
    setView({ kind: "detail" });
    setStatusSheetOpen(false);
    onClose();
  };

  const save = async (input: ProviderInput) => {
    if (!provider) return;
    const patch = providerPatch(provider, input);
    if (Object.keys(patch).length === 0) {
      setView({ kind: "detail" });
      return;
    }
    await update.mutateAsync({ id: provider.id, patch });
    setView({ kind: "detail" });
    saved.show(t("transactionSavedNotice"));
  };

  const saveStatus = async (isActive: boolean) => {
    if (!provider) return;
    await update.mutateAsync({ id: provider.id, patch: { isActive } });
    setStatusSheetOpen(false);
    saved.show(
      t(
        isActive
          ? "providerStatusActivatedNotice"
          : "providerStatusDeactivatedNotice",
      ),
    );
  };

  return (
    <ResponsiveSheet
      variant="full"
      title={provider?.name ?? t("provider")}
      open={providerId !== null}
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
            disabled={!provider}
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
      {view.kind === "edit" && provider && (
        <ProviderForm
          formId={EDIT_FORM_ID}
          idPrefix="provider-edit"
          initial={{
            name: provider.name,
            description: provider.description ?? "",
            phone: provider.phone ?? "",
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

          {/* Single unified balance widget (decision 2026-12-20, #1442 Q1ii). */}
          {partyBalances.isError ? (
            <InlineLoadError
              message={t("partyLoadFailed")}
              onRetry={() => void partyBalances.refetch()}
            />
          ) : partyBalance ? (
            <div className="space-y-4 rounded-xl border border-border bg-card p-4 text-xs">
              <div className="grid grid-cols-1 gap-2.5 sm:grid-cols-3 sm:gap-3">
                <div className="flex items-center justify-between gap-2 sm:flex-col sm:items-start sm:gap-1">
                  <div className="text-muted-foreground">
                    {t("reportsPayableColumn")}
                  </div>
                  <div className="text-sm font-semibold tabular-nums">
                    <PriceValue
                      amount={minorUnitsToToman(
                        partyBalance.payable_minor_units,
                      )}
                      locale={locale}
                    />{" "}
                    <span className="text-xs font-normal text-muted-foreground">
                      {t("toman")}
                    </span>
                  </div>
                </div>
                <div className="flex items-center justify-between gap-2 sm:flex-col sm:items-start sm:gap-1">
                  <div className="text-muted-foreground">
                    {t("reportsReceivableColumn")}
                  </div>
                  <div className="text-sm font-semibold tabular-nums">
                    <PriceValue
                      amount={minorUnitsToToman(
                        partyBalance.receivable_minor_units,
                      )}
                      locale={locale}
                    />{" "}
                    <span className="text-xs font-normal text-muted-foreground">
                      {t("toman")}
                    </span>
                  </div>
                </div>
                <div className="flex items-center justify-between gap-2 sm:flex-col sm:items-start sm:gap-1">
                  <div className="text-muted-foreground">
                    {t("reportsUnappliedCreditColumn")}
                  </div>
                  <div className="text-sm font-semibold tabular-nums">
                    <PriceValue
                      amount={minorUnitsToToman(
                        partyBalance.unapplied_credit_minor_units,
                      )}
                      locale={locale}
                    />{" "}
                    <span className="text-xs font-normal text-muted-foreground">
                      {t("toman")}
                    </span>
                  </div>
                </div>
              </div>
              <div className="border-t border-border/60 pt-3">
                <div className="mb-2 font-medium text-muted-foreground">
                  {t("reportsAgingSectionTitle")}
                </div>
                <div className="grid grid-cols-2 gap-2 sm:grid-cols-5">
                  {(
                    [
                      ["reportsAgingCurrent", partyBalance.current_minor_units],
                      ["reportsAging1To30", partyBalance.days_1_30_minor_units],
                      [
                        "reportsAging31To60",
                        partyBalance.days_31_60_minor_units,
                      ],
                      [
                        "reportsAging61To90",
                        partyBalance.days_61_90_minor_units,
                      ],
                      [
                        "reportsAging90Plus",
                        partyBalance.days_90_plus_minor_units,
                      ],
                    ] as const
                  ).map(([labelKey, minor]) => {
                    const amount = minorUnitsToToman(minor);
                    return (
                      <div
                        key={labelKey}
                        className="rounded-lg bg-muted/40 px-2.5 py-2"
                      >
                        <div className="text-muted-foreground">
                          {t(labelKey)}
                        </div>
                        <div className="mt-0.5 font-semibold tabular-nums text-foreground">
                          {amount === 0 ? (
                            <span className="font-normal text-muted-foreground">
                              —
                            </span>
                          ) : (
                            <PriceValue amount={amount} locale={locale} />
                          )}
                        </div>
                      </div>
                    );
                  })}
                </div>
              </div>
            </div>
          ) : null}

          {showFactsSkeleton ? (
            <PartyFactsSkeleton cells={["full", "full", "full", "full"]} />
          ) : provider ? (
            <div className="grid grid-cols-2 gap-3 text-xs">
              <PartyFact label={t("partyName")} className="col-span-2">
                {provider.name}
              </PartyFact>
              <PartyFact
                label={t("providerPhoneLabel")}
                ltr
                className="col-span-2"
              >
                {provider.phone ? (
                  <a
                    href={`tel:${provider.phone}`}
                    className="inline-flex min-h-11 items-center text-primary"
                  >
                    {localizeDigits(provider.phone)}
                  </a>
                ) : (
                  "—"
                )}
              </PartyFact>
              <PartyFact
                label={t("providerDescriptionLabel")}
                className="col-span-2"
              >
                {provider.description || "—"}
              </PartyFact>
              {canWrite ? (
                <div className="col-span-2 rounded-lg bg-muted/40 [&>button]:h-auto [&>button]:min-h-11 [&>button]:whitespace-normal [&>button]:p-2.5">
                  <Button
                    ref={statusTriggerRef}
                    type="button"
                    variant="ghost"
                    size="touch"
                    onClick={() => setStatusSheetOpen(true)}
                    className="w-full justify-between gap-2"
                  >
                    <span className="min-w-0 text-start">
                      <span className="block text-xs font-normal text-muted-foreground">
                        {t("status")}
                      </span>
                      <span className="mt-1 inline-flex">
                        <ToneBadge
                          tone={provider.isActive ? "success" : "neutral"}
                        >
                          {provider.isActive ? t("active") : t("inactive")}
                        </ToneBadge>
                      </span>
                    </span>
                    <Icon
                      name="chevron"
                      className="size-4 shrink-0 text-muted-foreground rtl:-scale-x-100"
                    />
                  </Button>
                </div>
              ) : (
                <PartyFact label={t("status")} className="col-span-2">
                  {provider.isActive ? t("active") : t("inactive")}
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

          {provider &&
            summary &&
            (partySummaryView(summary).hasTransactions ? (
              <Link
                href={`/finance/transactions?provider=${encodeURIComponent(provider.id)}`}
                className={cn(buttonVariants(), "w-full min-h-11")}
              >
                {t("viewProviderTransactions")}
              </Link>
            ) : (
              <p className="m-0 text-center text-xs text-muted-foreground">
                {t("noProviderTransactions")}
              </p>
            ))}

          {provider && (
            <CounterpartyChequeLinks
              partyId={provider.id}
              partyName={provider.name}
              onNavigate={handleClose}
            />
          )}

          {canWrite && provider && (
            <ProviderStatusSheet
              open={statusSheetOpen}
              provider={provider}
              pending={update.isPending}
              unpaidCount={openUnpaidCount}
              remainingToman={openRemainingToman}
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
