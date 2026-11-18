"use client";

import { Skeleton } from "@manovaspace/ui";
import { useExpenseFile } from "../lib/data/expenses";
import type { Expense } from "../lib/store";
import Icon from "./Icon";
import { LoadingSpinner } from "./loading/LoadingSpinner";

/** Expense file preview; the bytes are fetched with the session token, then shown from an object URL. */
export function ExpenseFile({
  expense,
  alt,
  className,
  onOpen,
}: {
  expense: Pick<Expense, "id" | "mediaType">;
  alt: string;
  className?: string;
  onOpen?: () => void;
}) {
  const isImage = expense.mediaType?.startsWith("image/") ?? false;
  const { url, loading } = useExpenseFile(expense.id, isImage);
  if (isImage && loading) {
    return <Skeleton className="falak-skeleton size-full rounded-none" />;
  }
  if (isImage && url) {
    const image = (
      <img
        src={url}
        alt={alt}
        className={`${className ?? ""} animate-[fade-in_200ms_ease-out]`.trim()}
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
export function ExpenseDownload({
  expense,
  className,
  children,
}: {
  expense: Pick<Expense, "id" | "originalFilename">;
  className?: string;
  children: React.ReactNode;
}) {
  const { url, failed } = useExpenseFile(
    expense.id,
    expense.originalFilename !== undefined,
  );
  if (expense.originalFilename === undefined) return null;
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
    <a href={url} download={expense.originalFilename} className={className}>
      {children}
    </a>
  );
}

export default ExpenseFile;
