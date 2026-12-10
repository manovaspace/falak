"use client";

import type { Asset } from "@falak/core/api/generated";
import {
  Button,
  Card,
  CardContent,
  CardHeader,
  CardTitle,
  copyTextToClipboard,
} from "@manovaspace/ui";
import { useState } from "react";
import Icon from "../../components/Icon";
import { PriceValue } from "../../components/PriceValue";
import { useI18n } from "../../lib/i18n";
import { minorUnitsToToman } from "../../lib/payment-rules";
import { useCan } from "../../shared/capabilities";
import {
  acquisitionLabelKey,
  disposalKindLabelKey,
  formatAssetDate,
  ownershipLabelKey,
} from "./model/assets";

function InfoRow({ label, value }: { label: string; value: React.ReactNode }) {
  return (
    <div className="flex flex-col gap-0.5">
      <dt className="text-xs text-muted-foreground">{label}</dt>
      <dd className="m-0 text-sm font-medium text-foreground">{value}</dd>
    </div>
  );
}

export function AssetIdentityCard({
  asset,
  classNameLabel,
  siteName,
  custodianName,
}: {
  asset: Asset;
  classNameLabel: string;
  siteName: string;
  custodianName: string | null;
}) {
  const { t, locale, localizeDigits } = useI18n();
  const can = useCan();
  const [copied, setCopied] = useState(false);
  const canCost =
    !asset.cost_masked && can("assets.cost.read", { siteId: asset.site_id });

  const copyQr = async () => {
    if (!asset.qr_payload) return;
    const ok = await copyTextToClipboard(asset.qr_payload);
    if (ok) {
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    }
  };

  return (
    <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
      <Card>
        <CardHeader>
          <CardTitle>{t("assetsSectionIdentity")}</CardTitle>
        </CardHeader>
        <CardContent>
          <dl className="grid grid-cols-2 gap-3">
            <InfoRow
              label={t("assetsFieldCode")}
              value={
                <code
                  dir="ltr"
                  className="rounded bg-muted px-1.5 py-0.5 text-xs"
                >
                  {localizeDigits(asset.code)}
                </code>
              }
            />
            <InfoRow label={t("assetsFieldClass")} value={classNameLabel} />
            <InfoRow label={t("assetsFieldSite")} value={siteName} />
            <InfoRow
              label={t("assetsFieldLocation")}
              value={asset.location_label ?? "—"}
            />
            <InfoRow
              label={t("assetsFieldCustodian")}
              value={custodianName ?? t("assetsFieldCustodianNone")}
            />
            <InfoRow
              label={t("assetsFieldQuantity")}
              value={localizeDigits(String(asset.quantity))}
            />
            <InfoRow
              label={t("assetsFieldOwnership")}
              value={t(ownershipLabelKey(asset.ownership))}
            />
            <InfoRow
              label={t("assetsFieldAcquisition")}
              value={t(acquisitionLabelKey(asset.acquisition))}
            />
            <InfoRow
              label={t("assetsFieldAcquiredOn")}
              value={formatAssetDate(asset.acquired_on, locale)}
            />
            <InfoRow label={t("assetsFieldBrand")} value={asset.brand ?? "—"} />
            <InfoRow label={t("assetsFieldModel")} value={asset.model ?? "—"} />
            <InfoRow
              label={t("assetsFieldSerial")}
              value={asset.serial ? <code dir="ltr">{asset.serial}</code> : "—"}
            />
            {asset.disposal_kind && (
              <InfoRow
                label={t("assetsDisposalKindLabel")}
                value={t(disposalKindLabelKey(asset.disposal_kind))}
              />
            )}
          </dl>
          {asset.notes && (
            <div className="mt-4 border-t border-border pt-3">
              <p className="m-0 text-xs text-muted-foreground">
                {t("assetsFieldNotes")}
              </p>
              <p className="mt-1 mb-0 whitespace-pre-wrap text-sm text-foreground">
                {asset.notes}
              </p>
            </div>
          )}
        </CardContent>
      </Card>

      <div className="flex flex-col gap-4">
        <Card>
          <CardHeader>
            <CardTitle>{t("assetsSectionCost")}</CardTitle>
          </CardHeader>
          <CardContent>
            {asset.cost_masked || !canCost ? (
              <div className="flex items-start gap-2 text-sm text-muted-foreground">
                <Icon name="lock" className="mt-0.5 size-4 shrink-0" />
                <div>
                  <p className="m-0 font-medium text-foreground">
                    {t("assetsCostMaskedBadge")}
                  </p>
                  <p className="mt-1 mb-0 text-xs">
                    {t("assetsCostMaskedHint")}
                  </p>
                </div>
              </div>
            ) : asset.cost_minor_units !== undefined &&
              asset.cost_minor_units !== null ? (
              <p className="m-0 text-lg font-bold tabular-nums text-foreground">
                <PriceValue
                  amount={minorUnitsToToman(asset.cost_minor_units)}
                  locale={locale}
                />{" "}
                <span className="text-sm font-normal text-muted-foreground">
                  {t("toman")}
                </span>
              </p>
            ) : (
              <p className="m-0 text-sm text-muted-foreground">
                {t("assetsCostNotRecorded")}
              </p>
            )}
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>{t("assetsSectionWarranty")}</CardTitle>
          </CardHeader>
          <CardContent>
            <dl className="grid grid-cols-2 gap-3">
              <InfoRow
                label={t("assetsFieldWarrantyUntil")}
                value={
                  asset.warranty_until
                    ? formatAssetDate(asset.warranty_until, locale)
                    : "—"
                }
              />
              <InfoRow
                label={t("assetsFieldInsuredUntil")}
                value={
                  asset.insured_until
                    ? formatAssetDate(asset.insured_until, locale)
                    : "—"
                }
              />
              <InfoRow
                label={t("assetsFieldInsuranceRef")}
                value={
                  asset.insurance_ref ? (
                    <code dir="ltr">{asset.insurance_ref}</code>
                  ) : (
                    "—"
                  )
                }
              />
            </dl>
          </CardContent>
        </Card>

        {asset.qr_payload && (
          <Card>
            <CardHeader>
              <CardTitle>{t("assetsSectionQr")}</CardTitle>
            </CardHeader>
            <CardContent>
              <div className="flex flex-wrap items-center justify-between gap-2">
                <code
                  dir="ltr"
                  className="max-w-full truncate rounded bg-muted px-2 py-1 text-xs"
                >
                  {asset.qr_payload}
                </code>
                <Button
                  type="button"
                  variant="outline"
                  size="touch"
                  onClick={() => void copyQr()}
                >
                  {copied ? t("assetsQrCopied") : t("assetsQrCopy")}
                </Button>
              </div>
            </CardContent>
          </Card>
        )}
      </div>
    </div>
  );
}
