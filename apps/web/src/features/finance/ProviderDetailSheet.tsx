"use client";

import { OpsApiError } from "@falak/core";
import { buttonVariants, cn } from "@manovaspace/ui";
import { useMinimumVisible } from "@manovaspace/ui/loading";
import Link from "next/link";
import { useEffect, useState } from "react";
import Icon from "../../components/Icon";
import { InlineLoadError } from "../../components/InlineLoadError";
import { MIN_SKELETON_MS } from "../../components/loading/min-skeleton";
import ResponsiveSheet from "../../components/Sheet";
import { IconButton } from "../../components/ui";
import { useI18n } from "../../lib/i18n";
import { useSavedNotice } from "../../shared/saved-notice";
import { useProviderDetail, useUpdateProvider } from "./api/providers";
import { PartyFormFooter, ProviderForm } from "./expenses/ExpensePartyForms";
import type { Provider, ProviderInput } from "./model/providers";
import { PartyFact } from "./PartyFact";
import { PartyFactsSkeleton } from "./PartyFactsSkeleton";
import { PartyStatusToggle } from "./PartyStatusToggle";
import { PartySummaryCards } from "./PartySummaryCards";
import { type PartyDetailView, showsPartyEditPen } from "./party-detail-view";
import { providerPatch } from "./party-patch";
import { partySummaryView } from "./party-summary";

const EDIT_FORM_ID = "provider-edit-form";

/**
 * Detail of one provider in a full sheet: summary, facts, the expenses that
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
  const { t, localizeDigits } = useI18n();
  const detail = useProviderDetail(providerId ?? "", providerId !== null);
  const update = useUpdateProvider();
  const saved = useSavedNotice();
  const [view, setView] = useState<PartyDetailView>({ kind: "detail" });
  const [toggleFailed, setToggleFailed] = useState(false);
  const [editCanSave, setEditCanSave] = useState(false);

  const provider: Provider | undefined = detail.data ?? row;
  const summary = detail.data?.summary;
  const summaryPending = providerId !== null && detail.isPending;
  // Deep link before the list loaded: no row yet, so the facts wait for the detail.
  const factsPending =
    provider === undefined && providerId !== null && detail.isPending;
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

  const save = async (input: ProviderInput) => {
    if (!provider) return;
    const patch = providerPatch(provider, input);
    if (Object.keys(patch).length === 0) {
      setView({ kind: "detail" });
      return;
    }
    await update.mutateAsync({ id: provider.id, patch });
    setView({ kind: "detail" });
    saved.show(t("expenseSavedNotice"));
  };

  const toggle = (isActive: boolean) => {
    if (!provider) return;
    setToggleFailed(false);
    update
      .mutateAsync({ id: provider.id, patch: { isActive } })
      .catch(() => setToggleFailed(true));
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

          <PartySummaryCards
            summary={summary}
            pending={summaryPending}
            failed={detail.isError}
            onRetry={() => void detail.refetch()}
          />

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
              <PartyFact label={t("status")} className="col-span-2">
                {provider.isActive ? t("active") : t("inactive")}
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

          {provider &&
            summary &&
            (partySummaryView(summary).hasExpenses ? (
              <Link
                href={`/finance/expenses?provider=${encodeURIComponent(provider.id)}`}
                className={cn(buttonVariants(), "w-full min-h-11")}
              >
                {t("viewProviderExpenses")}
              </Link>
            ) : (
              <p className="m-0 text-center text-xs text-muted-foreground">
                {t("noProviderExpenses")}
              </p>
            ))}

          {canWrite && provider && (
            <>
              <PartyStatusToggle
                isActive={provider.isActive}
                pending={update.isPending}
                deactivateLabel={t("deactivateProvider")}
                activateLabel={t("activateProvider")}
                deactivateBody={t("deactivateProviderBody")}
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
