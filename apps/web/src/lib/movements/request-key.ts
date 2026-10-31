export type MovementRequestKey = { signature: string; id: string };

/**
 * Resolves the idempotency key for a draft. The server replays a request with
 * the same `request_id` and rejects a different one, so a retry of the same
 * draft must reuse the id and any change to the draft must mint a new one.
 */
export function requestKeyFor(
  previous: MovementRequestKey | null,
  signature: string,
  mint: () => string = () => crypto.randomUUID(),
): MovementRequestKey {
  if (previous?.signature === signature && previous.id) return previous;
  return { signature, id: mint() };
}

/**
 * JSON with object keys sorted, so payloads with the same content produce the
 * same signature regardless of property order.
 */
export function stableSignature(value: unknown): string {
  return JSON.stringify(sortKeys(value));
}

function sortKeys(value: unknown): unknown {
  if (Array.isArray(value)) return value.map(sortKeys);
  if (value && typeof value === "object") {
    return Object.fromEntries(
      Object.entries(value as Record<string, unknown>)
        .filter(([, entry]) => entry !== undefined)
        .sort(([left], [right]) => (left < right ? -1 : left > right ? 1 : 0))
        .map(([key, entry]) => [key, sortKeys(entry)]),
    );
  }
  return value;
}
