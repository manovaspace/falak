"use client";

import type {
  AssetAcquisition,
  AssetClass,
  AssetOwnership,
} from "@falak/core/api/generated";
import {
  AmountInput,
  Field,
  FieldMessage,
  Input,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import { Textarea, WheelDatePicker } from "@manovaspace/ui/experimental";
import { OptionalWheelDatePicker } from "../../components/OptionalWheelDatePicker";
import { useI18n } from "../../lib/i18n";
import type { PartyOption } from "../finance";
import type { SiteOption } from "../org";
import {
  ASSET_ACQUISITIONS,
  ASSET_OWNERSHIPS,
  type AssetFormErrors,
  type AssetFormValues,
  acquisitionLabelKey,
  ownershipLabelKey,
} from "./model/assets";

export function AssetFormFields({
  mode,
  form,
  onPatch,
  errText,
  classes,
  sites,
  parties,
  canCost,
  idPrefix,
}: {
  mode: "create" | "edit";
  form: AssetFormValues;
  onPatch: (patch: Partial<AssetFormValues>) => void;
  errText: (key: keyof AssetFormValues) => string | null;
  classes: readonly AssetClass[];
  sites?: readonly SiteOption[];
  parties?: readonly PartyOption[];
  canCost: boolean;
  idPrefix: string;
}) {
  const { t, locale, localizeDigits } = useI18n();
  const kitLocale = locale === "fa" ? "fa-IR" : "en-US";
  const classOptions =
    mode === "create" ? classes.filter((c) => c.is_active) : classes;

  return (
    <>
      <div className="grid grid-cols-1 gap-3.5 sm:grid-cols-2">
        <Field
          label={t("assetsFieldCode")}
          htmlFor={`${idPrefix}-code`}
          required
        >
          <Input
            id={`${idPrefix}-code`}
            dir="ltr"
            maxLength={40}
            value={form.code}
            onChange={(e) => onPatch({ code: e.target.value })}
          />
          {errText("code") && (
            <FieldMessage variant="error">{errText("code")}</FieldMessage>
          )}
        </Field>

        <Field
          label={t("assetsFieldName")}
          htmlFor={`${idPrefix}-name`}
          required
        >
          <Input
            id={`${idPrefix}-name`}
            maxLength={160}
            value={form.name}
            onChange={(e) => onPatch({ name: e.target.value })}
          />
          {errText("name") && (
            <FieldMessage variant="error">{errText("name")}</FieldMessage>
          )}
        </Field>

        <Field
          label={t("assetsFieldClass")}
          htmlFor={`${idPrefix}-class`}
          required
        >
          <Select
            value={form.classId || undefined}
            onValueChange={(classId) => onPatch({ classId })}
          >
            <SelectTrigger id={`${idPrefix}-class`}>
              <SelectValue placeholder={t("assetsFieldClass")} />
            </SelectTrigger>
            <SelectContent>
              {classOptions.map((cls) => (
                <SelectItem key={cls.id} value={cls.id}>
                  {cls.name}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          {errText("classId") && (
            <FieldMessage variant="error">{errText("classId")}</FieldMessage>
          )}
        </Field>

        {mode === "create" && sites && (
          <Field
            label={t("assetsFieldSite")}
            htmlFor={`${idPrefix}-site`}
            required
          >
            <Select
              value={form.siteId || undefined}
              onValueChange={(siteId) => onPatch({ siteId })}
            >
              <SelectTrigger id={`${idPrefix}-site`}>
                <SelectValue placeholder={t("assetsFieldSite")} />
              </SelectTrigger>
              <SelectContent>
                {sites.map((site) => (
                  <SelectItem key={site.id} value={site.id}>
                    {site.name}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
            {errText("siteId") && (
              <FieldMessage variant="error">{errText("siteId")}</FieldMessage>
            )}
          </Field>
        )}

        <Field
          label={t("assetsFieldOwnership")}
          htmlFor={`${idPrefix}-ownership`}
          required
        >
          <Select
            value={form.ownership}
            onValueChange={(value) =>
              onPatch({ ownership: value as AssetOwnership })
            }
          >
            <SelectTrigger id={`${idPrefix}-ownership`}>
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {ASSET_OWNERSHIPS.map((opt) => (
                <SelectItem key={opt} value={opt}>
                  {t(ownershipLabelKey(opt))}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </Field>

        <Field
          label={t("assetsFieldAcquisition")}
          htmlFor={`${idPrefix}-acquisition`}
          required
        >
          <Select
            value={form.acquisition}
            onValueChange={(value) =>
              onPatch({ acquisition: value as AssetAcquisition })
            }
          >
            <SelectTrigger id={`${idPrefix}-acquisition`}>
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {ASSET_ACQUISITIONS.map((opt) => (
                <SelectItem key={opt} value={opt}>
                  {t(acquisitionLabelKey(opt))}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </Field>

        <Field
          label={t("assetsFieldAcquiredOn")}
          htmlFor={`${idPrefix}-acquired-on`}
          required
        >
          <div id={`${idPrefix}-acquired-on`}>
            <WheelDatePicker
              placeholder={t("assetsFieldAcquiredOn")}
              value={form.acquiredOn || undefined}
              onValueChange={(acquiredOn) => onPatch({ acquiredOn })}
              className="w-full"
            />
          </div>
          {errText("acquiredOn") && (
            <FieldMessage variant="error">{errText("acquiredOn")}</FieldMessage>
          )}
        </Field>

        <Field
          label={t("assetsFieldQuantity")}
          htmlFor={`${idPrefix}-quantity`}
        >
          <Input
            id={`${idPrefix}-quantity`}
            dir="ltr"
            inputMode="numeric"
            value={form.quantity}
            onChange={(e) => onPatch({ quantity: e.target.value })}
          />
          {errText("quantity") && (
            <FieldMessage variant="error">{errText("quantity")}</FieldMessage>
          )}
        </Field>

        {canCost && (
          <Field label={t("assetsFieldCost")} htmlFor={`${idPrefix}-cost`}>
            <AmountInput
              id={`${idPrefix}-cost`}
              mode="digits"
              value={form.costToman}
              onValueChange={(costToman) => onPatch({ costToman })}
              unit={t("toman")}
              locale={kitLocale}
              words={false}
              size="touch"
              placeholder={localizeDigits("0")}
            />
            {errText("costToman") && (
              <FieldMessage variant="error">
                {errText("costToman")}
              </FieldMessage>
            )}
          </Field>
        )}

        {mode === "create" && (
          <Field
            label={t("assetsFieldLocation")}
            htmlFor={`${idPrefix}-location`}
          >
            <Input
              id={`${idPrefix}-location`}
              maxLength={120}
              value={form.locationLabel}
              placeholder={t("assetsFieldLocationPlaceholder")}
              onChange={(e) => onPatch({ locationLabel: e.target.value })}
            />
          </Field>
        )}

        {mode === "create" && parties && parties.length > 0 && (
          <Field
            label={t("assetsFieldCustodian")}
            htmlFor={`${idPrefix}-custodian`}
          >
            <Select
              value={form.custodianPartyId || "__none__"}
              onValueChange={(val) =>
                onPatch({ custodianPartyId: val === "__none__" ? "" : val })
              }
            >
              <SelectTrigger id={`${idPrefix}-custodian`}>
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

        <Field label={t("assetsFieldBrand")} htmlFor={`${idPrefix}-brand`}>
          <Input
            id={`${idPrefix}-brand`}
            maxLength={120}
            value={form.brand}
            onChange={(e) => onPatch({ brand: e.target.value })}
          />
        </Field>

        <Field label={t("assetsFieldModel")} htmlFor={`${idPrefix}-model`}>
          <Input
            id={`${idPrefix}-model`}
            maxLength={120}
            value={form.model}
            onChange={(e) => onPatch({ model: e.target.value })}
          />
        </Field>

        <Field label={t("assetsFieldSerial")} htmlFor={`${idPrefix}-serial`}>
          <Input
            id={`${idPrefix}-serial`}
            dir="ltr"
            maxLength={120}
            value={form.serial}
            onChange={(e) => onPatch({ serial: e.target.value })}
          />
        </Field>

        <Field label={t("assetsFieldWarrantyUntil")}>
          <OptionalWheelDatePicker
            value={form.warrantyUntil}
            placeholder={t("assetsFieldWarrantyUntil")}
            onChange={(warrantyUntil) => onPatch({ warrantyUntil })}
          />
        </Field>

        <Field label={t("assetsFieldInsuredUntil")}>
          <OptionalWheelDatePicker
            value={form.insuredUntil}
            placeholder={t("assetsFieldInsuredUntil")}
            onChange={(insuredUntil) => onPatch({ insuredUntil })}
          />
        </Field>

        <Field
          label={t("assetsFieldInsuranceRef")}
          htmlFor={`${idPrefix}-ins-ref`}
        >
          <Input
            id={`${idPrefix}-ins-ref`}
            dir="ltr"
            maxLength={120}
            value={form.insuranceRef}
            onChange={(e) => onPatch({ insuranceRef: e.target.value })}
          />
        </Field>
      </div>

      <Field label={t("assetsFieldNotes")} htmlFor={`${idPrefix}-notes`}>
        <Textarea
          id={`${idPrefix}-notes`}
          maxLength={2000}
          value={form.notes}
          onChange={(e) => onPatch({ notes: e.target.value })}
        />
      </Field>
    </>
  );
}

export type { AssetFormErrors };
