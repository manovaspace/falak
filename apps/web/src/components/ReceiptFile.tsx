"use client";

import { useReceiptFile } from "../lib/data/receipts";
import type { Receipt } from "../lib/store";
import Icon from "./Icon";

/** Receipt file preview; the bytes are fetched with the session token, then shown from an object URL. */
export function ReceiptFile({
  receipt,
  alt,
  className,
  onOpen,
}: {
  receipt: Pick<Receipt, "id" | "mediaType">;
  alt: string;
  className?: string;
  onOpen?: () => void;
}) {
  const isImage = receipt.mediaType.startsWith("image/");
  const { url } = useReceiptFile(receipt.id, isImage);
  if (isImage && url) {
    const image = <img src={url} alt={alt} className={className} />;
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
