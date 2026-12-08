"use client";

import type { Cheque, ChequeCalendarDay } from "@falak/core/api/generated";
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
  Row,
  RowList,
} from "@manovaspace/ui";
import Link from "next/link";
import { PriceValue } from "../../../../components/PriceValue";
import { ToneBadge } from "../../../../components/ui";
import { useI18n } from "../../../../lib/i18n";
import { minorUnitsToToman } from "../../../../lib/payment-rules";
import { counterpartyName } from "../ChequeRows";
import { formatChequeDate } from "../model/format";
import { STATUS_LABEL_KEYS, statusTone } from "../model/labels";

export type CalendarDayCardProps = {
  day: ChequeCalendarDay;
  siteNames: Map<string, string>;
};

/** One day group of due cheques with issued/received totals and running balance. */
export function CalendarDayCard({ day, siteNames }: CalendarDayCardProps) {
  const { locale, t, localizeDigits } = useI18n();

  function renderChequeRow(cheque: Cheque) {
    const party = counterpartyName(cheque);
    const siteLabel = cheque.site_id ? siteNames.get(cheque.site_id) : null;
    const toman = minorUnitsToToman(cheque.amount_minor_units);
    return (
      <Row
        key={cheque.id}
        asChild
        chevron
        trailing={
          <div className="flex flex-col items-end gap-1">
            <span className="text-sm font-semibold">
              <PriceValue amount={toman} locale={locale} /> {t("toman")}
            </span>
            <ToneBadge tone={statusTone(cheque.status)}>
              {t(STATUS_LABEL_KEYS[cheque.status])}
            </ToneBadge>
          </div>
        }
      >
        <Link href={`/finance/cheques?open=${cheque.id}`}>
          <div className="min-w-0">
            <p className="text-sm font-semibold">
              {t(
                cheque.direction === "issued"
                  ? "chequesDirectionIssued"
                  : "chequesDirectionReceived",
              )}{" "}
              · {party ?? t("chequesNoCounterparty")}
            </p>
            <p className="text-xs text-muted-foreground">
              {[
                localizeDigits(cheque.serial),
                cheque.money_account_label,
                siteLabel,
              ]
                .filter(Boolean)
                .join(" · ")}
            </p>
          </div>
        </Link>
      </Row>
    );
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle>{formatChequeDate(day.date, locale)}</CardTitle>
      </CardHeader>
      <CardContent className="flex flex-col gap-3">
        <RowList variant="inset">
          {[...day.issued, ...day.received].map(renderChequeRow)}
        </RowList>
        <div className="flex flex-wrap items-center justify-between gap-2 text-xs text-muted-foreground">
          <span>
            {t("chequeCalendarIssuedTotal")}:{" "}
            <PriceValue
              amount={minorUnitsToToman(day.issued_due_minor_units)}
              locale={locale}
            />{" "}
            {t("toman")}
          </span>
          <span>
            {t("chequeCalendarReceivedTotal")}:{" "}
            <PriceValue
              amount={minorUnitsToToman(day.received_total_minor_units)}
              locale={locale}
            />{" "}
            {t("toman")}
          </span>
          <span className="font-semibold text-foreground">
            {t("chequeCalendarAfterCheques")}:{" "}
            <PriceValue
              amount={minorUnitsToToman(
                day.balance_after_issued_cheques_minor_units,
              )}
              locale={locale}
            />{" "}
            {t("toman")}
          </span>
        </div>
      </CardContent>
    </Card>
  );
}
