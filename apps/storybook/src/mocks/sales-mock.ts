import type {
  DayClose,
  PaymentMethodAccount,
  SalesChannel,
  SalesPaymentMethod,
} from "@falak/core/api/generated";

/** Storybook fixtures for the sales module: two day closes (one open, one closed) and their catalogs. */
const SITE_A = "22222222-2222-4222-8222-222222222200";
const SITE_B = "22222222-2222-4222-8222-222222222299";
const CHANNEL_DINE_IN = "33333333-3333-4333-8333-333333333301";
const CHANNEL_TAKEAWAY = "33333333-3333-4333-8333-333333333302";
const ACCOUNT_POS = "44444444-4444-4444-8444-444444444401";
const ACCOUNT_CASH = "44444444-4444-4444-8444-444444444402";

export const MOCK_SALES_CHANNELS: SalesChannel[] = [
  {
    id: CHANNEL_DINE_IN,
    kind: "dine_in",
    name: "سالن",
    is_active: true,
    created_at: "2026-10-01T08:00:00Z",
    updated_at: "2026-10-01T08:00:00Z",
  },
  {
    id: CHANNEL_TAKEAWAY,
    kind: "takeaway",
    name: "بیرون‌بر",
    is_active: true,
    created_at: "2026-10-01T08:00:00Z",
    updated_at: "2026-10-01T08:00:00Z",
  },
];

export const MOCK_SALES_PAYMENT_METHODS: SalesPaymentMethod[] = [
  { key: "cash", name_fa: "نقدی", name_en: "Cash" },
  { key: "card_on_pos", name_fa: "کارت‌خوان", name_en: "Card on POS" },
  { key: "card_to_card", name_fa: "کارت‌به‌کارت", name_en: "Card to card" },
];

export const MOCK_PAYMENT_METHOD_ACCOUNTS: PaymentMethodAccount[] = [
  {
    id: "55555555-5555-4555-8555-555555555501",
    site_id: SITE_A,
    payment_method: "cash",
    money_account_id: ACCOUNT_CASH,
    money_account_name: "صندوق قارن",
    created_at: "2026-10-01T08:00:00Z",
    updated_at: "2026-10-01T08:00:00Z",
  },
  {
    id: "55555555-5555-4555-8555-555555555502",
    site_id: SITE_A,
    payment_method: "card_on_pos",
    money_account_id: ACCOUNT_POS,
    money_account_name: "دستگاه کارت‌خوان قارن",
    created_at: "2026-10-01T08:00:00Z",
    updated_at: "2026-10-01T08:00:00Z",
  },
];

const ALL_ACTIONS = ["edit", "finalize"];

const OPEN_DAY: DayClose = {
  id: "66666666-6666-4666-8666-666666666601",
  site_id: SITE_A,
  business_date: "2026-12-07",
  status: "open",
  version: 2,
  notes: null,
  difference_note: null,
  total_minor: 18450000,
  tips_total_minor: 420000,
  lines: [
    {
      id: "77777777-7777-4777-8777-777777777701",
      channel_id: CHANNEL_DINE_IN,
      channel_name: "سالن",
      payment_method: "cash",
      amount_minor: 9800000,
      order_count: 74,
      position: 0,
    },
    {
      id: "77777777-7777-4777-8777-777777777702",
      channel_id: CHANNEL_DINE_IN,
      channel_name: "سالن",
      payment_method: "card_on_pos",
      amount_minor: 6150000,
      order_count: 52,
      position: 1,
    },
    {
      id: "77777777-7777-4777-8777-777777777703",
      channel_id: CHANNEL_TAKEAWAY,
      channel_name: "بیرون‌بر",
      payment_method: "card_to_card",
      amount_minor: 2500000,
      order_count: null,
      position: 2,
    },
  ],
  tips: [
    {
      id: "88888888-8888-4888-8888-888888888801",
      payment_method: "cash",
      split_mode: "shared",
      person_party_id: null,
      person_name: null,
      amount_minor: 300000,
      position: 0,
    },
    {
      id: "88888888-8888-4888-8888-888888888802",
      payment_method: "card_on_pos",
      split_mode: "person",
      person_party_id: "99999999-9999-4999-8999-999999999901",
      person_name: "علی احمدی",
      amount_minor: 120000,
      position: 1,
    },
  ],
  opening_cash_minor: 1500000,
  cash_sales_minor: 9800000,
  cash_in_minor: 0,
  cash_out_minor: 200000,
  counted_cash_minor: null,
  expected_cash_minor: 11100000,
  over_short_minor: null,
  cash_box_id: ACCOUNT_CASH,
  tip_box_opening_minor: 0,
  tip_box_counted_minor: null,
  tip_box_expected_minor: 300000,
  tip_box_over_short_minor: null,
  tip_box_id: null,
  discrepancy_id: null,
  tip_box_discrepancy_id: null,
  posted_entry_ids: [],
  valuations: [],
  allowed_actions: ALL_ACTIONS,
  closed_at: null,
  closed_by_subject: null,
  reopened_at: null,
  reopened_by_subject: null,
  reopen_reason: null,
  created_by_subject: "storybook-user",
  created_at: "2026-12-07T09:00:00Z",
  updated_at: "2026-12-07T19:30:00Z",
};

const CLOSED_DAY: DayClose = {
  ...OPEN_DAY,
  id: "66666666-6666-4666-8666-666666666602",
  site_id: SITE_B,
  business_date: "2026-12-06",
  status: "closed",
  version: 5,
  difference_note: "یک اسکناس ۵۰ هزار تومانی کم بود؛ پیگیری شد.",
  counted_cash_minor: 10950000,
  over_short_minor: -150000,
  tip_box_counted_minor: 300000,
  tip_box_over_short_minor: 0,
  discrepancy_id: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaa01",
  posted_entry_ids: [
    "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbb01",
    "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbb02",
  ],
  valuations: [
    {
      unit: "USD",
      rate_quote_id: null,
      rate_in_irr: "1000000",
      quoted_at: "2026-12-06T19:00:00Z",
      source: "manual",
      equivalent_amount: "18.45",
      is_stale: false,
      missing: false,
      is_manual_override: true,
    },
    {
      unit: "GOLD18",
      rate_quote_id: null,
      rate_in_irr: "9000000",
      quoted_at: "2026-12-06T19:00:00Z",
      source: "manual",
      equivalent_amount: "2.05",
      is_stale: false,
      missing: false,
      is_manual_override: false,
    },
  ],
  allowed_actions: ["reopen"],
  closed_at: "2026-12-06T20:10:00Z",
  closed_by_subject: "storybook-user",
  created_at: "2026-12-06T09:00:00Z",
  updated_at: "2026-12-06T20:10:00Z",
};

export const MOCK_DAY_CLOSES: DayClose[] = [OPEN_DAY, CLOSED_DAY];

/** Revision timeline for the history view. */
export const MOCK_DAY_CLOSE_REVISIONS = [
  {
    revision: 2,
    action: "edited",
    actor_subject: "storybook-user",
    created_at: "2026-12-07T19:30:00Z",
    snapshot: {},
    changes: [],
  },
  {
    revision: 1,
    action: "open",
    actor_subject: "storybook-user",
    created_at: "2026-12-07T09:00:00Z",
    snapshot: {},
    changes: [],
  },
];

export const MOCK_DAY_CLOSE_SUMMARY = {
  unclosed_previous_count: 0,
  by_site: [
    {
      site_id: SITE_A,
      site_name: "شعبه قارن",
      current_business_date: "2026-12-08",
      unclosed_previous_count: 0,
    },
    {
      site_id: SITE_B,
      site_name: "شعبه سلمان",
      current_business_date: "2026-12-08",
      unclosed_previous_count: 0,
    },
  ],
};

/** Answers the sales routes; null when the path is not a sales route. */
export function salesMockResponse(
  path: string,
  method: string,
  isEmpty: boolean,
): unknown | null {
  if (path === "/api/v1/sales/day-closes" && method === "GET") {
    const items = isEmpty ? [] : MOCK_DAY_CLOSES;
    return { items, page: 1, page_size: 25, total: items.length };
  }
  if (path === "/api/v1/sales/day-closes/summary")
    return MOCK_DAY_CLOSE_SUMMARY;
  if (path === "/api/v1/sales/channels") return MOCK_SALES_CHANNELS;
  if (path === "/api/v1/sales/payment-methods")
    return MOCK_SALES_PAYMENT_METHODS;
  const mappings =
    /^\/api\/v1\/sales\/sites\/[^/]+\/payment-method-accounts$/.exec(path);
  if (mappings) return MOCK_PAYMENT_METHOD_ACCOUNTS;
  const revisions = /^\/api\/v1\/sales\/day-closes\/([^/]+)\/revisions$/.exec(
    path,
  );
  if (revisions) return MOCK_DAY_CLOSE_REVISIONS;
  const detail = /^\/api\/v1\/sales\/day-closes\/([^/]+)$/.exec(path);
  if (detail) {
    return MOCK_DAY_CLOSES.find((d) => d.id === detail[1]) ?? OPEN_DAY;
  }
  return null;
}
