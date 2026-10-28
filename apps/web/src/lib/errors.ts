import { OpsApiError } from "@fryto/ops-core";

/** Message safe to show an operator; server messages are already user-readable. */
export function describeError(error: unknown, fallback: string): string {
  if (error instanceof OpsApiError && error.message) return error.message;
  if (error instanceof Error && error.message) return error.message;
  return fallback;
}
