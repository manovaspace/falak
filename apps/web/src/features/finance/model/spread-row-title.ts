/** The name shown for one bill in a payment spread: its title, then its category name, then its id. */
export function spreadRowTitle(
  row: {
    entryId: string;
    title?: string | null;
    categoryNameFa?: string | null;
    categoryNameEn?: string | null;
  },
  locale: string,
): string {
  return (
    row.title ||
    (locale === "fa" ? row.categoryNameFa : row.categoryNameEn) ||
    row.entryId
  );
}
