"use client";

import type { DiscrepancyUpdateInput, Member } from "@falak/core/api/generated";
import {
  Alert,
  AlertDescription,
  Badge,
  Button,
  Combobox,
  type ComboboxOption,
  Label,
} from "@manovaspace/ui";
import { type FormEvent, type ReactNode, useMemo, useState } from "react";
import { OptionalWheelDatePicker } from "../../components/OptionalWheelDatePicker";
import { ToneBadge } from "../../components/ui";
import { useI18n } from "../../lib/i18n";
import { memberDisplayName } from "../../lib/members";
import { systemRoleLabelKey } from "../../lib/members/access";
import { useCan } from "../../shared/capabilities";
import { formatDateTime } from "../../shared/format-date";
import { useMemberPage, useSiteOptions } from "../org";
import { useUpdateDiscrepancy } from "./api/discrepancies";
import type { DiscrepancyRecord } from "./api/types";
import { businessToday, isOverdue } from "./model/inbox-query";
import { kindLabelKey } from "./model/kinds";
import { discrepancyErrorKey } from "./model/resolve-form";
import { statusLabelKeys } from "./model/status-labels";

const NO_ASSIGNEE = "__none__";

const statusTones = {
  open: "warning",
  resolved: "success",
  dismissed: "neutral",
} as const;

function MetaItem({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="min-w-0">
      <dt className="text-xs text-muted-foreground">{label}</dt>
      <dd className="text-sm font-medium">{children}</dd>
    </div>
  );
}

/**
 * Assignee and due-date editor. PATCHes only the fields that changed; a
 * cleared field sends the explicit clear flag. Mounted per record version so
 * the draft resets after a save.
 */
function AssignmentEditor({
  record,
  members,
}: {
  record: DiscrepancyRecord;
  members: Member[];
}) {
  const { t, locale } = useI18n();
  const update = useUpdateDiscrepancy();
  const [assignee, setAssignee] = useState(
    record.assignee_subject ?? NO_ASSIGNEE,
  );
  const [dueOn, setDueOn] = useState(record.due_on ?? "");

  const options = useMemo<ComboboxOption[]>(() => {
    const rows: ComboboxOption[] = [
      { value: NO_ASSIGNEE, label: t("discrepancyNoAssignee") },
    ];
    const seen = new Set<string>();
    for (const member of members) {
      seen.add(member.subject);
      rows.push({
        value: member.subject,
        label: memberDisplayName(member, locale),
      });
    }
    // A current assignee the list does not return stays visible and selectable.
    if (record.assignee_subject && !seen.has(record.assignee_subject)) {
      rows.push({
        value: record.assignee_subject,
        label: record.assignee_subject,
      });
    }
    return rows;
  }, [members, record.assignee_subject, locale, t]);

  function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const body: DiscrepancyUpdateInput = {};
    const nextAssignee = assignee === NO_ASSIGNEE ? null : assignee;
    if (nextAssignee !== (record.assignee_subject ?? null)) {
      if (nextAssignee === null) body.clear_assignee = true;
      else body.assignee_subject = nextAssignee;
    }
    const nextDue = dueOn === "" ? null : dueOn;
    if (nextDue !== (record.due_on ?? null)) {
      if (nextDue === null) body.clear_due_on = true;
      else body.due_on = nextDue;
    }
    if (Object.keys(body).length === 0) return;
    update.mutate({ id: record.id, body });
  }

  const changed =
    (assignee === NO_ASSIGNEE ? null : assignee) !==
      (record.assignee_subject ?? null) ||
    (dueOn === "" ? null : dueOn) !== (record.due_on ?? null);

  return (
    <form onSubmit={save} className="space-y-3">
      <div className="space-y-1.5">
        <Label>{t("discrepancyAssignee")}</Label>
        <Combobox
          trigger="button"
          size="lg"
          aria-label={t("discrepancyAssignee")}
          value={assignee}
          onChange={setAssignee}
          options={options}
          placeholder={t("discrepancyNoAssignee")}
          searchPlaceholder={t("search")}
          emptyText={t("discrepancyNoAssignee")}
        />
      </div>
      <div className="space-y-1.5">
        <Label>{t("discrepancyDueOn")}</Label>
        <OptionalWheelDatePicker
          className="[&_button]:min-h-11"
          value={dueOn}
          onChange={setDueOn}
          placeholder={t("discrepancyNoDueDate")}
        />
      </div>
      {update.isError ? (
        <Alert variant="destructive">
          <AlertDescription>
            {t(discrepancyErrorKey(update.error))}
          </AlertDescription>
        </Alert>
      ) : null}
      <Button
        type="submit"
        variant="outline"
        size="touch"
        disabled={!changed || update.isPending}
      >
        {t("discrepancySaveAssignment")}
      </Button>
    </form>
  );
}

/**
 * Status, kind, site, detection time, role, assignee and due date. The
 * assignee and due date are editable only when `editable` is set by the sheet
 * (open status and `discrepancies.resolve`).
 */
export function DiscrepancyMetaCard({
  record,
  editable,
}: {
  record: DiscrepancyRecord;
  editable: boolean;
}) {
  const { t, locale } = useI18n();
  const can = useCan();
  const canReadMembers =
    can("iam.roles.read") ||
    can("iam.members.invite") ||
    can("iam.members.suspend") ||
    can("iam.assignments.manage");
  const members = useMemberPage(
    canReadMembers ? { page: 1, page_size: 100 } : null,
  );
  const sites = useSiteOptions(Boolean(record.site_id));
  const siteName = record.site_id
    ? sites.sites.find((site) => site.id === record.site_id)?.name
    : undefined;
  const roleKey = systemRoleLabelKey(record.assigned_role);
  const overdue =
    record.status === "open" && isOverdue(record.due_on, businessToday());
  const assigneeMember = record.assignee_subject
    ? members.data?.items.find(
        (member) => member.subject === record.assignee_subject,
      )
    : undefined;
  const assigneeLabel = record.assignee_subject
    ? assigneeMember
      ? memberDisplayName(assigneeMember, locale)
      : record.assignee_subject
    : t("discrepancyNoAssignee");

  return (
    <section className="space-y-4 rounded-xl border border-border bg-card p-4">
      <div className="flex flex-wrap items-center gap-2">
        <ToneBadge tone={statusTones[record.status]}>
          {t(statusLabelKeys[record.status])}
        </ToneBadge>
        <Badge variant="secondary">{t(kindLabelKey(record.kind))}</Badge>
        {overdue ? (
          <ToneBadge tone="danger">{t("discrepancyDueOverdue")}</ToneBadge>
        ) : null}
      </div>
      <dl className="grid grid-cols-1 gap-3 sm:grid-cols-2">
        {record.site_id ? (
          <MetaItem label={t("discrepancySite")}>
            {siteName ?? t("discrepancySiteUnknown")}
          </MetaItem>
        ) : null}
        <MetaItem label={t("discrepancyDetectedAt")}>
          {formatDateTime(record.detected_at, locale)}
        </MetaItem>
        <MetaItem label={t("discrepancyAssignedRole")}>
          {roleKey ? t(roleKey) : record.assigned_role}
        </MetaItem>
        {editable ? null : (
          <>
            <MetaItem label={t("discrepancyAssignee")}>
              {assigneeLabel}
            </MetaItem>
            <MetaItem label={t("discrepancyDueOn")}>
              {record.due_on
                ? formatDateTime(record.due_on, locale, { time: false })
                : t("discrepancyNoDueDate")}
            </MetaItem>
          </>
        )}
      </dl>
      {editable ? (
        <AssignmentEditor
          key={`${record.id}:${record.updated_at}`}
          record={record}
          members={members.data?.items ?? []}
        />
      ) : null}
    </section>
  );
}
