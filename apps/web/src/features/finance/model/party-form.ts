import type {
  CreatePartyInput,
  Party,
  PartyKind,
} from "@falak/core/api/generated";
import { z } from "zod";
import type { FormField } from "../../../lib/form-fields";
import {
  formatPartySensitiveValue,
  validatePartyInput,
} from "../../../lib/party-rules";

/** Capability-governed fields on the party form. */
export const PARTY_CAPABILITY_FIELDS = [
  { key: "national_code", capability: "parties.national_code" },
] as const satisfies readonly FormField[];

/** What the party form body sends. The API input without the server-owned keys. */
export type PartyFormValues = Omit<
  CreatePartyInput,
  "is_active" | "roles" | "payment_details" | "engagements"
>;

/** The party form's stored values. Blank inputs are `""`; the mapping decides what is sent. */
export type PartyFormFields = {
  kind: PartyKind;
  displayName: string;
  firstName: string;
  lastName: string;
  nationalCode: string;
  legalName: string;
  nationalId: string;
  economicCode: string;
  mobile: string;
  email: string;
  description: string;
};

/**
 * The party form rules. The display name is required, after trimming. Each
 * issue carries a MessageKey.
 */
export const partyFormSchema = z
  .object({
    kind: z.enum(["person", "organization"]),
    displayName: z.string(),
    firstName: z.string(),
    lastName: z.string(),
    nationalCode: z.string(),
    legalName: z.string(),
    nationalId: z.string(),
    economicCode: z.string(),
    mobile: z.string(),
    email: z.string(),
    description: z.string(),
  })
  .superRefine((values, ctx) => {
    const errors = validatePartyInput({
      kind: values.kind,
      displayName: values.displayName,
    });
    if (errors.displayName) {
      ctx.addIssue({
        code: "custom",
        path: ["displayName"],
        message: errors.displayName,
      });
    }
  });

/** Starting values. A masked national code is not shown when the caller cannot read it. */
export function partyFormDefaults(
  initial: Party | undefined,
  canReadSensitive: boolean,
): PartyFormFields {
  return {
    kind: initial?.kind ?? "person",
    displayName: initial?.display_name ?? "",
    firstName: initial?.first_name ?? "",
    lastName: initial?.last_name ?? "",
    nationalCode: canReadSensitive ? (initial?.national_code ?? "") : "",
    legalName: initial?.legal_name ?? "",
    nationalId: initial?.national_id ?? "",
    economicCode: initial?.economic_code ?? "",
    mobile: initial?.mobile ?? "",
    email: initial?.email ?? "",
    description: initial?.description ?? "",
  };
}

function optionalTrimmed(value: string): string | undefined {
  const trimmed = value.trim();
  return trimmed ? trimmed : undefined;
}

/**
 * The request body for a valid form. A masked national code that the caller
 * left untouched is left out, so the server keeps the stored value.
 */
export function toPartyInput(
  values: PartyFormFields,
  options: { canReadSensitive: boolean; initialNationalCode?: string | null },
): PartyFormValues {
  const maskedPlaceholder =
    !options.canReadSensitive && options.initialNationalCode
      ? formatPartySensitiveValue(options.initialNationalCode, false)
      : undefined;
  const nextNationalCode = optionalTrimmed(values.nationalCode);
  const keepUnchangedSensitive =
    !options.canReadSensitive && maskedPlaceholder && !nextNationalCode;

  return {
    kind: values.kind,
    display_name: values.displayName.trim(),
    ...(values.kind === "person"
      ? {
          first_name: optionalTrimmed(values.firstName),
          last_name: optionalTrimmed(values.lastName),
          ...(!keepUnchangedSensitive
            ? { national_code: nextNationalCode }
            : {}),
        }
      : {
          legal_name: optionalTrimmed(values.legalName),
          national_id: optionalTrimmed(values.nationalId),
          economic_code: optionalTrimmed(values.economicCode),
        }),
    mobile: optionalTrimmed(values.mobile),
    email: optionalTrimmed(values.email),
    description: optionalTrimmed(values.description),
  };
}
