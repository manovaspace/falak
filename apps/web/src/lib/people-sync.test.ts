import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { createInitialPeopleState, type PeopleState } from "@falak/people";
import {
  type PeopleApi,
  PeopleSync,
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
  const remote: PeopleState[] = [];
  const sync = new PeopleSync(api, {
    onStatus: (status) => statuses.push(status),
    onRemoteState: (state) => remote.push(state),
  });
  return { api, sync, statuses, remote };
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

  it("imports records an older build kept in the browser", async () => {
    const { api, sync } = setup();
    const legacy = withEmployee("legacy");
    const state = await sync.load(legacy);
    assert.equal(state.employees[0]?.name, "legacy");
    assert.equal((api.state as PeopleState).employees[0]?.name, "legacy");
  });

  it("does not import legacy records over an existing document", async () => {
    const api = new FakeApi();
    api.version = 3;
    api.state = withEmployee("server");
    const { sync } = setup(api);
    const state = await sync.load(withEmployee("legacy"));
    assert.equal(state.employees[0]?.name, "server");
    assert.equal(api.puts.length, 0);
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
});
