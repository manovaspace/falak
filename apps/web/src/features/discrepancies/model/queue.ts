/**
 * The id after `currentId` in the filtered queue, or null when `currentId` is
 * last, not in the queue, or the queue is empty. Used by the "Next" action
 * after a resolve or dismiss.
 */
export function nextOpenId(
  queueIds: readonly string[],
  currentId: string,
): string | null {
  const index = queueIds.indexOf(currentId);
  if (index === -1) return null;
  return queueIds[index + 1] ?? null;
}
