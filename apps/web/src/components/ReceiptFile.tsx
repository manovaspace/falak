"use client";

import { useReceiptFile } from "../lib/data/receipts";
import type { Receipt } from "../lib/store";
import Icon from "./Icon";

/** Receipt file preview; the bytes are fetched with the session token, then shown from an object URL. */
export function ReceiptFile({
  receipt,
  alt,
  className,
}: {
  receipt: Pick<Receipt, "id" | "mediaType">;
  alt: string;
  className?: string;
}) {
  const isImage = receipt.mediaType.startsWith("image/");
  const { url } = useReceiptFile(receipt.id, isImage);
  if (isImage && url) {
    return <img src={url} alt={alt} className={className} />;
  }
  return <Icon name="receipt" />;
}

/** Download link that reuses the cached object URL of the preview. */
export function ReceiptDownload({
  receipt,
  className,
  children,
}: {
  receipt: Pick<Receipt, "id" | "originalFilename">;
  className?: string;
  children: React.ReactNode;
}) {
  const { url } = useReceiptFile(receipt.id);
  if (!url) return null;
  return (
    <a href={url} download={receipt.originalFilename} className={className}>
      {children}
    </a>
  );
}

export default ReceiptFile;
