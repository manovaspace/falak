"use client";

import { useI18n } from "../../lib/i18n";
import { usePeople } from "./people-provider";

/**
 * Says so when the records could not be loaded or the last edit did not reach
 * the API, instead of letting a manager believe a change was saved. A conflict
 * means another manager saved first and their version was loaded.
 */
export function PeopleSyncNotice() {
  const { t } = useI18n();
  const { loadFailed, syncStatus } = usePeople();
  const key = loadFailed
    ? "peopleLoadFailed"
    : syncStatus === "error"
      ? "peopleSaveFailed"
      : syncStatus === "conflict"
        ? "peopleSaveConflict"
        : null;
  if (!key) return null;
  return (
    <p
      role="alert"
      className="rounded-lg border border-destructive/40 bg-destructive/10 px-3 py-2 text-sm text-foreground"
    >
      {t(key)}
    </p>
  );
}

export default PeopleSyncNotice;
