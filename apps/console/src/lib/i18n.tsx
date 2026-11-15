"use client";

import {
  createContext,
  type ReactNode,
  useContext,
  useEffect,
  useMemo,
  useState,
} from "react";

export type Locale = "fa" | "en";

export function toPersianNumerals(input: string | number): string {
  const persianDigits = ["۰", "۱", "۲", "۳", "۴", "۵", "۶", "۷", "۸", "۹"];
  return String(input).replace(
    /[0-9]/g,
    (char) => persianDigits[Number(char)] ?? char,
  );
}

const messages = {
  fa: {
    app_title: "کنسول مدیریت فلک",
    app_badge: "پرسنل پلتفرم",
    nav_tenants: "مستأجران",
    nav_requests: "درخواست‌های ارتقا",
    nav_plans: "کاتالوگ پلن‌ها",
    nav_audit: "گزارش بازرسی",
    status_all: "همه",
    status_active: "فعال",
    status_trial: "آزمایشی",
    status_suspended: "معلق",
    status_expired: "منقضی",
    status_open: "در انتظار",
    status_approved: "تأیید شده",
    status_declined: "رد شده",
    status_cancelled: "لغو شده",
    search_placeholder: "جستجوی مستأجر بر اساس نام یا شناسه (slug)...",
    audit_search_placeholder: "جستجوی عملیات بازرسی...",
    manage: "مدیریت",
    save_changes: "ذخیره تغییرات",
    cancel: "انصراف",
    approve: "تأیید درخواست",
    decline: "رد درخواست",
    reason_label: "دلیل تغییر (الزامی - حداقل ۳ نویسه)",
    reason_placeholder: "علت اعمال تغییر جهت ثبت در سابقه بازرسی...",
    resolution_note_label: "یادداشت برای مشتری",
    resolution_note_placeholder: "توضیحات ارائه‌شده به مدیر مستأجر...",
    change_subscription: "تغییر پلن یا وضعیت",
    override_limits: "ویرایش سقف‌های اختصاصی",
    unlimited: "نامحدود",
    current_usage: "مصرف کنونی",
    effective_limit: "سقف مجاز",
    limits_not_enforced_note:
      "توجه: سقف‌های مصرف در نسخه فعلی تنها جهت پایش ثبت می‌شوند و محدودیت مسدودکننده اعمال نمی‌گردد.",
    environment: "محیط",
    logout: "خروج",
    sign_in: "ورود پرسنل",
    no_permission_title: "عدم دسترسی پرسنل",
    no_permission_desc:
      "حساب کاربری شما دارای نقش staff نیست. لطفاً با دسترسی معتبر وارد شوید.",
    token_login_title: "ورود با توکن دسترسی پرسنل",
    token_login_desc:
      "برای ورود در محیط محلی یا تست، توکن JWT پرسنل را وارد کنید.",
    token_input_placeholder: "eyJh...",
    submit_login: "ورود به کنسول",
    seats: "کاربران (صندلی)",
    active_items: "اقلام فعال انبار",
    receipts_per_month: "رسیدها در ماه",
    storage_bytes: "فضای ذخیره‌سازی",
    empty_tenants: "مستأجری با این مشخصات یافت نشد.",
    empty_requests: "درخواست ارتقایی وجود ندارد.",
    empty_audit: "سابقه‌ای در بازرسی یافت نشد.",
    module_inventory: "انبارداری",
    module_finance: "امور مالی و هزینه‌ها",
    module_people: "پرسنل و دسترسی‌ها",
    state_enabled: "فعال",
    state_available: "در دسترس (غیرفعال)",
    state_not_in_plan: "خارج از پلن",
    module_outside_plan_hint:
      "این ماژول در پلن فعلی فعال نیست. برای فعال‌سازی ابتدا پلن مستأجر را تغییر دهید.",
    toggle_module: "تغییر وضعیت ماژول",
    confirm_action: "تأیید عملیات",
    tenant_details: "مشخصات مستأجر",
    subscription_details: "اطلاعات اشتراک",
    limits_details: "سقف‌های مصرف منابع",
    modules_details: "وضعیت ماژول‌های سیستم",
    open_requests_details: "درخواست‌های باز ارتقا",
    total_count: "تعداد کل",
    retry: "تلاش دوباره",
    home: "بازگشت به خانه",
    error_title: "خطایی در پردازش اطلاعات رخ داد",
    error_desc:
      "سیستم با یک خطای غیرمنتظره در کنسول مدیریت مواجه شد. لطفاً دوباره تلاش کنید یا به صفحه اصلی بازگردید.",
    error_digest: "کد رهگیری",
    audit_description:
      "سیاهه نظارت بر تمامی عملیات مدیریتی پرسنل، شامل هویت ثبت‌کننده، دلیل الزامی و جزئیات تغییرات.",
    audit_tenant_filter_placeholder: "فیلتر بر اساس شناسه مستأجر (UUID)...",
    audit_on_target: "روی هدف",
    audit_actor_label: "پرسنل اقدام‌کننده",
    audit_reason_label: "علت ثبت‌شده",
    audit_hide_details: "بستن جزئیات تغییرات",
    audit_show_details: "مشاهده جزئیات تغییرات (Before / After)",
    audit_before_label: "قبل از تغییر (Before)",
    audit_after_label: "بعد از تغییر (After)",
    plans_description:
      "کاتالوگ سیستمی پلن‌های قیمت‌گذاری و سقف منابع مجاز. پلن‌ها صرفاً از طریق مهاجرت دیتابیس تعریف می‌شوند.",
    plans_empty: "پلنی در سیستم تعریف نشده است.",
    plans_system_badge: "سیستمی",
    plans_modules_label: "ماژول‌های مجاز",
    plans_default_limits: "سقف منابع پیش‌فرض",
    requests_description:
      "کارتابل درخواست‌های ارتقا و فعال‌سازی ماژول‌های خارج از پلن ارائه‌شده توسط مالکان مستأجران.",
    col_tenant: "مستأجر",
    col_requested_module: "ماژول درخواستی",
    col_customer_note: "توضیح مشتری",
    col_submitted_at: "تاریخ ثبت",
    col_actions: "عملیات",
    col_active_modules: "ماژول‌های فعال",
    status_label: "وضعیت",
    requests_completed: "تکمیل شده",
    module_label: "ماژول",
    reason_min_length: "دلیل تغییر الزامی است و باید حداقل ۳ نویسه باشد",
    request_module_label: "درخواست فعال‌سازی ماژول",
    approve_note:
      "توجه: تأیید این درخواست صرفاً وضعیت درخواست را به «تأیید شده» تغییر می‌دهد. در صورت لزوم جهت ارتقای پلن یا فعال‌سازی ماژول، به صفحه مدیریت مستأجر مراجعه نمایید.",
    saving_ellipsis: "در حال ثبت...",
    lang_switch_label: "English",
    subscription_plan: "پلن اشتراک",
    ends_at_optional: "تاریخ پایان (اختیاری)",
    override_limits_hint:
      "برای حذف سقف اختصاصی و بازگشت به پیش‌فرض پلن، کادر مورد نظر را خالی بگذارید.",
    module_not_directly_enableable: "غیرقابل فعال‌سازی مستقیم",
    toggle_confirm_before: "آیا از",
    toggle_word_enable: "فعال‌سازی",
    toggle_word_disable: "غیرفعال‌سازی",
    toggle_confirm_after: "این ماژول برای این مستأجر اطمینان دارید؟",
    enable_module: "فعال‌سازی ماژول",
    disable_module: "غیرفعال‌سازی ماژول",
    back_to_tenants: "← بازگشت به فهرست مستأجران",
    tenant_uuid_label: "شناسه یکتا (UUID)",
    login_address_label: "آدرس ورود",
    created_at_label: "تاریخ ایجاد",
    account_status: "وضعیت حساب",
    started_at_label: "تاریخ آغاز",
    ends_at_label: "تاریخ پایان",
    custom_limit_badge: "سقف اختصاصی",
    modules_hint: "مدیریت فعال‌سازی ماژول‌های مجاز در پلن جاری این مستأجر.",
    review_in_requests: "بررسی در کارتابل درخواست‌ها",
    plan_label: "پلن",
    staff_write_failed: "ذخیره انجام نشد. دوباره تلاش کنید.",
    staff_connection_error:
      "مشکل در اتصال به سرور. اتصال خود را بررسی کنید و دوباره تلاش کنید.",
    staff_plan_not_found:
      "پلن انتخاب‌شده دیگر در دسترس نیست. فهرست را تازه کنید و پلن دیگری انتخاب کنید.",
    staff_module_not_in_plan:
      "این ماژول در پلن فعلی مستأجر مجاز نیست. ابتدا پلن را تغییر دهید.",
    staff_limit_negative: "سقف مصرف نمی‌تواند منفی باشد.",
    staff_request_resolved:
      "این درخواست قبلاً بررسی شده است. فهرست را تازه کنید.",
  },
  en: {
    app_title: "Falak Console",
    app_badge: "Staff Console",
    nav_tenants: "Tenants",
    nav_requests: "Requests",
    nav_plans: "Plans",
    nav_audit: "Audit Log",
    status_all: "All",
    status_active: "Active",
    status_trial: "Trial",
    status_suspended: "Suspended",
    status_expired: "Expired",
    status_open: "Open",
    status_approved: "Approved",
    status_declined: "Declined",
    status_cancelled: "Cancelled",
    search_placeholder: "Search by tenant name or vanity slug...",
    audit_search_placeholder: "Filter audit actions...",
    manage: "Manage",
    save_changes: "Save Changes",
    cancel: "Cancel",
    approve: "Approve Request",
    decline: "Decline Request",
    reason_label: "Reason for Change (Required - at least 3 chars)",
    reason_placeholder: "Reason recorded in platform audit log...",
    resolution_note_label: "Resolution Note for Tenant",
    resolution_note_placeholder: "Feedback message shown to tenant owner...",
    change_subscription: "Change Plan / Status",
    override_limits: "Override Resource Limits",
    unlimited: "Unlimited",
    current_usage: "Current Usage",
    effective_limit: "Effective Limit",
    limits_not_enforced_note:
      "Note: Resource limits are monitored for reporting; 403 hard enforcement is pending implementation.",
    environment: "Environment",
    logout: "Sign Out",
    sign_in: "Staff Sign In",
    no_permission_title: "Access Denied",
    no_permission_desc:
      "Your account does not have the 'staff' platform role. Please sign in with an authorized account.",
    token_login_title: "Sign in with Staff Token",
    token_login_desc:
      "Enter a valid staff JWT bearer token to access local or staging console.",
    token_input_placeholder: "eyJh...",
    submit_login: "Sign In",
    seats: "Seats",
    active_items: "Active Items",
    receipts_per_month: "Monthly Receipts",
    storage_bytes: "Storage Bytes",
    empty_tenants: "No matching tenants found.",
    empty_requests: "No upgrade requests found.",
    empty_audit: "No audit records found.",
    module_inventory: "Inventory",
    module_finance: "Finance & Receipts",
    module_people: "People & IAM",
    state_enabled: "Enabled",
    state_available: "Available (Off)",
    state_not_in_plan: "Not in Plan",
    module_outside_plan_hint:
      "Module not included in current plan. Change tenant subscription plan first.",
    toggle_module: "Toggle Module",
    confirm_action: "Confirm Action",
    tenant_details: "Tenant Summary",
    subscription_details: "Subscription & Plan",
    limits_details: "Resource Limits & Quotas",
    modules_details: "Module Matrix",
    open_requests_details: "Open Upgrade Requests",
    total_count: "Total",
    retry: "Try again",
    home: "Return home",
    error_title: "An unexpected error occurred",
    error_desc:
      "The staff console encountered an unexpected issue. Please try again or return home.",
    error_digest: "Tracking code",
    audit_description:
      "Audit trail of all staff management actions, including the recorder, the required reason and change details.",
    audit_tenant_filter_placeholder: "Filter by tenant ID (UUID)...",
    audit_on_target: "On target",
    audit_actor_label: "Acting staff",
    audit_reason_label: "Recorded reason",
    audit_hide_details: "Hide change details",
    audit_show_details: "Show change details (Before / After)",
    audit_before_label: "Before",
    audit_after_label: "After",
    plans_description:
      "System catalog of pricing plans and allowed resource limits. Plans are defined only through database migrations.",
    plans_empty: "No plan is defined in the system.",
    plans_system_badge: "System",
    plans_modules_label: "Allowed modules",
    plans_default_limits: "Default resource limits",
    requests_description:
      "Inbox for upgrade and out-of-plan module activation requests from tenant owners.",
    col_tenant: "Tenant",
    col_requested_module: "Requested module",
    col_customer_note: "Customer note",
    col_submitted_at: "Submitted",
    col_actions: "Actions",
    col_active_modules: "Active modules",
    status_label: "Status",
    requests_completed: "Completed",
    module_label: "Module",
    reason_min_length: "Reason is required and must be at least 3 characters",
    request_module_label: "Module activation request",
    approve_note:
      "Note: approving this request only changes its status to 'Approved'. If a plan upgrade or module activation is needed, go to the tenant management page.",
    saving_ellipsis: "Saving...",
    lang_switch_label: "فارسی",
    subscription_plan: "Subscription plan",
    ends_at_optional: "End date (optional)",
    override_limits_hint:
      "To remove a custom limit and go back to the plan default, leave its field empty.",
    module_not_directly_enableable: "Cannot be enabled directly",
    toggle_confirm_before: "Are you sure you want to",
    toggle_word_enable: "enable",
    toggle_word_disable: "disable",
    toggle_confirm_after: "this module for this tenant?",
    enable_module: "Enable module",
    disable_module: "Disable module",
    back_to_tenants: "← Back to tenants",
    tenant_uuid_label: "Unique ID (UUID)",
    login_address_label: "Sign-in address",
    created_at_label: "Created",
    account_status: "Account status",
    started_at_label: "Start date",
    ends_at_label: "End date",
    custom_limit_badge: "Custom limit",
    modules_hint:
      "Manage which modules are enabled under this tenant's current plan.",
    review_in_requests: "Review in requests inbox",
    plan_label: "Plan",
    staff_write_failed: "Could not save. Try again.",
    staff_connection_error:
      "Connection problem. Check your connection and try again.",
    staff_plan_not_found:
      "The selected plan is no longer available. Refresh the list and pick another plan.",
    staff_module_not_in_plan:
      "This module is not allowed by the tenant's current plan. Change the plan first.",
    staff_limit_negative: "A resource limit cannot be negative.",
    staff_request_resolved:
      "This request was already resolved. Refresh the list.",
  },
} as const;

export type MessageKey = keyof typeof messages.fa;

type I18nContextValue = {
  locale: Locale;
  setLocale: (l: Locale) => void;
  t: (key: MessageKey) => string;
  localizeDigits: (val: string | number) => string;
};

const I18nContext = createContext<I18nContextValue | null>(null);

export function I18nProvider({ children }: { children: ReactNode }) {
  const [locale, setLocale] = useState<Locale>("fa");

  useEffect(() => {
    try {
      const saved = localStorage.getItem("falak_console_locale") as Locale;
      if (saved === "fa" || saved === "en") setLocale(saved);
    } catch {}
  }, []);

  useEffect(() => {
    try {
      localStorage.setItem("falak_console_locale", locale);
    } catch {}
    if (typeof document !== "undefined") {
      document.documentElement.lang = locale;
      document.documentElement.dir = locale === "fa" ? "rtl" : "ltr";
    }
  }, [locale]);

  const value = useMemo<I18nContextValue>(
    () => ({
      locale,
      setLocale,
      t: (key) => messages[locale][key] || messages.fa[key] || (key as string),
      localizeDigits: (val) =>
        locale === "fa" ? toPersianNumerals(val) : String(val),
    }),
    [locale],
  );

  return <I18nContext.Provider value={value}>{children}</I18nContext.Provider>;
}

export function useI18n() {
  const ctx = useContext(I18nContext);
  if (!ctx) throw new Error("useI18n must be used inside I18nProvider");
  return ctx;
}
