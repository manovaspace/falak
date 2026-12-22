import type { Can } from "./capabilities";
import { canOpenEntryCreate } from "./entry-rules";
import type { IconName } from "./icon-name";
import type { OperationAction } from "./store";

export const actionMeta: Record<
  OperationAction,
  {
    icon: IconName;
    tone: "brand" | "blue" | "coral" | "gold" | "slate";
  }
> = {
  receive: { icon: "arrowIn", tone: "brand" },
  transfer: { icon: "transfer", tone: "blue" },
  waste: { icon: "waste", tone: "coral" },
  consume: { icon: "consume", tone: "gold" },
  adjust: { icon: "adjust", tone: "slate" },
  transaction: { icon: "receipt", tone: "brand" },
};

export const operationTitles = {
  receive: "receiveAction",
  transfer: "transfer",
  consume: "consumeAction",
  waste: "wasteAction",
  adjust: "adjust",
  transaction: "transactionAction",
} as const;

export const quickOperations: OperationAction[] = [
  "receive",
  "transfer",
  "consume",
  "waste",
];

export function operationsForPermissions(
  can: Can,
  modules?: ReadonlySet<string>,
): OperationAction[] {
  const actions: OperationAction[] = [];
  if (can("inventory.receive")) actions.push("receive");
  if (can("inventory.write")) {
    actions.push("transfer", "consume", "waste");
  }
  if (can("inventory.adjust")) actions.push("adjust");
  if (canOpenEntryCreate(can)) actions.push("transaction");
  if (!modules) return actions;
  return actions.filter((action) =>
    action === "transaction"
      ? modules.has("finance")
      : modules.has("inventory"),
  );
}

export const OPERATION_PARAM = "action";

export function transactionHref(id: string): string {
  return `/inventory/history/${encodeURIComponent(id)}`;
}

export function operationFromParam(
  value: string | null,
  can?: Can,
  modules?: ReadonlySet<string>,
): OperationAction | null {
  if (!value || !can) return null;
  const allowed = operationsForPermissions(can, modules);
  return allowed.find((action) => action === value) ?? null;
}

export function withOperationParam(
  pathname: string,
  params: URLSearchParams,
  action: OperationAction | null,
): string {
  const next = new URLSearchParams(params.toString());
  if (action) next.set(OPERATION_PARAM, action);
  else next.delete(OPERATION_PARAM);
  const qs = next.toString();
  return qs ? `${pathname}?${qs}` : pathname;
}
