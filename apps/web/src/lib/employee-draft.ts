/**
 * Decides whether the staff form should take the stored employee. A different
 * person always replaces the form. The same person replaces it only when the
 * form has no unsaved edits, so a save elsewhere cannot wipe them.
 */
export function shouldAdoptEmployee(input: {
  dirty: boolean;
  draftId: string | undefined;
  incomingId: string;
}): boolean {
  if (input.draftId !== input.incomingId) return true;
  return !input.dirty;
}
