"use client";

import {
  Button,
  Card,
  CardContent,
  CardHeader,
  CardTitle,
  FieldMessage,
  Input,
  Label,
  Skeleton,
} from "@manovaspace/ui";
import { useEffect, useState } from "react";
import { ToneBadge } from "../../../components/ui";
import { useI18n } from "../../../lib/i18n";
import { useOrgMcpSettings, useUpdateOrgMcpSettings } from "../api/mcp";

/** Organization-wide MCP write enablement toggle and monetary ceiling card. */
export function McpWriteSettingsCard({ canManage }: { canManage: boolean }) {
  const { t } = useI18n();
  const settingsQuery = useOrgMcpSettings(true);
  const updateSettingsMutation = useUpdateOrgMcpSettings();

  const [writesEnabledDraft, setWritesEnabledDraft] = useState(false);
  const [maxTomanInput, setMaxTomanInput] = useState("");
  const [settingsNotice, setSettingsNotice] = useState<{
    tone: "ok" | "error";
    text: string;
  } | null>(null);

  useEffect(() => {
    if (!settingsQuery.data) return;
    setWritesEnabledDraft(settingsQuery.data.writes_enabled);
    setMaxTomanInput(
      settingsQuery.data.max_write_amount_minor_units != null
        ? String(
            Math.floor(settingsQuery.data.max_write_amount_minor_units / 10),
          )
        : "",
    );
  }, [settingsQuery.data]);

  const handleSaveSettings = async () => {
    setSettingsNotice(null);
    const trimmed = maxTomanInput.trim();
    let maxMinor: number | null = null;
    if (trimmed !== "") {
      if (!/^\d+$/.test(trimmed)) {
        setSettingsNotice({
          tone: "error",
          text: t("orgMcpSettingsInvalidAmount"),
        });
        return;
      }
      const toman = Number(trimmed);
      if (!Number.isSafeInteger(toman) || toman < 0) {
        setSettingsNotice({
          tone: "error",
          text: t("orgMcpSettingsInvalidAmount"),
        });
        return;
      }
      maxMinor = toman * 10;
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

  return (
    <section id="org-mcp-write-settings">
      <Card>
        <CardHeader>
          <div className="flex flex-wrap items-center justify-between gap-2">
            <CardTitle>
              <span className="text-base">{t("orgMcpSettingsTitle")}</span>
            </CardTitle>
            <ToneBadge tone={writesEnabledDraft ? "success" : "neutral"}>
              {writesEnabledDraft
                ? t("orgMcpWritesEnabledBadge")
                : t("orgMcpWritesDisabledBadge")}
            </ToneBadge>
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
            {settingsQuery.isPending ? (
              <div className="h-12 w-full">
                <Skeleton />
              </div>
            ) : (
              <div className="grid gap-4 sm:grid-cols-2">
                <div className="flex items-center justify-between gap-3 rounded-lg border border-border/70 px-3 py-2.5">
                  <span className="text-sm font-medium text-foreground">
                    {t("orgMcpWritesEnabledLabel")}
                  </span>
                  <Button
                    type="button"
                    size="sm"
                    variant={writesEnabledDraft ? "default" : "outline"}
                    disabled={!canManage}
                    onClick={() => setWritesEnabledDraft((prev) => !prev)}
                  >
                    {writesEnabledDraft
                      ? t("orgMcpWritesEnabledBadge")
                      : t("orgMcpWritesDisabledBadge")}
                  </Button>
                </div>
                <div className="grid gap-1.5">
                  <Label htmlFor="org-mcp-max-toman">
                    {t("orgMcpMaxWriteAmountLabel")}
                  </Label>
                  <Input
                    id="org-mcp-max-toman"
                    inputMode="numeric"
                    dir="ltr"
                    disabled={!canManage}
                    value={maxTomanInput}
                    onChange={(e) => setMaxTomanInput(e.target.value)}
                  />
                  <span className="text-xs text-muted-foreground">
                    {t("orgMcpMaxWriteAmountHint")}
                  </span>
                </div>
              </div>
            )}
            {canManage && (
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
