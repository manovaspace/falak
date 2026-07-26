export type ItemImageRole = "hero" | "logo";

/** Public path for an item asset under `/items/{slug}/`. */
export function itemImagePath(imageSlug: string, role: ItemImageRole): string {
  return `/items/${imageSlug}/${role}.webp`;
}
