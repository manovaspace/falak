// The discrepancies feature's public surface. Code outside features/discrepancies
// imports from here, never from a file inside the feature (check-arch feature-public-api).
export { useDiscrepancySummary } from "./api/discrepancies";
export { kindLabelKey } from "./model/kinds";
