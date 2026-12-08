import type {
  Discrepancy,
  DiscrepancyPage,
  EntityRefSummary,
} from "@falak/core/api/generated";

/** A linked record as the API sends it in `ref_summaries` (`refs.Summary`). */
export type DiscrepancyRefSummary = EntityRefSummary;

/** A discrepancy with the wire shape of `ref_summaries`. Hooks return this type. */
export type DiscrepancyRecord = Discrepancy;

/** A page of discrepancies with `DiscrepancyRecord` items. */
export type DiscrepancyRecordPage = DiscrepancyPage;
