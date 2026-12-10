"use client";

import {
  Button,
  Field,
  Input,
  Row,
  RowList,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import { useMemo, useState } from "react";
import { InlineLoadError } from "../../../components/InlineLoadError";
import ResponsiveSheet from "../../../components/Sheet";
import { IconButton } from "../../../components/ui";
import { useI18n } from "../../../lib/i18n";
import type { Item } from "../../../lib/store";
import { useCan } from "../../../shared/capabilities";
import { apiErrorMessageKey } from "../../../shared/errors";
import { usePartyOptions } from "../../finance";
import {
  useDeleteUnitConversion,
  useItemUnitConversions,
  useUpsertUnitConversion,
} from "../api/unit-conversions";

/**
 * Supplier/item unit conversion table on the inventory item detail view (#675).
 * Reads are gated by `discrepancies.read` or `inventory.catalog.read`; writes
 * require `inventory.catalog.manage`.
 */
export function ItemUnitConversions({ item }: { item: Item }) {
  const { t, localizeDigits } = useI18n();
  const can = useCan();
  const canRead = can("discrepancies.read") || can("inventory.catalog.read");
  const canManage = can("inventory.catalog.manage");
  const canReadParties = can("parties.read");

  const conversions = useItemUnitConversions(item.id);
  const upsert = useUpsertUnitConversion(item.id);
  const remove = useDeleteUnitConversion(item.id);
  const { parties } = usePartyOptions({
    enabled: canRead && canReadParties,
  });

  const [addOpen, setAddOpen] = useState(false);
  const [supplierPartyId, setSupplierPartyId] = useState("");
  const [supplierUnit, setSupplierUnit] = useState("");
  const [factor, setFactor] = useState("");
  const [formError, setFormError] = useState<string | null>(null);

  const partyNames = useMemo(
    () => new Map(parties.map((p) => [p.id, p.displayName])),
    [parties],
  );

  if (!canRead) return null;

  const items = conversions.data?.items ?? [];
  const parsedFactor = Number(factor.trim());
  const canSave =
    Boolean(supplierPartyId) &&
    supplierUnit.trim().length > 0 &&
    Number.isFinite(parsedFactor) &&
    parsedFactor > 0 &&
    !upsert.isPending;

  const openAdd = () => {
    setSupplierPartyId(parties[0]?.id ?? "");
    setSupplierUnit("");
    setFactor("");
    setFormError(null);
    setAddOpen(true);
  };

  const submitAdd = async () => {
    if (!canSave) return;
    setFormError(null);
    try {
      await upsert.mutateAsync({
        supplier_party_id: supplierPartyId,
        item_id: item.id,
        supplier_unit: supplierUnit.trim(),
        stock_unit: item.unit,
        factor: factor.trim(),
      });
      setAddOpen(false);
    } catch (error) {
      setFormError(t(apiErrorMessageKey(error)));
    }
  };

  return (
    <section className="mt-9 md:mt-12">
      <div className="mb-4 flex items-center justify-between gap-2">
        <h3>{t("unitConversionsTitle")}</h3>
        {canManage && (
          <Button
            type="button"
            variant="outline"
            size="touch"
            onClick={openAdd}
          >
            {t("unitConversionAdd")}
          </Button>
        )}
      </div>

      {conversions.isError && (
        <InlineLoadError
          message={t("catalogLoadFailed")}
          onRetry={() => void conversions.refetch()}
        />
      )}
      {conversions.isLoading && (
        <p
          role="status"
          className="-mt-1.5 text-xs leading-relaxed text-muted-foreground"
        >
          {t("loading")}
        </p>
      )}
      {!conversions.isLoading && !conversions.isError && items.length === 0 && (
        <p className="-mt-1.5 text-xs leading-relaxed text-muted-foreground">
          {t("unitConversionsEmpty")}
        </p>
      )}
      {items.length > 0 && (
        <RowList variant="inset">
          {items.map((conv) => (
            <Row
              key={conv.id}
              trailing={
                canManage ? (
                  <IconButton
                    icon="close"
                    label={t("unitConversionDelete")}
                    disabled={remove.isPending}
                    onClick={() => void remove.mutateAsync(conv.id)}
                  />
                ) : undefined
              }
            >
              <span className="min-w-0 flex-1 text-start">
                <strong className="block truncate text-sm">
                  {partyNames.get(conv.supplier_party_id) ??
                    conv.supplier_party_id}
                </strong>
                <span className="block text-xs text-muted-foreground">
                  {localizeDigits(
                    `1 ${conv.supplier_unit} = ${conv.factor} ${t(conv.stock_unit as never) || conv.stock_unit}`,
                  )}
                </span>
              </span>
            </Row>
          ))}
        </RowList>
      )}

      <ResponsiveSheet
        variant="bottom"
        title={t("unitConversionAdd")}
        open={addOpen}
        onClose={() => setAddOpen(false)}
        footer={
          <>
            <Button
              type="button"
              variant="secondary"
              size="touch"
              onClick={() => setAddOpen(false)}
            >
              {t("cancel")}
            </Button>
            <Button
              type="button"
              size="touch"
              disabled={!canSave}
              onClick={() => void submitAdd()}
            >
              {t("save")}
            </Button>
          </>
        }
      >
        <div className="flex flex-col gap-3">
          <Field
            label={t("unitConversionSupplier")}
            htmlFor="unit-conv-supplier"
            required
          >
            <Select value={supplierPartyId} onValueChange={setSupplierPartyId}>
              <SelectTrigger
                id="unit-conv-supplier"
                size="touch"
                className="w-full"
              >
                <SelectValue placeholder={t("unitConversionSupplier")} />
              </SelectTrigger>
              <SelectContent>
                {parties.map((p) => (
                  <SelectItem key={p.id} value={p.id}>
                    {p.displayName}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </Field>

          <Field
            label={t("unitConversionSupplierUnit")}
            htmlFor="unit-conv-unit"
            required
          >
            <Input
              id="unit-conv-unit"
              type="text"
              size="touch"
              placeholder={t("unitConversionSupplierUnitPlaceholder")}
              value={supplierUnit}
              onChange={(e) => setSupplierUnit(e.target.value)}
            />
          </Field>

          <Field
            label={`${t("unitConversionFactor")} (${t(item.unit)})`}
            htmlFor="unit-conv-factor"
            required
          >
            <Input
              id="unit-conv-factor"
              type="text"
              size="touch"
              dir="ltr"
              inputMode="decimal"
              value={factor}
              onChange={(e) => setFactor(e.target.value)}
            />
          </Field>

          {formError && (
            <p role="alert" className="text-xs text-destructive">
              {formError}
            </p>
          )}
        </div>
      </ResponsiveSheet>
    </section>
  );
}
