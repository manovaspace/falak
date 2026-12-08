/**
 * The API stores money in minor units; for IRR the minor unit is the rial and
 * ten rials make one toman. The screens enter and show whole toman.
 */
export const RIALS_PER_TOMAN = 10;

export function tomanToMinor(toman: number): number {
  return Math.round(toman) * RIALS_PER_TOMAN;
}

export function minorToToman(minor: number): number {
  return Math.round(minor / RIALS_PER_TOMAN);
}

/** Digits typed into an amount field; an empty field is null, not zero. */
export function parseTomanInput(raw: string): number | null {
  const digits = raw.replace(/\D/g, "");
  if (digits === "") return null;
  return Number(digits);
}
