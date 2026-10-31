/** How a single-choice list moves when the user presses a navigation key. */
export type OptionDirection = "next" | "previous" | "first" | "last";

/**
 * Index a single-choice list moves to for a key, wrapping at both ends.
 *
 * `current` may be `-1` when nothing is selected yet: `next` then lands on the
 * first option and `previous` on the last. Returns `-1` for an empty list.
 */
export function nextOptionIndex(
  current: number,
  direction: OptionDirection,
  length: number,
): number {
  if (length <= 0) return -1;
  if (direction === "first") return 0;
  if (direction === "last") return length - 1;

  if (current < 0 || current >= length) {
    return direction === "next" ? 0 : length - 1;
  }

  return direction === "next"
    ? (current + 1) % length
    : (current - 1 + length) % length;
}
