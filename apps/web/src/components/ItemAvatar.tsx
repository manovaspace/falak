import { cn } from "@manovaspace/ui";
import { itemLogoSrc } from "../lib/item-logos";
import type { Item } from "../lib/store";

export interface ItemAvatarProps {
  item: Item;
  size?: 40 | 48;
  className?: string;
}

/** Item logo from the food set; falls back to the two-letter glyph when none is assigned. */
export function ItemAvatar({ item, size = 40, className }: ItemAvatarProps) {
  const logo = itemLogoSrc(item.imageSlug);
  return (
    <span
      className={cn(
        "item-avatar shrink-0",
        size === 48 ? "size-12 rounded-xl" : "size-10 rounded-lg",
        `item-avatar--${item.color}`,
        className,
      )}
    >
      {logo ? (
        <img src={logo} alt="" className="item-avatar__logo" />
      ) : (
        item.glyph
      )}
    </span>
  );
}
