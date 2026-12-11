"use client";

import { TableCell, TableRow } from "@manovaspace/ui";
import Icon from "../../components/Icon";
import { ItemAvatar } from "../../components/ItemAvatar";
import { useI18n } from "../../lib/i18n";
import { localizedName } from "../../lib/localized-name";
import type { CatalogKind, Item, NamedEntity } from "../../lib/store";
import type { CatalogRow } from "./model/catalog";
import { StatusBadge } from "./StatusBadge";

const rowClass =
  "cursor-pointer border-b border-border transition-colors hover:bg-surface-sunken/60";
const cellClass = "px-4 py-3 text-sm";

export function CatalogTableRows({
  catalog,
  rows,
  categoryById,
  onOpen,
}: {
  catalog: CatalogKind;
  rows: CatalogRow[];
  categoryById: Map<string, NamedEntity>;
  onOpen: (id: string) => void;
}) {
  const { locale, t } = useI18n();
  return (
    <>
      {catalog === "items"
        ? (rows as Item[]).map((item) => {
            const category = categoryById.get(item.categoryId);
            return (
              <TableRow
                key={item.id}
                className={rowClass}
                onClick={() => onOpen(item.id)}
              >
                <TableCell className={cellClass}>
                  {/* The row click above serves pointers; this button is the keyboard and AT action (Enter/Space click bubbles to the row). */}
                  <button
                    type="button"
                    className="block w-full text-start rounded-md focus-visible:outline-2 focus-visible:outline-primary focus-visible:outline-offset-2"
                  >
                    <div className="flex items-center gap-3">
                      <ItemAvatar item={item} />
                      <span className="font-semibold text-foreground">
                        {localizedName(item, locale)}
                      </span>
                    </div>
                  </button>
                </TableCell>
                <TableCell className={cellClass}>
                  <span className="text-muted-foreground">
                    {category ? localizedName(category, locale) : "—"}
                  </span>
                </TableCell>
                <TableCell className={cellClass}>
                  <span className="text-muted-foreground">
                    {t(item.unit)} · {t(item.condition)}
                  </span>
                </TableCell>
                <TableCell className={cellClass}>
                  <div className="text-center">
                    <StatusBadge active={item.active !== false} />
                  </div>
                </TableCell>
                <TableCell className={cellClass}>
                  <Icon
                    name="chevron"
                    className="size-4 text-muted-foreground rtl:-scale-x-100"
                  />
                </TableCell>
              </TableRow>
            );
          })
        : (rows as NamedEntity[]).map((entry) => (
            <TableRow
              key={entry.id}
              className={rowClass}
              onClick={() => onOpen(entry.id)}
            >
              <TableCell className={cellClass}>
                {/* The row click above serves pointers; this button is the keyboard and AT action (Enter/Space click bubbles to the row). */}
                <button
                  type="button"
                  className="block w-full text-start rounded-md focus-visible:outline-2 focus-visible:outline-primary focus-visible:outline-offset-2"
                >
                  <div className="flex items-center gap-3">
                    <span className="block size-3 shrink-0 rounded-full bg-primary" />
                    <span className="font-semibold text-foreground">
                      {localizedName(entry, locale)}
                    </span>
                  </div>
                </button>
              </TableCell>
              <TableCell className={cellClass}>
                <span className="text-muted-foreground">
                  {entry.type ? t(entry.type) : "—"}
                </span>
              </TableCell>
              <TableCell className={cellClass}>
                <div className="text-center">
                  <StatusBadge active={entry.active !== false} />
                </div>
              </TableCell>
              <TableCell className={cellClass}>
                <Icon
                  name="chevron"
                  className="size-4 text-muted-foreground rtl:-scale-x-100"
                />
              </TableCell>
            </TableRow>
          ))}
    </>
  );
}
