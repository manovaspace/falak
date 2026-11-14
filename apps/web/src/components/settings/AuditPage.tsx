"use client";

import type { IamAuditEntry } from "@falak/core/api/generated";
import {
  EntityBrowser,
  Row,
  RowList,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@manovaspace/ui";
import { useMemo, useState } from "react";
import { usePermissions } from "../../lib/auth";
import { countLabel } from "../../lib/count-label";
import {
  AUDIT_ACTIONS,
  auditActionLabelKey,
  auditEntries,
  useIamAudit,
} from "../../lib/data/iam";
import { formatNumber } from "../../lib/format";
import { type Locale, useI18n } from "../../lib/i18n";
import { type ListLabels, type ListQuery, ListResults } from "../../lib/list";
import { useDebouncedValue } from "../../lib/use-debounced-value";
import AdaptiveEntityTable from "../AdaptiveEntityTable";
import { InlineLoadError } from "../InlineLoadError";
import ListToolbar, { FilterGroup, type ListToolbarChip } from "../ListToolbar";
import NotAllowed from "../NotAllowed";
import { EmptyPanel, ToneBadge } from "../ui";

type AuditSort = "newest";

const AUDIT_QUERY: ListQuery<AuditSort> = {
  page: 1,
  size: 20,
  q: "",
  filters: {},
  sort: "newest",
};

function formatMoment(date: string, locale: Locale) {
  return new Intl.DateTimeFormat(locale === "fa" ? "fa-IR" : "en-US", {
    dateStyle: "short",
    timeStyle: "short",
  }).format(new Date(date));
}

function actionTone(action: string): "neutral" | "success" | "warning" {
  if (action === "assignment.granted" || action === "module.enabled") {
    return "success";
  }
  if (
    action === "assignment.revoked" ||
    action === "assignment.replaced" ||
    action === "assignments.removed" ||
    action === "module.disabled" ||
    action === "role.deleted"
  ) {
    return "warning";
  }
  return "neutral";
}

function AuditSummary({ entry }: { entry: IamAuditEntry }) {
  const { t } = useI18n();
  const labelKey = auditActionLabelKey(entry.action);
  return (
    <ToneBadge tone={actionTone(entry.action)}>
      {labelKey ? t(labelKey) : t("iamAuditUnknownAction")}
    </ToneBadge>
  );
}

/** Settings → Activity: the access audit log, filtered by action and subject. */
export function AuditPage() {
  const { locale, t, localizeDigits } = useI18n();
  const permissions = usePermissions();
  const canRead = permissions.has("iam.audit.read");
  const [query, setQuery] = useState("");
  const [action, setAction] = useState("");
  const debouncedQuery = useDebouncedValue(query, 300);
  const audit = useIamAudit({
    action: action || undefined,
    subject: debouncedQuery,
    enabled: canRead,
  });

  const entries = useMemo(
    () => auditEntries(audit.data?.pages ?? []),
    [audit.data],
  );
  const total = audit.data?.pages[0]?.total ?? 0;
  const actionOptions = useMemo(
    () => [
      { value: "", label: t("iamAuditAllActions") },
      ...AUDIT_ACTIONS.map((value) => {
        const labelKey = auditActionLabelKey(value);
        return { value, label: labelKey ? t(labelKey) : value };
      }),
    ],
    [t],
  );

  if (!canRead) return <NotAllowed />;

  const listQuery: ListQuery<AuditSort> = {
    ...AUDIT_QUERY,
    q: debouncedQuery,
    filters: action ? { action } : {},
  };
  const status = audit.isPending
    ? "loading"
    : audit.isError && entries.length === 0
      ? "error"
      : "ready";
  const countText = `${formatNumber(total, locale)} ${countLabel(
    "row",
    total,
    t,
  )}`;

  const labels: ListLabels = {
    previous: t("paginationPrevious"),
    next: t("paginationNext"),
    page: (page, of) =>
      t("pageOf")
        .replace("{page}", localizeDigits(String(page)))
        .replace("{total}", localizeDigits(String(of))),
    showing: (_from, to, count) =>
      `${t("showingRows")
        .replace("{to}", localizeDigits(String(to)))
        .replace("{total}", localizeDigits(String(count)))} ${countLabel(
        "row",
        count,
        t,
      )}`,
    loadMore: t("paginationLoadMore"),
  };

  const tableHeader = (
    <TableHeader>
      <TableRow className="border-b border-border bg-surface-sunken/40">
        <TableHead className="w-40 px-4 py-3 text-xs font-semibold text-muted-foreground">
          {t("iamAuditWhen")}
        </TableHead>
        <TableHead className="w-36 px-4 py-3 text-xs font-semibold text-muted-foreground">
          {t("iamAuditAction")}
        </TableHead>
        <TableHead className="px-4 py-3 text-xs font-semibold text-muted-foreground">
          {t("iamAuditActor")}
        </TableHead>
        <TableHead className="px-4 py-3 text-xs font-semibold text-muted-foreground">
          {t("iamAuditTarget")}
        </TableHead>
      </TableRow>
    </TableHeader>
  );

  const auditChips: ListToolbarChip[] = [];
  if (action) {
    const actOption = actionOptions.find((o) => o.value === action);
    auditChips.push({
      id: "action",
      label: `${t("iamAuditAction")}: ${actOption ? actOption.label : action}`,
      onRemove: () => setAction(""),
    });
  }

  return (
    <div className="page !pt-1 !pb-4">
      <EntityBrowser
        className="space-y-3 !py-0 sm:!py-1 max-w-6xl"
        title={t("iamAuditTitle")}
        description={`${t("iamAuditHint")} · ${countText}`}
        toolbar={
          <ListToolbar
            id="iam-audit"
            search={{
              value: query,
              onChange: setQuery,
              placeholder: t("iamAuditSubjectPlaceholder"),
            }}
            filter={{
              activeCount: action ? 1 : 0,
              onReset: () => {
                setAction("");
              },
              resultCount: status === "ready" ? total : undefined,
              children: (
                <FilterGroup
                  label={t("iamAuditAction")}
                  options={actionOptions}
                  value={action}
                  onChange={setAction}
                />
              ),
            }}
            chips={auditChips.length > 0 ? auditChips : undefined}
            onClearChips={
              auditChips.length > 1 ? () => setAction("") : undefined
            }
          />
        }
      >
        <ListResults<IamAuditEntry, AuditSort>
          mode="load-more"
          storageKey="settings.audit"
          pageSize={20}
          query={listQuery}
          total={total}
          status={status}
          items={entries}
          loadedCount={entries.length}
          onPageChange={() => undefined}
          onSizeChange={() => undefined}
          onLoadMore={() => void audit.fetchNextPage()}
          hasMore={Boolean(audit.hasNextPage)}
          labels={labels}
          emptyState={{
            none: <EmptyPanel title={t("iamAuditEmpty")} />,
            noMatch: <EmptyPanel title={t("iamAuditNoMatch")} />,
            pageEmpty: <EmptyPanel title={t("iamAuditEmpty")} />,
          }}
          errorState={
            <InlineLoadError
              message={t("iamAuditLoadFailed")}
              onRetry={() => void audit.refetch()}
            />
          }
          renderItems={(rows) => (
            <AdaptiveEntityTable
              colSpan={4}
              state={{
                isLoading: audit.isPending,
                isError: audit.isError,
                isEmpty: rows.length === 0,
                loadErrorMessage: t("iamAuditLoadFailed"),
                emptyMessage: t("iamAuditEmpty"),
                loadingRows: 6,
              }}
              header={tableHeader}
              mobile={
                <RowList variant="flush" className="[--page-gutter:0px]">
                  {rows.map((entry) => (
                    <Row
                      key={entry.id}
                      trailing={
                        <span className="text-xs tabular-nums text-muted-foreground">
                          {formatMoment(entry.created_at, locale)}
                        </span>
                      }
                    >
                      <div className="min-w-0 space-y-1">
                        <AuditSummary entry={entry} />
                        <div className="grid gap-0.5">
                          <span
                            dir="ltr"
                            className="truncate text-xs text-foreground"
                          >
                            {entry.actor_subject}
                          </span>
                          <span
                            dir="ltr"
                            className="truncate text-[11px] text-muted-foreground"
                          >
                            {entry.target_type}: {entry.target_id}
                          </span>
                        </div>
                      </div>
                    </Row>
                  ))}
                </RowList>
              }
            >
              {rows.map((entry) => (
                <TableRow
                  key={entry.id}
                  className="border-b border-border last:border-b-0"
                >
                  <TableCell className="whitespace-nowrap px-4 py-3 text-xs tabular-nums text-muted-foreground">
                    {formatMoment(entry.created_at, locale)}
                  </TableCell>
                  <TableCell className="px-4 py-3">
                    <AuditSummary entry={entry} />
                  </TableCell>
                  <TableCell
                    dir="ltr"
                    className="max-w-56 truncate px-4 py-3 text-xs text-foreground"
                  >
                    {entry.actor_subject}
                  </TableCell>
                  <TableCell
                    dir="ltr"
                    className="max-w-56 truncate px-4 py-3 text-xs text-muted-foreground"
                  >
                    {entry.target_type}: {entry.target_id}
                  </TableCell>
                </TableRow>
              ))}
            </AdaptiveEntityTable>
          )}
        />
      </EntityBrowser>
    </div>
  );
}

export default AuditPage;
