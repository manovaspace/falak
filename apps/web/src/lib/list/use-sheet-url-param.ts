"use client";

import { useSearchParams } from "next/navigation";
import { useCallback, useEffect, useRef, useState } from "react";
import { replaceListSearch } from "./list-state";

const SHEET_HISTORY_MARKER = "__falakSheetParam";

function readParam(searchParams: URLSearchParams, key: string): string | null {
  return searchParams.get(key)?.trim() || null;
}

function readWindowParam(key: string): string | null {
  if (typeof window === "undefined") return null;
  return new URLSearchParams(window.location.search).get(key)?.trim() || null;
}

function baseHistoryState(): Record<string, unknown> {
  const current = window.history.state;
  if (current && typeof current === "object" && !Array.isArray(current)) {
    return { ...(current as Record<string, unknown>) };
  }
  return {};
}

function isPushedBySheet(paramName: string): boolean {
  if (typeof window === "undefined") return false;
  const state = window.history.state;
  return (
    Boolean(state) &&
    typeof state === "object" &&
    (state as Record<string, unknown>)[SHEET_HISTORY_MARKER] === paramName
  );
}

/**
 * Syncs an open detail sheet's ID with a URL query parameter (e.g. `?open=<id>`
 * or `?transaction=<id>`) with full browser Back/Forward support on mobile and
 * desktop:
 * - Opening from a closed state pushes a history entry so Back closes the sheet
 *   and stays on the list with active filters intact.
 * - Switching from one open item to another replaces the current entry so Back
 *   returns directly to the list.
 * - Closing a sheet that was pushed in-app calls `history.back()` to keep the
 *   history stack clean; closing a cold deep link uses `replaceState` so the
 *   user stays on the list instead of leaving the app.
 */
export function useSheetUrlParam(
  paramName = "open",
): readonly [string | null, (nextId: string | null) => void] {
  const searchParams = useSearchParams();
  const paramValue = readParam(searchParams, paramName);
  const [value, setValueState] = useState<string | null>(paramValue);
  const valueRef = useRef<string | null>(value);
  const prevParamRef = useRef<string | null>(paramValue);
  valueRef.current = value;

  // Keep state in sync when a soft Next.js navigation actually changes this
  // query parameter (including clearing it back to null).
  useEffect(() => {
    if (prevParamRef.current === paramValue) return;
    prevParamRef.current = paramValue;
    setValueState(paramValue);
    if (readWindowParam(paramName) !== paramValue) {
      const params = new URLSearchParams(window.location.search);
      if (paramValue) params.set(paramName, paramValue);
      else params.delete(paramName);
      replaceListSearch(params);
    }
  }, [paramName, paramValue]);

  // Keep state in sync with browser Back/Forward (mobile swipe-back, Android
  // back, and desktop Back/Forward buttons).
  useEffect(() => {
    const onPopState = () => {
      setValueState(readWindowParam(paramName));
    };
    window.addEventListener("popstate", onPopState);
    return () => window.removeEventListener("popstate", onPopState);
  }, [paramName]);

  const setValue = useCallback(
    (nextId: string | null) => {
      const next = nextId?.trim() || null;
      const prev = valueRef.current;

      if (next === prev) return;

      if (typeof window === "undefined") {
        setValueState(next);
        return;
      }

      if (next) {
        const url = new URL(window.location.href);
        url.searchParams.set(paramName, next);
        try {
          if (prev === null) {
            window.history.pushState(
              { ...baseHistoryState(), [SHEET_HISTORY_MARKER]: paramName },
              "",
              url,
            );
          } else {
            window.history.replaceState(window.history.state, "", url);
          }
        } catch {
          // Sandboxed iframes and locked-down browsers can reject history writes.
        }
        setValueState(next);
        return;
      }

      if (isPushedBySheet(paramName)) {
        window.history.back();
        return;
      }

      const params = new URLSearchParams(window.location.search);
      params.delete(paramName);
      replaceListSearch(params);
      setValueState(null);
    },
    [paramName],
  );

  return [value, setValue] as const;
}
