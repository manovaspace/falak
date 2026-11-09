import type { IconName } from "../components/Icon";
import type { OperationAction, Role } from "./store";

export const actionMeta: Record<
  OperationAction,
  {
    icon: IconName;
    tone: string;
  }
> = {
  receive: { icon: "arrowIn", tone: "brand" },
  transfer: { icon: "transfer", tone: "blue" },
  waste: { icon: "waste", tone: "coral" },
  consume: { icon: "consume", tone: "gold" },
  adjust: { icon: "adjust", tone: "slate" },
  receipt: { icon: "receipt", tone: "brand" },
};

export const operationTitles = {
  receive: "receiveAction",
  transfer: "transfer",
  consume: "consumeAction",
  waste: "wasteAction",
  adjust: "adjust",
  receipt: "receiptAction",
} as const;

export const quickOperations: OperationAction[] = [
  "receive",
  "transfer",
  "consume",
  "waste",
];

export function operationsForRole(
  role: Role,
  modules?: ReadonlySet<string>,
): OperationAction[] {
  const actions: OperationAction[] =
    role === "staff"
      ? ["receive", "transfer", "consume", "waste"]
      : ["receive", "transfer", "consume", "waste", "adjust", "receipt"];
  if (!modules) return actions;
  return actions.filter((action) =>
    action === "receipt" ? modules.has("finance") : modules.has("inventory"),
  );
}

export const OPERATION_PARAM = "action";

export function transactionHref(id: string): string {
  return `/inventory/history/${encodeURIComponent(id)}`;
}

// Staff never get the adjust or receipt wizards, even when the URL asks for one.
export function operationFromParam(
  value: string | null,
  role: Role | undefined,
  modules?: ReadonlySet<string>,
): OperationAction | null {
  if (!value) return null;
  const allowed = role ? operationsForRole(role, modules) : [];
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
