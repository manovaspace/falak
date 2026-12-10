"use client";

import type { ImportBatch, ImportLine } from "@falak/core/api/generated";
import {
  Alert,
  AlertDescription,
  Button,
  DataValue,
  EmptyState,
  Field,
  Input,
  Skeleton,
} from "@manovaspace/ui";
import { useState } from "react";
import { InlineLoadError } from "../../../components/InlineLoadError";
import ResponsiveSheet from "../../../components/Sheet";
import { ToneBadge } from "../../../components/ui";
import { useI18n } from "../../../lib/i18n";
import { useCan } from "../../../shared/capabilities";
import { apiErrorMessageKey } from "../../../shared/errors";
import { formatDateTime } from "../../../shared/format-date";
import { useImportBatchDetail, useReviewImportLine } from "../api/imports";
import { ImportBatchStatusBadge } from "./ImportBatchListRows";

function readStringField(
  record: Record<string, unknown> | null | undefined,
  key: string,
): string {
  const val = record?.[key];
  return typeof val === "string" ? val : "";
}

function LineReviewBadge({ state }: { state: ImportLine["review_state"] }) {
  const { t } = useI18n();
  switch (state) {
    case "accepted_as_draft":
      return (
        <ToneBadge tone="success">{t("financeImportsLineAccepted")}</ToneBadge>
      );
    case "matched":
      return (
        <ToneBadge tone="default">{t("financeImportsLineMatched")}</ToneBadge>
      );
    case "skipped":
      return (
        <ToneBadge tone="neutral">{t("financeImportsLineSkipped")}</ToneBadge>
      );
    default:
      return (
        <ToneBadge tone="warning">{t("financeImportsLinePending")}</ToneBadge>
      );
  }
}

export function ImportBatchDetailSheet({
  batchId,
  initialBatch,
  accountName,
  onClose,
}: {
  batchId: string | null;
  initialBatch: ImportBatch | undefined;
  accountName: string;
  onClose: () => void;
}) {
  const { t, locale, localizeDigits } = useI18n();
  const can = useCan();
  const canReview = can("imports.review");
  const detail = useImportBatchDetail(batchId ?? "", batchId !== null);
  const reviewMutation = useReviewImportLine();

  const [matchingLineId, setMatchingLineId] = useState<string | null>(null);
  const [matchedRecordId, setMatchedRecordId] = useState("");
  const [reviewError, setReviewError] = useState<string | null>(null);

  const batch = detail.data ?? initialBatch;
  const lines = detail.data?.lines ?? initialBatch?.lines ?? [];

  function handleClose() {
    setMatchingLineId(null);
    setMatchedRecordId("");
    setReviewError(null);
    onClose();
  }

  async function submitReview(
    lineId: string,
    action: "accept_as_draft" | "match" | "skip",
    recordId?: string,
  ) {
    if (!batchId) return;
    setReviewError(null);
    try {
      await reviewMutation.mutateAsync({
        batchId,
        lineId,
        body:
          action === "match"
            ? { action, matched_record_id: recordId?.trim() ?? "" }
            : { action },
      });
      if (matchingLineId === lineId) {
        setMatchingLineId(null);
        setMatchedRecordId("");
      }
    } catch (error) {
      setReviewError(t(apiErrorMessageKey(error)));
    }
  }

  return (
    <ResponsiveSheet
      variant="full"
      open={batchId !== null}
      onClose={handleClose}
      title={t("financeImportsDetailTitle")}
      subtitle={accountName || undefined}
      focusKey={batchId ?? undefined}
    >
      <div className="space-y-6">
        {detail.isError ? (
          <InlineLoadError
            message={t(apiErrorMessageKey(detail.error))}
            onRetry={() => void detail.refetch()}
          />
        ) : null}

        {reviewError ? (
          <Alert variant="destructive">
            <AlertDescription>{reviewError}</AlertDescription>
          </Alert>
        ) : null}

        {batch ? (
          <div className="grid grid-cols-1 gap-3 rounded-lg border border-border bg-card p-4 sm:grid-cols-3">
            <div>
              <p className="text-xs text-muted-foreground">
                {t("financeImportsBatchPeriod")}
              </p>
              <p className="mt-1 text-sm font-medium tabular-nums text-foreground">
                {formatDateTime(batch.period_start, locale, {
                  time: false,
                  short: true,
                })}{" "}
                –{" "}
                {formatDateTime(batch.period_end, locale, {
                  time: false,
                  short: true,
                })}
              </p>
            </div>
            <div>
              <p className="text-xs text-muted-foreground">
                {t("financeImportsBatchSource")}
              </p>
              <p className="mt-1 text-sm font-medium text-foreground">
                {batch.source_key}
              </p>
            </div>
            <div>
              <p className="text-xs text-muted-foreground">
                {t("financeImportsBatchStatus")}
              </p>
              <div className="mt-1">
                <ImportBatchStatusBadge status={batch.status} />
              </div>
            </div>
          </div>
        ) : null}

        <section className="space-y-3">
          <h2 className="text-sm font-semibold text-foreground">
            {t("financeImportsLinesSection")}
          </h2>

          {detail.isLoading && lines.length === 0 ? (
            <div className="space-y-2">
              <Skeleton className="w-full" />
              <Skeleton className="w-full" />
            </div>
          ) : lines.length === 0 ? (
            <EmptyState title={t("financeImportsLinesEmpty")} />
          ) : (
            <div className="space-y-3">
              {lines.map((line) => {
                const direction = readStringField(
                  line.mapping_result,
                  "direction",
                );
                const amount = readStringField(
                  line.mapping_result,
                  "amount_minor_units",
                );
                const occurredOn = readStringField(
                  line.mapping_result,
                  "occurred_on",
                );
                const description = readStringField(
                  line.mapping_result,
                  "description",
                );
                const reference = readStringField(
                  line.mapping_result,
                  "reference",
                );
                const isMatching = matchingLineId === line.id;

                return (
                  <div
                    key={line.id}
                    data-line-id={line.id}
                    className="space-y-3 rounded-lg border border-border bg-card p-4"
                  >
                    <div className="flex flex-wrap items-start justify-between gap-2">
                      <div className="min-w-0 space-y-1">
                        <div className="flex flex-wrap items-center gap-2">
                          <span className="text-xs font-medium text-muted-foreground tabular-nums">
                            #{localizeDigits(String(line.line_no))}
                          </span>
                          {direction ? (
                            <span className="text-xs font-medium text-foreground">
                              {direction === "in"
                                ? t("financeImportsDirectionIn")
                                : t("financeImportsDirectionOut")}
                            </span>
                          ) : null}
                          {occurredOn ? (
                            <span className="text-xs text-muted-foreground tabular-nums">
                              {localizeDigits(occurredOn)}
                            </span>
                          ) : null}
                        </div>
                        {description ? (
                          <p className="text-sm text-foreground">
                            {description}
                          </p>
                        ) : null}
                        {reference ? (
                          <p className="text-xs text-muted-foreground">
                            {t("financeImportsReferenceLabel").replace(
                              "{ref}",
                              localizeDigits(reference),
                            )}
                          </p>
                        ) : null}
                      </div>

                      <div className="flex flex-col items-end gap-1.5">
                        {amount ? (
                          <span className="text-sm font-semibold tabular-nums text-foreground">
                            <DataValue
                              value={Number(amount)}
                              locale={locale === "fa" ? "fa-IR" : "en-US"}
                              dir="ltr"
                            />
                          </span>
                        ) : null}
                        <LineReviewBadge state={line.review_state} />
                      </div>
                    </div>

                    {line.matched_record_id ? (
                      <p className="text-xs text-muted-foreground">
                        {t("financeImportsMatchedTo").replace(
                          "{id}",
                          line.matched_record_id,
                        )}
                      </p>
                    ) : null}

                    {line.review_state === "pending" && canReview ? (
                      <div className="space-y-2 border-t border-border pt-3">
                        {isMatching ? (
                          <div className="flex flex-wrap items-end gap-2">
                            <Field
                              label={t("financeImportsMatchRecordLabel")}
                              htmlFor={`match-record-${line.id}`}
                              className="min-w-0 flex-1"
                            >
                              <Input
                                id={`match-record-${line.id}`}
                                size="touch"
                                value={matchedRecordId}
                                onChange={(e) =>
                                  setMatchedRecordId(e.target.value)
                                }
                                placeholder={t(
                                  "financeImportsMatchRecordPlaceholder",
                                )}
                              />
                            </Field>
                            <Button
                              type="button"
                              size="touch"
                              disabled={
                                reviewMutation.isPending ||
                                !matchedRecordId.trim()
                              }
                              onClick={() =>
                                void submitReview(
                                  line.id,
                                  "match",
                                  matchedRecordId,
                                )
                              }
                            >
                              {t("financeImportsMatchConfirm")}
                            </Button>
                            <Button
                              type="button"
                              variant="outline"
                              size="touch"
                              onClick={() => {
                                setMatchingLineId(null);
                                setMatchedRecordId("");
                              }}
                            >
                              {t("cancel")}
                            </Button>
                          </div>
                        ) : (
                          <div className="flex flex-wrap gap-2">
                            <Button
                              type="button"
                              size="sm"
                              disabled={reviewMutation.isPending}
                              onClick={() =>
                                void submitReview(line.id, "accept_as_draft")
                              }
                            >
                              {t("financeImportsActionAccept")}
                            </Button>
                            <Button
                              type="button"
                              variant="outline"
                              size="sm"
                              disabled={reviewMutation.isPending}
                              onClick={() => {
                                setMatchingLineId(line.id);
                                setMatchedRecordId("");
                              }}
                            >
                              {t("financeImportsActionMatch")}
                            </Button>
                            <Button
                              type="button"
                              variant="ghost"
                              size="sm"
                              disabled={reviewMutation.isPending}
                              onClick={() => void submitReview(line.id, "skip")}
                            >
                              {t("financeImportsActionSkip")}
                            </Button>
                          </div>
                        )}
                      </div>
                    ) : null}
                  </div>
                );
              })}
            </div>
          )}
        </section>
      </div>
    </ResponsiveSheet>
  );
}
