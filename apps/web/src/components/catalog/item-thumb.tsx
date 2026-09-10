import { CubeIcon, iconProps } from "@manovaspace/ui";
import Image from "next/image";
import { itemImagePath } from "@/lib/item-images";

export function ItemThumb({
  imageSlug,
  size = 40,
}: {
  imageSlug?: string;
  size?: number;
}) {
  if (!imageSlug) {
    return (
      <div
        className="flex shrink-0 items-center justify-center rounded-xl border border-border bg-muted text-muted-foreground"
        style={{ width: size, height: size }}
        aria-hidden
      >
        <CubeIcon {...iconProps({ size: "sm" })} />
      </div>
    );
  }
  return (
    <Image
      src={itemImagePath(imageSlug, "logo")}
      alt=""
      width={size}
      height={size}
      unoptimized
      className="shrink-0 object-contain"
      style={{ width: size, height: size }}
      aria-hidden
    />
  );
}

export function ItemHeroPreview({
  imageSlug,
  name,
}: {
  imageSlug?: string;
  name: string;
}) {
  if (!imageSlug) return null;
  return (
    <div className="flex items-center justify-center rounded-md border border-border bg-card p-3">
      <Image
        src={itemImagePath(imageSlug, "hero")}
        alt={name || imageSlug}
        width={192}
        height={192}
        unoptimized
        className="object-contain"
        style={{ width: 192, height: 192 }}
      />
    </div>
  );
}
