/**
 * Pure rules behind the transaction sheet's edit entry. The pen depends only on the
 * view and the session permission, never on the detail request, so it shows in
 * the first frame. The edit form itself needs the detail (it reads the version).
 */

export type TransactionDetailStatus =
  | "disabled"
  | "loading"
  | "ready"
  | "error";

/** What the edit view shows for the detail it needs. */
export type TransactionEditBodyState = "skeleton" | "error" | "form";

/** The pen shows on the detail view for holders of `finance.entries.write`. */
export function showsEditAction(
  view: { kind: string },
  canEdit: boolean,
): boolean {
  return view.kind === "detail" && canEdit;
}

/**
 * The edit view's body. Anything but a ready detail is a skeleton (held with the
 * minimum visible time by the caller), except a failed detail, which shows the
 * inline error with retry.
 */
export function transactionEditBodyState(
  detailStatus: TransactionDetailStatus,
): TransactionEditBodyState {
  if (detailStatus === "error") return "error";
  return detailStatus === "ready" ? "form" : "skeleton";
}
