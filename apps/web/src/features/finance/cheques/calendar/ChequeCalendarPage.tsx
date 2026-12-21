"use client";

import {
  Alert,
  AlertDescription,
  Button,
  Card,
  CardContent,
  EmptyState,
} from "@manovaspace/ui";
import { useSearchParams } from "next/navigation";
import { useEffect, useMemo, useState } from "react";
import Icon from "../../../../components/Icon";
import { InlineLoadError } from "../../../../components/InlineLoadError";
import NotAllowed from "../../../../components/NotAllowed";
import { OptionalWheelDatePicker } from "../../../../components/OptionalWheelDatePicker";
import { PriceValue } from "../../../../components/PriceValue";
import {
  AppListPage,
  type AppListPageFilters,
} from "../../../../components/page/AppListPage";
import { useI18n } from "../../../../lib/i18n";
import { singleField } from "../../../../lib/list/filter-fields";
import { minorUnitsToToman } from "../../../../lib/payment-rules";
import { useCan } from "../../../../shared/capabilities";
import { isForbidden, isNotFound } from "../../../../shared/errors";
import { useMoneyAccounts } from "../../api/money-accounts";
import { useChequeCalendar, useChequeSites } from "../api/calendar";
import { ChequeSectionNav } from "../ChequeSectionNav";
import { CalendarDayCard } from "./CalendarDayCard";
import {
  type CalendarDirectionFilter,
  defaultCalendarRange,
  filterCalendarDays,
} from "./model/calendar-helpers";

/** Date-grouped cheque cash-flow calendar at `/finance/cheques/calendar`. */
export default function ChequeCalendarPage() {
  const { locale, t, localizeDigits } = useI18n();
  const can = useCan();
  const params = useSearchParams();
  const allowed = can("finance.cheques.read");
  const canAccounts = can("finance.accounts.read");
  const canSites = can("structure.sites.read");

  const initialRange = useMemo(() => defaultCalendarRange(), []);
  const [fromDate, setFromDate] = useState(initialRange.from);
  const [toDate, setToDate] = useState(initialRange.to);
  const [accountId, setAccountId] = useState<string>(
    () => params.get("account") ?? "",
  );
  const [siteId, setSiteId] = useState<string>(() => params.get("site") ?? "");
  const [direction, setDirection] = useState<CalendarDirectionFilter>("all");
  const [scopeResetNotice, setScopeResetNotice] = useState(false);

  const accounts = useMoneyAccounts({ enabled: allowed && canAccounts });
  const sites = useChequeSites(allowed && canSites);
  const calendar = useChequeCalendar(
    {
      from: fromDate,
      to: toDate,
      ...(accountId ? { money_account_id: accountId } : {}),
      ...(siteId ? { site_id: siteId } : {}),
    },
    allowed,
  );

  useEffect(() => {
    if (!calendar.error) return;
    if (
      (isForbidden(calendar.error) || isNotFound(calendar.error)) &&
      (accountId || siteId)
    ) {
      setAccountId("");
      setSiteId("");
      setScopeResetNotice(true);
    }
  }, [calendar.error, accountId, siteId]);

  if (!allowed) return <NotAllowed />;

  const siteNames = new Map(
    (sites.data ?? []).map((s) => [s.id, s.name] as const),
  );
  const days = filterCalendarDays(calendar.data?.days ?? [], direction);

  const clearAll = () => {
    setFromDate(initialRange.from);
    setToDate(initialRange.to);
    setAccountId("");
    setSiteId("");
    setDirection("all");
    setScopeResetNotice(false);
  };

  const chips: AppListPageFilters["chips"] = [];
  if (direction !== "all") {
    chips.push({
      id: "direction",
      label: t(
        direction === "issued"
          ? "chequesDirectionIssued"
          : "chequesDirectionReceived",
      ),
      onRemove: () => setDirection("all"),
    });
  }
  if (accountId) {
    const acc = (accounts.data ?? []).find((a) => a.id === accountId);
    chips.push({
      id: "account",
      label: acc?.label ?? t("chequesAccountFilter"),
      onRemove: () => setAccountId(""),
    });
  }
  if (siteId) {
    chips.push({
      id: "site",
      label: siteNames.get(siteId) ?? t("chequeCalendarSite"),
      onRemove: () => setSiteId(""),
    });
  }

  const filterConfig: AppListPageFilters = {
    chips,
    activeCount: chips.length,
    onClearChips: clearAll,
    resultCount: days.length,
    sheet: {
      onReset: clearAll,
      fields: [
        singleField<CalendarDirectionFilter>({
          id: "direction",
          label: t("chequeCalendarDirection"),
          options: [
            { value: "all", label: t("chequeCalendarAllDirections") },
            { value: "issued", label: t("chequesDirectionIssued") },
            { value: "received", label: t("chequesDirectionReceived") },
          ],
          value: direction,
          allValue: "all",
          onChange: setDirection,
        }),
        ...(canAccounts
          ? [
              singleField<string>({
                id: "account",
                label: t("chequesAccountFilter"),
                options: [
                  { value: "", label: t("chequesAllAccounts") },
                  ...(accounts.data ?? []).map((a) => ({
                    value: a.id,
                    label: a.label,
                  })),
                ],
                value: accountId,
                allValue: "",
                onChange: setAccountId,
              }),
            ]
          : []),
        ...(canSites
          ? [
              singleField<string>({
                id: "site",
                label: t("chequeCalendarSite"),
                options: [
                  { value: "", label: t("chequeCalendarAllSites") },
                  ...(sites.data ?? []).map((s) => ({
                    value: s.id,
                    label: s.name,
                  })),
                ],
                value: siteId,
                allValue: "",
                onChange: setSiteId,
              }),
            ]
          : []),
      ],
    },
  };

  return (
    <AppListPage
      aria-label={t("chequeCalendarTitle")}
      searchHidden
      lead={<ChequeSectionNav active="calendar" />}
      search={{
        id: "cheque-calendar-search",
        placeholder: t("chequeCalendarTitle"),
        value: "",
        onValueChange: () => undefined,
      }}
      filters={filterConfig}
    >
      <div className="flex flex-col gap-4">
        {scopeResetNotice && (
          <Alert>
            <AlertDescription>{t("chequeCalendarScopeReset")}</AlertDescription>
          </Alert>
        )}

        <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <OptionalWheelDatePicker
            placeholder={t("chequeCalendarFrom")}
            value={fromDate}
            onChange={(next) => {
              if (next) setFromDate(next);
            }}
          />
          <OptionalWheelDatePicker
            placeholder={t("chequeCalendarTo")}
            value={toDate}
            onChange={(next) => {
              if (next) setToDate(next);
            }}
          />
        </div>

        {calendar.data && (
          <Card>
            <CardContent className="grid grid-cols-1 gap-3 sm:grid-cols-3">
              <div>
                <p className="m-0 text-xs text-muted-foreground">
                  {t("chequeCalendarBalanceNow")}
                </p>
                <p className="m-0 text-base font-semibold">
                  <PriceValue
                    amount={minorUnitsToToman(
                      calendar.data.current_balance_minor_units,
                    )}
                    locale={locale}
                  />{" "}
                  {t("toman")}
                </p>
              </div>
              <div>
                <p className="m-0 text-xs text-muted-foreground">
                  {t("chequeCalendarPriorDue")}
                </p>
                <p className="m-0 text-base font-semibold">
                  <PriceValue
                    amount={minorUnitsToToman(
                      calendar.data.prior_due_issued_minor_units,
                    )}
                    locale={locale}
                  />{" "}
                  {t("toman")}
                </p>
              </div>
              <div>
                <p className="m-0 text-xs text-muted-foreground">
                  {t("chequeCalendarOpeningBalance")}
                </p>
                <p className="m-0 text-base font-semibold">
                  <PriceValue
                    amount={minorUnitsToToman(
                      calendar.data.opening_balance_minor_units,
                    )}
                    locale={locale}
                  />{" "}
                  {t("toman")}
                </p>
              </div>
            </CardContent>
          </Card>
        )}

        {calendar.isPending ? (
          <div className="flex flex-col gap-3" aria-busy="true">
            <div className="h-24 w-full rounded-md bg-muted" />
            <div className="h-24 w-full rounded-md bg-muted" />
          </div>
        ) : calendar.isError ? (
          <InlineLoadError
            message={t("chequeCalendarLoadError")}
            onRetry={() => void calendar.refetch()}
          />
        ) : days.length === 0 ? (
          <EmptyState
            icon={<Icon name="receipt" className="size-7" />}
            title={t("chequeCalendarEmpty")}
            action={
              <Button
                type="button"
                variant="outline"
                size="touch"
                onClick={() => {
                  const base = new Date(`${toDate}T12:00:00Z`);
                  const nextTo = new Date(
                    base.getTime() + 30 * 24 * 60 * 60 * 1000,
                  );
                  setToDate(
                    nextTo.toLocaleDateString("en-CA", {
                      timeZone: "Asia/Tehran",
                    }),
                  );
                }}
              >
                {t("chequeCalendarShowMore")}
              </Button>
            }
          />
        ) : (
          <div className="flex flex-col gap-4">
            {days.map((day) => (
              <CalendarDayCard key={day.date} day={day} siteNames={siteNames} />
            ))}
          </div>
        )}
      </div>
    </AppListPage>
  );
}
