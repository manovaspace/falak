import { useEffect, useState } from "react";
import { opsApi } from "../shared/api";

/** The sign-in methods the platform has on. */
export type AuthOptions = { google: boolean };

let pending: Promise<AuthOptions> | null = null;
let settled: AuthOptions | null = null;

/**
 * GET /public/auth-options, once per page load. A failed read is answered as
 * "google off" and is not retried: a flaky answer must not cause a retry storm
 * on the sign-in page.
 */
export function loadAuthOptions(): Promise<AuthOptions> {
  if (!pending) {
    pending = opsApi.getAuthOptions().then(
      (body) => {
        settled = { google: body?.google === true };
        return settled;
      },
      () => {
        settled = { google: false };
        return settled;
      },
    );
  }
  return pending;
}

export type AuthOptionsState = {
  /** False until the single read has answered. */
  ready: boolean;
  google: boolean;
};

/** The sign-in methods that are on, read once per page load. */
export function useAuthOptions(): AuthOptionsState {
  const [options, setOptions] = useState<AuthOptions | null>(settled);
  useEffect(() => {
    if (settled) return;
    let live = true;
    void loadAuthOptions().then((next) => {
      if (live) setOptions(next);
    });
    return () => {
      live = false;
    };
  }, []);
  return { ready: options !== null, google: options?.google === true };
}

/** Test-only: forgets the cached answer. */
export function resetAuthOptionsForTests() {
  pending = null;
  settled = null;
}
