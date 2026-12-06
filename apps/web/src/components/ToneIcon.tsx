import { cn } from "@manovaspace/ui";
import type { ReactNode } from "react";

export type ToneIconTone =
  | "brand"
  | "green"
  | "blue"
  | "coral"
  | "gold"
  | "slate"
  | "neutral";

// Whole class strings, so Tailwind generates every utility. `neutral` sets no colour and
// inherits the parent's, as the untoned tiles did before.
const toneClass: Record<ToneIconTone, string> = {
  brand: "bg-primary text-primary-foreground",
  green: "bg-primary text-primary-foreground",
  blue: "bg-tone-blue-soft text-tone-blue",
  coral: "bg-tone-coral-soft text-tone-coral",
  gold: "bg-tone-gold-soft text-tone-gold",
  slate: "bg-tone-slate-soft text-tone-slate",
  neutral: "",
};

/** Square coloured tile (2.8rem, 0.85rem radius) that centres one icon or placeholder. */
export function ToneIcon({
  tone,
  className,
  children,
}: {
  tone: ToneIconTone;
  className?: string;
  children: ReactNode;
}) {
  return (
    <span
      className={cn(
        "grid size-tone-icon flex-none place-items-center rounded-tone-icon",
        toneClass[tone],
        className,
      )}
    >
      {children}
    </span>
  );
}
