"use client";

import {
  Alert,
  AlertDescription,
  Button,
  Card,
  CardContent,
  CardHeader,
  CardTitle,
  DataValue,
  Row,
  RowList,
  Skeleton,
  Stat,
} from "@manovaspace/ui";
import Link from "next/link";
import { useState } from "react";
import { useDialog } from "../../../../components/Dialog";
import { InlineLoadError } from "../../../../components/InlineLoadError";
import ResponsiveSheet from "../../../../components/Sheet";
import { ToneBadge } from "../../../../components/ui";
import { useI18n } from "../../../../lib/i18n";
import { useCan } from "../../../../shared/capabilities";
import { apiErrorCode } from "../../../../shared/errors";
import {
  useCancelChequeBook,
  useChequeBookDetail,
  useFinishChequeBook,
} from "../api/books";
import { counterpartyName } from "../ChequeRows";
import { formatChequeDate } from "../model/format";
import { STATUS_LABEL_KEYS, statusTone } from "../model/labels";
import {
  bookStatusLabelKey,
  bookStatusTone,
  computeLeafCounts,
} from "./model/book-helpers";

export function ChequeBookDetailSheet({
  bookId,
  onClose,
}: {
  bookId: string | null;
  onClose: () => void;
}) {
  const { t, locale, localizeDigits } = useI18n();
  const can = useCan();
  const { confirm } = useDialog();
  const canManage = can("finance.cheque_books.manage");
  const canReadCheques = can("finance.cheques.read");

  const bookQuery = useChequeBookDetail(bookId);
  const finishMutation = useFinishChequeBook(bookId ?? "");
  const cancelMutation = useCancelChequeBook(bookId ?? "");
  const [conflictError, setConflictError] = useState(false);

  if (!bookId) return null;

  const book = bookQuery.data;
  const counts = computeLeafCounts(book?.leaves);
  const isActive = book?.status === "active";

  async function handleCloseBook(action: "finish" | "cancel") {
    if (!book) return;
    setConflictError(false);
    const confirmed = await confirm({
      title:
        action === "finish" ? t("chequeBooksFinish") : t("chequeBooksCancel"),
      body: (action === "finish"
        ? t("chequeBooksFinishConfirm")
        : t("chequeBooksCancelConfirm")
      ).replace("{count}", localizeDigits(String(book.leaf_count))),
      confirmLabel:
        action === "finish" ? t("chequeBooksFinish") : t("chequeBooksCancel"),
      tone: action === "cancel" ? "danger" : "warning",
    });
    if (!confirmed) return;
    try {
      if (action === "finish") {
        await finishMutation.mutateAsync({ expected_version: book.version });
      } else {
        await cancelMutation.mutateAsync({ expected_version: book.version });
      }
    } catch (err) {
      if (apiErrorCode(err) === "version_conflict") {
        setConflictError(true);
      }
    }
  }

  return (
    <ResponsiveSheet
      variant="full"
      title={
        book ? `${book.series} · ${book.bank_code}` : t("chequeBooksTitle")
      }
      subtitle={book?.money_account_label ?? undefined}
      onClose={onClose}
      footer={
        <div className="flex w-full items-center justify-between gap-2">
          <Button
            type="button"
            variant="outline"
            size="touch"
            onClick={onClose}
          >
            {t("close")}
          </Button>
          {isActive && canManage && (
            <div className="flex items-center gap-2">
              <Button
                type="button"
                variant="outline"
                size="touch"
                disabled={finishMutation.isPending || cancelMutation.isPending}
                onClick={() => void handleCloseBook("cancel")}
              >
                {t("chequeBooksCancel")}
              </Button>
              <Button
                type="button"
                size="touch"
                disabled={finishMutation.isPending || cancelMutation.isPending}
                onClick={() => void handleCloseBook("finish")}
              >
                {t("chequeBooksFinish")}
              </Button>
            </div>
          )}
        </div>
      }
    >
      {bookQuery.isLoading ? (
        <div className="space-y-3">
          {["b1", "b2", "b3"].map((id) => (
            <div key={id} className="h-16 w-full">
              <Skeleton className="w-full" />
            </div>
          ))}
        </div>
      ) : bookQuery.isError || !book ? (
        <InlineLoadError
          message={t("chequeBooksLoadError")}
          onRetry={() => void bookQuery.refetch()}
        />
      ) : (
        <div className="space-y-4">
          {conflictError && (
            <Alert variant="destructive">
              <AlertDescription>
                <div className="flex items-center justify-between gap-2">
                  <span>{t("chequeBooksVersionConflict")}</span>
                  <Button
                    type="button"
                    size="sm"
                    variant="outline"
                    onClick={() => {
                      setConflictError(false);
                      void bookQuery.refetch();
                    }}
                  >
                    {t("retry")}
                  </Button>
                </div>
              </AlertDescription>
            </Alert>
          )}

          {!isActive && (
            <Alert>
              <AlertDescription>
                {t("chequeBooksClosedNotice")}
              </AlertDescription>
            </Alert>
          )}

          <div className="grid grid-cols-2 gap-3 lg:grid-cols-4">
            <Stat
              label={t("chequeBooksTotalLeavesStat")}
              value={localizeDigits(String(counts.total))}
              locale={locale}
            />
            <Stat
              label={t("chequesStatusRegistered")}
              value={localizeDigits(String(counts.registered))}
              locale={locale}
            />
            <Stat
              label={t("chequesStatusCleared")}
              value={localizeDigits(String(counts.cleared))}
              locale={locale}
            />
            <Stat
              label={t("chequesStatusBounced")}
              value={localizeDigits(String(counts.bounced))}
              locale={locale}
            />
          </div>

          <Card>
            <CardContent>
              <div className="grid grid-cols-1 gap-3 md:grid-cols-3">
                <div>
                  <div className="text-xs text-muted-foreground">
                    {t("chequeBooksSerialRangeCol")}
                  </div>
                  <DataValue
                    dir="ltr"
                    value={`${localizeDigits(String(book.first_serial))}–${localizeDigits(String(book.last_serial))}`}
                  />
                </div>
                <div>
                  <div className="text-xs text-muted-foreground">
                    {t("chequeBooksReceivedOn")}
                  </div>
                  <div className="text-sm font-medium">
                    {formatChequeDate(book.received_on, locale)}
                  </div>
                </div>
                <div>
                  <div className="text-xs text-muted-foreground">
                    {t("status")}
                  </div>
                  <ToneBadge tone={bookStatusTone(book.status)}>
                    {t(bookStatusLabelKey(book.status))}
                  </ToneBadge>
                </div>
              </div>
              {book.note && (
                <p className="mt-3 text-sm text-muted-foreground">
                  {book.note}
                </p>
              )}
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle>
                <span className="text-base">{t("chequeBooksLeavesTitle")}</span>
              </CardTitle>
            </CardHeader>
            <CardContent>
              <RowList variant="inset">
                {(book.leaves ?? []).map((leaf) => {
                  const content = (
                    <div key={leaf.id} className="min-h-11 min-w-0 py-1.5">
                      <div className="flex flex-wrap items-center gap-2">
                        <DataValue
                          dir="ltr"
                          value={localizeDigits(leaf.serial)}
                        />
                        <ToneBadge tone={statusTone(leaf.status)}>
                          {t(STATUS_LABEL_KEYS[leaf.status])}
                        </ToneBadge>
                      </div>
                      <p className="text-xs text-muted-foreground">
                        {[
                          counterpartyName(leaf) ?? t("chequesNoCounterparty"),
                          leaf.due_date
                            ? formatChequeDate(leaf.due_date, locale)
                            : null,
                        ]
                          .filter(Boolean)
                          .join(" · ")}
                      </p>
                    </div>
                  );
                  return canReadCheques ? (
                    <Row key={leaf.id} asChild>
                      <Link href={`/finance/cheques?open=${leaf.id}`}>
                        {content}
                      </Link>
                    </Row>
                  ) : (
                    <Row key={leaf.id}>{content}</Row>
                  );
                })}
              </RowList>
            </CardContent>
          </Card>
        </div>
      )}
    </ResponsiveSheet>
  );
}
