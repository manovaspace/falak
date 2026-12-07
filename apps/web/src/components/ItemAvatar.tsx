import { cn } from "@manovaspace/ui";
import { itemLogoSrc } from "../lib/item-logos";
import type { Item } from "../lib/store";

export const itemAvatarBaseClass =
  "grid place-items-center text-item-avatar font-extrabold tracking-wider";

export const itemAvatarLogoClass = "size-[78%] object-contain";

export const itemAvatarColorClass: Record<Item["color"], string> = {
  sage: "bg-avatar-sage-soft text-avatar-sage",
  gold: "bg-avatar-gold-soft text-avatar-gold",
  sand: "bg-avatar-sand-soft text-avatar-sand",
  blue: "bg-avatar-blue-soft text-avatar-blue",
  rose: "bg-avatar-rose-soft text-avatar-rose",
  clay: "bg-avatar-clay-soft text-avatar-clay",
};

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
        itemAvatarBaseClass,
        "shrink-0",
        size === 48 ? "size-12 rounded-xl" : "size-10 rounded-lg",
        itemAvatarColorClass[item.color],
        className,
      )}
    >
      {logo ? (
        <img src={logo} alt="" className={itemAvatarLogoClass} />
      ) : (
        item.glyph
      )}
    </span>
  );
}
