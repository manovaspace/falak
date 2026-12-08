"use client";

import { Alert, AlertDescription, Button } from "@manovaspace/ui";
import { useEffect, useMemo, useState } from "react";
import Icon from "../../components/Icon";
import ResponsiveSheet from "../../components/Sheet";
import { IconButton } from "../../components/ui";
import { type MessageKey, useI18n } from "../../lib/i18n";
import { useCan } from "../../shared/capabilities";
import {
  useDayClose,
  useDayCloseSummary,
  useFinalizeDayClose,
  useReopenDayClose,
  useSalesChannels,
  useSalesPaymentMethods,
  useSalesSites,
  useSaveDayClose,
  useSiteMappings,
} from "./api/day-closes";
import { usePersonOptions } from "./api/people";
import DayCloseCashBox from "./DayCloseCashBox";
import DayCloseClosedArtifacts, {
  DayCloseReopenedBanner,
} from "./DayCloseClosedArtifacts";
import DayCloseContextFields from "./DayCloseContextFields";
import { FinalizeDialog, ReopenDialog } from "./DayCloseDialogs";
import DayCloseHistory from "./DayCloseHistory";
import DayCloseSalesSection from "./DayCloseSalesSection";
import DayCloseSheetFooter from "./DayCloseSheetFooter";
import DayCloseTips from "./DayCloseTips";
import { tehranDate } from "./model/business-date";
import {
  type DayCloseDraft,
  draftFromDayClose,
  emptyDraft,
} from "./model/day-close-draft";
import { draftTipRows, liveDifferences } from "./model/day-close-live";
import {
  type FinalizeWarning,
  finalizeNoteSatisfied,
  finalizeWarning,
  tipRowsProblem,
} from "./model/day-close-math";
import { isVersionConflict, salesErrorKey } from "./model/errors";

type Dialog = "none" | "finalize" | "reopen";

export type DayCloseSheetProps = {
  /** The day close to open, or null for a new one. */
  dayCloseId: string | null;
  /** Called with the id once a new day close has been saved, so the list can open it. */
  onCreated: (id: string) => void;
  onClose: () => void;
};

/**
 * The full sheet of one day close: the detail form and the revision history
 * switch inside one sheet. Saving and closing run through the server; the
 * sheet holds the draft and the dialogs.
 */
export default function DayCloseSheet({
  dayCloseId,
  onCreated,
  onClose,
}: DayCloseSheetProps) {
  const { t } = useI18n();
  const can = useCan();
  const canRead = can("sales.day_close.read");
  const canWrite = can("sales.day_close.write");
  const canFinalizePermission = can("sales.day_close.finalize");

  const detail = useDayClose(dayCloseId);
  const record = dayCloseId === null ? null : (detail.data ?? null);
  const allowed = record?.allowed_actions ?? [];
  const editable = record
    ? record.status === "open" && allowed.includes("edit")
    : canWrite;
  const finalizable = record
    ? record.status === "open" && allowed.includes("finalize")
    : canFinalizePermission;
  const reopenable = record
    ? record.status === "closed" && allowed.includes("reopen")
    : false;

  const sitesQuery = useSalesSites(canRead);
  const sites = sitesQuery.data ?? [];
  const channels = useSalesChannels(can("sales.channels.read"));
  const paymentMethods = useSalesPaymentMethods(canRead);
  const summary = useDayCloseSummary(canRead && record === null);
  const people = usePersonOptions(can("parties.read"));
  const personOptions = useMemo(
    () => (people.data ?? []).filter((p) => p.isActive),
    [people.data],
  );

  const [draft, setDraft] = useState<DayCloseDraft | null>(null);
  const siteId = draft?.siteId ?? record?.site_id ?? "";
  const mappings = useSiteMappings(siteId, canRead);
  const site = sites.find((s) => s.id === siteId);

  const [view, setView] = useState<"detail" | "history">("detail");
  const [dialog, setDialog] = useState<Dialog>("none");
  const [warning, setWarning] = useState<FinalizeWarning | null>(null);
  const [note, setNote] = useState("");
  const [noteError, setNoteError] = useState(false);
  const [reason, setReason] = useState("");
  const [reasonError, setReasonError] = useState(false);
  const [error, setError] = useState<MessageKey | null>(null);
  const [conflict, setConflict] = useState(false);
  const [savedNotice, setSavedNotice] = useState<MessageKey | null>(null);

  const save = useSaveDayClose();
  const finalize = useFinalizeDayClose();
  const reopen = useReopenDayClose();

  // The form starts from the saved record, or a blank day for a new one once the defaults are known.
  useEffect(() => {
    if (draft !== null) return;
    if (record) {
      setDraft(draftFromDayClose(record));
      return;
    }
    if (dayCloseId === null) {
      const onlySite = sites.length === 1 ? sites[0]?.id : "";
      const date = summary.data?.by_site.find(
        (s) => s.site_id === onlySite,
      )?.current_business_date;
      setDraft(emptyDraft(onlySite ?? "", date ?? tehranDate()));
    }
  }, [draft, record, dayCloseId, sites, summary.data]);

  const chooseSite = (nextSite: string) => {
    if (!draft) return;
    const date = summary.data?.by_site.find(
      (s) => s.site_id === nextSite,
    )?.current_business_date;
    setDraft({
      ...draft,
      siteId: nextSite,
      businessDate: date ?? draft.businessDate,
    });
  };

  const busy = save.isPending || finalize.isPending || reopen.isPending;
  const failWith = (cause: unknown) => {
    setConflict(isVersionConflict(cause));
    setError(salesErrorKey(cause));
  };

  async function saveDraft() {
    if (!draft) return;
    setError(null);
    setConflict(false);
    setSavedNotice(null);
    if (record === null && (draft.siteId === "" || draft.businessDate === "")) {
      setError("dayCloseSelectSite");
      return;
    }
    if (tipRowsProblem(draftTipRows(draft)) !== null) {
      setError("dayCloseInvalid");
      return;
    }
    try {
      const saved = await save.mutateAsync({
        id: record?.id ?? null,
        version: record?.version ?? 0,
        draft,
      });
      setSavedNotice("dayCloseSaved");
      if (!record) onCreated(saved.id);
    } catch (cause) {
      failWith(cause);
    }
  }

  // Closing with a difference opens the warning; a difference the sheet cannot see yet
  // (a day not saved before) comes back from the server as a refusal, and opens it then.
  function requestClose() {
    if (!draft) return;
    const next = finalizeWarning(liveDifferences(record, draft));
    if (next.required) {
      setWarning(next);
      setNoteError(false);
      setDialog("finalize");
      return;
    }
    void runFinalize("");
  }

  async function runFinalize(differenceNote: string) {
    if (!draft) return;
    setError(null);
    setConflict(false);
    try {
      const closed = await finalize.mutateAsync({
        id: record?.id ?? null,
        version: record?.version ?? 0,
        draft,
        differenceNote,
      });
      setDialog("none");
      setNote("");
      setDraft(draftFromDayClose(closed));
      setSavedNotice("dayCloseClosedSuccess");
      if (!record) onCreated(closed.id);
    } catch (cause) {
      if (salesErrorKey(cause) === "dayCloseDifferenceNoteRequired") {
        setWarning(
          warning ?? { required: true, cashDifference: 0, tipBoxDifference: 0 },
        );
        setDialog("finalize");
        return;
      }
      setDialog("none");
      failWith(cause);
    }
  }

  function confirmFinalize() {
    if (!warning || !finalizeNoteSatisfied(warning, note)) {
      setNoteError(true);
      return;
    }
    void runFinalize(note.trim());
  }

  async function confirmReopen() {
    if (!record) return;
    if (reason.trim() === "") {
      setReasonError(true);
      return;
    }
    setError(null);
    try {
      const reopened = await reopen.mutateAsync({
        id: record.id,
        version: record.version,
        reason: reason.trim(),
      });
      setDraft(draftFromDayClose(reopened));
      setReason("");
      setReasonError(false);
      setDialog("none");
      setSavedNotice(null);
    } catch (cause) {
      failWith(cause);
    }
  }

  const title =
    record === null ? t("dayCloseNewTitle") : t("dayCloseSheetTitle");
  const historyAvailable = canRead && record !== null;
  const showDetail = view === "detail";
  const loading = (dayCloseId !== null && detail.isPending) || draft === null;

  const footer = (
    <DayCloseSheetFooter
      editable={editable}
      finalizable={finalizable}
      reopenable={reopenable}
      busy={busy}
      ready={draft !== null}
      onSave={() => void saveDraft()}
      onClose={onClose}
      onRequestClose={requestClose}
      onRequestReopen={() => setDialog("reopen")}
    />
  );

  return (
    <ResponsiveSheet
      variant="full"
      title={showDetail ? title : t("dayCloseHistoryTitle")}
      onClose={onClose}
      onBack={showDetail ? undefined : () => setView("detail")}
      actions={
        showDetail && historyAvailable ? (
          <IconButton
            type="button"
            icon="history"
            label={t("dayCloseHistoryAction")}
            className="size-11 shrink-0 shadow-none border-0 bg-transparent hover:bg-muted"
            onClick={() => setView("history")}
          />
        ) : undefined
      }
      footer={showDetail ? footer : undefined}
      focusKey={view}
    >
      {showDetail && loading && (
        <p className="text-sm text-muted-foreground">{t("loading")}</p>
      )}
      {!showDetail && record && <DayCloseHistory dayCloseId={record.id} />}
      {showDetail && draft && (
        <div className="flex flex-col gap-4">
          {record?.reopen_reason && record.status === "open" && (
            <DayCloseReopenedBanner reason={record.reopen_reason} />
          )}
          {error && (
            <Alert variant="destructive">
              <AlertDescription>
                {t(error)}
                {conflict && (
                  <Button
                    type="button"
                    variant="link"
                    size="touch"
                    className="ms-2"
                    onClick={() => void detail.refetch()}
                  >
                    {t("dayCloseReload")}
                  </Button>
                )}
              </AlertDescription>
            </Alert>
          )}
          {savedNotice && (
            <Alert>
              <AlertDescription>
                <Icon name="check" className="inline size-4 me-1" />
                {t(savedNotice)}
              </AlertDescription>
            </Alert>
          )}
          <DayCloseContextFields
            draft={draft}
            record={record}
            sites={sites}
            cutoff={site?.business_day_cutoff ?? null}
            onChooseSite={chooseSite}
            onDateChange={(next) => setDraft({ ...draft, businessDate: next })}
          />
          <DayCloseSalesSection
            draft={draft}
            onChange={setDraft}
            editable={editable}
            channels={channels.data ?? []}
            paymentMethods={paymentMethods.data ?? []}
            mappings={mappings.data ?? []}
          />
          <div className="grid gap-4 md:grid-cols-2">
            <DayCloseCashBox
              draft={draft}
              onChange={setDraft}
              editable={editable}
              record={record}
            />
            <DayCloseTips
              draft={draft}
              onChange={setDraft}
              editable={editable}
              record={record}
              paymentMethods={paymentMethods.data ?? []}
              people={personOptions}
            />
          </div>
          {record?.status === "closed" && (
            <DayCloseClosedArtifacts record={record} />
          )}
        </div>
      )}
      {draft && warning && (
        <FinalizeDialog
          open={dialog === "finalize"}
          warning={warning}
          note={note}
          onNoteChange={(next) => {
            setNote(next);
            setNoteError(false);
          }}
          noteError={noteError}
          pending={finalize.isPending}
          onCancel={() => setDialog("none")}
          onConfirm={confirmFinalize}
        />
      )}
      <ReopenDialog
        open={dialog === "reopen"}
        reason={reason}
        onReasonChange={(next) => {
          setReason(next);
          setReasonError(false);
        }}
        reasonError={reasonError}
        pending={reopen.isPending}
        errorKey={error}
        onCancel={() => setDialog("none")}
        onConfirm={() => void confirmReopen()}
      />
    </ResponsiveSheet>
  );
}
