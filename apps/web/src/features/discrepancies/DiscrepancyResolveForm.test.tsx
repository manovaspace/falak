import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { OpsApiError } from "@falak/core/api/client";
import type { DiscrepancyKind } from "@falak/core/api/generated";
import { messages } from "../../lib/i18n";
import {
  cleanup,
  fireEvent,
  renderWithNavigation,
  resetTestSession,
  screen,
  seedTestSession,
} from "../../test/render";
import type { DiscrepancyRecord } from "./api/types";
import {
  DiscrepancyResolutionSummary,
  DiscrepancyResolveForm,
} from "./DiscrepancyResolveForm";
import type { ResolutionChoice } from "./model/resolve-form";

const SAVED: DiscrepancyRecord = {
  id: "33333333-3333-4333-8333-333333333333",
  org_id: "org-1",
  site_id: null,
  kind: "price_variance",
  status: "dismissed",
  expected: "100",
  actual: "80",
  difference: "20",
  unit: "toman",
  detected_at: "2026-11-01T10:00:00Z",
  assigned_role: "accountant",
  assignee_subject: null,
  due_on: null,
  resolution_kind: "dismissed",
  resolution_note: "خارج از دسترس",
  resolved_by_subject: "user-9",
  resolved_at: "2026-11-02T10:00:00Z",
  source_refs: [],
  resulting_refs: [],
  allowed_actions: [],
  created_at: "2026-11-01T10:00:00Z",
  updated_at: "2026-11-02T10:00:00Z",
};

/** The label element of the note field, found through its control. */
function noteLabel(container: HTMLElement): Element | null {
  const textarea = container.querySelector("textarea");
  if (!textarea) return null;
  return container.querySelector(`label[for="${textarea.id}"]`);
}

function renderForm(
  kind: DiscrepancyKind,
  onSubmit: (choice: ResolutionChoice, note: string) => void = () => {},
) {
  return renderWithNavigation(
    <DiscrepancyResolveForm
      formId="test-resolve-form"
      kind={kind}
      pending={false}
      serverError={null}
      onSubmit={onSubmit}
    />,
    { pathname: "/finance/discrepancies" },
  );
}

function choose(label: string) {
  fireEvent.click(screen.getByRole("button", { name: label }));
}

describe("discrepancy resolve form", () => {
  afterEach(() => {
    cleanup();
    resetTestSession();
  });

  it("marks the note required for written off and dismissed on any kind", () => {
    seedTestSession(["discrepancies.resolve"]);
    for (const kind of ["cash_over_short", "quantity_short"] as const) {
      const written = renderForm(kind);
      choose(messages.fa.discrepancyResolutionWrittenOff);
      assert.ok(noteLabel(written.container)?.textContent?.includes("*"));
      cleanup();

      const dismissed = renderForm(kind);
      choose(messages.fa.discrepancyResolutionDismissed);
      assert.ok(noteLabel(dismissed.container)?.textContent?.includes("*"));
      cleanup();
    }
  });

  it("marks explained as required only on the variance kinds", () => {
    seedTestSession(["discrepancies.resolve"]);
    const variance: DiscrepancyKind[] = [
      "quantity_short",
      "quantity_over",
      "price_variance",
    ];
    for (const kind of variance) {
      const { container } = renderForm(kind);
      choose(messages.fa.discrepancyResolutionExplained);
      assert.ok(noteLabel(container)?.textContent?.includes("*"), kind);
      cleanup();
    }

    const other = renderForm("cash_over_short");
    choose(messages.fa.discrepancyResolutionExplained);
    assert.equal(noteLabel(other.container)?.textContent?.includes("*"), false);
    cleanup();
  });

  it("keeps the note optional for corrected", () => {
    seedTestSession(["discrepancies.resolve"]);
    const { container } = renderForm("price_variance");
    choose(messages.fa.discrepancyResolutionCorrected);
    assert.equal(noteLabel(container)?.textContent?.includes("*"), false);
  });

  it("shows the blank-note error inline and does not submit", () => {
    seedTestSession(["discrepancies.resolve"]);
    const calls: string[] = [];
    const { container } = renderForm("quantity_over", (choice) =>
      calls.push(choice),
    );
    choose(messages.fa.discrepancyResolutionWrittenOff);
    fireEvent.change(container.querySelector("textarea") as HTMLElement, {
      target: { value: "   " },
    });
    fireEvent.submit(container.querySelector("form") as HTMLElement);

    assert.ok(screen.getByText(messages.fa.discrepancyNoteRequired));
    assert.deepEqual(calls, []);
    // The choice and the note stay as the user left them.
    assert.equal(
      (container.querySelector("textarea") as HTMLTextAreaElement).value,
      "   ",
    );
  });

  it("asks for a choice before anything is sent", () => {
    seedTestSession(["discrepancies.resolve"]);
    const calls: string[] = [];
    const { container } = renderForm("cash_over_short", (choice) =>
      calls.push(choice),
    );
    fireEvent.submit(container.querySelector("form") as HTMLElement);
    assert.ok(screen.getByText(messages.fa.discrepancyChoiceRequired));
    assert.deepEqual(calls, []);
  });

  it("submits the trimmed note once the form is valid", () => {
    seedTestSession(["discrepancies.resolve"]);
    const calls: Array<[ResolutionChoice, string]> = [];
    const { container } = renderForm("quantity_short", (choice, note) =>
      calls.push([choice, note]),
    );
    choose(messages.fa.discrepancyResolutionExplained);
    fireEvent.change(container.querySelector("textarea") as HTMLElement, {
      target: { value: "  تایید شد  " },
    });
    fireEvent.submit(container.querySelector("form") as HTMLElement);
    assert.deepEqual(calls, [["explained", "  تایید شد  "]]);
  });

  it("shows the saved outcome of a final record without a form", () => {
    seedTestSession(["discrepancies.resolve"]);
    const { container } = renderWithNavigation(
      <DiscrepancyResolutionSummary record={SAVED} />,
      { pathname: "/finance/discrepancies", locale: "en" },
    );
    assert.ok(screen.getByText(messages.en.discrepancyResolutionDismissed));
    assert.ok(screen.getByText("خارج از دسترس"));
    assert.equal(container.querySelector("textarea"), null);
    assert.equal(container.querySelector("form"), null);
  });

  it("renders localized copy when the server refuses a resolution with 409", () => {
    seedTestSession(["discrepancies.resolve"]);
    renderWithNavigation(
      <DiscrepancyResolveForm
        formId="test-resolve-form"
        kind="quantity_short"
        pending={false}
        serverError={
          new OpsApiError(
            "refused",
            409,
            undefined,
            "discrepancy_resolution_refused",
          )
        }
        onSubmit={() => {}}
      />,
      { pathname: "/finance/discrepancies", locale: "en" },
    );
    assert.ok(screen.getByText(messages.en.discrepancyResolutionRefused));
  });
});
