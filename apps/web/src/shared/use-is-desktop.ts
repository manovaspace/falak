"use client";

import { useSyncExternalStore } from "react";

// Matches the shell's `lg` split: the phone top bar below it, the desktop header from it.
const DESKTOP_QUERY = "(min-width: 1024px)";

function subscribe(onChange: () => void) {
  if (typeof window === "undefined" || !window.matchMedia) return () => {};
  const media = window.matchMedia(DESKTOP_QUERY);
  media.addEventListener("change", onChange);
  return () => media.removeEventListener("change", onChange);
}

function getSnapshot() {
  return (
    typeof window !== "undefined" &&
    Boolean(window.matchMedia?.(DESKTOP_QUERY).matches)
  );
}

function getServerSnapshot() {
  return false;
}

/** True at 1024 px and wider. Updates when the viewport crosses the breakpoint. */
export function useIsDesktop(): boolean {
  return useSyncExternalStore(subscribe, getSnapshot, getServerSnapshot);
}
