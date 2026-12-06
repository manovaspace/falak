"use client";

import type { Member, RoleAssignment } from "@falak/core/api/generated";
import {
  Button,
  EmptyState,
  FieldMessage,
  Pagination,
  RowList,
  TableHead,
  TableHeader,
  TableRow,
} from "@manovaspace/ui";
import type {
  ListPageFilterChip,
  ListPageSortOption,
} from "@manovaspace/ui/experimental";
import { useEffect, useReducer, useState } from "react";
import AdaptiveEntityTable from "../../../components/AdaptiveEntityTable";
import { useDialog } from "../../../components/Dialog";
import Icon from "../../../components/Icon";
import { InlineLoadError } from "../../../components/InlineLoadError";
import NotAllowed from "../../../components/NotAllowed";
import { AppListPage } from "../../../components/page/AppListPage";
import { useAuthState, usePermissions } from "../../../lib/auth";
import {
  ACCOUNT_ROLE_OPTIONS,
  type AccountRole,
} from "../../../lib/data/accounts";
import { useIamRoles, useSiteOptions } from "../../../lib/data/iam";
import {
  useMemberPage,
  useMemberScan,
  useReactivateMember,
  useRemoveMember,
  useSelfMember,
  useSetMemberTier,
  useSuspendMember,
} from "../../../lib/data/members";
import { useI18n } from "../../../lib/i18n";
import { singleField } from "../../../lib/list/filter-fields";
import {
  DEFAULT_MEMBER_FILTER,
  filterMembers,
  invitableTiers,
  MEMBER_PAGE_SIZE,
  type MemberFilter,
  type MemberOperation,
  type MemberTier,
  memberDisplayName,
  memberErrorKey,
  memberFilterCount,
  memberListPlan,
  memberRowActions,
  memberTierLabelKey,
  paginateMembers,
} from "../../../lib/members";
import { reduceMembersOverlay } from "../../../lib/members-overlay";
import { useDebouncedValue } from "../../../lib/use-debounced-value";
import { OpsApiError } from "../../../shared/api";
import { AccountAccessSheet } from "./AccountAccessSheet";
import { InviteMemberDialog } from "./InviteMemberDialog";
import { useLocationOptions } from "./location-options";
import { type MemberAction, MemberActionsSheet } from "./MemberActionsSheet";
import { MemberCard, MemberTableRow } from "./MemberListItems";
import { PendingInvites } from "./PendingInvites";

type Notice = { tone: "success" | "error"; text: string };

/** The editor's account shape. Its legacy base roles are the member's role keys that name one. */
function roleAssignmentFor(member: Member): RoleAssignment {
  const accountRoles: readonly string[] = ACCOUNT_ROLE_OPTIONS;
  return {
    subject: member.subject,
    display_name: member.display_name,
    roles: member.roles
      .map((role) => role.key)
      .filter((key): key is AccountRole => accountRoles.includes(key)),
    first_seen_at: member.joined_at,
    last_seen_at: member.joined_at,
  };
}

/**
 * Members of the organization: search, tier and status filters, paging, the
 * invite flow, pending invitations and the row actions the caller's tier allows.
 */
export function MembersPage() {
  const { locale, localizeDigits, t } = useI18n();
  const permissions = usePermissions();
  const { session } = useAuthState();
  const { confirm } = useDialog();
  const canRead = permissions.has("users.staff.manage");
  const canReadRoles = permissions.has("iam.roles.read");
  const canReadSites = permissions.has("structure.sites.read");
  const self = session?.subject ?? null;

  // The caller's own tier decides which actions are offered. It is read from
  // the caller's row; until it arrives, nothing that needs a tier is offered.
  const selfMember = useSelfMember(canRead ? self : null);
  const callerTier: MemberTier | null = selfMember.data?.tier ?? null;
  const tiers = invitableTiers(callerTier);
  const canInvite = tiers.length > 0;

  const [search, setSearch] = useState("");
  const [filter, setFilter] = useState<MemberFilter>(DEFAULT_MEMBER_FILTER);
  const [page, setPage] = useState(1);
  const [overlay, dispatch] = useReducer(reduceMembersOverlay<Member>, {
    kind: "none",
  });
  const inviteOpen = overlay.kind === "invite";
  const actionMember = overlay.kind === "actions" ? overlay.member : null;
  const roleMember = overlay.kind === "roles" ? overlay.member : null;
  const [notice, setNotice] = useState<Notice | null>(null);

  const debouncedSearch = useDebouncedValue(search, 300);
  const plan = memberListPlan({ search: debouncedSearch, page, filter });
  const pageQuery = useMemberPage(
    canRead && plan.mode === "page" ? plan.query : null,
  );
  const scanQuery = useMemberScan(
    canRead && plan.mode === "scan" ? plan.q : null,
  );
  const scanning = plan.mode === "scan";
  const active = scanning ? scanQuery : pageQuery;

  const locations = useLocationOptions(canReadRoles);
  const sites = useSiteOptions(canReadRoles && canReadSites);
  const roles = useIamRoles(canReadRoles);
  const setTier = useSetMemberTier();
  const suspend = useSuspendMember();
  const reactivate = useReactivateMember();
  const remove = useRemoveMember();

  // A scan returns every match, so this view pages it locally; a server page
  // carries its own total.
  const scanned = scanning
    ? paginateMembers(filterMembers(scanQuery.data ?? [], filter), page)
    : null;
  const items = scanned ? scanned.items : (pageQuery.data?.items ?? []);
  const total = scanned ? scanned.total : (pageQuery.data?.total ?? 0);
  const pageCount = Math.max(1, Math.ceil(total / MEMBER_PAGE_SIZE));
  const shownPage = scanned ? scanned.page : Math.min(page, pageCount);

  useEffect(() => {
    if (active.isSuccess && page > pageCount) setPage(pageCount);
  }, [active.isSuccess, page, pageCount]);

  if (!canRead) return <NotAllowed />;
  if (active.error instanceof OpsApiError && active.error.status === 403) {
    return <NotAllowed />;
  }

  const changeSearch = (value: string) => {
    setSearch(value);
    setPage(1);
  };
  const changeFilter = (next: MemberFilter) => {
    setFilter(next);
    setPage(1);
  };
  const clearAll = () => {
    setSearch("");
    changeFilter(DEFAULT_MEMBER_FILTER);
  };

  const perform = async (
    run: () => Promise<unknown>,
    operation: Extract<
      MemberOperation,
      "tier" | "suspend" | "reactivate" | "remove"
    >,
  ) => {
    try {
      await run();
      setNotice({ tone: "success", text: t("memberSavedNotice") });
    } catch (cause) {
      setNotice({
        tone: "error",
        text: t(
          memberErrorKey(cause, {
            action: operation,
            online: navigator.onLine,
          }),
        ),
      });
    }
  };

  const runAction = async (member: Member, action: MemberAction) => {
    setNotice(null);
    if (action.kind === "roles") {
      dispatch({ type: "openRoles", member });
      return;
    }
    const name = memberDisplayName(member, locale);
    if (action.kind === "tier") {
      const confirmed = await confirm({
        title: t("memberTierChangeTitle"),
        body: t("memberTierChangeBody")
          .replace("{name}", name)
          .replace("{tier}", t(memberTierLabelKey(action.tier))),
        confirmLabel: t("memberTierChangeConfirm"),
      });
      if (!confirmed) return;
      await perform(
        () =>
          setTier.mutateAsync({ subject: member.subject, tier: action.tier }),
        "tier",
      );
      return;
    }
    if (action.kind === "suspend") {
      const confirmed = await confirm({
        title: t("memberSuspendTitle"),
        body: t("memberSuspendBody"),
        confirmLabel: t("memberSuspendConfirm"),
        tone: "warning",
      });
      if (!confirmed) return;
      await perform(() => suspend.mutateAsync(member.subject), "suspend");
      return;
    }
    if (action.kind === "reactivate") {
      const confirmed = await confirm({
        title: t("memberReactivateTitle"),
        body: t("memberReactivateBody"),
        confirmLabel: t("memberReactivateConfirm"),
      });
      if (!confirmed) return;
      await perform(() => reactivate.mutateAsync(member.subject), "reactivate");
      return;
    }
    const confirmed = await confirm({
      title: t("memberRemoveTitle"),
      body: t("memberRemoveBody").replace("{name}", name),
      confirmLabel: t("memberRemoveConfirm"),
      tone: "danger",
    });
    if (!confirmed) return;
    await perform(() => remove.mutateAsync(member.subject), "remove");
  };

  const tierFilterOptions: ListPageSortOption[] = [
    { value: "all", label: t("all") },
    ...(["owner", "admin", "member"] as const).map((tier) => ({
      value: tier,
      label: t(memberTierLabelKey(tier)),
    })),
  ];
  const statusFilterOptions: ListPageSortOption[] = [
    { value: "all", label: t("all") },
    { value: "active", label: t("active") },
    { value: "suspended", label: t("memberStatusSuspended") },
  ];
  const clearFilters = () => changeFilter(DEFAULT_MEMBER_FILTER);

  // One chip per active filter; each removes only its own filter.
  const chips: ListPageFilterChip[] = [];
  if (filter.tier !== "all") {
    chips.push({
      id: "tier",
      label: t(memberTierLabelKey(filter.tier)),
      onRemove: () => changeFilter({ ...filter, tier: "all" }),
    });
  }
  if (filter.status !== "all") {
    chips.push({
      id: "status",
      label:
        statusFilterOptions.find((option) => option.value === filter.status)
          ?.label ?? filter.status,
      onRemove: () => changeFilter({ ...filter, status: "all" }),
    });
  }

  const listState = {
    isLoading: active.isPending,
    isError: false,
    isEmpty: items.length === 0,
    hasActiveFilters:
      Boolean(debouncedSearch.trim()) || memberFilterCount(filter) > 0,
    loadErrorMessage: t("memberErrorFailed"),
    emptyMessage: t("membersEmpty"),
    emptyFilteredMessage: t("membersEmptyFiltered"),
    clearFiltersLabel: t("clearAllFilters"),
    onClearFilters: clearAll,
    emptyContent: (
      <EmptyState
        title={t("membersEmpty")}
        description={t("membersEmptyHint")}
        action={
          canInvite ? (
            <Button
              type="button"
              className="touch-target"
              onClick={() => dispatch({ type: "openInvite" })}
            >
              {t("inviteMember")}
            </Button>
          ) : undefined
        }
      />
    ),
    loadingRows: 4,
  };

  const headCell = "px-4 py-2.5 text-xs font-semibold text-muted-foreground";

  const searchPlaceholder = active.isSuccess
    ? t("searchMembersCount").replace("{n}", localizeDigits(String(total)))
    : t("membersSearchPlaceholder");

  return (
    <>
      <AppListPage
        aria-label={t("sectionMembers")}
        description={t("membersDescription")}
        addAction={
          canInvite
            ? {
                label: t("inviteMember"),
                icon: <Icon name="plus" className="size-5 shrink-0" />,
                onClick: () => dispatch({ type: "openInvite" }),
              }
            : undefined
        }
        search={{
          id: "members",
          placeholder: searchPlaceholder,
          value: search,
          onValueChange: changeSearch,
        }}
        filters={{
          chips,
          activeCount: memberFilterCount(filter),
          resultCount: active.isSuccess ? total : undefined,
          onClearChips: clearFilters,
          sheet: {
            onReset: clearFilters,
            resetDisabled: memberFilterCount(filter) === 0,
            fields: [
              singleField<string>({
                id: "tier",
                label: t("memberFilterTier"),
                options: tierFilterOptions,
                value: filter.tier,
                allValue: "all",
                onChange: (value) =>
                  changeFilter({
                    ...filter,
                    tier: value as MemberFilter["tier"],
                  }),
              }),
              singleField<string>({
                id: "status",
                label: t("status"),
                options: statusFilterOptions,
                value: filter.status,
                allValue: "all",
                onChange: (value) =>
                  changeFilter({
                    ...filter,
                    status: value as MemberFilter["status"],
                  }),
              }),
            ],
          },
        }}
        footer={
          <div className="grid gap-6">
            {total > MEMBER_PAGE_SIZE ? (
              <Pagination
                page={shownPage}
                pageSize={MEMBER_PAGE_SIZE}
                total={total}
                onChange={setPage}
                locale={locale}
                aria-label={t("sectionMembers")}
              />
            ) : null}
            {canInvite && (
              <PendingInvites canManage={canInvite} tiers={tiers} />
            )}
          </div>
        }
      >
        {notice &&
          (notice.tone === "success" ? (
            <div role="status">
              <FieldMessage variant="success">{notice.text}</FieldMessage>
            </div>
          ) : (
            <div role="alert">
              <FieldMessage>{notice.text}</FieldMessage>
            </div>
          ))}
        {active.isError ? (
          <InlineLoadError
            message={t(
              memberErrorKey(active.error, {
                action: "list",
                online: navigator.onLine,
              }),
            )}
            onRetry={() => void active.refetch()}
          />
        ) : (
          <AdaptiveEntityTable
            colSpan={5}
            state={listState}
            header={
              <TableHeader>
                <TableRow className="border-b border-border bg-muted/30">
                  <TableHead className={headCell}>{t("iamUserName")}</TableHead>
                  <TableHead className={headCell}>
                    {t("memberFilterTier")}
                  </TableHead>
                  <TableHead className={headCell}>{t("memberRoles")}</TableHead>
                  <TableHead className={headCell}>{t("status")}</TableHead>
                  <TableHead className={`${headCell} text-end`}>
                    <span className="sr-only">{t("memberActions")}</span>
                  </TableHead>
                </TableRow>
              </TableHeader>
            }
            mobile={
              <RowList variant="flush">
                {items.map((member) => (
                  <MemberCard
                    key={member.subject}
                    member={member}
                    onActions={(chosen) =>
                      dispatch({ type: "openActions", member: chosen })
                    }
                  />
                ))}
              </RowList>
            }
          >
            {items.map((member) => (
              <MemberTableRow
                key={member.subject}
                member={member}
                onActions={(chosen) =>
                  dispatch({ type: "openActions", member: chosen })
                }
              />
            ))}
          </AdaptiveEntityTable>
        )}
      </AppListPage>

      {inviteOpen && (
        <InviteMemberDialog
          tiers={tiers}
          onClose={() => dispatch({ type: "close" })}
        />
      )}

      {actionMember && (
        <MemberActionsSheet
          member={actionMember}
          actions={memberRowActions({
            caller: callerTier,
            target: actionMember,
            self,
          })}
          onAction={(action) => {
            const chosen = actionMember;
            dispatch({ type: "close" });
            void runAction(chosen, action);
          }}
          onClose={() => dispatch({ type: "close" })}
        />
      )}

      {roleMember && (
        <AccountAccessSheet
          key={roleMember.subject}
          account={roleAssignmentFor(roleMember)}
          roles={roles.data ?? []}
          sites={sites.sites}
          locations={locations.locations}
          onClose={() => dispatch({ type: "close" })}
        />
      )}
    </>
  );
}

export default MembersPage;
