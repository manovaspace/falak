/** Where one brand asset control (logo or icon) is in its upload/remove cycle. */
export type AssetPhase =
  | { kind: "idle" }
  | { kind: "uploading" }
  | { kind: "removing" }
  | { kind: "failed"; error: string };

export type AssetEvent =
  | { type: "upload" }
  | { type: "remove" }
  | { type: "succeeded" }
  | { type: "failed"; error: string };

/**
 * Advances one asset control. Starting an upload or a remove is accepted only
 * from idle or failed, and clears the old error. Completion events apply only
 * to the operation in flight. Any other event returns the same phase object.
 */
export function reduceAsset(phase: AssetPhase, event: AssetEvent): AssetPhase {
  switch (event.type) {
    case "upload":
    case "remove": {
      if (phase.kind !== "idle" && phase.kind !== "failed") return phase;
      return { kind: event.type === "upload" ? "uploading" : "removing" };
    }
    case "succeeded": {
      if (phase.kind !== "uploading" && phase.kind !== "removing") return phase;
      return { kind: "idle" };
    }
    case "failed": {
      if (phase.kind !== "uploading" && phase.kind !== "removing") return phase;
      return { kind: "failed", error: event.error };
    }
  }
}

/** True while an upload or a remove is in flight. */
export function assetBusy(phase: AssetPhase): boolean {
  return phase.kind === "uploading" || phase.kind === "removing";
}
