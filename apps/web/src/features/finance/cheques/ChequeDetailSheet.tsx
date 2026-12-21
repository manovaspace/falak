"use client";

import type { Cheque } from "@falak/core/api/generated";
import { Button } from "@manovaspace/ui";
import type { ReactNode } from "react";
import { InlineLoadError } from "../../../components/InlineLoadError";
import ResponsiveSheet from "../../../components/Sheet";
import { useI18n } from "../../../lib/i18n";
import { useCan } from "../../../shared/capabilities";
import { isNotFound } from "../../../shared/errors";
import { useCheque, useChequeEvents } from "./api/cheques";
import { ChequeActionButtons } from "./ChequeActionFooter";
import {
  type ChequeDetailSection,
  DEFAULT_CHEQUE_SECTIONS,
} from "./ChequeDetailSections";
import { counterpartyName } from "./ChequeRows";

export type ChequeDetailSheetProps = {
  /** The cheque to show; null closes the sheet. */
  chequeId: string | null;
  onClose: () => void;
  /**
   * The sections of the sheet, top to bottom. The register uses the defaults.
   * Later cheque screens pass their own list to add sections, and never copy
   * this component.
   */
  sections?: ChequeDetailSection[];
  /**
   * Runs an action from the footer, with the kind the API allowed. Without it
   * the footer buttons stay visible but disabled.
   */
  onAction?: (kind: string, cheque: Cheque) => void;
};

/**
 * The cheque sheet: loads the cheque and its events, shows the sections and the
 * footer actions from `allowed_actions`. The sheet mounts only while a cheque is open.
 */
export function ChequeDetailSheet({
  chequeId,
  onClose,
  sections = DEFAULT_CHEQUE_SECTIONS,
  onAction,
}: ChequeDetailSheetProps) {
  if (chequeId === null) return null;
  return (
    <ChequeDetailBody
      chequeId={chequeId}
      onClose={onClose}
      sections={sections}
      onAction={onAction}
    />
  );
}

function ChequeDetailBody({
  chequeId,
  onClose,
  sections,
  onAction,
}: Required<Pick<ChequeDetailSheetProps, "sections">> &
  Omit<ChequeDetailSheetProps, "chequeId" | "sections"> & {
    chequeId: string;
  }) {
  const { t } = useI18n();
  const can = useCan();
  const detail = useCheque(chequeId);
  const events = useChequeEvents(chequeId);
  const cheque = detail.data;
  const notFound = isNotFound(detail.error);
  const counterparty = cheque ? counterpartyName(cheque) : null;
  const canEditDraft =
    Boolean(cheque) &&
    (cheque?.status === "drafted" || cheque?.status === "received") &&
    can("finance.cheques.write") &&
    Boolean(onAction);

  let body: ReactNode;
  if (cheque) {
    body = (
      <div className="flex flex-col gap-4">
        {sections
          .filter((section) => !section.when || section.when(cheque))
          .map(({ id, Section }) => (
            <Section key={id} cheque={cheque} events={events.data} />
          ))}
      </div>
    );
  } else if (detail.isError) {
    body = (
      <InlineLoadError
        message={notFound ? t("chequesNotFound") : t("chequesDetailLoadError")}
        onRetry={() => void detail.refetch()}
      />
    );
  } else {
    body = (
      <div className="flex flex-col gap-3" aria-busy="true">
        <div className="h-24 w-full rounded-md bg-muted" />
        <div className="h-40 w-full rounded-md bg-muted" />
      </div>
    );
  }

  return (
    <ResponsiveSheet
      variant="full"
      title={
        cheque
          ? `${cheque.serial}${counterparty ? ` · ${counterparty}` : ""}`
          : t("chequesTitle")
      }
      onClose={onClose}
      footer={
        cheque ? (
          <>
            <Button
              type="button"
              variant="outline"
              size="touch"
              onClick={onClose}
            >
              {t("close")}
            </Button>
            {canEditDraft && cheque && (
              <Button
                type="button"
                variant="outline"
                size="touch"
                onClick={() => onAction?.("edit", cheque)}
              >
                {t("chequesEditAction")}
              </Button>
            )}
            <ChequeActionButtons cheque={cheque} onAction={onAction} />
          </>
        ) : undefined
      }
    >
      {body}
    </ResponsiveSheet>
  );
}
