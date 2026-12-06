"use client";

import type { IamAuditEntry } from "@falak/core/api/generated";
import {
  EmptyState,
  Row,
  RowList,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@manovaspace/ui";
import { useMemo, useState } from "react";
import AdaptiveEntityTable from "../../../components/AdaptiveEntityTable";
import { InlineLoadError } from "../../../components/InlineLoadError";
import NotAllowed from "../../../components/NotAllowed";
import { AppListPage } from "../../../components/page/AppListPage";
import { ToneBadge } from "../../../components/ui";
import { usePermissions } from "../../../lib/auth";
import { countLabel } from "../../../lib/count-label";
import { type Locale, useI18n } from "../../../lib/i18n";
import {
  type ListLabels,
  type ListQuery,
  ListResults,
} from "../../../lib/list";
import { singleField } from "../../../lib/list/filter-fields";
import { memberDisplayName } from "../../../lib/members";
import { useDebouncedValue } from "../../../lib/use-debounced-value";
import { formatDateTime } from "../../../shared/format-date";
import { useIamAudit } from "../api/iam";
import { useMemberScan } from "../api/members";
import { AUDIT_ACTIONS, auditActionLabelKey, auditEntries } from "../model/iam";

type AuditSort = "newest";

const AUDIT_QUERY: ListQuery<AuditSort> = {
  page: 1,
  size: 20,
  q: "",
  filters: {},
  sort: "newest",
};

function formatMoment(date: string, locale: Locale) {
  return formatDateTime(date, locale, { short: true });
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
  // Actors and subjects print as the member's name. An account that is no
  // longer a member has no row here, so it reads as the unnamed label.
  const roster = useMemberScan(canRead ? "" : null);
  const memberBySubject = useMemo(
    () =>
      new Map((roster.data ?? []).map((member) => [member.subject, member])),
    [roster.data],
  );
  const subjectName = (subject: string) =>
    memberDisplayName(
      memberBySubject.get(subject) ?? { display_name: "" },
      locale,
    );

  const entries = useMemo(
    () => auditEntries(audit.data?.pages ?? []),
    [audit.data],
  );
  const total = audit.data?.pages[0]?.total ?? 0;
  // "All events" is the menu's allLabel (no value), so it is not an option.
  const actionOptions = useMemo(
    () =>
      AUDIT_ACTIONS.map((value) => {
        const labelKey = auditActionLabelKey(value);
        return { value, label: labelKey ? t(labelKey) : value };
      }),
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

  const headLabelClass =
    "block px-2 text-xs font-semibold text-muted-foreground";
  const tableHeader = (
    <TableHeader>
      <TableRow className="bg-surface-sunken/40">
        <TableHead className="w-40">
          <span className={headLabelClass}>{t("iamAuditWhen")}</span>
        </TableHead>
        <TableHead className="w-36">
          <span className={headLabelClass}>{t("iamAuditAction")}</span>
        </TableHead>
        <TableHead>
          <span className={headLabelClass}>{t("iamAuditActor")}</span>
        </TableHead>
        <TableHead>
          <span className={headLabelClass}>{t("iamAuditTarget")}</span>
        </TableHead>
      </TableRow>
    </TableHeader>
  );

  return (
    <AppListPage
      aria-label={t("iamAuditTitle")}
      description={t("iamAuditHint")}
      search={{
        id: "iam-audit",
        value: query,
        onValueChange: setQuery,
        placeholder: audit.isSuccess
          ? t("iamAuditSearchCount").replace(
              "{n}",
              localizeDigits(String(total)),
            )
          : t("iamAuditSubjectPlaceholder"),
      }}
      filters={{
        activeCount: action ? 1 : 0,
        resultCount: audit.isSuccess ? total : undefined,
        chips: action
          ? [
              {
                id: "action",
                label:
                  actionOptions.find((option) => option.value === action)
                    ?.label ?? action,
                onRemove: () => setAction(""),
              },
            ]
          : [],
        sheet: {
          onReset: () => setAction(""),
          resetDisabled: !action,
          fields: [
            singleField<string>({
              id: "action",
              label: t("iamAuditAction"),
              options: [
                { value: "", label: t("iamAuditAllActions") },
                ...actionOptions,
              ],
              value: action,
              allValue: "",
              search: { placeholder: t("search") },
              onChange: setAction,
            }),
          ],
        },
      }}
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
          none: <EmptyState title={t("iamAuditEmpty")} />,
          noMatch: <EmptyState title={t("iamAuditNoMatch")} />,
          pageEmpty: <EmptyState title={t("iamAuditEmpty")} />,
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
              <RowList variant="flush">
                {rows.map((entry) => (
                  <Row key={entry.id}>
                    <div className="min-w-0 space-y-1">
                      <AuditSummary entry={entry} />
                      <div className="flex min-w-0 items-center gap-2 text-xs text-muted-foreground">
                        <span
                          dir="auto"
                          className="min-w-0 truncate text-foreground"
                        >
                          {subjectName(entry.actor_subject)}
                        </span>
                        <span aria-hidden="true" className="shrink-0">
                          ·
                        </span>
                        <span className="shrink-0 tabular-nums">
                          {localizeDigits(
                            formatMoment(entry.created_at, locale),
                          )}
                        </span>
                      </div>
                    </div>
                  </Row>
                ))}
              </RowList>
            }
          >
            {rows.map((entry) => (
              <TableRow key={entry.id}>
                <TableCell>
                  <div className="px-2 py-1 text-xs tabular-nums text-muted-foreground">
                    {localizeDigits(formatMoment(entry.created_at, locale))}
                  </div>
                </TableCell>
                <TableCell>
                  <div className="px-2 py-1">
                    <AuditSummary entry={entry} />
                  </div>
                </TableCell>
                <TableCell className="max-w-56">
                  <div className="px-2 py-1 text-xs text-foreground">
                    <span dir="auto" className="block truncate">
                      {subjectName(entry.actor_subject)}
                    </span>
                  </div>
                </TableCell>
                <TableCell className="max-w-56">
                  <div className="px-2 py-1 text-xs text-muted-foreground">
                    <span dir="ltr" className="block truncate">
                      {entry.target_type}:{" "}
                      {entry.target_type === "subject" ? (
                        <span dir="auto">{subjectName(entry.target_id)}</span>
                      ) : (
                        <span title={entry.target_id}>{entry.target_id}</span>
                      )}
                    </span>
                  </div>
                </TableCell>
              </TableRow>
            ))}
          </AdaptiveEntityTable>
        )}
      />
    </AppListPage>
  );
}

export default AuditPage;
