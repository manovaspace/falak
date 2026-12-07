"use client";

import { Card, CardContent } from "@manovaspace/ui";
import type { Branding } from "../../lib/api";
import { useI18n } from "../../lib/i18n";

interface TenantBrandingSectionProps {
  branding?: Branding | null;
  tenantName: string;
}

function ColorSwatch({
  label,
  value,
}: {
  label: string;
  value?: string | null;
}) {
  const { t } = useI18n();
  return (
    <div className="flex items-center gap-3 rounded-lg border border-border bg-muted/30 p-3">
      {value ? (
        <svg
          viewBox="0 0 24 24"
          className="size-8 shrink-0 rounded-md border border-border"
          aria-hidden="true"
        >
          <rect width="24" height="24" fill={value} />
        </svg>
      ) : (
        <div className="size-8 shrink-0 rounded-md border border-dashed border-border bg-muted" />
      )}
      <div className="flex min-w-0 flex-col">
        <span className="text-xs text-muted-foreground">{label}</span>
        <span
          className="truncate font-mono text-xs font-medium text-foreground"
          dir="ltr"
        >
          {value ?? t("not_set_label")}
        </span>
      </div>
    </div>
  );
}

export function TenantBrandingSection({
  branding,
  tenantName,
}: TenantBrandingSectionProps) {
  const { t } = useI18n();

  const hasCustom = Boolean(
    branding?.display_name ||
      branding?.primary ||
      branding?.accent ||
      branding?.primary_foreground ||
      branding?.logo_url ||
      branding?.icon_url,
  );

  return (
    <Card className="border-border bg-card">
      <CardContent className="flex flex-col gap-5 p-6">
        <div className="flex flex-col gap-1">
          <h2 className="text-base font-bold text-foreground">
            {t("branding_preview_title")}
          </h2>
          {!hasCustom && (
            <p className="text-xs text-muted-foreground">
              {t("branding_default_note")}
            </p>
          )}
        </div>

        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
          <div className="flex flex-col gap-1 rounded-lg border border-border bg-muted/30 p-3">
            <span className="text-xs text-muted-foreground">
              {t("branding_display_name")}
            </span>
            <span className="text-sm font-bold text-foreground">
              {branding?.display_name || tenantName}
            </span>
          </div>
          <ColorSwatch
            label={t("branding_primary_color")}
            value={branding?.primary}
          />
          <ColorSwatch
            label={t("branding_accent_color")}
            value={branding?.accent}
          />
          <ColorSwatch
            label={t("branding_foreground_color")}
            value={branding?.primary_foreground}
          />
        </div>

        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <div className="flex items-center justify-between rounded-lg border border-border bg-muted/20 p-3">
            <span className="text-xs font-medium text-foreground">
              {t("branding_logo")}
            </span>
            {branding?.logo_url ? (
              <img
                src={branding.logo_url}
                alt={t("branding_logo")}
                className="h-10 max-w-36 rounded object-contain"
              />
            ) : (
              <span className="text-xs text-muted-foreground">
                {t("not_set_label")}
              </span>
            )}
          </div>
          <div className="flex items-center justify-between rounded-lg border border-border bg-muted/20 p-3">
            <span className="text-xs font-medium text-foreground">
              {t("branding_icon")}
            </span>
            {branding?.icon_url ? (
              <img
                src={branding.icon_url}
                alt={t("branding_icon")}
                className="size-10 rounded object-contain"
              />
            ) : (
              <span className="text-xs text-muted-foreground">
                {t("not_set_label")}
              </span>
            )}
          </div>
        </div>
      </CardContent>
    </Card>
  );
}
