import type { DiscrepancyKind } from "@falak/core/api/generated";

/** The nine discrepancy kinds, in the order the filter sheet lists them. */
export const discrepancyKinds = [
  "quantity_short",
  "quantity_over",
  "price_variance",
  "unbilled_receive",
  "cash_over_short",
  "settlement_mismatch",
  "reconciliation_difference",
  "cheque_bounced",
  "asset_count_difference",
] as const satisfies readonly DiscrepancyKind[];

/** Compile-time check: a kind added to the API fails typecheck until it is listed here. */
type MissingKind = Exclude<DiscrepancyKind, (typeof discrepancyKinds)[number]>;
export type AllKindsListed = [MissingKind] extends [never] ? true : never;
export const allKindsListed: AllKindsListed = true;

/** Flat copy key for each kind's label, in the `discrepancy` catalog area. */
export const kindLabelKeys = {
  quantity_short: "discrepancyKindQuantityShort",
  quantity_over: "discrepancyKindQuantityOver",
  price_variance: "discrepancyKindPriceVariance",
  unbilled_receive: "discrepancyKindUnbilledReceive",
  cash_over_short: "discrepancyKindCashOverShort",
  settlement_mismatch: "discrepancyKindSettlementMismatch",
  reconciliation_difference: "discrepancyKindReconciliationDifference",
  cheque_bounced: "discrepancyKindChequeBounced",
  asset_count_difference: "discrepancyKindAssetCountDifference",
} as const satisfies Record<DiscrepancyKind, string>;

export type DiscrepancyKindLabelKey = (typeof kindLabelKeys)[DiscrepancyKind];

/** The copy key that labels a kind. */
export function kindLabelKey(kind: DiscrepancyKind): DiscrepancyKindLabelKey {
  return kindLabelKeys[kind];
}

/** Type guard for a wire value: true only for the nine known kinds. */
export function isDiscrepancyKind(value: string): value is DiscrepancyKind {
  return (discrepancyKinds as readonly string[]).includes(value);
}

/** Product modules that own a discrepancies inbox route (`/<module>/discrepancies`). */
export type DiscrepancyModule = "finance" | "inventory" | "sales" | "assets";

const KIND_MODULES = {
  quantity_short: "inventory",
  quantity_over: "inventory",
  unbilled_receive: "inventory",
  price_variance: "finance",
  settlement_mismatch: "finance",
  reconciliation_difference: "finance",
  cheque_bounced: "finance",
  cash_over_short: "sales",
  asset_count_difference: "assets",
} as const satisfies Record<DiscrepancyKind, DiscrepancyModule>;

/** Owning module route for a discrepancy kind (mirrors API DefaultOwnerRole). */
export function discrepancyModuleForKind(
  kind: DiscrepancyKind,
): DiscrepancyModule {
  return KIND_MODULES[kind];
}

/** Module-scoped discrepancies route, optionally opening one record sheet. */
export function discrepancyHref(
  module: DiscrepancyModule,
  openId?: string | null,
): string {
  const base = `/${module}/discrepancies`;
  return openId ? `${base}?open=${encodeURIComponent(openId)}` : base;
}
