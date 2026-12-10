"use client";

import type {
  Asset,
  AssetDisposalKind,
  AssetStatus,
} from "@falak/core/api/generated";
import {
  Alert,
  AlertDescription,
  AmountInput,
  Button,
  Field,
  FieldMessage,
  Input,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import { useState } from "react";
import ResponsiveSheet from "../../components/Sheet";
import { useI18n } from "../../lib/i18n";
import { useCan } from "../../shared/capabilities";
import { apiErrorMessageKey } from "../../shared/errors";
import type { PartyOption } from "../finance";
import type { SiteOption } from "../org";
import { useChangeAssetStatus, useMoveAsset } from "./api/assets";
import {
  ASSET_DISPOSAL_KINDS,
  allowedNextStatuses,
  assetStatusLabelKey,
  buildStatusInput,
  disposalKindLabelKey,
  parseTomanInputToMinorUnits,
} from "./model/assets";

export function AssetMoveSheet({
  asset,
  sites,
  parties,
  onClose,
}: {
  asset: Asset;
  sites: readonly SiteOption[];
  parties: readonly PartyOption[];
  onClose: () => void;
}) {
  const { t } = useI18n();
  const can = useCan();
  const movableSites = sites.filter(
    (s) => s.active && can("assets.move", { siteId: s.id }),
  );
  const [toSiteId, setToSiteId] = useState(asset.site_id);
  const [locationLabel, setLocationLabel] = useState(
    asset.location_label ?? "",
  );
  const [custodianPartyId, setCustodianPartyId] = useState(
    asset.custodian_party_id ?? "",
  );
  const [note, setNote] = useState("");
  const [saveError, setSaveError] = useState<string | null>(null);
  const move = useMoveAsset(asset.id);

  const submit = () => {
    if (move.isPending) return;
    setSaveError(null);
    const trimmedLoc = locationLabel.trim();
    move.mutate(
      {
        ...(toSiteId && toSiteId !== asset.site_id
          ? { to_site_id: toSiteId }
          : {}),
        location_label: trimmedLoc === "" ? null : trimmedLoc,
        custodian_party_id: custodianPartyId || null,
        expected_version: asset.version,
        ...(note.trim() ? { note: note.trim() } : {}),
      },
      {
        onSuccess: onClose,
        onError: (err) => setSaveError(t(apiErrorMessageKey(err))),
      },
    );
  };

  return (
    <ResponsiveSheet
      variant="full"
      title={t("assetsMoveTitle")}
      onClose={onClose}
      footer={
        <>
          <Button
            type="button"
            variant="outline"
            size="touch"
            onClick={onClose}
          >
            {t("cancel")}
          </Button>
          <Button
            type="button"
            size="touch"
            disabled={move.isPending}
            onClick={submit}
          >
            {t("assetsSaveConfirm")}
          </Button>
        </>
      }
    >
      <div className="flex flex-col gap-4">
        {saveError && (
          <p role="alert" className="m-0 text-sm text-destructive">
            {saveError}
          </p>
        )}
        {movableSites.length > 0 && (
          <Field label={t("assetsMoveToSite")} htmlFor="move-site">
            <Select value={toSiteId} onValueChange={setToSiteId}>
              <SelectTrigger id="move-site">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {movableSites.map((site) => (
                  <SelectItem key={site.id} value={site.id}>
                    {site.name}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </Field>
        )}
        <Field
          label={t("assetsMoveSameSiteKeepLocation")}
          htmlFor="move-location"
        >
          <Input
            id="move-location"
            maxLength={120}
            value={locationLabel}
            placeholder={t("assetsFieldLocationPlaceholder")}
            onChange={(e) => setLocationLabel(e.target.value)}
          />
        </Field>
        {parties.length > 0 && (
          <Field label={t("assetsFieldCustodian")} htmlFor="move-custodian">
            <Select
              value={custodianPartyId || "__none__"}
              onValueChange={(val) =>
                setCustodianPartyId(val === "__none__" ? "" : val)
              }
            >
              <SelectTrigger id="move-custodian">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="__none__">
                  {t("assetsFieldCustodianNone")}
                </SelectItem>
                {parties
                  .filter((p) => p.isActive)
                  .map((party) => (
                    <SelectItem key={party.id} value={party.id}>
                      {party.displayName}
                    </SelectItem>
                  ))}
              </SelectContent>
            </Select>
          </Field>
        )}
        <Field label={t("assetsFieldEditNote")} htmlFor="move-note">
          <Input
            id="move-note"
            maxLength={500}
            value={note}
            onChange={(e) => setNote(e.target.value)}
          />
        </Field>
      </div>
    </ResponsiveSheet>
  );
}

export function AssetStatusSheet({
  asset,
  parties,
  onClose,
}: {
  asset: Asset;
  parties: readonly PartyOption[];
  onClose: () => void;
}) {
  const { t, locale, localizeDigits } = useI18n();
  const can = useCan();
  const kitLocale = locale === "fa" ? "fa-IR" : "en-US";
  const canWrite = can("assets.write", { siteId: asset.site_id });
  const canDispose = can("assets.dispose", { siteId: asset.site_id });
  const options = allowedNextStatuses(asset.status, canWrite, canDispose);

  const [toStatus, setToStatus] = useState<AssetStatus | "">(options[0] ?? "");
  const [disposalKind, setDisposalKind] = useState<AssetDisposalKind>("sale");
  const [saleAmountToman, setSaleAmountToman] = useState("");
  const [buyerPartyId, setBuyerPartyId] = useState("");
  const [note, setNote] = useState("");
  const [attempted, setAttempted] = useState(false);
  const [saveError, setSaveError] = useState<string | null>(null);
  const changeStatus = useChangeAssetStatus(asset.id);

  const saleAmountInvalid =
    toStatus === "disposed" &&
    disposalKind === "sale" &&
    saleAmountToman.trim() !== "" &&
    Number.isNaN(parseTomanInputToMinorUnits(saleAmountToman));

  const submit = () => {
    setAttempted(true);
    if (!toStatus || saleAmountInvalid || changeStatus.isPending) return;
    setSaveError(null);
    changeStatus.mutate(
      buildStatusInput({
        toStatus,
        disposalKind: toStatus === "disposed" ? disposalKind : undefined,
        saleAmountToman,
        buyerPartyId,
        note,
        expectedVersion: asset.version,
      }),
      {
        onSuccess: onClose,
        onError: (err) => setSaveError(t(apiErrorMessageKey(err))),
      },
    );
  };

  return (
    <ResponsiveSheet
      variant="full"
      title={t("assetsStatusTitle")}
      onClose={onClose}
      footer={
        <>
          <Button
            type="button"
            variant="outline"
            size="touch"
            onClick={onClose}
          >
            {t("cancel")}
          </Button>
          <Button
            type="button"
            variant={toStatus === "disposed" ? "destructive" : "default"}
            size="touch"
            disabled={!toStatus || changeStatus.isPending}
            onClick={submit}
          >
            {t("assetsSaveConfirm")}
          </Button>
        </>
      }
    >
      <div className="flex flex-col gap-4">
        {saveError && (
          <p role="alert" className="m-0 text-sm text-destructive">
            {saveError}
          </p>
        )}

        <Field label={t("assetsStatusNext")} htmlFor="status-next" required>
          <Select
            value={toStatus || undefined}
            onValueChange={(v) => setToStatus(v as AssetStatus)}
          >
            <SelectTrigger id="status-next">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {options.map((st) => (
                <SelectItem key={st} value={st}>
                  {t(assetStatusLabelKey(st))}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </Field>

        {toStatus === "disposed" && (
          <>
            <Alert>
              <AlertDescription>{t("assetsDisposalWarning")}</AlertDescription>
            </Alert>

            <Field
              label={t("assetsDisposalKindLabel")}
              htmlFor="disposal-kind"
              required
            >
              <Select
                value={disposalKind}
                onValueChange={(v) => setDisposalKind(v as AssetDisposalKind)}
              >
                <SelectTrigger id="disposal-kind">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {ASSET_DISPOSAL_KINDS.map((kind) => (
                    <SelectItem key={kind} value={kind}>
                      {t(disposalKindLabelKey(kind))}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </Field>

            {disposalKind === "sale" && (
              <>
                <Alert>
                  <AlertDescription>
                    {t("assetsDisposalSaleHint")}
                  </AlertDescription>
                </Alert>
                <Field
                  label={t("assetsDisposalSaleAmount")}
                  htmlFor="disposal-sale-amount"
                >
                  <AmountInput
                    id="disposal-sale-amount"
                    mode="digits"
                    value={saleAmountToman}
                    onValueChange={setSaleAmountToman}
                    unit={t("toman")}
                    locale={kitLocale}
                    words={false}
                    size="touch"
                    placeholder={localizeDigits("0")}
                  />
                  {attempted && saleAmountInvalid && (
                    <FieldMessage variant="error">
                      {t("assetsValidationCost")}
                    </FieldMessage>
                  )}
                </Field>
                {parties.length > 0 && (
                  <Field
                    label={t("assetsDisposalSaleBuyer")}
                    htmlFor="disposal-buyer"
                  >
                    <Select
                      value={buyerPartyId || "__none__"}
                      onValueChange={(val) =>
                        setBuyerPartyId(val === "__none__" ? "" : val)
                      }
                    >
                      <SelectTrigger id="disposal-buyer">
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="__none__">
                          {t("assetsFieldCustodianNone")}
                        </SelectItem>
                        {parties
                          .filter((p) => p.isActive)
                          .map((party) => (
                            <SelectItem key={party.id} value={party.id}>
                              {party.displayName}
                            </SelectItem>
                          ))}
                      </SelectContent>
                    </Select>
                  </Field>
                )}
              </>
            )}
          </>
        )}

        <Field label={t("assetsFieldEditNote")} htmlFor="status-note">
          <Input
            id="status-note"
            maxLength={500}
            value={note}
            onChange={(e) => setNote(e.target.value)}
          />
        </Field>
      </div>
    </ResponsiveSheet>
  );
}
