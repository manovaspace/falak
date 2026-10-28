import { itemLogoSrc } from "../lib/item-logos";
import type { Item } from "../lib/store";

/** Item logo from the food set; falls back to the two-letter glyph when none is assigned. */
export function ItemAvatar({ item }: { item: Item }) {
  const logo = itemLogoSrc(item.imageSlug);
  return (
    <span className={`item-avatar item-avatar--${item.color}`}>
      {logo ? (
        <img src={logo} alt="" className="item-avatar__logo" />
      ) : (
        item.glyph
      )}
    </span>
  );
}
