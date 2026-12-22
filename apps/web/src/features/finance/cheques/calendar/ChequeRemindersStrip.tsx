"use client";

import { Badge, Button, Row, RowList } from "@manovaspace/ui";
import Link from "next/link";
import { PriceValue } from "../../../../components/PriceValue";
import { useI18n } from "../../../../lib/i18n";
import { minorUnitsToToman } from "../../../../lib/payment-rules";
import { useCan } from "../../../../shared/capabilities";
import { useChequeReminders } from "../api/calendar";
import {
  type ReminderRowKind,
  visibleReminderRows,
} from "./model/calendar-helpers";

const REMINDER_LABEL_KEYS: Record<
  ReminderRowKind,
  | "remindersIssuedShort"
  | "remindersReceivedToday"
  | "remindersDelivered"
  | "remindersGuarantees"
> = {
  issued_due_short_balance: "remindersIssuedShort",
  received_due_today_undeposited: "remindersReceivedToday",
  delivered_unregistered_sayad: "remindersDelivered",
  overdue_guarantees: "remindersGuarantees",
};

/** Compact cheque reminder strip shown above the `/finance` home tiles. */
export function ChequeRemindersStrip({ siteId }: { siteId?: string }) {
  const { locale, t, localizeDigits } = useI18n();
  const can = useCan();
  const canRead = can("finance.cheques.read");
  const canGuarantees = can("finance.guarantees.manage");
  const query = useChequeReminders(siteId, canRead);

  if (!canRead || query.isPending) return null;

  if (query.isError) {
    return (
      <div className="flex items-center justify-between gap-2 rounded-md border border-border px-3 py-2 text-xs text-muted-foreground">
        <span>{t("remindersLoadError")}</span>
        <Button
          type="button"
          variant="ghost"
          size="sm"
          onClick={() => void query.refetch()}
        >
          {t("retry")}
        </Button>
      </div>
    );
  }

  if (!query.data) return null;
  const rows = visibleReminderRows(query.data, canGuarantees);
  if (rows.length === 0) return null;

  return (
    <section aria-label={t("remindersTitle")} className="flex flex-col gap-2">
      <h2 className="m-0 text-sm font-semibold">{t("remindersTitle")}</h2>
      <RowList variant="inset">
        {rows.map((item) => (
          <Row
            key={item.kind}
            asChild
            leading={
              <Badge variant="secondary">
                {localizeDigits(String(item.count))}
              </Badge>
            }
            trailing={
              item.shortfallMinorUnits ? (
                <span className="text-xs text-muted-foreground">
                  {t("remindersShortfall")}{" "}
                  <PriceValue
                    amount={minorUnitsToToman(item.shortfallMinorUnits)}
                    locale={locale}
                  />{" "}
                  {t("toman")}
                </span>
              ) : undefined
            }
          >
            <Link
              href={item.href}
              className="flex min-h-11 items-center py-1.5"
            >
              {t(REMINDER_LABEL_KEYS[item.kind])}
            </Link>
          </Row>
        ))}
      </RowList>
    </section>
  );
}
