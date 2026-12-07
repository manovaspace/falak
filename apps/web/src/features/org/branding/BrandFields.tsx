"use client";

import { Button, FieldMessage, Input, Label, Spinner } from "@manovaspace/ui";
import {
  type ChangeEvent,
  type ReactNode,
  useEffect,
  useReducer,
  useRef,
  useState,
} from "react";
import TenantLogo from "../../../components/TenantLogo";
import { assetBusy, reduceAsset } from "../../../lib/brand-asset-state";
import {
  BRANDING_FILE_ACCEPT,
  isSquareRasterIcon,
  validateBrandingFile,
} from "../../../lib/branding/assets";
import {
  colorInputValue,
  DEFAULT_BRAND_PRIMARY,
} from "../../../lib/branding/palette";
import { type MessageKey, useI18n } from "../../../lib/i18n";
import {
  brandingAssetRemoveErrorKey,
  brandingErrorKey,
} from "../model/branding";

type AssetKind = "logo" | "icon";

export function AssetField({
  kind,
  label,
  hint,
  savedUrl,
  displayName,
  upload,
  remove,
}: {
  kind: AssetKind;
  label: string;
  hint: string;
  savedUrl: string | null;
  displayName: string | null;
  upload: (file: File) => Promise<unknown>;
  remove: () => Promise<unknown>;
}) {
  const { t } = useI18n();
  const inputRef = useRef<HTMLInputElement>(null);
  const [localUrl, setLocalUrl] = useState<string | null>(null);
  const [failedUrl, setFailedUrl] = useState<string | null>(null);
  const [phase, dispatch] = useReducer(reduceAsset, { kind: "idle" });
  const busy = assetBusy(phase);

  useEffect(() => {
    return () => {
      if (localUrl) URL.revokeObjectURL(localUrl);
    };
  }, [localUrl]);

  const candidateUrl = localUrl ?? savedUrl;
  const previewUrl =
    candidateUrl && candidateUrl !== failedUrl ? candidateUrl : null;

  const choose = async (event: ChangeEvent<HTMLInputElement>) => {
    const file = event.target.files?.[0];
    event.target.value = "";
    if (!file || reduceAsset(phase, { type: "upload" }) === phase) return;
    dispatch({ type: "upload" });
    const invalid = validateBrandingFile(kind, file);
    if (invalid) {
      dispatch({ type: "failed", error: invalid });
      return;
    }
    if (kind === "icon" && !(await isSquareRasterIcon(file))) {
      dispatch({ type: "failed", error: "brandIconNotSquare" });
      return;
    }
    setLocalUrl(URL.createObjectURL(file));
    try {
      await upload(file);
      dispatch({ type: "succeeded" });
    } catch (caught) {
      setLocalUrl(null);
      dispatch({ type: "failed", error: brandingErrorKey(caught) });
    }
  };

  const reset = async () => {
    if (reduceAsset(phase, { type: "remove" }) === phase) return;
    dispatch({ type: "remove" });
    try {
      await remove();
      setLocalUrl(null);
      dispatch({ type: "succeeded" });
    } catch (caught) {
      dispatch({
        type: "failed",
        error: brandingAssetRemoveErrorKey(caught),
      });
    }
  };

  return (
    <div className="grid gap-3 rounded-xl border border-border bg-card p-4">
      <div className="flex items-center gap-3">
        <div className="flex size-14 shrink-0 items-center justify-center rounded-lg bg-muted">
          {previewUrl ? (
            <img
              src={previewUrl}
              alt=""
              className="max-h-10 max-w-10 object-contain"
              onError={() => setFailedUrl(previewUrl)}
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
      <div className="flex flex-wrap items-center gap-2">
        <Button
          type="button"
          variant="secondary"
          className="min-h-11"
          disabled={busy}
          onClick={() => inputRef.current?.click()}
        >
          {phase.kind === "uploading" && <Spinner className="size-4" />}
          {previewUrl ? t("brandReplace") : t("brandUpload")}
        </Button>
        {(savedUrl || localUrl) && (
          <Button
            type="button"
            variant="ghost"
            className="min-h-11"
            disabled={busy}
            onClick={() => void reset()}
          >
            {phase.kind === "removing" && <Spinner className="size-4" />}
            {t("brandRemove")}
          </Button>
        )}
      </div>
      {phase.kind === "failed" && (
        <FieldMessage>{t(phase.error as MessageKey)}</FieldMessage>
      )}
    </div>
  );
}

/**
 * One colour: a label (with an optional action on its row), then one row with
 * the hex input and a 44 px swatch, then a hint line.
 */
export function ColorField({
  id,
  label,
  action,
  hint,
  value,
  onChange,
  error,
}: {
  id: string;
  label: string;
  action?: ReactNode;
  hint?: ReactNode;
  value: string;
  onChange: (value: string) => void;
  error?: string;
}) {
  const pickerId = `${id}-picker`;
  return (
    <div className="grid gap-1.5">
      <div className="flex min-h-11 items-center justify-between gap-2">
        <Label htmlFor={id}>{label}</Label>
        {action}
      </div>
      <div className="flex items-center gap-2">
        <Input
          id={id}
          size="touch"
          dir="ltr"
          spellCheck={false}
          autoComplete="off"
          value={value}
          placeholder={DEFAULT_BRAND_PRIMARY.toUpperCase()}
          onChange={(event) => onChange(event.target.value)}
          aria-invalid={error ? true : undefined}
          className="min-w-0 flex-1 font-mono"
        />
        <Input
          id={pickerId}
          type="color"
          aria-label={label}
          value={colorInputValue(value)}
          onChange={(event) => onChange(event.target.value)}
          className="size-11 shrink-0 cursor-pointer p-1"
        />
      </div>
      {hint && <p className="m-0 text-xs text-muted-foreground">{hint}</p>}
      {error && <FieldMessage>{error}</FieldMessage>}
    </div>
  );
}
