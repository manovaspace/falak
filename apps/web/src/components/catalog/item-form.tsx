"use client";

import type { Item } from "@fryto/ops-core";

import {
  CATEGORY_LABELS,
  CATEGORY_SLUGS,
  type CategorySlug,
  UNIT_SLUGS,
  type UnitSlug,
} from "@fryto/ops-core";
import { Button } from "@manovaspace/ui";

export interface ItemFormValues {
  name: string;
  categorySlug: CategorySlug;
  unit: UnitSlug;
  unitCostIRR: string;
  active: boolean;
}

export const emptyItemForm = (): ItemFormValues => ({
  name: "",
  categorySlug: "protein",
  unit: "kg",
  unitCostIRR: "",
  active: true,
});

export function itemToForm(item: Item): ItemFormValues {
  return {
    name: item.name,
    categorySlug: item.categorySlug,
    unit: item.unit,
    unitCostIRR: item.unitCostIRR !== undefined ? String(item.unitCostIRR) : "",
    active: item.active,
  };
}

export function parseItemForm(values: ItemFormValues): Omit<Item, "id"> | null {
  const name = values.name.trim();
  if (!name) return null;
  const costRaw = values.unitCostIRR.trim();
  let unitCostIRR: number | undefined;
  if (costRaw) {
    const n = Number(costRaw);
    if (!Number.isFinite(n) || n < 0) return null;
    unitCostIRR = n;
  }
  return {
    name,
    categorySlug: values.categorySlug,
    unit: values.unit,
    unitCostIRR,
    active: values.active,
  };
}

const fieldClass =
  "mt-1 w-full rounded-md border px-3 py-2 text-base outline-none focus:ring-2";
const fieldStyle = {
  borderColor: "var(--fryto-steel)",
  color: "var(--fryto-charcoal)",
  background: "var(--fryto-white)",
} as const;

export function ItemForm({
  values,
  onChange,
  onSubmit,
  onCancel,
  submitLabel,
}: {
  values: ItemFormValues;
  onChange: (next: ItemFormValues) => void;
  onSubmit: () => void;
  onCancel?: () => void;
  submitLabel: string;
}) {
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
        Category
        <select
          className={fieldClass}
          style={fieldStyle}
          value={values.categorySlug}
          onChange={(e) =>
            onChange({
              ...values,
              categorySlug: e.target.value as CategorySlug,
            })
          }
        >
          {CATEGORY_SLUGS.map((slug) => (
            <option key={slug} value={slug}>
              {CATEGORY_LABELS[slug]}
            </option>
          ))}
        </select>
      </label>

      <label
        className="block text-sm font-medium"
        style={{ color: "var(--fryto-charcoal)" }}
      >
        Unit
        <select
          className={fieldClass}
          style={fieldStyle}
          value={values.unit}
          onChange={(e) =>
            onChange({ ...values, unit: e.target.value as UnitSlug })
          }
        >
          {UNIT_SLUGS.map((slug) => (
            <option key={slug} value={slug}>
              {slug}
            </option>
          ))}
        </select>
      </label>

      <label
        className="block text-sm font-medium"
        style={{ color: "var(--fryto-charcoal)" }}
      >
        Unit cost (IRR, optional)
        <input
          className={fieldClass}
          style={fieldStyle}
          type="number"
          min={0}
          step={1}
          inputMode="numeric"
          value={values.unitCostIRR}
          onChange={(e) => onChange({ ...values, unitCostIRR: e.target.value })}
        />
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
