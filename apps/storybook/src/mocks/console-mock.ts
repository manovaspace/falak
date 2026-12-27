import type {
  StaffAuditItem,
  StaffModuleRequestItem,
  StaffPlan,
  StaffTenantDetail,
  StaffTenantOwnersResponse,
  StaffTenantSummary,
  StaffTenantUsageResponse,
  StaffUser,
  StaffUserDetail,
  StaffUserEvent,
} from "@falak/core/api/generated";

export type ConsoleMockMode = "ready" | "empty" | "loading" | "error";
export type ConsoleAuthState = "staff" | "signedOut" | "forbidden";

export type ConsoleMockOptions = {
  mode?: ConsoleMockMode;
  authState?: ConsoleAuthState;
};

export const MOCK_CONSOLE_TENANT_ID = "org-fryto-001";
export const MOCK_CONSOLE_USER_ID = "usr-reza-001";

export const MOCK_STAFF_PLANS: StaffPlan[] = [
  {
    key: "starter",
    name_fa: "پایه",
    name_en: "Starter",
    modules: ["inventory"],
    limits: {
      seats: 5,
      active_items: 500,
      expenses_per_month: 200,
      storage_bytes: 1_073_741_824,
    },
    active: true,
  },
  {
    key: "growth",
    name_fa: "رشد",
    name_en: "Growth",
    modules: ["inventory", "finance"],
    limits: {
      seats: 25,
      active_items: 5_000,
      expenses_per_month: 2_500,
      storage_bytes: 10_737_418_240,
    },
    active: true,
  },
  {
    key: "enterprise",
    name_fa: "سازمانی",
    name_en: "Enterprise",
    modules: ["inventory", "finance", "people"],
    limits: {
      seats: 200,
      active_items: 50_000,
      expenses_per_month: 25_000,
      storage_bytes: 107_374_182_400,
    },
    active: true,
  },
  {
    key: "legacy",
    name_fa: "قدیمی",
    name_en: "Legacy",
    modules: ["inventory"],
    limits: {
      seats: 3,
      active_items: 250,
    },
    active: false,
  },
];

export const MOCK_STAFF_TENANTS: StaffTenantSummary[] = [
  {
    org_id: MOCK_CONSOLE_TENANT_ID,
    name: "پخش میوه و خشکبار فرای‌تو",
    slug: "fryto",
    plan_key: "enterprise",
    plan_name_fa: "سازمانی",
    plan_name_en: "Enterprise",
    status: "active",
    state: "active",
    ends_at: "2027-06-30T00:00:00Z",
    active_modules: ["inventory", "finance", "people"],
    provisioned_at: "2026-01-12T08:00:00Z",
    limit_status: "ok",
  },
  {
    org_id: "org-bahar-002",
    name: "شرکت بازرگانی بهار",
    slug: "bahar",
    plan_key: "growth",
    plan_name_fa: "رشد",
    plan_name_en: "Growth",
    status: "active",
    state: "active",
    ends_at: "2027-01-20T00:00:00Z",
    active_modules: ["inventory", "finance"],
    provisioned_at: "2026-04-03T10:30:00Z",
    limit_status: "near",
    limit_alerts: [{ meter: "seats", used: 23, limit: 25, status: "near" }],
  },
  {
    org_id: "org-sadaf-003",
    name: "سردخانه صدف",
    slug: "sadaf",
    plan_key: "starter",
    plan_name_fa: "پایه",
    plan_name_en: "Starter",
    status: "trial",
    state: "trial",
    ends_at: "2027-01-05T00:00:00Z",
    active_modules: ["inventory"],
    provisioned_at: "2026-12-10T09:15:00Z",
    limit_status: "over",
    limit_alerts: [
      { meter: "active_items", used: 540, limit: 500, status: "over" },
    ],
  },
  {
    org_id: "org-noor-004",
    name: "پخش مواد غذایی نور",
    slug: "noor",
    plan_key: "growth",
    plan_name_fa: "رشد",
    plan_name_en: "Growth",
    status: "suspended",
    state: "suspended",
    ends_at: "2026-11-30T00:00:00Z",
    active_modules: ["inventory"],
    provisioned_at: "2025-11-02T12:00:00Z",
    limit_status: "ok",
  },
];

export const MOCK_STAFF_TENANT_DETAIL: StaffTenantDetail = {
  org_id: MOCK_CONSOLE_TENANT_ID,
  name: "پخش میوه و خشکبار فرای‌تو",
  slug: "fryto",
  provisioned_at: "2026-01-12T08:00:00Z",
  subscription: {
    plan_key: "enterprise",
    status: "active",
    started_at: "2026-01-12T08:00:00Z",
    ends_at: "2027-06-30T00:00:00Z",
    changed_by: "staff-admin",
    reason: "قرارداد سالانه",
    updated_at: "2026-06-15T11:20:00Z",
  },
  effective_limits: {
    seats: 200,
    active_items: 50_000,
    expenses_per_month: 25_000,
    storage_bytes: 107_374_182_400,
  },
  usage: {
    seats: 28,
    active_items: 1_840,
    expenses_per_month: 612,
    storage_bytes: 8_400_000_000,
    updated_at: "2026-12-26T05:00:00Z",
  },
  modules: [
    {
      key: "inventory",
      name_fa: "انبار و سردخانه",
      name_en: "Inventory",
      description_fa: "مدیریت کالا، موجودی، مکان و حواله‌ها",
      description_en: "Items, stock balances, locations and movements",
      icon: "package",
      state: "enabled",
    },
    {
      key: "finance",
      name_fa: "مالی و هزینه‌ها",
      name_en: "Finance",
      description_fa: "ثبت هزینه، پرداخت و چک‌ها",
      description_en: "Expenses, payments and cheques",
      icon: "wallet",
      state: "enabled",
    },
    {
      key: "people",
      name_fa: "منابع انسانی",
      name_en: "People",
      description_fa: "حقوق و دستمزد، کارکرد و ارزیابی",
      description_en: "Payroll, work logs and KPI records",
      icon: "users",
      state: "enabled",
    },
  ],
  open_requests: [
    {
      id: "req-001",
      module: "finance",
      note: "درخواست فعال‌سازی گزارش‌های پیشرفته",
      created_at: "2026-12-24T14:20:00Z",
    },
  ],
  domain: {
    host: "fryto.falak.demo.manova.space",
    status: "registered",
  },
};

export const MOCK_STAFF_TENANT_OWNERS: StaffTenantOwnersResponse = {
  members: [
    {
      subject: MOCK_CONSOLE_USER_ID,
      tier: "owner",
      status: "active",
      joined_at: "2026-01-12T08:00:00Z",
    },
    {
      subject: "usr-sara-002",
      tier: "admin",
      status: "active",
      joined_at: "2026-02-01T09:10:00Z",
    },
  ],
  pending_invites: [
    {
      id: "inv-001",
      channel: "phone",
      contact_masked: "+989***12",
      role: "admin",
      expires_at: "2027-01-02T00:00:00Z",
    },
  ],
};

export const MOCK_STAFF_TENANT_USAGE: StaffTenantUsageResponse = {
  org_id: MOCK_CONSOLE_TENANT_ID,
  from: "2026-12-19",
  to: "2026-12-26",
  current: {
    org_id: MOCK_CONSOLE_TENANT_ID,
    seats: 28,
    active_items: 1_840,
    expenses: 612,
    storage_bytes: 8_400_000_000,
    updated_at: "2026-12-26T05:00:00Z",
  },
  series: [
    {
      date: "2026-12-20",
      seats: 26,
      active_items: 1_790,
      expenses: 560,
      storage_bytes: 8_000_000_000,
    },
    {
      date: "2026-12-22",
      seats: 27,
      active_items: 1_815,
      expenses: 590,
      storage_bytes: 8_200_000_000,
    },
    {
      date: "2026-12-24",
      seats: 28,
      active_items: 1_832,
      expenses: 604,
      storage_bytes: 8_350_000_000,
    },
    {
      date: "2026-12-26",
      seats: 28,
      active_items: 1_840,
      expenses: 612,
      storage_bytes: 8_400_000_000,
    },
  ],
};

export const MOCK_STAFF_USERS: StaffUser[] = [
  {
    id: MOCK_CONSOLE_USER_ID,
    display_name: "رضا کریمی",
    email: "reza@fryto.ir",
    mobile: "+989121112233",
    username: "reza.karimi",
    status: "active",
    email_verified: true,
    mobile_verified: true,
    has_password: true,
    google_linked: true,
    created_at: "2026-01-10T08:00:00Z",
    last_login_at: "2026-12-26T04:45:00Z",
    membership_count: 2,
  },
  {
    id: "usr-sara-002",
    display_name: "سارا محمدی",
    email: "sara@bahar.ir",
    mobile: "+989123334455",
    status: "active",
    email_verified: true,
    mobile_verified: false,
    has_password: true,
    google_linked: false,
    created_at: "2026-03-18T12:10:00Z",
    last_login_at: "2026-12-25T16:30:00Z",
    membership_count: 1,
  },
  {
    id: "usr-ali-003",
    display_name: "علی نوری",
    mobile: "+989357778899",
    status: "disabled",
    email_verified: false,
    mobile_verified: true,
    has_password: false,
    google_linked: false,
    created_at: "2026-05-05T09:00:00Z",
    disabled_at: "2026-11-20T14:00:00Z",
    disabled_reason: "درخواست مدیر سازمان",
    membership_count: 1,
  },
];

export const MOCK_STAFF_USER_DETAIL: StaffUserDetail = {
  user: MOCK_STAFF_USERS[0]!,
  memberships: [
    {
      org_id: MOCK_CONSOLE_TENANT_ID,
      org_name: "پخش میوه و خشکبار فرای‌تو",
      org_slug: "fryto",
      org_status: "active",
      role: "owner",
      status: "active",
      joined_at: "2026-01-12T08:00:00Z",
    },
    {
      org_id: "org-bahar-002",
      org_name: "شرکت بازرگانی بهار",
      org_slug: "bahar",
      org_status: "active",
      role: "admin",
      status: "active",
      joined_at: "2026-04-03T10:30:00Z",
    },
  ],
};

export const MOCK_STAFF_USER_EVENTS: StaffUserEvent[] = [
  {
    id: 1,
    occurred_at: "2026-12-26T04:45:00Z",
    action: "auth.login",
    actor_kind: "user",
    actor_id: MOCK_CONSOLE_USER_ID,
    org_id: MOCK_CONSOLE_TENANT_ID,
    subject_user_id: MOCK_CONSOLE_USER_ID,
    details: { method: "google" },
  },
  {
    id: 2,
    occurred_at: "2026-12-10T10:12:00Z",
    action: "membership.granted",
    actor_kind: "staff",
    actor_id: "staff-admin",
    org_id: "org-bahar-002",
    subject_user_id: MOCK_CONSOLE_USER_ID,
    reason: "افزودن مدیر دوم",
    details: { role: "admin" },
  },
];

export const MOCK_STAFF_REQUESTS: StaffModuleRequestItem[] = [
  {
    id: "req-101",
    org_id: "org-bahar-002",
    org_name: "شرکت بازرگانی بهار",
    org_slug: "bahar",
    module: "people",
    requested_by: "سارا محمدی",
    note: "نیاز به مدیریت حقوق و کارکرد پرسنل انبار",
    status: "open",
    created_at: "2026-12-25T11:00:00Z",
  },
  {
    id: "req-102",
    org_id: "org-sadaf-003",
    org_name: "سردخانه صدف",
    org_slug: "sadaf",
    module: "finance",
    requested_by: "حسین رضایی",
    note: "می‌خواهیم هزینه‌های برق و تعمیرات سردخانه را ثبت کنیم",
    status: "open",
    created_at: "2026-12-23T09:40:00Z",
  },
];

export const MOCK_STAFF_AUDIT: StaffAuditItem[] = [
  {
    id: "aud-1",
    org_id: MOCK_CONSOLE_TENANT_ID,
    actor_subject: "staff-admin",
    action: "subscription.changed",
    target_type: "subscription",
    target_id: "enterprise",
    before: { plan_key: "growth", status: "active" },
    after: { plan_key: "enterprise", status: "active" },
    reason: "ارتقا به قرارداد سالانه سازمانی",
    created_at: "2026-12-25T15:10:00Z",
  },
  {
    id: "aud-2",
    org_id: "org-bahar-002",
    actor_subject: "staff-ops",
    action: "module.enabled",
    target_type: "module",
    target_id: "finance",
    before: { enabled: false },
    after: { enabled: true },
    reason: "تأیید درخواست ارتقا",
    created_at: "2026-12-22T08:45:00Z",
  },
  {
    id: "aud-3",
    org_id: "org-sadaf-003",
    actor_subject: "staff-admin",
    action: "staff.tenant.create",
    target_type: "org",
    target_id: "org-sadaf-003",
    before: null,
    after: { slug: "sadaf", plan_key: "starter" },
    reason: "راه‌اندازی دوره آزمایشی",
    created_at: "2026-12-10T09:15:00Z",
  },
];

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

let activeOptions: ConsoleMockOptions = {};
let originalFetch: typeof fetch | null = null;

function stripProxyPrefix(pathname: string): string {
  return pathname.startsWith("/api-proxy/")
    ? pathname.slice("/api-proxy".length)
    : pathname;
}

export function installConsoleApiMock(options: ConsoleMockOptions = {}) {
  activeOptions = options;
  if (!originalFetch) {
    originalFetch = globalThis.fetch.bind(globalThis);
  }
  const fallback = originalFetch;

  globalThis.fetch = async (input, init) => {
    const rawUrl =
      typeof input === "string"
        ? input
        : input instanceof URL
          ? input.href
          : input.url;
    const url = new URL(rawUrl, "http://console.storybook.local");
    const method = (init?.method ?? "GET").toUpperCase();
    const path = stripProxyPrefix(url.pathname);
    const { mode = "ready", authState = "staff" } = activeOptions;

    if (path === "/auth/session" && method === "GET") {
      if (authState === "signedOut") {
        return jsonResponse({ authenticated: false }, 401);
      }
      return jsonResponse({
        authenticated: true,
        subject: "staff-admin",
        name: "مدیر پلتفرم",
        email: "ops@manova.space",
        isStaff: authState === "staff",
      });
    }

    if (path === "/auth/logout" && method === "POST") {
      return jsonResponse({ ok: true });
    }

    if (!path.startsWith("/api/v1/staff/")) {
      return fallback(input, init);
    }

    if (mode === "loading") {
      return new Promise<Response>(() => {});
    }

    if (mode === "error") {
      return jsonResponse(
        { code: "internal_error", message: "Simulated console API failure" },
        500,
      );
    }

    if (path === "/api/v1/staff/plans" && method === "GET") {
      return jsonResponse({ items: mode === "empty" ? [] : MOCK_STAFF_PLANS });
    }

    if (path === "/api/v1/staff/tenants" && method === "GET") {
      if (mode === "empty") return jsonResponse({ items: [], total: 0 });
      const search = (url.searchParams.get("search") ?? "")
        .trim()
        .toLowerCase();
      const status = url.searchParams.get("status") ?? "";
      const plan = url.searchParams.get("plan") ?? "";
      const items = MOCK_STAFF_TENANTS.filter((t) => {
        if (
          search &&
          !t.name.toLowerCase().includes(search) &&
          !t.slug.toLowerCase().includes(search)
        ) {
          return false;
        }
        if (status && t.state !== status && t.status !== status) return false;
        if (plan && t.plan_key !== plan) return false;
        return true;
      });
      return jsonResponse({ items, total: items.length });
    }

    if (/^\/api\/v1\/staff\/tenants\/[^/]+\/owners$/.test(path)) {
      return jsonResponse(
        mode === "empty"
          ? { members: [], pending_invites: [] }
          : MOCK_STAFF_TENANT_OWNERS,
      );
    }

    if (/^\/api\/v1\/staff\/tenants\/[^/]+\/usage$/.test(path)) {
      return jsonResponse(MOCK_STAFF_TENANT_USAGE);
    }

    if (/^\/api\/v1\/staff\/tenants\/[^/]+$/.test(path)) {
      return jsonResponse(MOCK_STAFF_TENANT_DETAIL);
    }

    if (path === "/api/v1/staff/users" && method === "GET") {
      return jsonResponse({
        users: mode === "empty" ? [] : MOCK_STAFF_USERS,
        next_page_token: "",
      });
    }

    if (/^\/api\/v1\/staff\/users\/[^/]+\/events$/.test(path)) {
      return jsonResponse({
        events: mode === "empty" ? [] : MOCK_STAFF_USER_EVENTS,
        next_page_token: "",
      });
    }

    if (/^\/api\/v1\/staff\/users\/[^/]+$/.test(path)) {
      return jsonResponse(MOCK_STAFF_USER_DETAIL);
    }

    if (path === "/api/v1/staff/requests" && method === "GET") {
      return jsonResponse({
        items: mode === "empty" ? [] : MOCK_STAFF_REQUESTS,
      });
    }

    if (path === "/api/v1/staff/audit" && method === "GET") {
      return jsonResponse({
        items: mode === "empty" ? [] : MOCK_STAFF_AUDIT,
      });
    }

    return jsonResponse({ ok: true });
  };
}
