"use client";

import type { CurrentAccountSummary } from "@falak/core/api/generated";
import {
  Badge,
  Button,
  EmptyState,
  Field,
  Row,
  RowList,
  Stat,
} from "@manovaspace/ui";
import { useDelayedLoading } from "@manovaspace/ui/loading";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { InlineLoadError } from "../../components/InlineLoadError";
import { SKELETON_DELAY_MS } from "../../components/loading/min-skeleton";
import { OptionalWheelDatePicker } from "../../components/OptionalWheelDatePicker";
import ResponsiveSheet from "../../components/Sheet";
import { useI18n } from "../../lib/i18n";
import {
  canReadParties,
  currentAccountBalanceToman,
  currentAccountDirectionLabelKey,
  currentAccountMovementKindLabelKey,
} from "../../lib/party-rules";
import { canRecordPayments } from "../../lib/payment-rules";
import { useCan } from "../../shared/capabilities";
import { isNotFound } from "../../shared/errors";
import { formatDateTime } from "../../shared/format-date";
import { useAdvanceSummary } from "../people";
import { useCurrentAccountDetail } from "./api/current-accounts";
import { usePartyDetail } from "./api/parties";
import { SignedTomanValue } from "./CurrentAccountAmount";
import { PartyFactsSkeleton } from "./PartyFactsSkeleton";
import { PartyRowsSkeleton } from "./PartyRows";

/**
 * Detail sheet for one person's derived current account balance and chronological
 * movements with optional Gregorian/Jalali date-window filter.
 */
export function CurrentAccountDetailSheet({
  partyId,
  row,
  onClose,
  onMissing,
}: {
  partyId: string | null;
  row: CurrentAccountSummary | undefined;
  onClose: () => void;
  onMissing: () => void;
}) {
  const { t, locale } = useI18n();
  const router = useRouter();
  const can = useCan();
  const allowPartyRead = canReadParties(can);
  const allowRecordPayment = canRecordPayments(can);
  const allowPayrollRead = can("people.payroll.read");
  const [fromDate, setFromDate] = useState("");
  const [toDate, setToDate] = useState("");

  const detail = useCurrentAccountDetail(
    partyId ?? "",
    {
      ...(fromDate ? { from: fromDate } : {}),
      ...(toDate ? { to: toDate } : {}),
    },
    partyId !== null,
  );
  const advanceSummary = useAdvanceSummary(
    partyId ?? "",
    partyId !== null && allowPayrollRead,
  );
  const partyDetail = usePartyDetail(
    partyId ?? "",
    partyId !== null && allowPartyRead && !row?.display_name,
  );

  useEffect(() => {
    if (isNotFound(detail.error)) {
      onMissing();
    }
  }, [detail.error, onMissing]);

  const handleClose = () => {
    setFromDate("");
    setToDate("");
    onClose();
  };

  const data = detail.data;
  const displayName =
    row?.display_name ??
    partyDetail.data?.display_name ??
    t("sectionCurrentAccounts");
  const direction = data?.direction ?? row?.direction;
  const balanceMinor = data?.balance_minor_units ?? row?.balance_minor_units;
  const balanceToman =
    balanceMinor !== undefined ? currentAccountBalanceToman(balanceMinor) : 0;
  const canSettle =
    Boolean(partyId) &&
    allowRecordPayment &&
    Boolean(direction) &&
    direction !== "settled" &&
    balanceToman !== 0;
  const advanceToman =
    allowPayrollRead && advanceSummary.data
      ? currentAccountBalanceToman(advanceSummary.data.unsettled_minor_units)
      : 0;
  const showAdvanceBalance = allowPayrollRead && advanceToman > 0;
  const staffHref = advanceSummary.data?.employee_id
    ? `/people/staff/${encodeURIComponent(advanceSummary.data.employee_id)}`
    : "/people/staff";
  const scope = data?.scope;
  const pending = detail.isPending && !data;
  const showSkeleton = useDelayedLoading(pending, SKELETON_DELAY_MS);

  return (
    <ResponsiveSheet
      variant="full"
      title={displayName}
      open={partyId !== null}
      onClose={handleClose}
      focusKey={partyId ?? "closed"}
    >
      <div className="flex flex-col gap-4">
        {showSkeleton && !row ? (
          <PartyFactsSkeleton cells={["half", "half", "full"]} />
        ) : balanceMinor !== undefined && direction ? (
          <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
            <Stat
              label={t("currentAccountCurrentBalance")}
              value={
                <span className="inline-flex items-baseline gap-1">
                  <SignedTomanValue
                    amount={currentAccountBalanceToman(balanceMinor)}
                    locale={locale}
                  />
                  <span>{t("toman")}</span>
                </span>
              }
              description={t(currentAccountDirectionLabelKey(direction))}
            />
            {data ? (
              <Stat
                label={t("currentAccountOpeningBalance")}
                value={
                  <span className="inline-flex items-baseline gap-1">
                    <SignedTomanValue
                      amount={currentAccountBalanceToman(
                        data.opening_balance_minor_units,
                      )}
                      locale={locale}
                    />
                    <span>{t("toman")}</span>
                  </span>
                }
                description={
                  scope === "sites"
                    ? `${t("currentAccountScope")}: ${t("currentAccountScopeSites")}`
                    : `${t("currentAccountScope")}: ${t("currentAccountScopeOrg")}`
                }
              />
            ) : null}
          </div>
        ) : (
          detail.isError && (
            <InlineLoadError
              message={t("partyLoadFailed")}
              onRetry={() => void detail.refetch()}
            />
          )
        )}

        {showAdvanceBalance && (
          <div className="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-border px-3 py-2.5">
            <div className="flex min-w-0 flex-col gap-0.5">
              <span className="text-xs text-muted-foreground">
                {t("currentAccountAdvanceBalance")}
              </span>
              <span className="inline-flex items-baseline gap-1 text-sm font-semibold text-foreground tabular-nums">
                <SignedTomanValue amount={advanceToman} locale={locale} />
                <span>{t("toman")}</span>
              </span>
            </div>
            <Button
              type="button"
              variant="outline"
              size="touch"
              onClick={() => {
                handleClose();
                router.push(staffHref);
              }}
            >
              {t("currentAccountOpenStaff")}
            </Button>
          </div>
        )}

        {partyId && (allowPartyRead || canSettle) && (
          <div className="flex flex-wrap gap-2">
            {canSettle && direction && (
              <Button
                type="button"
                size="touch"
                onClick={() => {
                  const settleDir =
                    direction === "business_owes" ? "out" : "in";
                  const settleAmount = Math.abs(balanceToman);
                  handleClose();
                  router.push(
                    `/finance/payments?record=1&party=${encodeURIComponent(partyId)}&direction=${settleDir}&amount=${settleAmount}`,
                  );
                }}
              >
                {t("currentAccountSettle")}
              </Button>
            )}
            {allowPartyRead && (
              <Button
                type="button"
                variant="outline"
                size="touch"
                onClick={() => {
                  handleClose();
                  router.push(
                    `/org/parties?open=${encodeURIComponent(partyId)}`,
                  );
                }}
              >
                {t("currentAccountOpenParty")}
              </Button>
            )}
          </div>
        )}

        <section className="flex flex-col gap-3 rounded-xl border border-border p-3">
          <h3 className="m-0 text-sm font-semibold text-foreground">
            {t("currentAccountDateFilterTitle")}
          </h3>
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <Field label={t("currentAccountDateFrom")}>
              <OptionalWheelDatePicker
                value={fromDate}
                onChange={setFromDate}
                placeholder={t("currentAccountDateFrom")}
                className="max-lg:min-h-11 max-lg:[&_button]:min-h-11"
              />
            </Field>
            <Field label={t("currentAccountDateTo")}>
              <OptionalWheelDatePicker
                value={toDate}
                onChange={setToDate}
                placeholder={t("currentAccountDateTo")}
                className="max-lg:min-h-11 max-lg:[&_button]:min-h-11"
              />
            </Field>
          </div>
        </section>

        <section className="flex flex-col gap-2">
          <div className="flex items-center justify-between gap-2">
            <h3 className="m-0 text-sm font-semibold text-foreground">
              {t("currentAccountMovementsTitle")}
            </h3>
            {data && (
              <Badge variant="secondary">{String(data.movements.length)}</Badge>
            )}
          </div>

          {showSkeleton ? (
            <PartyRowsSkeleton rows={4} />
          ) : detail.isError && !data ? (
            <InlineLoadError
              message={t("partyLoadFailed")}
              onRetry={() => void detail.refetch()}
            />
          ) : pending ? null : !data || data.movements.length === 0 ? (
            <EmptyState title={t("currentAccountMovementsEmpty")} />
          ) : (
            <RowList variant="flush">
              {data.movements.map((move, index) => {
                const entryId = move.entry_id;
                return (
                  <Row
                    key={`${move.occurred_at}-${move.kind}-${index}`}
                    chevron={Boolean(entryId)}
                    onPress={
                      entryId
                        ? () => {
                            handleClose();
                            router.push(
                              `/finance/expenses?open=${encodeURIComponent(entryId)}`,
                            );
                          }
                        : undefined
                    }
                  >
                    <div className="flex w-full min-w-0 flex-col gap-1 py-2.5 text-start">
                      <div className="flex min-w-0 items-center justify-between gap-2">
                        <span className="min-w-0 break-words text-sm font-semibold text-foreground">
                          {move.title?.trim() ||
                            t(currentAccountMovementKindLabelKey(move.kind))}
                        </span>
                        <span className="shrink-0 text-sm font-semibold text-foreground tabular-nums">
                          <SignedTomanValue
                            amount={currentAccountBalanceToman(
                              move.amount_minor_units,
                            )}
                            locale={locale}
                          />{" "}
                          {t("toman")}
                        </span>
                      </div>
                      <div className="flex min-w-0 flex-wrap items-center justify-between gap-2 text-xs text-muted-foreground">
                        <span>
                          {t(currentAccountMovementKindLabelKey(move.kind))} ·{" "}
                          {formatDateTime(move.occurred_at, locale, {
                            time: false,
                            short: true,
                          })}
                        </span>
                        <span className="tabular-nums">
                          {t("currentAccountRunningBalance")}:{" "}
                          <SignedTomanValue
                            amount={currentAccountBalanceToman(
                              move.running_balance_minor_units,
                            )}
                            locale={locale}
                          />{" "}
                          {t("toman")}
                        </span>
                      </div>
                    </div>
                  </Row>
                );
              })}
            </RowList>
          )}
        </section>
      </div>
    </ResponsiveSheet>
  );
}
