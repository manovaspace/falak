"use client";

import type { Member } from "@falak/core/api/generated";
import {
  Button,
  EmptyState,
  entityTableCellClass,
  entityTableEndEdgeCellClass,
  entityTableHeaderRowClass,
  entityTableStartEdgeCellClass,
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
            <Button type="button" size="touch" onClick={onInvite}>
              {t("inviteMember")}
            </Button>
          ) : undefined
        }
      />
    ),
    loadingRows: 4,
  };

  return (
    <AdaptiveEntityTable
      colSpan={5}
      state={listState}
      header={
        <TableHeader>
          <TableRow className={entityTableHeaderRowClass}>
            <TableHead className={entityTableStartEdgeCellClass}>
              {t("iamUserName")}
            </TableHead>
            <TableHead className={entityTableCellClass}>
              {t("memberFilterTier")}
            </TableHead>
            <TableHead className={entityTableCellClass}>
              {t("memberRoles")}
            </TableHead>
            <TableHead className={entityTableCellClass}>
              {t("status")}
            </TableHead>
            <TableHead className={entityTableEndEdgeCellClass}>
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
