import { OpsApiClient, OpsApiError } from "@falak/core";
import type {
  MovementBatch,
  MovementBatchInput,
} from "@falak/core/api/generated";
import { authenticatedRequest } from "../lib/auth-client";

export const opsApi = new OpsApiClient(authenticatedRequest);
export type { MovementBatch, MovementBatchInput };
export { OpsApiError };
