/**
 * Organization and module rejections the API may answer for a signed-in
 * account. They are not permission denials: another organization fixes a
 * module gate, and an operator fixes an unprovisioned organization. The shell
 * shows a full-page state instead of a failed list.
 */
export type AccessBlock =
  | { kind: "module"; module: string }
  | { kind: "org" }
  /** The organization is paused by an operator (403 org_suspended). */
  | { kind: "org-suspended" }
  /** The account's access to this organization is paused (403 membership_suspended). */
  | { kind: "membership-suspended" }
  /** The account is no longer a member of this organization (403 membership_removed). */
  | { kind: "membership-removed" };

let block: AccessBlock | null = null;
const listeners = new Set<() => void>();

function setBlock(next: AccessBlock | null) {
  if (
    block === next ||
    (block !== null &&
      next !== null &&
      block.kind === next.kind &&
      (block.kind !== "module" ||
        (next.kind === "module" && block.module === next.module)))
  ) {
    return;
  }
  block = next;
  for (const listener of listeners) listener();
}

/** Map a 403 error body onto the shell state it deserves, or null. */
export function parseAccessBlock(
  status: number,
  body: unknown,
): AccessBlock | null {
  if (status !== 403 || typeof body !== "object" || body === null) return null;
  const error = (body as { error?: unknown }).error;
  if (error === "module_not_enabled") {
    const module = (body as { module?: unknown }).module;
    return {
      kind: "module",
      module: typeof module === "string" ? module : "",
    };
  }
  if (error === "org_not_provisioned") return { kind: "org" };
  if (error === "org_suspended") return { kind: "org-suspended" };
  if (error === "membership_suspended") return { kind: "membership-suspended" };
  if (error === "membership_removed") return { kind: "membership-removed" };
  return null;
}

/** Read a 403 body without consuming the response the caller still needs. */
export async function accessBlockFromResponse(
  response: Response,
): Promise<AccessBlock | null> {
  if (response.status !== 403) return null;
  try {
    return parseAccessBlock(response.status, await response.clone().json());
  } catch {
    return null;
  }
}

export function reportAccessBlock(next: AccessBlock) {
  setBlock(next);
}

export function clearAccessBlock() {
  setBlock(null);
}

export function getAccessBlock(): AccessBlock | null {
  return block;
}

export function subscribeAccessBlock(listener: () => void) {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

/** Test-only: drops the block and every subscriber. */
export function resetAccessBlockForTests() {
  block = null;
  listeners.clear();
}
