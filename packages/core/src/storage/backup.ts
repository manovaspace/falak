import { OPS_SCHEMA_VERSION, type OpsState } from "../domain/types";

import { migrate } from "./repo";
import { reseed } from "./seed";

export function exportStateJson(state: OpsState): string {
  return JSON.stringify(state, null, 2);
}

export function parseImportJson(raw: string): OpsState {
  let parsed: unknown;
  try {
    parsed = JSON.parse(raw) as unknown;
  } catch {
    throw new Error("Invalid JSON");
  }
  if (!parsed || typeof parsed !== "object") {
    throw new Error("Import must be an object");
  }
  const version = (parsed as { schemaVersion?: unknown }).schemaVersion;
  if (version !== OPS_SCHEMA_VERSION) {
    throw new Error(
      `Unsupported schemaVersion (expected ${OPS_SCHEMA_VERSION})`,
    );
  }
  return migrate(parsed);
}

export function resetAndReseed(): OpsState {
  return reseed();
}
