import type { Branding } from "@falak/core/api/generated";
import { z } from "zod";
import {
  brandingColorError,
  DEFAULT_BRAND_PRIMARY,
  normalizeBrandColor,
} from "../../../lib/branding/palette";
import type { MessageKey } from "../../../lib/i18n";
import type { BrandingInput } from "./branding";

/** Stored values for the tenant brand settings form. */
export type BrandFormFields = {
  name: string;
  primary: string;
};

/**
 * Validation schema for the tenant brand settings form. Colour errors carry
 * a `MessageKey` matching the live contrast/format rules.
 */
export const brandFormSchema = z
  .object({
    name: z.string(),
    primary: z.string(),
  })
  .superRefine((values, ctx) => {
    const error = brandingColorError(values.primary);
    if (error === "invalid_color") {
      ctx.addIssue({
        code: "custom",
        path: ["primary"],
        message: "brandInvalidColor" satisfies MessageKey,
      });
    } else if (error === "color_low_contrast") {
      ctx.addIssue({
        code: "custom",
        path: ["primary"],
        message: "brandColorLowContrast" satisfies MessageKey,
      });
    }
  });

/** Starting values from the loaded branding record. */
export function brandFormDefaults(
  branding: Branding | null | undefined,
): BrandFormFields {
  return {
    name: branding?.display_name ?? "",
    primary: branding?.primary ?? DEFAULT_BRAND_PRIMARY,
  };
}

/** Maps validated form values to the branding update API input. */
export function toBrandInput(fields: BrandFormFields): BrandingInput | null {
  const normalized = normalizeBrandColor(fields.primary);
  if (!normalized) return null;
  return {
    display_name: fields.name.trim() || null,
    primary: normalized,
    accent: null,
  };
}
