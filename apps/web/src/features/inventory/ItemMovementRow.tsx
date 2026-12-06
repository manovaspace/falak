"use client";

import { Row } from "@manovaspace/ui";
import Link from "next/link";
import Icon from "../../components/Icon";
import { ToneIcon } from "../../components/ToneIcon";
import { useI18n } from "../../lib/i18n";
import { formatInventoryDate, localized } from "../../lib/inventory-view";
import { actionMeta, transactionHref } from "../../lib/operations";
import type { Item, ItemMovement, NamedEntity } from "../../lib/store";
import { formatNumber } from "../../shared/format";

export function ItemMovementRow({
  locationOf,
  item,
  movement,
}: {
  /** Resolves a movement line's location id to its name; undefined while unknown. */
  locationOf: (locationId: string) => NamedEntity | undefined;
  item: Item;
  movement: ItemMovement;
}) {
  const { locale, t } = useI18n();
  const { transaction, line } = movement;
  const meta = actionMeta[transaction.type];
  const sign = line.to && !line.from ? "+" : line.from && !line.to ? "−" : "";
  const placeOf = (label: string, locationId?: string) => {
    const location = locationId ? locationOf(locationId) : undefined;
    return location ? `${label}: ${localized(location, locale)}` : null;
  };
  const places = [
    placeOf(t("source"), line.from),
    placeOf(t("destination"), line.to),
  ]
    .filter(Boolean)
    .join(" · ");
  const href = transaction.id ? transactionHref(transaction.id) : null;
  const label = `${t(transaction.type)}, ${formatInventoryDate(transaction.createdAt, locale)}`;

  return (
    <Row
      asChild={Boolean(href)}
      chevron={Boolean(href)}
      className="cursor-pointer"
      leading={
        <ToneIcon tone={meta.tone}>
          <Icon name={meta.icon} />
        </ToneIcon>
      }
      trailing={
        <span className="balance-value">
          <strong>
            {sign}
            {formatNumber(line.quantity, locale)}
          </strong>
          <small>{t(item.unit)}</small>
        </span>
      }
    >
      {href ? (
        <Link href={href} aria-label={label}>
          <span className="activity-row__copy">
            <strong>{t(transaction.type)}</strong>
            <small>
              {formatInventoryDate(transaction.createdAt, locale)}
              {places && ` · ${places}`}
            </small>
          </span>
        </Link>
      ) : (
        <span className="activity-row__copy">
          <strong>{t(transaction.type)}</strong>
          <small>
            {formatInventoryDate(transaction.createdAt, locale)}
            {places && ` · ${places}`}
          </small>
        </span>
      )}
    </Row>
  );
}
