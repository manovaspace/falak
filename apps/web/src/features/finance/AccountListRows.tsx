"use client";

import {
  Badge,
  Row,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
  TableRowAction,
} from "@manovaspace/ui";
import { ToneBadge } from "../../components/ui";
import { useI18n } from "../../lib/i18n";
import { formatDateTime } from "../../shared/format-date";
import type { MoneyAccount } from "./model/money-accounts";
import {
  MONEY_ACCOUNT_KIND_LABEL_KEYS,
  MoneyAccountBalance,
} from "./money-account-helpers";

type Translate = ReturnType<typeof useI18n>["t"];

/** The last reconciliation of an account and its difference, shown on cards and rows. */
export function AccountReconcileSummary({
  account,
  showDiff = true,
}: {
  account: MoneyAccount;
  /** The table has its own difference column, so its date cell omits the badge. */
  showDiff?: boolean;
}) {
  const { t, locale } = useI18n();
  const diff = showDiff ? account.lastReconciledDiffMinor : undefined;
  return (
    <span className="inline-flex flex-wrap items-center gap-1.5 tabular-nums">
      <span>
        {account.lastReconciledAt
          ? formatDateTime(account.lastReconciledAt, locale, {
              time: false,
              short: true,
            })
          : t("notReconciledYet")}
      </span>
      {diff !== undefined && diff !== 0 && (
        <ToneBadge tone={diff > 0 ? "default" : "danger"}>
          <MoneyAccountBalance
            balanceMinorUnits={diff}
            currency={account.currency}
          />
        </ToneBadge>
      )}
    </span>
  );
}

/** Mobile card of one account (below `lg`). */
export function AccountCardRow({
  account,
  metaParts,
  onOpen,
  onPrefetch,
}: {
  account: MoneyAccount;
  metaParts: string[];
  onOpen: () => void;
  onPrefetch: () => void;
}) {
  const { t } = useI18n();
  return (
    <Row
      data-row-id={account.id}
      onPress={onOpen}
      onPointerEnter={(event) => {
        if (event.pointerType === "mouse") onPrefetch();
      }}
      onPointerDown={onPrefetch}
    >
      <div className="flex min-h-11 w-full min-w-0 flex-col gap-1 py-1.5 text-start">
        <div className="flex min-w-0 items-start justify-between gap-2">
          <div className="flex min-w-0 flex-wrap items-center gap-1.5">
            <span className="min-w-0 break-words text-sm font-semibold text-foreground">
              {account.label}
            </span>
            <Badge variant="outline">
              {t(MONEY_ACCOUNT_KIND_LABEL_KEYS[account.kind])}
            </Badge>
            {account.isTipBox && (
              <Badge variant="secondary">{t("accountTipBox")}</Badge>
            )}
            {!account.isActive && (
              <Badge variant="secondary">{t("inactive")}</Badge>
            )}
          </div>
          <span className="shrink-0 text-sm font-semibold text-foreground">
            <MoneyAccountBalance
              balanceMinorUnits={account.balanceMinorUnits}
              currency={account.currency}
            />
          </span>
        </div>
        {metaParts.length > 0 && (
          <div className="flex min-w-0 flex-wrap items-center gap-x-2 gap-y-0.5 text-xs text-muted-foreground">
            {metaParts.map((part, idx) => (
              <span
                key={`${account.id}-meta-${idx}`}
                className="inline-flex items-center gap-2"
              >
                {idx > 0 && <span aria-hidden="true">·</span>}
                <span className="tabular-nums">{part}</span>
              </span>
            ))}
          </div>
        )}
        <div className="text-xs text-muted-foreground">
          <span className="inline-flex items-center gap-1.5">
            <span>{t("lastReconciled")}:</span>
            <AccountReconcileSummary account={account} />
          </span>
        </div>
      </div>
    </Row>
  );
}

/** Desktop table header of the accounts list (`lg` and up): five essential columns. */
export function AccountTableHeader({ t }: { t: Translate }) {
  return (
    <TableHeader>
      <TableRow>
        <TableHead>{t("accountLabel")}</TableHead>
        <TableHead>{t("accountSite")}</TableHead>
        <TableHead>{t("accountBalance")}</TableHead>
        <TableHead>{t("lastReconciled")}</TableHead>
        <TableHead>{t("reconciledDiff")}</TableHead>
      </TableRow>
    </TableHeader>
  );
}

/** Desktop table row of one account (`lg` and up). */
export function AccountTableRow({
  account,
  siteName,
  onOpen,
  onPrefetch,
}: {
  account: MoneyAccount;
  siteName: string;
  onOpen: () => void;
  onPrefetch: () => void;
}) {
  const { t } = useI18n();
  return (
    <TableRow data-row-id={account.id} interactive onPointerEnter={onPrefetch}>
      <TableCell>
        <TableRowAction onClick={onOpen}>
          <span className="inline-flex flex-wrap items-center gap-1.5">
            <span className="font-semibold text-foreground">
              {account.label}
            </span>
            <Badge variant="outline">
              {t(MONEY_ACCOUNT_KIND_LABEL_KEYS[account.kind])}
            </Badge>
            {account.isTipBox && (
              <Badge variant="secondary">{t("accountTipBox")}</Badge>
            )}
          </span>
        </TableRowAction>
      </TableCell>
      <TableCell>{siteName}</TableCell>
      <TableCell>
        <MoneyAccountBalance
          balanceMinorUnits={account.balanceMinorUnits}
          currency={account.currency}
        />
      </TableCell>
      <TableCell>
        <AccountReconcileSummary account={account} showDiff={false} />
      </TableCell>
      <TableCell>
        {account.lastReconciledDiffMinor !== undefined &&
        account.lastReconciledDiffMinor !== 0 ? (
          <MoneyAccountBalance
            balanceMinorUnits={account.lastReconciledDiffMinor}
            currency={account.currency}
          />
        ) : (
          "—"
        )}
      </TableCell>
    </TableRow>
  );
}
