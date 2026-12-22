"use client";

import type { Payslip, PayslipGeneration } from "@falak/core/api/generated";
import {
  Alert,
  AlertDescription,
  EmptyState,
  Field,
  Row,
  RowList,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import { useMemo, useState } from "react";
import Icon from "../../components/Icon";
import { InlineLoadError } from "../../components/InlineLoadError";
import { PriceValue } from "../../components/PriceValue";
import { AppListPage } from "../../components/page/AppListPage";
import { ToneBadge } from "../../components/ui";
import { useI18n } from "../../lib/i18n";
import { minorUnitsToToman } from "../../lib/payment-rules";
import { currentJalaliPeriodKey } from "../../lib/people/jalali-period";
import { useCan } from "../../shared/capabilities";
import { apiErrorMessageKey } from "../../shared/errors";
import { useGeneratePayslips, usePayslips } from "./api/payslips";
import {
  extractFractionalItems,
  type FractionalTomanItem,
  jalaliPeriodOptions,
  payslipErrorMessageKey,
  payslipStatusLabelKey,
  payslipStatusTone,
} from "./payslips/model/payslip-helpers";
import { PayslipDetailSheet } from "./payslips/PayslipDetailSheet";
import { usePeople } from "./people-provider";

type StatusFilter = "all" | Payslip["status"];

/** Server payslips register for every employee in the chosen Jalali pay period. */
export function PayrollPage() {
  const can = useCan();
  const canRead = can("people.payroll.read");
  const canManage = can("people.manage");
  const { state } = usePeople();
  const { locale, t, localizeDigits } = useI18n();

  const [period, setPeriod] = useState(() => currentJalaliPeriodKey());
  const [statusFilter, setStatusFilter] = useState<StatusFilter>("all");
  const [query, setQuery] = useState("");
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [summary, setSummary] = useState<PayslipGeneration | null>(null);
  const [genError, setGenError] = useState<string | null>(null);
  const [fractionalItems, setFractionalItems] = useState<FractionalTomanItem[]>(
    [],
  );

  const payslipsQuery = usePayslips(period, canRead);
  const generateMutation = useGeneratePayslips(period);

  const periodOptions = useMemo(
    () => jalaliPeriodOptions(currentJalaliPeriodKey(), 24),
    [],
  );

  const employeeNameById = useMemo(() => {
    const map = new Map<string, string>();
    for (const emp of state?.employees ?? []) {
      const label =
        locale === "fa"
          ? emp.nameFa || emp.name
          : emp.name || emp.nameFa || emp.id;
      map.set(emp.id, label);
    }
    return map;
  }, [state?.employees, locale]);

  const employeeName = (employeeId: string) =>
    employeeNameById.get(employeeId) ?? employeeId;

  const payslips = payslipsQuery.data?.payslips ?? [];
  const normalizedQuery = query.trim().toLocaleLowerCase();

  const filtered = useMemo(
    () =>
      payslips
        .filter((p) =>
          statusFilter === "all" ? true : p.status === statusFilter,
        )
        .filter((p) => {
          if (!normalizedQuery) return true;
          return employeeName(p.employee_id)
            .toLocaleLowerCase()
            .includes(normalizedQuery);
        }),
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [payslips, statusFilter, normalizedQuery, employeeNameById],
  );

  if (!canRead) {
    return (
      <p className="mx-auto max-w-3xl rounded-lg border border-border bg-card p-4 text-sm text-muted-foreground">
        {t("peopleStaffDenied")}
      </p>
    );
  }

  const handleGenerate = async () => {
    setGenError(null);
    setFractionalItems([]);
    setSummary(null);
    try {
      const res = await generateMutation.mutateAsync();
      setSummary(res);
    } catch (err) {
      const items = extractFractionalItems(err);
      if (items.length > 0) setFractionalItems(items);
      const key = payslipErrorMessageKey(err);
      setGenError(key ? t(key) : t(apiErrorMessageKey(err)));
    }
  };

  const selectedPayslip = payslips.find((p) => p.id === selectedId) ?? null;

  const placeholder = t("searchPeopleCount").replace(
    "{n}",
    localizeDigits(String(filtered.length)),
  );

  const activePeriodOption = periodOptions.find((o) => o.value === period);
  const activePeriodLabel = activePeriodOption
    ? `${t(activePeriodOption.monthKey)} ${activePeriodOption.year}`
    : period;

  return (
    <>
      <AppListPage
        aria-label={t("payslipsTitle")}
        search={{
          id: "payroll",
          placeholder,
          value: query,
          onValueChange: setQuery,
        }}
        addAction={
          canManage
            ? {
                label: generateMutation.isPending
                  ? t("payslipsGenerating")
                  : t("payslipsGenerate"),
                icon: <Icon name="plus" className="size-5 shrink-0" />,
                disabled: generateMutation.isPending,
                onClick: () => void handleGenerate(),
              }
            : undefined
        }
        filters={{
          chips: [],
          activeCount: statusFilter === "all" ? 0 : 1,
          sheet: {
            onReset: () => {
              setPeriod(currentJalaliPeriodKey());
              setStatusFilter("all");
            },
            resetDisabled:
              period === currentJalaliPeriodKey() && statusFilter === "all",
            fields: [
              {
                kind: "page",
                id: "period",
                label: t("payslipsPeriod"),
                summary: localizeDigits(activePeriodLabel),
                active: false,
                children: (
                  <Field
                    label={t("payslipsPeriod")}
                    htmlFor="payroll-period-select"
                    className="w-full max-w-64"
                  >
                    <Select value={period} onValueChange={setPeriod}>
                      <SelectTrigger id="payroll-period-select">
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        {periodOptions.map((opt) => (
                          <SelectItem key={opt.value} value={opt.value}>
                            {localizeDigits(`${t(opt.monthKey)} ${opt.year}`)}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                  </Field>
                ),
              },
              {
                kind: "page",
                id: "status",
                label: t("payslipsStatusAll"),
                summary:
                  statusFilter === "all"
                    ? t("payslipsStatusAll")
                    : t(payslipStatusLabelKey(statusFilter)),
                active: statusFilter !== "all",
                children: (
                  <Field
                    label={t("payslipsStatusAll")}
                    htmlFor="payroll-status-select"
                    className="w-full max-w-64"
                  >
                    <Select
                      value={statusFilter}
                      onValueChange={(v) => setStatusFilter(v as StatusFilter)}
                    >
                      <SelectTrigger id="payroll-status-select">
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="all">
                          {t("payslipsStatusAll")}
                        </SelectItem>
                        <SelectItem value="draft">
                          {t("payslipsStatusDraft")}
                        </SelectItem>
                        <SelectItem value="approved">
                          {t("payslipsStatusApproved")}
                        </SelectItem>
                        <SelectItem value="paid">
                          {t("payslipsStatusPaid")}
                        </SelectItem>
                        <SelectItem value="void">
                          {t("payslipsStatusVoid")}
                        </SelectItem>
                      </SelectContent>
                    </Select>
                  </Field>
                ),
              },
            ],
          },
        }}
      >
        {summary && (
          <Alert className="mb-3">
            <AlertDescription>
              {localizeDigits(
                t("payslipsSummary")
                  .replace("{created}", String(summary.created))
                  .replace("{refreshed}", String(summary.refreshed))
                  .replace("{locked}", String(summary.locked))
                  .replace("{unlinked}", String(summary.unlinked))
                  .replace("{inactive}", String(summary.inactive)),
              )}
            </AlertDescription>
          </Alert>
        )}

        {genError && (
          <Alert variant="destructive" className="mb-3">
            <AlertDescription>
              <p>{genError}</p>
              {fractionalItems.length > 0 && (
                <ul className="mt-2 list-disc ps-5 text-xs">
                  {fractionalItems.map((item, idx) => (
                    <li key={`${item.employeeId}-${item.field}-${idx}`}>
                      {item.employeeName || item.employeeId} — {item.field} (
                      {localizeDigits(item.amount)})
                    </li>
                  ))}
                </ul>
              )}
            </AlertDescription>
          </Alert>
        )}

        {payslipsQuery.isLoading ? (
          <p className="py-4 text-sm text-muted-foreground">
            {t("commonLoading")}
          </p>
        ) : payslipsQuery.isError ? (
          <InlineLoadError
            message={t("payslipsLoadError")}
            onRetry={() => void payslipsQuery.refetch()}
          />
        ) : filtered.length === 0 ? (
          query.trim() !== "" ? (
            <EmptyState title={t("peopleNoMatch")} />
          ) : (
            <EmptyState title={t("payslipsEmpty")} />
          )
        ) : (
          <RowList variant="flush">
            {filtered.map((payslip) => {
              const name = employeeName(payslip.employee_id);
              return (
                <Row
                  key={payslip.id}
                  onPress={() => setSelectedId(payslip.id)}
                  leading={
                    <ToneBadge tone={payslipStatusTone(payslip.status)}>
                      {t(payslipStatusLabelKey(payslip.status))}
                    </ToneBadge>
                  }
                  trailing={
                    <PriceValue
                      amount={minorUnitsToToman(payslip.net_minor_units)}
                      locale={locale}
                    />
                  }
                >
                  <div className="flex min-h-11 min-w-0 flex-1 flex-col justify-center gap-0.5 py-1.5">
                    <span className="truncate font-medium">{name}</span>
                    <span className="inline-flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
                      <span>
                        {t("payslipsGross")}:{" "}
                        <PriceValue
                          amount={minorUnitsToToman(payslip.gross_minor_units)}
                          locale={locale}
                        />
                      </span>
                      <span>
                        {t("payslipsDeductions")}:{" "}
                        <PriceValue
                          amount={minorUnitsToToman(
                            payslip.deduction_minor_units,
                          )}
                          locale={locale}
                        />
                      </span>
                    </span>
                  </div>
                </Row>
              );
            })}
          </RowList>
        )}
      </AppListPage>

      <PayslipDetailSheet
        payslipId={selectedId}
        period={period}
        employeeName={
          selectedPayslip ? employeeName(selectedPayslip.employee_id) : ""
        }
        onClose={() => setSelectedId(null)}
      />
    </>
  );
}
