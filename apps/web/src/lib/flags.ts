"use client";

import { useEffect, useState } from "react";

/**
 * Application feature flags and runtime capability policy.
 */
export interface FeatureFlags {
  /**
   * Fast-switch test credentials for Admin and Staff personas on login screen.
   * Enabled in local development and on Vercel preview/demo deployments.
   */
  quickLogin: boolean;
}

export type FeatureFlagKey = keyof FeatureFlags;

export type EnvRecord = NodeJS.ProcessEnv | Record<string, string | undefined>;

export interface FlagResolutionContext {
  env?: EnvRecord;
  hostname?: string;
  search?: string;
}

/**
 * Detects if the current runtime is hosted on Vercel (production showcase or preview).
 */
export function isVercelEnvironment(
  env: EnvRecord = typeof process !== "undefined" ? process.env : {},
  hostname = typeof window !== "undefined" ? window.location.hostname : "",
): boolean {
  if (
    env?.NEXT_PUBLIC_IS_VERCEL === "true" ||
    env?.NEXT_PUBLIC_IS_VERCEL === "1" ||
    env?.VERCEL === "1" ||
    env?.VERCEL === "true"
  ) {
    return true;
  }
  if (
    hostname &&
    (hostname.endsWith(".vercel.app") ||
      hostname.includes("vercel") ||
      hostname.includes("demo"))
  ) {
    return true;
  }
  return false;
}

/**
 * Detects if running on a local developer machine or private test subnet.
 */
export function isLocalEnvironment(
  env: EnvRecord = typeof process !== "undefined" ? process.env : {},
  hostname = typeof window !== "undefined" ? window.location.hostname : "",
): boolean {
  if (env?.NODE_ENV !== "production") {
    return true;
  }
  if (
    hostname &&
    (hostname === "localhost" ||
      hostname === "127.0.0.1" ||
      hostname.endsWith(".localhost") ||
      hostname.endsWith(".local") ||
      hostname.startsWith("192.168.") ||
      hostname.startsWith("10.") ||
      hostname.startsWith("172."))
  ) {
    return true;
  }
  return false;
}

/**
 * Resolves feature flags systematically with clear precedence:
 * 1. Runtime URL parameter: `?quick_login=1` or `?quick_login=0` (client-side override for QA/testing)
 * 2. Explicit environment variable: `NEXT_PUBLIC_ENABLE_QUICK_LOGIN="true" | "false"`
 * 3. Platform defaults:
 *    - Enabled if local development (`NODE_ENV !== "production"` or local hostname)
 *    - Enabled if hosted on Vercel showcase/demo (`NEXT_PUBLIC_IS_VERCEL === "true"` or `*.vercel.app`)
 *    - Disabled on strict on-premise production hardware/domains
 */
export function resolveFeatureFlags(
  ctx: FlagResolutionContext = {},
): FeatureFlags {
  const env = ctx.env ?? (typeof process !== "undefined" ? process.env : {});
  const hostname =
    ctx.hostname ??
    (typeof window !== "undefined" ? window.location.hostname : "");
  const search =
    ctx.search ?? (typeof window !== "undefined" ? window.location.search : "");

  // 1. URL search override: e.g. ?quick_login=1 or ?quick_login=0
  if (search) {
    const params = new URLSearchParams(search);
    const queryOverride =
      params.get("quick_login") ??
      params.get("quickLogin") ??
      params.get("dev_login");
    if (queryOverride === "1" || queryOverride === "true") {
      return { quickLogin: true };
    }
    if (queryOverride === "0" || queryOverride === "false") {
      return { quickLogin: false };
    }
  }

  // 2. Explicit environment variable override
  const envQuickLogin = env.NEXT_PUBLIC_ENABLE_QUICK_LOGIN;
  if (envQuickLogin === "true" || envQuickLogin === "1") {
    return { quickLogin: true };
  }
  if (envQuickLogin === "false" || envQuickLogin === "0") {
    return { quickLogin: false };
  }

  // 3. Platform context defaults
  const isDev = isLocalEnvironment(env, hostname);
  const isVercel = isVercelEnvironment(env, hostname);

  return {
    quickLogin: isDev || isVercel,
  };
}

/**
 * React hook to read a feature flag with hydration safety.
 */
export function useFeatureFlag(flag: FeatureFlagKey): boolean {
  const [enabled, setEnabled] = useState<boolean>(
    () => resolveFeatureFlags()[flag],
  );

  useEffect(() => {
    setEnabled(resolveFeatureFlags()[flag]);
  }, [flag]);

  return enabled;
}

/**
 * React hook to read all feature flags.
 */
export function useFeatureFlags(): FeatureFlags {
  const [flags, setFlags] = useState<FeatureFlags>(() => resolveFeatureFlags());

  useEffect(() => {
    setFlags(resolveFeatureFlags());
  }, []);

  return flags;
}
