import type { MessageKey } from "../../../lib/i18n";
import type { DiscrepancyRecord } from "../api/types";

/** Copy key for each discrepancy status, shared by the inbox and the detail card. */
export const statusLabelKeys = {
  open: "discrepancyStatusOpen",
  resolved: "discrepancyStatusResolved",
  dismissed: "discrepancyStatusDismissed",
} as const satisfies Record<DiscrepancyRecord["status"], MessageKey>;
