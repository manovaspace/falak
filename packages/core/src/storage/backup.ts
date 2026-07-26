import { OPS_SCHEMA_VERSION, type OpsState } from "../domain/types";

import { migrate } from "./repo";
import { reseedQa, reseedStory } from "./seed/index";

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
  if (
    typeof version !== "number" ||
    (version !== 1 && version !== 2 && version !== OPS_SCHEMA_VERSION)
  ) {
    throw new Error(
      `Unsupported schemaVersion (expected ${OPS_SCHEMA_VERSION})`,
    );
  }
  return migrate(parsed);
}

/** Alias of reseedStory (demo story playlist). */
export function resetAndReseed(): OpsState {
  return reseedStory();
}

export function resetAndReseedStory(): OpsState {
  return reseedStory();
}

export function resetAndReseedQa(): OpsState {
  return reseedQa();
}
