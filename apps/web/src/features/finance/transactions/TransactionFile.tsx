"use client";

import { Skeleton } from "@manovaspace/ui";
import Icon from "../../../components/Icon";
import { LoadingSpinner } from "../../../components/loading/LoadingSpinner";
import type { Transaction } from "../../../lib/store";
import { useTransactionFile } from "../api/attachments";

/** Transaction file preview; the bytes are fetched with the session token, then shown from an object URL. */
export function TransactionFile({
  transaction,
  alt,
  className,
  onOpen,
}: {
  transaction: Pick<Transaction, "id" | "mediaType">;
  alt: string;
  className?: string;
  onOpen?: () => void;
}) {
  const isImage = transaction.mediaType?.startsWith("image/") ?? false;
  const { url, loading } = useTransactionFile(transaction.id, isImage);
  if (isImage && loading) {
    return <Skeleton className="size-full rounded-none" />;
  }
  if (isImage && url) {
    const image = (
      <img
        src={url}
        alt={alt}
        className={`${className ?? ""} animate-in fade-in duration-200`.trim()}
      />
    );
    if (!onOpen) return image;
    return (
      <button
        type="button"
        onClick={onOpen}
        className="flex cursor-zoom-in rounded-xl focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
      >
        {image}
      </button>
    );
  }
  return <Icon name="receipt" />;
}

/** Download link that reuses the cached object URL of the preview. */
export function TransactionDownload({
  transaction,
  className,
  children,
}: {
  transaction: Pick<Transaction, "id" | "originalFilename">;
  className?: string;
  children: React.ReactNode;
}) {
  const { url, failed } = useTransactionFile(
    transaction.id,
    transaction.originalFilename !== undefined,
  );
  if (transaction.originalFilename === undefined) return null;
  if (!url && failed) return null;
  if (!url) {
    return (
      <span aria-busy="true" className={className}>
        <LoadingSpinner size="sm" className="me-2" />
        {children}
      </span>
    );
  }
  return (
    <a href={url} download={transaction.originalFilename} className={className}>
      {children}
    </a>
  );
}

export default TransactionFile;
