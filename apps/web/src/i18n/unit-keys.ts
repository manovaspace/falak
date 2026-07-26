import type { UnitSlug } from "@fryto/ops-core";

export const UNIT_KEYS = {
  each: "unit.each",
  g: "unit.g",
  kg: "unit.kg",
  ml: "unit.ml",
  l: "unit.l",
  box: "unit.box",
  pack: "unit.pack",
  portion: "unit.portion",
} as const satisfies Record<UnitSlug, `unit.${UnitSlug}`>;
