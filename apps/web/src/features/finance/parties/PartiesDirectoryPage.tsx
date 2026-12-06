"use client";

import type { PartyRole } from "@falak/core/api/generated";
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
import Icon from "../../../components/Icon";
import { InlineLoadError } from "../../../components/InlineLoadError";
import { MIN_SKELETON_MS } from "../../../components/loading/min-skeleton";
import NotAllowed from "../../../components/NotAllowed";
import {
  AppListPage,
  type AppListPageFilters,
} from "../../../components/page/AppListPage";
import ResponsiveSheet from "../../../components/Sheet";
import { usePermissions } from "../../../lib/auth";
import {
  partyDetailQueryOptions,
  useCreateParty,
  usePartiesDirectory,
} from "../../../lib/data/parties";
import { useI18n } from "../../../lib/i18n";
import { replaceListSearch } from "../../../lib/list";
import { singleField } from "../../../lib/list/filter-fields";
import {
  canReadParties,
  canWriteParties,
  PARTY_ROLE_LABEL_KEYS,
  PARTY_ROLES,
} from "../../../lib/party-rules";
import { PartyFormFooter } from "../expenses/ExpensePartyForms";
import { PartyRowsSkeleton } from "../PartyRows";
import {
  filterPartyRowsByStatus,
  type PartyStatusFilter,
} from "../party-list-url";
import { usePartyListState } from "../use-party-list-state";
import { PartyDetailSheet } from "./PartyDetailSheet";
import { PartyForm, type PartyFormValues } from "./PartyForm";

const CREATE_FORM_ID = "party-create-form";
type PartyRoleFilter = "all" | PartyRole;

function roleFromParam(value: string | null): PartyRoleFilter {
  return PARTY_ROLES.includes(value as PartyRole)
    ? (value as PartyRole)
    : "all";
}

/**
 * Organization party directory: search, role/status filters, detail sheet with
 * roles, immutable payment details and member link/invite, plus create sheet.
 */
export default function PartiesDirectoryPage() {
  const { t, localizeDigits } = useI18n();
  const permissions = usePermissions();
  const canRead = canReadParties(permissions);
  const canWrite = canWriteParties(permissions);
  const canReadSensitive = permissions.has("parties.sensitive.read");
  const queryClient = useQueryClient();
  const searchParams = useSearchParams();
  const state = usePartyListState();
  const { setOpenId } = state;

  const [roleFilter, setRoleFilter] = useState<PartyRoleFilter>(() =>
    roleFromParam(searchParams.get("role")),
  );

  useEffect(() => {
    const params = new URLSearchParams(window.location.search);
    if (roleFilter === "all") params.delete("role");
    else params.set("role", roleFilter);
    replaceListSearch(params);
  }, [roleFilter]);

  const list = usePartiesDirectory(
    {
      ...(state.q ? { q: state.q } : {}),
      ...(roleFilter !== "all" ? { role: roleFilter } : {}),
      include_inactive: true,
    },
    canRead,
  );

  const all = useMemo(() => list.data?.items ?? [], [list.data?.items]);
  const rows = useMemo(
    () =>
      filterPartyRowsByStatus(
        all.map((party) => ({ ...party, isActive: party.is_active })),
        state.status,
      ),
    [all, state.status],
  );
  const loading = list.isPending;
  const showSkeleton = useMinimumVisible(loading, MIN_SKELETON_MS) || loading;
  const openRow = all.find((item) => item.id === state.openId);

  const [createOpen, setCreateOpen] = useState(false);
  const [createCanSave, setCreateCanSave] = useState(false);
  const createParty = useCreateParty();

  const prefetch = useCallback(
    (id: string) => {
      void queryClient.prefetchQuery(partyDetailQueryOptions(id));
    },
    [queryClient],
  );

  if (!canRead) return <NotAllowed />;

  const clearAll = () => {
    state.clearFilters();
    setRoleFilter("all");
  };

  const hasFilters = state.hasFilters || roleFilter !== "all";
  const activeCount =
    (state.status === "all" ? 0 : 1) + (roleFilter === "all" ? 0 : 1);

  const chips: AppListPageFilters["chips"] = [];
  if (state.status !== "all") {
    chips.push({
      id: "status",
      label: state.status === "active" ? t("active") : t("inactive"),
      onRemove: () => state.setStatus("all"),
    });
  }
  if (roleFilter !== "all") {
    chips.push({
      id: "role",
      label: t(PARTY_ROLE_LABEL_KEYS[roleFilter]),
      onRemove: () => setRoleFilter("all"),
    });
  }

  const filterFields = [
    singleField<PartyStatusFilter>({
      id: "status",
      label: t("status"),
      options: [
        { value: "all", label: t("allStatuses") },
        { value: "active", label: t("active") },
        { value: "inactive", label: t("inactive") },
      ],
      value: state.status,
      allValue: "all",
      onChange: state.setStatus,
    }),
    singleField<PartyRoleFilter>({
      id: "role",
      label: t("partyRolesTitle"),
      options: [
        { value: "all", label: t("partyAllRoles") },
        ...PARTY_ROLES.map((r) => ({
          value: r,
          label: t(PARTY_ROLE_LABEL_KEYS[r]),
        })),
      ],
      value: roleFilter,
      allValue: "all",
      onChange: setRoleFilter,
    }),
  ];

  const handleCreate = async (input: PartyFormValues) => {
    const created = await createParty.mutateAsync(input);
    setCreateOpen(false);
    setOpenId(created.id);
  };

  let body: ReactNode;
  if (showSkeleton) {
    body = <PartyRowsSkeleton rows={5} />;
  } else if (list.isError) {
    body = (
      <InlineLoadError
        message={t("partyLoadFailed")}
        onRetry={() => void list.refetch()}
      />
    );
  } else if (rows.length === 0) {
    body = !hasFilters ? (
      <EmptyState
        title={t("partiesEmpty")}
        action={
          canWrite ? (
            <Button
              type="button"
              variant="outline"
              size="touch"
              onClick={() => setCreateOpen(true)}
            >
              {t("addParty")}
            </Button>
          ) : undefined
        }
      />
    ) : (
      <EmptyState
        title={t("partiesNoMatch")}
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
                  {row.display_name}
                </span>
                <Badge variant="secondary">
                  {row.kind === "organization"
                    ? t("partyKindOrganization")
                    : t("partyKindPerson")}
                </Badge>
                {row.user_subject && (
                  <Badge variant="secondary">{t("partyMemberLinked")}</Badge>
                )}
                {!row.is_active && (
                  <Badge variant="secondary">{t("inactive")}</Badge>
                )}
              </div>
              {((row.roles?.length ?? 0) > 0 || row.mobile) && (
                <div className="flex min-w-0 flex-wrap items-center gap-x-2 text-xs text-muted-foreground">
                  {row.mobile && (
                    <span dir="ltr" className="shrink-0 tabular-nums">
                      {localizeDigits(row.mobile)}
                    </span>
                  )}
                  {row.mobile && (row.roles?.length ?? 0) > 0 && (
                    <span aria-hidden="true">·</span>
                  )}
                  {(row.roles ?? []).length > 0 && (
                    <span className="min-w-0 truncate">
                      {(row.roles ?? [])
                        .map((item) => t(PARTY_ROLE_LABEL_KEYS[item.role]))
                        .join(" · ")}
                    </span>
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
        aria-label={t("partiesTitle")}
        addAction={
          canWrite
            ? {
                label: t("addParty"),
                icon: <Icon name="plus" className="size-5 shrink-0" />,
                onClick: () => setCreateOpen(true),
              }
            : undefined
        }
        search={{
          id: "parties-search",
          placeholder: t("partiesSearchPlaceholder"),
          value: state.searchInput,
          onValueChange: state.setSearchInput,
        }}
        filters={{
          activeCount,
          chips,
          resultCount: rows.length,
          onClearChips: clearAll,
          sheet: {
            fields: filterFields,
            onReset: clearAll,
            resetDisabled: !hasFilters,
          },
        }}
      >
        {body}
      </AppListPage>

      <ResponsiveSheet
        variant="full"
        title={t("addParty")}
        open={createOpen}
        onClose={() => setCreateOpen(false)}
        footer={
          <PartyFormFooter
            formId={CREATE_FORM_ID}
            submitLabel={t("save")}
            disabled={!createCanSave || createParty.isPending}
            onCancel={() => setCreateOpen(false)}
          />
        }
      >
        <PartyForm
          formId={CREATE_FORM_ID}
          idPrefix="party-create"
          canReadSensitive={canReadSensitive}
          pending={createParty.isPending}
          onCanSaveChange={setCreateCanSave}
          onSubmit={handleCreate}
        />
      </ResponsiveSheet>

      <PartyDetailSheet
        partyId={state.openId}
        row={openRow}
        onClose={() => setOpenId(null)}
        onMissing={() => setOpenId(null)}
      />
    </>
  );
}
