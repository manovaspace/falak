import type { IconName } from "../components/Icon";
import type { Permission } from "../lib/access";
import type { MessageKey } from "../lib/i18n";
import type { ModuleName } from "../lib/modules";

/** Modules in catalog order. `org` is the organization's own area, not a product module. */
export type ModuleKey =
  | "inventory"
  | "finance"
  | "sales"
  | "people"
  | "assets"
  | "org";

export type ModuleSection = {
  /** Stable key, unique inside its module. */
  key: string;
  /** Route the navigation entry opens. */
  path: string;
  /** Path prefix the access rule covers; defaults to `path`. */
  scope?: string;
  labelKey: MessageKey;
  /** Permission to see and open the section; null means every signed-in account. */
  permission: Permission | null;
  /** Additional permissions where holding any grants access alongside `permission`. */
  extraPermissions?: readonly Permission[];
  /** Additional permissions where all must be held alongside `permission`. */
  requiredPermissions?: readonly Permission[];
  /** Icon the rail shows for the section; sections without one are text only. */
  icon?: IconName;
  /** Hidden from navigation menus; accessible via sub-views or direct URL. */
  hidden?: boolean;
  /** Pinned slot index (1-5) for pinned navigation in the module rail. */
  pinned?: number;
};

export type ModuleManifest = {
  key: ModuleKey;
  /** Entitlement the organization must enable; null for the organization area. */
  entitlement: ModuleName | null;
  icon: IconName;
  labelKey: MessageKey;
  descriptionKey: MessageKey;
  /** Root of the module's routes; it is the overview page when a section sits there. */
  basePath: string;
  sections: readonly ModuleSection[];
};
