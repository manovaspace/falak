"use client";

import { useCallback, useEffect, useRef, useState } from "react";

/** How long an inline save confirmation stays on screen. */
export const SAVED_NOTICE_MS = 4_000;

export interface SavedNotice {
  message: string;
  expiresAt: number;
}

/**
 * Builds the notice a save shows. The clock is injected so the 4 s window can
 * be tested without fake timers.
 */
export function createSavedNotice(
  message: string,
  now: number,
  durationMs: number = SAVED_NOTICE_MS,
): SavedNotice {
  return { message, expiresAt: now + durationMs };
}

/** Whether a notice is still inside its display window at `now`. */
export function isSavedNoticeVisible(
  notice: SavedNotice | null,
  now: number,
): boolean {
  return notice !== null && now < notice.expiresAt;
}

export interface SavedNoticeControl {
  notice: SavedNotice | null;
  /** Shows a message and restarts the 4 s window; replaces any previous one. */
  show: (message: string) => void;
  /** Hides the message now, e.g. when the next edit begins. */
  clear: () => void;
}

/**
 * Inline save confirmation state. One message at a time, cleared by a timer or
 * by the next edit; there is no queue and no global provider.
 */
export function useSavedNotice(
  durationMs: number = SAVED_NOTICE_MS,
): SavedNoticeControl {
  const [notice, setNotice] = useState<SavedNotice | null>(null);
  const timer = useRef<ReturnType<typeof setTimeout> | null>(null);

  const clearTimer = useCallback(() => {
    if (timer.current !== null) {
      clearTimeout(timer.current);
      timer.current = null;
    }
  }, []);

  const clear = useCallback(() => {
    clearTimer();
    setNotice(null);
  }, [clearTimer]);

  const show = useCallback(
    (message: string) => {
      clearTimer();
      setNotice(createSavedNotice(message, Date.now(), durationMs));
      timer.current = setTimeout(() => {
        timer.current = null;
        setNotice(null);
      }, durationMs);
    },
    [clearTimer, durationMs],
  );

  useEffect(() => clearTimer, [clearTimer]);

  return { notice, show, clear };
}
