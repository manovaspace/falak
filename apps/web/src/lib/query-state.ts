/**
 * The four states every read surface must tell apart. A failed request is not
 * an empty result: it renders as `error`, never as zero rows or zero counts.
 */
export type QueryViewState = "loading" | "error" | "empty" | "ready";

export interface QueryStateInput {
  /** The request failed. Failure wins over stale rows and empty data. */
  isError: boolean;
  /** No result has arrived yet (React Query `isPending`, a list's `loading`). */
  isPending: boolean;
  /** The resolved result contains no rows. */
  isEmpty: boolean;
}

/**
 * Map request flags to what the screen should render. Pure so Home and the list
 * pages share one rule instead of guessing zero or empty on failure.
 */
export function queryViewState({
  isError,
  isPending,
  isEmpty,
}: QueryStateInput): QueryViewState {
  if (isError) return "error";
  if (isPending) return "loading";
  if (isEmpty) return "empty";
  return "ready";
}
