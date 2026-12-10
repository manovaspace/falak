"use client";

import type { Asset, AssetClass } from "@falak/core/api/generated";
import { Button, Field, Input } from "@manovaspace/ui";
import { useState } from "react";
import ResponsiveSheet from "../../components/Sheet";
import { useI18n } from "../../lib/i18n";
import { useCan } from "../../shared/capabilities";
import { apiErrorMessageKey } from "../../shared/errors";
import { AssetFormFields } from "./AssetFormFields";
import { useUpdateAsset } from "./api/assets";
import {
  type AssetFormValues,
  assetToFormValues,
  validateAssetForm,
} from "./model/assets";
import { buildPatchAssetInput } from "./model/patch";

export function AssetEditSheet({
  asset,
  classes,
  onClose,
}: {
  asset: Asset;
  classes: readonly AssetClass[];
  onClose: () => void;
}) {
  const { t } = useI18n();
  const can = useCan();
  const canCost =
    !asset.cost_masked && can("assets.cost.read", { siteId: asset.site_id });
  const [form, setForm] = useState<AssetFormValues>(() =>
    assetToFormValues(asset),
  );
  const [editNote, setEditNote] = useState("");
  const [attempted, setAttempted] = useState(false);
  const [saveError, setSaveError] = useState<string | null>(null);
  const updateAsset = useUpdateAsset(asset.id);

  const errors = validateAssetForm(form, {
    requireSite: false,
    checkCost: canCost,
  });

  const patchForm = (patch: Partial<AssetFormValues>) => {
    setForm((prev) => ({ ...prev, ...patch }));
    setSaveError(null);
  };

  const errText = (key: keyof AssetFormValues) =>
    attempted && errors[key] ? t(errors[key]) : null;

  const submit = () => {
    setAttempted(true);
    if (Object.keys(errors).length > 0 || updateAsset.isPending) return;
    updateAsset.mutate(
      buildPatchAssetInput(form, asset.version, editNote, canCost),
      {
        onSuccess: onClose,
        onError: (err) => setSaveError(t(apiErrorMessageKey(err))),
      },
    );
  };

  return (
    <ResponsiveSheet
      variant="full"
      title={t("assetsEditTitle")}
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
            disabled={updateAsset.isPending}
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
        <AssetFormFields
          mode="edit"
          form={form}
          onPatch={patchForm}
          errText={errText}
          classes={classes}
          canCost={canCost}
          idPrefix="asset-edit"
        />
        <Field label={t("assetsFieldEditNote")} htmlFor="edit-change-note">
          <Input
            id="edit-change-note"
            maxLength={500}
            value={editNote}
            onChange={(e) => setEditNote(e.target.value)}
          />
        </Field>
      </div>
    </ResponsiveSheet>
  );
}
