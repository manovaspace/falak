import type { Locale } from "./i18n";

/**
 * Persian label and description for each permission id the API catalog returns
 * (apps/api/internal/modules/identity/permissions.go). The English text comes
 * from the API and is passed in as the fallback. Keys are the permission ids.
 */
const PERMISSION_LABELS: Record<
  string,
  { label: string; description: string }
> = {
  "inventory.catalog.manage": {
    label: "مدیریت کاتالوگ کالا",
    description: "ساخت و ویرایش کاتالوگ کالاها",
  },
  "inventory.catalog.read": {
    label: "مشاهده کاتالوگ کالا",
    description: "مشاهدهٔ کاتالوگ کالاها",
  },
  "inventory.write": {
    label: "ثبت گردش کالا",
    description: "ثبت مصرف، ضایعات و انتقال کالا",
  },
  "inventory.receive": {
    label: "ثبت ورود کالا",
    description: "ثبت ورود کالا و انتخاب تامین‌کننده از فهرست نام‌ها",
  },
  "inventory.balance.read": {
    label: "مشاهده موجودی",
    description: "مشاهدهٔ موجودی کالاها",
  },
  "inventory.adjust": {
    label: "اصلاح موجودی",
    description: "ثبت اصلاح موجودی کالاها",
  },
  "movements.read.own": {
    label: "مشاهده گردش‌های خود",
    description: "مشاهدهٔ گردش‌هایی که خودم ثبت کرده‌ام",
  },
  "movements.read.all": {
    label: "مشاهده همه گردش‌ها",
    description: "مشاهدهٔ همهٔ گردش‌های کالا",
  },
  "finance.entries.read": {
    label: "مشاهده خریدها",
    description: "مشاهدهٔ خریدها",
  },
  "finance.entries.write": {
    label: "ثبت و ویرایش خرید",
    description: "ساخت و ویرایش خریدها",
  },
  "finance.entries.export": {
    label: "خروجی خریدها",
    description: "خروجی گرفتن از خریدها",
  },
  "finance.payments.record": {
    label: "ثبت و ابطال پرداخت",
    description: "ثبت و ابطال پرداخت‌های خرید",
  },
  "finance.categories.manage": {
    label: "مدیریت دسته‌بندی خرید",
    description: "ساخت و مدیریت دسته‌بندی‌های خرید",
  },
  "finance.history.read": {
    label: "مشاهده تاریخچه خرید",
    description: "مشاهدهٔ تاریخچهٔ نسخه‌های خرید",
  },
  "finance.history.restore": {
    label: "بازگردانی نسخه خرید",
    description: "بازگرداندن یک نسخهٔ قبلی خرید",
  },
  "users.staff.manage": {
    label: "تخصیص نقش کارکنان",
    description: "تخصیص نقش‌های کارکنان",
  },
  "users.admins.manage": {
    label: "تخصیص نقش مدیر",
    description: "تخصیص نقش‌های مدیر و توسعه‌دهنده",
  },
  "system.manage": {
    label: "مدیریت تنظیمات سیستم",
    description: "مدیریت تنظیمات سیستم",
  },
  "reports.read": {
    label: "مشاهده گزارش‌ها",
    description: "مشاهدهٔ گزارش‌ها",
  },
  "people.manage": {
    label: "مدیریت منابع انسانی",
    description: "مشاهده و تغییر سوابق حقوق و KPI",
  },
  "settings.branding.manage": {
    label: "مدیریت برند سازمان",
    description: "تغییر برند سازمان",
  },
  "settings.modules.manage": {
    label: "مدیریت ماژول‌ها",
    description: "روشن و خاموش کردن ماژول‌ها و درخواست ارتقای طرح",
  },
  "settings.mcp.use": {
    label: "استفاده از دستیار هوشمند (MCP)",
    description:
      "اجازهٔ اتصال دستیارهای هوشمند (مانند ChatGPT و Gemini) برای خواندن داده‌های مجاز سازمان",
  },
  "system.tenant_data.manage": {
    label: "بازنشانی و دادهٔ نمونه",
    description:
      "پاک‌سازی داده‌های سازمان و بارگذاری دادهٔ نمونه در محیط‌های غیرعملیاتی",
  },
  "iam.roles.read": {
    label: "مشاهده نقش‌ها",
    description: "مشاهدهٔ فهرست دسترسی، نقش‌ها و انتساب‌ها",
  },
  "iam.roles.manage": {
    label: "مدیریت نقش‌ها",
    description: "ساخت، ویرایش و حذف نقش‌های سفارشی",
  },
  "iam.assignments.manage": {
    label: "تخصیص نقش",
    description: "تخصیص و لغو نقش‌ها",
  },
  "iam.audit.read": {
    label: "مشاهده رویدادها",
    description: "مشاهدهٔ گزارش تغییرات دسترسی",
  },
  "structure.sites.read": {
    label: "مشاهده مراکز",
    description: "مشاهدهٔ فهرست و جزئیات مراکز سازمان",
  },
  "structure.sites.manage": {
    label: "مدیریت مراکز",
    description: "ساخت، ویرایش نام و غیرفعال‌سازی مراکز سازمان",
  },
};

/**
 * The label for a permission id. Persian shows the Persian label; an unknown
 * id, or English, shows `fallback` (callers pass the id for Persian, so an
 * unknown id shows as the id).
 */
export function permissionLabel(
  id: string,
  locale: Locale,
  fallback: string = id,
): string {
  if (locale !== "fa") return fallback;
  return PERMISSION_LABELS[id]?.label ?? fallback;
}

/**
 * The description for a permission id. Persian shows the Persian description;
 * English and unknown ids show `fallback`, the API's English description.
 */
export function permissionDescription(
  id: string,
  locale: Locale,
  fallback: string,
): string {
  if (locale !== "fa") return fallback;
  return PERMISSION_LABELS[id]?.description ?? fallback;
}
