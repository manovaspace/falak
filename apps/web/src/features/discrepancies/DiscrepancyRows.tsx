"use client";

import type { DiscrepancyKind } from "@falak/core/api/generated";
import {
  Badge,
  Button,
  DataValue,
  Row,
  RowList,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@manovaspace/ui";
import AdaptiveEntityTable from "../../components/AdaptiveEntityTable";
import { ToneBadge } from "../../components/ui";
import { type Locale, useI18n } from "../../lib/i18n";
import { systemRoleLabelKey } from "../../lib/members/access";
import { formatDateTime } from "../../shared/format-date";
import type { DiscrepancyRecord } from "./api/types";
import { isOverdue } from "./model/inbox-query";
import { kindLabelKey } from "./model/kinds";
import { statusLabelKeys } from "./model/status-labels";

type Status = DiscrepancyRecord["status"];

const statusTones = {
  open: "warning",
  resolved: "success",
  dismissed: "neutral",
} as const satisfies Record<Status, "warning" | "success" | "neutral">;

/** The Intl locale tag for a locale, as DataValue expects it. */
export function intlLocale(locale: Locale): string {
  return locale === "fa" ? "fa-IR" : "en-US";
}

/** Shared row data. `today` is the Tehran civil date used for the overdue check. */
export type DiscrepancyRowProps = {
  record: DiscrepancyRecord;
  today: string;
  /** Site name, or null when the site column is hidden. */
  siteName: string | null;
  selected: boolean;
  onOpen: (id: string) => void;
};

function KindBadge({ kind }: { kind: DiscrepancyKind }) {
  const { t } = useI18n();
  return <Badge variant="secondary">{t(kindLabelKey(kind))}</Badge>;
}

function StatusBadge({ status }: { status: Status }) {
  const { t } = useI18n();
  return (
    <ToneBadge tone={statusTones[status]}>
      {t(statusLabelKeys[status])}
    </ToneBadge>
  );
}

function DifferenceValue({ record }: { record: DiscrepancyRecord }) {
  const { locale } = useI18n();
  return (
    <span className="inline-flex items-baseline gap-1">
      <DataValue locale={intlLocale(locale)}>{record.difference}</DataValue>
      <span className="text-xs text-muted-foreground">{record.unit}</span>
    </span>
  );
}

/** Role label for the assigned role; the raw key when no label is known. */
function AssignedRole({ role }: { role: string }) {
  const { t } = useI18n();
  const key = systemRoleLabelKey(role);
  return <span>{key ? t(key) : role}</span>;
}

function DueDate({
  record,
  today,
}: {
  record: DiscrepancyRecord;
  today: string;
}) {
  const { t, locale } = useI18n();
  if (!record.due_on) {
    return (
      <span className="text-muted-foreground">{t("discrepancyNoDueDate")}</span>
    );
  }
  const overdue = isOverdue(record.due_on, today);
  return (
    <ToneBadge tone={overdue ? "danger" : "neutral"}>
      {formatDateTime(record.due_on, locale, { time: false })}
    </ToneBadge>
  );
}

/** Phone and tablet card: one press target per discrepancy, oldest first. */
export function DiscrepancyCard({
  record,
  today,
  siteName,
  selected,
  onOpen,
}: DiscrepancyRowProps) {
  const { t } = useI18n();
  return (
    <Row
      data-row-id={record.id}
      selected={selected}
      onPress={() => onOpen(record.id)}
      trailing={<DueDate record={record} today={today} />}
    >
      <div className="flex w-full min-w-0 flex-col gap-1.5 py-3 text-start">
        <div className="flex flex-wrap items-center gap-1.5">
          <KindBadge kind={record.kind} />
          <StatusBadge status={record.status} />
          {siteName && (
            <span className="text-xs text-muted-foreground">{siteName}</span>
          )}
        </div>
        <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm text-foreground">
          <DifferenceValue record={record} />
          {record.assigned_role && (
            <span className="text-xs text-muted-foreground">
              <AssignedRole role={record.assigned_role} />
              {record.assignee_subject && (
                <>
                  {" · "}
                  <span>{t("discrepancyAssignee")}</span>
                </>
              )}
            </span>
          )}
        </div>
      </div>
    </Row>
  );
}

/** Table header for `lg` and up. Five essential columns; two standard columns hidden below `lg`. */
export function DiscrepancyTableHeader({ showSite }: { showSite: boolean }) {
  const { t } = useI18n();
  const label = "block px-2 text-xs font-semibold text-muted-foreground";
  return (
    <TableHeader>
      <TableRow>
        <TableHead>
          <span className={label}>{t("discrepancyKind")}</span>
        </TableHead>
        {showSite && (
          <TableHead>
            <span className={label}>{t("discrepancySite")}</span>
          </TableHead>
        )}
        <TableHead>
          <span className={label}>{t("discrepancyDifference")}</span>
        </TableHead>
        <TableHead>
          <span className={label}>{t("discrepancyStatus")}</span>
        </TableHead>
        <TableHead>
          <span className={label}>{t("discrepancyDueOn")}</span>
        </TableHead>
        <TableHead>
          <span className={label}>{t("discrepancyAssignedRole")}</span>
        </TableHead>
        <TableHead>
          <span className={label}>{t("discrepancyDetectedAt")}</span>
        </TableHead>
      </TableRow>
    </TableHeader>
  );
}

/** Desktop table row. The kind cell is a button so the row works from the keyboard. */
export function DiscrepancyTableRow({
  record,
  today,
  siteName,
  showSite,
  selected,
  onOpen,
}: DiscrepancyRowProps & { showSite: boolean }) {
  const { t, locale } = useI18n();
  return (
    <TableRow
      data-row-id={record.id}
      data-selected={selected ? "true" : undefined}
      onClick={() => onOpen(record.id)}
    >
      <TableCell>
        <Button
          type="button"
          variant="ghost"
          className="justify-start"
          onClick={(event) => {
            event.stopPropagation();
            onOpen(record.id);
          }}
        >
          <KindBadge kind={record.kind} />
        </Button>
      </TableCell>
      {showSite && <TableCell>{siteName ?? ""}</TableCell>}
      <TableCell>
        <DifferenceValue record={record} />
      </TableCell>
      <TableCell>
        <StatusBadge status={record.status} />
      </TableCell>
      <TableCell>
        <DueDate record={record} today={today} />
      </TableCell>
      <TableCell>
        {record.assigned_role ? (
          <AssignedRole role={record.assigned_role} />
        ) : (
          <span className="text-muted-foreground">
            {t("discrepancyNoAssignee")}
          </span>
        )}
      </TableCell>
      <TableCell>{formatDateTime(record.detected_at, locale)}</TableCell>
    </TableRow>
  );
}

/** The rows of the list: cards below `lg`, a table from `lg`. */
export function DiscrepancyRowsList({
  rows,
  showSite,
  siteName,
  today,
  selectedId,
  loading,
  onOpen,
}: {
  rows: readonly DiscrepancyRecord[];
  showSite: boolean;
  siteName: (id: string | null | undefined) => string | null;
  today: string;
  selectedId: string | null;
  loading: boolean;
  onOpen: (id: string) => void;
}) {
  const { t } = useI18n();
  const siteFor = (record: DiscrepancyRecord) =>
    showSite ? siteName(record.site_id) : null;
  return (
    <AdaptiveEntityTable
      colSpan={7}
      state={{
        isLoading: loading,
        isError: false,
        isEmpty: false,
        loadErrorMessage: t("discrepancyLoadFailed"),
        emptyMessage: t("discrepancyEmptyTitle"),
        loadingRows: 5,
      }}
      header={<DiscrepancyTableHeader showSite={showSite} />}
      mobile={
        <RowList variant="flush">
          {rows.map((record) => (
            <DiscrepancyCard
              key={record.id}
              record={record}
              today={today}
              siteName={siteFor(record)}
              selected={selectedId === record.id}
              onOpen={onOpen}
            />
          ))}
        </RowList>
      }
    >
      {rows.map((record) => (
        <DiscrepancyTableRow
          key={record.id}
          record={record}
          today={today}
          siteName={siteFor(record)}
          showSite={showSite}
          selected={selectedId === record.id}
          onOpen={onOpen}
        />
      ))}
    </AdaptiveEntityTable>
  );
}
