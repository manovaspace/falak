"use client";

import type { DiscrepancyKind } from "@falak/core/api/generated";
import { Alert, AlertDescription, Field, Row, RowList } from "@manovaspace/ui";
import { Textarea } from "@manovaspace/ui/experimental";
import { type FormEvent, useId, useState } from "react";
import { useI18n } from "../../lib/i18n";
import { formatDateTime } from "../../shared/format-date";
import { useDiscrepancyMembers } from "./api/discrepancies";
import type { DiscrepancyRecord } from "./api/types";
import {
  discrepancyErrorKey,
  isNoteRequired,
  type ResolutionChoice,
  type ResolveFormErrorKey,
  resolutionChoiceLabelKeys,
  resolutionChoices,
  validateResolveForm,
} from "./model/resolve-form";

/** True for a wire value that is one of the fixed resolution choices. */
export function isResolutionChoice(
  value: string | null | undefined,
): value is ResolutionChoice {
  return (resolutionChoices as readonly string[]).includes(value ?? "");
}

function RequiredMark() {
  return (
    <span aria-hidden="true" className="ms-0.5 text-destructive">
      *
    </span>
  );
}

/**
 * The resolve or dismiss form, shown only while the record is open and the
 * account holds `discrepancies.resolve`. The sheet footer submits it through
 * `formId`. Nothing is sent unless `validateResolveForm` passes.
 */
export function DiscrepancyResolveForm({
  formId,
  kind,
  pending,
  serverError,
  onSubmit,
}: {
  formId: string;
  kind: DiscrepancyKind;
  pending: boolean;
  serverError: unknown;
  onSubmit: (choice: ResolutionChoice, note: string) => void;
}) {
  const { t } = useI18n();
  const groupId = useId();
  const noteId = useId();
  const [choice, setChoice] = useState<ResolutionChoice | null>(null);
  const [note, setNote] = useState("");
  const [localError, setLocalError] = useState<ResolveFormErrorKey | null>(
    null,
  );
  const noteRequired = choice !== null && isNoteRequired(choice, kind);

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (pending) return;
    const problem = validateResolveForm({ choice, kind, note });
    setLocalError(problem);
    if (problem !== null || choice === null) return;
    onSubmit(choice, note);
  }

  return (
    <form id={formId} noValidate onSubmit={submit} className="space-y-4">
      {serverError ? (
        <Alert variant="destructive">
          <AlertDescription>
            {t(discrepancyErrorKey(serverError))}
          </AlertDescription>
        </Alert>
      ) : null}

      <div className="space-y-2">
        <p id={groupId} className="text-sm font-medium">
          {t("discrepancyResolutionKind")}
          <RequiredMark />
        </p>
        <RowList variant="inset" aria-labelledby={groupId}>
          {resolutionChoices.map((option) => (
            <Row
              key={option}
              selected={choice === option}
              onPress={() => {
                setChoice(option);
                setLocalError(null);
              }}
            >
              <span className="flex min-h-11 items-center py-1.5">
                {t(resolutionChoiceLabelKeys[option])}
              </span>
            </Row>
          ))}
        </RowList>
        {localError === "discrepancyChoiceRequired" ? (
          <p role="alert" className="text-sm text-destructive">
            {t(localError)}
          </p>
        ) : null}
      </div>

      <Field
        label={
          choice === "dismissed"
            ? t("discrepancyDismissReason")
            : t("discrepancyResolutionNote")
        }
        required={noteRequired}
        error={
          localError === "discrepancyNoteRequired" ? t(localError) : undefined
        }
      >
        <Textarea
          id={noteId}
          size="touch"
          value={note}
          placeholder={t("discrepancyResolutionNotePlaceholder")}
          onChange={(event) => {
            setNote(event.target.value);
            setLocalError(null);
          }}
        />
      </Field>
    </form>
  );
}

/** The saved outcome of a final record: kind, note and who recorded it. */
export function DiscrepancyResolutionSummary({
  record,
}: {
  record: DiscrepancyRecord;
}) {
  const { t, locale } = useI18n();
  const members = useDiscrepancyMembers(Boolean(record.resolved_by_subject));
  const resolvedByLabel = record.resolved_by_subject
    ? members.data?.items.find(
        (member) => member.subject === record.resolved_by_subject,
      )?.display_name || record.resolved_by_subject
    : null;
  const kind = record.resolution_kind;
  const kindLabel = isResolutionChoice(kind)
    ? t(resolutionChoiceLabelKeys[kind])
    : kind === "auto_closed"
      ? t("discrepancyHistoryAutoClosed")
      : null;
  const noteLabel =
    kind === "dismissed"
      ? t("discrepancyDismissReason")
      : t("discrepancyResolutionNote");

  return (
    <dl className="grid grid-cols-1 gap-3 text-sm sm:grid-cols-2">
      {kindLabel ? (
        <div>
          <dt className="text-muted-foreground">
            {t("discrepancyResolutionKind")}
          </dt>
          <dd className="font-medium">{kindLabel}</dd>
        </div>
      ) : null}
      {record.resolution_note ? (
        <div className="sm:col-span-2">
          <dt className="text-muted-foreground">{noteLabel}</dt>
          <dd className="whitespace-pre-wrap">{record.resolution_note}</dd>
        </div>
      ) : null}
      {resolvedByLabel ? (
        <div>
          <dt className="text-muted-foreground">
            {t("discrepancyResolvedBy")}
          </dt>
          <dd>{resolvedByLabel}</dd>
        </div>
      ) : null}
      {record.resolved_at ? (
        <div>
          <dt className="text-muted-foreground">
            {t("discrepancyResolvedAt")}
          </dt>
          <dd>{formatDateTime(record.resolved_at, locale)}</dd>
        </div>
      ) : null}
    </dl>
  );
}
