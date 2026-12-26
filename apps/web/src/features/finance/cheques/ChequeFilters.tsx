"use client";

import { Field } from "@manovaspace/ui";
import { OptionalWheelDatePicker } from "../../../components/OptionalWheelDatePicker";
import type { AppListPageFilters } from "../../../components/page/AppListPage";
import type { Locale, MessageKey } from "../../../lib/i18n";
import { singleField } from "../../../lib/list/filter-fields";
import type { MoneyAccount } from "../model/money-accounts";
import { formatChequeDate } from "./model/format";
import { STATUS_LABEL_KEYS } from "./model/labels";
import {
  ALL_STATUSES,
  activeFilterCount,
  blankLeavesToggleApplies,
  CHEQUE_SORT_OPTIONS,
  type ChequeSort,
  clearFilters,
  DEFAULT_CHEQUE_SORT,
  type RegisterFilters,
  type StatusFilter,
  statusesFor,
} from "./model/register-query";

const SORT_LABEL_KEYS: Record<NonNullable<ChequeSort>, MessageKey> = {
  due_asc: "chequesSortDueAsc",
  due_desc: "chequesSortDueDesc",
  amount_desc: "chequesSortAmountDesc",
  amount_asc: "chequesSortAmountAsc",
  newest: "chequesSortNewest",
  oldest: "chequesSortOldest",
};

type Translate = (key: MessageKey) => string;

export type ChequeFilterInput = {
  filters: RegisterFilters;
  setFilters: (next: RegisterFilters) => void;
  accounts: MoneyAccount[];
  showAccountFilter?: boolean;
  t: Translate;
  locale: Locale;
  resultCount?: number;
};

/**
 * The filter sheet and its chips for the register. Status options follow the
 * tab. Every change goes through `setFilters`, so the list starts again.
 */
export function buildChequeFilters({
  filters,
  setFilters,
  accounts,
  showAccountFilter = true,
  t,
  locale,
  resultCount,
}: ChequeFilterInput): AppListPageFilters {
  const statuses = statusesFor(filters.direction);
  const canToggleBlank = blankLeavesToggleApplies(filters);
  const account = accounts.find((row) => row.id === filters.moneyAccountId);
  const chips: AppListPageFilters["chips"] = [];
  if (filters.status !== ALL_STATUSES) {
    chips.push({
      id: "status",
      label: t(STATUS_LABEL_KEYS[filters.status]),
      onRemove: () => setFilters({ ...filters, status: ALL_STATUSES }),
    });
  }
  if (filters.moneyAccountId && account) {
    chips.push({
      id: "account",
      label: account.label,
      onRemove: () => setFilters({ ...filters, moneyAccountId: null }),
    });
  }
  if (filters.bookId) {
    chips.push({
      id: "book",
      label: t("chequesBookFilter"),
      onRemove: () => setFilters({ ...filters, bookId: null }),
    });
  }
  if (filters.dueFrom || filters.dueTo) {
    chips.push({
      id: "due",
      label: [filters.dueFrom, filters.dueTo]
        .filter((date): date is string => Boolean(date))
        .map((date) => formatChequeDate(date, locale))
        .join(" – "),
      onRemove: () => setFilters({ ...filters, dueFrom: null, dueTo: null }),
    });
  }
  if (filters.sort !== DEFAULT_CHEQUE_SORT) {
    chips.push({
      id: "sort",
      label: t(SORT_LABEL_KEYS[filters.sort]),
      onRemove: () => setFilters({ ...filters, sort: DEFAULT_CHEQUE_SORT }),
    });
  }
  if (canToggleBlank && filters.showBlankLeaves) {
    chips.push({
      id: "show_blank",
      label: t("chequesShowBlankLeaves"),
      onRemove: () => setFilters({ ...filters, showBlankLeaves: false }),
    });
  }

  const dueSummary = chips.find((chip) => chip.id === "due")?.label;
  const clearAll = () => setFilters(clearFilters(filters));

  return {
    chips,
    activeCount: activeFilterCount(filters),
    onClearChips: clearAll,
    resultCount,
    sheet: {
      fields: [
        singleField<StatusFilter>({
          id: "status",
          label: t("chequesStatusFilter"),
          options: statuses.map((status) => ({
            value: status,
            label: t(STATUS_LABEL_KEYS[status]),
          })),
          value: filters.status,
          allValue: ALL_STATUSES,
          onChange: (status) => setFilters({ ...filters, status }),
        }),
        ...(showAccountFilter
          ? [
              {
                kind: "single" as const,
                id: "account",
                label: t("chequesAccountFilter"),
                options: accounts.map((row) => ({
                  value: row.id,
                  label: row.label,
                })),
                value: filters.moneyAccountId,
                allLabel: t("chequesAllAccounts"),
                onValueChange: (next: string | null) =>
                  setFilters({ ...filters, moneyAccountId: next }),
              },
            ]
          : []),
        singleField<NonNullable<ChequeSort>>({
          id: "sort",
          label: t("chequesSortLabel"),
          options: CHEQUE_SORT_OPTIONS.map((value) => ({
            value,
            label: t(SORT_LABEL_KEYS[value]),
          })),
          value: filters.sort,
          allValue: DEFAULT_CHEQUE_SORT,
          onChange: (sort) => setFilters({ ...filters, sort }),
        }),
        ...(canToggleBlank
          ? [
              {
                kind: "toggle" as const,
                id: "show_blank",
                label: t("chequesShowBlankLeaves"),
                checked: filters.showBlankLeaves,
                onCheckedChange: (showBlankLeaves: boolean) =>
                  setFilters({ ...filters, showBlankLeaves }),
              },
            ]
          : []),
        {
          kind: "page",
          id: "due",
          label: t("chequesFieldDueDate"),
          summary: dueSummary,
          active: Boolean(filters.dueFrom || filters.dueTo),
          children: (
            <div className="grid grid-cols-1 gap-3.5 p-4">
              <Field label={t("chequesDueFrom")}>
                <OptionalWheelDatePicker
                  value={filters.dueFrom ?? ""}
                  placeholder={t("chequesDueFrom")}
                  onChange={(next) =>
                    setFilters({ ...filters, dueFrom: next || null })
                  }
                />
              </Field>
              <Field label={t("chequesDueTo")}>
                <OptionalWheelDatePicker
                  value={filters.dueTo ?? ""}
                  placeholder={t("chequesDueTo")}
                  onChange={(next) =>
                    setFilters({ ...filters, dueTo: next || null })
                  }
                />
              </Field>
            </div>
          ),
        },
      ],
      onReset: clearAll,
      resetDisabled: chips.length === 0,
    },
  };
}
