import { toLatinNumerals } from "../shared/numerals";
import { toE164IranMobile } from "./phone";

/** The two identifier methods on the sign-in page. */
export type LoginMethod = "mobile" | "account";

/** localStorage key for the method used on this device last. */
export const LOGIN_METHOD_STORAGE_KEY = "falak.login-method";

/** Longest username or email the sign-in page sends. */
export const ACCOUNT_IDENTIFIER_MAX_LENGTH = 320;

/** The part of `Storage` the helpers use, so tests can pass a fake. */
export type LoginMethodStorage = Pick<Storage, "getItem" | "setItem">;

function browserStorage(): LoginMethodStorage | null {
  if (typeof window === "undefined") return null;
  try {
    // The getter itself throws when site data is blocked.
    return window.localStorage;
  } catch {
    return null;
  }
}

/**
 * Normalises a username or email typed on the sign-in page. Returns the E.164
 * form when the input is an Iranian mobile number, the lower-cased input
 * otherwise, or null when it is empty, too long or contains whitespace.
 */
export function normalizeAccountIdentifier(raw: string): string | null {
  const value = toLatinNumerals(raw.trim());
  if (value.length === 0) return null;
  if (value.length > ACCOUNT_IDENTIFIER_MAX_LENGTH) return null;
  if (/\s/.test(value)) return null;
  const mobile = toE164IranMobile(value);
  if (mobile) return mobile;
  return value.toLowerCase();
}

/**
 * The method used on this device last, or null when none is stored or the
 * storage cannot be read (private mode, disabled storage, no window).
 */
export function readLastLoginMethod(
  storage: LoginMethodStorage | null = browserStorage(),
): LoginMethod | null {
  if (!storage) return null;
  try {
    const value = storage.getItem(LOGIN_METHOD_STORAGE_KEY);
    return value === "mobile" || value === "account" ? value : null;
  } catch {
    return null;
  }
}

/**
 * Remembers the method for the next visit. A storage that refuses the write
 * is ignored: the sign-in still works, it just does not remember the method.
 */
export function writeLastLoginMethod(
  method: LoginMethod,
  storage: LoginMethodStorage | null = browserStorage(),
): void {
  if (!storage) return;
  try {
    storage.setItem(LOGIN_METHOD_STORAGE_KEY, method);
  } catch {
    // Storage is unavailable; the next visit opens on the method list.
  }
}
