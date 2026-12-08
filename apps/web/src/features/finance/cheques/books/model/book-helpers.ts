import type { Cheque, ChequeBookStatus } from "@falak/core/api/generated";
import type { MessageKey } from "../../../../../lib/i18n";

export type LeafStatusCounts = {
  total: number;
  drafted: number;
  registered: number;
  delivered: number;
  cleared: number;
  bounced: number;
  cancelled: number;
  returned: number;
};

export function computeLeafCounts(
  leaves: readonly Cheque[] | undefined,
): LeafStatusCounts {
  const counts: LeafStatusCounts = {
    total: 0,
    drafted: 0,
    registered: 0,
    delivered: 0,
    cleared: 0,
    bounced: 0,
    cancelled: 0,
    returned: 0,
  };
  if (!leaves) return counts;
  counts.total = leaves.length;
  for (const leaf of leaves) {
    if (leaf.status in counts) {
      counts[leaf.status as keyof Omit<LeafStatusCounts, "total">] += 1;
    }
  }
  return counts;
}

export function computeLastSerial(
  firstSerial: string,
  leafCount: string,
): number | null {
  const first = Number.parseInt(firstSerial, 10);
  const count = Number.parseInt(leafCount, 10);
  if (
    !Number.isFinite(first) ||
    !Number.isFinite(count) ||
    first < 1 ||
    count < 1 ||
    count > 1000
  ) {
    return null;
  }
  return first + count - 1;
}

export function bookStatusLabelKey(status: ChequeBookStatus): MessageKey {
  switch (status) {
    case "finished":
      return "chequeBooksStatusFinished";
    case "cancelled":
      return "chequeBooksStatusCancelled";
    default:
      return "chequeBooksStatusActive";
  }
}

export function bookStatusTone(
  status: ChequeBookStatus,
): "success" | "neutral" | "danger" {
  switch (status) {
    case "active":
      return "success";
    case "cancelled":
      return "danger";
    default:
      return "neutral";
  }
}
