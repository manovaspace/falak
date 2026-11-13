import type {
  CategorySlug,
  ClassSlug,
  MovementSource,
  MovementType,
  SessionRole,
  StorageRequirement,
  UnitSlug,
  UsagePurposeCode,
  WasteReasonCode,
  ZoneSlug,
} from "./enums";

export type StockMovementType =
  | "INBOUND"
  | "OUTBOUND"
  | "WASTE"
  | "ADJUSTMENT"
  | "TRANSFER_IN"
  | "TRANSFER_OUT";

export interface InventoryItem {
  id: string;
  sku?: string;
  name: string;
  category_id?: string;
  categorySlug?: CategorySlug;
  storageRequirement?: StorageRequirement;
  unit: UnitSlug | string;
  min_qty?: number;
  warn_qty?: number;
  unit_cost?: number;
  unitCostToman?: number;
  image_slug?: string;
  active: boolean;
  current_balance?: number;
}

export interface Category {
  id: string;
  slug?: string;
  name: string;
  parentId: string | null;
  path: string;
  depth: number;
  iconSlug?: string;
  active: boolean;
}

export interface CategoryTree extends Category {
  children?: CategoryTree[];
}

export interface LocationTree {
  id: string;
  name: string;
  zone_slug?: ZoneSlug | string;
  class_slug?: ClassSlug | string;
  parent_id: string | null;
  path: string;
  active: boolean;
  children?: LocationTree[];
}

export interface StockMovement {
  id: string;
  type: StockMovementType;
  item_id: string;
  qty: number;
  from_location_id?: string;
  to_location_id?: string;
  unit_price?: number;
  line_total?: number;
  reason_code?: WasteReasonCode | string;
  notes?: string;
  operator_id?: string;
  operator_name?: string;
  created_at: string;
}

export interface StaffAvatar {
  id: string;
  name: string;
  role: string;
  title: string;
  avatar_url?: string;
}

export interface Item {
  id: string;
  sku?: string;
  name: string;
  categoryId: string;
  categorySlug: CategorySlug;
  storageRequirement: StorageRequirement;
  unit: UnitSlug;
  /** Optional unit cost in integer toman (1 toman = 10 IRR). */
  unitCostToman?: number;
  /** House-total critical floor (optional). */
  minQty?: number;
  /** House-total approaching band; should be ≥ minQty when both set. */
  warnQty?: number;
  /**
   * Optional logo key from the food logo set. Resolves to
   * `/api/v1/item-logos/{imageSlug}` (stored in object storage).
   */
  imageSlug?: string;
  active: boolean;
}

export interface Location {
  id: string;
  code?: string;
  name: string;
  parentId: string | null;
  path: string;
  depth: number;
  isFacility: boolean;
  storageCapability?: StorageRequirement;
  zoneSlug: ZoneSlug;
  classSlug: ClassSlug;
  active: boolean;
}

/** Optional per item × location stock pars (station / storage). */
export interface LocationPar {
  itemId: string;
  locationId: string;
  minQty?: number;
  warnQty?: number;
}

export interface Movement {
  id: string;
  type: MovementType;
  itemId: string;
  qty: number;
  fromLocationId?: string;
  toLocationId?: string;
  unitPrice?: number;
  lineTotal?: number;
  reasonCode?: WasteReasonCode;
  notes?: string;
  usagePurpose?: UsagePurposeCode;
  source: MovementSource;
  actorRole: SessionRole;
  actorLabel: string;
  createdAt: string;
}

/**
 * Discriminated union representing the valid typed payloads for all inventory
 * movement transactions (receive, transfer, waste, consume, adjust).
 * Enforces required invariants and location references per movement type (ADR / SM-5).
 */
export type MovementPayload =
  | {
      type: "receive" | "intake";
      itemId: string;
      qty: number;
      toLocationId: string;
      unitPrice?: number;
    }
  | {
      type: "transfer";
      itemId: string;
      qty: number;
      fromLocationId: string;
      toLocationId: string;
    }
  | {
      type: "waste";
      itemId: string;
      qty: number;
      fromLocationId: string;
      reasonCode: WasteReasonCode;
      notes?: string;
    }
  | {
      type: "consume" | "usage" | "issue";
      itemId: string;
      qty: number;
      fromLocationId: string;
      usagePurpose?: UsagePurposeCode;
    }
  | {
      type: "adjust";
      itemId: string;
      locationId: string;
      physicalCount: number;
    };

/**
 * Exported alias for `MovementPayload` used by consumer APIs when submitting
 * inventory movement transactions.
 */
export type MovementInput = MovementPayload;

export type SeedProfile = "story" | "qa";

export interface OpsMeta {
  seededAt: string;
  /** Which demo playlist was last applied (optional on older imports). */
  seedProfile?: SeedProfile;
}

export interface OpsState {
  schemaVersion: number;
  items: Item[];
  locations: Location[];
  categories?: Category[];
  locationPars: LocationPar[];
  movements: Movement[];
  meta: OpsMeta;
}

export const OPS_SCHEMA_VERSION = 5;
