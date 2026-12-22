"use client";

import { useSearchParams } from "next/navigation";
import { useCallback, useEffect, useState } from "react";
import { replaceListSearch } from "../../lib/list";
import {
  type PartyStatusFilter,
  partyListSearch,
  partyListStateFromSearch,
} from "./party-list-url";

/** Pause in typing before the search is sent to the server, as in the transactions list. */
const PARTY_SEARCH_DEBOUNCE_MS = 250;

/**
 * URL-backed state of a party list: search, status and the open detail. Every
 * change replaces the query string (never pushes), so back does not replay
 * keystrokes.
 */
export function usePartyListState() {
  const searchParams = useSearchParams();
  const [initial] = useState(() =>
    partyListStateFromSearch(searchParams.toString()),
  );
  const [searchInput, setSearchInput] = useState(initial.q);
  const [q, setQ] = useState(initial.q);
  const [status, setStatus] = useState<PartyStatusFilter>(initial.status);
  const [openId, setOpenId] = useState<string | null>(initial.open);

  useEffect(() => {
    const next = searchInput.trim();
    const timer = setTimeout(() => setQ(next), PARTY_SEARCH_DEBOUNCE_MS);
    return () => clearTimeout(timer);
  }, [searchInput]);

  useEffect(() => {
    replaceListSearch(
      partyListSearch(
        { q, status, open: openId },
        new URLSearchParams(window.location.search),
      ),
    );
  }, [q, status, openId]);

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
