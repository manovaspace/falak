import {
  type CapabilityManifest,
  type FieldMode,
  fieldState,
} from "./capabilities";

/** A form field and the manifest field key that governs it (its own key when `capability` is absent). */
export type FormField = { key: string; capability?: string };

/**
 * How one field renders. No manifest means nothing is known yet, so the field
 * is absent. A key the manifest does not name is editable: the server still
 * enforces every write, and the manifest only narrows what the screen shows.
 */
export function fieldMode(
  manifest: CapabilityManifest | null | undefined,
  field: FormField,
): FieldMode {
  if (!manifest) return "absent";
  switch (fieldState(manifest, field.capability ?? field.key)) {
    case "hidden":
      return "absent";
    case "masked":
      return "masked";
    case "read_only":
      return "readonly";
    default:
      return "editable";
  }
}

/** The render mode of every field in a schema, keyed by field key. */
export function fieldModes(
  manifest: CapabilityManifest | null | undefined,
  fields: readonly FormField[],
): Record<string, FieldMode> {
  return Object.fromEntries(
    fields.map((field) => [field.key, fieldMode(manifest, field)]),
  );
}

/**
 * The submit payload without the fields the user cannot write: absent,
 * read-only and masked. A masked value is what the user sees, not what is
 * stored, so sending it back would overwrite the stored value. Keys outside
 * the schema pass through unchanged.
 */
export function payloadWithoutUnwritable<T extends Record<string, unknown>>(
  payload: T,
  fields: readonly FormField[],
  manifest: CapabilityManifest | null | undefined,
): Partial<T> {
  const dropped = new Set<string>();
  for (const field of fields) {
    const mode = fieldMode(manifest, field);
    if (mode === "absent" || mode === "readonly" || mode === "masked") {
      dropped.add(field.key);
    }
  }
  return Object.fromEntries(
    Object.entries(payload).filter(([key]) => !dropped.has(key)),
  ) as Partial<T>;
}
