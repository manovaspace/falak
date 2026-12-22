import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type {
  DiscrepancySummary,
  MemberInvite,
} from "@falak/core/api/generated";
import {
  type AttentionKind,
  type AttentionScope,
  attentionLoadFailed,
  buildAttentionEntries,
  discrepancyCount,
  kindsInScope,
  pendingInviteCount,
  visibleAttentionEntries,
} from "./attention";

function invite(status: string, id = status): MemberInvite {
  return { id, status } as MemberInvite;
}

/** Every kind counts 1, so a row shows exactly when its gate passes. */
const ALL_ONE: Partial<Record<AttentionKind, number>> = {
  discrepancies: 1,
  unreconciledAccounts: 1,
  unclosedDayCloses: 1,
  unpaidTransactions: 1,
  outOfStock: 1,
  lowStock: 1,
  pendingInvites: 1,
};

/** Keys of the rows a caller sees on a scope, with every count above zero. */
function rowKeys(
  scope: AttentionScope,
  permissions: readonly string[],
  modules: readonly string[],
): string[] {
  return buildAttentionEntries({
    scope,
    can: (permission) => permissions.includes(permission),
    modules: new Set(modules),
    counts: ALL_ONE,
  }).map((entry) => entry.key);
}

const ALL_MODULES = ["inventory", "finance", "sales", "people"];

// Permission sets from the role table in AGENTS.md, reduced to the keys the strip reads.
const OWNER = [
  "discrepancies.read",
  "finance.accounts.read",
  "finance.accounts.reconcile",
  "finance.entries.read",
  "sales.day_close.read",
  "inventory.balance.read",
  "iam.assignments.manage",
];
const ACCOUNTANT = [
  "discrepancies.read",
  "finance.accounts.read",
  "finance.accounts.reconcile",
  "finance.entries.read",
  "sales.day_close.read",
];
const CASHIER = ["sales.day_close.read"];
const SUPERVISOR = ["discrepancies.read", "inventory.balance.read"];
const STAFF: string[] = [];

describe("attention rows by permission and module on /", () => {
  const cases: [
    string,
    readonly string[],
    readonly string[],
    AttentionKind[],
  ][] = [
    ["owner", OWNER, ALL_MODULES, allKinds()],
    [
      "accountant",
      ACCOUNTANT,
      ALL_MODULES,
      [
        "discrepancies",
        "unreconciledAccounts",
        "unclosedDayCloses",
        "unpaidTransactions",
      ],
    ],
    ["cashier", CASHIER, ["sales"], ["unclosedDayCloses"]],
    [
      "supervisor",
      SUPERVISOR,
      ALL_MODULES,
      ["discrepancies", "outOfStock", "lowStock"],
    ],
    ["staff", STAFF, ALL_MODULES, []],
  ];
  for (const [name, permissions, modules, expected] of cases) {
    it(`${name} sees only its permitted rows`, () => {
      assert.deepEqual(rowKeys("workspace", permissions, modules), expected);
    });
  }

  it("hides a finance row when the finance module is off", () => {
    assert.deepEqual(
      rowKeys("workspace", OWNER, ["inventory", "sales", "people"]),
      [
        "discrepancies",
        "unclosedDayCloses",
        "outOfStock",
        "lowStock",
        "pendingInvites",
      ],
    );
  });

  it("hides the sales row when the sales module is off, even for the cashier", () => {
    assert.deepEqual(rowKeys("workspace", CASHIER, ["finance"]), []);
  });

  it("hides the inventory rows when the inventory module is off", () => {
    assert.deepEqual(
      rowKeys("workspace", SUPERVISOR, ["finance", "sales", "people"]),
      ["discrepancies"],
    );
  });

  it("shows pending invitations on / for a caller with invite rights", () => {
    assert.deepEqual(rowKeys("workspace", ["iam.assignments.manage"], []), [
      "pendingInvites",
    ]);
  });

  it("accepts any one invite permission, as the invite list endpoint does", () => {
    assert.deepEqual(rowKeys("workspace", ["iam.roles.read"], []), [
      "pendingInvites",
    ]);
  });
});

describe("attention rows on module homes", () => {
  it("shows only the finance rows on /finance", () => {
    assert.deepEqual(rowKeys("finance", OWNER, ALL_MODULES), [
      "discrepancies",
      "unreconciledAccounts",
      "unpaidTransactions",
    ]);
  });

  it("shows the stock rows and discrepancies on /inventory", () => {
    assert.deepEqual(rowKeys("inventory", OWNER, ALL_MODULES), [
      "discrepancies",
      "outOfStock",
      "lowStock",
    ]);
  });

  it("shows invitations without discrepancies on /people", () => {
    assert.deepEqual(rowKeys("people", OWNER, ALL_MODULES), ["pendingInvites"]);
  });

  it("shows discrepancies on /assets", () => {
    assert.deepEqual(rowKeys("assets", OWNER, ALL_MODULES), ["discrepancies"]);
  });

  it("shows the day closes and discrepancies on /sales", () => {
    assert.deepEqual(rowKeys("sales", ACCOUNTANT, ALL_MODULES), [
      "discrepancies",
      "unclosedDayCloses",
    ]);
  });

  it("hides a module's rows when that module is off", () => {
    assert.deepEqual(rowKeys("finance", OWNER, ["inventory"]), [
      "discrepancies",
    ]);
  });

  it("requests no summary for a kind the caller may not see", () => {
    assert.deepEqual(
      kindsInScope(
        "finance",
        (permission) => permission === "discrepancies.read",
        new Set(ALL_MODULES),
      ),
      ["discrepancies"],
    );
  });
});

describe("attention links", () => {
  it("links the combined discrepancies row to the open list on /", () => {
    const [row] = buildAttentionEntries({
      scope: "workspace",
      can: () => true,
      modules: new Set(["finance"]),
      counts: { discrepancies: 4 },
    }).filter((entry) => entry.key === "discrepancies");
    assert.deepEqual(row, {
      key: "discrepancies",
      labelKey: "openDiscrepancies",
      count: 4,
      href: "/discrepancies?status=open",
    });
  });

  it("filters the discrepancies row by module on a module home", () => {
    const [row] = buildAttentionEntries({
      scope: "finance",
      can: () => true,
      modules: new Set(["finance"]),
      counts: { discrepancies: 2 },
    }).filter((entry) => entry.key === "discrepancies");
    assert.equal(row?.href, "/discrepancies?status=open&module=finance");
  });

  it("links each row to the list it counts", () => {
    const hrefs = Object.fromEntries(
      buildAttentionEntries({
        scope: "workspace",
        can: () => true,
        modules: new Set(["inventory", "finance", "sales", "people"]),
        counts: ALL_ONE,
      }).map((entry) => [entry.key, entry.href]),
    );
    assert.deepEqual(hrefs, {
      discrepancies: "/discrepancies?status=open",
      unreconciledAccounts: "/finance/accounts?staleDays=7",
      unclosedDayCloses: "/sales/day-closes?status=open",
      unpaidTransactions: "/finance/transactions?status=unpaid",
      outOfStock: "/inventory/items?filter=out",
      lowStock: "/inventory/items?filter=low",
      pendingInvites: "/org/members",
    });
  });
});

describe("attention counts", () => {
  it("drops rows whose count is zero", () => {
    const rows = visibleAttentionEntries(
      buildAttentionEntries({
        scope: "workspace",
        can: () => true,
        modules: new Set(["inventory", "finance", "sales", "people"]),
        counts: { lowStock: 3 },
      }),
    );
    assert.deepEqual(
      rows.map((row) => [row.key, row.count]),
      [["lowStock", 3]],
    );
  });

  it("uses the combined total on / and the module count on a module home", () => {
    const summary = {
      total_open: 7,
      overdue_count: 1,
      by_module: [
        { module: "finance", open_count: 4 },
        { module: "inventory", open_count: 3 },
      ],
      by_site: [],
    } as DiscrepancySummary;
    assert.equal(discrepancyCount(summary, "workspace"), 7);
    assert.equal(discrepancyCount(summary, "finance"), 4);
    assert.equal(discrepancyCount(summary, "sales"), 0);
    assert.equal(discrepancyCount(undefined, "workspace"), 0);
  });

  it("counts open and expired invitations, not accepted or revoked ones", () => {
    assert.equal(
      pendingInviteCount([
        invite("pending", "a"),
        invite("expired", "b"),
        invite("accepted", "c"),
        invite("revoked", "d"),
      ]),
      2,
    );
  });

  it("counts zero while the invitations are not loaded", () => {
    assert.equal(pendingInviteCount(undefined), 0);
  });
});

describe("attention load failures", () => {
  it("reports a failure only for a summary the caller is shown", () => {
    assert.equal(
      attentionLoadFailed(["unpaidTransactions"], { discrepancies: true }),
      false,
    );
    assert.equal(
      attentionLoadFailed(["discrepancies", "lowStock"], { lowStock: true }),
      true,
    );
  });

  it("reports no failure when nothing errored", () => {
    assert.equal(attentionLoadFailed(["discrepancies"], {}), false);
  });
});

function allKinds(): AttentionKind[] {
  return [
    "discrepancies",
    "unreconciledAccounts",
    "unclosedDayCloses",
    "unpaidTransactions",
    "outOfStock",
    "lowStock",
    "pendingInvites",
  ];
}
