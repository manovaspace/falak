/** Response header that carries the caller's current capability manifest version (IAM design section 8). */
export const CAPABILITIES_VERSION_HEADER = "X-Capabilities-Version";

type VersionListener = (version: string) => void;

const listeners = new Set<VersionListener>();

/** Passes the version an API response reports to every listener. Responses without the header are ignored. */
export function observeCapabilitiesVersion(response: Response): void {
  const version = response.headers.get(CAPABILITIES_VERSION_HEADER);
  if (!version) return;
  for (const listener of [...listeners]) listener(version);
}

/** Registers a listener for reported versions; the returned function removes it. */
export function subscribeCapabilitiesVersion(
  listener: VersionListener,
): () => void {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

/** True when a cached manifest exists and was built for another version than the one reported. */
export function capabilityVersionChanged(
  cached: string | undefined,
  observed: string,
): boolean {
  return cached !== undefined && cached !== observed;
}
