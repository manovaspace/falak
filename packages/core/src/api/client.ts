/**
 * HTTP client for the Go Fiber API (http://localhost:16000/api/v1).
 * Uses API-native snake_case DTOs — separate from domain types.
 */

// ─── Go API DTOs ────────────────────────────────────────────────────────────

export interface ApiHealthResponse {
  status: string;
  service: string;
  timestamp: string;
  inMemory: boolean;
}

/** Matches the Go inventory_balances view row returned by GET /api/v1/items */
export interface ApiInventoryItem {
  item_id: string;
  location_id: string;
  item_name_fa: string;
  item_name_en: string;
  unit: string;
  min_threshold: number;
  target_stock: number;
  current_stock: number;
  stock_status: "NORMAL" | "LOW" | "CRITICAL" | "OUT_OF_STOCK";
  last_movement_at: string;
}

/** Matches the Go stock_movements row returned by GET /api/v1/movements */
export interface ApiStockMovement {
  id: string;
  item_id: string;
  location_id: string;
  movement_type: string;
  quantity: number;
  reference_id?: string;
  operator_id: string;
  operator_name: string;
  notes?: string;
  created_at: string;
}

export interface ApiCreateMovementRequest {
  item_id: string;
  location_id: string;
  movement_type: string;
  quantity: number;
  reference_id?: string;
  operator_id: string;
  operator_name: string;
  notes?: string;
}

// ─── Client ─────────────────────────────────────────────────────────────────

export class OpsApiClient {
  private baseUrl: string;

  constructor(baseUrl: string = "http://localhost:16000/api/v1") {
    this.baseUrl = baseUrl.replace(/\/$/, "");
  }

  /** Returns true when the Go Fiber API server is reachable. */
  async checkHealth(): Promise<boolean> {
    try {
      const res = await fetch(`${this.baseUrl}/health`, {
        signal: AbortSignal.timeout(2000),
      });
      if (!res.ok) return false;
      const json = (await res.json()) as ApiHealthResponse;
      return json.status === "ok";
    } catch {
      return false;
    }
  }

  async getItems(): Promise<ApiInventoryItem[]> {
    const res = await fetch(`${this.baseUrl}/items`);
    if (!res.ok) throw new Error(`HTTP ${res.status} from /items`);
    return (await res.json()) as ApiInventoryItem[];
  }

  async getMovements(): Promise<ApiStockMovement[]> {
    const res = await fetch(`${this.baseUrl}/movements`);
    if (!res.ok) throw new Error(`HTTP ${res.status} from /movements`);
    return (await res.json()) as ApiStockMovement[];
  }

  async createMovement(
    req: ApiCreateMovementRequest,
  ): Promise<ApiStockMovement> {
    const res = await fetch(`${this.baseUrl}/movements`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(req),
    });
    if (!res.ok) throw new Error(`HTTP ${res.status} from POST /movements`);
    return (await res.json()) as ApiStockMovement;
  }
}
