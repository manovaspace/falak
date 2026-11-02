"use client";

import Link from "next/link";
import { formatNumber } from "../../lib/format";
import { useI18n } from "../../lib/i18n";
import { formatInventoryDate, localized } from "../../lib/inventory-view";
import { actionMeta, transactionHref } from "../../lib/operations";
import type { Item, ItemMovement, NamedEntity } from "../../lib/store";
import Icon from "../Icon";

export function ItemMovementRow({
  locations,
  item,
  movement,
}: {
  locations: NamedEntity[];
  item: Item;
  movement: ItemMovement;
}) {
  const { locale, t } = useI18n();
  const { transaction, line } = movement;
  const meta = actionMeta[transaction.type];
  const sign = line.to && !line.from ? "+" : line.from && !line.to ? "−" : "";
  const placeOf = (label: string, locationId?: string) => {
    const location = locations.find((entry) => entry.id === locationId);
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
  const content = (
    <>
      <span className={`activity-row__icon action-card--${meta.tone}`}>
        <Icon name={meta.icon} />
      </span>
      <span className="activity-row__copy">
        <strong>{t(transaction.type)}</strong>
        <small>
          {formatInventoryDate(transaction.createdAt, locale)}
          {places && ` · ${places}`}
        </small>
      </span>
      <span className="balance-value">
        <strong>
          {sign}
          {formatNumber(line.quantity, locale)}
        </strong>
        <small>{t(item.unit)}</small>
      </span>
      {href && <Icon name="chevron" className="activity-row__arrow" />}
    </>
  );

  // A row without an id has nowhere to go; keep it as the static card it was.
  if (!href) {
    return <article className="activity-row">{content}</article>;
  }

  return (
    <Link
      href={href}
      className="activity-row cursor-pointer focus-visible:outline-2 focus-visible:outline-primary focus-visible:-outline-offset-2"
      aria-label={label}
    >
      {content}
    </Link>
  );
}
