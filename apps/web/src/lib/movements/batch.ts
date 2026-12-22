import type { MovementBatchInput } from "@falak/core/api/generated";
import type { InventoryTransaction } from "../store";

/**
 * Maps a wizard transaction to the API batch. Pure, so the request shape is
 * testable without a store or network. Reasons are sent per entry because
 * each waste item may carry its own reason.
 */
export function transactionToBatch(
  transaction: InventoryTransaction,
): MovementBatchInput {
  const base = { request_id: transaction.id, action: transaction.type };
  switch (transaction.type) {
    case "receive":
      return {
        ...base,
        action: "receive",
        entries: transaction.lines.map((line) => ({
          item_id: line.itemId,
          location_id: line.to ?? null,
          quantity: line.quantity,
        })),
      };
    case "transfer":
      return {
        ...base,
        action: "transfer",
        entries: transaction.lines.map((line) => ({
          item_id: line.itemId,
          from_location_id: line.from ?? null,
          to_location_id: line.to ?? null,
          quantity: line.quantity,
        })),
      };
    case "waste":
      return {
        ...base,
        action: "waste",
        entries: transaction.lines.map((line) => ({
          item_id: line.itemId,
          location_id: line.from ?? null,
          quantity: line.quantity,
          reason_code: line.reasonId ?? null,
          notes: line.description ?? null,
        })),
      };
    case "consume":
      return {
        ...base,
        action: "consume",
        entries: transaction.lines.map((line) => ({
          item_id: line.itemId,
          location_id: line.from ?? null,
          quantity: line.quantity,
        })),
      };
    case "adjust":
      throw new Error("adjustments are recorded with a physical count");
  }
}
