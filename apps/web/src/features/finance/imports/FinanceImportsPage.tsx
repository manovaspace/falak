"use client";

import type { ImportBatch, ImportBatchResult } from "@falak/core/api/generated";
import {
  Alert,
  AlertDescription,
  EmptyState,
  RowList,
  Skeleton,
} from "@manovaspace/ui";
import { useDelayedLoading } from "@manovaspace/ui/loading";
import { useMemo, useState } from "react";
import AdaptiveEntityTable from "../../../components/AdaptiveEntityTable";
import Icon from "../../../components/Icon";
import { InlineLoadError } from "../../../components/InlineLoadError";
import { SKELETON_DELAY_MS } from "../../../components/loading/min-skeleton";
import { AppListPage } from "../../../components/page/AppListPage";
import { useI18n } from "../../../lib/i18n";
import { useCan } from "../../../shared/capabilities";
import { apiErrorMessageKey } from "../../../shared/errors";
import { usePrefetch } from "../../../shared/use-prefetch";
import {
  importBatchDetailQueryOptions,
  useImportBatches,
} from "../api/imports";
import { useMoneyAccounts } from "../api/money-accounts";
import { ImportBatchDetailSheet } from "./ImportBatchDetailSheet";
import {
  ImportBatchCardRow,
  ImportBatchTableHeader,
  ImportBatchTableRow,
} from "./ImportBatchListRows";
import { UploadBankStatementSheet } from "./UploadBankStatementSheet";

export default function FinanceImportsPage() {
  const { t, localizeDigits } = useI18n();
  const can = useCan();
  const canRead = can("imports.read");
  const canReview = can("imports.review");
  const canReadAccounts = can("finance.accounts.read");
  const prefetchQuery = usePrefetch();

  const [search, setSearch] = useState("");
  const [uploadOpen, setUploadOpen] = useState(false);
  const [selectedBatchId, setSelectedBatchId] = useState<string | null>(null);
  const [uploadNotice, setUploadNotice] = useState<string | null>(null);

  const batchesQuery = useImportBatches();
  const accountsQuery = useMoneyAccounts({
    includeInactive: true,
    enabled: canRead && canReadAccounts,
  });

  const accountNames = useMemo(() => {
    const map = new Map<string, string>();
    for (const account of accountsQuery.data ?? []) {
      map.set(account.id, account.label);
    }
    return map;
  }, [accountsQuery.data]);

  const allBatches = useMemo(
    () => batchesQuery.data?.items ?? [],
    [batchesQuery.data?.items],
  );

  const filteredBatches = useMemo(() => {
    const q = search.trim().toLowerCase();
    if (!q) return allBatches;
    return allBatches.filter((batch) => {
      const accountName = batch.account_id
        ? (accountNames.get(batch.account_id) ?? batch.account_id)
        : "";
      return (
        accountName.toLowerCase().includes(q) ||
        batch.source_key.toLowerCase().includes(q) ||
        batch.period_start.toLowerCase().includes(q) ||
        batch.period_end.toLowerCase().includes(q) ||
        batch.status.toLowerCase().includes(q)
      );
    });
  }, [allBatches, accountNames, search]);

  const loading = batchesQuery.isLoading && allBatches.length === 0;
  const showSkeleton = useDelayedLoading(loading, SKELETON_DELAY_MS);

  const selectedBatch: ImportBatch | undefined = useMemo(
    () => allBatches.find((b) => b.id === selectedBatchId),
    [allBatches, selectedBatchId],
  );

  function resolveAccountName(batch: ImportBatch | undefined): string {
    if (!batch?.account_id) return t("financeImportsAccountLabel");
    return accountNames.get(batch.account_id) ?? batch.account_id;
  }

  function handleImported(result: ImportBatchResult) {
    setUploadOpen(false);
    setSelectedBatchId(result.batch.id);
    if (result.replayed) {
      setUploadNotice(t("financeImportsUploadReplayed"));
    } else {
      setUploadNotice(
        t("financeImportsUploadSuccess")
          .replace("{created}", localizeDigits(String(result.created_count)))
          .replace(
            "{seen}",
            localizeDigits(String(result.already_seen_external_ids.length)),
          ),
      );
    }
  }

  if (!canRead) {
    return (
      <div className="mx-auto w-full max-w-6xl py-6">
        <EmptyState
          title={t("financeImportsNoPermissionTitle")}
          description={t("financeImportsNoPermissionHint")}
        />
      </div>
    );
  }

  return (
    <AppListPage
      title={t("financeImportsTitle")}
      addAction={
        canReview
          ? {
              label: t("financeImportsUploadAction"),
              icon: <Icon name="plus" className="size-4" />,
              onClick: () => setUploadOpen(true),
            }
          : undefined
      }
      search={{
        id: "finance-imports-search",
        value: search,
        onValueChange: setSearch,
        placeholder: t("financeImportsSearchPlaceholder").replace(
          "{count}",
          localizeDigits(String(allBatches.length)),
        ),
      }}
    >
      {uploadNotice ? (
        <Alert className="mb-4">
          <AlertDescription>{uploadNotice}</AlertDescription>
        </Alert>
      ) : null}

      {batchesQuery.isError ? (
        <InlineLoadError
          message={t(apiErrorMessageKey(batchesQuery.error))}
          onRetry={() => void batchesQuery.refetch()}
        />
      ) : showSkeleton ? (
        <div className="space-y-3">
          <Skeleton className="w-full" />
          <Skeleton className="w-full" />
          <Skeleton className="w-full" />
        </div>
      ) : loading ? null : filteredBatches.length === 0 ? (
        <EmptyState
          title={t("financeImportsEmptyTitle")}
          description={t("financeImportsEmptyHint")}
        />
      ) : (
        <AdaptiveEntityTable
          colSpan={4}
          state={{
            isLoading: false,
            isError: false,
            isEmpty: false,
            loadErrorMessage: "",
            emptyMessage: t("financeImportsEmptyTitle"),
          }}
          mobile={
            <RowList>
              {filteredBatches.map((batch) => (
                <ImportBatchCardRow
                  key={batch.id}
                  batch={batch}
                  accountName={resolveAccountName(batch)}
                  onOpen={() => setSelectedBatchId(batch.id)}
                  onPrefetch={() =>
                    prefetchQuery(importBatchDetailQueryOptions(batch.id))
                  }
                />
              ))}
            </RowList>
          }
          header={<ImportBatchTableHeader />}
        >
          {filteredBatches.map((batch) => (
            <ImportBatchTableRow
              key={batch.id}
              batch={batch}
              accountName={resolveAccountName(batch)}
              onOpen={() => setSelectedBatchId(batch.id)}
              onPrefetch={() =>
                prefetchQuery(importBatchDetailQueryOptions(batch.id))
              }
            />
          ))}
        </AdaptiveEntityTable>
      )}

      <UploadBankStatementSheet
        open={uploadOpen}
        accounts={accountsQuery.data ?? []}
        onClose={() => setUploadOpen(false)}
        onImported={handleImported}
      />

      <ImportBatchDetailSheet
        batchId={selectedBatchId}
        initialBatch={selectedBatch}
        accountName={resolveAccountName(selectedBatch)}
        onClose={() => setSelectedBatchId(null)}
      />
    </AppListPage>
  );
}
