/**
 * Pure helpers for the tenant create and owner invite dialogs. No React and no
 * kit imports, so the unit tests run under `bun test` without a DOM.
 *
 * Secrets: an invite token or link is never passed to a logger, a storage API
 * or a URL. These helpers only see contact values and idempotency keys.
 */

export type OwnerChannel = "phone" | "email";

export type OwnerContact = { owner_phone: string } | { owner_email: string };

export type OwnerContactCheck =
  | { ok: true; contact: OwnerContact }
  | { ok: false; reason: "empty" | "invalid" };

/** Persian (U+06F0..U+06F9) and Arabic-Indic (U+0660..U+0669) digits to Latin. */
export function toLatinDigits(input: string): string {
  return input
    .replace(/[\u06f0-\u06f9]/g, (c) => String(c.charCodeAt(0) - 0x06f0))
    .replace(/[\u0660-\u0669]/g, (c) => String(c.charCodeAt(0) - 0x0660));
}

/**
 * Normalizes an Iranian mobile to E.164 (`+98` and 10 digits starting with 9).
 * Accepts `09120000001`, `9120000001`, `+989120000001`, `00989120000001`, with
 * spaces, dashes or Persian digits. Returns null when the number is not valid.
 */
export function normalizeIranMobile(input: string): string | null {
  const latin = toLatinDigits(input).replace(/[\s\-()]/g, "");
  let national: string;
  if (latin.startsWith("+98")) {
    national = latin.slice(3);
  } else if (latin.startsWith("0098")) {
    national = latin.slice(4);
  } else if (latin.startsWith("0")) {
    national = latin.slice(1);
  } else {
    national = latin;
  }
  if (!/^9\d{9}$/.test(national)) return null;
  return `+98${national}`;
}

/** Trimmed address with one `@`, a dotted domain and no spaces; max 254 characters. */
export function normalizeOwnerEmail(input: string): string | null {
  const value = input.trim();
  if (value.length === 0 || value.length > 254) return null;
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(value) ? value : null;
}

/** Maps the chosen channel and the raw field value to the one contact field the API accepts. */
export function validateOwnerContact(
  channel: OwnerChannel,
  raw: string,
): OwnerContactCheck {
  if (raw.trim().length === 0) return { ok: false, reason: "empty" };
  if (channel === "phone") {
    const phone = normalizeIranMobile(raw);
    return phone
      ? { ok: true, contact: { owner_phone: phone } }
      : { ok: false, reason: "invalid" };
  }
  const email = normalizeOwnerEmail(raw);
  return email
    ? { ok: true, contact: { owner_email: email } }
    : { ok: false, reason: "invalid" };
}

/**
 * Idempotency key of one create request. `signature` is the content the key was
 * used for; `null` means the key was minted when the dialog opened and no
 * request has used it yet.
 */
export type IdempotencyKey = { key: string; signature: string | null };

export type MintKey = () => string;

const defaultMint: MintKey = () => crypto.randomUUID();

/** Key minted when the dialog opens. */
export function openIdempotencyKey(
  mint: MintKey = defaultMint,
): IdempotencyKey {
  return { key: mint(), signature: null };
}

/**
 * Returns the key to send for a submit with `signature`. The first submit adopts
 * the key minted at open. A retry with the same content reuses it, so the
 * server replays instead of creating twice. A changed form gets a new key.
 */
export function idempotencyKeyFor(
  previous: IdempotencyKey,
  signature: string,
  mint: MintKey = defaultMint,
): IdempotencyKey {
  if (previous.signature === null) {
    return { key: previous.key, signature };
  }
  if (previous.signature === signature) return previous;
  return { key: mint(), signature };
}

/** Stable text for a flat request payload: keys sorted, so property order does not matter. */
export function contentSignature(payload: Record<string, unknown>): string {
  const sorted = Object.keys(payload)
    .sort()
    .map((key) => [key, payload[key] ?? null]);
  return JSON.stringify(sorted);
}

/** Public host of a tenant, shown as a hint while the slug is typed. */
export function resolveTenantHostSuffix(
  configured: string | undefined = process.env.NEXT_PUBLIC_TENANT_HOST_SUFFIX ??
    process.env.NEXT_PUBLIC_TENANT_HOST_SUFFIXES,
): string {
  if (!configured) return "falak.manova.space";
  const first = configured
    .split(",")
    .map((s) => s.trim())
    .find(Boolean);
  if (!first) return "falak.manova.space";
  return first.startsWith(".") ? first.slice(1) : first;
}

export const TENANT_HOST_SUFFIX = resolveTenantHostSuffix();

export function tenantHost(slug: string): string {
  return `${slug}.${TENANT_HOST_SUFFIX}`;
}

/** The link to show once: the URL when the API sent one, else the bare token. */
export type InviteLink = { kind: "url" | "token"; value: string };

export function inviteLinkFrom(response: {
  invite_url?: string;
  invite_token?: string;
}): InviteLink | null {
  if (response.invite_url) return { kind: "url", value: response.invite_url };
  if (response.invite_token) {
    return { kind: "token", value: response.invite_token };
  }
  return null;
}
