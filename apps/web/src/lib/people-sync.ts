import {
  createInitialPeopleState,
  isPeopleState,
  type PeopleState,
} from "@falak/people";

/** What the sync needs from the API. `OpsApiClient` provides both methods. */
export type PeopleApi = {
  getPeopleDocument(): Promise<{ version: number; state: unknown }>;
  putPeopleDocument(input: {
    version: number;
    state: Record<string, unknown>;
  }): Promise<{ version: number }>;
};

export type PeopleSyncStatus =
  /** Nothing pending. */
  | "idle"
  /** A save is in flight or queued. */
  | "saving"
  /** The last save reached the API. */
  | "saved"
  /** The last save failed; the next edit tries again with the latest state. */
  | "error"
  /** Someone else saved first: their version was loaded and local edits dropped. */
  | "conflict";

export type PeopleSyncState =
  | { state: "idle" }
  | { state: "saving"; pendingState: PeopleState }
  | { state: "saved" }
  | { state: "error"; message: string }
  | { state: "conflict"; reloadedState: PeopleState };

export type PeopleStoreState =
  | { status: "unauthorized" }
  | { status: "loading" }
  | { status: "load_failed"; error: unknown; retry: () => void }
  | {
      status: "ready";
      data: PeopleState;
      sync: PeopleSyncState;
    };

export type PeopleSyncHooks = {
  onStatus?: (status: PeopleSyncStatus) => void;
  onSync?: (sync: PeopleSyncState) => void;
  /** The records the API holds replaced the local ones (after a conflict). */
  onRemoteState?: (state: PeopleState) => void;
};

function isConflict(error: unknown): boolean {
  return (
    typeof error === "object" &&
    error !== null &&
    (error as { status?: unknown }).status === 409
  );
}

/**
 * Keeps one organization's People document in step with the API.
 *
 * The API stores a versioned document and refuses a write based on a stale
 * version. Saves are serialized and coalesced (only the latest state is worth
 * sending), a conflict reloads the other manager's version instead of
 * overwriting it, and nothing is ever written to browser storage.
 */
export class PeopleSync {
  private version = 0;
  private pending: PeopleState | null = null;
  private running: Promise<void> | null = null;

  constructor(
    private readonly api: PeopleApi,
    private readonly hooks: PeopleSyncHooks,
  ) {}

  private notifySync(sync: PeopleSyncState): void {
    this.hooks.onSync?.(sync);
    this.hooks.onStatus?.(sync.state);
  }

  /**
   * Load the records. When the API holds none, start from the standard KPI
   * categories and save that so the organization has a document from here on.
   */
  async load(): Promise<PeopleState> {
    const stored = await this.api.getPeopleDocument();
    if (stored.state !== null) {
      if (!isPeopleState(stored.state)) {
        throw new Error("the stored people records are not readable");
      }
      this.version = stored.version;
      return stored.state;
    }
    const initial = createInitialPeopleState();
    try {
      const saved = await this.api.putPeopleDocument({
        version: 0,
        state: initial as unknown as Record<string, unknown>,
      });
      this.version = saved.version;
      return initial;
    } catch (error) {
      if (!isConflict(error)) throw error;
      // Another manager created it between our read and write: use theirs.
      return this.reload();
    }
  }

  /** Queue the latest state for saving. Earlier unsent states are dropped. */
  save(state: PeopleState): void {
    this.pending = state;
    this.notifySync({ state: "saving", pendingState: state });
    this.running ??= this.drain().finally(() => {
      this.running = null;
    });
  }

  /** Resolves when everything queued so far has been sent (tests, unload). */
  async flush(): Promise<void> {
    await this.running;
  }

  private async reload(): Promise<PeopleState> {
    const stored = await this.api.getPeopleDocument();
    if (stored.state === null || !isPeopleState(stored.state)) {
      throw new Error("the stored people records are not readable");
    }
    this.version = stored.version;
    return stored.state;
  }

  private async drain(): Promise<void> {
    while (this.pending) {
      const state = this.pending;
      this.pending = null;
      try {
        const saved = await this.api.putPeopleDocument({
          version: this.version,
          state: state as unknown as Record<string, unknown>,
        });
        this.version = saved.version;
        if (!this.pending) this.notifySync({ state: "saved" });
      } catch (error) {
        if (isConflict(error)) {
          // A 409 conflict indicates remote version has advanced past local state.
          // Discard local mutations based on the stale version and reload the
          // authoritative remote state to replace local state.
          this.pending = null;
          try {
            const reloaded = await this.reload();
            this.hooks.onRemoteState?.(reloaded);
            this.notifySync({ state: "conflict", reloadedState: reloaded });
            // If a new save was queued during reload, continue draining with new version
            if (this.pending) continue;
          } catch (reloadError) {
            const message =
              reloadError instanceof Error
                ? reloadError.message
                : String(reloadError);
            this.notifySync({ state: "error", message });
          }
          return;
        }
        const message = error instanceof Error ? error.message : String(error);
        this.notifySync({ state: "error", message });
        // Keep going only if a newer state arrived while this one failed.
        if (!this.pending) return;
        this.notifySync({ state: "saving", pendingState: this.pending });
      }
    }
  }
}
