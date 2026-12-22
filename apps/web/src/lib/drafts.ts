/**
 * Browser draft storage keys. Every draft is keyed by organization, so one
 * organization's unsaved work never shows in another. Every draft key starts
 * with DRAFT_PREFIX, which lets sign-out clear all drafts in one pass.
 *
 * The functions take the storage they touch, so the module never reads
 * `window` and stays testable.
 */

export const DRAFT_PREFIX = "falak.draft.";

/** The storage key for one named draft of one organization. */
export function draftKey(orgId: string, name: string): string {
  return `${DRAFT_PREFIX}${orgId}.${name}`;
}

/** The pre-organization transaction draft key; sign-out removes it too. */
const LEGACY_TRANSACTION_DRAFT_KEY = "falak.expenses.draft.v1";

/**
 * True after an explicit sign-out until the next sign-in. Draft writers check
 * it so an unmount flush cannot write a draft back after sign-out cleared them.
 * Lives in memory only: a page reload starts signed-in-capable again.
 */
let signedOut = false;

/** Mark this tab as signed out; draft writers stop saving. */
export function markSignedOut(): void {
  signedOut = true;
}

/** Clear the signed-out mark after a successful sign-in. */
export function clearSignedOut(): void {
  signedOut = false;
}

/** True while the tab is signed out (see markSignedOut). */
export function isSignedOut(): boolean {
  return signedOut;
}

/**
 * Remove every draft key and leave all other keys alone. Storage can throw
 * (private windows, blocked site data), and a failed cleanup must not fail
 * sign-out, so errors are swallowed.
 */
export function clearDrafts(storage: Storage): void {
  try {
    storage.removeItem(LEGACY_TRANSACTION_DRAFT_KEY);
  } catch {
    // A refused removal of the old key is not worth failing sign-out for.
  }
  const keys: string[] = [];
  try {
    for (let index = 0; index < storage.length; index += 1) {
      const key = storage.key(index);
      if (key?.startsWith(DRAFT_PREFIX)) keys.push(key);
    }
  } catch {
    return;
  }
  for (const key of keys) {
    try {
      storage.removeItem(key);
    } catch {
      // Keep removing the rest; one refused key is not worth more.
    }
  }
}
