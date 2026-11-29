"use client";

import { Badge, Button, EmptyState, Row, RowList } from "@manovaspace/ui";
import { useMinimumVisible } from "@manovaspace/ui/loading";
import { useQueryClient } from "@tanstack/react-query";
import { type ReactNode, useCallback, useMemo, useState } from "react";
import { usePermissions } from "../../lib/auth";
import {
  accountRefEnding,
  type FinanceAccountInput,
  financeAccountDetailQueryOptions,
  useCreateFinanceAccount,
  useFinanceAccounts,
} from "../../lib/data/finance-accounts";
import { useI18n } from "../../lib/i18n";
import Icon from "../Icon";
import { InlineLoadError } from "../InlineLoadError";
import { MIN_SKELETON_MS } from "../loading/min-skeleton";
import { AppListPage } from "../page/AppListPage";
import ResponsiveSheet from "../Sheet";
import {
  FinanceAccountForm,
  PartyFormFooter,
} from "../wizards/ExpensePartyForms";
import { FinanceAccountDetailSheet } from "./FinanceAccountDetailSheet";
import { PartyRowsSkeleton } from "./PartyRows";
import { usePartyListControls } from "./PartyToolbar";
import { filterPartyRowsByStatus } from "./party-list-url";
import { usePartyListState } from "./use-party-list-state";

const CREATE_FORM_ID = "finance-account-create-form";

/** Finance accounts: searchable list, status filter, detail sheet and create sheet. */
export default function FinanceAccountsPage() {
  const { t, localizeDigits } = useI18n();
  const permissions = usePermissions();
  const canWrite = permissions.has("finance.entries.write");
  const queryClient = useQueryClient();
  const state = usePartyListState();
  const { setOpenId } = state;
  // Always requested with inactive rows; the status filter is applied here.
  const list = useFinanceAccounts({ q: state.q, includeInactive: true });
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
  const create = useCreateFinanceAccount();
  const [createCanSave, setCreateCanSave] = useState(false);

  // Warms the detail the row is about to open, with the same key the sheet reads.
  const prefetch = useCallback(
    (id: string) => {
      void queryClient.prefetchQuery(financeAccountDetailQueryOptions(id));
    },
    [queryClient],
  );

  const onMissing = useCallback(() => setOpenId(null), [setOpenId]);
  const closeOpen = useCallback(() => setOpenId(null), [setOpenId]);
  const openCreate = () => setCreateOpen(true);
  const closeCreate = () => setCreateOpen(false);

  const submitCreate = async (input: FinanceAccountInput) => {
    const created = await create.mutateAsync(input);
    setCreateOpen(false);
    setOpenId(created.id);
  };

  const listControls = usePartyListControls({
    id: "finance-accounts",
    placeholder: loading
      ? t("searchFinanceAccounts")
      : t("searchFinanceAccountsCount").replace(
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
          title={t("financeAccountsEmpty")}
          action={
            canWrite ? (
              <Button
                type="button"
                variant="outline"
                className="min-h-11"
                onClick={openCreate}
              >
                {t("addFinanceAccount")}
              </Button>
            ) : undefined
          }
        />
      ) : (
        <EmptyState
          title={t("financeAccountNoMatch")}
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
                  {row.holderName}
                </span>
                {!row.isActive && (
                  <Badge variant="secondary" className="text-xs">
                    {t("inactive")}
                  </Badge>
                )}
              </div>
              <div className="flex min-w-0 flex-wrap items-center gap-x-2 gap-y-0.5 text-xs text-muted-foreground">
                <span>{row.bankName}</span>
                {row.accountRef && (
                  <>
                    <span aria-hidden="true">·</span>
                    <span className="tabular-nums">
                      {t("accountEndingIn")}{" "}
                      {localizeDigits(accountRefEnding(row.accountRef))}
                    </span>
                  </>
                )}
              </div>
            </div>
          </Row>
        ))}
      </RowList>
    );
  }

  return (
    <>
      <AppListPage
        aria-label={t("financeAccounts")}
        addAction={
          canWrite
            ? {
                label: t("addFinanceAccount"),
                icon: <Icon name="plus" className="size-5 shrink-0" />,
                onClick: openCreate,
              }
            : undefined
        }
        {...listControls}
      >
        {body}
      </AppListPage>

      <FinanceAccountDetailSheet
        accountId={state.openId}
        row={openRow}
        canWrite={canWrite}
        onClose={closeOpen}
        onMissing={onMissing}
      />

      <ResponsiveSheet
        variant="full"
        title={t("newFinanceAccount")}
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
        <FinanceAccountForm
          formId={CREATE_FORM_ID}
          idPrefix="finance-account-create"
          pending={create.isPending}
          onCanSaveChange={setCreateCanSave}
          onSubmit={submitCreate}
        />
      </ResponsiveSheet>
    </>
  );
}
