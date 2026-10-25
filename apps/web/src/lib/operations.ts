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
