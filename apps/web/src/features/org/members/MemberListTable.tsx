"use client";

import type { Member } from "@falak/core/api/generated";
import {
  Button,
  EmptyState,
  RowList,
  TableHead,
  TableHeader,
  TableRow,
} from "@manovaspace/ui";
import AdaptiveEntityTable from "../../../components/AdaptiveEntityTable";
import type { useI18n } from "../../../lib/i18n";
import { MemberCard, MemberTableRow } from "./MemberListItems";

type Translate = ReturnType<typeof useI18n>["t"];

export function MemberListTable({
  items,
  isLoading,
  hasActiveFilters,
  canInvite,
  onInvite,
  onClearFilters,
  onActions,
  t,
}: {
  items: readonly Member[];
  isLoading: boolean;
  hasActiveFilters: boolean;
  canInvite: boolean;
  onInvite: () => void;
  onClearFilters: () => void;
  onActions: (member: Member) => void;
  t: Translate;
}) {
  const listState = {
    isLoading,
    isError: false,
    isEmpty: items.length === 0,
    hasActiveFilters,
    loadErrorMessage: t("memberErrorFailed"),
    emptyMessage: t("membersEmpty"),
    emptyFilteredMessage: t("membersEmptyFiltered"),
    clearFiltersLabel: t("clearAllFilters"),
    onClearFilters,
    emptyContent: (
      <EmptyState
        title={t("membersEmpty")}
        description={t("membersEmptyHint")}
        action={
          canInvite ? (
            <Button type="button" className="touch-target" onClick={onInvite}>
              {t("inviteMember")}
            </Button>
          ) : undefined
        }
      />
    ),
    loadingRows: 4,
  };

  const headCell = "px-4 py-2.5 text-xs font-semibold text-muted-foreground";

  return (
    <AdaptiveEntityTable
      colSpan={5}
      state={listState}
      header={
        <TableHeader>
          <TableRow className="border-b border-border bg-muted/30">
            <TableHead className={headCell}>{t("iamUserName")}</TableHead>
            <TableHead className={headCell}>{t("memberFilterTier")}</TableHead>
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
              onActions={onActions}
            />
          ))}
        </RowList>
      }
    >
      {items.map((member) => (
        <MemberTableRow
          key={member.subject}
          member={member}
          onActions={onActions}
        />
      ))}
    </AdaptiveEntityTable>
  );
}
