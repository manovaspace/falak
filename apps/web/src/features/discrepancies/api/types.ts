import type { Discrepancy, DiscrepancyPage } from "@falak/core/api/generated";

/**
 * A linked record as the API sends it in `ref_summaries` (the `refs.Summary`
 * JSON). The generated `EntityRefSummary` type does not match this shape, so
 * the feature uses this type instead.
 */
export type DiscrepancyRefSummary = {
  ref: { module: string; type: string; id: string };
  accessible: boolean;
  label: string;
  status?: string;
  path?: string;
  amount?: Record<string, unknown> | null;
};

/** A discrepancy with the wire shape of `ref_summaries`. Hooks return this type. */
export type DiscrepancyRecord = Omit<Discrepancy, "ref_summaries"> & {
  ref_summaries?: DiscrepancyRefSummary[];
};

/** A page of discrepancies with `DiscrepancyRecord` items. */
export type DiscrepancyRecordPage = Omit<DiscrepancyPage, "items"> & {
  items: DiscrepancyRecord[];
};
