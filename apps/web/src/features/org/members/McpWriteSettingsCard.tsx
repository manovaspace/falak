"use client";

import {
  AmountInput,
  Button,
  Card,
  CardContent,
  CardHeader,
  CardTitle,
  Field,
  FieldMessage,
  Skeleton,
} from "@manovaspace/ui";
import { Switch } from "@manovaspace/ui/experimental";
import { useDelayedLoading } from "@manovaspace/ui/loading";
import { useEffect, useState } from "react";
import { InlineLoadError } from "../../../components/InlineLoadError";
import { SKELETON_DELAY_MS } from "../../../components/loading/min-skeleton";
import { ToneBadge } from "../../../components/ui";
import { type MessageKey, useI18n } from "../../../lib/i18n";
import { minorUnitsToToman } from "../../../lib/payment-rules";
import { useOrgMcpSettings, useUpdateOrgMcpSettings } from "../api/mcp";

/** Organization-wide MCP write enablement toggle and monetary ceiling card. */
export function McpWriteSettingsCard({ canManage }: { canManage: boolean }) {
  const { locale, t } = useI18n();
  const settingsQuery = useOrgMcpSettings(true);
  const updateSettingsMutation = useUpdateOrgMcpSettings();

  const [writesEnabledDraft, setWritesEnabledDraft] = useState(false);
  const [maxTomanInput, setMaxTomanInput] = useState("");
  const [amountError, setAmountError] = useState<MessageKey | null>(null);
  const [settingsNotice, setSettingsNotice] = useState<{
    tone: "ok" | "error";
    text: string;
  } | null>(null);

  const loading = settingsQuery.isPending;
  const showSkeleton = useDelayedLoading(loading, SKELETON_DELAY_MS);

  useEffect(() => {
    if (!settingsQuery.data) return;
    setWritesEnabledDraft(settingsQuery.data.writes_enabled);
    setMaxTomanInput(
      settingsQuery.data.max_write_amount_minor_units != null
        ? String(
            minorUnitsToToman(settingsQuery.data.max_write_amount_minor_units),
          )
        : "",
    );
  }, [settingsQuery.data]);

  const handleSaveSettings = async () => {
    setSettingsNotice(null);
    setAmountError(null);
    const trimmed = maxTomanInput.trim();
    let maxMinor: number | null = null;
    if (trimmed !== "") {
      if (!/^\d+$/.test(trimmed)) {
        setAmountError("orgMcpSettingsInvalidAmount");
        return;
      }
      const toman = Number(trimmed);
      if (!Number.isSafeInteger(toman) || toman < 0) {
        setAmountError("orgMcpSettingsInvalidAmount");
        return;
      }
      maxMinor = toman * 10;
      if (!Number.isSafeInteger(maxMinor)) {
        setAmountError("orgMcpSettingsInvalidAmount");
        return;
      }
    }
    try {
      await updateSettingsMutation.mutateAsync({
        writes_enabled: writesEnabledDraft,
        max_write_amount_minor_units: maxMinor,
      });
      setSettingsNotice({ tone: "ok", text: t("orgMcpSettingsSaved") });
    } catch {
      setSettingsNotice({ tone: "error", text: t("orgMcpSettingsSaveFailed") });
    }
  };

  const savedWritesEnabled = settingsQuery.data?.writes_enabled;

  return (
    <section id="org-mcp-write-settings">
      <Card>
        <CardHeader>
          <div className="flex flex-wrap items-center justify-between gap-2">
            <CardTitle>
              <span className="text-base">{t("orgMcpSettingsTitle")}</span>
            </CardTitle>
            {savedWritesEnabled !== undefined && (
              <ToneBadge tone={savedWritesEnabled ? "success" : "neutral"}>
                {savedWritesEnabled
                  ? t("orgMcpWritesEnabledBadge")
                  : t("orgMcpWritesDisabledBadge")}
              </ToneBadge>
            )}
          </div>
        </CardHeader>
        <CardContent>
          <div className="grid gap-4">
            <p className="m-0 text-sm text-muted-foreground">
              {t("orgMcpSettingsDescription")}
            </p>
            {settingsNotice && (
              <FieldMessage
                variant={settingsNotice.tone === "ok" ? "success" : "error"}
              >
                {settingsNotice.text}
              </FieldMessage>
            )}
            {settingsQuery.isError ? (
              <InlineLoadError
                message={t("orgMcpSettingsLoadFailed")}
                onRetry={() => void settingsQuery.refetch()}
              />
            ) : showSkeleton ? (
              <div className="h-12 w-full" aria-busy="true">
                <Skeleton />
              </div>
            ) : loading ? null : (
              <div className="grid gap-4 sm:grid-cols-2">
                <div className="flex items-center justify-between gap-3 rounded-lg border border-border/70 px-3 py-2.5">
                  <span className="text-sm font-medium text-foreground">
                    {t("orgMcpWritesEnabledLabel")}
                  </span>
                  <Switch
                    size="touch"
                    aria-label={t("orgMcpWritesEnabledLabel")}
                    checked={writesEnabledDraft}
                    disabled={!canManage}
                    onCheckedChange={setWritesEnabledDraft}
                  />
                </div>
                <Field
                  label={t("orgMcpMaxWriteAmountLabel")}
                  htmlFor="org-mcp-max-toman"
                  hint={t("orgMcpMaxWriteAmountHint")}
                  error={amountError ? t(amountError) : undefined}
                >
                  <AmountInput
                    id="org-mcp-max-toman"
                    mode="digits"
                    value={maxTomanInput}
                    onValueChange={(digits) => {
                      setMaxTomanInput(digits);
                      setAmountError(null);
                    }}
                    locale={locale === "fa" ? "fa-IR" : "en-US"}
                    unit={t("toman")}
                    words={false}
                    size="touch"
                    disabled={!canManage}
                  />
                </Field>
              </div>
            )}
            {canManage && settingsQuery.isSuccess && (
              <div className="flex justify-end">
                <Button
                  type="button"
                  size="sm"
                  disabled={updateSettingsMutation.isPending}
                  onClick={() => void handleSaveSettings()}
                >
                  {t("orgMcpSettingsSave")}
                </Button>
              </div>
            )}
          </div>
        </CardContent>
      </Card>
    </section>
  );
}
