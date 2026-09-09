"use client";

import type { Location, StorageRequirement } from "@fryto/ops-core";

import {
  CLASS_SLUGS,
  CLASS_ZONE,
  type ClassSlug,
  computePath,
  ZONE_SLUGS,
  type ZoneSlug,
} from "@fryto/ops-core";
import { Button } from "@manovaspace/ui";
import { useT } from "@/components/i18n/locale-provider";
import type { MessageKey } from "@/i18n";

export interface LocationFormValues {
  name: string;
  zoneSlug: ZoneSlug;
  classSlug: ClassSlug;
  parentId: string;
  storageCapability: StorageRequirement | "";
  isFacility: boolean;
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
    storageCapability: defaults?.storageCapability ?? "",
    isFacility: defaults?.isFacility ?? !defaults?.parentId,
    active: defaults?.active ?? true,
  };
}

export function locationToForm(loc: Location): LocationFormValues {
  return {
    name: loc.name,
    zoneSlug: loc.zoneSlug,
    classSlug: loc.classSlug,
    parentId: loc.parentId ?? "",
    storageCapability: loc.storageCapability ?? "",
    isFacility: loc.isFacility,
    active: loc.active,
  };
}

export function parseLocationForm(
  values: LocationFormValues,
  locations?: Location[],
): Omit<Location, "id"> | null {
  const name = values.name.trim();
  if (!name) return null;
  if (CLASS_ZONE[values.classSlug] !== values.zoneSlug) return null;
  const parentId = values.parentId || null;
  const parentLoc =
    parentId && locations ? locations.find((l) => l.id === parentId) : null;
  const path = computePath(parentId, name, parentLoc?.path);
  const depth = parentLoc ? parentLoc.depth + 1 : 0;
  const isFacility = values.isFacility || !parentId;
  const storageCapability = values.storageCapability
    ? (values.storageCapability as StorageRequirement)
    : undefined;

  return {
    name,
    zoneSlug: values.zoneSlug,
    classSlug: values.classSlug,
    parentId,
    path,
    depth,
    isFacility,
    storageCapability,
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

const ZONE_KEYS: Record<ZoneSlug, MessageKey> = {
  inventory_storage: "zone.inventory_storage",
  active_service: "zone.active_service",
  operational_utility: "zone.operational_utility",
};

const CLASS_KEYS: Record<ClassSlug, MessageKey> = {
  perishable: "class.perishable",
  non_perishable: "class.non_perishable",
  controlled_access: "class.controlled_access",
  cold_line: "class.cold_line",
  hot_line: "class.hot_line",
  foh_station: "class.foh_station",
  chemical_hazardous: "class.chemical_hazardous",
  packaging_paper: "class.packaging_paper",
  hardware_ffe: "class.hardware_ffe",
};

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
  const t = useT();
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
        {t("common.name")}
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
        {t("locations.zone")}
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
              {t(ZONE_KEYS[slug])}
            </option>
          ))}
        </select>
      </label>

      <label
        className="block text-sm font-medium"
        style={{ color: "var(--fryto-charcoal)" }}
      >
        {t("locations.class")}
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
              {t(CLASS_KEYS[slug])}
            </option>
          ))}
        </select>
      </label>

      <label
        className="block text-sm font-medium"
        style={{ color: "var(--fryto-charcoal)" }}
      >
        {t("locations.parent")}
        <select
          className={fieldClass}
          style={fieldStyle}
          value={values.parentId}
          onChange={(e) => {
            const nextParentId = e.target.value;
            onChange({
              ...values,
              parentId: nextParentId,
              isFacility: !nextParentId ? values.isFacility : false,
            });
          }}
        >
          <option value="">{t("locations.parentNone")}</option>
          {parents.map((p) => (
            <option key={p.id} value={p.id}>
              {p.name}
            </option>
          ))}
        </select>
      </label>

      {/* Storage Capability */}
      <label
        className="block text-sm font-medium"
        style={{ color: "var(--fryto-charcoal)" }}
      >
        {t("locations.storageCapability")}
        <select
          className={fieldClass}
          style={fieldStyle}
          value={values.storageCapability}
          onChange={(e) =>
            onChange({
              ...values,
              storageCapability: e.target.value as StorageRequirement | "",
            })
          }
        >
          <option value="">{t("locations.storageCapabilityNone")}</option>
          <option value="icebox">❄️ {t("catalog.storageIcebox")}</option>
          <option value="fridge">🧊 {t("catalog.storageFridge")}</option>
          <option value="ambient">📦 {t("catalog.storageAmbient")}</option>
        </select>
      </label>

      {/* Facility toggle (only if top-level) */}
      {!values.parentId && (
        <label
          className="flex items-center gap-2 text-sm font-medium"
          style={{ color: "var(--fryto-charcoal)" }}
        >
          <input
            type="checkbox"
            checked={values.isFacility}
            onChange={(e) =>
              onChange({ ...values, isFacility: e.target.checked })
            }
          />
          {t("locations.isFacility")}
        </label>
      )}

      <label
        className="flex items-center gap-2 text-sm font-medium"
        style={{ color: "var(--fryto-charcoal)" }}
      >
        <input
          type="checkbox"
          checked={values.active}
          onChange={(e) => onChange({ ...values, active: e.target.checked })}
        />
        {t("common.active")}
      </label>

      <div className="flex flex-wrap gap-2">
        <Button type="submit">{submitLabel}</Button>
        {onCancel ? (
          <Button type="button" variant="outline" onClick={onCancel}>
            {t("common.cancel")}
          </Button>
        ) : null}
      </div>
    </form>
  );
}
