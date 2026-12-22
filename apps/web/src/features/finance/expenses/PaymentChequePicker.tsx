"use client";

import type { Cheque } from "@falak/core/api/generated";
import {
  Button,
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  EmptyState,
  Field,
  FieldMessage,
  Input,
  Row,
  RowList,
  SegmentedControl,
} from "@manovaspace/ui";
import { PickerTrigger } from "@manovaspace/ui/experimental";
import Link from "next/link";
import { useMemo, useState } from "react";
import Icon from "../../../components/Icon";
import { InlineLoadError } from "../../../components/InlineLoadError";
import { PriceValue } from "../../../components/PriceValue";
import { useI18n } from "../../../lib/i18n";
import { useCan } from "../../../shared/capabilities";
import { useChequesForPicker } from "../cheques/api/cheques";
import { counterpartyName } from "../cheques/ChequeRows";

export type PaymentChequePickerProps = {
  selectedCheque: Cheque | null;
  onSelect: (cheque: Cheque) => void;
  onClear?: () => void;
};

type PickerTab = "issued" | "transferred";

/** Cheque picker for `PaymentSheet` when method is `cheque` (drafted issued leaves or transferred received cheques). */
export function PaymentChequePicker({
  selectedCheque,
  onSelect,
}: PaymentChequePickerProps) {
  const { locale, t } = useI18n();
  const can = useCan();
  const canRead = can("finance.cheques.read");
  const canManageBooks = can("finance.cheque_books.manage");
  const [open, setOpen] = useState(false);
  const [tab, setTab] = useState<PickerTab>("issued");
  const [search, setSearch] = useState("");

  const issuedQuery = useChequesForPicker(
    "issued",
    "drafted",
    open && canRead && tab === "issued",
  );

  const transferredQuery = useChequesForPicker(
    "received",
    "transferred",
    open && canRead && tab === "transferred",
  );

  const activeQuery = tab === "issued" ? issuedQuery : transferredQuery;
  const items = useMemo(() => {
    const raw = activeQuery.data?.items ?? [];
    const q = search.trim().toLowerCase();
    if (!q) return raw;
    return raw.filter((c) => {
      const party = counterpartyName(c) ?? "";
      return `${c.serial} ${party} ${c.bank_code}`.toLowerCase().includes(q);
    });
  }, [activeQuery.data, search]);

  const selectedLabel = selectedCheque
    ? `${selectedCheque.serial}${selectedCheque.money_account_label ? ` · ${selectedCheque.money_account_label}` : ""}`
    : undefined;

  return (
    <>
      <Field
        label={t("chequePayPickIssued")}
        htmlFor="payment-cheque-picker"
        required
      >
        <PickerTrigger
          id="payment-cheque-picker"
          size="touch"
          icon={<Icon name="receipt" className="size-3" />}
          label={selectedLabel}
          placeholder={t("chequePayPickIssued")}
          changeLabel={t("change")}
          disabled={!canRead}
          onClick={() => {
            setSearch("");
            setOpen(true);
          }}
        />
        {!canRead && (
          <FieldMessage variant="error">{t("chequePayNeedsRead")}</FieldMessage>
        )}
        {selectedCheque &&
          (selectedCheque.amount_minor_units <= 0 ? (
            <FieldMessage variant="error">
              <span>{t("chequePayBlankLeafHint")} </span>
              <Link
                href={`/finance/cheques?open=${selectedCheque.id}`}
                className="underline"
              >
                {t("chequePayEditLeafLink")}
              </Link>
            </FieldMessage>
          ) : (
            <FieldMessage>{t("chequePayLockedNote")}</FieldMessage>
          ))}
      </Field>

      <Dialog open={open} onOpenChange={setOpen}>
        <DialogContent className="max-w-lg">
          <DialogHeader>
            <DialogTitle>{t("chequePayPickerTitle")}</DialogTitle>
          </DialogHeader>
          <div className="flex flex-col gap-3">
            <SegmentedControl
              size="md"
              value={tab}
              onChange={(next: string) => setTab(next as PickerTab)}
              options={[
                { value: "issued", label: t("chequePayTabIssued") },
                { value: "transferred", label: t("chequePayTabTransferred") },
              ]}
            />
            <Input
              type="search"
              size="touch"
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              placeholder={t("chequePaySearchPlaceholder")}
            />
            {activeQuery.isPending ? (
              <div className="flex flex-col gap-2" aria-busy="true">
                <div className="h-12 w-full rounded-md bg-muted" />
                <div className="h-12 w-full rounded-md bg-muted" />
              </div>
            ) : activeQuery.isError ? (
              <InlineLoadError
                message={t("chequePayLoadError")}
                onRetry={() => void activeQuery.refetch()}
              />
            ) : items.length === 0 ? (
              <EmptyState
                icon={<Icon name="receipt" className="size-6" />}
                title={
                  tab === "issued"
                    ? t("chequePayNoLeaves")
                    : t("chequePayNoReceived")
                }
                action={
                  tab === "issued" && canManageBooks ? (
                    <Button asChild variant="outline" size="touch">
                      <Link
                        href="/finance/cheques/books"
                        onClick={() => setOpen(false)}
                      >
                        {t("chequePayNoLeavesLink")}
                      </Link>
                    </Button>
                  ) : undefined
                }
              />
            ) : (
              <RowList variant="inset">
                {items.map((cheque) => {
                  const toman = Math.round(
                    Number(cheque.amount_minor_units) / 10,
                  );
                  const party = counterpartyName(cheque);
                  return (
                    <Row
                      key={cheque.id}
                      chevron
                      onPress={() => {
                        onSelect(cheque);
                        setOpen(false);
                      }}
                      trailing={
                        <span className="text-sm font-semibold">
                          <PriceValue amount={toman} locale={locale} />{" "}
                          {t("toman")}
                        </span>
                      }
                    >
                      <div className="min-w-0">
                        <p className="text-sm font-semibold">{cheque.serial}</p>
                        <p className="text-xs text-muted-foreground">
                          {[party, cheque.money_account_label, cheque.due_date]
                            .filter(Boolean)
                            .join(" · ")}
                        </p>
                      </div>
                    </Row>
                  );
                })}
              </RowList>
            )}
          </div>
        </DialogContent>
      </Dialog>
    </>
  );
}
