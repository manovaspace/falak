"use client";

import type { Asset, AssetCountLine } from "@falak/core/api/generated";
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
import { useI18n } from "../../../lib/i18n";
import { apiErrorMessageKey } from "../../../shared/errors";
import { useRecordAssetCountLine } from "../api/counts";
import { COUNT_LINE_RESULTS, countResultLabelKey } from "../model/assets";

export function CountLineForm({
  countId,
  assets,
  onError,
}: {
  countId: string;
  assets: readonly Asset[];
  onError: (msg: string | null) => void;
}) {
  const { t, localizeDigits } = useI18n();
  const recordLine = useRecordAssetCountLine(countId);
  const [assetId, setAssetId] = useState("");
  const [result, setResult] = useState<AssetCountLine["result"]>("found");
  const [foundLocation, setFoundLocation] = useState("");
  const [note, setNote] = useState("");
  const [attempted, setAttempted] = useState(false);

  const isWrongLocationMissing =
    result === "wrong_location" && foundLocation.trim() === "";

  const submitLine = () => {
    setAttempted(true);
    if (!assetId || isWrongLocationMissing || recordLine.isPending) return;
    onError(null);
    recordLine.mutate(
      {
        asset_id: assetId,
        result,
        ...(foundLocation.trim()
          ? { found_location_label: foundLocation.trim() }
          : {}),
        ...(note.trim() ? { note: note.trim() } : {}),
      },
      {
        onSuccess: () => {
          setAssetId("");
          setFoundLocation("");
          setNote("");
          setAttempted(false);
        },
        onError: (err) => onError(t(apiErrorMessageKey(err))),
      },
    );
  };

  return (
    <div className="flex flex-col gap-3 rounded-xl border border-border bg-card p-3">
      <h3 className="m-0 text-sm font-semibold text-foreground">
        {t("assetsCountsRecordLineTitle")}
      </h3>
      <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
        <Field
          label={t("assetsCountsAssetLabel")}
          htmlFor="count-line-asset"
          required
        >
          <Select value={assetId || undefined} onValueChange={setAssetId}>
            <SelectTrigger id="count-line-asset">
              <SelectValue placeholder={t("assetsCountsAssetPlaceholder")} />
            </SelectTrigger>
            <SelectContent>
              {assets.map((item) => (
                <SelectItem key={item.id} value={item.id}>
                  {localizeDigits(item.code)} · {item.name}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          {attempted && !assetId && (
            <FieldMessage variant="error">
              {t("assetsValidationRequired")}
            </FieldMessage>
          )}
        </Field>

        <Field
          label={t("assetsCountsResultLabel")}
          htmlFor="count-line-result"
          required
        >
          <Select
            value={result}
            onValueChange={(v) => setResult(v as AssetCountLine["result"])}
          >
            <SelectTrigger id="count-line-result">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {COUNT_LINE_RESULTS.map((res) => (
                <SelectItem key={res} value={res}>
                  {t(countResultLabelKey(res))}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </Field>

        {result === "wrong_location" && (
          <Field
            label={t("assetsCountsFoundLocationLabel")}
            htmlFor="count-line-found-location"
            required
          >
            <Input
              id="count-line-found-location"
              maxLength={120}
              value={foundLocation}
              placeholder={t("assetsCountsFoundLocationPlaceholder")}
              onChange={(e) => setFoundLocation(e.target.value)}
            />
            {attempted && isWrongLocationMissing && (
              <FieldMessage variant="error">
                {t("assetsValidationRequired")}
              </FieldMessage>
            )}
          </Field>
        )}

        <Field label={t("assetsCountsLineNote")} htmlFor="count-line-note">
          <Input
            id="count-line-note"
            maxLength={1000}
            value={note}
            onChange={(e) => setNote(e.target.value)}
          />
        </Field>
      </div>

      <div>
        <Button
          type="button"
          size="touch"
          disabled={recordLine.isPending}
          onClick={submitLine}
        >
          {t("assetsCountsRecordSubmit")}
        </Button>
      </div>
    </div>
  );
}
