"use client";

import {
  Button,
  DataValue,
  FieldMessage,
  Input,
  Label,
  LockIcon,
  Spinner,
} from "@manovaspace/ui";
import {
  type ChangeEvent,
  type FormEvent,
  useEffect,
  useId,
  useRef,
  useState,
} from "react";
import { useAuthState, usePermissions } from "../../lib/auth";
import {
  BRANDING_FILE_ACCEPT,
  type BrandingFileError,
  brandingFileErrorKey,
  isSquareRasterIcon,
  validateBrandingFile,
} from "../../lib/branding/assets";
import {
  brandTextContrast,
  colorInputValue,
  DEFAULT_BRAND_PRIMARY,
  deriveBrandingTheme,
  normalizeBrandColor,
} from "../../lib/branding/palette";
import {
  brandingAssetRemoveErrorKey,
  brandingErrorKey,
  useBranding,
  useBrandingImages,
  useDeleteBrandingAsset,
  useSaveBranding,
  useUploadBrandingAsset,
} from "../../lib/data/branding";
import { type MessageKey, useI18n } from "../../lib/i18n";
import TenantLogo from "../TenantLogo";
import BrandPreview from "./BrandPreview";

type AssetKind = "logo" | "icon";

function AssetField({
  kind,
  label,
  hint,
  savedUrl,
  displayName,
  upload,
  remove,
  uploadErrorKey,
  removeErrorKey,
}: {
  kind: AssetKind;
  label: string;
  hint: string;
  savedUrl: string | null;
  displayName: string | null;
  upload: (file: File) => Promise<unknown>;
  remove: () => Promise<unknown>;
  uploadErrorKey: MessageKey | null;
  removeErrorKey: MessageKey | null;
}) {
  const { t } = useI18n();
  const inputRef = useRef<HTMLInputElement>(null);
  const [localUrl, setLocalUrl] = useState<string | null>(null);
  const [error, setError] = useState<BrandingFileError | null>(null);
  const [busy, setBusy] = useState(false);
  const [removing, setRemoving] = useState(false);

  useEffect(() => {
    return () => {
      if (localUrl) URL.revokeObjectURL(localUrl);
    };
  }, [localUrl]);

  const previewUrl = localUrl ?? savedUrl;
  const errorKey: MessageKey | null = error
    ? brandingFileErrorKey(error)
    : (uploadErrorKey ?? removeErrorKey);

  const choose = async (event: ChangeEvent<HTMLInputElement>) => {
    const file = event.target.files?.[0];
    event.target.value = "";
    if (!file) return;
    setError(null);
    const invalid = validateBrandingFile(kind, file);
    if (invalid) {
      setError(invalid);
      return;
    }
    if (kind === "icon" && !(await isSquareRasterIcon(file))) {
      setError("brandIconNotSquare");
      return;
    }
    setLocalUrl(URL.createObjectURL(file));
    setBusy(true);
    try {
      await upload(file);
    } catch {
      setLocalUrl(null);
    } finally {
      setBusy(false);
    }
  };

  const reset = async () => {
    setRemoving(true);
    setError(null);
    try {
      await remove();
      setLocalUrl(null);
    } catch {
      // Handled via removeErrorKey from mutation state
    } finally {
      setRemoving(false);
    }
  };

  return (
    <div className="grid gap-2 rounded-xl border border-border bg-card p-3">
      <div className="flex min-h-11 items-center gap-3">
        <div className="flex size-12 shrink-0 items-center justify-center rounded-lg bg-muted">
          {previewUrl ? (
            <img
              src={previewUrl}
              alt=""
              className="max-h-10 max-w-10 object-contain"
            />
          ) : kind === "logo" ? (
            <TenantLogo displayName={displayName} className="size-8 shrink-0" />
          ) : (
            <img src="/brand/falak-favicon.svg" alt="" className="size-8" />
          )}
        </div>
        <div className="min-w-0 flex-1">
          <p className="m-0 text-sm font-semibold">{label}</p>
          <p className="m-0 text-xs text-muted-foreground">{hint}</p>
        </div>
      </div>

      <input
        ref={inputRef}
        type="file"
        accept={BRANDING_FILE_ACCEPT}
        className="hidden"
        onChange={(event) => void choose(event)}
      />
      <div className="flex flex-wrap gap-2">
        <Button
          type="button"
          variant="secondary"
          className="min-h-11"
          disabled={busy}
          onClick={() => inputRef.current?.click()}
        >
          {busy && <Spinner className="size-4" />}
          {previewUrl ? t("brandReplace") : t("brandUpload")}
        </Button>
        {(savedUrl || localUrl) && (
          <Button
            type="button"
            variant="ghost"
            className="min-h-11 text-destructive hover:bg-destructive/10"
            disabled={removing}
            onClick={() => void reset()}
          >
            {removing && <Spinner className="size-4" />}
            {t("brandRemove")}
          </Button>
        )}
      </div>
      {errorKey && <FieldMessage>{t(errorKey)}</FieldMessage>}
    </div>
  );
}

function ColorField({
  id,
  label,
  hint,
  value,
  onChange,
  error,
}: {
  id: string;
  label: string;
  hint?: string;
  value: string;
  onChange: (value: string) => void;
  error?: string;
}) {
  const { t } = useI18n();
  const pickerId = `${id}-picker`;
  return (
    <div className="grid gap-1.5">
      <Label htmlFor={pickerId}>{label}</Label>
      <div className="flex items-end gap-2">
        <Input
          id={pickerId}
          type="color"
          aria-label={label}
          value={colorInputValue(value)}
          onChange={(event) => onChange(event.target.value)}
          className="size-12 shrink-0 p-1"
        />
        <div className="min-w-0 flex-1">
          <Label
            htmlFor={id}
            className="mb-1 block text-xs text-muted-foreground"
          >
            {t("brandHex")}
          </Label>
          <Input
            id={id}
            dir="ltr"
            spellCheck={false}
            autoComplete="off"
            value={value}
            placeholder={DEFAULT_BRAND_PRIMARY.toUpperCase()}
            onChange={(event) => onChange(event.target.value)}
            aria-invalid={error ? true : undefined}
            className="font-mono"
          />
        </div>
      </div>
      {hint && <p className="m-0 text-xs text-muted-foreground">{hint}</p>}
      {error && <FieldMessage>{error}</FieldMessage>}
    </div>
  );
}

function BrandSettings() {
  const { locale, t } = useI18n();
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
  const [accent, setAccent] = useState("");
  const [hydrated, setHydrated] = useState(false);
  const [saved, setSaved] = useState(false);
  const nameId = useId();
  const primaryId = useId();
  const accentId = useId();

  const touch = () => {
    setSaved(false);
    if (save.isError) save.reset();
  };

  useEffect(() => {
    if (hydrated || !branding.data) return;
    setName(branding.data.display_name ?? "");
    setPrimary(branding.data.primary ?? DEFAULT_BRAND_PRIMARY);
    setAccent(branding.data.accent ?? "");
    setHydrated(true);
  }, [branding.data, hydrated]);

  const normalizedPrimary = normalizeBrandColor(primary);
  const normalizedAccent = accent.trim() ? normalizeBrandColor(accent) : null;
  const primaryInvalid = !normalizedPrimary;
  const primaryLowContrast =
    !primaryInvalid && brandTextContrast(normalizedPrimary) < 4.5;
  const accentInvalid = accent.trim() !== "" && !normalizedAccent;
  const accentLowContrast = normalizedAccent
    ? brandTextContrast(normalizedAccent) < 3
    : false;
  const theme =
    deriveBrandingTheme(
      normalizedPrimary ?? DEFAULT_BRAND_PRIMARY,
      normalizedAccent,
    ) ?? deriveBrandingTheme(DEFAULT_BRAND_PRIMARY);

  const primaryError = primaryInvalid
    ? t("brandInvalidColor")
    : primaryLowContrast
      ? t("brandColorLowContrast")
      : undefined;
  const accentError = accentInvalid
    ? t("brandInvalidColor")
    : accentLowContrast
      ? t("brandAccentLowContrast")
      : undefined;
  const canSave =
    !primaryInvalid &&
    !primaryLowContrast &&
    !accentInvalid &&
    !accentLowContrast &&
    !save.isPending;

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (!canSave || !normalizedPrimary) return;
    setSaved(false);
    try {
      await save.mutateAsync({
        display_name: name.trim() || null,
        primary: normalizedPrimary,
        accent: normalizedAccent,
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
    <div className="page grid gap-6">
      <header className="grid gap-1">
        <h1 className="m-0 text-2xl font-bold tracking-tight sm:text-3xl">
          {t("brandSettingsOpen")}
        </h1>
        <p className="m-0 text-sm text-muted-foreground">
          {t("brandSettingsHint")}
        </p>
      </header>

      <div className="grid gap-6 md:grid-cols-2">
        <form className="grid content-start gap-4" onSubmit={submit}>
          <div className="grid gap-1.5">
            <Label htmlFor={nameId}>{t("brandDisplayName")}</Label>
            <Input
              id={nameId}
              value={name}
              maxLength={60}
              placeholder={t("brandDisplayNamePlaceholder")}
              onChange={(event) => {
                setName(event.target.value);
                touch();
              }}
            />
            <p className="m-0 text-xs text-muted-foreground">
              {t("brandDisplayNameHint")}
            </p>
          </div>

          <ColorField
            id={primaryId}
            label={t("brandPrimary")}
            value={primary}
            onChange={(value) => {
              setPrimary(value);
              touch();
            }}
            error={primaryError}
          />
          <p className="m-0 text-xs text-muted-foreground">
            {t("brandContrast")}:{" "}
            <span className="font-semibold text-foreground">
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
            </span>
          </p>

          <ColorField
            id={accentId}
            label={t("brandAccent")}
            hint={t("brandAccentHint")}
            value={accent}
            onChange={(value) => {
              setAccent(value);
              touch();
            }}
            error={accentError}
          />
          {accent && (
            <Button
              type="button"
              variant="ghost"
              className="min-h-11 w-fit text-muted-foreground"
              onClick={() => {
                setAccent("");
                touch();
              }}
            >
              {t("remove")}
            </Button>
          )}

          <div className="grid gap-2">
            <AssetField
              kind="logo"
              label={t("brandLogo")}
              hint={t("brandLogoHint")}
              savedUrl={images.logo}
              displayName={branding.data?.display_name ?? null}
              upload={uploadLogo.mutateAsync}
              remove={removeLogo.mutateAsync}
              uploadErrorKey={
                uploadLogo.isError ? brandingErrorKey(uploadLogo.error) : null
              }
              removeErrorKey={
                removeLogo.isError
                  ? brandingAssetRemoveErrorKey(removeLogo.error)
                  : null
              }
            />
            <AssetField
              kind="icon"
              label={t("brandIcon")}
              hint={t("brandIconHint")}
              savedUrl={images.icon}
              displayName={branding.data?.display_name ?? null}
              upload={uploadIcon.mutateAsync}
              remove={removeIcon.mutateAsync}
              uploadErrorKey={
                uploadIcon.isError ? brandingErrorKey(uploadIcon.error) : null
              }
              removeErrorKey={
                removeIcon.isError
                  ? brandingAssetRemoveErrorKey(removeIcon.error)
                  : null
              }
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
  );
}

function ForbiddenBrand() {
  const { locale, t } = useI18n();
  return (
    <section
      role="alert"
      aria-labelledby="brand-forbidden-title"
      className="mx-auto flex min-h-[52vh] w-full max-w-md flex-col items-center justify-center gap-4 text-center"
    >
      <span className="flex size-14 items-center justify-center rounded-full bg-muted text-muted-foreground">
        <LockIcon className="size-7" aria-hidden="true" />
      </span>
      <div className="space-y-2">
        <h1
          id="brand-forbidden-title"
          className="text-xl font-bold tracking-tight text-foreground sm:text-2xl"
        >
          {t("brandNoAccessTitle")}
        </h1>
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
