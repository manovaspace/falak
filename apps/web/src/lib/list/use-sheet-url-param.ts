"use client";

import { useSearchParams } from "next/navigation";
import { useCallback, useEffect, useState } from "react";
import { replaceListSearch } from "./list-state";

function readParam(searchParams: URLSearchParams, key: string): string | null {
  return searchParams.get(key)?.trim() || null;
}

/**
 * Syncs an open detail sheet's ID with a URL query parameter (e.g. `?open=<id>`
 * or `?transaction=<id>`) using `history.replaceState` so active list filters
 * stay intact and browser back does not replay every sheet open/close.
 */
export function useSheetUrlParam(
  paramName = "open",
): readonly [string | null, (nextId: string | null) => void] {
  const searchParams = useSearchParams();
  const paramValue = readParam(searchParams, paramName);
  const [value, setValueState] = useState<string | null>(paramValue);

  useEffect(() => {
    if (paramValue) setValueState(paramValue);
  }, [paramValue]);

  useEffect(() => {
    const params = new URLSearchParams(window.location.search);
    if (value) params.set(paramName, value);
    else params.delete(paramName);
    replaceListSearch(params);
  }, [paramName, value]);

  const setValue = useCallback((nextId: string | null) => {
    setValueState(nextId?.trim() || null);
  }, []);

  return [value, setValue] as const;
}
