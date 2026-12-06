"use client";

import { Button } from "@manovaspace/ui";
import type { Dispatch, SetStateAction } from "react";
import Icon from "../../../components/Icon";
import { useI18n } from "../../../lib/i18n";
import type { Expense } from "../../../lib/store";
import { EntryAttachmentsSection } from "./EntryAttachmentsSection";
import { ExpenseDownload, ExpenseFile } from "./ExpenseFile";

export type ExpenseDetailAttachmentProps = {
  expense: Expense;
  isTransfer: boolean;
  canAttach: boolean;
  setImageOpen: Dispatch<SetStateAction<boolean>>;
};

/** Receipt area of the detail view: the attachment list, or the legacy single photo. */
export function ExpenseDetailAttachment({
  expense,
  isTransfer,
  canAttach,
  setImageOpen,
}: ExpenseDetailAttachmentProps) {
  const { t } = useI18n();
  return (
    <>
      {!isTransfer &&
        (expense.attachments !== undefined ? (
          <EntryAttachmentsSection
            entryId={expense.id}
            attachments={expense.attachments}
            hasReceipt={Boolean(expense.hasReceipt)}
            canAttach={canAttach}
          />
        ) : expense.mediaType ? (
          <div className="flex items-center gap-3 p-2.5 rounded-xl border border-border bg-muted/40">
            <div className="size-16 rounded-lg overflow-hidden bg-muted border border-border shrink-0 flex items-center justify-center">
              <ExpenseFile
                expense={expense}
                alt={t("expenseDetails")}
                className="size-full object-cover"
                onOpen={() => setImageOpen(true)}
              />
            </div>
            <div className="min-w-0 flex-1 space-y-1">
              <p className="m-0 text-xs font-semibold text-foreground truncate">
                {expense.originalFilename || t("expenseImage")}
              </p>
              <div className="flex items-center gap-2">
                <Button
                  type="button"
                  variant="ghost"
                  size="sm"
                  className="h-7 px-2 text-xs gap-1 text-primary hover:text-primary cursor-pointer"
                  onClick={() => setImageOpen(true)}
                >
                  <Icon name="search" className="size-3.5" />
                  <span>{t("viewFullImage")}</span>
                </Button>
                <ExpenseDownload
                  expense={expense}
                  className="inline-flex items-center gap-1 text-xs text-muted-foreground hover:text-foreground h-7 px-2 rounded-md transition-colors"
                >
                  <Icon name="arrowIn" className="size-3.5" />
                  <span>{t("downloadImage")}</span>
                </ExpenseDownload>
              </div>
            </div>
          </div>
        ) : (
          <p className="m-0 flex items-center gap-2 rounded-xl bg-muted/40 px-3 py-2.5 text-xs text-muted-foreground">
            <Icon name="camera" className="size-4 shrink-0" />
            <span>{t("expenseNoPhoto")}</span>
          </p>
        ))}
    </>
  );
}
