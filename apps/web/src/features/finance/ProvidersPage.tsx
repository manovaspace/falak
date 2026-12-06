"use client";

import { Badge, Button, EmptyState, Row, RowList } from "@manovaspace/ui";
import { useMinimumVisible } from "@manovaspace/ui/loading";
import { useQueryClient } from "@tanstack/react-query";
import { type ReactNode, useCallback, useMemo, useState } from "react";
import Icon from "../../components/Icon";
import { InlineLoadError } from "../../components/InlineLoadError";
import { MIN_SKELETON_MS } from "../../components/loading/min-skeleton";
import { AppListPage } from "../../components/page/AppListPage";
import ResponsiveSheet from "../../components/Sheet";
import { usePermissions } from "../../lib/auth";
import { useI18n } from "../../lib/i18n";
import {
  providerDetailQueryOptions,
  useCreateProvider,
  useProviders,
} from "./api/providers";
import { PartyFormFooter, ProviderForm } from "./expenses/ExpensePartyForms";
import type { ProviderInput } from "./model/providers";
import { PartyRowsSkeleton } from "./PartyRows";
import { usePartyListControls } from "./PartyToolbar";
import { ProviderDetailSheet } from "./ProviderDetailSheet";
import { filterPartyRowsByStatus } from "./party-list-url";
import { usePartyListState } from "./use-party-list-state";

const CREATE_FORM_ID = "provider-create-form";

/** Providers: searchable list, status filter, detail sheet and create sheet. */
export default function ProvidersPage() {
  const { t, localizeDigits } = useI18n();
  const permissions = usePermissions();
  const canWrite = permissions.has("finance.entries.write");
  const queryClient = useQueryClient();
  const state = usePartyListState();
  const { setOpenId } = state;
  // Always requested with inactive rows; the status filter is applied here.
  const list = useProviders({ q: state.q, includeInactive: true });
  const all = useMemo(() => list.data ?? [], [list.data]);
  const rows = useMemo(
    () => filterPartyRowsByStatus(all, state.status),
    [all, state.status],
  );
  const loading = list.isPending;
  // The skeleton is the only content while it is held, so rows never sit beside it.
  const showSkeleton = useMinimumVisible(loading, MIN_SKELETON_MS) || loading;
  const openRow = all.find((row) => row.id === state.openId);
  const [createOpen, setCreateOpen] = useState(false);
  const create = useCreateProvider();
  const [createCanSave, setCreateCanSave] = useState(false);

  // Warms the detail the row is about to open, with the same key the sheet reads.
  const prefetch = useCallback(
    (id: string) => {
      void queryClient.prefetchQuery(providerDetailQueryOptions(id));
    },
    [queryClient],
  );

  const onMissing = useCallback(() => setOpenId(null), [setOpenId]);
  const closeOpen = useCallback(() => setOpenId(null), [setOpenId]);
  const openCreate = () => setCreateOpen(true);
  const closeCreate = () => setCreateOpen(false);

  const submitCreate = async (input: ProviderInput) => {
    const created = await create.mutateAsync(input);
    setCreateOpen(false);
    setOpenId(created.id);
  };

  const listControls = usePartyListControls({
    id: "providers",
    placeholder: loading
      ? t("searchProviders")
      : t("searchProvidersCount").replace(
          "{n}",
          localizeDigits(String(rows.length)),
        ),
    searchInput: state.searchInput,
    onSearchChange: state.setSearchInput,
    status: state.status,
    onStatusChange: state.setStatus,
    resultCount: loading ? undefined : rows.length,
  });

  let body: ReactNode;
  if (showSkeleton) {
    body = <PartyRowsSkeleton />;
  } else if (list.isError) {
    body = (
      <InlineLoadError
        message={t("partyLoadFailed")}
        onRetry={() => void list.refetch()}
      />
    );
  } else if (rows.length === 0) {
    body =
      all.length === 0 && !state.hasFilters ? (
        <EmptyState
          title={t("providersEmpty")}
          action={
            canWrite ? (
              <Button
                type="button"
                variant="outline"
                className="min-h-11"
                onClick={openCreate}
              >
                {t("addProvider")}
              </Button>
            ) : undefined
          }
        />
      ) : (
        <EmptyState
          title={t("providerNoMatch")}
          action={
            <Button
              type="button"
              variant="outline"
              className="min-h-11"
              onClick={state.clearFilters}
            >
              {t("clearAllFilters")}
            </Button>
          }
        />
      );
  } else {
    body = (
      <RowList variant="flush">
        {rows.map((row) => (
          <Row
            key={row.id}
            data-row-id={row.id}
            chevron
            onPress={() => setOpenId(row.id)}
            onPointerEnter={(event) => {
              if (event.pointerType === "mouse") prefetch(row.id);
            }}
            onPointerDown={() => prefetch(row.id)}
          >
            <div className="flex w-full min-w-0 flex-col gap-1 py-3 text-start">
              <div className="flex min-w-0 flex-wrap items-center gap-2">
                <span className="min-w-0 break-words text-sm font-semibold text-foreground">
                  {row.name}
                </span>
                {!row.isActive && (
                  <Badge variant="secondary" className="text-xs">
                    {t("inactive")}
                  </Badge>
                )}
              </div>
              {(row.phone || row.description) && (
                <div className="flex min-w-0 items-center gap-x-2 text-xs text-muted-foreground">
                  {row.phone && (
                    <span dir="ltr" className="shrink-0 tabular-nums">
                      {localizeDigits(row.phone)}
                    </span>
                  )}
                  {row.phone && row.description && (
                    <span aria-hidden="true">·</span>
                  )}
                  {row.description && (
                    <span className="min-w-0 truncate">{row.description}</span>
                  )}
                </div>
              )}
            </div>
          </Row>
        ))}
      </RowList>
    );
  }

  return (
    <>
      <AppListPage
        aria-label={t("providers")}
        addAction={
          canWrite
            ? {
                label: t("addProvider"),
                icon: <Icon name="plus" className="size-5 shrink-0" />,
                onClick: openCreate,
              }
            : undefined
        }
        {...listControls}
      >
        {body}
      </AppListPage>

      <ProviderDetailSheet
        providerId={state.openId}
        row={openRow}
        canWrite={canWrite}
        onClose={closeOpen}
        onMissing={onMissing}
      />

      <ResponsiveSheet
        variant="full"
        title={t("newProvider")}
        open={createOpen}
        onClose={closeCreate}
        footer={
          <PartyFormFooter
            formId={CREATE_FORM_ID}
            submitLabel={t("save")}
            disabled={!createCanSave || create.isPending}
            onCancel={closeCreate}
          />
        }
      >
        <ProviderForm
          formId={CREATE_FORM_ID}
          idPrefix="provider-create"
          pending={create.isPending}
          onCanSaveChange={setCreateCanSave}
          onSubmit={submitCreate}
        />
      </ResponsiveSheet>
    </>
  );
}
