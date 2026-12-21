"use client";

import {
  Alert,
  AlertDescription,
  Button,
  Row,
  RowList,
  Skeleton,
} from "@manovaspace/ui";
import Link from "next/link";
import { type ReactNode, useState } from "react";
import { InlineLoadError } from "../../components/InlineLoadError";
import ResponsiveSheet from "../../components/Sheet";
import { ToneBadge } from "../../components/ui";
import { useI18n } from "../../lib/i18n";
import { useCan } from "../../shared/capabilities";
import { isNotFound } from "../../shared/errors";
import {
  useDiscrepancy,
  useDiscrepancyHistory,
  useResolveDiscrepancy,
} from "./api/discrepancies";
import type { DiscrepancyRecord } from "./api/types";
import { DiscrepancyComparison } from "./DiscrepancyComparison";
import { DiscrepancyHistory } from "./DiscrepancyHistory";
import { DiscrepancyMetaCard } from "./DiscrepancyMetaCard";
import { DiscrepancyRefs } from "./DiscrepancyRefs";
import {
  DiscrepancyResolutionSummary,
  DiscrepancyResolveForm,
} from "./DiscrepancyResolveForm";
import { nextOpenId } from "./model/queue";
import type { ResolutionChoice } from "./model/resolve-form";

const FORM_ID = "discrepancy-resolve-form";

function isMissingConversion(record: DiscrepancyRecord): boolean {
  return (
    record.source_refs.some((ref) => ref.type === "document_line_conversion") ||
    record.resolution_note === "missing_conversion"
  );
}

/**
 * The item the sheet shows, with the queue snapshot taken when it was opened
 * and the save state. The snapshot is not refreshed by list refetches, so
 * "Next" keeps the order the user started with.
 */
type SheetSession = {
  id: string;
  queue: string[];
  saved: "resolved" | "dismissed" | null;
};

function DetailSkeleton() {
  return (
    <div className="space-y-4" aria-busy="true">
      <div className="flex h-28 w-full">
        <Skeleton className="w-full" />
      </div>
      <div className="flex h-20 w-full">
        <Skeleton className="w-full" />
      </div>
      <div className="flex h-40 w-full">
        <Skeleton className="w-full" />
      </div>
    </div>
  );
}

/**
 * The discrepancy detail in one full sheet. It stays on the item after a
 * resolve or dismiss, shows the saved state, and offers "Next" to the next
 * open item of the queue the user came from.
 */
export function DiscrepancyDetailSheet({
  id,
  queueIds,
  onOpen,
  onClose,
}: {
  id: string | null;
  queueIds: string[];
  onOpen: (id: string) => void;
  onClose: () => void;
}) {
  const { t } = useI18n();
  const can = useCan();
  const [stored, setStored] = useState<SheetSession | null>(null);
  // Reset during render when the id changes: the snapshot is taken once per id.
  if (id !== null && stored?.id !== id) {
    setStored({ id, queue: queueIds, saved: null });
  }
  const session = id !== null && stored?.id === id ? stored : null;

  const detail = useDiscrepancy(id ?? "", id !== null);
  const history = useDiscrepancyHistory(id ?? "", id !== null);
  const resolve = useResolveDiscrepancy();

  const record = detail.data;
  const editable = record?.status === "open" && can("discrepancies.resolve");
  const selfClosed =
    history.data?.items.some((entry) => entry.event_kind === "auto_closed") ??
    false;
  const pending = resolve.isPending && resolve.variables?.id === id;
  const serverError =
    id !== null && resolve.variables?.id === id ? resolve.error : null;
  const next =
    session?.saved && id !== null ? nextOpenId(session.queue, id) : null;

  function submit(choice: ResolutionChoice, note: string) {
    if (!record) return;
    resolve.mutate(
      { id: record.id, choice, kind: record.kind, note },
      {
        onSuccess: () =>
          setStored((current) =>
            current !== null && current.id === record.id
              ? {
                  ...current,
                  saved: choice === "dismissed" ? "dismissed" : "resolved",
                }
              : current,
          ),
      },
    );
  }

  let footer: ReactNode;
  if (record && session?.saved) {
    footer = next ? (
      <Button type="button" onClick={() => onOpen(next)}>
        {t("discrepancyNextAction")}
      </Button>
    ) : (
      <p className="text-sm text-muted-foreground">{t("discrepancyNoNext")}</p>
    );
  } else if (record && editable) {
    footer = (
      <>
        <Button type="button" variant="outline" onClick={onClose}>
          {t("cancel")}
        </Button>
        <Button type="submit" form={FORM_ID} disabled={pending}>
          {t("discrepancyResolveSubmit")}
        </Button>
      </>
    );
  }

  let body: ReactNode = null;
  if (id === null) {
    body = null;
  } else if (detail.isPending) {
    body = <DetailSkeleton />;
  } else if (detail.isError) {
    body = isNotFound(detail.error) ? (
      <Alert>
        <AlertDescription>{t("discrepancyNotFound")}</AlertDescription>
      </Alert>
    ) : (
      <InlineLoadError
        message={t("discrepancyLoadFailed")}
        onRetry={() => void detail.refetch()}
      />
    );
  } else if (record) {
    body = (
      <div className="space-y-5">
        {session?.saved ? (
          <Alert>
            <AlertDescription>
              {t(
                session.saved === "dismissed"
                  ? "discrepancyDismissedSaved"
                  : "discrepancyResolvedSaved",
              )}
            </AlertDescription>
          </Alert>
        ) : null}
        {selfClosed ? (
          <div>
            <ToneBadge tone="neutral">
              {t("discrepancySelfClosedBadge")}
            </ToneBadge>
          </div>
        ) : null}
        <DiscrepancyMetaCard record={record} editable={editable} />
        <DiscrepancyComparison record={record} />
        <DiscrepancyRefs
          title={t("discrepancySourcesTitle")}
          refs={record.source_refs}
          summaries={record.ref_summaries}
        />
        {record.status === "open" && isMissingConversion(record) ? (
          <RowList variant="inset">
            <Row asChild chevron>
              <Link href="/inventory/catalog/items">
                {t("discrepancyAddUnitConversion")}
              </Link>
            </Row>
          </RowList>
        ) : null}
        {record.status !== "open" ? (
          <DiscrepancyRefs
            title={t("discrepancyResultingRefsTitle")}
            refs={record.resulting_refs}
            summaries={record.ref_summaries}
          />
        ) : null}
        <DiscrepancyHistory id={record.id} />
        {editable ? (
          <DiscrepancyResolveForm
            key={record.id}
            formId={FORM_ID}
            kind={record.kind}
            pending={pending}
            serverError={serverError}
            onSubmit={submit}
          />
        ) : null}
        {record.status !== "open" ? (
          <section className="space-y-2">
            <h3 className="text-sm font-semibold">
              {t("discrepancyResolvedMeta")}
            </h3>
            <DiscrepancyResolutionSummary record={record} />
          </section>
        ) : null}
      </div>
    );
  }

  return (
    <ResponsiveSheet
      variant="full"
      open={id !== null}
      title={t("discrepancyDetailTitle")}
      onClose={onClose}
      focusKey={id ?? undefined}
      footer={footer}
    >
      {body}
    </ResponsiveSheet>
  );
}
