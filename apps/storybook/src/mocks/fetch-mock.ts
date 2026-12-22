import type {
  Account,
  Attachment,
  Branding,
  CreatePartyInput,
  CurrentAccountDetail,
  Entry,
  EntryCreate,
  EntryUpdate,
  EntryVoidRequest,
  FinancePayment,
  FinancePaymentCreate,
  LinkPartyMemberInput,
  ManualValuationOverrideRequest,
  McpSettings,
  MoneyAccount,
  MoneyAccountCreate,
  MoneyAccountPatch,
  OAuthConnection,
  Party,
  PartyPaymentDetailInput,
  PartyRole,
  PartyRoleInput,
  PaymentAllocateInput,
  Provider,
  ReconcileMoneyAccountInput,
  Reconciliation,
  ReconciliationPage,
  SpreadPaymentInput,
  TransferCreate,
  UpdatePartyInput,
} from "@falak/core/api/generated";
import type {
  Transaction,
  TransactionCategory,
  TransactionCategoryInput,
  TransactionCategoryPatch,
  TransactionPayment,
  VoidTransactionPaymentInput,
} from "@falak/web/lib/api-types";
import { handleChequeRequest } from "./cheque-fetch-mock";
import { handleDiscrepancyRequest } from "./discrepancy-fetch-mock";
import {
  ALL_MODULES,
  ALL_PERMISSIONS,
  BRANDING_PRESETS,
  type BrandPreset,
  MOCK_ACCOUNTS,
  MOCK_API_BALANCES,
  MOCK_API_CATEGORIES,
  MOCK_API_ENTRIES,
  MOCK_API_ITEMS,
  MOCK_API_LOCATIONS,
  MOCK_API_MOVEMENTS,
  MOCK_API_REFERENCE_UNITS,
  MOCK_API_TRANSACTIONS,
  MOCK_CURRENT_ACCOUNTS,
  MOCK_FINANCE_PAYMENTS,
  MOCK_FRYTO_SVG,
  MOCK_IAM_ASSIGNMENTS,
  MOCK_IAM_PERMISSIONS,
  MOCK_IAM_ROLES,
  MOCK_INVITES,
  MOCK_MCP_AUDIT,
  MOCK_MCP_CONNECTIONS,
  MOCK_MCP_SETTINGS,
  MOCK_MEMBERS,
  MOCK_MODULES,
  MOCK_MONEY_ACCOUNTS,
  MOCK_ORG_FRYTO,
  MOCK_ORG_ID,
  MOCK_ORGS,
  MOCK_PARTIES,
  MOCK_PEOPLE_STATE,
  MOCK_PLAN_STATUS,
  MOCK_PROVIDERS,
  MOCK_SITES,
  MOCK_TRANSACTION_CATEGORIES,
  MOCK_USER_SUBJECT,
} from "./fixtures";
import { handleNotificationRequest } from "./notifications-fetch-mock";
import { salesMockResponse } from "./sales-mock";
import {
  WizardDraftMock,
  type WizardDraftMockOptions,
} from "./wizard-draft-mock";

export type MockMode = "ready" | "empty" | "error";

export type FalakMockOptions = {
  brand?: BrandPreset;
  signedOut?: boolean;
  mode?: MockMode;
  modules?: (typeof ALL_MODULES)[number][];
  permissions?: string[];
  roles?: string[];
  brandingOverride?: Partial<Branding>;
  wizardDraft?: WizardDraftMockOptions;
  mcpMode?: MockMode;
};

let activeConfig: FalakMockOptions = {
  brand: "default",
  signedOut: false,
  mode: "ready",
};

let transactionsDb: Transaction[] = structuredClone(MOCK_API_TRANSACTIONS);
let entriesDb: Entry[] = structuredClone(MOCK_API_ENTRIES);
let paymentsDb: FinancePayment[] = structuredClone(MOCK_FINANCE_PAYMENTS);
let transactionCategoriesDb: TransactionCategory[] = structuredClone(
  MOCK_TRANSACTION_CATEGORIES,
);
let accountsDb: Account[] = structuredClone(MOCK_ACCOUNTS);
let moneyAccountsDb: MoneyAccount[] = structuredClone(MOCK_MONEY_ACCOUNTS);
/** Insert-only reconciliation history per money account, newest first. */
const moneyReconciliationsDb = new Map<string, Reconciliation[]>([
  [
    "66666666-6666-4666-8666-666666666602",
    [
      {
        id: "77777777-7777-4777-8777-777777777702",
        money_account_id: "66666666-6666-4666-8666-666666666602",
        counted_balance_minor: 38_500_000,
        system_balance_minor: 38_700_000,
        difference_minor: -200_000,
        reason: "یک فیش پرداختی ثبت نشده بود",
        reconciled_at: "2026-12-01T20:00:00Z",
        reconciled_by_subject: "mock-owner",
        reconciled_by_name: "مدیر نمونه",
        resulting_entry_id: "88888888-8888-4888-8888-888888888802",
        discrepancy_id: "99999999-9999-4999-8999-999999999902",
        discrepancy_status: "resolved",
        discrepancy_resolution_kind: "auto_closed",
        created_at: "2026-12-01T20:00:00Z",
      },
    ],
  ],
]);
let partiesDb: Party[] = structuredClone(MOCK_PARTIES);
let currentAccountsDb: CurrentAccountDetail[] = structuredClone(
  MOCK_CURRENT_ACCOUNTS,
);
let providersDb: Provider[] = structuredClone(MOCK_PROVIDERS);
let brandingDb: Branding = structuredClone(BRANDING_PRESETS.default);
let mcpSettingsDb: McpSettings = structuredClone(MOCK_MCP_SETTINGS);
let mcpConnectionsDb: OAuthConnection[] = structuredClone(MOCK_MCP_CONNECTIONS);
let idCounter = 1;

const nativeFetch = globalThis.fetch.bind(globalThis);
let installed = false;
let wizardDraftMock = new WizardDraftMock();

function effectiveMcpMode(): MockMode {
  return (
    activeConfig.mcpMode ?? (activeConfig.mode === "empty" ? "empty" : "ready")
  );
}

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
      // Extract JSON/form fields from multipart/form-data cleanly for createTransaction.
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

function filterEntries(url: URL): Entry[] {
  if (activeConfig.mode === "empty") return [];
  const q = (url.searchParams.get("q") ?? "").trim().toLowerCase();
  const status = url.searchParams.get("status") ?? "";
  const type = url.searchParams.get("type") ?? "";
  const hasReceipt = url.searchParams.get("has_receipt");
  const categoryId = url.searchParams.get("category_id") ?? "";
  const providerId = url.searchParams.get("provider_id") ?? "";
  const accountId =
    url.searchParams.get("money_account_id") ??
    url.searchParams.get("account_id") ??
    "";

  return entriesDb.filter((entry) => {
    if (type && type !== "all" && entry.type !== type) return false;
    if (hasReceipt === "true" && !entry.has_receipt) return false;
    if (
      hasReceipt === "false" &&
      (entry.has_receipt || entry.type === "transfer")
    ) {
      return false;
    }
    if (status && status !== "all" && entry.payment_status !== status) {
      return false;
    }
    if (categoryId && entry.category_id !== categoryId) return false;
    if (
      providerId &&
      entry.counterparty_party_id !== providerId &&
      entry.provider_id !== providerId
    ) {
      return false;
    }
    if (
      accountId &&
      entry.money_account_id !== accountId &&
      entry.to_money_account_id !== accountId &&
      entry.account_id !== accountId
    ) {
      return false;
    }
    if (q) {
      const hay =
        `${entry.title ?? ""} ${entry.category_name_fa ?? ""} ${entry.category_name_en ?? ""} ${entry.counterparty_name ?? ""} ${entry.money_account_name ?? ""}`.toLowerCase();
      if (!hay.includes(q)) return false;
    }
    return true;
  });
}

function filterTransactions(url: URL): Transaction[] {
  if (activeConfig.mode === "empty") return [];
  const q = (url.searchParams.get("q") ?? "").trim().toLowerCase();
  const status = url.searchParams.get("status") ?? "";
  const categoryId = url.searchParams.get("category_id") ?? "";
  const providerId = url.searchParams.get("provider_id") ?? "";
  const accountId = url.searchParams.get("account_id") ?? "";

  return transactionsDb.filter((exp) => {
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
      modules: activeConfig.modules ?? ALL_MODULES,
      plan: MOCK_PLAN_STATUS.plan,
      org: MOCK_ORG_FRYTO,
      branding: brandingDb,
    });
  }
  if (path === "/api/v1/orgs") {
    return jsonResponse(MOCK_ORGS);
  }
  if (path === "/api/v1/me/capabilities") {
    const permissions = activeConfig.permissions ?? ALL_PERMISSIONS;
    const modules = activeConfig.modules ?? ALL_MODULES;
    const manifest = {
      org_id: MOCK_ORG_FRYTO.id,
      version: "sb-capabilities",
      modules: [...modules],
      permissions: Object.fromEntries(
        permissions.map((permission) => [permission, { scope: "org" }]),
      ),
      fields: {},
    };
    const response = jsonResponse(manifest);
    response.headers.set("X-Capabilities-Version", manifest.version);
    return response;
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

  const wizardResponse = await wizardDraftMock.handle(url, init);
  if (wizardResponse) {
    for (const entry of wizardDraftMock.posted) {
      if (!entriesDb.some((existing) => existing.id === entry.id)) {
        entriesDb = [entry, ...entriesDb];
      }
    }
    return wizardResponse;
  }

  const isEmpty = activeConfig.mode === "empty";

  // Finance / Transactions
  if (path === "/api/v1/expense-categories") {
    if (method === "POST") {
      const body = parseBody<TransactionCategoryInput>(init);
      const parent = body.parent_id
        ? transactionCategoriesDb.find((c) => c.id === body.parent_id)
        : undefined;
      const created: TransactionCategory = {
        id: `55555555-5555-4555-8555-5555555500${String(idCounter++).padStart(2, "0")}`,
        parent_id: body.parent_id ?? null,
        depth: parent ? parent.depth + 1 : 1,
        nature: body.nature ?? parent?.nature ?? "operating",
        nature_locked: false,
        slug: body.name_en
          .toLowerCase()
          .replace(/[^a-z0-9]+/g, "-")
          .replace(/^-|-$/g, ""),
        name_fa: body.name_fa,
        name_en: body.name_en,
        standard_category_code: body.standard_category_code ?? null,
        field_toggles: {
          counterparty: body.field_toggles?.counterparty ?? "optional",
          person: body.field_toggles?.person ?? "optional",
          site: body.field_toggles?.site ?? "optional",
          item_lines: body.field_toggles?.item_lines ?? "optional",
          attachment: body.field_toggles?.attachment ?? "optional",
          period: body.field_toggles?.period ?? "optional",
        },
        sort_order: body.sort_order ?? transactionCategoriesDb.length + 1,
        is_active: true,
      };
      transactionCategoriesDb = [...transactionCategoriesDb, created];
      return jsonResponse(created, 201);
    }
    if (isEmpty) return jsonResponse([]);
    const includeInactive = url.searchParams.get("include_inactive") === "true";
    return jsonResponse(
      transactionCategoriesDb.filter((cat) => includeInactive || cat.is_active),
    );
  }
  const transactionCategoryMatch =
    /^\/api\/v1\/transaction-categories\/([^/]+)$/.exec(path);
  if (transactionCategoryMatch && method === "PATCH") {
    const id = transactionCategoryMatch[1];
    const idx = transactionCategoriesDb.findIndex((c) => c.id === id);
    if (idx === -1) return errorResponse(404, "expense_category_not_found");
    const patch = parseBody<TransactionCategoryPatch>(init);
    const current = transactionCategoriesDb[idx]!;
    const updated: TransactionCategory = {
      ...current,
      ...(patch.name_fa !== undefined ? { name_fa: patch.name_fa } : {}),
      ...(patch.name_en !== undefined ? { name_en: patch.name_en } : {}),
      ...(patch.nature !== undefined ? { nature: patch.nature } : {}),
      ...(patch.parent_id !== undefined ? { parent_id: patch.parent_id } : {}),
      ...(patch.standard_category_code !== undefined
        ? { standard_category_code: patch.standard_category_code }
        : {}),
      ...(patch.field_toggles !== undefined
        ? {
            field_toggles: {
              ...current.field_toggles,
              ...patch.field_toggles,
            },
          }
        : {}),
      ...(patch.is_active !== undefined ? { is_active: patch.is_active } : {}),
    };
    transactionCategoriesDb[idx] = updated;
    return jsonResponse(updated);
  }
  if (path === "/api/v1/money-accounts") {
    const perms = new Set(activeConfig.permissions ?? ALL_PERMISSIONS);
    const unmask = perms.has("parties.sensitive.read");
    const canManage = perms.has("finance.accounts.manage");
    const maskValue = (val: string | null) => {
      if (!val || unmask) return val;
      const chars = Array.from(val.trim());
      return chars.length <= 4 ? "****" : `****${chars.slice(-4).join("")}`;
    };
    const canReconcile = perms.has("finance.accounts.reconcile");
    const shapeAccount = (acc: MoneyAccount): MoneyAccount => ({
      ...acc,
      card_number: maskValue(acc.card_number),
      iban: maskValue(acc.iban),
      allowed_actions: [
        ...(canManage ? ["edit"] : []),
        ...(canReconcile && !acc.is_tip_box ? ["reconcile"] : []),
      ],
    });
    if (method === "POST") {
      const body = parseBody<MoneyAccountCreate>(init);
      const created: MoneyAccount = {
        id: `66666666-6666-4666-8666-6666666600${String(idCounter++).padStart(2, "0")}`,
        kind: body.kind,
        label: body.label,
        notes: body.notes ?? null,
        site_id: body.site_id ?? null,
        holder_party_id: body.holder_party_id ?? null,
        currency: body.currency ?? "IRR",
        bank_code: body.bank_code ?? null,
        bank_name: body.bank_name ?? null,
        account_number: body.account_number ?? null,
        iban: body.iban ?? null,
        card_number: body.card_number ?? null,
        is_tip_box: Boolean(body.is_tip_box),
        last_reconciled_at: null,
        last_reconciled_diff_minor: null,
        balance_minor_units: 0,
        is_active: true,
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString(),
      };
      moneyAccountsDb = [created, ...moneyAccountsDb];
      return jsonResponse(shapeAccount(created), 201);
    }
    if (isEmpty) return jsonResponse([]);
    const includeInactive = url.searchParams.get("include_inactive") === "true";
    const q = (url.searchParams.get("q") ?? "").trim().toLowerCase();
    const staleDays = Number(url.searchParams.get("not_reconciled_days"));
    const staleCutoff = Date.now() - staleDays * 86_400_000;
    const sortOldest = url.searchParams.get("sort") === "oldest_reconciled";
    const filtered = moneyAccountsDb
      .filter((acc) => includeInactive || acc.is_active)
      .filter((acc) => {
        if (!q) return true;
        return `${acc.label} ${acc.bank_name ?? ""} ${acc.card_number ?? ""} ${acc.account_number ?? ""}`
          .toLowerCase()
          .includes(q);
      })
      .filter((acc) => {
        if (!staleDays) return true;
        return (
          acc.last_reconciled_at === null ||
          Date.parse(acc.last_reconciled_at) <= staleCutoff
        );
      })
      .sort((a, b) => {
        if (!sortOldest) return 0;
        return (
          Date.parse(a.last_reconciled_at ?? "0") -
          Date.parse(b.last_reconciled_at ?? "0")
        );
      })
      .map(shapeAccount);
    return jsonResponse(filtered);
  }
  const reconciliationMatch =
    /^\/api\/v1\/(?:finance\/)?money-accounts\/([^/]+)\/reconciliations$/.exec(
      path,
    );
  if (reconciliationMatch) {
    const accountId = reconciliationMatch[1]!;
    const idx = moneyAccountsDb.findIndex((a) => a.id === accountId);
    if (idx === -1) return errorResponse(404, "money_account_not_found");
    const account = moneyAccountsDb[idx]!;
    const history = moneyReconciliationsDb.get(accountId) ?? [];
    if (method === "POST") {
      if (account.is_tip_box) {
        return errorResponse(409, "money_account_tip_box_reconcile_forbidden");
      }
      const body = parseBody<ReconcileMoneyAccountInput>(init);
      const now = new Date().toISOString();
      const system = account.balance_minor_units;
      const difference = body.counted_balance_minor - system;
      if (difference !== 0 && !body.reason?.trim()) {
        return errorResponse(400, "invalid_reason");
      }
      const row: Reconciliation = {
        id: `77777777-7777-4777-8777-${String(idCounter++).padStart(12, "0")}`,
        money_account_id: accountId,
        counted_balance_minor: body.counted_balance_minor,
        system_balance_minor: system,
        difference_minor: difference,
        reason: difference === 0 ? null : (body.reason?.trim() ?? null),
        reconciled_at: now,
        reconciled_by_subject: "mock-owner",
        reconciled_by_name: "مدیر نمونه",
        resulting_entry_id: difference === 0 ? null : crypto.randomUUID(),
        discrepancy_id: difference === 0 ? null : crypto.randomUUID(),
        discrepancy_status: difference === 0 ? null : "open",
        discrepancy_resolution_kind: null,
        created_at: now,
      };
      moneyReconciliationsDb.set(accountId, [row, ...history]);
      moneyAccountsDb[idx] = {
        ...account,
        balance_minor_units: body.counted_balance_minor,
        last_reconciled_at: now,
        last_reconciled_diff_minor: difference,
      };
      return jsonResponse(row, 201);
    }
    const page: ReconciliationPage = {
      items: history,
      page: 1,
      page_size: 50,
      total: history.length,
    };
    return jsonResponse(page);
  }
  const moneyAccountMatch = /^\/api\/v1\/money-accounts\/([^/]+)$/.exec(path);
  if (moneyAccountMatch) {
    const perms = new Set(activeConfig.permissions ?? ALL_PERMISSIONS);
    const unmask = perms.has("parties.sensitive.read");
    const canManage = perms.has("finance.accounts.manage");
    const maskValue = (val: string | null) => {
      if (!val || unmask) return val;
      const chars = Array.from(val.trim());
      return chars.length <= 4 ? "****" : `****${chars.slice(-4).join("")}`;
    };
    const id = moneyAccountMatch[1];
    const idx = moneyAccountsDb.findIndex((a) => a.id === id);
    if (idx === -1) return errorResponse(404, "money_account_not_found");
    if (method === "PATCH") {
      const patch = parseBody<MoneyAccountPatch>(init);
      const current = moneyAccountsDb[idx]!;
      const updated: MoneyAccount = {
        ...current,
        ...(patch.kind !== undefined ? { kind: patch.kind } : {}),
        ...(patch.label !== undefined ? { label: patch.label } : {}),
        ...(patch.notes !== undefined ? { notes: patch.notes || null } : {}),
        ...(patch.site_id !== undefined ? { site_id: patch.site_id } : {}),
        ...(patch.holder_party_id !== undefined
          ? { holder_party_id: patch.holder_party_id }
          : {}),
        ...(patch.bank_code !== undefined
          ? { bank_code: patch.bank_code || null }
          : {}),
        ...(patch.bank_name !== undefined
          ? { bank_name: patch.bank_name || null }
          : {}),
        ...(patch.account_number !== undefined
          ? { account_number: patch.account_number || null }
          : {}),
        ...(patch.iban !== undefined ? { iban: patch.iban || null } : {}),
        ...(patch.card_number !== undefined
          ? { card_number: patch.card_number || null }
          : {}),
        ...(patch.is_tip_box !== undefined
          ? { is_tip_box: patch.is_tip_box }
          : {}),
        ...(patch.is_active !== undefined
          ? { is_active: patch.is_active }
          : {}),
        updated_at: new Date().toISOString(),
      };
      moneyAccountsDb[idx] = updated;
    }
    const acc = moneyAccountsDb[idx]!;
    return jsonResponse({
      ...acc,
      card_number: maskValue(acc.card_number),
      iban: maskValue(acc.iban),
      allowed_actions: canManage
        ? acc.is_tip_box
          ? ["edit"]
          : ["edit", "reconcile"]
        : [],
    });
  }
  if (path === "/api/v1/structure/sites") {
    return jsonResponse(isEmpty ? [] : MOCK_SITES);
  }
  if (path === "/api/v1/parties") {
    const perms = new Set(activeConfig.permissions ?? ALL_PERMISSIONS);
    const unmask = perms.has("parties.sensitive.read");
    const maskParty = (party: Party): Party => ({
      ...party,
      ...(party.national_code
        ? {
            national_code: unmask
              ? party.national_code
              : `****${party.national_code.slice(-4)}`,
          }
        : {}),
      payment_details: (party.payment_details ?? []).map((detail) => ({
        ...detail,
        value: unmask ? detail.value : `****${detail.value.slice(-4)}`,
      })),
    });
    if (method === "POST") {
      const body = parseBody<CreatePartyInput>(init);
      const id = `aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaa00${String(idCounter++).padStart(2, "0")}`;
      const created: Party = {
        id,
        kind: body.kind,
        display_name: body.display_name,
        first_name: body.first_name,
        last_name: body.last_name,
        national_code: body.national_code,
        legal_name: body.legal_name,
        national_id: body.national_id,
        economic_code: body.economic_code,
        mobile: body.mobile,
        email: body.email,
        description: body.description,
        is_active: body.is_active ?? true,
        version: 1,
        roles: [],
        payment_details: [],
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString(),
      };
      partiesDb = [created, ...partiesDb];
      return jsonResponse(maskParty(created), 201);
    }
    const q = (url.searchParams.get("q") ?? "").trim().toLowerCase();
    const roleFilter = url.searchParams.get("role");
    const includeInactive = url.searchParams.get("include_inactive") === "true";
    const items = (isEmpty ? [] : partiesDb)
      .filter((party) => includeInactive || party.is_active)
      .filter((party) =>
        roleFilter
          ? (party.roles ?? []).some((item) => item.role === roleFilter)
          : true,
      )
      .filter((party) => {
        if (!q) return true;
        return (
          party.display_name.toLowerCase().includes(q) ||
          (party.mobile ?? "").toLowerCase().includes(q)
        );
      })
      .map(maskParty);
    return jsonResponse({
      items,
      page: 1,
      page_size: 100,
      total: items.length,
    });
  }
  if (path === "/api/v1/payments/spread" && method === "POST") {
    const body = parseBody<SpreadPaymentInput>(init);
    const totalMinor = Math.max(0, Number(body.amount || 0) * 10);
    let leftMinor = totalMinor;
    const allocations = transactionsDb
      .filter((e) => Number(e.remaining_minor_units) > 0)
      .map((e) => {
        const rem = Number(e.remaining_minor_units);
        const take = Math.min(leftMinor, rem);
        leftMinor -= take;
        return {
          entry_id: e.id,
          entry_title: e.title ?? null,
          category_name_fa: e.category_name_fa,
          category_name_en: e.category_name_en,
          due_on: e.due_on ?? null,
          occurred_at: e.purchase_at,
          total_minor_units: e.amount_minor_units,
          remaining_minor_units: e.remaining_minor_units,
          amount_minor_units: String(take),
        };
      });
    return jsonResponse({
      allocations,
      allocated_minor_units: String(totalMinor - leftMinor),
      unallocated_minor_units: String(leftMinor),
    });
  }
  if (path === "/api/v1/payments") {
    if (method === "POST") {
      const body = parseBody<FinancePaymentCreate>(init);
      const acc = moneyAccountsDb.find((a) => a.id === body.money_account_id);
      const party = MOCK_PARTIES.find(
        (p) => p.id === body.counterparty_party_id,
      );
      const totalMinor = Number(body.amount || 0) * 10;
      const allocs = (body.allocations ?? []).map((a, idx) => {
        const exp = transactionsDb.find((e) => e.id === a.entry_id);
        return {
          id: `alloc-new-${idCounter++}-${idx}`,
          entry_id: a.entry_id,
          entry_type: body.direction,
          entry_title: exp?.title ?? null,
          category_id: exp?.category_id ?? "",
          category_name_fa: exp?.category_name_fa ?? "",
          category_name_en: exp?.category_name_en ?? "",
          entry_total_minor_units: exp?.amount_minor_units ?? "0",
          amount_minor_units: String(Number(a.amount || 0) * 10),
          created_at: new Date().toISOString(),
          restricted: false,
        };
      });
      const allocatedMinor = allocs.reduce(
        (sum, item) => sum + Number(item.amount_minor_units),
        0,
      );
      const unallocatedMinor = Math.max(0, totalMinor - allocatedMinor);
      const created: FinancePayment = {
        id: `88888888-8888-4888-8888-8888888801${String(idCounter++).padStart(2, "0")}`,
        direction: body.direction,
        money_account_id: body.money_account_id,
        money_account_label: acc?.label ?? null,
        counterparty_party_id: body.counterparty_party_id ?? null,
        counterparty_name: party?.display_name ?? null,
        payment_detail_id: body.payment_detail_id ?? null,
        entered_amount: body.amount,
        amount_minor_units: String(totalMinor),
        allocated_minor_units: String(allocatedMinor),
        unallocated_minor_units: String(unallocatedMinor),
        paid_at: body.paid_at ?? new Date().toISOString(),
        recorded_at: new Date().toISOString(),
        method: body.method,
        reference: body.reference ?? null,
        note: body.note ?? null,
        recorded_by_subject: MOCK_USER_SUBJECT,
        recorded_by_name: "علیرضای جعفرتاش",
        allocations: allocs,
        allowed_actions: unallocatedMinor > 0 ? ["allocate", "void"] : ["void"],
      };
      paymentsDb = [created, ...paymentsDb];
      return jsonResponse(created, 201);
    }
    if (isEmpty) {
      return jsonResponse({ items: [], page: 1, page_size: 50, total: 0 });
    }
    const dir = url.searchParams.get("direction");
    const methodFilter = url.searchParams.get("method");
    const unallocatedOnly = url.searchParams.get("unallocated") === "true";
    const includeVoided = url.searchParams.get("include_voided") === "true";
    const items = paymentsDb.filter((p) => {
      if (!includeVoided && p.voided_at) return false;
      if (dir && p.direction !== dir) return false;
      if (methodFilter && p.method !== methodFilter) return false;
      if (unallocatedOnly && Number(p.unallocated_minor_units) <= 0) {
        return false;
      }
      return true;
    });
    return jsonResponse({ items, page: 1, page_size: 50, total: items.length });
  }
  const paymentAllocateMatch =
    /^\/api\/v1\/payments\/([^/]+)\/allocations$/.exec(path);
  if (paymentAllocateMatch && method === "POST") {
    const id = paymentAllocateMatch[1];
    const body = parseBody<PaymentAllocateInput>(init);
    const idx = paymentsDb.findIndex((p) => p.id === id);
    if (idx === -1) return errorResponse(404, "payment_not_found");
    const current = paymentsDb[idx]!;
    const addedAllocs = (body.allocations ?? []).map((a, i) => {
      const exp = transactionsDb.find((e) => e.id === a.entry_id);
      return {
        id: `alloc-more-${idCounter++}-${i}`,
        entry_id: a.entry_id,
        entry_type: current.direction,
        entry_title: exp?.title ?? null,
        category_id: exp?.category_id ?? "",
        category_name_fa: exp?.category_name_fa ?? "",
        category_name_en: exp?.category_name_en ?? "",
        entry_total_minor_units: exp?.amount_minor_units ?? "0",
        amount_minor_units: String(Number(a.amount || 0) * 10),
        created_at: new Date().toISOString(),
        restricted: false,
      };
    });
    const nextAllocs = [...current.allocations, ...addedAllocs];
    const allocMinor = nextAllocs.reduce(
      (sum, item) => sum + Number(item.amount_minor_units),
      0,
    );
    const unallocMinor = Math.max(
      0,
      Number(current.amount_minor_units) - allocMinor,
    );
    const updated: FinancePayment = {
      ...current,
      allocations: nextAllocs,
      allocated_minor_units: String(allocMinor),
      unallocated_minor_units: String(unallocMinor),
      allowed_actions: unallocMinor > 0 ? ["allocate", "void"] : ["void"],
    };
    paymentsDb[idx] = updated;
    return jsonResponse(updated);
  }
  const paymentVoidMatch = /^\/api\/v1\/payments\/([^/]+)\/void$/.exec(path);
  if (paymentVoidMatch && method === "POST") {
    const id = paymentVoidMatch[1];
    const body = parseBody<VoidTransactionPaymentInput>(init);
    const idx = paymentsDb.findIndex((p) => p.id === id);
    if (idx === -1) return errorResponse(404, "payment_not_found");
    const updated: FinancePayment = {
      ...paymentsDb[idx]!,
      voided_at: new Date().toISOString(),
      void_reason: body.reason,
      allowed_actions: [],
    };
    paymentsDb[idx] = updated;
    return jsonResponse(updated);
  }
  const paymentDetailMatch = /^\/api\/v1\/payments\/([^/]+)$/.exec(path);
  if (paymentDetailMatch && method === "GET") {
    const found =
      paymentsDb.find((p) => p.id === paymentDetailMatch[1]) ?? paymentsDb[0];
    return found
      ? jsonResponse(found)
      : errorResponse(404, "payment_not_found");
  }
  const partyDetailMatch = path.match(/^\/api\/v1\/parties\/([^/]+)$/);
  if (partyDetailMatch) {
    const id = partyDetailMatch[1]!;
    const perms = new Set(activeConfig.permissions ?? ALL_PERMISSIONS);
    const unmask = perms.has("parties.sensitive.read");
    const maskParty = (party: Party): Party => ({
      ...party,
      ...(party.national_code
        ? {
            national_code: unmask
              ? party.national_code
              : `****${party.national_code.slice(-4)}`,
          }
        : {}),
      payment_details: (party.payment_details ?? []).map((detail) => ({
        ...detail,
        value: unmask ? detail.value : `****${detail.value.slice(-4)}`,
      })),
    });
    const idx = partiesDb.findIndex((party) => party.id === id);
    if (idx === -1) return errorResponse(404, "not_found");
    if (method === "PATCH") {
      const body = parseBody<UpdatePartyInput>(init);
      const current = partiesDb[idx]!;
      const updated: Party = {
        ...current,
        ...(body.kind !== undefined ? { kind: body.kind } : {}),
        ...(body.display_name !== undefined
          ? { display_name: body.display_name }
          : {}),
        ...(body.first_name !== undefined
          ? { first_name: body.first_name }
          : {}),
        ...(body.last_name !== undefined ? { last_name: body.last_name } : {}),
        ...(body.national_code !== undefined
          ? { national_code: body.national_code }
          : {}),
        ...(body.legal_name !== undefined
          ? { legal_name: body.legal_name }
          : {}),
        ...(body.national_id !== undefined
          ? { national_id: body.national_id }
          : {}),
        ...(body.economic_code !== undefined
          ? { economic_code: body.economic_code }
          : {}),
        ...(body.mobile !== undefined ? { mobile: body.mobile } : {}),
        ...(body.email !== undefined ? { email: body.email } : {}),
        ...(body.description !== undefined
          ? { description: body.description }
          : {}),
        ...(body.is_active !== undefined ? { is_active: body.is_active } : {}),
        version: current.version + 1,
        updated_at: new Date().toISOString(),
      };
      partiesDb[idx] = updated;
    }
    return jsonResponse(maskParty(partiesDb[idx]!));
  }
  const partyLinkMatch = path.match(/^\/api\/v1\/parties\/([^/]+)\/link$/);
  if (partyLinkMatch && method === "POST") {
    const id = partyLinkMatch[1]!;
    const idx = partiesDb.findIndex((p) => p.id === id);
    if (idx === -1) return errorResponse(404, "not_found");
    const body = parseBody<LinkPartyMemberInput>(init);
    const updated: Party = {
      ...partiesDb[idx]!,
      user_subject: body.subject,
      version: partiesDb[idx]!.version + 1,
    };
    partiesDb[idx] = updated;
    return jsonResponse(updated);
  }
  const partyRolesMatch = path.match(/^\/api\/v1\/parties\/([^/]+)\/roles$/);
  if (partyRolesMatch && method === "POST") {
    const id = partyRolesMatch[1]!;
    const idx = partiesDb.findIndex((p) => p.id === id);
    if (idx === -1) return errorResponse(404, "not_found");
    const body = parseBody<PartyRoleInput>(init);
    const created = {
      id: `r0000000-0000-4000-8000-0000000000${String(idCounter++).padStart(2, "0")}`,
      party_id: id,
      role: body.role,
      since: body.since,
      until: body.until,
      created_at: new Date().toISOString(),
    };
    const prev = partiesDb[idx]!.roles ?? [];
    partiesDb[idx] = {
      ...partiesDb[idx]!,
      roles: [...prev.filter((r) => r.role !== body.role), created],
    };
    return jsonResponse(created, 201);
  }
  const partyRoleDeleteMatch = path.match(
    /^\/api\/v1\/parties\/([^/]+)\/roles\/([^/]+)$/,
  );
  if (partyRoleDeleteMatch && method === "DELETE") {
    const id = partyRoleDeleteMatch[1]!;
    const role = partyRoleDeleteMatch[2] as PartyRole;
    const idx = partiesDb.findIndex((p) => p.id === id);
    if (idx === -1) return errorResponse(404, "not_found");
    partiesDb[idx] = {
      ...partiesDb[idx]!,
      roles: (partiesDb[idx]!.roles ?? []).filter((r) => r.role !== role),
    };
    return new Response(null, { status: 204 });
  }
  const partyPayMatch = path.match(
    /^\/api\/v1\/parties\/([^/]+)\/payment-details$/,
  );
  if (partyPayMatch) {
    const id = partyPayMatch[1]!;
    const idx = partiesDb.findIndex((p) => p.id === id);
    if (idx === -1) return errorResponse(404, "not_found");
    const perms = new Set(activeConfig.permissions ?? ALL_PERMISSIONS);
    const unmask = perms.has("parties.sensitive.read");
    const maskDetail = (
      detail: NonNullable<Party["payment_details"]>[number],
    ) => ({
      ...detail,
      value: unmask ? detail.value : `****${detail.value.slice(-4)}`,
    });
    if (method === "POST") {
      const body = parseBody<PartyPaymentDetailInput>(init);
      const created = {
        id: `d0000000-0000-4000-8000-0000000000${String(idCounter++).padStart(2, "0")}`,
        party_id: id,
        kind: body.kind,
        value: body.value,
        bank_code: body.bank_code,
        holder_name: body.holder_name,
        is_default: Boolean(body.is_default),
        is_active: true,
        created_at: new Date().toISOString(),
      };
      const prev = partiesDb[idx]!.payment_details ?? [];
      partiesDb[idx] = {
        ...partiesDb[idx]!,
        payment_details: [
          created,
          ...prev.map((d) =>
            created.is_default ? { ...d, is_default: false } : d,
          ),
        ],
      };
      return jsonResponse(maskDetail(created), 201);
    }
    const includeInactive = url.searchParams.get("include_inactive") === "true";
    const list = (partiesDb[idx]!.payment_details ?? [])
      .filter((d) => includeInactive || d.is_active)
      .map(maskDetail);
    return jsonResponse(list);
  }
  const partyPayActionMatch = path.match(
    /^\/api\/v1\/parties\/([^/]+)\/payment-details\/([^/]+)\/(replace|deactivate)$/,
  );
  if (partyPayActionMatch && method === "POST") {
    const id = partyPayActionMatch[1]!;
    const detailId = partyPayActionMatch[2]!;
    const action = partyPayActionMatch[3]!;
    const idx = partiesDb.findIndex((p) => p.id === id);
    if (idx === -1) return errorResponse(404, "not_found");
    const prev = partiesDb[idx]!.payment_details ?? [];
    if (action === "deactivate") {
      partiesDb[idx] = {
        ...partiesDb[idx]!,
        payment_details: prev.map((d) =>
          d.id === detailId ? { ...d, is_active: false } : d,
        ),
      };
      return new Response(null, { status: 204 });
    }
    const body = parseBody<PartyPaymentDetailInput>(init);
    const created = {
      id: `d0000000-0000-4000-8000-0000000000${String(idCounter++).padStart(2, "0")}`,
      party_id: id,
      kind: body.kind,
      value: body.value,
      bank_code: body.bank_code,
      holder_name: body.holder_name,
      is_default: Boolean(body.is_default),
      is_active: true,
      created_at: new Date().toISOString(),
    };
    partiesDb[idx] = {
      ...partiesDb[idx]!,
      payment_details: [
        created,
        ...prev.map((d) =>
          d.id === detailId
            ? { ...d, is_active: false, is_default: false }
            : created.is_default
              ? { ...d, is_default: false }
              : d,
        ),
      ],
    };
    return jsonResponse(created, 201);
  }
  if (path === "/api/v1/current-accounts") {
    const q = (url.searchParams.get("q") ?? "").trim().toLowerCase();
    const dir = url.searchParams.get("direction");
    const items = (isEmpty ? [] : currentAccountsDb)
      .map((acct) => {
        const party = partiesDb.find((p) => p.id === acct.party_id);
        return {
          party_id: acct.party_id,
          display_name: party?.display_name ?? acct.party_id,
          nature: acct.nature,
          balance_minor_units: acct.balance_minor_units,
          direction: acct.direction,
        };
      })
      .filter((item) => (!dir ? true : item.direction === dir))
      .filter((item) =>
        !q ? true : item.display_name.toLowerCase().includes(q),
      );
    return jsonResponse({
      items,
      page: 1,
      page_size: 100,
      total: items.length,
      scope: "org",
    });
  }
  const currentAccountMatch = path.match(
    /^\/api\/v1\/current-accounts\/([^/]+)$/,
  );
  if (currentAccountMatch) {
    const partyId = currentAccountMatch[1]!;
    const found = currentAccountsDb.find((a) => a.party_id === partyId);
    if (!found) return errorResponse(404, "not_found");
    const from = url.searchParams.get("from");
    const to = url.searchParams.get("to");
    const movements = found.movements.filter((m) => {
      if (from && m.occurred_at < from) return false;
      if (to && m.occurred_at > to) return false;
      return true;
    });
    return jsonResponse({
      ...found,
      movements,
      total: movements.length,
    });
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
  if (path === "/api/v1/reference-units") {
    return jsonResponse(MOCK_API_REFERENCE_UNITS);
  }
  if (path === "/api/v1/reports/profit-and-loss") {
    const unit = url.searchParams.get("unit") ?? "TOMAN";
    return jsonResponse({
      unit,
      decimals: unit === "TOMAN" ? 0 : 2,
      sales: {
        gross: unit === "TOMAN" ? "150000000" : "2500.00",
        refunds: unit === "TOMAN" ? "5000000" : "80.00",
        net: unit === "TOMAN" ? "145000000" : "2420.00",
        by_category: [
          {
            category_id: "cat-sales-1",
            name_fa: "فروش سالن",
            name_en: "Dine-in sales",
            amount: unit === "TOMAN" ? "145000000" : "2420.00",
          },
        ],
      },
      cost_of_sales: {
        total: unit === "TOMAN" ? "52000000" : "860.00",
        by_category: [
          {
            category_id: "cat-cos-1",
            name_fa: "مواد اولیه",
            name_en: "Ingredients",
            amount: unit === "TOMAN" ? "52000000" : "860.00",
          },
        ],
      },
      gross_profit: unit === "TOMAN" ? "93000000" : "1560.00",
      food_cost_percent: "35.86",
      staff: {
        total: unit === "TOMAN" ? "30000000" : "500.00",
        by_category: [],
        payroll_masked: false,
        by_person: [
          {
            party_id: "p-1",
            name: "علی رضایی",
            amount: unit === "TOMAN" ? "30000000" : "500.00",
          },
        ],
      },
      operating: {
        total: unit === "TOMAN" ? "18000000" : "300.00",
        by_category: [
          {
            category_id: "cat-op-1",
            name_fa: "اجاره",
            name_en: "Rent",
            amount: unit === "TOMAN" ? "18000000" : "300.00",
          },
        ],
      },
      operating_profit: unit === "TOMAN" ? "45000000" : "760.00",
      labor_cost_percent: "20.69",
      other_income: { total: "0", by_category: [] },
      tax: { total: "0", by_category: [] },
      net_profit: unit === "TOMAN" ? "45000000" : "760.00",
      outside_profit: {
        assets: "0",
        owner: "0",
        financing: "0",
        held_for_others: "0",
        transfers: { in: "0", out: "0", net: "0" },
      },
      valuation_warnings: { stale_count: 0, missing_count: 0 },
    });
  }
  if (path === "/api/v1/reports/cash") {
    return jsonResponse({
      currency: "IRR",
      total_balance_minor: "125000000",
      accounts: [
        {
          account_id: "acc-cash-1",
          kind: "cash",
          label: "صندوق سالن",
          site_name: "شعبه مرکزی",
          currency: "IRR",
          is_tip_box: false,
          is_active: true,
          balance_minor_units: "125000000",
        },
      ],
    });
  }
  if (path === "/api/v1/reports/totals") {
    const groupBy = url.searchParams.get("group_by") ?? "site";
    const unit = url.searchParams.get("unit") ?? "TOMAN";
    return jsonResponse({
      group_by: groupBy,
      unit,
      decimals: unit === "TOMAN" ? 0 : 2,
      groups: [
        {
          key: "site-1",
          label: "شعبه مرکزی",
          label_fa: "شعبه مرکزی",
          label_en: "Main branch",
          in_amount: "60000000",
          out_amount: "15000000",
          net_amount: "45000000",
          amount: "45000000",
          entry_count: 120,
          stale_count: 0,
          missing_count: 0,
        },
      ],
      total_in: "60000000",
      total_out: "15000000",
      total_net: "45000000",
      entry_count: 120,
      valuation_warnings: { stale_count: 0, missing_count: 0 },
    });
  }
  if (path === "/api/v1/transfers" && method === "POST") {
    const body = parseBody<TransferCreate>(init);
    const fromAcc = moneyAccountsDb.find((a) => a.id === body.money_account_id);
    const toAcc = moneyAccountsDb.find(
      (a) => a.id === body.to_money_account_id,
    );
    const created: Entry = {
      id: `99999999-9999-4999-8999-9999999900${String(idCounter++).padStart(2, "0")}`,
      type: "transfer",
      version: 1,
      status: "posted",
      payment_status: "paid",
      record_status: "posted",
      title: body.title ?? null,
      currency_code: "IRR",
      currency_label: "تومان",
      denomination_code: "TOMAN",
      entered_amount: body.amount,
      amount_minor_units: String(Number(body.amount) * 10),
      amount_paid_units: String(Number(body.amount) * 10),
      amount_remaining_units: "0",
      notes: body.notes ?? null,
      occurred_at: body.occurred_at ?? new Date().toISOString(),
      purchase_at: body.occurred_at ?? new Date().toISOString(),
      money_account_id: body.money_account_id,
      money_account_name: fromAcc?.label ?? null,
      to_money_account_id: body.to_money_account_id,
      to_money_account_name: toAcc?.label ?? null,
      recorded_by_subject: MOCK_USER_SUBJECT,
      recorded_by_name: "علیرضای جعفرتاش",
      uploader_subject: MOCK_USER_SUBJECT,
      uploader_name: "علیرضای جعفرتاش",
      attachment_count: 0,
      has_receipt: false,
      recorded_at: new Date().toISOString(),
      created_at: new Date().toISOString(),
      allowed_actions: ["edit", "void"],
    };
    entriesDb = [created, ...entriesDb];
    return jsonResponse(created, 201);
  }
  if (path === "/api/v1/entries") {
    if (method === "POST") {
      const body = parseBody<EntryCreate>(init);
      const cat = transactionCategoriesDb.find(
        (c) => c.id === body.category_id,
      );
      const acc = moneyAccountsDb.find((a) => a.id === body.money_account_id);
      const counterparty =
        providersDb.find((p) => p.id === body.counterparty_party_id) ??
        MOCK_PARTIES.find((p) => p.id === body.counterparty_party_id);
      const person = MOCK_PARTIES.find((p) => p.id === body.person_party_id);
      const amount = Number(body.amount ?? 0);
      const paid = Number(body.payment?.amount ?? 0);
      const remaining = Math.max(amount - paid, 0);
      const created: Entry = {
        id: `99999999-9999-4999-8999-9999999900${String(idCounter++).padStart(2, "0")}`,
        type: body.type,
        version: 1,
        status: "posted",
        payment_status:
          remaining === 0 ? "paid" : paid > 0 ? "partial" : "unpaid",
        record_status: "posted",
        title: body.title ?? null,
        category_id: body.category_id,
        category_name_fa: cat?.name_fa ?? null,
        category_name_en: cat?.name_en ?? null,
        nature: cat?.nature ?? null,
        currency_code: "IRR",
        currency_label: "تومان",
        denomination_code: "TOMAN",
        entered_amount: String(amount),
        amount_minor_units: String(amount * 10),
        amount_paid_units: String(paid * 10),
        amount_remaining_units: String(remaining * 10),
        notes: body.notes ?? null,
        occurred_at: body.occurred_at ?? new Date().toISOString(),
        purchase_at: body.occurred_at ?? new Date().toISOString(),
        period_from: body.period_from ?? null,
        period_to: body.period_to ?? null,
        due_on: body.due_on ?? null,
        money_account_id: body.money_account_id ?? null,
        money_account_name: acc?.label ?? null,
        counterparty_party_id: body.counterparty_party_id ?? null,
        counterparty_name:
          counterparty && "name" in counterparty
            ? counterparty.name
            : (counterparty?.display_name ?? null),
        person_party_id: body.person_party_id ?? null,
        person_name: person?.display_name ?? null,
        site_id: body.site_id ?? null,
        recorded_by_subject: MOCK_USER_SUBJECT,
        recorded_by_name: "علیرضای جعفرتاش",
        uploader_subject: MOCK_USER_SUBJECT,
        uploader_name: "علیرضای جعفرتاش",
        attachments: [],
        attachment_count: 0,
        has_receipt: false,
        recorded_at: new Date().toISOString(),
        created_at: new Date().toISOString(),
        allowed_actions: ["edit", "void", "pay", "attach", "override_rate"],
      };
      entriesDb = [created, ...entriesDb];
      return jsonResponse(created, 201);
    }
    const items = filterEntries(url);
    return jsonResponse({
      items,
      page: 1,
      page_size: 20,
      total: items.length,
    });
  }
  const entryDetailMatch = /^\/api\/v1\/entries\/([^/]+)$/.exec(path);
  if (entryDetailMatch) {
    const id = entryDetailMatch[1];
    const idx = entriesDb.findIndex((e) => e.id === id);
    const current = idx >= 0 ? entriesDb[idx] : entriesDb[0];
    if (!current) return errorResponse(404, "entry_not_found");
    if (method === "PUT") {
      const patch = parseBody<EntryUpdate>(init);
      const updated: Entry = {
        ...current,
        version: current.version + 1,
        ...(patch.title !== undefined ? { title: patch.title } : {}),
        ...(patch.amount !== undefined
          ? {
              entered_amount: patch.amount,
              amount_minor_units: String(Number(patch.amount) * 10),
            }
          : {}),
        ...(patch.notes !== undefined ? { notes: patch.notes } : {}),
        ...(patch.occurred_at !== undefined && patch.occurred_at
          ? { occurred_at: patch.occurred_at, purchase_at: patch.occurred_at }
          : {}),
        ...(patch.due_on !== undefined ? { due_on: patch.due_on } : {}),
      };
      if (idx >= 0) entriesDb[idx] = updated;
      return jsonResponse(updated);
    }
    return jsonResponse(current);
  }
  const entryVoidMatch = /^\/api\/v1\/entries\/([^/]+)\/void$/.exec(path);
  if (entryVoidMatch && method === "POST") {
    const id = entryVoidMatch[1];
    const body = parseBody<EntryVoidRequest>(init);
    const idx = entriesDb.findIndex((e) => e.id === id);
    if (idx === -1) return errorResponse(404, "entry_not_found");
    const updated: Entry = {
      ...entriesDb[idx]!,
      record_status: "void",
      status: "void",
      voided_at: new Date().toISOString(),
      void_reason: body.reason ?? null,
      allowed_actions: [],
    };
    entriesDb[idx] = updated;
    return jsonResponse(updated);
  }
  const entryValuationsMatch = /^\/api\/v1\/entries\/([^/]+)\/valuations$/.exec(
    path,
  );
  if (entryValuationsMatch) {
    const found = entriesDb.find((e) => e.id === entryValuationsMatch[1]);
    return jsonResponse(found?.valuations ?? []);
  }
  const entryValuationOverrideMatch =
    /^\/api\/v1\/entries\/([^/]+)\/valuations\/([^/]+)$/.exec(path);
  if (entryValuationOverrideMatch && method === "PUT") {
    const [, entryId, unit] = entryValuationOverrideMatch;
    const body = parseBody<ManualValuationOverrideRequest>(init);
    const idx = entriesDb.findIndex((e) => e.id === entryId);
    if (idx === -1) return errorResponse(404, "entry_not_found");
    const entry = entriesDb[idx]!;
    const vals = [...(entry.valuations ?? [])];
    const vIdx = vals.findIndex((v) => v.unit === unit);
    const updatedVal = {
      unit: unit!,
      rate_in_irr: body.rate_in_irr,
      quoted_at: new Date().toISOString(),
      source: "manual",
      equivalent_amount: (
        Number(entry.amount_minor_units) / Number(body.rate_in_irr || 1)
      ).toFixed(2),
      is_stale: false,
      missing: false,
      is_manual_override: true,
    };
    if (vIdx >= 0) vals[vIdx] = updatedVal;
    else vals.push(updatedVal);
    entriesDb[idx] = { ...entry, valuations: vals };
    return jsonResponse(updatedVal);
  }
  const entryAttachCollectionMatch =
    /^\/api\/v1\/entries\/([^/]+)\/attachments$/.exec(path);
  if (entryAttachCollectionMatch && method === "POST") {
    const entryId = entryAttachCollectionMatch[1];
    const idx = entriesDb.findIndex((e) => e.id === entryId);
    if (idx === -1) return errorResponse(404, "entry_not_found");
    const entry = entriesDb[idx]!;
    const created: Attachment = {
      id: `att-${idCounter++}`,
      owner_type: "entry",
      owner_id: entry.id,
      kind: "receipt",
      caption: null,
      media_type: "image/png",
      original_filename: "receipt.png",
      size_bytes: 12_400,
      sha256: null,
      position: entry.attachments?.length ?? 0,
      created_at: new Date().toISOString(),
      created_by_subject: MOCK_USER_SUBJECT,
    };
    const nextAttachments = [...(entry.attachments ?? []), created];
    entriesDb[idx] = {
      ...entry,
      attachments: nextAttachments,
      attachment_count: nextAttachments.length,
      has_receipt: nextAttachments.some((a) => a.kind === "receipt"),
    };
    return jsonResponse(created, 201);
  }
  if (/^\/api\/v1\/entries\/[^/]+\/attachments\/[^/]+\/file$/.test(path)) {
    return new Response(MOCK_FRYTO_SVG, {
      status: 200,
      headers: { "Content-Type": "image/svg+xml" },
    });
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
        MOCK_TRANSACTION_CATEGORIES.find((c) => c.id === body.category_id) ??
        MOCK_TRANSACTION_CATEGORIES[0]!;
      const amount = Number(body.entered_amount ?? 0);
      const paid = Number(body.paid_entered_amount ?? 0);
      const remaining = Math.max(amount - paid, 0);
      const created: Transaction = {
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
      transactionsDb = [created, ...transactionsDb];
      return jsonResponse(created, 201);
    }
    const items = filterTransactions(url);
    return jsonResponse({
      items,
      page: 1,
      page_size: 20,
      total: items.length,
    });
  }
  const transactionDetailMatch = /^\/api\/v1\/transactions\/([^/]+)$/.exec(
    path,
  );
  if (transactionDetailMatch && method === "GET") {
    const found =
      transactionsDb.find((e) => e.id === transactionDetailMatch[1]) ??
      transactionsDb[0];
    return found
      ? jsonResponse(found)
      : errorResponse(404, "expense_not_found");
  }
  const transactionPayMatch =
    /^\/api\/v1\/transactions\/([^/]+)\/payments$/.exec(path);
  if (transactionPayMatch && method === "POST") {
    const body = parseBody<{
      entered_amount?: string;
      method?: TransactionPayment["method"];
      paid_at?: string;
      reference?: string | null;
      note?: string | null;
    }>(init);
    const payment: TransactionPayment = {
      id: `88888888-8888-4888-8888-8888888800${String(idCounter++).padStart(2, "0")}`,
      expense_id: transactionPayMatch[1] ?? "",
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
  if (/^\/api\/v1\/transactions\/[^/]+\/revisions$/.test(path)) {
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

  const sales = salesMockResponse(path, method, isEmpty);
  if (sales !== null) return jsonResponse(sales);

  // People, IAM, Members, Plan, Modules
  if (path === "/api/v1/people/state") {
    return jsonResponse({
      version: 1,
      state: isEmpty ? null : MOCK_PEOPLE_STATE,
    });
  }
  if (path === "/api/v1/people/payslips") {
    const period = url.searchParams.get("period") ?? "1405-09";
    return jsonResponse({
      period,
      payslips: isEmpty
        ? []
        : [
            {
              id: "ps-story-1",
              period,
              employee_id: MOCK_PEOPLE_STATE.employees[0]?.id ?? "emp-1",
              party_id: "party-1",
              engagement_id: "eng-1",
              status: "approved",
              version: 1,
              currency: "IRR",
              allowance_minor_units: "15000000",
              gross_minor_units: "165000000",
              kpi_bonus_minor_units: "0",
              deduction_minor_units: "10000000",
              net_minor_units: "155000000",
            },
          ],
    });
  }
  if (path.startsWith("/api/v1/people/payslips/")) {
    const id =
      path.slice("/api/v1/people/payslips/".length).split("/")[0] ??
      "ps-story-1";
    return jsonResponse({
      id,
      period: "1405-09",
      employee_id: MOCK_PEOPLE_STATE.employees[0]?.id ?? "emp-1",
      party_id: "party-1",
      engagement_id: "eng-1",
      status: "approved",
      version: 1,
      currency: "IRR",
      allowance_minor_units: "15000000",
      gross_minor_units: "165000000",
      kpi_bonus_minor_units: "0",
      deduction_minor_units: "10000000",
      net_minor_units: "155000000",
      advance_settlement_minor_units: "25000000",
      lines: [
        {
          position: 1,
          kind: "base",
          code: "base",
          amount_minor_units: "150000000",
        },
        {
          position: 2,
          kind: "allowance",
          code: "housing",
          amount_minor_units: "15000000",
        },
        {
          position: 3,
          kind: "deduction",
          code: "tax",
          amount_minor_units: "10000000",
        },
      ],
    });
  }
  if (path === "/api/v1/people/work-logs") {
    const period = url.searchParams.get("period") ?? "1405-09";
    return jsonResponse({
      period,
      items: isEmpty
        ? []
        : [
            {
              id: "wl-story-1",
              engagement_id: "eng-story-1",
              party_id: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaa01",
              site_id: "site-main",
              log_date: "2026-12-08",
              minutes: 450,
              note: "شیفت صبح",
              recorded_by: "sub-manager",
              created_at: "2026-12-08T08:00:00Z",
            },
          ],
    });
  }
  if (path === "/api/v1/people/engagement-rates") {
    return jsonResponse({
      rate_in_effect: {
        effective_from: "2026-11-01",
        rate_minor_units: "3500000",
      },
      history: [
        {
          effective_from: "2026-11-01",
          rate_minor_units: "3500000",
        },
      ],
    });
  }
  if (path === "/api/v1/parties/lookup") {
    return jsonResponse({
      items: isEmpty
        ? []
        : [
            {
              id: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaa01",
              name: "علی رضایی",
              type: "person",
              roles: ["staff"],
              status: "active",
            },
          ],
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
    const groups = new Map<string, typeof MOCK_IAM_PERMISSIONS>();
    for (const permission of MOCK_IAM_PERMISSIONS) {
      const bucket = groups.get(permission.module);
      if (bucket) bucket.push(permission);
      else groups.set(permission.module, [permission]);
    }
    return jsonResponse(
      [...groups.entries()]
        .sort(([left], [right]) => left.localeCompare(right))
        .map(([module, permissions]) => ({ module, permissions })),
    );
  }
  if (path === "/api/v1/iam/roles") {
    return jsonResponse(MOCK_IAM_ROLES);
  }
  if (path === "/api/v1/iam/assignments") {
    const subject = url.searchParams.get("subject");
    return jsonResponse(
      subject
        ? MOCK_IAM_ASSIGNMENTS.filter((entry) => entry.subject === subject)
        : MOCK_IAM_ASSIGNMENTS,
    );
  }
  if (path === "/api/v1/iam/mcp-settings") {
    const mcpMode = effectiveMcpMode();
    if (mcpMode === "error") {
      return errorResponse(500, "internal_error", "simulated MCP error");
    }
    if (method === "PUT") {
      const input = parseBody<{
        writes_enabled?: boolean;
        max_write_amount_minor_units?: number | null;
      }>(init);
      mcpSettingsDb = {
        ...mcpSettingsDb,
        writes_enabled: input.writes_enabled ?? mcpSettingsDb.writes_enabled,
        max_write_amount_minor_units:
          input.max_write_amount_minor_units !== undefined
            ? input.max_write_amount_minor_units
            : mcpSettingsDb.max_write_amount_minor_units,
        updated_by: MOCK_USER_SUBJECT,
        updated_at: new Date().toISOString(),
      };
      return jsonResponse(mcpSettingsDb);
    }
    if (mcpMode === "empty") {
      return jsonResponse({
        writes_enabled: false,
        max_write_amount_minor_units: null,
      });
    }
    return jsonResponse(mcpSettingsDb);
  }
  if (path === "/api/v1/oauth/connections" && method === "GET") {
    const mcpMode = effectiveMcpMode();
    if (mcpMode === "error") {
      return errorResponse(500, "internal_error", "simulated MCP error");
    }
    if (mcpMode === "empty") return jsonResponse({ connections: [] });
    const scope = url.searchParams.get("scope");
    const userId = url.searchParams.get("user_id");
    let connections = mcpConnectionsDb;
    if (scope === "self") {
      connections = connections.filter(
        (entry) => entry.user_id === MOCK_USER_SUBJECT,
      );
    }
    if (userId) {
      connections = connections.filter((entry) => entry.user_id === userId);
    }
    return jsonResponse({ connections });
  }
  const oauthConnectionMatch = /^\/api\/v1\/oauth\/connections\/([^/]+)$/.exec(
    path,
  );
  if (oauthConnectionMatch && method === "DELETE") {
    if (effectiveMcpMode() === "error") {
      return errorResponse(500, "internal_error", "simulated MCP error");
    }
    const id = decodeURIComponent(oauthConnectionMatch[1] ?? "");
    const idx = mcpConnectionsDb.findIndex((entry) => entry.id === id);
    if (idx === -1) return errorResponse(404, "not_found");
    mcpConnectionsDb[idx] = {
      ...mcpConnectionsDb[idx]!,
      revoked_at: new Date().toISOString(),
    };
    return jsonResponse({ status: "revoked" });
  }
  if (path === "/api/v1/iam/mcp-audit" && method === "GET") {
    const mcpMode = effectiveMcpMode();
    if (mcpMode === "error") {
      return errorResponse(500, "internal_error", "simulated MCP error");
    }
    const decision = url.searchParams.get("decision");
    const subject = url.searchParams.get("subject");
    const toolName = url.searchParams.get("tool_name");
    const pageSizeRaw = Number(url.searchParams.get("page_size") ?? "20");
    const pageSize = Number.isFinite(pageSizeRaw)
      ? Math.min(Math.max(Math.trunc(pageSizeRaw), 1), 100)
      : 20;
    const cursorRaw = url.searchParams.get("cursor");
    const parsedOffset = cursorRaw
      ? Number.parseInt(cursorRaw.replace(/^cursor:/, ""), 10)
      : 0;
    const start =
      Number.isFinite(parsedOffset) && parsedOffset > 0 ? parsedOffset : 0;
    const filtered =
      mcpMode === "empty"
        ? []
        : MOCK_MCP_AUDIT.filter((entry) => {
            if (decision && entry.decision !== decision) return false;
            if (subject && entry.subject !== subject) return false;
            if (toolName && entry.tool_name !== toolName) return false;
            return true;
          });
    const items = filtered.slice(start, start + pageSize);
    const nextOffset = start + items.length;
    return jsonResponse({
      items,
      page: Math.floor(start / pageSize) + 1,
      page_size: pageSize,
      total: filtered.length,
      ...(nextOffset < filtered.length
        ? { next_cursor: `cursor:${nextOffset}` }
        : {}),
    });
  }
  const offboardingMatch =
    /^\/api\/v1\/iam\/members\/([^/]+)\/offboarding$/.exec(path);
  if (offboardingMatch && method === "GET") {
    const subject = decodeURIComponent(offboardingMatch[1] ?? "");
    return jsonResponse({
      subject,
      total_open: 0,
      petty_cash_accounts: [],
      drafts: [],
      discrepancies: [],
      cheques: [],
      assets: [],
    });
  }
  if (path === "/api/v1/iam/audit") {
    return jsonResponse({ items: [], page: 1, page_size: 20, total: 0 });
  }
  if (path.startsWith("/api/v1/iam/review/permissions/")) {
    const permission = decodeURIComponent(
      path.slice("/api/v1/iam/review/permissions/".length),
    );
    return jsonResponse({
      permission,
      members: isEmpty
        ? []
        : [
            {
              subject: "sub-cashier-1",
              display_name: "علی رضایی",
              role: "cashier",
              role_name: "صندوقدار",
              source_type: "direct",
              source: "role:cashier",
              scope: { type: "site", id: "site-1" },
              via_implies: false,
            },
          ],
    });
  }
  if (path.startsWith("/api/v1/iam/review/members/")) {
    const subject = decodeURIComponent(
      path.slice("/api/v1/iam/review/members/".length),
    );
    return jsonResponse({
      subject,
      display_name: "علی رضایی",
      status: "active",
      permissions: isEmpty
        ? []
        : [
            {
              permission: "finance.entries.void",
              scope: { type: "site", id: "site-1" },
              role: "cashier",
              role_name: "صندوقدار",
              source_type: "direct",
              source: "role:cashier",
              max_amount_minor_units: 5000000,
              via_implies: false,
            },
          ],
    });
  }
  if (path === "/api/v1/iam/access-requests") {
    return jsonResponse({
      items: isEmpty
        ? []
        : [
            {
              id: "ar-1",
              subject: "usr-story-staff-2",
              permission: "finance.entries.write",
              note: "نیاز به ثبت خرید",
              status: "pending",
              created_at: "2026-12-08T10:00:00Z",
            },
          ],
      page: 1,
      page_size: 20,
      total: isEmpty ? 0 : 1,
    });
  }

  if (path.startsWith("/api/v1/discrepancies")) {
    return handleDiscrepancyRequest(url, init, activeConfig);
  }
  const notifications = handleNotificationRequest(url, method);
  if (notifications) return notifications;

  if (path === "/api/v1/cheques/calendar") {
    return jsonResponse({
      from: "2026-12-01",
      to: "2026-12-31",
      currency: "IRR",
      current_balance_minor_units: 50000000,
      prior_due_issued_minor_units: 0,
      opening_balance_minor_units: 50000000,
      days: isEmpty
        ? []
        : [
            {
              date: "2026-12-10",
              issued: [
                {
                  id: "chq-cal-1",
                  site_id: "site-1",
                  direction: "issued",
                  purpose: "payment",
                  serial: "77001",
                  bank_code: "melli",
                  payee_party_name: "تامین‌کننده الف",
                  money_account_label: "بانک ملی",
                  amount_minor_units: 10000000,
                  currency: "IRR",
                  issue_date: "2026-12-01",
                  due_date: "2026-12-10",
                  status: "delivered",
                  status_at: "2026-12-01T10:00:00Z",
                  allowed_actions: [],
                  extras: {},
                  version: 1,
                  created_by_subject: "sub-1",
                  created_at: "2026-12-01T10:00:00Z",
                  updated_at: "2026-12-01T10:00:00Z",
                },
              ],
              received: [],
              issued_due_minor_units: 10000000,
              received_total_minor_units: 0,
              balance_after_issued_cheques_minor_units: 40000000,
            },
          ],
    });
  }

  if (path === "/api/v1/cheques/reminders") {
    return jsonResponse({
      as_of_tehran: "2026-12-08",
      due_window_end_tehran: "2026-12-11",
      issued_due_short_balance: [],
      received_due_today_undeposited: [],
      delivered_unregistered_sayad: [],
      guarantees_included: false,
    });
  }

  if (path.startsWith("/api/v1/cheques")) {
    return handleChequeRequest(url, init, activeConfig);
  }
  if (path === "/api/v1/cheque-books") {
    return jsonResponse({
      items: isEmpty
        ? []
        : [
            {
              id: "book-1",
              money_account_id: "acc-1",
              money_account_label: "بانک ملی",
              bank_code: "melli",
              series: "AB",
              first_serial: 100001,
              last_serial: 100040,
              leaf_count: 40,
              received_on: "2026-12-01",
              status: "active",
              status_at: "2026-12-01T10:00:00Z",
              version: 1,
              created_by_subject: "sub-1",
              created_at: "2026-12-01T10:00:00Z",
              updated_at: "2026-12-01T10:00:00Z",
            },
          ],
      page: 1,
      page_size: 30,
      total: isEmpty ? 0 : 1,
    });
  }
  if (path.startsWith("/api/v1/cheque-books/")) {
    return jsonResponse({
      id: "book-1",
      money_account_id: "acc-1",
      money_account_label: "بانک ملی",
      bank_code: "melli",
      series: "AB",
      first_serial: 100001,
      last_serial: 100040,
      leaf_count: 40,
      received_on: "2026-12-01",
      status: "active",
      status_at: "2026-12-01T10:00:00Z",
      version: 1,
      created_by_subject: "sub-1",
      created_at: "2026-12-01T10:00:00Z",
      updated_at: "2026-12-01T10:00:00Z",
      leaves: [
        {
          id: "leaf-1",
          direction: "issued",
          cheque_book_id: "book-1",
          money_account_id: "acc-1",
          serial: "100001",
          bank_code: "melli",
          amount_minor_units: 1000000,
          issue_date: "2026-12-01",
          due_date: "2026-12-20",
          status: "drafted",
          version: 1,
          created_by_subject: "sub-1",
          created_at: "2026-12-01T10:00:00Z",
          updated_at: "2026-12-01T10:00:00Z",
          allowed_actions: [],
        },
      ],
    });
  }

  if (path === "/api/v1/guarantees" && method === "GET") {
    return jsonResponse({
      items: isEmpty
        ? []
        : [
            {
              id: "g-mock-1",
              allowed_actions: ["return", "enforce"],
              direction: "received",
              purpose: "guarantee",
              party_id: "party-1",
              party_name: "علی رضایی",
              reason: "rent_deposit",
              expected_return_on: "2026-01-01",
              is_overdue: true,
              serial: "88001",
              bank_code: "melli",
              amount_minor_units: 150000000,
              currency: "IRR",
              issue_date: "2025-01-01",
              due_date: "2026-01-01",
              status: "held",
              status_at: "2025-01-01T10:00:00Z",
              extras: {},
              version: 1,
              created_by_subject: "sub-1",
              created_at: "2025-01-01T10:00:00Z",
              updated_at: "2025-01-01T10:00:00Z",
            },
          ],
      page: 1,
      page_size: 30,
      total: isEmpty ? 0 : 1,
    });
  }

  if (path.startsWith("/api/v1/guarantees/") && method === "GET") {
    return jsonResponse({
      id: "g-mock-1",
      allowed_actions: ["return", "enforce"],
      direction: "received",
      purpose: "guarantee",
      party_id: "party-1",
      party_name: "علی رضایی",
      reason: "rent_deposit",
      expected_return_on: "2026-01-01",
      is_overdue: true,
      serial: "88001",
      bank_code: "melli",
      amount_minor_units: 150000000,
      currency: "IRR",
      issue_date: "2025-01-01",
      due_date: "2026-01-01",
      status: "held",
      status_at: "2025-01-01T10:00:00Z",
      extras: {},
      version: 1,
      created_by_subject: "sub-1",
      created_at: "2025-01-01T10:00:00Z",
      updated_at: "2025-01-01T10:00:00Z",
      events: [],
    });
  }

  return jsonResponse({});
}

export function installFalakApiMock(options: FalakMockOptions = {}): void {
  const brand = options.brand ?? "default";
  activeConfig = { ...options, brand };
  transactionsDb = structuredClone(MOCK_API_TRANSACTIONS);
  entriesDb = structuredClone(MOCK_API_ENTRIES);
  paymentsDb = structuredClone(MOCK_FINANCE_PAYMENTS);
  transactionCategoriesDb = structuredClone(MOCK_TRANSACTION_CATEGORIES);
  if (options.wizardDraft?.requiredAttachment) {
    transactionCategoriesDb = transactionCategoriesDb.map((category) => ({
      ...category,
      field_toggles: { ...category.field_toggles, attachment: "required" },
    }));
  }
  wizardDraftMock = new WizardDraftMock(options.wizardDraft);
  accountsDb = structuredClone(MOCK_ACCOUNTS);
  moneyAccountsDb = structuredClone(MOCK_MONEY_ACCOUNTS);
  partiesDb = structuredClone(MOCK_PARTIES);
  currentAccountsDb = structuredClone(MOCK_CURRENT_ACCOUNTS);
  providersDb = structuredClone(MOCK_PROVIDERS);
  mcpSettingsDb = structuredClone(MOCK_MCP_SETTINGS);
  mcpConnectionsDb = structuredClone(MOCK_MCP_CONNECTIONS);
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
