import { Button } from "@manovaspace/ui";
import { useEffect, useRef, useState } from "react";
import Icon from "../../../components/Icon";
import { useI18n } from "../../../lib/i18n";
import {
  type AttachmentFileLoader,
  revokeObjectPreviewUrl,
  type WizardAttachment,
} from "../model/transaction-attachments";

/** Prepares an authenticated document before a direct browser navigation. */
export function AttachmentDocumentAction({
  item,
  loadFile,
}: {
  item: WizardAttachment;
  loadFile?: AttachmentFileLoader;
}) {
  const { t } = useI18n();
  const [url, setUrl] = useState<string>();
  const [loading, setLoading] = useState(false);
  const [failed, setFailed] = useState(false);
  const activeRef = useRef(true);
  const urlRef = useRef<string | undefined>(undefined);
  const requestRef = useRef(false);

  useEffect(() => {
    activeRef.current = true;
    return () => {
      activeRef.current = false;
      revokeObjectPreviewUrl(urlRef.current);
    };
  }, []);

  async function prepare() {
    if (requestRef.current) return;
    requestRef.current = true;
    setLoading(true);
    setFailed(false);
    try {
      const blob = item.file ?? (await loadFile?.(item));
      if (!blob) throw new Error("attachment file unavailable");
      if (!activeRef.current) return;
      const nextUrl = URL.createObjectURL(blob);
      revokeObjectPreviewUrl(urlRef.current);
      urlRef.current = nextUrl;
      setUrl(nextUrl);
    } catch {
      if (activeRef.current) setFailed(true);
    } finally {
      requestRef.current = false;
      if (activeRef.current) setLoading(false);
    }
  }

  return (
    <div className="flex flex-col items-start gap-1">
      {url ? (
        <Button asChild variant="secondary" size="touch">
          <a
            href={url}
            target="_blank"
            rel="noopener noreferrer"
            aria-label={`${t("attachmentOpenDocument")}: ${item.name}`}
          >
            <Icon name="search" className="size-3.5" />
            {t("attachmentOpenDocument")}
          </a>
        </Button>
      ) : (
        <Button
          type="button"
          variant="secondary"
          size="touch"
          disabled={loading}
          onClick={() => void prepare()}
          aria-label={`${t(failed ? "retry" : "attachmentPrepareDocument")}: ${item.name}`}
        >
          <Icon name="search" className="size-3.5" />
          {t(
            loading
              ? "attachmentDocumentLoading"
              : failed
                ? "retry"
                : "attachmentPrepareDocument",
          )}
        </Button>
      )}
      {failed && (
        <span role="alert" className="text-xs text-destructive">
          {t("attachmentDocumentFailed")}
        </span>
      )}
      {url && (
        <span className="text-xs text-muted-foreground">
          {t("attachmentDocumentReady")}
        </span>
      )}
    </div>
  );
}
