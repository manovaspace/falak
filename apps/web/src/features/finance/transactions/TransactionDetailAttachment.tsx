"use client";

import { Button } from "@manovaspace/ui";
import type { Dispatch, SetStateAction } from "react";
import Icon from "../../../components/Icon";
import { useI18n } from "../../../lib/i18n";
import type { Transaction } from "../../../lib/store";
import { EntryAttachmentsSection } from "./EntryAttachmentsSection";
import { TransactionDownload, TransactionFile } from "./TransactionFile";

export type TransactionDetailAttachmentProps = {
  transaction: Transaction;
  isTransfer: boolean;
  canAttach: boolean;
  setImageOpen: Dispatch<SetStateAction<boolean>>;
};

/** Receipt area of the detail view: the attachment list, or the legacy single photo. */
export function TransactionDetailAttachment({
  transaction,
  isTransfer,
  canAttach,
  setImageOpen,
}: TransactionDetailAttachmentProps) {
  const { t } = useI18n();
  return (
    <>
      {!isTransfer &&
        (transaction.attachments !== undefined ? (
          <EntryAttachmentsSection
            entryId={transaction.id}
            attachments={transaction.attachments}
            hasReceipt={Boolean(transaction.hasReceipt)}
            canAttach={canAttach}
          />
        ) : transaction.mediaType ? (
          <div className="flex items-center gap-3 p-2.5 rounded-xl border border-border bg-muted/40">
            <div className="size-16 rounded-lg overflow-hidden bg-muted border border-border shrink-0 flex items-center justify-center">
              <TransactionFile
                transaction={transaction}
                alt={t("transactionDetails")}
                className="size-full object-cover"
                onOpen={() => setImageOpen(true)}
              />
            </div>
            <div className="min-w-0 flex-1 space-y-1">
              <p className="m-0 text-xs font-semibold text-foreground truncate">
                {transaction.originalFilename || t("transactionImage")}
              </p>
              <div className="flex items-center gap-2">
                <Button
                  type="button"
                  variant="link"
                  size="xs"
                  onClick={() => setImageOpen(true)}
                >
                  <Icon name="search" className="size-3.5" />
                  <span>{t("viewFullImage")}</span>
                </Button>
                <TransactionDownload
                  transaction={transaction}
                  className="inline-flex items-center gap-1 text-xs text-muted-foreground hover:text-foreground h-7 px-2 rounded-md transition-colors"
                >
                  <Icon name="arrowIn" className="size-3.5" />
                  <span>{t("downloadImage")}</span>
                </TransactionDownload>
              </div>
            </div>
          </div>
        ) : (
          <p className="m-0 flex items-center gap-2 rounded-xl bg-muted/40 px-3 py-2.5 text-xs text-muted-foreground">
            <Icon name="camera" className="size-4 shrink-0" />
            <span>{t("transactionNoPhoto")}</span>
          </p>
        ))}
    </>
  );
}
