import type { TipPayoutInput } from "@falak/core/api/generated";
import { z } from "zod";
import type { MessageKey } from "../../../lib/i18n";

/** Stored values for the cash tip payout form. */
export type TipPayoutFormFields = {
  staffId: string;
};

/** Validation schema for the tip payout form. */
export const tipPayoutFormSchema = z
  .object({
    staffId: z.string(),
  })
  .superRefine((values, ctx) => {
    if (!values.staffId.trim()) {
      ctx.addIssue({
        code: "custom",
        path: ["staffId"],
        message: "tipStaff" satisfies MessageKey,
      });
    }
  });

export function tipPayoutFormDefaults(): TipPayoutFormFields {
  return { staffId: "" };
}

/** Maps validated form values and context into the `TipPayoutInput` API body. */
export function toTipPayoutInput(options: {
  siteId: string;
  staffId: string;
  idempotencyKey: string;
}): TipPayoutInput {
  return {
    site_id: options.siteId,
    pool: "person",
    person_party_id: options.staffId,
    kind: "cash",
    idempotency_key: options.idempotencyKey,
  };
}
