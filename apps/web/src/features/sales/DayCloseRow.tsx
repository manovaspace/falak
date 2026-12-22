"use client";

import type { DayClose } from "@falak/core/api/generated";
import {
  Badge,
  Row,
  TableCell,
  TableRow,
  TableRowAction,
} from "@manovaspace/ui";
import { PriceValue } from "../../components/PriceValue";
import { useI18n } from "../../lib/i18n";
import { formatDateTime } from "../../shared/format-date";
import { differenceKind } from "./model/day-close-math";
import { minorToToman } from "./model/money";

export type DayCloseRowProps = {
  dayClose: DayClose;
  siteName: string;
  onOpen: (id: string) => void;
};

/** Surplus and shortage are both differences; zero reads as balanced. */
export function DayCloseDifference({ amount }: { amount: number | null }) {
  const { t, localizeDigits } = useI18n();
  if (amount === null) return <span className="text-muted-foreground">—</span>;
  const kind = differenceKind(amount);
  if (kind === "zero") {
    return (
      <span className="text-xs text-muted-foreground">
        {t("dayCloseBalanced")}
      </span>
    );
  }
  const value = localizeDigits(
    String(minorToToman(Math.abs(amount)).toLocaleString("en-US")),
  );
  const text =
    kind === "surplus"
      ? t("dayCloseSurplus").replace("{amount}", value)
      : t("dayCloseShortage").replace("{amount}", value);
  // Surplus uses the primary tone and shortage the destructive one (decision 2026-11-15).
  return (
    <span
      className={
        kind === "surplus"
          ? "text-xs font-semibold text-primary"
          : "text-xs font-semibold text-destructive"
      }
    >
      {text}
    </span>
  );
}

export function DayCloseStatusBadge({
  status,
}: {
  status: DayClose["status"];
}) {
  const { t } = useI18n();
  return (
    <Badge variant={status === "open" ? "outline" : "secondary"}>
      {status === "open" ? t("dayCloseStatusOpen") : t("dayCloseStatusClosed")}
    </Badge>
  );
}

/** Jalali business date in the list, shown in the business time zone. */
export function businessDateLabel(date: string, locale: "fa" | "en"): string {
  return formatDateTime(date, locale, { time: false });
}

export function DayCloseMobileRow({
  dayClose,
  siteName,
  onOpen,
}: DayCloseRowProps) {
  const { locale } = useI18n();
  return (
    <Row
      data-row-id={dayClose.id}
      onPress={() => onOpen(dayClose.id)}
      trailing={<DayCloseStatusBadge status={dayClose.status} />}
    >
      <div className="flex min-h-11 min-w-0 flex-col justify-center gap-1 py-1.5">
        <span className="truncate text-sm font-semibold text-foreground">
          {siteName} · {businessDateLabel(dayClose.business_date, locale)}
        </span>
        <span className="flex flex-wrap items-center gap-2 text-xs text-muted-foreground tabular-nums">
          <PriceValue
            amount={minorToToman(dayClose.total_minor)}
            locale={locale}
          />
          <DayCloseDifference amount={dayClose.over_short_minor ?? null} />
        </span>
      </div>
    </Row>
  );
}

export function DayCloseTableRow({
  dayClose,
  siteName,
  onOpen,
}: DayCloseRowProps) {
  const { locale } = useI18n();
  return (
    <TableRow data-row-id={dayClose.id} interactive>
      <TableCell>
        <TableRowAction onClick={() => onOpen(dayClose.id)}>
          {businessDateLabel(dayClose.business_date, locale)}
        </TableRowAction>
      </TableCell>
      <TableCell className="truncate">{siteName}</TableCell>
      <TableCell>
        <DayCloseStatusBadge status={dayClose.status} />
      </TableCell>
      <TableCell>
        <PriceValue
          amount={minorToToman(dayClose.total_minor)}
          locale={locale}
        />
      </TableCell>
      <TableCell>
        <DayCloseDifference amount={dayClose.over_short_minor ?? null} />
      </TableCell>
    </TableRow>
  );
}
