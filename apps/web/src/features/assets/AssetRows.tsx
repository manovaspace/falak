"use client";

import type { Asset } from "@falak/core/api/generated";
import {
  Button,
  type EntityListQueryState,
  entityTableCellClass,
  entityTableEndEdgeCellClass,
  entityTableHeaderRowClass,
  entityTableStartEdgeCellClass,
  Row,
  RowList,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@manovaspace/ui";
import type { ReactNode } from "react";
import AdaptiveEntityTable from "../../components/AdaptiveEntityTable";
import Icon from "../../components/Icon";
import { PriceValue } from "../../components/PriceValue";
import { ToneBadge } from "../../components/ui";
import { useI18n } from "../../lib/i18n";
import { minorUnitsToToman } from "../../lib/payment-rules";
import { assetStatusLabelKey, assetStatusTone } from "./model/assets";

export type AssetRowsProps = {
  items: Asset[];
  classNames: ReadonlyMap<string, string>;
  siteNames: ReadonlyMap<string, string>;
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

export function AssetRows({
  items,
  classNames,
  siteNames,
  onOpen,
  state,
}: AssetRowsProps) {
  const { t, locale, localizeDigits } = useI18n();

  const renderCost = (asset: Asset) => {
    if (asset.cost_masked) {
      return (
        <span className="inline-flex items-center gap-1 text-xs text-muted-foreground">
          <Icon name="lock" className="size-3.5" />
          <span>{t("assetsCostMaskedBadge")}</span>
        </span>
      );
    }
    if (
      asset.cost_minor_units === undefined ||
      asset.cost_minor_units === null
    ) {
      return (
        <span className="text-xs text-muted-foreground">
          {t("assetsCostNotRecorded")}
        </span>
      );
    }
    return (
      <span className="inline-flex items-baseline gap-1 text-sm font-semibold tabular-nums text-foreground">
        <PriceValue
          amount={minorUnitsToToman(asset.cost_minor_units)}
          locale={locale}
        />
        <span className="text-xs font-normal text-muted-foreground">
          {t("toman")}
        </span>
      </span>
    );
  };

  const tableState: EntityListQueryState = {
    ...state,
    loadingRows: 5,
  };

  return (
    <AdaptiveEntityTable
      colSpan={6}
      state={tableState}
      header={
        <TableHeader>
          <TableRow className={entityTableHeaderRowClass}>
            <TableHead className={entityTableStartEdgeCellClass}>
              {t("assetsColCode")}
            </TableHead>
            <TableHead className={entityTableCellClass}>
              {t("assetsColName")}
            </TableHead>
            <TableHead className={entityTableCellClass}>
              {t("assetsColClass")}
            </TableHead>
            <TableHead className={entityTableCellClass}>
              {t("assetsColSite")}
            </TableHead>
            <TableHead className={entityTableCellClass}>
              {t("assetsColStatus")}
            </TableHead>
            <TableHead className={entityTableEndEdgeCellClass}>
              {t("assetsColCost")}
            </TableHead>
          </TableRow>
        </TableHeader>
      }
      mobile={
        <RowList variant="flush">
          {items.map((asset) => {
            const site = siteNames.get(asset.site_id);
            const location = [site, asset.location_label]
              .filter(Boolean)
              .join(" · ");
            return (
              <Row
                key={asset.id}
                data-row-id={asset.id}
                onPress={() => onOpen(asset.id)}
                trailing={
                  <ToneBadge tone={assetStatusTone(asset.status)}>
                    {t(assetStatusLabelKey(asset.status))}
                  </ToneBadge>
                }
              >
                <div className="flex min-h-11 w-full min-w-0 flex-col justify-center gap-1 py-1.5 text-start">
                  <div className="flex flex-wrap items-center gap-2">
                    <code
                      dir="ltr"
                      className="rounded bg-muted px-1.5 py-0.5 text-xs font-medium text-foreground"
                    >
                      {localizeDigits(asset.code)}
                    </code>
                    <span className="truncate text-sm font-semibold text-foreground">
                      {asset.name}
                    </span>
                  </div>
                  <p className="m-0 truncate text-xs text-muted-foreground">
                    {[classNames.get(asset.class_id), location]
                      .filter(Boolean)
                      .join(" · ")}
                  </p>
                </div>
              </Row>
            );
          })}
        </RowList>
      }
    >
      {items.map((asset) => {
        const site = siteNames.get(asset.site_id) ?? "—";
        const location = asset.location_label
          ? `${site} · ${asset.location_label}`
          : site;
        return (
          <TableRow
            key={asset.id}
            data-row-id={asset.id}
            onClick={() => onOpen(asset.id)}
          >
            <TableCell className={entityTableStartEdgeCellClass}>
              <code
                dir="ltr"
                className="rounded bg-muted px-1.5 py-0.5 text-xs font-medium"
              >
                {localizeDigits(asset.code)}
              </code>
            </TableCell>
            <TableCell className={entityTableCellClass}>
              <Button
                type="button"
                variant="ghost"
                className="justify-start"
                onClick={(event) => {
                  event.stopPropagation();
                  onOpen(asset.id);
                }}
              >
                {asset.name}
              </Button>
            </TableCell>
            <TableCell className={entityTableCellClass}>
              {classNames.get(asset.class_id) ?? "—"}
            </TableCell>
            <TableCell className={entityTableCellClass}>{location}</TableCell>
            <TableCell className={entityTableCellClass}>
              <ToneBadge tone={assetStatusTone(asset.status)}>
                {t(assetStatusLabelKey(asset.status))}
              </ToneBadge>
            </TableCell>
            <TableCell className={entityTableEndEdgeCellClass}>
              {renderCost(asset)}
            </TableCell>
          </TableRow>
        );
      })}
    </AdaptiveEntityTable>
  );
}
