import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { OpsApiError } from "@falak/core/api/client";
import type { DiscrepancyKind } from "@falak/core/api/generated";
import { messages } from "../../../lib/i18n/messages";
import { discrepancyKinds } from "./kinds";
import {
  discrepancyErrorKey,
  isNoteRequired,
  normalizeNote,
  type ResolutionChoice,
  resolutionChoiceLabelKeys,
  resolutionChoices,
  toRequest,
  validateResolveForm,
} from "./resolve-form";

const VARIANCE: readonly DiscrepancyKind[] = [
  "quantity_short",
  "quantity_over",
  "price_variance",
];
const OTHER: readonly DiscrepancyKind[] = discrepancyKinds.filter(
  (kind) => !VARIANCE.includes(kind),
);

describe("resolution choices", () => {
  it("lists the four choices in the UI order", () => {
    assert.deepEqual(resolutionChoices, [
      "corrected",
      "explained",
      "written_off",
      "dismissed",
    ]);
  });

  it("gives every choice a label key", () => {
    assert.deepEqual(Object.keys(resolutionChoiceLabelKeys), [
      "corrected",
      "explained",
      "written_off",
      "dismissed",
    ]);
  });
});

describe("isNoteRequired", () => {
  it("requires a note for written off and dismissed on every kind", () => {
    for (const kind of discrepancyKinds) {
      assert.equal(
        isNoteRequired("written_off", kind),
        true,
        `written_off ${kind}`,
      );
      assert.equal(
        isNoteRequired("dismissed", kind),
        true,
        `dismissed ${kind}`,
      );
    }
  });

  it("requires a note for explained only on the variance kinds", () => {
    for (const kind of VARIANCE) {
      assert.equal(
        isNoteRequired("explained", kind),
        true,
        `explained ${kind}`,
      );
    }
    for (const kind of OTHER) {
      assert.equal(
        isNoteRequired("explained", kind),
        false,
        `explained ${kind}`,
      );
    }
  });

  it("keeps the note optional for corrected on every kind", () => {
    for (const kind of discrepancyKinds) {
      assert.equal(
        isNoteRequired("corrected", kind),
        false,
        `corrected ${kind}`,
      );
    }
  });
});

describe("normalizeNote", () => {
  it("trims, and maps empty or whitespace-only text to null", () => {
    assert.equal(normalizeNote("  كم شد  "), "كم شد");
    assert.equal(normalizeNote(""), null);
    assert.equal(normalizeNote("  \t\n "), null);
  });
});

describe("validateResolveForm", () => {
  it("asks for a choice before anything else", () => {
    assert.equal(
      validateResolveForm({ choice: null, kind: "cash_over_short", note: "" }),
      "discrepancyChoiceRequired",
    );
  });

  it("rejects a whitespace-only note where one is required", () => {
    for (const kind of VARIANCE) {
      assert.equal(
        validateResolveForm({ choice: "explained", kind, note: "   " }),
        "discrepancyNoteRequired",
        `explained ${kind}`,
      );
    }
    for (const kind of discrepancyKinds) {
      assert.equal(
        validateResolveForm({ choice: "written_off", kind, note: " " }),
        "discrepancyNoteRequired",
        `written_off ${kind}`,
      );
    }
  });

  it("accepts an empty note where none is required", () => {
    for (const kind of discrepancyKinds) {
      assert.equal(
        validateResolveForm({ choice: "corrected", kind, note: "" }),
        null,
        `corrected ${kind}`,
      );
    }
    for (const kind of OTHER) {
      assert.equal(
        validateResolveForm({ choice: "explained", kind, note: "" }),
        null,
        `explained ${kind}`,
      );
    }
  });

  it("accepts a note on a required choice", () => {
    assert.equal(
      validateResolveForm({
        choice: "dismissed",
        kind: "asset_count_difference",
        note: "duplicate row",
      }),
      null,
    );
  });
});

describe("toRequest", () => {
  const cases: Array<{
    choice: ResolutionChoice;
    kind: DiscrepancyKind;
    note: string;
    endpoint: "resolve" | "dismiss";
    body: unknown;
  }> = [
    {
      choice: "corrected",
      kind: "quantity_short",
      note: "  supplier sent the rest  ",
      endpoint: "resolve",
      body: {
        resolution_kind: "corrected",
        resolution_note: "supplier sent the rest",
      },
    },
    {
      choice: "corrected",
      kind: "cash_over_short",
      note: "",
      endpoint: "resolve",
      body: { resolution_kind: "corrected", resolution_note: null },
    },
    {
      choice: "explained",
      kind: "price_variance",
      note: " agreed with supplier ",
      endpoint: "resolve",
      body: {
        resolution_kind: "explained",
        resolution_note: "agreed with supplier",
      },
    },
    {
      choice: "explained",
      kind: "settlement_mismatch",
      note: "   ",
      endpoint: "resolve",
      body: { resolution_kind: "explained", resolution_note: null },
    },
    {
      choice: "written_off",
      kind: "cheque_bounced",
      note: " uncollectable ",
      endpoint: "resolve",
      body: {
        resolution_kind: "written_off",
        resolution_note: "uncollectable",
      },
    },
    {
      choice: "dismissed",
      kind: "unbilled_receive",
      note: "  bill arrived late  ",
      endpoint: "dismiss",
      body: { reason: "bill arrived late" },
    },
  ];

  for (const row of cases) {
    it(`sends ${row.choice} on ${row.kind} to ${row.endpoint}`, () => {
      const request = toRequest(row.choice, row.kind, row.note);
      assert.equal(request.endpoint, row.endpoint);
      assert.deepEqual(request.body, row.body);
    });
  }

  it("never sends dismissed to resolve", () => {
    for (const kind of discrepancyKinds) {
      assert.equal(toRequest("dismissed", kind, "reason").endpoint, "dismiss");
    }
  });

  it("uses the wire value written_off with an underscore", () => {
    assert.deepEqual(toRequest("written_off", "quantity_over", "gone").body, {
      resolution_kind: "written_off",
      resolution_note: "gone",
    });
  });

  it("throws instead of building a request that the form would refuse", () => {
    assert.throws(() => toRequest("explained", "quantity_short", "  "));
    assert.throws(() => toRequest("dismissed", "quantity_over", ""));
  });
});

describe("discrepancyErrorKey", () => {
  it("maps each discrepancy code to its copy", () => {
    const cases: Array<[string, string]> = [
      ["discrepancy_not_found", "discrepancyNotFound"],
      ["discrepancy_resolution_note_required", "discrepancyNoteRequired"],
      ["discrepancy_resolution_kind_required", "discrepancyChoiceRequired"],
      ["discrepancy_already_closed", "discrepancyAlreadyClosed"],
      ["discrepancy_invalid_kind", "discrepancyActionFailed"],
      ["discrepancy_invalid_resolution_kind", "discrepancyActionFailed"],
      ["discrepancy_resolution_refused", "discrepancyResolutionRefused"],
    ];
    for (const [code, key] of cases) {
      assert.equal(
        discrepancyErrorKey(
          new OpsApiError("english text", 400, undefined, code),
        ),
        key,
        code,
      );
    }
  });

  it("maps 404 and 409 without a code to their copy", () => {
    assert.equal(
      discrepancyErrorKey(new OpsApiError("x", 404)),
      "discrepancyNotFound",
    );
    assert.equal(
      discrepancyErrorKey(new OpsApiError("x", 409)),
      "discrepancyAlreadyClosed",
    );
  });

  it("falls back to the generic failure copy", () => {
    assert.equal(
      discrepancyErrorKey(new OpsApiError("x", 500)),
      "discrepancyActionFailed",
    );
    assert.equal(discrepancyErrorKey(undefined), "discrepancyActionFailed");
  });

  it("keeps the shared subscription copy", () => {
    assert.equal(
      discrepancyErrorKey(
        new OpsApiError("x", 403, undefined, "subscription_suspended"),
      ),
      "subscriptionSuspendedError",
    );
  });
});

describe("copy keys used by the form", () => {
  it("has Persian and English copy for every choice label and error", () => {
    const keys = [
      ...Object.values(resolutionChoiceLabelKeys),
      "discrepancyChoiceRequired",
      "discrepancyNoteRequired",
      "discrepancyNotFound",
      "discrepancyAlreadyClosed",
      "discrepancyActionFailed",
    ];
    for (const key of keys) {
      assert.equal(
        typeof (messages.fa as Record<string, string>)[key],
        "string",
        `fa.${key}`,
      );
      assert.equal(
        typeof (messages.en as Record<string, string>)[key],
        "string",
        `en.${key}`,
      );
    }
  });
});
