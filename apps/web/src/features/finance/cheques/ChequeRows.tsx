"use client";

import type { Cheque } from "@falak/core/api/generated";
import {
  entityTableCellClass,
  entityTableEndEdgeCellClass,
  entityTableStartEdgeCellClass,
  Row,
  RowList,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
  TableRowAction,
} from "@manovaspace/ui";
import type { ReactNode } from "react";
import AdaptiveEntityTable from "../../../components/AdaptiveEntityTable";
import { PriceValue } from "../../../components/PriceValue";
import { ToneBadge } from "../../../components/ui";
import { useI18n } from "../../../lib/i18n";
import { minorUnitsToToman } from "../../../lib/payment-rules";
import { formatChequeDate } from "./model/format";
import { STATUS_LABEL_KEYS, statusTone } from "./model/labels";

/** The counterparty of the cheque: the payee when we pay, the drawer when we receive. */
export function counterpartyName(
  cheque: Pick<Cheque, "direction" | "payee_party_name" | "drawer_party_name">,
): string | null {
  const name =
    cheque.direction === "issued"
      ? cheque.payee_party_name
      : cheque.drawer_party_name;
  return name && name.trim() !== "" ? name : null;
}

/** True for an unused leaf pre-created from a cheque book before amount/payee are filled in. */
export function isBlankChequeLeaf(
  cheque: Pick<
    Cheque,
    | "status"
    | "amount_minor_units"
    | "direction"
    | "payee_party_name"
    | "drawer_party_name"
  >,
): boolean {
  return (
    cheque.status === "drafted" &&
    cheque.amount_minor_units === 0 &&
    counterpartyName(cheque) === null
  );
}

type RowsProps = {
  items: Cheque[];
  selectedId: string | null;
  onOpen: (id: string) => void;
  state: {
    isLoading: boolean;
    isError: boolean;
    isEmpty: boolean;
    loadErrorMessage: string;
    emptyMessage: string;
    emptyContent?: ReactNode;
    onRetry?: () => void;
    retryLabel?: string;
  };
};

/**
 * The register rows: full-width 2-line cards below `lg`, a table from `lg`.
 * The empty, loading and error states come from the list state the page passes in.
 */
export function ChequeRows({ items, selectedId, onOpen, state }: RowsProps) {
  const { t, locale, localizeDigits } = useI18n();
  const rowTitle = (cheque: Cheque) =>
    counterpartyName(cheque) ??
    (isBlankChequeLeaf(cheque)
      ? t("chequesBlankLeaf")
      : t("chequesNoCounterparty"));
  const amount = (cheque: Cheque) =>
    cheque.amount_minor_units > 0 ? (
      <>
        <PriceValue
          amount={minorUnitsToToman(cheque.amount_minor_units)}
          locale={locale}
        />{" "}
        <span className="text-xs font-normal text-muted-foreground">
          {t("toman")}
        </span>
      </>
    ) : (
      <span className="font-normal text-muted-foreground">—</span>
    );
  return (
    <AdaptiveEntityTable
      colSpan={7}
      state={{ ...state, loadingRows: 5 }}
      header={
        <TableHeader>
          <TableRow>
            <TableHead className={entityTableStartEdgeCellClass}>
              {t("chequesColCounterparty")}
            </TableHead>
            <TableHead className={entityTableCellClass}>
              {t("chequesColAmount")}
            </TableHead>
            <TableHead className={entityTableCellClass}>
              {t("chequesColDue")}
            </TableHead>
            <TableHead className={entityTableCellClass}>
              {t("chequesColStatus")}
            </TableHead>
            <TableHead className={entityTableCellClass}>
              {t("chequesColSerial")}
            </TableHead>
            <TableHead className={entityTableCellClass}>
              {t("chequesColBank")}
            </TableHead>
            <TableHead className={entityTableEndEdgeCellClass}>
              {t("chequesColAccount")}
            </TableHead>
          </TableRow>
        </TableHeader>
      }
      mobile={
        <RowList variant="flush">
          {items.map((cheque) => {
            const metaParts = [
              {
                key: "serial",
                node: (
                  <span dir="ltr" className="tabular-nums">
                    {localizeDigits(cheque.serial)}
                  </span>
                ),
              },
              {
                key: "source",
                node: cheque.money_account_label ?? cheque.bank_code,
              },
              {
                key: "due",
                node: (
                  <span className="tabular-nums">
                    {formatChequeDate(cheque.due_date, locale)}
                  </span>
                ),
              },
            ];
            return (
              <Row
                key={cheque.id}
                data-row-id={cheque.id}
                onPress={() => onOpen(cheque.id)}
              >
                <div className="flex min-h-11 w-full min-w-0 flex-col gap-1.5 py-1.5 text-start">
                  <div className="flex min-w-0 items-baseline justify-between gap-2">
                    <span className="min-w-0 truncate text-sm font-semibold text-foreground">
                      {rowTitle(cheque)}
                    </span>
                    <span className="shrink-0 text-sm font-bold tabular-nums text-foreground">
                      {amount(cheque)}
                    </span>
                  </div>
                  <div className="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-muted-foreground">
                    {metaParts.map((part, idx) => (
                      <span
                        key={part.key}
                        className="inline-flex min-w-0 items-center gap-2"
                      >
                        {idx > 0 && <span aria-hidden="true">·</span>}
                        <span className="truncate">{part.node}</span>
                      </span>
                    ))}
                    <ChequeStatusBadge cheque={cheque} />
                  </div>
                </div>
              </Row>
            );
          })}
        </RowList>
      }
    >
      {items.map((cheque) => (
        <TableRow
          key={cheque.id}
          interactive
          data-row-id={cheque.id}
          data-selected={selectedId === cheque.id ? "true" : undefined}
        >
          <TableCell className={entityTableStartEdgeCellClass}>
            <TableRowAction onClick={() => onOpen(cheque.id)}>
              {rowTitle(cheque)}
            </TableRowAction>
          </TableCell>
          <TableCell className={entityTableCellClass}>
            {amount(cheque)}
          </TableCell>
          <TableCell className={entityTableCellClass}>
            {formatChequeDate(cheque.due_date, locale)}
          </TableCell>
          <TableCell className={entityTableCellClass}>
            <ChequeStatusBadge cheque={cheque} />
          </TableCell>
          <TableCell className={entityTableCellClass}>
            <span dir="ltr" className="tabular-nums">
              {localizeDigits(cheque.serial)}
            </span>
          </TableCell>
          <TableCell className={entityTableCellClass}>
            {cheque.bank_code}
          </TableCell>
          <TableCell className={entityTableEndEdgeCellClass}>
            {cheque.money_account_label ?? "—"}
          </TableCell>
        </TableRow>
      ))}
    </AdaptiveEntityTable>
  );
}

/** The status badge of a cheque, with its tone from the status. */
export function ChequeStatusBadge({ cheque }: { cheque: Cheque }) {
  const { t } = useI18n();
  return (
    <ToneBadge tone={statusTone(cheque.status)}>
      {t(STATUS_LABEL_KEYS[cheque.status])}
    </ToneBadge>
  );
}
