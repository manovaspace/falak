"use client";

import type { AssetClass } from "@falak/core/api/generated";
import { Button } from "@manovaspace/ui";
import { useState } from "react";
import ResponsiveSheet from "../../components/Sheet";
import { useI18n } from "../../lib/i18n";
import { useCan } from "../../shared/capabilities";
import { apiErrorMessageKey } from "../../shared/errors";
import type { PartyOption } from "../finance";
import type { SiteOption } from "../org";
import { AssetFormFields } from "./AssetFormFields";
import { useCreateAsset } from "./api/assets";
import {
  type AssetFormErrors,
  type AssetFormValues,
  buildCreateAssetInput,
  emptyAssetForm,
  todayGregorian,
  validateAssetForm,
} from "./model/assets";

export type AssetCreateSheetProps = {
  open: boolean;
  onClose: () => void;
  onCreated: (id: string) => void;
  classes: readonly AssetClass[];
  sites: readonly SiteOption[];
  parties: readonly PartyOption[];
};

export function AssetCreateSheet({
  open,
  onClose,
  onCreated,
  classes,
  sites,
  parties,
}: AssetCreateSheetProps) {
  const { t } = useI18n();
  const can = useCan();
  const writableSites = sites.filter(
    (site) => site.active && can("assets.write", { siteId: site.id }),
  );
  const [form, setForm] = useState<AssetFormValues>(() => ({
    ...emptyAssetForm(todayGregorian()),
    siteId: writableSites.length === 1 ? (writableSites[0]?.id ?? "") : "",
    classId: classes.find((c) => c.is_active)?.id ?? "",
  }));
  const [attempted, setAttempted] = useState(false);
  const [saveError, setSaveError] = useState<string | null>(null);
  const create = useCreateAsset();

  if (!open) return null;

  const canCost = can("assets.cost.read", {
    siteId: form.siteId || undefined,
  });
  const errors: AssetFormErrors = validateAssetForm(form, {
    requireSite: true,
    checkCost: canCost,
  });

  const update = (patch: Partial<AssetFormValues>) => {
    setForm((prev) => ({ ...prev, ...patch }));
    setSaveError(null);
  };

  const errText = (key: keyof AssetFormValues) =>
    attempted && errors[key] ? t(errors[key]) : null;

  const submit = () => {
    setAttempted(true);
    if (Object.keys(errors).length > 0 || create.isPending) return;
    create.mutate(buildCreateAssetInput(form, canCost), {
      onSuccess: (created) => onCreated(created.id),
      onError: (err) => setSaveError(t(apiErrorMessageKey(err))),
    });
  };

  return (
    <ResponsiveSheet
      variant="full"
      title={t("assetsCreateTitle")}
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
            disabled={create.isPending}
            onClick={submit}
          >
            {t("assetsSaveConfirm")}
          </Button>
        </>
      }
    >
      <form
        className="flex flex-col gap-4"
        noValidate
        onSubmit={(event) => {
          event.preventDefault();
          submit();
        }}
      >
        {saveError && (
          <p role="alert" className="m-0 text-sm text-destructive">
            {saveError}
          </p>
        )}
        <AssetFormFields
          mode="create"
          form={form}
          onPatch={update}
          errText={errText}
          classes={classes}
          sites={writableSites}
          parties={parties}
          canCost={canCost}
          idPrefix="asset-create"
        />
      </form>
    </ResponsiveSheet>
  );
}
