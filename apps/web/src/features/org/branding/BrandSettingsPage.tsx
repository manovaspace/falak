"use client";

import {
  Button,
  DataValue,
  Input,
  iconProps,
  LockIcon,
  Spinner,
} from "@manovaspace/ui";
import { useEffect, useId, useRef, useState } from "react";
import { useWatch } from "react-hook-form";
import { FormControlField, FormRootError } from "../../../components/forms";
import { useAuthState, usePermissions } from "../../../lib/auth";
import {
  brandingColorError,
  brandTextContrast,
  DEFAULT_BRAND_PRIMARY,
  deriveBrandingTheme,
  normalizeBrandColor,
} from "../../../lib/branding/palette";
import { useI18n } from "../../../lib/i18n";
import { useShellTitle } from "../../../lib/shell-title";
import { applyServerErrors, useZodForm } from "../../../shared/forms";
import {
  useBranding,
  useBrandingImages,
  useDeleteBrandingAsset,
  useSaveBranding,
  useUploadBrandingAsset,
} from "../api/branding";
import {
  brandFormDefaults,
  brandFormSchema,
  toBrandInput,
} from "../model/brand-form";
import { BRANDING_ERROR_OPTIONS } from "../model/branding";
import { AssetField, ColorField } from "./BrandFields";
import BrandPreview from "./BrandPreview";

function BrandSettings() {
  const { locale, t } = useI18n();
  useShellTitle(t("brandSettingsOpen"));
  const branding = useBranding(true);
  const { session } = useAuthState();
  const orgId = session?.org?.id ?? null;
  const images = useBrandingImages(branding.data ?? null, orgId);
  const save = useSaveBranding();
  const uploadLogo = useUploadBrandingAsset("logo");
  const uploadIcon = useUploadBrandingAsset("icon");
  const removeLogo = useDeleteBrandingAsset("logo");
  const removeIcon = useDeleteBrandingAsset("icon");

  const { form, submit } = useZodForm(brandFormSchema, {
    defaultValues: brandFormDefaults(branding.data),
    reValidateMode: "onSubmit",
  });
  const hydrated = useRef(false);
  const [saved, setSaved] = useState(false);
  const nameId = useId();
  const primaryId = useId();
  const primary =
    useWatch({ control: form.control, name: "primary" }) ??
    DEFAULT_BRAND_PRIMARY;

  const touch = () => {
    setSaved(false);
    form.clearErrors("root");
    if (save.isError) save.reset();
  };

  useEffect(() => {
    if (hydrated.current || !branding.data) return;
    form.reset(brandFormDefaults(branding.data));
    hydrated.current = true;
  }, [branding.data, form]);

  const normalizedPrimary = normalizeBrandColor(primary);
  const primaryValidation = brandingColorError(primary);
  const theme =
    deriveBrandingTheme(normalizedPrimary ?? DEFAULT_BRAND_PRIMARY) ??
    deriveBrandingTheme(DEFAULT_BRAND_PRIMARY);

  const primaryError =
    primaryValidation === "invalid_color"
      ? t("brandInvalidColor")
      : primaryValidation === "color_low_contrast"
        ? t("brandColorLowContrast")
        : undefined;
  const canSave = primaryValidation === null && !save.isPending;

  const onSubmit = submit(async (fields) => {
    const input = toBrandInput(fields);
    if (!canSave || !input) return;
    setSaved(false);
    try {
      await save.mutateAsync(input);
      setSaved(true);
    } catch (cause) {
      applyServerErrors(form, cause, BRANDING_ERROR_OPTIONS);
    }
  });

  if (branding.isPending && !branding.data) {
    return (
      <p className="flex items-center gap-2 text-sm text-muted-foreground">
        <Spinner size="sm" />
        {t("loading")}
      </p>
    );
  }

  if (branding.isError && !branding.data) {
    return (
      <div className="grid gap-2">
        <p role="alert" className="m-0 text-sm text-destructive">
          {t("brandLoadingFailed")}
        </p>
        <Button
          type="button"
          variant="secondary"
          size="touch"
          className="w-fit"
          onClick={() => void branding.refetch()}
        >
          {t("retry")}
        </Button>
      </div>
    );
  }

  return (
    <div className="pt-1 pb-28 lg:pb-4">
      <div className="mx-auto grid max-w-2xl gap-6">
        <p className="m-0 text-sm text-muted-foreground">
          {t("brandSettingsHint")}
        </p>

        <div className="grid gap-6 md:grid-cols-2">
          <form
            className="grid content-start gap-5"
            onSubmit={(event) => {
              event.preventDefault();
              void onSubmit(event);
            }}
            noValidate
          >
            <FormControlField
              control={form.control}
              name="name"
              label={t("brandDisplayName")}
              htmlFor={nameId}
              hint={t("brandDisplayNameHint")}
            >
              {(field) => (
                <Input
                  id={nameId}
                  size="touch"
                  ref={field.ref}
                  value={field.value}
                  maxLength={60}
                  placeholder={t("brandDisplayNamePlaceholder")}
                  onChange={(event) => {
                    field.onChange(event);
                    touch();
                  }}
                  onBlur={field.onBlur}
                />
              )}
            </FormControlField>

            <FormControlField control={form.control} name="primary">
              {(field) => (
                <ColorField
                  id={primaryId}
                  label={t("brandPrimary")}
                  value={field.value}
                  onChange={(value) => {
                    field.onChange(value);
                    touch();
                  }}
                  error={primaryError}
                  hint={
                    <>
                      {t("brandContrast")}:{" "}
                      {normalizedPrimary ? (
                        <>
                          <DataValue
                            value={Number(
                              brandTextContrast(normalizedPrimary).toFixed(2),
                            )}
                            locale={locale === "fa" ? "fa-IR" : "en-US"}
                            format={{
                              minimumFractionDigits: 2,
                              maximumFractionDigits: 2,
                            }}
                          />
                          :1
                        </>
                      ) : (
                        "—"
                      )}
                    </>
                  }
                />
              )}
            </FormControlField>

            <div className="grid gap-2">
              <AssetField
                kind="logo"
                label={t("brandLogo")}
                hint={t("brandLogoHint")}
                savedUrl={images.logo}
                displayName={branding.data?.display_name ?? null}
                upload={uploadLogo.mutateAsync}
                remove={removeLogo.mutateAsync}
              />
              <AssetField
                kind="icon"
                label={t("brandIcon")}
                hint={t("brandIconHint")}
                savedUrl={images.icon}
                displayName={branding.data?.display_name ?? null}
                upload={uploadIcon.mutateAsync}
                remove={removeIcon.mutateAsync}
              />
            </div>

            <div aria-live="polite" className="min-h-5">
              <FormRootError
                control={form.control}
                className="m-0 text-sm text-destructive"
              />
              {saved && (
                <p className="m-0 text-sm font-medium text-status-success">
                  {t("brandSaved")}
                </p>
              )}
            </div>

            <Button type="submit" size="touch" disabled={!canSave}>
              {save.isPending && <Spinner size="sm" />}
              {t("brandSave")}
            </Button>
          </form>

          {theme && <BrandPreview theme={theme} />}
        </div>
      </div>
    </div>
  );
}

function ForbiddenBrand() {
  const { locale, t } = useI18n();
  return (
    <section
      role="alert"
      aria-labelledby="brand-forbidden-title"
      className="mx-auto flex min-h-96 w-full max-w-md flex-col items-center justify-center gap-4 text-center"
    >
      <span className="flex size-14 items-center justify-center rounded-full bg-muted text-muted-foreground">
        <LockIcon {...iconProps({ size: "xl" })} aria-hidden="true" />
      </span>
      <div className="space-y-2">
        <h2
          id="brand-forbidden-title"
          className="text-xl font-bold tracking-tight text-foreground sm:text-2xl"
        >
          {t("brandNoAccessTitle")}
        </h2>
        <p className="text-sm text-muted-foreground">
          {t("brandNoAccessHint")}
        </p>
      </div>
      <p className="m-0 text-xs font-semibold text-muted-foreground">
        <DataValue value={403} locale={locale === "fa" ? "fa-IR" : "en-US"} />
      </p>
    </section>
  );
}

export default function BrandSettingsPage() {
  const permissions = usePermissions();
  if (!permissions.has("settings.branding.manage")) return <ForbiddenBrand />;
  return <BrandSettings />;
}
