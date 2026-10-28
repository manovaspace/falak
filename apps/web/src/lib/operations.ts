import type { IconName } from "../components/Icon";
import type { OperationAction, Role } from "./store";

export const actionMeta: Record<
  OperationAction,
  {
    icon: IconName;
    tone: string;
  }
> = {
  receive: { icon: "arrowIn", tone: "green" },
  transfer: { icon: "transfer", tone: "blue" },
  waste: { icon: "waste", tone: "coral" },
  consume: { icon: "consume", tone: "gold" },
  adjust: { icon: "adjust", tone: "slate" },
  receipt: { icon: "receipt", tone: "emerald" },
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

export function operationsForRole(role: Role): OperationAction[] {
  if (role === "staff") {
    return ["receive", "transfer", "consume", "waste"];
  }
  return ["receive", "transfer", "consume", "waste", "adjust", "receipt"];
}

export const OPERATION_PARAM = "action";

export function transactionHref(id: string): string {
  return `/activity/${encodeURIComponent(id)}`;
}

// Staff never get the adjust or receipt wizards, even when the URL asks for one.
export function operationFromParam(
  value: string | null,
  role: Role | undefined,
): OperationAction | null {
  if (!value) return null;
  const allowed = role ? operationsForRole(role) : [];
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
