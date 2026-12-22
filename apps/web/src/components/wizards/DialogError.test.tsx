import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { afterEach, describe, it } from "node:test";
import { OpsApiError } from "@falak/core";
import { ProgressiveDialog } from "@manovaspace/ui";
import { waitFor } from "@testing-library/react";
import { useState } from "react";
import { messages } from "../../lib/i18n";
import {
  cleanup,
  fireEvent,
  renderWithProviders,
  screen,
  within,
} from "../../test/render";
import { useSubmitState } from "./WizardComponents";

function SubmitDialogHarness({
  onAttempt,
}: {
  onAttempt: () => Promise<void>;
}) {
  const submitState = useSubmitState();
  const [stepIndex, setStepIndex] = useState(2);

  const runSubmit = () => {
    void submitState.run(onAttempt);
  };

  return (
    <ProgressiveDialog
      open
      onClose={() => {}}
      title="آزمایش خطا"
      steps={[
        { id: "source", label: "مبدا" },
        { id: "details", label: "جزئیات" },
        { id: "review", label: "بازبینی" },
      ]}
      stepIndex={stepIndex}
      onBack={() => {
        if (submitState.storageMismatch) submitState.reset();
        setStepIndex((idx) => Math.max(0, idx - 1));
      }}
      primaryAction={{
        label: messages.fa.submit,
        onClick: runSubmit,
        pending: submitState.pending,
      }}
      error={submitState.error}
      errorAction={{
        label: messages.fa.retry,
        onClick: runSubmit,
        pending: submitState.pending,
      }}
      labels={{
        close: messages.fa.close,
        back: submitState.storageMismatch
          ? messages.fa.changeDestination
          : messages.fa.back,
        steps: messages.fa.wizardSteps,
      }}
    >
      <div data-testid="step-content">مرحله {stepIndex}</div>
    </ProgressiveDialog>
  );
}

describe("Dialog footer errors (useSubmitState + ProgressiveDialog)", () => {
  afterEach(() => cleanup());

  it("shows failed submit errors in the dialog footer and retries without displacing step content", async () => {
    let attempts = 0;
    renderWithProviders(
      <SubmitDialogHarness
        onAttempt={async () => {
          attempts += 1;
          if (attempts === 1) {
            throw new OpsApiError("Server error", 500, "req-1");
          }
        }}
      />,
    );

    const dialog = screen.getByRole("dialog");
    const stepContent = screen.getByTestId("step-content");
    assert.ok(dialog.contains(stepContent));

    fireEvent.click(
      within(dialog).getByRole("button", { name: messages.fa.submit }),
    );

    await waitFor(() => {
      const alert = within(dialog).getByRole("alert");
      assert.ok(within(alert).getByText(messages.fa.actionFailedFallback));
      assert.equal(stepContent.contains(alert), false);
    });

    const retryButton = within(dialog).getByRole("button", {
      name: messages.fa.retry,
    });
    fireEvent.click(retryButton);

    await waitFor(() => {
      assert.equal(within(dialog).queryByRole("alert"), null);
    });
    assert.equal(attempts, 2);
  });

  it("offers changeDestination on storage_mismatch and resets the error when going back", async () => {
    renderWithProviders(
      <SubmitDialogHarness
        onAttempt={async () => {
          throw new OpsApiError(
            "Storage mismatch",
            422,
            "req-2",
            "storage_mismatch",
          );
        }}
      />,
    );

    const dialog = screen.getByRole("dialog");
    fireEvent.click(
      within(dialog).getByRole("button", { name: messages.fa.submit }),
    );

    await waitFor(() => {
      const alert = within(dialog).getByRole("alert");
      assert.ok(within(alert).getByText(messages.fa.storageMismatch));
    });

    const changeDestButton = within(dialog).getByRole("button", {
      name: messages.fa.changeDestination,
    });
    fireEvent.click(changeDestButton);

    await waitFor(() => {
      assert.equal(within(dialog).queryByRole("alert"), null);
    });
    assert.equal(screen.getByTestId("step-content").textContent, "مرحله 1");
    assert.equal(
      within(dialog).queryByRole("button", {
        name: messages.fa.changeDestination,
      }),
      null,
    );
    assert.ok(within(dialog).getByRole("button", { name: messages.fa.back }));
  });
});

/**
 * No `check:arch` or `check:ui` rule verifies that the three feature wizards
 * (`MovementWizard`, `AdjustWizard`, `TransactionWizard`) wire `useSubmitState()`
 * into `ProgressiveDialog` footer `error` / `errorAction`, so keep that
 * cross-wizard wiring check here in one place.
 */
describe("Wizard footer error wiring", () => {
  const read = (...segments: string[]) =>
    fs.readFileSync(path.resolve(__dirname, ...segments), "utf-8");

  const WIZARDS = [
    "../../features/inventory/wizards/MovementWizard.tsx",
    "../../features/inventory/wizards/AdjustWizard.tsx",
    "../../features/finance/transactions/TransactionWizard.tsx",
  ] as const;

  it("hands the message and retry to the dialog footer across all wizards", () => {
    for (const file of WIZARDS) {
      const wizard = read(`./${file}`);
      assert.ok(
        wizard.includes("error={submitState.error}"),
        `${file} must pass the submit error to ProgressiveDialog`,
      );
      assert.ok(
        wizard.includes("errorAction={{"),
        `${file} must pass a footer retry through ProgressiveDialog`,
      );
      assert.ok(
        wizard.includes('label: t("retry")') &&
          wizard.includes("pending: submitState.pending"),
        `${file} must offer the localized retry while the submit is settled`,
      );
    }
  });

  it("offers changeDestination only on MovementWizard, not AdjustWizard", () => {
    const movement = read(
      "../../features/inventory/wizards/MovementWizard.tsx",
    );
    assert.ok(movement.includes('t("changeDestination")'));
    assert.ok(movement.includes("submitState.storageMismatch"));
    assert.ok(
      movement.includes("submitState.reset()") && movement.includes("goBack()"),
    );

    const adjust = read("../../features/inventory/wizards/AdjustWizard.tsx");
    assert.equal(adjust.includes("changeDestination"), false);
  });
});
