"use client";

import type { DayClose } from "@falak/core/api/generated";
import { useDelayedLoading } from "@manovaspace/ui/loading";
import { useEffect, useMemo, useState } from "react";
import { SKELETON_DELAY_MS } from "../../components/loading/min-skeleton";
import ResponsiveSheet from "../../components/Sheet";
import { IconButton } from "../../components/ui";
import { type MessageKey, useI18n } from "../../lib/i18n";
import { opsApi } from "../../shared/api";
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
import { FinalizeDialog, ReopenDialog } from "./DayCloseDialogs";
import DayCloseHistory from "./DayCloseHistory";
import DayCloseSheetBody, { DayCloseSheetSkeleton } from "./DayCloseSheetBody";
import DayCloseSheetFooter from "./DayCloseSheetFooter";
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
import {
  extractUnmappedTarget,
  isVersionConflict,
  salesErrorKey,
} from "./model/errors";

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
  const canFixMapping =
    can("sales.channels.manage") || can("sales.day_close.finalize");

  const [savedRecord, setSavedRecord] = useState<DayClose | null>(null);
  const effectiveId = dayCloseId ?? savedRecord?.id ?? null;
  const detail = useDayClose(effectiveId);
  const record =
    effectiveId === null ? null : (detail.data ?? savedRecord ?? null);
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
  const channels = useSalesChannels(canRead || can("sales.channels.read"));
  const paymentMethods = useSalesPaymentMethods(canRead);
  const summary = useDayCloseSummary(canRead && record === null);
  const people = usePersonOptions(
    can("parties.read") || can("parties.names.read"),
  );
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
  const [unmappedTarget, setUnmappedTarget] = useState<string | null>(null);
  const [conflict, setConflict] = useState(false);
  const [savedNotice, setSavedNotice] = useState<MessageKey | null>(null);

  const save = useSaveDayClose();
  const finalize = useFinalizeDayClose();
  const reopen = useReopenDayClose();

  useEffect(() => {
    if (draft !== null) return;
    if (record) {
      setDraft(draftFromDayClose(record));
      return;
    }
    if (dayCloseId === null) {
      const onlySite = sites.length === 1 ? sites[0]?.id : "";
      const bySite = summary.data?.by_site ?? [];
      const date =
        (onlySite
          ? bySite.find((s) => s.site_id === onlySite)?.current_business_date
          : bySite[0]?.current_business_date) ?? tehranDate();
      setDraft(emptyDraft(onlySite ?? "", date));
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
  const clearError = () => {
    setError(null);
    setUnmappedTarget(null);
  };
  const failWith = (cause: unknown) => {
    const key = salesErrorKey(cause);
    setConflict(isVersionConflict(cause));
    setError(key);
    setUnmappedTarget(
      key === "dayCloseMissingMapping" ? extractUnmappedTarget(cause) : null,
    );
  };

  async function reloadConflict() {
    const result = await detail.refetch();
    if (!result.data) return;
    setDraft(draftFromDayClose(result.data));
    setConflict(false);
    clearError();
  }

  async function openExistingDayClose() {
    if (!draft?.siteId || !draft.businessDate) return;
    try {
      const page = await opsApi.listDayCloses({
        siteId: draft.siteId,
        from: draft.businessDate,
        to: draft.businessDate,
        page: 1,
        pageSize: 1,
      });
      const existing = page.items[0];
      if (existing) onCreated(existing.id);
    } catch (cause) {
      failWith(cause);
    }
  }

  async function saveDraft() {
    if (!draft) return;
    clearError();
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
      setSavedRecord(saved);
      setSavedNotice("dayCloseSaved");
      if (!dayCloseId) onCreated(saved.id);
    } catch (cause) {
      failWith(cause);
    }
  }

  function requestClose() {
    if (!draft) return;
    clearError();
    if (record === null && (draft.siteId === "" || draft.businessDate === "")) {
      setError("dayCloseSelectSite");
      return;
    }
    if (draft.countedCash.trim() === "") {
      setError("dayCloseCountedCashRequired");
      return;
    }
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
    clearError();
    setConflict(false);
    try {
      const closed = await finalize.mutateAsync({
        id: record?.id ?? null,
        version: record?.version ?? 0,
        draft,
        differenceNote,
        onSaved: (saved) => setSavedRecord(saved),
      });
      setDialog("none");
      setNote("");
      setSavedRecord(closed);
      setDraft(draftFromDayClose(closed));
      setSavedNotice("dayCloseClosedSuccess");
      if (!dayCloseId) onCreated(closed.id);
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
    clearError();
    try {
      const reopened = await reopen.mutateAsync({
        id: record.id,
        version: record.version,
        reason: reason.trim(),
      });
      setSavedRecord(reopened);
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
  const loading = (effectiveId !== null && detail.isPending) || draft === null;
  const showSkeleton = useDelayedLoading(loading, SKELETON_DELAY_MS);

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
            className="size-11 shrink-0 border-0 bg-transparent shadow-none hover:bg-muted"
            onClick={() => setView("history")}
          />
        ) : undefined
      }
      footer={showDetail ? footer : undefined}
      focusKey={view}
    >
      {showDetail && loading && showSkeleton && <DayCloseSheetSkeleton />}
      {!showDetail && record && <DayCloseHistory dayCloseId={record.id} />}
      {showDetail && draft && (
        <DayCloseSheetBody
          draft={draft}
          onChange={setDraft}
          record={record}
          sites={sites}
          cutoff={site?.business_day_cutoff ?? null}
          siteId={siteId}
          editable={editable}
          canFixMapping={canFixMapping}
          channels={channels.data ?? []}
          paymentMethods={paymentMethods.data ?? []}
          mappings={mappings.data ?? []}
          people={personOptions}
          error={error}
          unmappedTarget={unmappedTarget}
          conflict={conflict}
          savedNotice={savedNotice}
          onChooseSite={chooseSite}
          onReloadConflict={() => void reloadConflict()}
          onOpenExisting={() => void openExistingDayClose()}
        />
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
