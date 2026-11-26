import BrandPreview from "@falak/web/components/branding/BrandPreview";
import { PriceValue } from "@falak/web/components/PriceValue";
import {
  DEFAULT_BRAND_PRIMARY,
  deriveBrandingTheme,
} from "@falak/web/lib/branding/palette";
import { useI18n } from "@falak/web/lib/i18n";
import {
  Badge,
  Button,
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@manovaspace/ui";
import type { Meta, StoryObj } from "@storybook/react-vite";

const TOKEN_SWATCHES = [
  {
    name: "--primary",
    className: "bg-primary text-primary-foreground",
    label: "Primary",
  },
  {
    name: "--secondary",
    className: "bg-secondary text-secondary-foreground",
    label: "Secondary",
  },
  {
    name: "--muted",
    className: "bg-muted text-muted-foreground",
    label: "Muted",
  },
  {
    name: "--card",
    className: "bg-card text-card-foreground border border-border",
    label: "Card",
  },
  {
    name: "--destructive",
    className: "bg-destructive text-destructive-foreground",
    label: "Destructive",
  },
  {
    name: "--status-success",
    className: "bg-status-success text-status-success-foreground",
    label: "Success",
  },
  {
    name: "--status-warning",
    className: "bg-status-warning text-status-warning-foreground",
    label: "Warning",
  },
];

function TokensGallery() {
  const { locale } = useI18n();
  return (
    <div className="mx-auto grid max-w-4xl gap-6 p-6">
      <section className="grid gap-3">
        <h1 className="m-0 text-xl font-bold text-foreground">
          {locale === "fa" ? "توکن‌های محصول فلک" : "Falak Product Tokens"}
        </h1>
        <p className="m-0 text-sm text-muted-foreground">
          {locale === "fa"
            ? "پالت پیش‌فرض پلتفرم با فونت وزیرمتن و نمایش ارقام فارسی."
            : "Platform default palette with Vazirmatn typography and localized numerals."}
        </p>
        <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
          {TOKEN_SWATCHES.map((swatch) => (
            <div
              key={swatch.name}
              className={`flex min-h-20 flex-col justify-between rounded-xl p-3 ${swatch.className}`}
            >
              <span className="text-xs font-semibold">{swatch.label}</span>
              <code dir="ltr" className="text-xs opacity-90">
                {swatch.name}
              </code>
            </div>
          ))}
        </div>
      </section>

      <section className="grid gap-3 md:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle className="text-base">
              {locale === "fa" ? "تایپوگرافی و اعداد" : "Typography & Figures"}
            </CardTitle>
          </CardHeader>
          <CardContent className="grid gap-2">
            <p className="m-0 text-lg font-bold text-foreground">
              {locale === "fa"
                ? "خرید روزانه مواد اولیه"
                : "Daily Ingredients Purchase"}
            </p>
            <p className="m-0 text-sm text-muted-foreground">
              {locale === "fa" ? "مبلغ کل فاکتور:" : "Total invoice:"}{" "}
              <strong className="text-foreground">
                <PriceValue amount={12_500_000} locale={locale} />
              </strong>{" "}
              {locale === "fa" ? "تومان" : "Toman"}
            </p>
            <div className="flex flex-wrap gap-2 pt-2">
              <Button size="touch">
                {locale === "fa" ? "ثبت خرید" : "Record expense"}
              </Button>
              <Button variant="outline" size="touch">
                {locale === "fa" ? "فیلترها" : "Filters"}
              </Button>
              <Badge variant="secondary">
                {locale === "fa" ? "در انتظار تایید" : "Pending"}
              </Badge>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="text-base">
              {locale === "fa"
                ? "رنگ‌های برند مستاجر"
                : "Tenant Brand Derived Pairs"}
            </CardTitle>
          </CardHeader>
          <CardContent className="grid gap-2">
            <div
              className="rounded-lg p-3"
              style={{
                background: "var(--brand-soft)",
                color: "var(--brand-dark)",
              }}
            >
              <span dir="ltr" className="inline-block text-sm font-semibold">
                --brand-soft / --brand-dark
              </span>
            </div>
            <div className="flex flex-wrap gap-2">
              <span
                className="rounded-full px-3 py-1 text-xs font-semibold"
                style={{
                  background: "var(--avatar-green-soft)",
                  color: "var(--avatar-green-ink)",
                }}
              >
                Sage
              </span>
              <span
                className="rounded-full px-3 py-1 text-xs font-semibold"
                style={{
                  background: "var(--avatar-blue-soft)",
                  color: "var(--avatar-blue-ink)",
                }}
              >
                Blue
              </span>
              <span
                className="rounded-full px-3 py-1 text-xs font-semibold"
                style={{
                  background: "var(--avatar-rose-soft)",
                  color: "var(--avatar-rose-ink)",
                }}
              >
                Rose
              </span>
            </div>
          </CardContent>
        </Card>
      </section>
    </div>
  );
}

function TenantBrandingShowcase() {
  const defaultTheme = deriveBrandingTheme(DEFAULT_BRAND_PRIMARY)!;
  const frytoTheme = deriveBrandingTheme("#b82132")!;
  return (
    <div className="mx-auto grid max-w-4xl gap-6 p-6">
      <div className="grid gap-2">
        <h1 className="m-0 text-lg font-bold text-foreground">
          Platform Default (#2563eb)
        </h1>
        <BrandPreview theme={defaultTheme} />
      </div>
      <div className="grid gap-2">
        <h2 className="m-0 text-lg font-bold text-foreground">
          Fryto Tenant (#B82132)
        </h2>
        <BrandPreview theme={frytoTheme} />
      </div>
    </div>
  );
}

const meta: Meta = {
  title: "Theme/Foundations",
  parameters: { layout: "fullscreen" },
};

export default meta;

export const Tokens: StoryObj = {
  render: () => <TokensGallery />,
};

export const TenantBranding: StoryObj = {
  render: () => <TenantBrandingShowcase />,
};
