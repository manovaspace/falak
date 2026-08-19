"use client";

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
        className="flex shrink-0 items-center justify-center rounded-xl border border-slate-200 bg-slate-50 text-slate-400 dark:border-slate-700 dark:bg-slate-800"
        style={{ width: size, height: size }}
        aria-hidden
      >
        <span className="text-lg">📦</span>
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
    <div
      className="flex items-center justify-center rounded-md border p-3"
      style={{
        borderColor: "var(--fryto-steel)",
        background: "var(--fryto-white)",
      }}
    >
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
