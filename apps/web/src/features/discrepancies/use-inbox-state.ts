import { useSearchParams } from "next/navigation";
import { useEffect, useState } from "react";
import { replaceListSearch } from "../../lib/list";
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
  "open",
] as const;

/**
 * The inbox filter state, mirrored to the URL, plus the paging count. Any
 * filter change starts again from one page.
 */
export function useInboxState() {
  const searchParams = useSearchParams();
  const paramsKey = searchParams.toString();
  const [state, setState] = useState<InboxState>(() =>
    parseInboxState(searchParams),
  );
  const [pageCount, setPageCount] = useState(1);
  const [searchDraft, setSearchDraft] = useState(state.q);
  const [assigneeDraft, setAssigneeDraft] = useState(state.assignee ?? "");

  // Re-sync state when in-page navigation (e.g. NotificationsSheet) changes query params.
  useEffect(() => {
    const next = parseInboxState(new URLSearchParams(paramsKey));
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
    for (const [key, value] of buildInboxSearchParams(state)) {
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

  const openRecord = (id: string) =>
    setState((prev) => ({ ...prev, open: id }));
  const update = (patch: Partial<InboxState>) => {
    setState((prev) => ({ ...prev, ...patch }));
    if (Object.keys(patch).some((key) => key !== "open")) setPageCount(1);
  };
  const resetAll = () => {
    setSearchDraft("");
    setAssigneeDraft("");
    setState({ ...defaultInboxState, open: state.open });
    setPageCount(1);
  };
  const showMore = () => setPageCount((count) => count + 1);

  return {
    state,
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
