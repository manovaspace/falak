"use client";

import type { WorkLog } from "@falak/core/api/generated";
import {
  Alert,
  AlertDescription,
  Button,
  DataValue,
  EmptyState,
  Field,
  Input,
  Row,
  RowList,
  SegmentedControl,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import { useMemo, useState } from "react";
import Icon from "../../../components/Icon";
import { InlineLoadError } from "../../../components/InlineLoadError";
import NotAllowed from "../../../components/NotAllowed";
import { AppListPage } from "../../../components/page/AppListPage";
import ResponsiveSheet from "../../../components/Sheet";
import { ToneBadge } from "../../../components/ui";
import { useI18n } from "../../../lib/i18n";
import { currentJalaliPeriodKey } from "../../../lib/people/jalali-period";
import { useCan } from "../../../shared/capabilities";
import { apiErrorMessageKey } from "../../../shared/errors";
import {
  useHourlyDailyStaffLookup,
  useVoidWorkLog,
  useWorkLogSites,
  useWorkLogs,
} from "../api/work-logs";
import {
  formatWorkLogQuantity,
  groupWorkLogsByDate,
  workLogEngagementType,
  workLogErrorKey,
  workLogPeriodOptions,
} from "./model/work-log-helpers";
import { WorkLogRecordSheet } from "./WorkLogRecordSheet";

type TypeFilter = "all" | "hourly" | "daily";

/** Site-scoped hourly/daily work logs page at `/people/work-logs` (no money shown). */
export default function WorkLogsPage() {
  const { t, localizeDigits } = useI18n();
  const can = useCan();
  const canRecord = can("people.work_logs.record");

  const [period, setPeriod] = useState(() => currentJalaliPeriodKey());
  const [siteId, setSiteId] = useState<string>("all");
  const [typeFilter, setTypeFilter] = useState<TypeFilter>("all");
  const [query, setQuery] = useState("");
  const [recordOpen, setRecordOpen] = useState(false);
  const [voidTarget, setVoidTarget] = useState<WorkLog | null>(null);
  const [voidReason, setVoidReason] = useState("");
  const [voidError, setVoidError] = useState<string | null>(null);

  const logsQuery = useWorkLogs(period, canRecord);
  const sitesQuery = useWorkLogSites(canRecord);
  const hourlyStaff = useHourlyDailyStaffLookup("", "hourly", canRecord);
  const dailyStaff = useHourlyDailyStaffLookup("", "daily", canRecord);
  const voidMutation = useVoidWorkLog(period);

  const periodOptions = useMemo(
    () => workLogPeriodOptions(currentJalaliPeriodKey(), 24),
    [],
  );

  const sites = sitesQuery.data ?? [];
  const siteNameById = useMemo(
    () => new Map(sites.map((s) => [s.id, s.name])),
    [sites],
  );

  const partyNameById = useMemo(() => {
    const map = new Map<string, string>();
    for (const p of hourlyStaff.data?.items ?? []) map.set(p.id, p.name);
    for (const p of dailyStaff.data?.items ?? []) map.set(p.id, p.name);
    return map;
  }, [hourlyStaff.data?.items, dailyStaff.data?.items]);

  const rawLogs = logsQuery.data?.items ?? [];
  const normalizedQuery = query.trim().toLocaleLowerCase();

  const filtered = useMemo(
    () =>
      rawLogs
        .filter((l) => (siteId === "all" ? true : l.site_id === siteId))
        .filter((l) =>
          typeFilter === "all" ? true : workLogEngagementType(l) === typeFilter,
        )
        .filter((l) => {
          if (!normalizedQuery) return true;
          const name = partyNameById.get(l.party_id) ?? l.party_id;
          return name.toLocaleLowerCase().includes(normalizedQuery);
        }),
    [rawLogs, siteId, typeFilter, normalizedQuery, partyNameById],
  );

  const groups = useMemo(() => groupWorkLogsByDate(filtered), [filtered]);

  if (!canRecord) {
    return <NotAllowed />;
  }

  const handleVoidSubmit = async () => {
    if (!voidTarget) return;
    const trimmed = voidReason.trim();
    if (!trimmed) {
      setVoidError(t("workLogReasonRequired"));
      return;
    }
    setVoidError(null);
    try {
      await voidMutation.mutateAsync({ id: voidTarget.id, reason: trimmed });
      setVoidTarget(null);
      setVoidReason("");
    } catch (err) {
      const key = workLogErrorKey(err);
      setVoidError(key ? t(key) : t(apiErrorMessageKey(err)));
    }
  };

  const activePeriodOption = periodOptions.find((o) => o.value === period);
  const activePeriodLabel = activePeriodOption
    ? `${t(activePeriodOption.monthKey)} ${activePeriodOption.year}`
    : period;

  const placeholder = t("workLogCount").replace(
    "{count}",
    localizeDigits(String(filtered.length)),
  );

  return (
    <>
      <AppListPage
        aria-label={t("workLogTitle")}
        search={{
          id: "work-logs",
          placeholder,
          value: query,
          onValueChange: setQuery,
        }}
        addAction={{
          label: t("workLogRecord"),
          icon: <Icon name="plus" className="size-5 shrink-0" />,
          disabled: sites.length === 0,
          onClick: () => setRecordOpen(true),
        }}
        filters={{
          chips: [],
          activeCount: siteId !== "all" ? 1 : 0,
          sheet: {
            onReset: () => {
              setPeriod(currentJalaliPeriodKey());
              setSiteId("all");
            },
            resetDisabled:
              period === currentJalaliPeriodKey() && siteId === "all",
            fields: [
              {
                kind: "page",
                id: "period",
                label: t("workLogPeriod"),
                summary: localizeDigits(activePeriodLabel),
                active: false,
                children: (
                  <Field
                    label={t("workLogPeriod")}
                    htmlFor="worklog-period-select"
                    className="w-full max-w-64"
                  >
                    <Select value={period} onValueChange={setPeriod}>
                      <SelectTrigger id="worklog-period-select">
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
              ...(sites.length > 1
                ? [
                    {
                      kind: "page" as const,
                      id: "site",
                      label: t("workLogSite"),
                      summary:
                        siteId === "all"
                          ? t("workLogAll")
                          : (siteNameById.get(siteId) ?? siteId),
                      active: siteId !== "all",
                      children: (
                        <Field
                          label={t("workLogSite")}
                          htmlFor="worklog-filter-site"
                          className="w-full max-w-64"
                        >
                          <Select value={siteId} onValueChange={setSiteId}>
                            <SelectTrigger id="worklog-filter-site">
                              <SelectValue />
                            </SelectTrigger>
                            <SelectContent>
                              <SelectItem value="all">
                                {t("workLogAll")}
                              </SelectItem>
                              {sites.map((s) => (
                                <SelectItem key={s.id} value={s.id}>
                                  {s.name}
                                </SelectItem>
                              ))}
                            </SelectContent>
                          </Select>
                        </Field>
                      ),
                    },
                  ]
                : []),
            ],
          },
        }}
      >
        <div className="mb-3">
          <SegmentedControl
            aria-label={t("workLogTitle")}
            value={typeFilter}
            onChange={(v) => setTypeFilter(v as TypeFilter)}
            options={[
              { value: "hourly", label: t("workLogHourly") },
              { value: "daily", label: t("workLogDaily") },
              { value: "all", label: t("workLogAll") },
            ]}
          />
        </div>

        {logsQuery.isLoading ? (
          <p className="py-4 text-sm text-muted-foreground">
            {t("commonLoading")}
          </p>
        ) : logsQuery.isError ? (
          <InlineLoadError
            message={t("workLogLoadError")}
            onRetry={() => void logsQuery.refetch()}
          />
        ) : groups.length === 0 ? (
          rawLogs.length === 0 ? (
            <EmptyState title={t("workLogEmpty")} />
          ) : (
            <EmptyState title={t("workLogFilteredEmpty")} />
          )
        ) : (
          <div className="flex flex-col gap-4">
            {groups.map((group) => (
              <section key={group.date} className="flex flex-col gap-1">
                <h2 className="px-1 text-xs font-medium text-muted-foreground">
                  <DataValue>{localizeDigits(group.date)}</DataValue>
                </h2>
                <RowList variant="flush">
                  {group.items.map((log) => {
                    const name =
                      partyNameById.get(log.party_id) ?? log.party_id;
                    const siteName =
                      siteNameById.get(log.site_id) ?? log.site_id;
                    const kind = workLogEngagementType(log);
                    const isVoided = Boolean(log.voided_at);
                    return (
                      <Row
                        key={log.id}
                        leading={
                          <ToneBadge tone={isVoided ? "danger" : "neutral"}>
                            {isVoided
                              ? t("workLogVoided")
                              : kind === "hourly"
                                ? t("workLogHourly")
                                : t("workLogDaily")}
                          </ToneBadge>
                        }
                        trailing={
                          <div className="flex items-center gap-2">
                            <DataValue>
                              {formatWorkLogQuantity(log, t, localizeDigits)}
                            </DataValue>
                            {!isVoided && (
                              <Button
                                type="button"
                                size="touch"
                                variant="ghost"
                                onClick={() => {
                                  setVoidTarget(log);
                                  setVoidReason("");
                                  setVoidError(null);
                                }}
                              >
                                {t("workLogVoid")}
                              </Button>
                            )}
                          </div>
                        }
                      >
                        <div className="flex min-w-0 flex-1 flex-col gap-0.5">
                          <span className="truncate font-medium">{name}</span>
                          <span className="truncate text-xs text-muted-foreground">
                            {siteName}
                            {log.note ? ` · ${log.note}` : ""}
                          </span>
                        </div>
                      </Row>
                    );
                  })}
                </RowList>
              </section>
            ))}
          </div>
        )}
      </AppListPage>

      <WorkLogRecordSheet
        open={recordOpen}
        onClose={() => setRecordOpen(false)}
        period={period}
        sites={sites}
        initialSiteId={siteId !== "all" ? siteId : (sites[0]?.id ?? "")}
      />

      {voidTarget && (
        <ResponsiveSheet
          open
          onClose={() => setVoidTarget(null)}
          title={t("workLogVoid")}
        >
          <div className="flex flex-col gap-3">
            {voidError && (
              <Alert variant="destructive">
                <AlertDescription>{voidError}</AlertDescription>
              </Alert>
            )}
            <Field label={t("workLogVoidReason")} htmlFor="worklog-void-reason">
              <Input
                id="worklog-void-reason"
                size="touch"
                value={voidReason}
                onChange={(e) => setVoidReason(e.target.value)}
              />
            </Field>
            <div className="flex items-center justify-end gap-2">
              <Button
                type="button"
                size="touch"
                variant="outline"
                disabled={voidMutation.isPending}
                onClick={() => setVoidTarget(null)}
              >
                {t("cancel")}
              </Button>
              <Button
                type="button"
                size="touch"
                variant="destructive"
                disabled={voidMutation.isPending}
                onClick={() => void handleVoidSubmit()}
              >
                {t("workLogVoid")}
              </Button>
            </div>
          </div>
        </ResponsiveSheet>
      )}
    </>
  );
}
