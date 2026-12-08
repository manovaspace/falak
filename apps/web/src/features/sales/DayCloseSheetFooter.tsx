"use client";

import { Button } from "@manovaspace/ui";
import { useI18n } from "../../lib/i18n";

export type DayCloseSheetFooterProps = {
  editable: boolean;
  finalizable: boolean;
  reopenable: boolean;
  busy: boolean;
  /** False until the draft exists; save and close wait for it. */
  ready: boolean;
  onSave: () => void;
  onClose: () => void;
  onRequestClose: () => void;
  onRequestReopen: () => void;
};

/**
 * Sticky sheet footer: the secondary action first, the primary last. Open days
 * save and close; closed days reopen; a denied caller gets only Cancel.
 */
export default function DayCloseSheetFooter({
  editable,
  finalizable,
  reopenable,
  busy,
  ready,
  onSave,
  onClose,
  onRequestClose,
  onRequestReopen,
}: DayCloseSheetFooterProps) {
  const { t } = useI18n();
  return (
    <>
      {editable ? (
        <Button
          type="button"
          variant="secondary"
          size="touch"
          disabled={busy || !ready}
          onClick={onSave}
        >
          {t("dayCloseSaveAction")}
        </Button>
      ) : (
        <Button
          type="button"
          variant="secondary"
          size="touch"
          onClick={onClose}
        >
          {t("cancel")}
        </Button>
      )}
      {finalizable && (
        <Button
          type="button"
          size="touch"
          disabled={busy || !ready}
          aria-busy={busy || undefined}
          onClick={onRequestClose}
        >
          {t("dayCloseCloseAction")}
        </Button>
      )}
      {reopenable && (
        <Button
          type="button"
          size="touch"
          disabled={busy}
          onClick={onRequestReopen}
        >
          {t("dayCloseReopenAction")}
        </Button>
      )}
    </>
  );
}
