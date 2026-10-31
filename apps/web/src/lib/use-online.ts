"use client";

import { useSyncExternalStore } from "react";

/** Browser connectivity; server renders and unknown environments assume online. */
export function getOnlineSnapshot(): boolean {
  return typeof navigator === "undefined" || navigator.onLine !== false;
}

/**
 * Listens for the browser's `online`/`offline` events. The target is
 * injectable so the subscription can be tested without a DOM.
 */
export function subscribeToOnline(
  onChange: () => void,
  target: EventTarget | undefined = typeof window === "undefined"
    ? undefined
    : window,
): () => void {
  if (!target) return () => {};
  target.addEventListener("online", onChange);
  target.addEventListener("offline", onChange);
  return () => {
    target.removeEventListener("online", onChange);
    target.removeEventListener("offline", onChange);
  };
}

/**
 * Current connectivity as React state. It re-renders on `online`/`offline`,
 * so the shell banner and submit copy stay honest without polling.
 */
export function useOnline(): boolean {
  return useSyncExternalStore(subscribeToOnline, getOnlineSnapshot, () => true);
}
