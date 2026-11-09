/** Shown for an account or operator that has no name yet. */
export const UNNAMED_USER = { fa: "بدون نام", en: "Unnamed user" } as const;

/** Whether a bilingual name came from a real display name rather than the unnamed label. */
export function hasDisplayName(name: { fa: string; en: string }): boolean {
  return name.fa !== UNNAMED_USER.fa || name.en !== UNNAMED_USER.en;
}

/** Bilingual name for a self-reported display name, or the unnamed label. */
export function displayName(value: string | null | undefined): {
  fa: string;
  en: string;
} {
  const name = value?.trim().replace(/\s+/g, " ");
  return name ? { fa: name, en: name } : { ...UNNAMED_USER };
}
