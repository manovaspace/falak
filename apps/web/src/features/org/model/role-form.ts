import type {
  IamRole,
  IamRoleCloneInput,
  IamRoleInput,
} from "@falak/core/api/generated";
import { z } from "zod";
import type { MessageKey } from "../../../lib/i18n";
import { ROLE_KEY_PATTERN } from "./iam";

/** Stored values for the IAM role create/edit/clone form. */
export type RoleFormFields = {
  name: string;
  key: string;
  permissions: string[];
};

/**
 * Validation schema for the IAM role form. Every issue carries a `MessageKey`.
 * Editing an existing role skips key validation because the key is read-only.
 */
export function roleFormSchema(isEditing: boolean) {
  return z
    .object({
      name: z.string(),
      key: z.string(),
      permissions: z.array(z.string()),
    })
    .superRefine((values, ctx) => {
      if (!values.name.trim()) {
        ctx.addIssue({
          code: "custom",
          path: ["name"],
          message: "iamRoleNameRequired" satisfies MessageKey,
        });
      }
      if (!isEditing && !ROLE_KEY_PATTERN.test(values.key.trim())) {
        ctx.addIssue({
          code: "custom",
          path: ["key"],
          message: "iamRoleKeyInvalid" satisfies MessageKey,
        });
      }
    });
}

/** Starting values for creating, editing, or cloning a role. */
export function roleFormDefaults(options: {
  editing: IamRole | null;
  cloning: IamRole | null;
  clonedName: string;
}): RoleFormFields {
  const { editing, cloning, clonedName } = options;
  return {
    name: editing?.name ?? clonedName,
    key: editing?.key ?? (cloning ? `${cloning.key}_copy` : ""),
    permissions: editing
      ? [...editing.permissions]
      : cloning
        ? [...cloning.permissions]
        : [],
  };
}

/** Maps validated form values to the API role create/update input. */
export function toRoleInput(
  fields: RoleFormFields,
  fixedKey?: string,
): IamRoleInput {
  return {
    key: fixedKey ?? fields.key.trim(),
    name: fields.name.trim(),
    permissions: [...new Set(fields.permissions)].sort(),
  };
}

/** Maps validated form values to the API role clone input. */
export function toCloneRoleInput(fields: RoleFormFields): IamRoleCloneInput {
  return {
    key: fields.key.trim(),
    name: fields.name.trim(),
  };
}
