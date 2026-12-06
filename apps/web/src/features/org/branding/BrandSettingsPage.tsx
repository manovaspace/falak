"use client";

import {
  Button,
  DataValue,
  Field,
  Input,
  LockIcon,
  Spinner,
} from "@manovaspace/ui";
import { type FormEvent, useEffect, useId, useState } from "react";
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
import {
  useBranding,
  useBrandingImages,
  useDeleteBrandingAsset,
  useSaveBranding,
  useUploadBrandingAsset,
} from "../api/branding";
import { brandingErrorKey } from "../model/branding";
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

  const [name, setName] = useState("");
  const [primary, setPrimary] = useState(DEFAULT_BRAND_PRIMARY);
  const [hydrated, setHydrated] = useState(false);
  const [saved, setSaved] = useState(false);
  const nameId = useId();
  const primaryId = useId();

  const touch = () => {
    setSaved(false);
    if (save.isError) save.reset();
  };

  useEffect(() => {
    if (hydrated || !branding.data) return;
    setName(branding.data.display_name ?? "");
    setPrimary(branding.data.primary ?? DEFAULT_BRAND_PRIMARY);
    setHydrated(true);
  }, [branding.data, hydrated]);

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

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (!canSave || !normalizedPrimary) return;
    setSaved(false);
    try {
      await save.mutateAsync({
        display_name: name.trim() || null,
        primary: normalizedPrimary,
        accent: null,
      });
      setSaved(true);
    } catch {}
  };

  if (branding.isPending && !branding.data) {
    return (
      <p className="flex items-center gap-2 text-sm text-muted-foreground">
        <Spinner className="size-4" />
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
          className="min-h-11 w-fit"
          onClick={() => void branding.refetch()}
        >
          {t("retry")}
        </Button>
      </div>
    );
  }

  return (
    <div className="page !pt-1 !pb-28 lg:!pb-4">
      <div className="mx-auto grid max-w-2xl gap-6">
        <p className="m-0 text-sm text-muted-foreground">
          {t("brandSettingsHint")}
        </p>

        <div className="grid gap-6 md:grid-cols-2">
          <form className="grid content-start gap-5" onSubmit={submit}>
            <Field
              label={t("brandDisplayName")}
              htmlFor={nameId}
              hint={t("brandDisplayNameHint")}
            >
              <Input
                id={nameId}
                size="touch"
                value={name}
                maxLength={60}
                placeholder={t("brandDisplayNamePlaceholder")}
                onChange={(event) => {
                  setName(event.target.value);
                  touch();
                }}
              />
            </Field>

            <ColorField
              id={primaryId}
              label={t("brandPrimary")}
              value={primary}
              onChange={(value) => {
                setPrimary(value);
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
              {save.isError && (
                <p role="alert" className="m-0 text-sm text-destructive">
                  {t(brandingErrorKey(save.error))}
                </p>
              )}
              {saved && (
                <p className="m-0 text-sm font-medium text-status-success">
                  {t("brandSaved")}
                </p>
              )}
            </div>

            <Button type="submit" className="min-h-11" disabled={!canSave}>
              {save.isPending && <Spinner className="size-4" />}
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
        <LockIcon className="size-7" aria-hidden="true" />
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
