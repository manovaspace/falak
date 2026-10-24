import type { IconName } from "../components/Icon";
import type { ActionType, Role } from "./store";

export const actionMeta: Record<
  ActionType,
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
};

export const operationTitles = {
  receive: "receiveAction",
  transfer: "transfer",
  consume: "consumeAction",
  waste: "wasteAction",
  adjust: "adjust",
} as const;

export const quickOperations: ActionType[] = [
  "receive",
  "transfer",
  "consume",
  "waste",
];

export function operationsForRole(role: Role): ActionType[] {
  if (role === "staff") {
    return ["receive", "transfer", "consume", "waste"];
  }
  return ["receive", "transfer", "consume", "waste", "adjust"];
}
