"use client";

import type { DayClose } from "@falak/core/api/generated";
import { Alert, AlertDescription, Row, RowList } from "@manovaspace/ui";
import Link from "next/link";
import { useI18n } from "../../lib/i18n";
import { useCan } from "../../shared/capabilities";
import { formatDateTime } from "../../shared/format-date";

/** Closing records of a closed day: valuation, posted entries, the note and the linked discrepancies. */
export default function DayCloseClosedArtifacts({
  record,
}: {
  record: DayClose;
}) {
  const { t, locale } = useI18n();
  const can = useCan();
  const canReadDiscrepancies = can("discrepancies.read");
  const closedAt = record.closed_at
    ? formatDateTime(record.closed_at, locale)
    : "";
  return (
    <section
      className="flex flex-col gap-3 rounded-xl border border-border bg-card p-3"
      aria-labelledby="day-close-artifacts"
    >
      <h3
        id="day-close-artifacts"
        className="text-sm font-bold text-foreground"
      >
        {t("dayCloseClosingRecords")}
      </h3>
      {closedAt && (
        <p className="text-xs text-muted-foreground">
          {t("dayCloseClosedSummary")
            .replace("{time}", closedAt)
            .replace("{actor}", record.closed_by_subject ?? "")}
        </p>
      )}
      <div className="flex flex-col gap-1">
        <span className="text-xs font-semibold text-muted-foreground">
          {t("dayCloseValuation")}
        </span>
        {record.valuations.length === 0 ? (
          <span className="text-sm">{t("dayCloseValuationEmpty")}</span>
        ) : (
          record.valuations.map((valuation) => (
            <span key={valuation.unit} className="text-sm tabular-nums">
              {valuation.unit}
              {valuation.equivalent_amount
                ? `: ${valuation.equivalent_amount}`
                : ""}
            </span>
          ))
        )}
      </div>
      <div className="flex flex-col gap-1">
        <span className="text-xs font-semibold text-muted-foreground">
          {t("dayClosePostedEntries")}
        </span>
        {record.posted_entry_ids.length === 0 ? (
          <span className="text-sm">{t("dayClosePostedEmpty")}</span>
        ) : (
          <RowList variant="inset">
            {record.posted_entry_ids.map((id) => (
              <Row key={id} data-entry-id={id}>
                <code className="break-all text-xs">{id}</code>
              </Row>
            ))}
          </RowList>
        )}
      </div>
      {record.difference_note && (
        <div className="flex flex-col gap-1">
          <span className="text-xs font-semibold text-muted-foreground">
            {t("dayCloseDifferenceNote")}
          </span>
          <p className="text-sm whitespace-pre-line">
            {record.difference_note}
          </p>
        </div>
      )}
      {canReadDiscrepancies &&
        (record.discrepancy_id || record.tip_box_discrepancy_id) && (
          <div className="flex flex-col gap-2">
            {record.discrepancy_id && (
              <Link
                className="text-sm font-semibold text-primary underline min-h-11 inline-flex items-center"
                href={`/sales/discrepancies?open=${record.discrepancy_id}`}
              >
                {t("dayCloseCashDiscrepancy")}
              </Link>
            )}
            {record.tip_box_discrepancy_id && (
              <Link
                className="text-sm font-semibold text-primary underline min-h-11 inline-flex items-center"
                href={`/sales/discrepancies?open=${record.tip_box_discrepancy_id}`}
              >
                {t("dayCloseTipDiscrepancy")}
              </Link>
            )}
          </div>
        )}
    </section>
  );
}

/** Notice above the form of a reopened day: why it was reopened, before any edit. */
export function DayCloseReopenedBanner({ reason }: { reason: string }) {
  const { t } = useI18n();
  return (
    <Alert>
      <AlertDescription>
        {t("dayCloseReopenedBanner").replace("{reason}", reason)}
      </AlertDescription>
    </Alert>
  );
}
