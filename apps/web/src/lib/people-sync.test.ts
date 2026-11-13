import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { createInitialPeopleState, type PeopleState } from "@falak/people";
import {
  type PeopleApi,
  type PeopleStoreState,
  PeopleSync,
  type PeopleSyncState,
  type PeopleSyncStatus,
} from "./people-sync";

class FakeApi implements PeopleApi {
  version = 0;
  state: unknown = null;
  puts: Array<{ version: number; state: unknown }> = [];
  failNext: unknown = null;
  gets = 0;

  async getPeopleDocument() {
    this.gets += 1;
    return { version: this.version, state: this.state };
  }

  async putPeopleDocument(input: {
    version: number;
    state: Record<string, unknown>;
  }) {
    this.puts.push(input);
    if (this.failNext) {
      const error = this.failNext;
      this.failNext = null;
      throw error;
    }
    if (input.version !== this.version) {
      throw Object.assign(new Error("conflict"), { status: 409 });
    }
    this.version += 1;
    this.state = input.state;
    return { version: this.version };
  }
}

function setup(api = new FakeApi()) {
  const statuses: PeopleSyncStatus[] = [];
  const syncStates: PeopleSyncState[] = [];
  const remote: PeopleState[] = [];
  const sync = new PeopleSync(api, {
    onStatus: (status) => statuses.push(status),
    onSync: (state) => syncStates.push(state),
    onRemoteState: (state) => remote.push(state),
  });
  return { api, sync, statuses, syncStates, remote };
}

const withEmployee = (name: string): PeopleState => ({
  ...createInitialPeopleState(),
  employees: [
    {
      id: `emp-${name}`,
      name,
      nameFa: "",
      position: "",
      positionFa: "",
      level: 1,
      baseWageToman: 0,
      allowances: {
        food: 0,
        housing: 0,
        seniority: 0,
        overtime: 0,
        night: 0,
        holiday: 0,
        child: 0,
        marriage: 0,
      },
      deductions: { insurance: 0, other: 0 },
      active: true,
    },
  ],
});

describe("people sync", () => {
  it("starts an organization without records from the standard categories and saves them", async () => {
    const { api, sync } = setup();
    const state = await sync.load();
    assert.equal(state.employees.length, 0);
    assert.ok(state.categories.length > 0);
    assert.equal(api.puts.length, 1);
    assert.equal(api.puts[0]?.version, 0);
    assert.equal(api.version, 1);
  });

  it("refuses a stored document it cannot read", async () => {
    const api = new FakeApi();
    api.version = 1;
    api.state = { schemaVersion: 99 };
    await assert.rejects(setup(api).sync.load());
  });

  it("uses the other manager's document when both create it at once", async () => {
    const api = new FakeApi();
    let first = true;
    const original = api.getPeopleDocument.bind(api);
    api.getPeopleDocument = async () => {
      const result = await original();
      if (first) {
        first = false;
        // The other manager saves right after our empty read.
        api.version = 1;
        api.state = withEmployee("other");
      }
      return result;
    };
    const { sync } = setup(api);
    const state = await sync.load();
    assert.equal(state.employees[0]?.name, "other");
  });

  it("saves with the version it read and advances it", async () => {
    const { api, sync, statuses } = setup();
    await sync.load();
    sync.save(withEmployee("a"));
    await sync.flush();
    sync.save(withEmployee("b"));
    await sync.flush();
    assert.deepEqual(
      api.puts.map((put) => put.version),
      [0, 1, 2],
    );
    assert.equal(statuses.at(-1), "saved");
  });

  it("coalesces edits made while a save is in flight into the latest state", async () => {
    const { api, sync } = setup();
    await sync.load();
    api.puts.length = 0;
    sync.save(withEmployee("one"));
    sync.save(withEmployee("two"));
    sync.save(withEmployee("three"));
    await sync.flush();
    assert.deepEqual(
      api.puts.map((put) => (put.state as PeopleState).employees[0]?.name),
      ["one", "three"],
    );
    assert.equal((api.state as PeopleState).employees[0]?.name, "three");
  });

  it("reloads the other manager's version on a conflict instead of overwriting it", async () => {
    const { api, sync, statuses, remote } = setup();
    await sync.load();
    // Someone else saves, moving the version on.
    api.version = 5;
    api.state = withEmployee("theirs");
    sync.save(withEmployee("mine"));
    await sync.flush();
    assert.equal(remote.length, 1);
    assert.equal(remote[0]?.employees[0]?.name, "theirs");
    assert.equal(statuses.at(-1), "conflict");
    assert.equal((api.state as PeopleState).employees[0]?.name, "theirs");
    // The next edit is based on the reloaded version and goes through.
    sync.save(withEmployee("mine-again"));
    await sync.flush();
    assert.equal((api.state as PeopleState).employees[0]?.name, "mine-again");
    assert.equal(api.version, 6);
  });

  it("reports a failed save and recovers on the next edit", async () => {
    const { api, sync, statuses } = setup();
    await sync.load();
    api.failNext = Object.assign(new Error("down"), { status: 503 });
    sync.save(withEmployee("a"));
    await sync.flush();
    assert.equal(statuses.at(-1), "error");
    sync.save(withEmployee("b"));
    await sync.flush();
    assert.equal(statuses.at(-1), "saved");
    assert.equal((api.state as PeopleState).employees[0]?.name, "b");
  });

  it("emits rich discriminated sync states via onSync for saves", async () => {
    const { sync, syncStates } = setup();
    await sync.load();
    const stateA = withEmployee("alice");
    sync.save(stateA);
    assert.deepEqual(syncStates.at(-1), {
      state: "saving",
      pendingState: stateA,
    });
    await sync.flush();
    assert.deepEqual(syncStates.at(-1), { state: "saved" });
  });

  it("emits conflict sync state with reloadedState via onSync and allows subsequent saves to succeed", async () => {
    const { api, sync, syncStates } = setup();
    await sync.load();
    api.version = 5;
    const remoteDoc = withEmployee("remote-manager");
    api.state = remoteDoc;

    sync.save(withEmployee("local-draft"));
    await sync.flush();

    const last = syncStates.at(-1);
    assert.equal(last?.state, "conflict");
    if (last?.state === "conflict") {
      assert.equal(last.reloadedState.employees[0]?.name, "remote-manager");
    }

    // Subsequent save uses the new version and succeeds
    sync.save(withEmployee("local-draft-updated"));
    await sync.flush();
    assert.equal(syncStates.at(-1)?.state, "saved");
    assert.equal(api.version, 6);
    assert.equal(
      (api.state as PeopleState).employees[0]?.name,
      "local-draft-updated",
    );
  });

  it("drains save queued during conflict reload using the new version", async () => {
    const api = new FakeApi();
    let syncInstance: PeopleSync;
    const syncStates: PeopleSyncState[] = [];
    let isReloading = false;
    const originalGet = api.getPeopleDocument.bind(api);
    api.getPeopleDocument = async () => {
      const result = await originalGet();
      if (isReloading) {
        // User makes an edit while reload is in-flight
        syncInstance.save(withEmployee("queued-while-reloading"));
      }
      return result;
    };

    syncInstance = new PeopleSync(api, {
      onSync: (state) => syncStates.push(state),
    });

    await syncInstance.load();
    api.version = 5;
    api.state = withEmployee("remote-manager");
    isReloading = true;

    syncInstance.save(withEmployee("stale-draft"));
    await syncInstance.flush();

    assert.equal(
      (api.state as PeopleState).employees[0]?.name,
      "queued-while-reloading",
    );
    assert.equal(api.version, 6);
    assert.equal(syncStates.at(-1)?.state, "saved");
  });

  it("drains save queued in onRemoteState hook after conflict using the new version", async () => {
    const api = new FakeApi();
    let syncInstance: PeopleSync;
    const syncStates: PeopleSyncState[] = [];
    syncInstance = new PeopleSync(api, {
      onRemoteState: () => {
        syncInstance.save(withEmployee("queued-in-remote-hook"));
      },
      onSync: (state) => syncStates.push(state),
    });

    await syncInstance.load();
    api.version = 5;
    api.state = withEmployee("remote-manager");

    syncInstance.save(withEmployee("stale-draft"));
    await syncInstance.flush();

    assert.equal(
      (api.state as PeopleState).employees[0]?.name,
      "queued-in-remote-hook",
    );
    assert.equal(api.version, 6);
    assert.equal(syncStates.at(-1)?.state, "saved");
  });

  it("emits error sync state with message via onSync", async () => {
    const { api, sync, syncStates } = setup();
    await sync.load();
    api.failNext = new Error("network partition");

    sync.save(withEmployee("draft"));
    await sync.flush();

    const last = syncStates.at(-1);
    assert.equal(last?.state, "error");
    if (last?.state === "error") {
      assert.equal(last.message, "network partition");
    }
  });

  it("discriminates PeopleStoreState exhaustively by status", () => {
    const unauthorized: PeopleStoreState = { status: "unauthorized" };
    const loading: PeopleStoreState = { status: "loading" };
    let retried = false;
    const failed: PeopleStoreState = {
      status: "load_failed",
      error: new Error("boom"),
      retry: () => {
        retried = true;
      },
    };
    const readyState: PeopleStoreState = {
      status: "ready",
      data: createInitialPeopleState(),
      sync: { state: "idle" },
    };

    function describeState(s: PeopleStoreState): string {
      switch (s.status) {
        case "unauthorized":
          return "unauthorized";
        case "loading":
          return "loading";
        case "load_failed":
          s.retry();
          return `failed: ${s.error instanceof Error ? s.error.message : ""}`;
        case "ready":
          return `ready: ${s.data.categories.length} categories, sync: ${s.sync.state}`;
      }
    }

    assert.equal(describeState(unauthorized), "unauthorized");
    assert.equal(describeState(loading), "loading");
    assert.equal(describeState(failed), "failed: boom");
    assert.equal(retried, true);
    assert.match(
      describeState(readyState),
      /^ready: \d+ categories, sync: idle$/,
    );
  });
});
