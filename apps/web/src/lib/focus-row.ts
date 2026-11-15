/**
 * Moves keyboard focus back to the list row with `data-row-id={rowId}`.
 *
 * Rows are not focusable themselves: a kit `Row` is an `li` whose action
 * (`data-slot="row-action"`) is the button or link, and a desktop table row
 * holds a button in its first cell. Focus goes to that control. When the same
 * id renders twice (phone list and desktop table), the visible one wins.
 */
export function focusRow(rowId: string | null | undefined): void {
  if (!rowId) return;
  const rows = Array.from(
    document.querySelectorAll<HTMLElement>("[data-row-id]"),
  ).filter((row) => row.dataset.rowId === rowId);
  const row = rows.find((entry) => entry.offsetParent !== null) ?? rows[0];
  const control =
    row?.querySelector<HTMLElement>('[data-slot="row-action"]') ??
    row?.querySelector<HTMLElement>("button, a[href]");
  control?.focus();
}
