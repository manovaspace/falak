"use client";

import { Row } from "@manovaspace/ui";
import Link from "next/link";
import Icon from "../../../components/Icon";
import { ToneIcon } from "../../../components/ToneIcon";
import { ToneBadge } from "../../../components/ui";
import { useI18n } from "../../../lib/i18n";
import { localizedName } from "../../../lib/localized-name";
import { actionMeta } from "../../../lib/operations";
import type {
  ActionType,
  InventoryTransaction,
  Store,
} from "../../../lib/store";
import { formatNumber } from "../../../shared/format";
import { formatDateTime } from "../../../shared/format-date";
import { NAME_PLACEHOLDER_CLASS } from "../model/activity-lookups";
import type { NameLookup } from "../model/lookups";

export const actionToneMap: Record<
  ActionType,
  "success" | "warning" | "danger" | "neutral"
> = {
  receive: "success",
  transfer: "neutral",
  waste: "danger",
  consume: "warning",
  adjust: "neutral",
};

export function TransactionMovementSummary({
  transaction,
  store,
  names,
}: {
  transaction: InventoryTransaction;
  store: Store;
  names: NameLookup;
}) {
  const { locale } = useI18n();
  const [firstLine] = transaction.lines;
  if (!firstLine) return <span>—</span>;

  const fromLoc = firstLine.from ? names.location(firstLine.from) : undefined;
  const toLoc = firstLine.to ? names.location(firstLine.to) : undefined;
  const reason = firstLine.reasonId
    ? store.reasons.find((r) => r.id === firstLine.reasonId)
    : undefined;
  // Only a location still being fetched shows a placeholder; a name that never
  // resolves falls through to the summary built from what is known.
  const pending =
    names.status === "loading" &&
    ((firstLine.from && !fromLoc) || (firstLine.to && !toLoc));
  if (pending)
    return (
      <span
        data-slot="skeleton"
        className={NAME_PLACEHOLDER_CLASS}
        aria-hidden="true"
      />
    );

  if (transaction.type === "transfer" && fromLoc && toLoc) {
    return (
      <span className="text-xs">
        {localizedName(fromLoc, locale)} → {localizedName(toLoc, locale)}
      </span>
    );
  }

  if (transaction.type === "receive" && toLoc) {
    return <span>{localizedName(toLoc, locale)}</span>;
  }

  if (fromLoc) {
    return (
      <span>
        {localizedName(fromLoc, locale)}
        {reason ? ` (${localizedName(reason, locale)})` : ""}
      </span>
    );
  }

  return reason ? <span>{localizedName(reason, locale)}</span> : <span>—</span>;
}

export function ActivityItemSummary({
  transaction,
  names,
}: {
  transaction: InventoryTransaction;
  names: NameLookup;
}) {
  const { locale, t } = useI18n();
  const [firstLine] = transaction.lines;
  if (!firstLine) return null;
  const item = names.item(firstLine.itemId);
  const extraLines = transaction.lines.length - 1;
  const quantity = formatNumber(firstLine.quantity, locale);
  const extra = extraLines > 0 ? ` +${formatNumber(extraLines, locale)}` : "";

  if (!item) {
    // Still loading: placeholder. Never resolved (deleted or foreign): dash.
    if (names.status === "loading") {
      return (
        <small>
          <span
            data-slot="skeleton"
            className={NAME_PLACEHOLDER_CLASS}
            aria-hidden="true"
          />{" "}
          {quantity}
          {extra}
        </small>
      );
    }
    return (
      <small>
        — {quantity}
        {extra}
      </small>
    );
  }

  return (
    <small>
      {localizedName(item, locale)} {quantity} {t(item.unit)}
      {extra}
    </small>
  );
}

export function ActivityRow({
  transaction,
  names,
  operatorName,
  onOpen,
  detailed = false,
}: {
  transaction: InventoryTransaction;
  names: NameLookup;
  operatorName: string | undefined;
  onOpen: () => void;
  detailed?: boolean;
}) {
  const { locale, t } = useI18n();
  const meta = actionMeta[transaction.type];
  return (
    <Row
      onPress={onOpen}
      leading={
        <ToneIcon tone={meta.tone}>
          <Icon name={meta.icon} />
        </ToneIcon>
      }
      trailing={
        detailed && transaction.flagged ? (
          <ToneBadge tone="warning">{t("flagged")}</ToneBadge>
        ) : undefined
      }
    >
      <div className="min-h-11 min-w-0 space-y-0.5 py-1.5">
        <strong className="block text-sm font-semibold">
          {t(transaction.type)}
        </strong>
        {detailed && (
          <ActivityItemSummary transaction={transaction} names={names} />
        )}
        <small className="block text-xs text-muted-foreground">
          {operatorName ?? "—"} ·{" "}
          {formatDateTime(transaction.createdAt, locale)}
        </small>
      </div>
    </Row>
  );
}

/**
 * Tablet/mobile card for one operation batch: type badge, item summary,
 * movement arrow and the operator with the localized (Jalali on `fa`) date.
 */
export function ActivityCard({
  transaction,
  names,
  store,
  operatorName,
  onOpen,
  href,
}: {
  transaction: InventoryTransaction;
  names: NameLookup;
  store: Store;
  operatorName: string | undefined;
  onOpen: () => void;
  href?: string;
}) {
  const { locale, t } = useI18n();
  const meta = actionMeta[transaction.type];
  const content = (
    <div className="min-h-11 min-w-0 space-y-1 py-1.5">
      <div className="flex flex-wrap items-center gap-1.5">
        <ToneBadge tone={actionToneMap[transaction.type]}>
          {t(transaction.type)}
        </ToneBadge>
        {transaction.flagged && (
          <ToneBadge tone="warning">{t("flagged")}</ToneBadge>
        )}
      </div>
      <ActivityItemSummary transaction={transaction} names={names} />
      <small className="block text-xs text-muted-foreground">
        <TransactionMovementSummary
          transaction={transaction}
          store={store}
          names={names}
        />
      </small>
      <small className="block text-xs text-muted-foreground">
        {operatorName ?? "—"} · {formatDateTime(transaction.createdAt, locale)}
      </small>
    </div>
  );

  if (href) {
    return (
      <Row
        asChild
        leading={
          <ToneIcon tone={meta.tone}>
            <Icon name={meta.icon} />
          </ToneIcon>
        }
      >
        <Link
          href={href}
          prefetch={false}
          onClick={onOpen}
          className="cursor-pointer"
        >
          {content}
        </Link>
      </Row>
    );
  }

  return (
    <Row
      onPress={onOpen}
      leading={
        <ToneIcon tone={meta.tone}>
          <Icon name={meta.icon} />
        </ToneIcon>
      }
    >
      {content}
    </Row>
  );
}
