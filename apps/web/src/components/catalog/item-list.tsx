"use client";

import type { Item } from "@fryto/ops-core";

import { CATEGORY_LABELS } from "@fryto/ops-core";
import { Button } from "@manovaspace/ui";

export function ItemList({
  items,
  onEdit,
  onDeactivate,
}: {
  items: Item[];
  onEdit: (item: Item) => void;
  onDeactivate: (item: Item) => void;
}) {
  if (items.length === 0) {
    return <p style={{ color: "var(--fryto-steel)" }}>No items yet.</p>;
  }

  return (
    <ul className="divide-y" style={{ borderColor: "var(--fryto-steel)" }}>
      {items.map((item) => (
        <li
          key={item.id}
          className="flex flex-col gap-2 py-3 sm:flex-row sm:items-center sm:justify-between"
          style={{ borderColor: "var(--fryto-steel)" }}
        >
          <div>
            <p
              className="font-medium"
              style={{
                color: item.active
                  ? "var(--fryto-charcoal)"
                  : "var(--fryto-steel)",
                textDecoration: item.active ? undefined : "line-through",
              }}
            >
              {item.name}
            </p>
            <p className="text-sm" style={{ color: "var(--fryto-steel)" }}>
              {CATEGORY_LABELS[item.categorySlug]} · {item.unit}
              {item.unitCostIRR !== undefined
                ? ` · ${item.unitCostIRR.toLocaleString()} IRR`
                : ""}
              {!item.active ? " · inactive" : ""}
            </p>
          </div>
          <div className="flex gap-2">
            <Button
              type="button"
              size="sm"
              variant="outline"
              onClick={() => onEdit(item)}
            >
              Edit
            </Button>
            {item.active ? (
              <Button
                type="button"
                size="sm"
                variant="outline"
                onClick={() => onDeactivate(item)}
              >
                Deactivate
              </Button>
            ) : null}
          </div>
        </li>
      ))}
    </ul>
  );
}
