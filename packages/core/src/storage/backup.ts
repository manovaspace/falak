import type { OpsState } from "../domain/types";

/** Export the current server-backed Inventory snapshot for offline reference. */
export function exportStateJson(state: OpsState): string {
  return JSON.stringify(state, null, 2);
}
