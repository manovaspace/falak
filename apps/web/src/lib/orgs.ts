/** An organization the signed-in account belongs to. */
export type Org = {
  id: string;
  /** Display name, falling back to the id when the gateway does not name it. */
  name: string;
  /** Tenant host label, when the gateway sends it. */
  slug?: string;
};

export type OrgDirectory = {
  orgs: Org[];
  /** Organization the token is currently scoped to, when the gateway says. */
  activeOrgId: string | null;
};

function record(value: unknown): Record<string, unknown> | null {
  return typeof value === "object" && value !== null
    ? (value as Record<string, unknown>)
    : null;
}

function text(source: Record<string, unknown>, keys: string[]): string | null {
  for (const key of keys) {
    const value = source[key];
    if (typeof value === "string" && value.trim()) return value.trim();
  }
  return null;
}

function orgFrom(value: unknown): Org | null {
  const source = record(value);
  if (!source) return null;
  const id = text(source, ["id", "org_id", "organization_id"]);
  if (!id) return null;
  const name = text(source, ["name", "display_name", "title", "label"]) ?? id;
  const slug = text(source, ["slug"]);
  return slug ? { id, name, slug } : { id, name };
}

function orgList(value: unknown): unknown[] | null {
  if (Array.isArray(value)) return value;
  const source = record(value);
  if (!source) return null;
  for (const key of ["orgs", "organizations", "items", "data"]) {
    const candidate = source[key];
    if (Array.isArray(candidate)) return candidate;
  }
  return null;
}

/**
 * Read `GET /api/v1/orgs` defensively. The gateway currently answers an array
 * or an object with the list under one of several names; an unknown shape is
 * treated as "no organizations" so existing single-organization accounts keep
 * working.
 */
export function parseOrgDirectory(body: unknown): OrgDirectory {
  const values = orgList(body);
  if (!values) return { orgs: [], activeOrgId: null };
  const seen = new Set<string>();
  const orgs: Org[] = [];
  for (const value of values) {
    const org = orgFrom(value);
    if (!org || seen.has(org.id)) continue;
    seen.add(org.id);
    orgs.push(org);
  }
  const source = record(body);
  const active = source
    ? text(source, ["active_org_id", "activeOrgId", "current_org_id", "org_id"])
    : null;
  return { orgs, activeOrgId: active };
}

/**
 * Which organization the shell should treat as active. A remembered choice is
 * convenience only, and is ignored when the account no longer belongs to it.
 * Exactly one organization is selected silently; two or more need the picker.
 */
export function resolveActiveOrg(
  orgs: readonly Org[],
  activeOrgId: string | null,
  rememberedId: string | null,
): Org | null {
  if (orgs.length === 0) return null;
  if (activeOrgId) {
    const active = orgs.find((org) => org.id === activeOrgId);
    if (active) return active;
  }
  if (rememberedId) {
    const remembered = orgs.find((org) => org.id === rememberedId);
    if (remembered) return remembered;
  }
  if (orgs.length === 1) return orgs[0] ?? null;
  return null;
}

/** True only when the account belongs to several organizations and none is picked. */
export function orgPickerRequired(
  org: Org | null,
  orgs: readonly Org[],
): boolean {
  return org === null && orgs.length >= 2;
}

const REMEMBERED_ORG_PREFIX = "falak-last-org:";

function rememberedKey(subject: string): string {
  return `${REMEMBERED_ORG_PREFIX}${subject}`;
}

/** Per-viewer convenience only; every failure is ignored. */
export function rememberOrgId(subject: string, orgId: string): void {
  if (!subject) return;
  try {
    localStorage.setItem(rememberedKey(subject), orgId);
  } catch {}
}

export function readRememberedOrgId(subject: string): string | null {
  if (!subject) return null;
  try {
    return localStorage.getItem(rememberedKey(subject));
  } catch {
    return null;
  }
}

export function clearRememberedOrgId(subject: string): void {
  if (!subject) return;
  try {
    localStorage.removeItem(rememberedKey(subject));
  } catch {}
}
