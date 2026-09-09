import { computeBalances, getBalance } from "./balances";
import type {
  MovementSource,
  MovementType,
  SessionRole,
  UsagePurposeCode,
  WasteReasonCode,
} from "./enums";
import type { Movement, OpsState } from "./types";

export class MovementError extends Error {
  constructor(message: string) {
    super(message);
    this.name = "MovementError";
  }
}

export interface MovementInput {
  type: MovementType;
  itemId: string;
  qty: number;
  fromLocationId?: string;
  toLocationId?: string;
  unitPrice?: number;
  lineTotal?: number;
  reasonCode?: WasteReasonCode;
  usagePurpose?: UsagePurposeCode;
  actorRole: SessionRole;
  actorLabel: string;
  /** Defaults to manual (MVP). */
  source?: MovementSource;
  createdAt?: string;
  id?: string;
}

function assertPositiveQty(qty: number): void {
  if (!Number.isFinite(qty) || qty <= 0) {
    throw new MovementError("Quantity must be a positive number");
  }
}

function assertFiniteQty(qty: number): void {
  if (!Number.isFinite(qty) || qty === 0) {
    throw new MovementError("Quantity must be a non-zero finite number");
  }
}

function requireItem(state: OpsState, itemId: string): void {
  const item = state.items.find((i) => i.id === itemId && i.active);
  if (!item) {
    throw new MovementError("Item not found or inactive");
  }
}

function requireLocation(
  state: OpsState,
  locationId: string,
  label: string,
): void {
  const loc = state.locations.find((l) => l.id === locationId && l.active);
  if (!loc) {
    throw new MovementError(`${label} location not found or inactive`);
  }
}

/**
 * Validate and append a movement. Balances are never stored — derived only.
 * source is always forced to `manual` in MVP.
 */
export function applyMovement(state: OpsState, input: MovementInput): OpsState {
  requireItem(state, input.itemId);
  const balances = computeBalances(state);
  const source: MovementSource = "manual";

  let fromLocationId = input.fromLocationId;
  let toLocationId = input.toLocationId;
  let unitPrice = input.unitPrice;
  let lineTotal = input.lineTotal;
  let reasonCode = input.reasonCode;
  const qty = input.qty;

  switch (input.type) {
    case "intake":
    case "receive": {
      assertPositiveQty(qty);
      if (!toLocationId) {
        throw new MovementError(
          `${input.type === "receive" ? "Receive" : "Intake"} requires a destination location`,
        );
      }
      requireLocation(state, toLocationId, "Destination");
      fromLocationId = undefined;
      reasonCode = undefined;
      break;
    }
    case "transfer": {
      assertPositiveQty(qty);
      if (!fromLocationId || !toLocationId) {
        throw new MovementError("Transfer requires from and to locations");
      }
      if (fromLocationId === toLocationId) {
        throw new MovementError("Transfer locations must differ");
      }
      requireLocation(state, fromLocationId, "Source");
      requireLocation(state, toLocationId, "Destination");
      const available = getBalance(balances, input.itemId, fromLocationId);
      if (qty > available) {
        throw new MovementError(
          `Insufficient balance (${available} available)`,
        );
      }
      unitPrice = undefined;
      lineTotal = undefined;
      reasonCode = undefined;
      break;
    }
    case "waste": {
      assertPositiveQty(qty);
      if (!fromLocationId) {
        throw new MovementError("Waste requires a source location");
      }
      if (!reasonCode) {
        throw new MovementError("Waste requires a reason code");
      }
      requireLocation(state, fromLocationId, "Source");
      const available = getBalance(balances, input.itemId, fromLocationId);
      if (qty > available) {
        throw new MovementError(
          `Insufficient balance (${available} available)`,
        );
      }
      toLocationId = undefined;
      unitPrice = undefined;
      lineTotal = undefined;
      break;
    }
    case "usage":
    case "issue": {
      assertPositiveQty(qty);
      if (!fromLocationId) {
        throw new MovementError(
          `${input.type === "issue" ? "Issue" : "Usage"} requires a source location`,
        );
      }
      requireLocation(state, fromLocationId, "Source");
      const available = getBalance(balances, input.itemId, fromLocationId);
      if (qty > available) {
        throw new MovementError(
          `Insufficient balance (${available} available)`,
        );
      }
      toLocationId = undefined;
      unitPrice = undefined;
      lineTotal = undefined;
      reasonCode = undefined;
      break;
    }
    case "adjust": {
      assertFiniteQty(qty);
      const locationId = toLocationId ?? fromLocationId;
      if (!locationId) {
        throw new MovementError("Adjust requires a location");
      }
      requireLocation(state, locationId, "Adjust");
      const available = getBalance(balances, input.itemId, locationId);
      if (available + qty < 0) {
        throw new MovementError(
          `Adjust would make balance negative (${available} current)`,
        );
      }
      toLocationId = locationId;
      fromLocationId = undefined;
      unitPrice = undefined;
      lineTotal = undefined;
      reasonCode = undefined;
      break;
    }
    default:
      throw new MovementError("Unknown movement type");
  }

  const movement: Movement = {
    id: input.id ?? `mov-${crypto.randomUUID()}`,
    type: input.type,
    itemId: input.itemId,
    qty,
    fromLocationId,
    toLocationId,
    unitPrice,
    lineTotal,
    reasonCode,
    usagePurpose: input.usagePurpose,
    source,
    actorRole: input.actorRole,
    actorLabel: input.actorLabel,
    createdAt: input.createdAt ?? new Date().toISOString(),
  };

  let items = state.items;
  if (
    (input.type === "receive" || input.type === "intake") &&
    unitPrice !== undefined &&
    Number.isFinite(unitPrice)
  ) {
    items = items.map((it) =>
      it.id === input.itemId ? { ...it, unitCostToman: unitPrice } : it,
    );
  }

  return {
    ...state,
    items,
    movements: [...state.movements, movement],
  };
}
