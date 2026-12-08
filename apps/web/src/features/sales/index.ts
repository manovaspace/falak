// The sales feature's public surface. Code outside features/sales imports from
// here, never from a file inside the feature (check-arch feature-public-api).
export { useDayCloseSummary } from "./api/day-closes";
