export const DEFAULT_ICON_HREF = "/brand/falak-favicon.svg";

/** The tenant name shown in the shell, falling back to the product name. */
export function tenantDisplayName(
  branding: { display_name: string | null } | null | undefined,
  fallback: string,
): string {
  const name = branding?.display_name?.trim();
  return name ? name : fallback;
}

/** One or two letters for the logo fallback. Works for Persian and Latin. */
export function tenantInitials(name: string): string {
  const words = name.trim().split(/\s+/).filter(Boolean).slice(0, 2);
  if (words.length === 0) return "";
  return words.map((word) => Array.from(word)[0] ?? "").join("");
}

/**
 * The document title names the page first, then the tenant: `<page> · <tenant> | Falak`.
 * With no page (the workspace root) it is `<tenant> | Falak`.
 */
export function documentTitle(name: string, pageTitle?: string | null): string {
  const page = pageTitle?.trim();
  return page ? `${page} · ${name} | Falak` : `${name} | Falak`;
}

function findOrCreateLink(doc: Document, rel: string): HTMLLinkElement | null {
  const existing = doc.querySelector<HTMLLinkElement>(`link[rel="${rel}"]`);
  if (existing) return existing;
  if (!doc.head) return null;
  const link = doc.createElement("link");
  link.rel = rel;
  doc.head.appendChild(link);
  return link;
}

/**
 * Point the favicon and apple-touch icon at the tenant icon's object URL.
 * Without one, the favicon returns to the platform default and the managed
 * apple-touch link is removed.
 */
export function applyDocumentIcon(
  iconUrl: string | null,
  doc: Document | null = typeof document === "undefined" ? null : document,
): void {
  if (!doc?.head) return;

  const icon = findOrCreateLink(doc, "icon");
  if (icon) {
    icon.href = iconUrl ?? DEFAULT_ICON_HREF;
    if (iconUrl) icon.dataset.tenantBranding = "icon";
    else delete icon.dataset.tenantBranding;
  }

  const apple = doc.querySelector<HTMLLinkElement>(
    'link[rel="apple-touch-icon"][data-tenant-branding="icon"]',
  );
  if (!iconUrl) {
    apple?.remove();
    return;
  }
  const link = apple ?? doc.createElement("link");
  link.rel = "apple-touch-icon";
  link.href = iconUrl;
  link.dataset.tenantBranding = "icon";
  if (!apple) doc.head.appendChild(link);
}

export function applyDocumentTitle(
  name: string,
  pageTitle: string | null,
  doc: Document | null = typeof document === "undefined" ? null : document,
): void {
  if (doc) doc.title = documentTitle(name, pageTitle);
}
