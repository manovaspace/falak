"use client";

import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import type {
  UseAppVersionUpdateOptions,
  UseAppVersionUpdateResult,
} from "./types";
import { fetchWebVersion } from "./version-info";
import { resolveWebVersionIdentity } from "./web-version-identity";

export const DEFAULT_WEB_VERSION_ENDPOINT = "/api/web-version";
export const DEFAULT_POLL_INTERVAL_MS = 10 * 60 * 1000; // 10 minutes
export const DEFAULT_STALE_TIME_MS = 2 * 60 * 1000; // 2 minutes
export const DEFAULT_SNOOZE_MS = 60 * 60 * 1000; // 1 hour
export const DEFAULT_RELOAD_COOLDOWN_MS = 5 * 60 * 1000; // 5 minutes
export const DEFAULT_STORAGE_KEY = "orbit.update_notice_snooze";
export const DEFAULT_RELOAD_STORAGE_KEY = "orbit.update_reload_attempt";

export interface UpdateSnooze {
  buildId: string;
  until: number;
}

export interface ReloadAttempt {
  buildId: string;
  at: number;
}

/**
 * Parses the persisted snooze record. Never throws; returns null for missing,
 * malformed or wrongly typed input.
 */
export function parseSnooze(raw: string | null): UpdateSnooze | null {
  if (!raw) return null;
  try {
    const data: unknown = JSON.parse(raw);
    if (typeof data !== "object" || data === null) return null;
    const { buildId, until } = data as Record<string, unknown>;
    if (typeof buildId !== "string") return null;
    if (typeof until !== "number" || !Number.isFinite(until)) return null;
    return { buildId, until };
  } catch {
    return null;
  }
}

/**
 * Parses the persisted reload-attempt record. Never throws; returns null for
 * missing, malformed or wrongly typed input.
 */
export function parseReloadAttempt(raw: string | null): ReloadAttempt | null {
  if (!raw) return null;
  try {
    const data: unknown = JSON.parse(raw);
    if (typeof data !== "object" || data === null) return null;
    const { buildId, at } = data as Record<string, unknown>;
    if (typeof buildId !== "string" || !buildId) return null;
    if (typeof at !== "number" || !Number.isFinite(at)) return null;
    return { buildId, at };
  } catch {
    return null;
  }
}

/**
 * True only when the snooze targets this exact build id and has not expired.
 */
export function isSnoozed(
  snooze: UpdateSnooze | null,
  buildId: string | null,
  now: number,
): boolean {
  if (!snooze || buildId === null) return false;
  return snooze.buildId === buildId && snooze.until > now;
}

/**
 * True only when a reload for this build id was attempted within the cooldown
 * window, preventing immediate reload loops without silencing updates forever.
 */
export function isReloadAttemptCoolingDown(
  attempt: ReloadAttempt | null,
  buildId: string | null,
  now: number,
  cooldownMs: number = DEFAULT_RELOAD_COOLDOWN_MS,
): boolean {
  if (!attempt || !buildId) return false;
  if (attempt.buildId !== buildId) return false;
  return now - attempt.at < cooldownMs;
}

export interface ResolveUpdateAvailableParams {
  localBuildId: string;
  localEnvironment?: string;
  remoteBuildId: string;
  reloadedForBuildId?: string | null;
}

export function resolveUpdateAvailable({
  localBuildId,
  localEnvironment,
  remoteBuildId,
  reloadedForBuildId,
}: ResolveUpdateAvailableParams): boolean {
  if (!remoteBuildId || remoteBuildId === "unknown") return false;
  if (!localBuildId) return false;
  if (localBuildId === "local" && localEnvironment === "development")
    return false;
  // A reload to this build was already tried and the page still runs another
  // build: stop nagging instead of looping on reload.
  if (reloadedForBuildId && reloadedForBuildId === remoteBuildId) return false;
  return localBuildId !== remoteBuildId;
}

export function useAppVersionUpdate(
  options: UseAppVersionUpdateOptions = {},
): UseAppVersionUpdateResult {
  const {
    endpoint = DEFAULT_WEB_VERSION_ENDPOINT,
    pollIntervalMs = DEFAULT_POLL_INTERVAL_MS,
    staleTimeMs = DEFAULT_STALE_TIME_MS,
    snoozeMs = DEFAULT_SNOOZE_MS,
    storageKey = DEFAULT_STORAGE_KEY,
    packageVersion,
    enabled = true,
  } = options;

  const localIdentity = useMemo(
    () => resolveWebVersionIdentity({ packageVersion }),
    [packageVersion],
  );

  const [remoteBuildId, setRemoteBuildId] = useState<string | null>(null);
  const [remoteVersion, setRemoteVersion] = useState<string | null>(null);
  const [remoteBuiltAt, setRemoteBuiltAt] = useState<string | null>(null);
  const [snooze, setSnooze] = useState<UpdateSnooze | null>(null);
  const [reloadAttempt, setReloadAttempt] = useState<ReloadAttempt | null>(
    null,
  );
  const [now, setNow] = useState<number>(0);

  const lastCheckRef = useRef<number>(0);
  const inFlightRef = useRef<boolean>(false);
  const abortControllerRef = useRef<AbortController | null>(null);

  // Read snooze record and reload attempt once mounted (SSR safe).
  useEffect(() => {
    if (typeof window === "undefined") return;
    setNow(Date.now());

    try {
      const raw = window.localStorage.getItem(storageKey);
      setSnooze(parseSnooze(raw));
    } catch {
      // Ignore storage read errors (e.g. sandboxed iframe or private browsing)
    }

    try {
      const attempted = window.sessionStorage.getItem(
        DEFAULT_RELOAD_STORAGE_KEY,
      );
      setReloadAttempt(parseReloadAttempt(attempted));
    } catch {
      // Ignore storage read errors
    }

    const handleStorage = (event: StorageEvent) => {
      if (event.key !== storageKey) return;
      setSnooze(parseSnooze(event.newValue));
      setNow(Date.now());
    };

    window.addEventListener("storage", handleStorage);
    return () => {
      window.removeEventListener("storage", handleStorage);
    };
  }, [storageKey]);

  // Re-evaluate `now` when an active snooze or reload cooldown expires.
  useEffect(() => {
    if (typeof window === "undefined" || now === 0) return;

    const deadlines: number[] = [];
    if (snooze && snooze.until > now) {
      deadlines.push(snooze.until - now);
    }
    if (reloadAttempt) {
      const cooldownUntil = reloadAttempt.at + DEFAULT_RELOAD_COOLDOWN_MS;
      if (cooldownUntil > now) {
        deadlines.push(cooldownUntil - now);
      }
    }
    if (deadlines.length === 0) return;

    const nextDelay = Math.min(...deadlines);
    const timerId = setTimeout(() => {
      setNow(Date.now());
    }, nextDelay);

    return () => {
      clearTimeout(timerId);
    };
  }, [now, reloadAttempt, snooze]);

  const notifyRemoteBuildId = useCallback(
    (buildId: string, version?: string, builtAt?: string) => {
      if (!buildId) return;
      setRemoteBuildId((prev) => (prev === buildId ? prev : buildId));
      if (version !== undefined) {
        setRemoteVersion((prev) => (prev === version ? prev : version));
      }
      if (builtAt !== undefined) {
        setRemoteBuiltAt((prev) => (prev === builtAt ? prev : builtAt));
      }
    },
    [],
  );

  const check = useCallback(async () => {
    if (!enabled || inFlightRef.current) return;
    const checkedAt = Date.now();
    lastCheckRef.current = checkedAt;

    const controller = new AbortController();
    abortControllerRef.current = controller;
    inFlightRef.current = true;

    try {
      const metadata = await fetchWebVersion(endpoint, controller.signal);
      if (controller.signal.aborted) return;
      if (metadata.status === "available") {
        setRemoteBuildId((prev) =>
          prev === metadata.identity.buildId ? prev : metadata.identity.buildId,
        );
        setRemoteVersion((prev) =>
          prev === metadata.identity.version ? prev : metadata.identity.version,
        );
        setRemoteBuiltAt((prev) =>
          prev === metadata.identity.builtAt ? prev : metadata.identity.builtAt,
        );
      }
    } catch {
      // Ignore network or abort errors during background check
    } finally {
      if (abortControllerRef.current === controller) {
        abortControllerRef.current = null;
      }
      inFlightRef.current = false;
    }
  }, [endpoint, enabled]);

  useEffect(() => {
    if (!enabled) return;

    // Trigger initial check
    void check();

    if (typeof window === "undefined") return;

    const checkIfStale = () => {
      const current = Date.now();
      if (current - lastCheckRef.current >= staleTimeMs) {
        void check();
      }
    };

    const handleVisibilityChange = () => {
      if (document.visibilityState === "visible") {
        checkIfStale();
      }
    };

    const handleOnline = () => {
      checkIfStale();
    };

    document.addEventListener("visibilitychange", handleVisibilityChange);
    window.addEventListener("online", handleOnline);

    let intervalId: ReturnType<typeof setInterval> | undefined;
    if (pollIntervalMs > 0) {
      intervalId = setInterval(() => {
        void check();
      }, pollIntervalMs);
    }

    return () => {
      abortControllerRef.current?.abort();
      document.removeEventListener("visibilitychange", handleVisibilityChange);
      window.removeEventListener("online", handleOnline);
      if (intervalId) {
        clearInterval(intervalId);
      }
    };
  }, [check, enabled, pollIntervalMs, staleTimeMs]);

  const reloadApp = useCallback(() => {
    if (typeof window === "undefined" || !window.location) return;
    if (remoteBuildId) {
      const attempt: ReloadAttempt = {
        buildId: remoteBuildId,
        at: Date.now(),
      };
      try {
        window.sessionStorage.setItem(
          DEFAULT_RELOAD_STORAGE_KEY,
          JSON.stringify(attempt),
        );
      } catch {
        // Ignore storage write errors
      }
    }
    window.location.reload();
  }, [remoteBuildId]);

  const dismissUpdate = useCallback(() => {
    if (!remoteBuildId || typeof window === "undefined") return;
    const current = Date.now();
    const next: UpdateSnooze = {
      buildId: remoteBuildId,
      until: current + snoozeMs,
    };
    setSnooze(next);
    setNow(current);
    try {
      window.localStorage.setItem(storageKey, JSON.stringify(next));
    } catch {
      // Ignore storage write errors
    }
  }, [remoteBuildId, snoozeMs, storageKey]);

  const activeReloadGuard = isReloadAttemptCoolingDown(
    reloadAttempt,
    remoteBuildId,
    now,
  )
    ? (reloadAttempt?.buildId ?? null)
    : null;

  const isUpdateAvailable = resolveUpdateAvailable({
    localBuildId: localIdentity.buildId,
    localEnvironment: localIdentity.environment,
    remoteBuildId: remoteBuildId ?? "",
    reloadedForBuildId: activeReloadGuard,
  });

  const newBuildId = isUpdateAvailable ? remoteBuildId : null;
  const newVersion = isUpdateAvailable ? remoteVersion : null;
  const newBuiltAt = isUpdateAvailable ? remoteBuiltAt : null;
  const isDismissed = isSnoozed(snooze, newBuildId, now);

  return {
    isUpdateAvailable,
    currentVersion: localIdentity.version,
    currentBuildId: localIdentity.buildId,
    newVersion,
    newBuildId,
    newBuiltAt,
    isDismissed,
    reloadApp,
    dismissUpdate,
    notifyRemoteBuildId,
  };
}

export type { UseAppVersionUpdateOptions, UseAppVersionUpdateResult };
