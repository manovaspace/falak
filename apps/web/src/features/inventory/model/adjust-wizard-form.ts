import { z } from "zod";
import type { MessageKey } from "../../../lib/i18n";
import type { ErrorCopy } from "../../../shared/errors";

export type AdjustWizardFormValues = {
  location: string;
  item: string;
  actual: string;
};

/** Initial form values for a blank AdjustWizard. */
export function adjustWizardFormDefaults(): AdjustWizardFormValues {
  return {
    location: "",
    item: "",
    actual: "",
  };
}

/** Parses the physical count draft; returns null when blank, non-finite, or negative. */
export function parseActualCount(actual: string): number | null {
  if (actual.trim() === "") return null;
  const numericActual = Number(actual);
  if (!Number.isFinite(numericActual) || numericActual < 0) return null;
  return numericActual;
}

/**
 * Zod schema for AdjustWizard. Every validation issue carries a `MessageKey`
 * from `lib/i18n`, never raw display text.
 */
export const adjustWizardFormSchema: z.ZodType<AdjustWizardFormValues> = z
  .object({
    location: z.string(),
    item: z.string(),
    actual: z.string(),
  })
  .superRefine((values, ctx) => {
    if (!values.location.trim()) {
      ctx.addIssue({
        code: "custom",
        path: ["location"],
        message: "chooseLocation" satisfies MessageKey,
      });
    }
    if (!values.item.trim()) {
      ctx.addIssue({
        code: "custom",
        path: ["item"],
        message: "chooseItem" satisfies MessageKey,
      });
    }
    if (parseActualCount(values.actual) === null) {
      ctx.addIssue({
        code: "custom",
        path: ["actual"],
        message: "actionInvalid" satisfies MessageKey,
      });
    }
  });

/** Server error copy mapping passed to `applyServerErrors` on adjust submit failure. */
export const ADJUST_WIZARD_SERVER_ERRORS: ErrorCopy<MessageKey> = {
  codes: new Map<string, MessageKey>([
    ["storage_mismatch", "storageMismatch"],
    ["insufficient_stock", "insufficientStock"],
    ["valuation_rate_invalid", "valuationRateInvalid"],
  ]),
  status: {
    409: "actionConflict",
    400: "actionInvalid",
  },
  fallback: "actionFailedFallback",
};
