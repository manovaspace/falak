"use client";

import type { ReceiptLink } from "@falak/core/api/generated";
import {
  Alert,
  AlertDescription,
  Button,
  Row,
  RowList,
  SearchInput,
  Skeleton,
} from "@manovaspace/ui";
import { useEffect, useMemo, useState } from "react";
import { InlineLoadError } from "../../../components/InlineLoadError";
import ResponsiveSheet from "../../../components/Sheet";
import { useI18n } from "../../../lib/i18n";
import { apiErrorMessageKey } from "../../../shared/errors";
import { formatDateTime } from "../../../shared/format-date";
import { useLinkReceipts, useUnbilledReceipts } from "../api/entries";
import {
  filterMatchingUnbilledReceipts,
  MAX_RECEIPT_LINK_BATCH,
} from "../model/purchase-linking";

export type UnbilledReceiptsPickerSheetProps = {
  open: boolean;
  onClose: () => void;
  entryId: string;
  lineId: string;
  itemId: string;
  activeLinks: readonly ReceiptLink[];
  canBrowseUnbilled: boolean;
  resolveSiteName: (siteId: string) => string;
};

/**
 * Multi-select bottom sheet for linking unbilled inventory receipts
 * (`GET /api/v1/unbilled-receipts`) to a posted non-void `out` bill line.
 */
export function UnbilledReceiptsPickerSheet({
  open,
  onClose,
  entryId,
  lineId,
  itemId,
  activeLinks,
  canBrowseUnbilled,
  resolveSiteName,
}: UnbilledReceiptsPickerSheetProps) {
  const { locale, t, localizeDigits } = useI18n();
  const [query, setQuery] = useState("");
  const [selectedIds, setSelectedIds] = useState<string[]>([]);
  const [submitError, setSubmitError] = useState<string | null>(null);

  useEffect(() => {
    if (!open) return;
    setQuery("");
    setSelectedIds([]);
    setSubmitError(null);
  }, [open]);

  const unbilledQuery = useUnbilledReceipts(
    { limit: 200 },
    open && canBrowseUnbilled,
  );
  const linkMutation = useLinkReceipts();

  const matching = useMemo(
    () =>
      filterMatchingUnbilledReceipts(
        unbilledQuery.data?.items ?? [],
        itemId,
        activeLinks,
        query,
        resolveSiteName,
      ),
    [unbilledQuery.data, itemId, activeLinks, query, resolveSiteName],
  );

  function toggleBatch(batchId: string) {
    setSubmitError(null);
    setSelectedIds((prev) => {
      if (prev.includes(batchId)) {
        return prev.filter((id) => id !== batchId);
      }
      if (prev.length >= MAX_RECEIPT_LINK_BATCH) {
        setSubmitError(t("purchaseUnbilledLimitHint"));
        return prev;
      }
      return [...prev, batchId];
    });
  }

  async function handleConfirm() {
    if (selectedIds.length === 0) return;
    setSubmitError(null);
    try {
      await linkMutation.mutateAsync({
        entryId,
        lineId,
        batchIds: selectedIds,
      });
      onClose();
    } catch (failure) {
      setSubmitError(t(apiErrorMessageKey(failure)));
    }
  }

  return (
    <ResponsiveSheet
      variant="bottom"
      pinned
      lockHeight
      lockReady={!unbilledQuery.isPending || matching.length > 0}
      open={open}
      onClose={onClose}
      title={t("purchaseUnbilledPickerTitle")}
      stickySubheader={
        <SearchInput
          className="w-full"
          value={query}
          onChange={(event) => setQuery(event.target.value)}
          placeholder={t("purchaseUnbilledSearchPlaceholder")}
        />
      }
      footer={
        <>
          <Button
            type="button"
            variant="secondary"
            size="touch"
            onClick={onClose}
            disabled={linkMutation.isPending}
          >
            {t("cancel")}
          </Button>
          <Button
            type="button"
            size="touch"
            disabled={selectedIds.length === 0 || linkMutation.isPending}
            onClick={() => void handleConfirm()}
          >
            {t("purchaseUnbilledConfirm").replace(
              "{n}",
              localizeDigits(String(selectedIds.length)),
            )}
          </Button>
        </>
      }
    >
      <div className="space-y-3">
        {submitError && (
          <Alert variant="destructive" role="alert">
            <AlertDescription>{submitError}</AlertDescription>
          </Alert>
        )}

        {unbilledQuery.isPending ? (
          <div className="space-y-2" aria-busy="true">
            <div className="flex h-14 w-full">
              <Skeleton className="w-full" />
            </div>
            <div className="flex h-14 w-full">
              <Skeleton className="w-full" />
            </div>
          </div>
        ) : unbilledQuery.isError ? (
          <InlineLoadError
            message={t("purchaseUnbilledLoadFailed")}
            onRetry={() => void unbilledQuery.refetch()}
          />
        ) : matching.length === 0 ? (
          <div className="flex flex-col items-center gap-2 py-6">
            <p className="m-0 text-center text-sm text-muted-foreground">
              {t("purchaseUnbilledEmpty")}
            </p>
            {query.trim().length > 0 && (
              <Button
                type="button"
                variant="outline"
                size="touch"
                onClick={() => setQuery("")}
              >
                {t("clearSearch")}
              </Button>
            )}
          </div>
        ) : (
          <RowList variant="inset">
            {matching.map(({ receipt, matchingQuantity }) => {
              const siteName = resolveSiteName(receipt.site_id);
              const title =
                receipt.supplier_name?.trim() || t("purchaseUnknownSupplier");
              const subtitle = [
                siteName,
                formatDateTime(receipt.received_at, locale),
                t("purchaseUnbilledMatchedQty").replace(
                  "{n}",
                  localizeDigits(String(matchingQuantity)),
                ),
              ]
                .filter(Boolean)
                .join(" · ");
              return (
                <Row
                  key={receipt.id}
                  pressed={selectedIds.includes(receipt.id)}
                  onPress={() => toggleBatch(receipt.id)}
                >
                  <span className="block min-h-11 min-w-0 py-1.5">
                    <span className="block truncate text-sm font-semibold text-foreground">
                      {title}
                    </span>
                    <span className="block truncate text-xs text-muted-foreground tabular-nums">
                      {subtitle}
                    </span>
                  </span>
                </Row>
              );
            })}
          </RowList>
        )}
      </div>
    </ResponsiveSheet>
  );
}
