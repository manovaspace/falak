"use client";

import { Badge, Button, DataValue } from "@manovaspace/ui";
import { useId } from "react";
import {
  type BrandingPalette,
  type BrandingTheme,
  brandTextContrast,
} from "../../../lib/branding/palette";
import { brandPreviewCss } from "../../../lib/branding/preview";
import { useI18n } from "../../../lib/i18n";

function PreviewPanel({
  palette,
  mode,
  label,
}: {
  palette: BrandingPalette;
  mode: "light" | "dark";
  label: string;
}) {
  const { locale, t } = useI18n();
  const ratio = Number(brandTextContrast(palette.primary).toFixed(2));

  return (
    <div
      className={`brand-preview brand-preview--${mode} rounded-xl border border-border bg-card p-4 text-card-foreground`}
    >
      <p className="m-0 text-xs font-semibold text-muted-foreground">{label}</p>
      <div
        aria-hidden="true"
        inert
        className="mt-3 flex flex-wrap items-center gap-2"
      >
        <Button type="button" size="sm">
          {t("brandPreviewButton")}
        </Button>
        <Badge>{t("brandPreviewBadge")}</Badge>
        <Button type="button" variant="link" size="sm">
          {t("brandPreviewLink")}
        </Button>
      </div>
      <div className="mt-4 flex flex-wrap items-center gap-2">
        <span className="rounded-full bg-accent px-2.5 py-1 text-xs font-medium text-accent-foreground">
          {t("brandPreviewBadge")}
        </span>
        <Button
          type="button"
          size="touch"
          className="px-3 font-semibold ring-2 ring-ring ring-offset-2 ring-offset-card"
        >
          {t("brandPreviewFocus")}
        </Button>
      </div>
      <p className="mb-0 mt-3 text-xs text-muted-foreground">
        {t("brandContrast")}{" "}
        <DataValue
          value={ratio}
          locale={locale === "fa" ? "fa-IR" : "en-US"}
          format={{ minimumFractionDigits: 2, maximumFractionDigits: 2 }}
        />
        :1
      </p>
    </div>
  );
}

/** Side-by-side light and dark brand surfaces for the live draft. */
export default function BrandPreview({ theme }: { theme: BrandingTheme }) {
  const { t } = useI18n();
  const previewId = useId().replace(/[^a-zA-Z0-9_-]/g, "");
  const headingId = `brand-preview-${previewId}-heading`;
  const scopeSelector = `[data-brand-preview-id="${previewId}"]`;
  return (
    <section
      className="grid gap-3"
      aria-labelledby={headingId}
      data-brand-preview-id={previewId}
    >
      <style>{brandPreviewCss(theme, scopeSelector)}</style>
      <h2 id={headingId} className="m-0 text-sm font-semibold">
        {t("brandPreview")}
      </h2>
      <div className="grid gap-3 sm:grid-cols-2">
        <PreviewPanel
          palette={theme.light}
          mode="light"
          label={t("brandPreviewLight")}
        />
        <PreviewPanel
          palette={theme.dark}
          mode="dark"
          label={t("brandPreviewDark")}
        />
      </div>
    </section>
  );
}
