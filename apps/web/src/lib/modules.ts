/**
 * Product modules an organization can have enabled. The API answers these
 * names on `/auth/session`; the browser only uses them to hide navigation and
 * routes. An absent list falls back to every module so organizations that
 * predate entitlements keep working.
 */
export const MODULE_NAMES = [
  "inventory",
  "finance",
  "sales",
  "people",
  "assets",
] as const;

export type ModuleName = (typeof MODULE_NAMES)[number];

export const ALL_MODULES: readonly ModuleName[] = MODULE_NAMES;

const MODULE_SET: ReadonlySet<string> = new Set(MODULE_NAMES);

export function isModuleName(value: unknown): value is ModuleName {
  return typeof value === "string" && MODULE_SET.has(value);
}

/** Session module names, keeping only the ones this build understands. */
export function modulesFromSession(values: unknown): ModuleName[] {
  if (!Array.isArray(values)) return [...ALL_MODULES];
  return values.filter(isModuleName);
}

export function allModulesSet(): ReadonlySet<string> {
  return MODULE_SET;
}
