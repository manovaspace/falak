import type {
  CategorySlug,
  ClassSlug,
  MovementSource,
  MovementType,
  SessionRole,
  UnitSlug,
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
  unit: UnitSlug | string;
  min_qty?: number;
  warn_qty?: number;
  unit_cost?: number;
  unitCostToman?: number;
  image_slug?: string;
  active: boolean;
  current_balance?: number;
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
  name: string;
  categorySlug: CategorySlug;
  unit: UnitSlug;
  /** Optional unit cost in integer toman (1 toman = 10 IRR). */
  unitCostToman?: number;
  /** House-total critical floor (optional). */
  minQty?: number;
  /** House-total approaching band; should be ≥ minQty when both set. */
  warnQty?: number;
  /**
   * Optional public asset key. Resolves to
   * `/items/{imageSlug}/hero.webp` and `/items/{imageSlug}/logo.webp`.
   */
  imageSlug?: string;
  active: boolean;
}

export interface Location {
  id: string;
  name: string;
  zoneSlug: ZoneSlug;
  classSlug: ClassSlug;
  /** null = direct under class; otherwise nested under another location */
  parentId: string | null;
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
  source: MovementSource;
  actorRole: SessionRole;
  actorLabel: string;
  createdAt: string;
}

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
  locationPars: LocationPar[];
  movements: Movement[];
  meta: OpsMeta;
}

export const OPS_SCHEMA_VERSION = 4;

