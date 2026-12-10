"use client";

import type { AssetClass, AssetDraft } from "@falak/core/api/generated";
import {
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
import { OptionalWheelDatePicker } from "../../components/OptionalWheelDatePicker";
import ResponsiveSheet from "../../components/Sheet";
import { useI18n } from "../../lib/i18n";
import { apiErrorMessageKey } from "../../shared/errors";
import type { PartyOption } from "../finance";
import { useCompleteAssetDraft } from "./api/assets";

export function CompleteDraftSheet({
  draft,
  classes,
  parties,
  onClose,
  onCompleted,
}: {
  draft: AssetDraft;
  classes: readonly AssetClass[];
  parties: readonly PartyOption[];
  onClose: () => void;
  onCompleted: (assetId: string) => void;
}) {
  const { t } = useI18n();
  const [classId, setClassId] = useState(
    classes.find((c) => c.is_active)?.id ?? "",
  );
  const [name, setName] = useState(draft.description);
  const [brand, setBrand] = useState("");
  const [model, setModel] = useState("");
  const [serial, setSerial] = useState("");
  const [locationLabel, setLocationLabel] = useState("");
  const [custodianPartyId, setCustodianPartyId] = useState("");
  const [warrantyUntil, setWarrantyUntil] = useState("");
  const [attempted, setAttempted] = useState(false);
  const [saveError, setSaveError] = useState<string | null>(null);
  const complete = useCompleteAssetDraft();

  const submit = () => {
    setAttempted(true);
    if (!classId || complete.isPending) return;
    complete.mutate(
      {
        id: draft.id,
        body: {
          class_id: classId,
          name: name.trim() || null,
          brand: brand.trim() || null,
          model: model.trim() || null,
          serial: serial.trim() || null,
          location_label: locationLabel.trim() || null,
          custodian_party_id: custodianPartyId || null,
          warranty_until: warrantyUntil || null,
        },
      },
      {
        onSuccess: (asset) => onCompleted(asset.id),
        onError: (err) => setSaveError(t(apiErrorMessageKey(err))),
      },
    );
  };

  return (
    <ResponsiveSheet
      variant="full"
      title={t("assetsDraftCompleteTitle")}
      subtitle={t("assetsDraftCompleteHint")}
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
            disabled={complete.isPending}
            onClick={submit}
          >
            {t("assetsDraftCompleteAction")}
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
        <div className="grid grid-cols-1 gap-3.5 sm:grid-cols-2">
          <Field label={t("assetsFieldClass")} htmlFor="draft-class" required>
            <Select value={classId || undefined} onValueChange={setClassId}>
              <SelectTrigger id="draft-class">
                <SelectValue placeholder={t("assetsFieldClass")} />
              </SelectTrigger>
              <SelectContent>
                {classes
                  .filter((c) => c.is_active)
                  .map((cls) => (
                    <SelectItem key={cls.id} value={cls.id}>
                      {cls.name}
                    </SelectItem>
                  ))}
              </SelectContent>
            </Select>
            {attempted && !classId && (
              <FieldMessage variant="error">
                {t("assetsValidationRequired")}
              </FieldMessage>
            )}
          </Field>

          <Field label={t("assetsFieldName")} htmlFor="draft-name">
            <Input
              id="draft-name"
              maxLength={160}
              value={name}
              onChange={(e) => setName(e.target.value)}
            />
          </Field>

          <Field label={t("assetsFieldLocation")} htmlFor="draft-location">
            <Input
              id="draft-location"
              maxLength={120}
              value={locationLabel}
              placeholder={t("assetsFieldLocationPlaceholder")}
              onChange={(e) => setLocationLabel(e.target.value)}
            />
          </Field>

          {parties.length > 0 && (
            <Field label={t("assetsFieldCustodian")} htmlFor="draft-custodian">
              <Select
                value={custodianPartyId || "__none__"}
                onValueChange={(v) =>
                  setCustodianPartyId(v === "__none__" ? "" : v)
                }
              >
                <SelectTrigger id="draft-custodian">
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

          <Field label={t("assetsFieldBrand")} htmlFor="draft-brand">
            <Input
              id="draft-brand"
              maxLength={120}
              value={brand}
              onChange={(e) => setBrand(e.target.value)}
            />
          </Field>

          <Field label={t("assetsFieldModel")} htmlFor="draft-model">
            <Input
              id="draft-model"
              maxLength={120}
              value={model}
              onChange={(e) => setModel(e.target.value)}
            />
          </Field>

          <Field label={t("assetsFieldSerial")} htmlFor="draft-serial">
            <Input
              id="draft-serial"
              dir="ltr"
              maxLength={120}
              value={serial}
              onChange={(e) => setSerial(e.target.value)}
            />
          </Field>

          <Field label={t("assetsFieldWarrantyUntil")}>
            <OptionalWheelDatePicker
              value={warrantyUntil}
              placeholder={t("assetsFieldWarrantyUntil")}
              onChange={setWarrantyUntil}
            />
          </Field>
        </div>
      </div>
    </ResponsiveSheet>
  );
}
