import finance from "./finance/manifest";
import inventory from "./inventory/manifest";
import org from "./org/manifest";
import people from "./people/manifest";
import type { ModuleManifest } from "./types";

/**
 * Every module in catalog order. The workspace grid, the rail, the phone dock
 * and the route rules all read this list, so a module is declared here once.
 */
export const MODULE_REGISTRY: readonly ModuleManifest[] = [
  inventory,
  finance,
  people,
  org,
];
