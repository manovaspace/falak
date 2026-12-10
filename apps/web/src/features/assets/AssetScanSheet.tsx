"use client";

import type { Asset } from "@falak/core/api/generated";
import { Alert, AlertDescription, Button, Field, Input } from "@manovaspace/ui";
import Link from "next/link";
import { useState } from "react";
import ResponsiveSheet from "../../components/Sheet";
import { ToneBadge } from "../../components/ui";
import { useI18n } from "../../lib/i18n";
import { isNotFound } from "../../shared/errors";
import { useScanAsset } from "./api/assets";
import {
  assetStatusLabelKey,
  assetStatusTone,
  extractTagCode,
} from "./model/assets";

export type AssetScanSheetProps = {
  open: boolean;
  onClose: () => void;
  onNavigate?: (assetId: string) => void;
};

export function AssetScanSheet({
  open,
  onClose,
  onNavigate,
}: AssetScanSheetProps) {
  const { t, localizeDigits } = useI18n();
  const [rawCode, setRawCode] = useState("");
  const [foundAsset, setFoundAsset] = useState<Asset | null>(null);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);
  const scan = useScanAsset();

  if (!open) return null;

  const submit = () => {
    const code = extractTagCode(rawCode);
    if (!code || scan.isPending) return;
    setErrorMsg(null);
    setFoundAsset(null);
    scan.mutate(code, {
      onSuccess: (asset) => {
        setFoundAsset(asset);
        if (onNavigate) {
          onNavigate(asset.id);
        }
      },
      onError: (err) => {
        setErrorMsg(
          isNotFound(err) ? t("assetsScanNotFound") : t("assetsScanFailed"),
        );
      },
    });
  };

  return (
    <ResponsiveSheet
      variant="bottom"
      title={t("assetsScanTitle")}
      subtitle={t("assetsScanHint")}
      onClose={onClose}
      footer={
        <>
          <Button
            type="button"
            variant="outline"
            size="touch"
            onClick={onClose}
          >
            {t("close")}
          </Button>
          <Button
            type="button"
            size="touch"
            disabled={!rawCode.trim() || scan.isPending}
            onClick={submit}
          >
            {t("assetsScanSubmit")}
          </Button>
        </>
      }
    >
      <form
        className="flex flex-col gap-4"
        onSubmit={(event) => {
          event.preventDefault();
          submit();
        }}
      >
        <Field label={t("assetsScanCodeLabel")} htmlFor="asset-scan-code">
          <Input
            id="asset-scan-code"
            dir="ltr"
            value={rawCode}
            onChange={(e) => {
              setRawCode(e.target.value);
              setErrorMsg(null);
            }}
            placeholder={t("assetsScanCodePlaceholder")}
            autoComplete="off"
          />
        </Field>

        {errorMsg && (
          <Alert>
            <AlertDescription>{errorMsg}</AlertDescription>
          </Alert>
        )}

        {foundAsset && (
          <div className="flex flex-col gap-3 rounded-xl border border-border bg-card p-3">
            <div className="flex items-center justify-between gap-2">
              <div className="min-w-0">
                <code
                  dir="ltr"
                  className="rounded bg-muted px-1.5 py-0.5 text-xs"
                >
                  {localizeDigits(foundAsset.code)}
                </code>
                <p className="mt-1 truncate text-sm font-semibold text-foreground">
                  {foundAsset.name}
                </p>
              </div>
              <ToneBadge tone={assetStatusTone(foundAsset.status)}>
                {t(assetStatusLabelKey(foundAsset.status))}
              </ToneBadge>
            </div>
            <Button asChild size="touch">
              <Link href={`/assets/${foundAsset.id}`} onClick={onClose}>
                {t("assetsScanOpenDetail")}
              </Link>
            </Button>
          </div>
        )}
      </form>
    </ResponsiveSheet>
  );
}
