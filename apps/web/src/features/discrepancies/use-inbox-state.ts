import { useSearchParams } from "next/navigation";
import { useCallback, useEffect, useState } from "react";
import { replaceListSearch, useSheetUrlParam } from "../../lib/list";
import {
  buildInboxSearchParams,
  defaultInboxState,
  INBOX_SEARCH_MAX_LENGTH,
  type InboxState,
  parseInboxState,
} from "./model/inbox-query";

const SEARCH_DEBOUNCE_MS = 250;

/** Every URL param the inbox owns. Other params on the page are kept. */
const INBOX_PARAM_KEYS = [
  "status",
  "sort",
  "kind",
  "site",
  "module",
  "assignee",
  "due",
  "q",
] as const;

/**
 * The inbox filter state, mirrored to the URL, plus the paging count. Any
 * filter change starts again from one page. The open sheet uses
 * `useSheetUrlParam` so browser Back/Forward closes and reopens it cleanly.
 */
export function useInboxState() {
  const searchParams = useSearchParams();
  const paramsKey = searchParams.toString();
  const [openId, setOpenId] = useSheetUrlParam("open");
  const [state, setState] = useState<InboxState>(() => ({
    ...parseInboxState(searchParams),
    open: null,
  }));
  const [pageCount, setPageCount] = useState(1);
  const [searchDraft, setSearchDraft] = useState(state.q);
  const [assigneeDraft, setAssigneeDraft] = useState(state.assignee ?? "");

  // Re-sync state when in-page navigation (e.g. NotificationsSheet) changes query params.
  useEffect(() => {
    const next = {
      ...parseInboxState(new URLSearchParams(paramsKey)),
      open: null,
    };
    setState((prev) => {
      const prevKey = buildInboxSearchParams(prev).toString();
      const nextKey = buildInboxSearchParams(next).toString();
      if (prevKey === nextKey) return prev;
      return next;
    });
  }, [paramsKey]);

  // Writes the filter state to the URL with replace, so back does not replay keystrokes.
  useEffect(() => {
    const params = new URLSearchParams(window.location.search);
    for (const key of INBOX_PARAM_KEYS) params.delete(key);
    for (const [key, value] of buildInboxSearchParams({
      ...state,
      open: null,
    })) {
      params.set(key, value);
    }
    replaceListSearch(params);
  }, [state]);

  // The URL `q` follows the typed search after a short pause.
  useEffect(() => {
    const timer = setTimeout(() => {
      const q = searchDraft.trim().slice(0, INBOX_SEARCH_MAX_LENGTH);
      setState((prev) => (prev.q === q ? prev : { ...prev, q }));
      setPageCount(1);
    }, SEARCH_DEBOUNCE_MS);
    return () => clearTimeout(timer);
  }, [searchDraft]);

  // The assignee sub-page field follows the typed name after a short pause.
  useEffect(() => {
    const timer = setTimeout(() => {
      const assignee = assigneeDraft.trim().slice(0, 200) || null;
      setState((prev) =>
        prev.assignee === assignee ? prev : { ...prev, assignee },
      );
      setPageCount(1);
    }, SEARCH_DEBOUNCE_MS);
    return () => clearTimeout(timer);
  }, [assigneeDraft]);

  const openRecord = useCallback((id: string) => setOpenId(id), [setOpenId]);
  const update = useCallback(
    (patch: Partial<InboxState>) => {
      if ("open" in patch) {
        setOpenId(patch.open ?? null);
      }
      const { open: _ignored, ...rest } = patch;
      if (Object.keys(rest).length > 0) {
        setState((prev) => ({ ...prev, ...rest }));
        setPageCount(1);
      }
    },
    [setOpenId],
  );
  const resetAll = () => {
    setSearchDraft("");
    setAssigneeDraft("");
    setState({ ...defaultInboxState, open: null });
    setPageCount(1);
  };
  const showMore = () => setPageCount((count) => count + 1);

  return {
    state: { ...state, open: openId },
    pageCount,
    showMore,
    searchDraft,
    setSearchDraft,
    assigneeDraft,
    setAssigneeDraft,
    openRecord,
    update,
    resetAll,
  };
}
