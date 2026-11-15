/**
 * Submit lifecycle for the payment sheets. A sheet is either idle (editable),
 * submitting (one request in flight), failed (showing the error, editable
 * again) or done (the request succeeded and the sheet is closing).
 */
export type SubmitPhase =
  | { kind: "idle" }
  | { kind: "submitting" }
  | { kind: "failed"; error: string }
  | { kind: "done" };

export type SubmitEvent =
  | { type: "submit" }
  | { type: "succeeded" }
  | { type: "failed"; error: string }
  | { type: "edited" } // user changed a field after a failure
  | { type: "reset" }; // sheet opened fresh

const IDLE: SubmitPhase = { kind: "idle" };

export function reduceSubmit(
  phase: SubmitPhase,
  event: SubmitEvent,
): SubmitPhase {
  switch (event.type) {
    case "submit":
      return phase.kind === "idle" || phase.kind === "failed"
        ? { kind: "submitting" }
        : phase;
    case "succeeded":
      return phase.kind === "submitting" ? { kind: "done" } : phase;
    case "failed":
      return phase.kind === "submitting"
        ? { kind: "failed", error: event.error }
        : phase;
    case "edited":
      return phase.kind === "failed" ? IDLE : phase;
    case "reset":
      // A request still in flight must keep its phase, or the sheet could
      // send a second payment under a new key.
      if (phase.kind === "submitting") return phase;
      return phase.kind === "idle" ? phase : IDLE;
  }
}

/** A submit is allowed from idle or after a failure. */
export function canSubmit(phase: SubmitPhase): boolean {
  return phase.kind === "idle" || phase.kind === "failed";
}

/** The sheet may close in every phase except while a request is in flight. */
export function canClose(phase: SubmitPhase): boolean {
  return phase.kind !== "submitting";
}
