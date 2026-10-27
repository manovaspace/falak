import { OpsApiClient, OpsApiError } from "@fryto/ops-core";
import type {
  MovementBatch,
  MovementBatchInput,
} from "@fryto/ops-core/api/generated";
import { authenticatedRequest } from "./auth-client";

export const opsApi = new OpsApiClient(authenticatedRequest);
export type { MovementBatch, MovementBatchInput };
export { OpsApiError };
