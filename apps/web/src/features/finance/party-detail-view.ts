/** Where a party detail sheet is: its facts and summary, or the edit form. */
export type PartyDetailView =
  | { kind: "detail" }
  | { kind: "edit" }
  /** Reconcile form of a money account; only the money account sheet opens it. */
  | { kind: "reconcile" };

/**
 * The edit pen in the sheet header. It depends only on the view and the
 * `finance.entries.write` permission, never on whether the detail has loaded, so it
 * is there from the first frame.
 */
export function showsPartyEditPen(
  view: PartyDetailView,
  canWrite: boolean,
): boolean {
  return canWrite && view.kind === "detail";
}
