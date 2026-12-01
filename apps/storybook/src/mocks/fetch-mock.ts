import type {
  Account,
  Branding,
  Expense,
  ExpensePayment,
  Provider,
} from "@falak/core/api/generated";
import {
  ALL_MODULES,
  ALL_PERMISSIONS,
  BRANDING_PRESETS,
  type BrandPreset,
  MOCK_ACCOUNTS,
  MOCK_API_BALANCES,
  MOCK_API_CATEGORIES,
  MOCK_API_EXPENSES,
  MOCK_API_ITEMS,
  MOCK_API_LOCATIONS,
  MOCK_API_MOVEMENTS,
  MOCK_EXPENSE_CATEGORIES,
  MOCK_FRYTO_SVG,
  MOCK_IAM_ASSIGNMENTS,
  MOCK_IAM_PERMISSIONS,
  MOCK_IAM_ROLES,
  MOCK_INVITES,
  MOCK_MEMBERS,
  MOCK_MODULES,
  MOCK_ORG_FRYTO,
  MOCK_ORG_ID,
  MOCK_ORGS,
  MOCK_PEOPLE_STATE,
  MOCK_PLAN_STATUS,
  MOCK_PROVIDERS,
  MOCK_USER_SUBJECT,
} from "./fixtures";

export type MockMode = "ready" | "empty" | "error";

export type FalakMockOptions = {
  brand?: BrandPreset;
  signedOut?: boolean;
  mode?: MockMode;
  permissions?: string[];
  roles?: string[];
  brandingOverride?: Partial<Branding>;
};

let activeConfig: FalakMockOptions = {
  brand: "default",
  signedOut: false,
  mode: "ready",
};

let expensesDb: Expense[] = structuredClone(MOCK_API_EXPENSES);
let accountsDb: Account[] = structuredClone(MOCK_ACCOUNTS);
let providersDb: Provider[] = structuredClone(MOCK_PROVIDERS);
let brandingDb: Branding = structuredClone(BRANDING_PRESETS.default);
let idCounter = 1;

const nativeFetch = globalThis.fetch.bind(globalThis);
let installed = false;

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

function errorResponse(
  status: number,
  error: string,
  message = error,
): Response {
  return jsonResponse({ statusCode: status, error, message }, status);
}

function parseBody<T>(init?: RequestInit): T {
  try {
    if (typeof init?.body === "string" && init.body.trim()) {
      return JSON.parse(init.body) as T;
    }
    if (init?.body instanceof ArrayBuffer || ArrayBuffer.isView(init?.body)) {
      const text = new TextDecoder().decode(init.body);
      if (text.trim().startsWith("{")) {
        return JSON.parse(text) as T;
      }
      // Extract JSON/form fields from multipart/form-data cleanly for createExpense.
      const extracted: Record<string, string> = {};
      const fieldRegex = /name="([^"]+)"\r\n\r\n([^\r\n]*)/g;
      for (const match of text.matchAll(fieldRegex)) {
        if (match[1]) extracted[match[1]] = match[2] ?? "";
      }
      return extracted as T;
    }
  } catch {}
  return {} as T;
}

function resolveRequestUrl(input: Parameters<typeof fetch>[0]): URL | null {
  try {
    if (typeof input === "string") {
      return new URL(input, "http://falak.storybook.local");
    }
    if (input instanceof URL) return input;
    return new URL(input.url, "http://falak.storybook.local");
  } catch {
    return null;
  }
}

function filterExpenses(url: URL): Expense[] {
  if (activeConfig.mode === "empty") return [];
  const q = (url.searchParams.get("q") ?? "").trim().toLowerCase();
  const status = url.searchParams.get("status") ?? "";
  const categoryId = url.searchParams.get("category_id") ?? "";
  const providerId = url.searchParams.get("provider_id") ?? "";
  const accountId = url.searchParams.get("account_id") ?? "";

  return expensesDb.filter((exp) => {
    if (status && status !== "all") {
      if (status === "overdue") {
        if (!exp.is_overdue) return false;
      } else if (exp.status !== status) {
        return false;
      }
    }
    if (categoryId && exp.category_id !== categoryId) return false;
    if (providerId && exp.provider_id !== providerId) return false;
    if (accountId && exp.account_id !== accountId) return false;
    if (q) {
      const hay =
        `${exp.title ?? ""} ${exp.category_name_fa} ${exp.category_name_en} ${exp.provider_name ?? ""}`.toLowerCase();
      if (!hay.includes(q)) return false;
    }
    return true;
  });
}

async function handleApiRequest(
  url: URL,
  init?: RequestInit,
): Promise<Response> {
  const path = url.pathname;
  const method = (init?.method ?? "GET").toUpperCase();

  // Auth & tenancy endpoints always work even when mode === "error".
  if (path === "/api/v1/auth/refresh" && method === "POST") {
    if (activeConfig.signedOut) {
      return errorResponse(401, "authentication_required", "signed out");
    }
    return jsonResponse({ access_token: "sb-mock-access-token" });
  }
  if (path === "/api/v1/auth/login" && method === "POST") {
    activeConfig.signedOut = false;
    return jsonResponse({ access_token: "sb-mock-access-token" });
  }
  if (path === "/api/v1/auth/demo-login" && method === "POST") {
    activeConfig.signedOut = false;
    return jsonResponse({ access_token: "sb-mock-access-token" });
  }
  if (path === "/api/v1/auth/logout" && method === "POST") {
    activeConfig.signedOut = true;
    return jsonResponse({ ok: true });
  }
  if (path === "/api/v1/auth/demo-accounts") {
    return jsonResponse({
      accounts: [{ role: "owner" }, { role: "admin" }, { role: "staff" }],
    });
  }
  if (path === "/api/v1/public/auth-options") {
    return jsonResponse({ google: false });
  }
  if (path.startsWith("/api/v1/public/tenants/")) {
    return jsonResponse({
      org_id: MOCK_ORG_ID,
      slug: "fryto",
      name: brandingDb.display_name ?? "فرایتو",
      retired: false,
      branding: brandingDb,
    });
  }
  if (path === "/api/v1/public/invites/preview") {
    return jsonResponse({
      org_id: MOCK_ORG_ID,
      org_name: "فرایتو",
      role: "staff",
      tier: "member",
      requires_password: true,
      identifier: "+989128887766",
    });
  }
  if (path === "/api/v1/public/invites/accept" && method === "POST") {
    activeConfig.signedOut = false;
    return jsonResponse({ access_token: "sb-mock-access-token" });
  }
  if (path === "/api/v1/auth/session") {
    if (activeConfig.signedOut) {
      return errorResponse(401, "authentication_required", "signed out");
    }
    return jsonResponse({
      subject: MOCK_USER_SUBJECT,
      display_name: "علیرضای جعفرتاش",
      roles: activeConfig.roles ?? ["owner"],
      permissions: activeConfig.permissions ?? ALL_PERMISSIONS,
      modules: ALL_MODULES,
      plan: MOCK_PLAN_STATUS.plan,
      org: MOCK_ORG_FRYTO,
      branding: brandingDb,
    });
  }
  if (path === "/api/v1/orgs") {
    return jsonResponse(MOCK_ORGS);
  }
  if (path === "/api/v1/meta/version") {
    return jsonResponse({ version: "0.37.0-storybook", commit: "storybook" });
  }

  // Branding assets & settings
  if (path === "/api/v1/branding/logo" || path === "/api/v1/branding/icon") {
    if (method === "GET") {
      return new Response(MOCK_FRYTO_SVG, {
        status: 200,
        headers: { "Content-Type": "image/svg+xml" },
      });
    }
    if (method === "DELETE") {
      brandingDb = {
        ...brandingDb,
        ...(path.endsWith("/logo") ? { logo_url: null } : { icon_url: null }),
      };
      return jsonResponse(brandingDb);
    }
    brandingDb = {
      ...brandingDb,
      ...(path.endsWith("/logo")
        ? { logo_url: "/api/v1/branding/logo" }
        : { icon_url: "/api/v1/branding/icon" }),
    };
    return jsonResponse(brandingDb);
  }
  if (path === "/api/v1/branding") {
    if (method === "PUT") {
      const input = parseBody<{
        display_name?: string | null;
        primary?: string;
        accent?: string | null;
      }>(init);
      brandingDb = {
        ...brandingDb,
        display_name: input.display_name ?? null,
        primary: input.primary ?? brandingDb.primary,
        accent: input.accent ?? null,
        primary_foreground: "#ffffff",
      };
      return jsonResponse(brandingDb);
    }
    return jsonResponse(brandingDb);
  }

  if (activeConfig.mode === "error") {
    return errorResponse(500, "internal_error", "simulated error mode");
  }

  const isEmpty = activeConfig.mode === "empty";

  // Finance / Expenses
  if (path === "/api/v1/expense-categories") {
    return jsonResponse(isEmpty ? [] : MOCK_EXPENSE_CATEGORIES);
  }
  if (path === "/api/v1/accounts") {
    if (method === "POST") {
      const body = parseBody<{
        holder_name: string;
        bank_name: string;
        account_ref?: string | null;
      }>(init);
      const created: Account = {
        id: `66666666-6666-4666-8666-6666666600${String(idCounter++).padStart(2, "0")}`,
        holder_name: body.holder_name,
        holder_subject: null,
        bank_name: body.bank_name,
        account_ref: body.account_ref ?? null,
        is_active: true,
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString(),
      };
      accountsDb = [created, ...accountsDb];
      return jsonResponse(created, 201);
    }
    return jsonResponse(isEmpty ? [] : accountsDb);
  }
  if (path === "/api/v1/providers") {
    if (method === "POST") {
      const body = parseBody<{
        name: string;
        description?: string | null;
        phone?: string | null;
      }>(init);
      const created: Provider = {
        id: `77777777-7777-4777-8777-7777777700${String(idCounter++).padStart(2, "0")}`,
        name: body.name,
        description: body.description ?? null,
        phone: body.phone ?? null,
        is_active: true,
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString(),
      };
      providersDb = [created, ...providersDb];
      return jsonResponse(created, 201);
    }
    return jsonResponse(isEmpty ? [] : providersDb);
  }
  if (path === "/api/v1/expenses") {
    if (method === "POST") {
      const body = parseBody<{
        title?: string | null;
        category_id?: string;
        entered_amount?: string;
        paid_entered_amount?: string;
        due_on?: string | null;
        account_id?: string | null;
        provider_id?: string | null;
        notes?: string | null;
        purchase_at?: string;
      }>(init);
      const cat =
        MOCK_EXPENSE_CATEGORIES.find((c) => c.id === body.category_id) ??
        MOCK_EXPENSE_CATEGORIES[0]!;
      const amount = Number(body.entered_amount ?? 0);
      const paid = Number(body.paid_entered_amount ?? 0);
      const remaining = Math.max(amount - paid, 0);
      const created: Expense = {
        id: `99999999-9999-4999-8999-9999999900${String(idCounter++).padStart(2, "0")}`,
        version: 1,
        title: body.title ?? null,
        category_id: cat.id,
        category_name_fa: cat.name_fa,
        category_name_en: cat.name_en,
        currency_code: "IRR",
        currency_label: "تومان",
        denomination: "toman",
        entered_amount: String(amount),
        amount_minor_units: String(amount * 10),
        due_on: body.due_on ?? null,
        account_id: body.account_id ?? null,
        account_name: null,
        provider_id: body.provider_id ?? null,
        provider_name: null,
        paid_entered_amount: String(paid),
        paid_minor_units: String(paid * 10),
        remaining_entered_amount: String(remaining),
        remaining_minor_units: String(remaining * 10),
        status: remaining === 0 ? "paid" : paid > 0 ? "partial" : "unpaid",
        is_overdue: false,
        payments: [],
        notes: body.notes ?? null,
        purchase_at: body.purchase_at ?? new Date().toISOString(),
        uploader_subject: MOCK_USER_SUBJECT,
        uploader_name: "علیرضای جعفرتاش",
        original_filename: null,
        media_type: null,
        file_size: null,
        attachment_count: 0,
        has_receipt: false,
        created_at: new Date().toISOString(),
      };
      expensesDb = [created, ...expensesDb];
      return jsonResponse(created, 201);
    }
    const items = filterExpenses(url);
    return jsonResponse({
      items,
      page: 1,
      page_size: 20,
      total: items.length,
    });
  }
  const expenseDetailMatch = /^\/api\/v1\/expenses\/([^/]+)$/.exec(path);
  if (expenseDetailMatch && method === "GET") {
    const found =
      expensesDb.find((e) => e.id === expenseDetailMatch[1]) ?? expensesDb[0];
    return found
      ? jsonResponse(found)
      : errorResponse(404, "expense_not_found");
  }
  const expensePayMatch = /^\/api\/v1\/expenses\/([^/]+)\/payments$/.exec(path);
  if (expensePayMatch && method === "POST") {
    const body = parseBody<{
      entered_amount?: string;
      method?: ExpensePayment["method"];
      paid_at?: string;
      reference?: string | null;
      note?: string | null;
    }>(init);
    const payment: ExpensePayment = {
      id: `88888888-8888-4888-8888-8888888800${String(idCounter++).padStart(2, "0")}`,
      expense_id: expensePayMatch[1] ?? "",
      entered_amount: body.entered_amount ?? "0",
      amount_minor_units: String(Number(body.entered_amount ?? 0) * 10),
      paid_at: body.paid_at ?? new Date().toISOString(),
      recorded_at: new Date().toISOString(),
      method: body.method ?? "transfer",
      reference: body.reference ?? null,
      note: body.note ?? null,
      recorded_by_subject: MOCK_USER_SUBJECT,
      recorded_by_name: "علیرضای جعفرتاش",
      voided_at: null,
      voided_by_subject: null,
      void_reason: null,
    };
    return jsonResponse(payment, 201);
  }
  if (/^\/api\/v1\/expenses\/[^/]+\/revisions$/.test(path)) {
    return jsonResponse({ items: [], page: 1, page_size: 20, total: 0 });
  }
  if (path === "/api/v1/expenses/field-config") {
    return jsonResponse({
      org_id: MOCK_ORG_ID,
      expense_lines_enabled: false,
      fields: [],
    });
  }

  // Inventory
  if (path === "/api/v1/categories") {
    return jsonResponse({
      items: isEmpty ? [] : MOCK_API_CATEGORIES,
      page: 1,
      page_size: 100,
      total: isEmpty ? 0 : MOCK_API_CATEGORIES.length,
    });
  }
  if (path === "/api/v1/locations") {
    return jsonResponse({
      items: isEmpty ? [] : MOCK_API_LOCATIONS,
      page: 1,
      page_size: 20,
      total: isEmpty ? 0 : MOCK_API_LOCATIONS.length,
    });
  }
  if (path === "/api/v1/items") {
    const items = isEmpty ? [] : MOCK_API_ITEMS;
    return jsonResponse({
      items,
      page: 1,
      page_size: 20,
      total: items.length,
      status_counts: {
        all: items.length,
        low: items.filter((i) => i.stock_status === "LOW_STOCK").length,
        out: items.filter((i) => i.stock_status === "OUT_OF_STOCK").length,
      },
    });
  }
  if (path === "/api/v1/balances") {
    return jsonResponse({
      items: isEmpty ? [] : MOCK_API_BALANCES,
      page: 1,
      page_size: 100,
      total: isEmpty ? 0 : MOCK_API_BALANCES.length,
    });
  }
  if (path === "/api/v1/movements") {
    return jsonResponse({
      items: isEmpty ? [] : MOCK_API_MOVEMENTS,
      page: 1,
      page_size: 20,
      total: isEmpty ? 0 : MOCK_API_MOVEMENTS.length,
      op_total: isEmpty ? 0 : MOCK_API_MOVEMENTS.length,
    });
  }
  if (path === "/api/v1/movements/batches" && method === "POST") {
    return jsonResponse({
      batch_id: `batch-${idCounter++}`,
      movements: MOCK_API_MOVEMENTS.slice(0, 1),
    });
  }
  if (path === "/api/v1/movements/operators") {
    return jsonResponse({
      items: [
        { operator_id: MOCK_USER_SUBJECT, operator_name: "علیرضای جعفرتاش" },
      ],
      page: 1,
      page_size: 20,
      total: 1,
    });
  }
  if (path === "/api/v1/movements/summary") {
    return jsonResponse({
      interval: "day",
      timezone: "Asia/Tehran",
      buckets: [],
    });
  }
  if (path === "/api/v1/dashboard-summary") {
    return jsonResponse({
      active_items: 3,
      active_locations: 3,
      critical_stock: 1,
      approaching_stock: 1,
      movement_total: 2,
      recent_movements: MOCK_API_MOVEMENTS,
      severity_visible: true,
    });
  }

  // People, IAM, Members, Plan, Modules
  if (path === "/api/v1/people/state") {
    return jsonResponse({
      version: 1,
      state: isEmpty ? null : MOCK_PEOPLE_STATE,
    });
  }
  if (path === "/api/v1/plan") {
    return jsonResponse(MOCK_PLAN_STATUS);
  }
  if (path === "/api/v1/modules") {
    return jsonResponse({ modules: MOCK_MODULES, can_manage: true });
  }
  if (path === "/api/v1/members") {
    return jsonResponse({
      items: isEmpty ? [] : MOCK_MEMBERS,
      page: 1,
      page_size: 20,
      total: isEmpty ? 0 : MOCK_MEMBERS.length,
    });
  }
  if (path === "/api/v1/members/invites") {
    return jsonResponse({ invites: isEmpty ? [] : MOCK_INVITES });
  }
  if (path === "/api/v1/iam/permissions") {
    return jsonResponse(MOCK_IAM_PERMISSIONS);
  }
  if (path === "/api/v1/iam/roles") {
    return jsonResponse(MOCK_IAM_ROLES);
  }
  if (path === "/api/v1/iam/assignments") {
    return jsonResponse(MOCK_IAM_ASSIGNMENTS);
  }
  if (path === "/api/v1/iam/audit") {
    return jsonResponse({ items: [], page: 1, page_size: 20, total: 0 });
  }

  return jsonResponse({});
}

export function installFalakApiMock(options: FalakMockOptions = {}): void {
  const brand = options.brand ?? "default";
  activeConfig = { ...options, brand };
  expensesDb = structuredClone(MOCK_API_EXPENSES);
  accountsDb = structuredClone(MOCK_ACCOUNTS);
  providersDb = structuredClone(MOCK_PROVIDERS);
  brandingDb = {
    ...structuredClone(BRANDING_PRESETS[brand]),
    ...options.brandingOverride,
  };

  if (installed) return;
  installed = true;
  globalThis.fetch = async (input, init) => {
    const url = resolveRequestUrl(input);
    if (url?.pathname === "/theme.override.json") {
      return jsonResponse({});
    }
    if (url?.pathname === "/api/web-version") {
      return jsonResponse({ version: "0.37.0-storybook" });
    }
    if (url?.pathname.startsWith("/api/v1/")) {
      return handleApiRequest(url, init);
    }
    return nativeFetch(input, init);
  };
}
