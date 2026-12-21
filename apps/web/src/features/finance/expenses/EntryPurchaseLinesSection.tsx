"use client";

import type { ExpenseLine, ReceiveAllocation } from "@falak/core/api/generated";
import {
  Alert,
  AlertDescription,
  Badge,
  Button,
  ConfirmDialog,
  Skeleton,
} from "@manovaspace/ui";
import { useMemo, useState } from "react";
import Icon from "../../../components/Icon";
import { InlineLoadError } from "../../../components/InlineLoadError";
import { PriceValue } from "../../../components/PriceValue";
import { useModules } from "../../../lib/auth";
import { useI18n } from "../../../lib/i18n";
import type { Expense } from "../../../lib/store";
import { useCan } from "../../../shared/capabilities";
import { apiErrorMessageKey } from "../../../shared/errors";
import { formatDateTime } from "../../../shared/format-date";
import { useNames } from "../../inventory";
import { useSiteOptions } from "../../org";
import { useReceiptLinks, useUnlinkReceipt } from "../api/entries";
import {
  canBrowseUnbilledReceipts,
  canCorrectLineAllocations,
  canReadLineReceiptLinks,
  canWritePurchaseLinks,
  receiveAllocationErrorMessageKey,
  receiveAllocationStatusKey,
  shortUuidLabel,
} from "../model/purchase-linking";
import { CorrectReceiveAllocationsSheet } from "./CorrectReceiveAllocationsSheet";
import { UnbilledReceiptsPickerSheet } from "./UnbilledReceiptsPickerSheet";

const ALLOC_BADGE_VARIANT: Record<
  NonNullable<ReceiveAllocation["status"]>,
  "secondary" | "default" | "destructive"
> = {
  pending: "secondary",
  recorded: "default",
  failed: "destructive",
};

/**
 * Renders bill lines in ExpenseDetailView with:
 * - Bill-first receive allocations (status badges + correction sheet when all failed)
 * - Receive-first active receipt links, unlink confirmation, and unbilled receipts picker
 */
export function EntryPurchaseLinesSection({ expense }: { expense: Expense }) {
  const { locale, t, localizeDigits } = useI18n();
  const can = useCan();
  const modules = useModules();
  const inventoryEnabled = modules.has("inventory");
  const canReadCatalog = can("inventory.catalog.read");
  const { sites } = useSiteOptions(can("structure.sites.read"));
  const lines = expense.lines ?? [];

  const [correctingLine, setCorrectingLine] = useState<ExpenseLine | null>(
    null,
  );

  const nameRefs = useMemo(() => {
    const itemIds: string[] = [];
    const locationIds: string[] = [];
    for (const line of lines) {
      if (line.item_id) itemIds.push(line.item_id);
      for (const alloc of line.receive_allocations ?? []) {
        locationIds.push(alloc.location_id);
      }
    }
    return { itemIds, locationIds };
  }, [lines]);

  const names = useNames(nameRefs, inventoryEnabled && canReadCatalog);

  if (lines.length === 0) return null;

  function resolveItemName(
    itemId: string | null | undefined,
  ): string | undefined {
    if (!itemId) return undefined;
    const item = names.item(itemId);
    if (!item) return undefined;
    return locale === "fa" ? item.name.fa : item.name.en;
  }

  function resolveLocationName(locationId: string): string | undefined {
    const loc = names.location(locationId);
    if (!loc) return undefined;
    return locale === "fa" ? loc.name.fa : loc.name.en;
  }

  function resolveSiteName(siteId: string): string {
    return sites.find((s) => s.id === siteId)?.name ?? "";
  }

  return (
    <section className="space-y-2.5">
      <h3 className="m-0 text-xs font-semibold text-muted-foreground">
        {t("expenseFieldLines")}
      </h3>

      <div className="space-y-2.5">
        {lines.map((line) => {
          const itemLabel = resolveItemName(line.item_id);
          const allocations = line.receive_allocations ?? [];
          const canCorrect = canCorrectLineAllocations(
            can,
            expense,
            line,
            inventoryEnabled,
          );
          const showReceiptLinks = canReadLineReceiptLinks(can, expense, line);

          return (
            <div
              key={line.id}
              className="space-y-2.5 rounded-xl border border-border bg-muted/20 p-3"
            >
              <div className="flex flex-wrap items-start justify-between gap-2">
                <div className="min-w-0 space-y-0.5">
                  <p className="m-0 text-sm font-semibold text-foreground">
                    {line.description || itemLabel || "—"}
                  </p>
                  {itemLabel && itemLabel !== line.description && (
                    <p className="m-0 text-xs text-muted-foreground">
                      {itemLabel}
                    </p>
                  )}
                </div>
                <div className="text-end text-xs tabular-nums">
                  <p className="m-0 font-semibold text-foreground">
                    <PriceValue amount={line.total_price} locale={locale} />{" "}
                    <span className="font-normal text-muted-foreground">
                      {t("toman")}
                    </span>
                  </p>
                  <p className="m-0 text-muted-foreground">
                    {localizeDigits(String(line.quantity))}
                    {"supplier_unit" in line &&
                    typeof line.supplier_unit === "string" &&
                    line.supplier_unit
                      ? ` ${line.supplier_unit}`
                      : ""}{" "}
                    × <PriceValue amount={line.unit_price} locale={locale} />
                  </p>
                </div>
              </div>

              {allocations.length > 0 && (
                <div className="space-y-2 border-t border-border pt-2">
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <span className="text-xs font-medium text-muted-foreground">
                      {t("purchaseAllocationsTitle")}
                    </span>
                    {canCorrect && (
                      <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        onClick={() => setCorrectingLine(line)}
                        className="gap-1.5"
                      >
                        <Icon name="edit" className="size-3.5" />
                        <span>{t("purchaseAllocCorrectAction")}</span>
                      </Button>
                    )}
                  </div>

                  <div className="space-y-1.5">
                    {allocations.map((alloc, index) => {
                      const status = alloc.status ?? "pending";
                      const locationLabel =
                        resolveLocationName(alloc.location_id) ??
                        shortUuidLabel(alloc.location_id);
                      return (
                        <div
                          key={`${line.id}-alloc-${alloc.index ?? index}`}
                          className="space-y-1 rounded-lg bg-card px-2.5 py-2 text-xs border border-border"
                        >
                          <div className="flex flex-wrap items-center justify-between gap-2">
                            <span className="font-medium text-foreground">
                              {locationLabel} ·{" "}
                              <span className="tabular-nums">
                                {localizeDigits(String(alloc.quantity))}
                              </span>
                            </span>
                            <Badge variant={ALLOC_BADGE_VARIANT[status]}>
                              {t(receiveAllocationStatusKey(status))}
                            </Badge>
                          </div>
                          {status === "recorded" &&
                            alloc.received_quantity !== undefined && (
                              <p className="m-0 text-xs text-muted-foreground tabular-nums">
                                {t("purchaseAllocReceivedQty").replace(
                                  "{n}",
                                  localizeDigits(
                                    String(alloc.received_quantity),
                                  ),
                                )}
                              </p>
                            )}
                          {status === "failed" && (
                            <p className="m-0 text-xs text-destructive">
                              {t(
                                receiveAllocationErrorMessageKey(
                                  alloc.error_code,
                                ),
                              )}
                            </p>
                          )}
                        </div>
                      );
                    })}
                  </div>
                </div>
              )}

              {showReceiptLinks && line.item_id && (
                <LineReceiptLinksBlock
                  expense={expense}
                  lineId={line.id}
                  itemId={line.item_id}
                  resolveSiteName={resolveSiteName}
                />
              )}
            </div>
          );
        })}
      </div>

      <CorrectReceiveAllocationsSheet
        open={correctingLine !== null}
        onClose={() => setCorrectingLine(null)}
        entryId={expense.id}
        line={correctingLine}
        canReadCatalog={canReadCatalog}
        resolveLocationName={resolveLocationName}
      />
    </section>
  );
}

function LineReceiptLinksBlock({
  expense,
  lineId,
  itemId,
  resolveSiteName,
}: {
  expense: Expense;
  lineId: string;
  itemId: string;
  resolveSiteName: (siteId: string) => string;
}) {
  const { locale, t } = useI18n();
  const can = useCan();
  const canBrowseUnbilled = canBrowseUnbilledReceipts(can);
  const canWriteLinks = canWritePurchaseLinks(can, expense);
  const linksQuery = useReceiptLinks(expense.id, lineId, true);
  const unlinkMutation = useUnlinkReceipt();
  const [pickerOpen, setPickerOpen] = useState(false);
  const [pendingUnlinkBatchId, setPendingUnlinkBatchId] = useState<
    string | null
  >(null);
  const [unlinkError, setUnlinkError] = useState<string | null>(null);

  const links = linksQuery.data?.links ?? [];

  async function confirmUnlink() {
    if (!pendingUnlinkBatchId) return;
    setUnlinkError(null);
    const batchId = pendingUnlinkBatchId;
    setPendingUnlinkBatchId(null);
    try {
      await unlinkMutation.mutateAsync({
        entryId: expense.id,
        lineId,
        batchId,
      });
    } catch (failure) {
      setUnlinkError(t(apiErrorMessageKey(failure)));
    }
  }

  return (
    <div className="space-y-2 border-t border-border pt-2">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <span className="text-xs font-medium text-muted-foreground">
          {t("purchaseReceiptLinksTitle")}
        </span>
        {canBrowseUnbilled && canWriteLinks && (
          <Button
            type="button"
            variant="outline"
            size="sm"
            onClick={() => {
              setUnlinkError(null);
              setPickerOpen(true);
            }}
            className="gap-1.5"
          >
            <Icon name="receipt" className="size-3.5" />
            <span>{t("purchaseLinkReceiptsAction")}</span>
          </Button>
        )}
      </div>

      {unlinkError && (
        <Alert variant="destructive" role="alert">
          <AlertDescription>{unlinkError}</AlertDescription>
        </Alert>
      )}

      {linksQuery.isPending ? (
        <div className="flex h-10 w-full">
          <Skeleton className="w-full" />
        </div>
      ) : linksQuery.isError ? (
        <InlineLoadError
          message={t("purchaseReceiptLinksLoadFailed")}
          onRetry={() => void linksQuery.refetch()}
        />
      ) : links.length === 0 ? (
        <p className="m-0 text-xs text-muted-foreground">
          {t("purchaseNoReceiptLinks")}
        </p>
      ) : (
        <div className="space-y-1.5">
          {links.map((link) => {
            const label =
              link.summary?.accessible !== false && link.summary?.label
                ? link.summary.label
                : shortUuidLabel(link.batch_id);
            return (
              <div
                key={link.id}
                className="flex flex-wrap items-center justify-between gap-2 rounded-lg bg-card px-2.5 py-2 text-xs border border-border"
              >
                <div className="min-w-0">
                  <p className="m-0 truncate font-medium text-foreground">
                    {label}
                  </p>
                  <p className="m-0 text-muted-foreground tabular-nums">
                    {formatDateTime(link.created_at, locale)}
                  </p>
                </div>
                {canWriteLinks && (
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    disabled={unlinkMutation.isPending}
                    onClick={() => {
                      setUnlinkError(null);
                      setPendingUnlinkBatchId(link.batch_id);
                    }}
                  >
                    {t("purchaseUnlinkReceiptAction")}
                  </Button>
                )}
              </div>
            );
          })}
        </div>
      )}

      <UnbilledReceiptsPickerSheet
        open={pickerOpen}
        onClose={() => setPickerOpen(false)}
        entryId={expense.id}
        lineId={lineId}
        itemId={itemId}
        activeLinks={links}
        canBrowseUnbilled={canBrowseUnbilled}
        resolveSiteName={resolveSiteName}
      />

      <ConfirmDialog
        open={pendingUnlinkBatchId !== null}
        onOpenChange={(nextOpen) => {
          if (!nextOpen) setPendingUnlinkBatchId(null);
        }}
        title={t("purchaseUnlinkConfirmTitle")}
        description={t("purchaseUnlinkConfirmBody")}
        cancelLabel={t("cancel")}
        confirmLabel={t("purchaseUnlinkConfirmAction")}
        variant="destructive"
        onConfirm={() => void confirmUnlink()}
      />
    </div>
  );
}
