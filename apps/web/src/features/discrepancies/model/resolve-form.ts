import type { DiscrepancyKind } from "@falak/core/api/generated";
import { type ErrorCopy, errorCopyKey } from "../../../shared/errors";

/** The resolution list, in the order the form shows it. */
export const resolutionChoices = [
  "corrected",
  "explained",
  "written_off",
  "dismissed",
] as const;
export type ResolutionChoice = (typeof resolutionChoices)[number];

/** Flat copy key for each choice's label. */
export const resolutionChoiceLabelKeys = {
  corrected: "discrepancyResolutionCorrected",
  explained: "discrepancyResolutionExplained",
  written_off: "discrepancyResolutionWrittenOff",
  dismissed: "discrepancyResolutionDismissed",
} as const satisfies Record<ResolutionChoice, string>;

/** Kinds where accepting a variance as `explained` is a decision and needs a note. */
export const varianceKinds = [
  "quantity_short",
  "quantity_over",
  "price_variance",
] as const satisfies readonly DiscrepancyKind[];

/** True when the form must not submit without a non-empty note. */
export function isNoteRequired(
  choice: ResolutionChoice,
  kind: DiscrepancyKind,
): boolean {
  if (choice === "written_off" || choice === "dismissed") return true;
  if (choice === "explained") {
    return (varianceKinds as readonly string[]).includes(kind);
  }
  return false;
}

/** The note as sent: trimmed, or null when empty or whitespace only. */
export function normalizeNote(note: string): string | null {
  const trimmed = note.trim();
  return trimmed === "" ? null : trimmed;
}

/** Copy key of the first problem with the form, or null when it can be sent. */
export type ResolveFormErrorKey =
  | "discrepancyChoiceRequired"
  | "discrepancyNoteRequired";

export function validateResolveForm(input: {
  choice: ResolutionChoice | null;
  kind: DiscrepancyKind;
  note: string;
}): ResolveFormErrorKey | null {
  if (input.choice === null) return "discrepancyChoiceRequired";
  if (
    isNoteRequired(input.choice, input.kind) &&
    normalizeNote(input.note) === null
  ) {
    return "discrepancyNoteRequired";
  }
  return null;
}

/**
 * The request for a resolution choice. `dismissed` goes to the dismiss
 * endpoint with `reason`; the other choices go to resolve. Throws when the
 * form is not valid, so an invalid request is never sent.
 */
export type ResolveRequest =
  | {
      endpoint: "resolve";
      body: {
        resolution_kind: "corrected" | "explained" | "written_off";
        resolution_note: string | null;
      };
    }
  | { endpoint: "dismiss"; body: { reason: string } };

export function toRequest(
  choice: ResolutionChoice,
  kind: DiscrepancyKind,
  note: string,
): ResolveRequest {
  const invalid = validateResolveForm({ choice, kind, note });
  if (invalid !== null) throw new Error(invalid);
  const trimmed = normalizeNote(note);
  if (choice === "dismissed") {
    return { endpoint: "dismiss", body: { reason: trimmed ?? "" } };
  }
  return {
    endpoint: "resolve",
    body: { resolution_kind: choice, resolution_note: trimmed },
  };
}

/** Copy keys for a failed resolve, dismiss, update or read of a discrepancy. */
export type DiscrepancyErrorKey =
  | "discrepancyNotFound"
  | "discrepancyNoteRequired"
  | "discrepancyChoiceRequired"
  | "discrepancyAlreadyClosed"
  | "discrepancyResolutionRefused"
  | "discrepancyActionFailed";

const DISCREPANCY_ERROR_COPY: ErrorCopy<DiscrepancyErrorKey> = {
  codes: new Map<string, DiscrepancyErrorKey>([
    ["discrepancy_not_found", "discrepancyNotFound"],
    ["discrepancy_resolution_note_required", "discrepancyNoteRequired"],
    ["discrepancy_resolution_kind_required", "discrepancyChoiceRequired"],
    ["discrepancy_already_closed", "discrepancyAlreadyClosed"],
    ["discrepancy_invalid_kind", "discrepancyActionFailed"],
    ["discrepancy_invalid_resolution_kind", "discrepancyActionFailed"],
    ["discrepancy_resolution_refused", "discrepancyResolutionRefused"],
  ]),
  status: { 404: "discrepancyNotFound", 409: "discrepancyAlreadyClosed" },
  fallback: "discrepancyActionFailed",
};

/**
 * Copy key for a failed discrepancy request. The API message is English and
 * is never shown; shared refusals (subscription, plan, forbidden) keep their
 * shared keys.
 */
export function discrepancyErrorKey(error: unknown) {
  return errorCopyKey(error, DISCREPANCY_ERROR_COPY);
}
