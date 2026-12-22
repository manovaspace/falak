"use client";

import type { ImportBatch } from "@falak/core/api/generated";
import {
  Row,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
  TableRowAction,
} from "@manovaspace/ui";
import { ToneBadge } from "../../../components/ui";
import { useI18n } from "../../../lib/i18n";
import { formatDateTime } from "../../../shared/format-date";

export function ImportBatchStatusBadge({
  status,
}: {
  status: ImportBatch["status"];
}) {
  const { t } = useI18n();
  return (
    <ToneBadge tone={status === "reviewed" ? "success" : "warning"}>
      {status === "reviewed"
        ? t("financeImportsStatusReviewed")
        : t("financeImportsStatusStaged")}
    </ToneBadge>
  );
}

export function ImportBatchCardRow({
  batch,
  accountName,
  onOpen,
  onPrefetch,
}: {
  batch: ImportBatch;
  accountName: string;
  onOpen: () => void;
  onPrefetch: () => void;
}) {
  const { t, locale, localizeDigits } = useI18n();
  const periodLabel = `${formatDateTime(batch.period_start, locale, { time: false, short: true })} – ${formatDateTime(batch.period_end, locale, { time: false, short: true })}`;

  return (
    <Row
      data-row-id={batch.id}
      onPress={onOpen}
      onPointerEnter={(event) => {
        if (event.pointerType === "mouse") onPrefetch();
      }}
      onPointerDown={onPrefetch}
    >
      <div className="flex min-h-11 w-full min-w-0 flex-col gap-1 py-1.5 text-start">
        <div className="flex min-w-0 items-start justify-between gap-2">
          <span className="truncate font-medium text-foreground">
            {accountName}
          </span>
          <ImportBatchStatusBadge status={batch.status} />
        </div>
        <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-muted-foreground">
          <span className="tabular-nums">{periodLabel}</span>
          <span>
            {t("financeImportsLineCount").replace(
              "{count}",
              localizeDigits(String(batch.line_count)),
            )}
          </span>
        </div>
      </div>
    </Row>
  );
}

export function ImportBatchTableHeader() {
  const { t } = useI18n();
  return (
    <TableHeader>
      <TableRow>
        <TableHead>{t("financeImportsAccountLabel")}</TableHead>
        <TableHead>{t("financeImportsBatchPeriod")}</TableHead>
        <TableHead>{t("financeImportsLinesSection")}</TableHead>
        <TableHead>{t("financeImportsBatchStatus")}</TableHead>
      </TableRow>
    </TableHeader>
  );
}

export function ImportBatchTableRow({
  batch,
  accountName,
  onOpen,
  onPrefetch,
}: {
  batch: ImportBatch;
  accountName: string;
  onOpen: () => void;
  onPrefetch: () => void;
}) {
  const { t, locale, localizeDigits } = useI18n();
  const periodLabel = `${formatDateTime(batch.period_start, locale, { time: false, short: true })} – ${formatDateTime(batch.period_end, locale, { time: false, short: true })}`;

  return (
    <TableRow
      data-row-id={batch.id}
      interactive
      onPointerEnter={(event) => {
        if (event.pointerType === "mouse") onPrefetch();
      }}
    >
      <TableCell>
        <TableRowAction onClick={onOpen}>
          <span className="font-medium text-foreground">{accountName}</span>
        </TableRowAction>
      </TableCell>
      <TableCell>
        <span className="tabular-nums text-muted-foreground">
          {periodLabel}
        </span>
      </TableCell>
      <TableCell>
        <span className="tabular-nums">
          {t("financeImportsLineCount").replace(
            "{count}",
            localizeDigits(String(batch.line_count)),
          )}
        </span>
      </TableCell>
      <TableCell>
        <ImportBatchStatusBadge status={batch.status} />
      </TableCell>
    </TableRow>
  );
}
