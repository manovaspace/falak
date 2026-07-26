"use client";

import type { Location } from "@fryto/ops-core";

import {
  CLASS_LABELS,
  CLASS_SLUGS,
  CLASS_ZONE,
  type ClassSlug,
  ZONE_LABELS,
  ZONE_SLUGS,
  type ZoneSlug,
} from "@fryto/ops-core";
import { Button } from "@manovaspace/ui";

export interface LocationFormValues {
  name: string;
  zoneSlug: ZoneSlug;
  classSlug: ClassSlug;
  parentId: string;
  active: boolean;
}

export function emptyLocationForm(
  defaults?: Partial<LocationFormValues>,
): LocationFormValues {
  const classSlug = defaults?.classSlug ?? "perishable";
  const zoneSlug = defaults?.zoneSlug ?? CLASS_ZONE[classSlug];
  return {
    name: defaults?.name ?? "",
    zoneSlug,
    classSlug,
    parentId: defaults?.parentId ?? "",
    active: defaults?.active ?? true,
  };
}

export function locationToForm(loc: Location): LocationFormValues {
  return {
    name: loc.name,
    zoneSlug: loc.zoneSlug,
    classSlug: loc.classSlug,
    parentId: loc.parentId ?? "",
    active: loc.active,
  };
}

export function parseLocationForm(
  values: LocationFormValues,
): Omit<Location, "id"> | null {
  const name = values.name.trim();
  if (!name) return null;
  if (CLASS_ZONE[values.classSlug] !== values.zoneSlug) return null;
  return {
    name,
    zoneSlug: values.zoneSlug,
    classSlug: values.classSlug,
    parentId: values.parentId || null,
    active: values.active,
  };
}

const fieldClass =
  "mt-1 w-full rounded-md border px-3 py-2 text-base outline-none";
const fieldStyle = {
  borderColor: "var(--fryto-steel)",
  color: "var(--fryto-charcoal)",
  background: "var(--fryto-white)",
} as const;

export function LocationForm({
  values,
  parentOptions,
  excludeId,
  onChange,
  onSubmit,
  onCancel,
  submitLabel,
}: {
  values: LocationFormValues;
  parentOptions: Location[];
  excludeId?: string;
  onChange: (next: LocationFormValues) => void;
  onSubmit: () => void;
  onCancel?: () => void;
  submitLabel: string;
}) {
  const classesForZone = CLASS_SLUGS.filter(
    (c) => CLASS_ZONE[c] === values.zoneSlug,
  );
  const parents = parentOptions.filter(
    (p) =>
      p.active &&
      p.id !== excludeId &&
      p.zoneSlug === values.zoneSlug &&
      p.classSlug === values.classSlug,
  );

  return (
    <form
      className="space-y-4"
      onSubmit={(e) => {
        e.preventDefault();
        onSubmit();
      }}
    >
      <label
        className="block text-sm font-medium"
        style={{ color: "var(--fryto-charcoal)" }}
      >
        Name
        <input
          className={fieldClass}
          style={fieldStyle}
          value={values.name}
          onChange={(e) => onChange({ ...values, name: e.target.value })}
          required
          autoComplete="off"
        />
      </label>

      <label
        className="block text-sm font-medium"
        style={{ color: "var(--fryto-charcoal)" }}
      >
        Zone (fixed)
        <select
          className={fieldClass}
          style={fieldStyle}
          value={values.zoneSlug}
          onChange={(e) => {
            const zoneSlug = e.target.value as ZoneSlug;
            const nextClass =
              CLASS_SLUGS.find((c) => CLASS_ZONE[c] === zoneSlug) ??
              values.classSlug;
            onChange({
              ...values,
              zoneSlug,
              classSlug: nextClass,
              parentId: "",
            });
          }}
        >
          {ZONE_SLUGS.map((slug) => (
            <option key={slug} value={slug}>
              {ZONE_LABELS[slug]}
            </option>
          ))}
        </select>
      </label>

      <label
        className="block text-sm font-medium"
        style={{ color: "var(--fryto-charcoal)" }}
      >
        Class (fixed)
        <select
          className={fieldClass}
          style={fieldStyle}
          value={values.classSlug}
          onChange={(e) => {
            const classSlug = e.target.value as ClassSlug;
            onChange({
              ...values,
              classSlug,
              zoneSlug: CLASS_ZONE[classSlug],
              parentId: "",
            });
          }}
        >
          {classesForZone.map((slug) => (
            <option key={slug} value={slug}>
              {CLASS_LABELS[slug]}
            </option>
          ))}
        </select>
      </label>

      <label
        className="block text-sm font-medium"
        style={{ color: "var(--fryto-charcoal)" }}
      >
        Parent location (optional)
        <select
          className={fieldClass}
          style={fieldStyle}
          value={values.parentId}
          onChange={(e) => onChange({ ...values, parentId: e.target.value })}
        >
          <option value="">— Direct under class —</option>
          {parents.map((p) => (
            <option key={p.id} value={p.id}>
              {p.name}
            </option>
          ))}
        </select>
      </label>

      <label
        className="flex items-center gap-2 text-sm font-medium"
        style={{ color: "var(--fryto-charcoal)" }}
      >
        <input
          type="checkbox"
          checked={values.active}
          onChange={(e) => onChange({ ...values, active: e.target.checked })}
        />
        Active
      </label>

      <div className="flex flex-wrap gap-2">
        <Button type="submit">{submitLabel}</Button>
        {onCancel ? (
          <Button type="button" variant="outline" onClick={onCancel}>
            Cancel
          </Button>
        ) : null}
      </div>
    </form>
  );
}
