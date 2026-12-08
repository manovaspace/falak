"use client";

import type { Cheque } from "@falak/core/api/generated";
import {
  Button,
  entityTableCellClass,
  Row,
  RowList,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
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
 * The register rows: cards below `lg`, a table from `lg`. The empty, loading
 * and error states come from the list state the page passes in.
 */
export function ChequeRows({ items, selectedId, onOpen, state }: RowsProps) {
  const { t, locale, localizeDigits } = useI18n();
  const amount = (cheque: Cheque) => (
    <PriceValue
      amount={minorUnitsToToman(cheque.amount_minor_units)}
      locale={locale}
    />
  );
  return (
    <AdaptiveEntityTable
      colSpan={7}
      state={{ ...state, loadingRows: 5 }}
      header={
        <TableHeader>
          <TableRow>
            <TableHead>{t("chequesColCounterparty")}</TableHead>
            <TableHead>{t("chequesColAmount")}</TableHead>
            <TableHead>{t("chequesColDue")}</TableHead>
            <TableHead>{t("chequesColStatus")}</TableHead>
            <TableHead>{t("chequesColSerial")}</TableHead>
            <TableHead>{t("chequesColBank")}</TableHead>
            <TableHead>{t("chequesColAccount")}</TableHead>
          </TableRow>
        </TableHeader>
      }
      mobile={
        <RowList variant="flush">
          {items.map((cheque) => (
            <Row
              key={cheque.id}
              data-row-id={cheque.id}
              selected={selectedId === cheque.id}
              onPress={() => onOpen(cheque.id)}
              trailing={
                <span className="shrink-0 text-sm font-bold tabular-nums text-foreground">
                  {amount(cheque)}
                </span>
              }
            >
              <div className="flex w-full min-w-0 flex-col gap-1.5 py-3 text-start">
                <p className="m-0 truncate text-sm font-semibold text-foreground">
                  {counterpartyName(cheque) ?? t("chequesNoCounterparty")}
                </p>
                <div className="flex flex-wrap items-center gap-1.5 text-xs text-muted-foreground tabular-nums">
                  <span>{formatChequeDate(cheque.due_date, locale)}</span>
                  <ChequeStatusBadge cheque={cheque} />
                </div>
              </div>
            </Row>
          ))}
        </RowList>
      }
    >
      {items.map((cheque) => (
        <TableRow
          key={cheque.id}
          data-row-id={cheque.id}
          data-selected={selectedId === cheque.id ? "true" : undefined}
          onClick={() => onOpen(cheque.id)}
        >
          <TableCell className={entityTableCellClass}>
            <Button
              type="button"
              variant="ghost"
              className="justify-start"
              onClick={(event) => {
                event.stopPropagation();
                onOpen(cheque.id);
              }}
            >
              {counterpartyName(cheque) ?? t("chequesNoCounterparty")}
            </Button>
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
            <span dir="ltr">{localizeDigits(cheque.serial)}</span>
          </TableCell>
          <TableCell className={entityTableCellClass}>
            {cheque.bank_code}
          </TableCell>
          <TableCell className={entityTableCellClass}>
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
