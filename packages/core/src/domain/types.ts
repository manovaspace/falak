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

export interface Item {
  id: string;
  name: string;
  categorySlug: CategorySlug;
  unit: UnitSlug;
  unitCostIRR?: number;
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

export interface OpsMeta {
  seededAt: string;
}

export interface OpsState {
  schemaVersion: number;
  items: Item[];
  locations: Location[];
  movements: Movement[];
  meta: OpsMeta;
}

export const OPS_SCHEMA_VERSION = 1;
