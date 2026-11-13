import { MODULE_REGISTRY } from "../modules/registry";
import type { ModuleManifest, ModuleSection } from "../modules/types";
import { normalizePath, pathWithin } from "./access";
import type { MessageKey } from "./i18n";

/** Where a pathname sits in the module manifests. */
export type PageLocation = {
  /** Manifest whose base path holds the pathname; null for the workspace, Me and unknown routes. */
  module: ModuleManifest | null;
  /** Section whose path or access scope holds the pathname, the longest match. */
  section: ModuleSection | null;
  /** True below a section's own page: a transaction, an employee, the item picker. */
  nested: boolean;
};

/** Whether the module has an overview page at its base path. */
export function hasOverview(module: ModuleManifest): boolean {
  return module.sections.some((section) => section.path === module.basePath);
}

export function locatePage(pathname: string): PageLocation {
  const path = normalizePath(pathname);
  let module: ModuleManifest | null = null;
  for (const candidate of MODULE_REGISTRY) {
    if (!pathWithin(path, candidate.basePath)) continue;
    if (!module || candidate.basePath.length > module.basePath.length) {
      module = candidate;
    }
  }
  let section: ModuleSection | null = null;
  for (const candidate of module?.sections ?? []) {
    if (!pathWithin(path, candidate.scope ?? candidate.path)) continue;
    if (!section || candidate.path.length > section.path.length) {
      section = candidate;
    }
  }
  const nested =
    section !== null && path !== section.path && pathWithin(path, section.path);
  return { module, section, nested };
}

/** The label of the page's title: the module overview, the section, or the All Modules and Me roots. */
export function pageLabelKey(pathname: string): MessageKey {
  const path = normalizePath(pathname);
  if (path === "/") return "allModules";
  if (path === "/me") return "me";
  const { module, section } = locatePage(path);
  if (module && path === module.basePath) return module.labelKey;
  if (section) return section.labelKey;
  return module?.labelKey ?? "appName";
}

/**
 * The page the mobile back button returns to. Nested pages return to their
 * section, section pages to the module overview, and everything else to the
 * Workspace. A module that is switched off returns to the Workspace too.
 */
export function parentHref(pathname: string, moduleOn = true): string {
  const path = normalizePath(pathname);
  const { module, section, nested } = locatePage(path);
  if (!module || !moduleOn || path === module.basePath) return "/";
  if (section && nested) return section.path;
  return hasOverview(module) ? module.basePath : "/";
}

/** Trail above a nested page on desktop: the module, then the section. Null elsewhere. */
export function breadcrumbsFor(
  pathname: string,
): { labelKey: MessageKey; href?: string }[] | null {
  const { module, section, nested } = locatePage(pathname);
  if (!module || !section || !nested) return null;
  return [
    {
      labelKey: module.labelKey,
      href: hasOverview(module) ? module.basePath : undefined,
    },
    { labelKey: section.labelKey, href: section.path },
  ];
}
