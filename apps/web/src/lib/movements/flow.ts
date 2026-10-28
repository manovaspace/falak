import type { MovementLine } from "../store";
import {
  type DraftRow,
  itemDetailsValid,
  type MovementKind,
  movementRules,
} from "./rules";

export type MovementStep = "source" | "items" | "details" | "review";

/** Everything the operator has entered. Going back never clears any of it. */
export type FlowState = {
  step: MovementStep;
  source: string;
  selected: string[];
  drafts: Record<string, DraftRow[]>;
};

/** Facts the reducer needs to gate navigation; supplied by the caller each render. */
export type FlowContext = {
  kind: MovementKind;
  /** Balance of an item at a location. */
  balance: (itemId: string, locationId: string) => number;
  /** True when the reason requires a free-text description. */
  reasonNeedsText: (reasonId: string) => boolean;
};

export type FlowAction =
  | { type: "chooseSource"; locationId: string }
  | { type: "toggleItem"; itemId: string }
  | { type: "clearSelection" }
  | {
      type: "updateRow";
      itemId: string;
      index: number;
      patch: Partial<DraftRow>;
    }
  | { type: "addRow"; itemId: string; destination: string }
  | { type: "removeRow"; itemId: string; index: number }
  | { type: "continue" }
  | { type: "back" };

export function stepsFor(kind: MovementKind): MovementStep[] {
  return movementRules[kind].needsSource
    ? ["source", "items", "details", "review"]
    : ["items", "details", "review"];
}

export function initialFlow(kind: MovementKind): FlowState {
  return {
    step: movementRules[kind].needsSource ? "source" : "items",
    source: "",
    selected: [],
    drafts: {},
  };
}

export function stepIndex(state: FlowState, kind: MovementKind): number {
  return stepsFor(kind).indexOf(state.step);
}

export function newDraftRow(destination = ""): DraftRow {
  return { quantity: "", destination, reason: "", description: "" };
}

/** Whether the wizard still holds nothing the operator would lose on close. */
export function isPristine(state: FlowState, kind: MovementKind): boolean {
  return (
    stepIndex(state, kind) === 0 && !state.selected.length && !state.source
  );
}

/** Whether every selected item's rows are valid for this movement. */
export function allDetailsValid(
  state: FlowState,
  context: FlowContext,
): boolean {
  return state.selected.every((itemId) =>
    itemDetailsValid(context.kind, state.drafts[itemId] ?? [], {
      source: state.source,
      available: context.balance(itemId, state.source),
      reasonNeedsText: context.reasonNeedsText,
    }),
  );
}

/**
 * Whether the footer's Continue may move on from the current step. The review
 * step submits instead of navigating, so it always reports true here.
 */
export function canContinue(state: FlowState, context: FlowContext): boolean {
  switch (state.step) {
    case "source":
      return Boolean(state.source);
    case "items":
      return state.selected.length > 0;
    case "details":
      return allDetailsValid(state, context);
    case "review":
      return true;
  }
}

/** Locations not yet used as a destination for this item. */
export function takenDestinations(
  state: FlowState,
  itemId: string,
): Set<string> {
  return new Set((state.drafts[itemId] ?? []).map((row) => row.destination));
}

/** The first location an item can still be allocated to, or undefined. */
export function openLocationId(
  locationIds: string[],
  state: FlowState,
  itemId: string,
): string | undefined {
  const taken = takenDestinations(state, itemId);
  return locationIds.find(
    (locationId) => locationId !== state.source && !taken.has(locationId),
  );
}

/** Maps the entered drafts to the lines the API batch is built from. */
export function movementLines(
  state: FlowState,
  kind: MovementKind,
): MovementLine[] {
  const rules = movementRules[kind];
  return state.selected.flatMap((itemId) =>
    (state.drafts[itemId] ?? []).map((row) => ({
      itemId,
      quantity: Number(row.quantity),
      from: rules.needsSource ? state.source : undefined,
      to: rules.needsDestination ? row.destination : undefined,
      reasonId: rules.needsReason ? row.reason : undefined,
      description: row.description || undefined,
    })),
  );
}

function moveStep(
  state: FlowState,
  kind: MovementKind,
  direction: 1 | -1,
): FlowState {
  const steps = stepsFor(kind);
  const next = Math.min(
    steps.length - 1,
    Math.max(0, steps.indexOf(state.step) + direction),
  );
  return { ...state, step: steps[next] ?? state.step };
}

export function reduceFlow(
  state: FlowState,
  action: FlowAction,
  context: FlowContext,
): FlowState {
  switch (action.type) {
    case "chooseSource":
      // Selecting a source only records it; Continue moves on.
      return { ...state, source: action.locationId };

    case "toggleItem": {
      if (state.selected.includes(action.itemId)) {
        return {
          ...state,
          selected: state.selected.filter((id) => id !== action.itemId),
        };
      }
      return {
        ...state,
        selected: [...state.selected, action.itemId],
        drafts: state.drafts[action.itemId]
          ? state.drafts
          : { ...state.drafts, [action.itemId]: [newDraftRow()] },
      };
    }

    case "clearSelection":
      return { ...state, selected: [] };

    case "updateRow":
      return {
        ...state,
        drafts: {
          ...state.drafts,
          [action.itemId]: (state.drafts[action.itemId] ?? []).map((row, i) =>
            i === action.index ? { ...row, ...action.patch } : row,
          ),
        },
      };

    case "addRow":
      return {
        ...state,
        drafts: {
          ...state.drafts,
          [action.itemId]: [
            ...(state.drafts[action.itemId] ?? []),
            newDraftRow(action.destination),
          ],
        },
      };

    case "removeRow":
      return {
        ...state,
        drafts: {
          ...state.drafts,
          [action.itemId]: (state.drafts[action.itemId] ?? []).filter(
            (_, i) => i !== action.index,
          ),
        },
      };

    case "continue":
      if (state.step === "review" || !canContinue(state, context)) return state;
      return moveStep(state, context.kind, 1);

    case "back":
      return moveStep(state, context.kind, -1);
  }
}
