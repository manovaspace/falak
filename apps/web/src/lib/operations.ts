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
  expense: { icon: "receipt", tone: "brand" },
};

export const operationTitles = {
  receive: "receiveAction",
  transfer: "transfer",
  consume: "consumeAction",
  waste: "wasteAction",
  adjust: "adjust",
  expense: "expenseAction",
} as const;

export const quickOperations: OperationAction[] = [
  "receive",
  "transfer",
  "consume",
  "waste",
];

export function operationsForPermissions(
  permissions: ReadonlySet<string>,
  modules?: ReadonlySet<string>,
): OperationAction[] {
  const actions: OperationAction[] = [];
  if (permissions.has("inventory.receive")) actions.push("receive");
  if (permissions.has("inventory.write")) {
    actions.push("transfer", "consume", "waste");
  }
  if (permissions.has("inventory.adjust")) actions.push("adjust");
  if (canOpenEntryCreate(permissions)) actions.push("expense");
  if (!modules) return actions;
  return actions.filter((action) =>
    action === "expense" ? modules.has("finance") : modules.has("inventory"),
  );
}

export const OPERATION_PARAM = "action";

export function transactionHref(id: string): string {
  return `/inventory/history/${encodeURIComponent(id)}`;
}

export function operationFromParam(
  value: string | null,
  permissions?: ReadonlySet<string>,
  modules?: ReadonlySet<string>,
): OperationAction | null {
  if (!value || !permissions) return null;
  const allowed = operationsForPermissions(permissions, modules);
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
