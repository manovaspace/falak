import { z } from "zod";
import type { MessageKey } from "../../../lib/i18n";
import {
  type DraftRow,
  exceedsBalance,
  type MovementKind,
  movementRules,
} from "../../../lib/movements/rules";
import type { ErrorCopy } from "../../../shared/errors";

export type MovementWizardFormValues = {
  source: string;
  selected: string[];
  drafts: Record<string, DraftRow[]>;
};

export type MovementWizardValidationContext = {
  kind: MovementKind;
  balance: (itemId: string, locationId: string) => number;
  reasonNeedsText: (reasonId: string) => boolean;
};

const draftRowSchema = z.object({
  quantity: z.string(),
  destination: z.string(),
  reason: z.string(),
  description: z.string(),
});

/** Initial form values for an empty MovementWizard. */
export function movementWizardFormDefaults(): MovementWizardFormValues {
  return {
    source: "",
    selected: [],
    drafts: {},
  };
}

/**
 * Zod schema for MovementWizard. Enforces source, selection, per-item balance,
 * and row-level quantity/destination/reason rules for the active movement kind,
 * carrying `MessageKey` values on every issue.
 */
export function movementWizardFormSchema(
  context:
    | MovementWizardValidationContext
    | (() => MovementWizardValidationContext),
): z.ZodType<MovementWizardFormValues> {
  const resolveContext =
    typeof context === "function" ? context : () => context;

  return z
    .object({
      source: z.string(),
      selected: z.array(z.string()),
      drafts: z.record(z.string(), z.array(draftRowSchema)),
    })
    .superRefine((values, ctx) => {
      const { kind, balance, reasonNeedsText } = resolveContext();
      const rules = movementRules[kind];

      if (rules.needsSource && !values.source) {
        ctx.addIssue({
          code: "custom",
          path: ["source"],
          message: "chooseSource" satisfies MessageKey,
        });
      }

      if (values.selected.length === 0) {
        ctx.addIssue({
          code: "custom",
          path: ["selected"],
          message: "chooseItems" satisfies MessageKey,
        });
        return;
      }

      for (const itemId of values.selected) {
        const rows = values.drafts[itemId] ?? [];
        if (rows.length === 0) {
          ctx.addIssue({
            code: "custom",
            path: ["drafts", itemId],
            message: "actionInvalid" satisfies MessageKey,
          });
          continue;
        }

        if (exceedsBalance(kind, rows, balance(itemId, values.source))) {
          ctx.addIssue({
            code: "custom",
            path: ["drafts", itemId],
            message: "insufficientStock" satisfies MessageKey,
          });
        }

        const seenDestinations = new Set<string>();
        rows.forEach((row, index) => {
          if (!(Number(row.quantity) > 0)) {
            ctx.addIssue({
              code: "custom",
              path: ["drafts", itemId, index, "quantity"],
              message: "quantity" satisfies MessageKey,
            });
          }

          if (rules.needsDestination) {
            if (
              !row.destination ||
              row.destination === values.source ||
              seenDestinations.has(row.destination)
            ) {
              ctx.addIssue({
                code: "custom",
                path: ["drafts", itemId, index, "destination"],
                message: "destination" satisfies MessageKey,
              });
            }
            if (row.destination) seenDestinations.add(row.destination);
          }

          if (rules.needsReason) {
            if (!row.reason) {
              ctx.addIssue({
                code: "custom",
                path: ["drafts", itemId, index, "reason"],
                message: "chooseReason" satisfies MessageKey,
              });
            } else if (reasonNeedsText(row.reason) && !row.description.trim()) {
              ctx.addIssue({
                code: "custom",
                path: ["drafts", itemId, index, "description"],
                message: "otherDescription" satisfies MessageKey,
              });
            }
          }
        });
      }
    });
}

/** Server error copy mapping passed to `applyServerErrors` on wizard submit failure. */
export const MOVEMENT_WIZARD_SERVER_ERRORS: ErrorCopy<MessageKey> = {
  codes: new Map<string, MessageKey>([
    ["storage_mismatch", "storageMismatch"],
    ["insufficient_stock", "insufficientStock"],
  ]),
  status: {
    409: "actionConflict",
    400: "actionInvalid",
  },
  fallback: "actionFailedFallback",
};
