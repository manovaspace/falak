"use client";

import { useSearchParams } from "next/navigation";
import { useCallback, useEffect, useState } from "react";
import { replaceListSearch, useSheetUrlParam } from "../../lib/list";
import {
  type PartyStatusFilter,
  partyListSearch,
  partyListStateFromSearch,
} from "./party-list-url";

/** Pause in typing before the search is sent to the server, as in the transactions list. */
const PARTY_SEARCH_DEBOUNCE_MS = 250;

/**
 * URL-backed state of a party list: search, status and the open detail. Search
 * and status replace the query string (never push), so back does not replay
 * keystrokes; the open sheet uses `useSheetUrlParam` for Back/Forward support.
 */
export function usePartyListState() {
  const searchParams = useSearchParams();
  const [initial] = useState(() =>
    partyListStateFromSearch(searchParams.toString()),
  );
  const [searchInput, setSearchInput] = useState(initial.q);
  const [q, setQ] = useState(initial.q);
  const [status, setStatus] = useState<PartyStatusFilter>(initial.status);
  const [openId, setOpenId] = useSheetUrlParam("open");

  useEffect(() => {
    const next = searchInput.trim();
    const timer = setTimeout(() => setQ(next), PARTY_SEARCH_DEBOUNCE_MS);
    return () => clearTimeout(timer);
  }, [searchInput]);

  useEffect(() => {
    const current = new URLSearchParams(window.location.search);
    const currentOpen = current.get("open")?.trim() || null;
    replaceListSearch(
      partyListSearch({ q, status, open: currentOpen }, current),
    );
  }, [q, status]);

  const clearFilters = useCallback(() => {
    setSearchInput("");
    setQ("");
    setStatus("all");
  }, []);

  return {
    searchInput,
    setSearchInput,
    q,
    status,
    setStatus,
    openId,
    setOpenId,
    clearFilters,
    hasFilters: q !== "" || status !== "all",
  };
}
