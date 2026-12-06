"use client";

import { Badge, Button, EmptyState, Row, RowList } from "@manovaspace/ui";
import { useMinimumVisible } from "@manovaspace/ui/loading";
import { useQueryClient } from "@tanstack/react-query";
import { useSearchParams } from "next/navigation";
import {
  type ReactNode,
  useCallback,
  useEffect,
  useMemo,
  useState,
} from "react";
import Icon from "../../components/Icon";
import { InlineLoadError } from "../../components/InlineLoadError";
import { MIN_SKELETON_MS } from "../../components/loading/min-skeleton";
import { AppListPage } from "../../components/page/AppListPage";
import ResponsiveSheet from "../../components/Sheet";
import { usePermissions } from "../../lib/auth";
import { useI18n } from "../../lib/i18n";
import { replaceListSearch } from "../../lib/list";
import { useSiteOptions } from "../org";
import {
  moneyAccountDetailQueryOptions,
  useCreateMoneyAccount,
  useMoneyAccounts,
} from "./api/money-accounts";
import { usePartyOptions } from "./api/parties";
import { PartyFormFooter } from "./expenses/ExpensePartyForms";
import { FinanceAccountDetailSheet } from "./FinanceAccountDetailSheet";
import { MoneyAccountForm } from "./MoneyAccountForm";
import {
  accountEndingDigits,
  canManageMoneyAccounts,
  filterMoneyAccounts,
  type MoneyAccountInput,
  type MoneyAccountKindFilter,
} from "./model/money-accounts";
import {
  MONEY_ACCOUNT_KIND_LABEL_KEYS,
  MoneyAccountBalance,
  moneyAccountKindFromParam,
} from "./money-account-helpers";
import { PartyRowsSkeleton } from "./PartyRows";
import { usePartyListControls } from "./PartyToolbar";
import { usePartyListState } from "./use-party-list-state";

const CREATE_FORM_ID = "money-account-create-form";

/** Typed M1 money accounts: searchable list, status/kind filter, detail sheet and create sheet. */
export default function FinanceAccountsPage() {
  const { t, localizeDigits } = useI18n();
  const permissions = usePermissions();
  const canManage = canManageMoneyAccounts(permissions);
  const canReadSites = permissions.has("structure.sites.read");
  const canReadParties = permissions.has("parties.read");
  const canReadSensitive = permissions.has("parties.sensitive.read");
  const queryClient = useQueryClient();
  const searchParams = useSearchParams();
  const state = usePartyListState();
  const { setOpenId } = state;
  const [kindFilter, setKindFilter] = useState<MoneyAccountKindFilter>(() =>
    moneyAccountKindFromParam(searchParams.get("kind")),
  );

  useEffect(() => {
    const params = new URLSearchParams(window.location.search);
    if (kindFilter === "all") params.delete("kind");
    else params.set("kind", kindFilter);
    replaceListSearch(params);
  }, [kindFilter]);

  const list = useMoneyAccounts({ q: state.q, includeInactive: true });
  const { sites } = useSiteOptions(canReadSites);
  const { parties } = usePartyOptions({
    includeInactive: true,
    enabled: canReadParties,
  });

  const siteNames = useMemo(
    () => new Map(sites.map((site) => [site.id, site.name])),
    [sites],
  );
  const partyNames = useMemo(
    () => new Map(parties.map((party) => [party.id, party.displayName])),
    [parties],
  );

  const all = useMemo(() => list.data ?? [], [list.data]);
  const rows = useMemo(
    () => filterMoneyAccounts(all, state.status, kindFilter),
    [all, state.status, kindFilter],
  );
  const loading = list.isPending;
  const showSkeleton = useMinimumVisible(loading, MIN_SKELETON_MS) || loading;
  const openRow = all.find((row) => row.id === state.openId);
  const [createOpen, setCreateOpen] = useState(false);
  const create = useCreateMoneyAccount();
  const [createCanSave, setCreateCanSave] = useState(false);

  const prefetch = useCallback(
    (id: string) => {
      void queryClient.prefetchQuery(moneyAccountDetailQueryOptions(id));
    },
    [queryClient],
  );

  const onMissing = useCallback(() => setOpenId(null), [setOpenId]);
  const closeOpen = useCallback(() => setOpenId(null), [setOpenId]);
  const openCreate = () => setCreateOpen(true);
  const closeCreate = () => setCreateOpen(false);
  const clearAll = () => {
    state.clearFilters();
    setKindFilter("all");
  };

  const submitCreate = async (input: MoneyAccountInput) => {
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
    kind: kindFilter,
    onKindChange: setKindFilter,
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
      all.length === 0 && !state.hasFilters && kindFilter === "all" ? (
        <EmptyState
          title={t("financeAccountsEmpty")}
          action={
            canManage ? (
              <Button
                type="button"
                variant="outline"
                size="touch"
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
              size="touch"
              onClick={clearAll}
            >
              {t("clearAllFilters")}
            </Button>
          }
        />
      );
  } else {
    body = (
      <RowList variant="flush">
        {rows.map((row) => {
          const siteName = row.siteId ? siteNames.get(row.siteId) : undefined;
          const holderName = row.holderPartyId
            ? partyNames.get(row.holderPartyId)
            : undefined;
          const ending = accountEndingDigits(row);
          const metaParts = [
            siteName ?? (row.siteId ? undefined : t("expenseSiteWholeOrg")),
            holderName,
            row.bankName,
            ending
              ? `${t("accountEndingIn")} ${localizeDigits(ending)}`
              : undefined,
          ].filter(Boolean);

          return (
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
                <div className="flex min-w-0 items-start justify-between gap-2">
                  <div className="flex min-w-0 flex-wrap items-center gap-1.5">
                    <span className="min-w-0 break-words text-sm font-semibold text-foreground">
                      {row.label}
                    </span>
                    <Badge variant="outline">
                      {t(MONEY_ACCOUNT_KIND_LABEL_KEYS[row.kind])}
                    </Badge>
                    {row.isTipBox && (
                      <Badge variant="secondary">{t("accountTipBox")}</Badge>
                    )}
                    {!row.isActive && (
                      <Badge variant="secondary">{t("inactive")}</Badge>
                    )}
                  </div>
                  <span className="shrink-0 text-sm font-semibold text-foreground">
                    <MoneyAccountBalance
                      balanceMinorUnits={row.balanceMinorUnits}
                      currency={row.currency}
                    />
                  </span>
                </div>
                {metaParts.length > 0 && (
                  <div className="flex min-w-0 flex-wrap items-center gap-x-2 gap-y-0.5 text-xs text-muted-foreground">
                    {metaParts.map((part, idx) => (
                      <span
                        key={`${row.id}-meta-${idx}`}
                        className="inline-flex items-center gap-2"
                      >
                        {idx > 0 && <span aria-hidden="true">·</span>}
                        <span className="tabular-nums">{part}</span>
                      </span>
                    ))}
                  </div>
                )}
              </div>
            </Row>
          );
        })}
      </RowList>
    );
  }

  return (
    <>
      <AppListPage
        aria-label={t("financeAccounts")}
        addAction={
          canManage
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
        sites={sites}
        parties={parties}
        canReadSites={canReadSites}
        canReadParties={canReadParties}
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
        <MoneyAccountForm
          formId={CREATE_FORM_ID}
          idPrefix="money-account-create"
          sites={sites}
          parties={parties}
          canReadSites={canReadSites}
          canReadParties={canReadParties}
          canReadSensitive={canReadSensitive}
          pending={create.isPending}
          onCanSaveChange={setCreateCanSave}
          onSubmit={submitCreate}
        />
      </ResponsiveSheet>
    </>
  );
}
