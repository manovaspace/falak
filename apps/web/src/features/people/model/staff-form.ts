import { z } from "zod";
import type { MessageKey } from "../../../lib/i18n";

/** Stored values for the add-employee sheet in `StaffPage`. */
export type StaffAddFields = {
  name: string;
  position: string;
  level: string;
};

/** Validation schema for adding an employee. Name is required after trimming. */
export const staffAddSchema = z
  .object({
    name: z.string(),
    position: z.string(),
    level: z.string(),
  })
  .superRefine((values, ctx) => {
    if (!values.name.trim()) {
      ctx.addIssue({
        code: "custom",
        path: ["name"],
        message: "peopleName" satisfies MessageKey,
      });
    }
  });

export function staffAddDefaults(): StaffAddFields {
  return {
    name: "",
    position: "",
    level: "1",
  };
}

/** Maps validated form values to `addEmployee` input. */
export function toAddEmployeeInput(fields: StaffAddFields): {
  name: string;
  position: string;
  level: number;
} {
  return {
    name: fields.name.trim(),
    position: fields.position,
    level: Number(fields.level) || 1,
  };
}
