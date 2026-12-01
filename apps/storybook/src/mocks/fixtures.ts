import type {
  Account,
  Expense as ApiExpense,
  ExpensePayment as ApiExpensePayment,
  Item as ApiItem,
  Location as ApiLocation,
  Branding,
  Category,
  ExpenseCategory,
  IamAssignment,
  IamPermission,
  IamRole,
  InventoryBalance,
  Member,
  MemberInvite,
  ModuleEntry,
  PlanStatus,
  Provider,
  StockMovement,
} from "@falak/core/api/generated";
import type { PeopleState } from "@falak/people";
import type { ModuleName } from "@falak/web/lib/modules";
import type { Org } from "@falak/web/lib/orgs";
import type {
  Expense,
  ExpensePayment,
  Item,
  NamedEntity,
  Store,
  User,
} from "@falak/web/lib/store";

export type BrandPreset = "default" | "fryto";

export const MOCK_ORG_ID = "461c9ad2-afef-4f6c-810c-0a828a51c23f";
export const MOCK_USER_SUBJECT = "usr-story-owner-1";

export const ALL_PERMISSIONS: string[] = [
  "inventory.receive",
  "inventory.transfer",
  "inventory.consume",
  "inventory.waste",
  "inventory.adjust",
  "inventory.balance.read",
  "inventory.movements.read",
  "inventory.catalog.manage",
  "expenses.read",
  "expenses.write",
  "expenses.payments.record",
  "expenses.payments.void",
  "expenses.history.read",
  "expenses.history.restore",
  "expenses.categories.manage",
  "finance.accounts.manage",
  "finance.providers.manage",
  "people.manage",
  "users.manage",
  "users.admins.manage",
  "settings.branding.manage",
  "settings.modules.manage",
];

export const ALL_MODULES: ModuleName[] = ["inventory", "finance", "people"];

export const MOCK_ORG_FRYTO: Org = {
  id: MOCK_ORG_ID,
  name: "فرایتو",
  slug: "fryto",
};
export const MOCK_ORG_MANOVA: Org = {
  id: "7c49a20b-0001-4000-8000-000000000002",
  name: "آکادمی ماناوا",
  slug: "manova",
};
export const MOCK_ORGS: Org[] = [MOCK_ORG_FRYTO, MOCK_ORG_MANOVA];

export const MOCK_PLAN_STATUS: PlanStatus = {
  plan: {
    key: "pilot",
    name_fa: "آزمایشی",
    name_en: "Pilot",
    state: "active",
  },
  meters: [
    { meter: "seats", limit: 25, used: 6 },
    { meter: "active_items", limit: 500, used: 42 },
    { meter: "expenses_per_month", limit: 1000, used: 18 },
    {
      meter: "storage_bytes",
      limit: 1024 * 1024 * 1024,
      used: 18 * 1024 * 1024,
    },
  ],
};

export const BRANDING_PRESETS: Record<BrandPreset, Branding> = {
  default: {
    display_name: null,
    primary: null,
    accent: null,
    primary_foreground: null,
    logo_url: null,
    icon_url: null,
  },
  fryto: {
    display_name: "فرایتو · Fryto",
    primary: "#b82132",
    accent: "#7a1420",
    primary_foreground: "#ffffff",
    logo_url: null,
    icon_url: null,
  },
};

export const MOCK_UI_USER: User = {
  id: MOCK_USER_SUBJECT,
  name: { fa: "علیرضای جعفرتاش", en: "Alireza Jafartash" },
  phone: "+989123456789",
  role: "owner",
  active: true,
};

const CAT_INV_INGREDIENTS: Category = {
  id: "11111111-1111-4111-8111-111111111101",
  slug: "ingredients",
  name_fa: "مواد اولیه",
  name_en: "Ingredients",
  path: "ingredients",
  depth: 0,
  active: true,
  created_at: "2026-10-01T08:00:00Z",
};

const CAT_INV_PACKAGING: Category = {
  id: "11111111-1111-4111-8111-111111111102",
  slug: "packaging",
  name_fa: "بسته‌بندی",
  name_en: "Packaging",
  path: "packaging",
  depth: 0,
  active: true,
  created_at: "2026-10-01T08:00:00Z",
};

export const MOCK_API_CATEGORIES: Category[] = [
  CAT_INV_INGREDIENTS,
  CAT_INV_PACKAGING,
];

const MOCK_SITE_ID = "22222222-2222-4222-8222-222222222200";

const LOC_FREEZER: ApiLocation = {
  id: "22222222-2222-4222-8222-222222222201",
  site_id: MOCK_SITE_ID,
  parent_id: null,
  code: "MAIN-FREEZER",
  name_fa: "سردخانه مرکزی",
  name_en: "Central Freezer",
  type: "storage",
  zone_slug: "warehouse",
  class_slug: "cold",
  storage_capability: "icebox",
  path: "MAIN-FREEZER",
  is_active: true,
  depth: 0,
  item_count: 14,
  created_at: "2026-10-01T08:00:00Z",
  updated_at: "2026-10-01T08:00:00Z",
};

const LOC_PREP: ApiLocation = {
  id: "22222222-2222-4222-8222-222222222202",
  site_id: MOCK_SITE_ID,
  parent_id: null,
  code: "PREP-KITCHEN",
  name_fa: "آشپزخانه آماده‌سازی",
  name_en: "Prep Kitchen",
  type: "kitchen",
  zone_slug: "kitchen",
  class_slug: "chilled",
  storage_capability: "fridge",
  path: "PREP-KITCHEN",
  is_active: true,
  depth: 0,
  item_count: 9,
  created_at: "2026-10-01T08:00:00Z",
  updated_at: "2026-10-01T08:00:00Z",
};

const LOC_DRY: ApiLocation = {
  id: "22222222-2222-4222-8222-222222222203",
  site_id: MOCK_SITE_ID,
  parent_id: null,
  code: "DRY-PANTRY",
  name_fa: "انبار خشک",
  name_en: "Dry Pantry",
  type: "storage",
  zone_slug: "warehouse",
  class_slug: "dry",
  storage_capability: "ambient",
  path: "DRY-PANTRY",
  is_active: true,
  depth: 0,
  item_count: 19,
  created_at: "2026-10-01T08:00:00Z",
  updated_at: "2026-10-01T08:00:00Z",
};

export const MOCK_API_LOCATIONS: ApiLocation[] = [
  LOC_FREEZER,
  LOC_PREP,
  LOC_DRY,
];

const ITEM_CHICKEN: ApiItem = {
  id: "33333333-3333-4333-8333-333333333301",
  category_id: CAT_INV_INGREDIENTS.id,
  category_slug: "ingredients",
  sku: "CHK-FILLET-01",
  name_fa: "فیله مرغ تازه",
  name_en: "Fresh Chicken Fillet",
  unit: "kg",
  min_threshold: 25,
  warn_threshold: 40,
  target_stock: 100,
  storage_requirement: "fridge",
  color: "sage",
  is_active: true,
  current_stock: 18,
  stock_status: "LOW_STOCK",
  created_at: "2026-10-01T08:00:00Z",
  updated_at: "2026-11-20T09:00:00Z",
};

const ITEM_FRIES: ApiItem = {
  id: "33333333-3333-4333-8333-333333333302",
  category_id: CAT_INV_INGREDIENTS.id,
  category_slug: "ingredients",
  sku: "POT-FRIES-02",
  name_fa: "سیب‌زمینی خلال منجمد",
  name_en: "Frozen French Fries",
  unit: "kg",
  min_threshold: 30,
  warn_threshold: 50,
  target_stock: 150,
  storage_requirement: "icebox",
  color: "gold",
  is_active: true,
  current_stock: 85,
  stock_status: "NORMAL",
  created_at: "2026-10-01T08:00:00Z",
  updated_at: "2026-11-20T09:00:00Z",
};

const ITEM_BOX: ApiItem = {
  id: "33333333-3333-4333-8333-333333333303",
  category_id: CAT_INV_PACKAGING.id,
  category_slug: "packaging",
  sku: "BOX-FRY-03",
  name_fa: "جعبه سوخاری دو نفره",
  name_en: "Two-Person Fried Box",
  unit: "pack",
  min_threshold: 20,
  warn_threshold: 35,
  target_stock: 100,
  storage_requirement: "ambient",
  color: "blue",
  is_active: true,
  current_stock: 0,
  stock_status: "OUT_OF_STOCK",
  created_at: "2026-10-01T08:00:00Z",
  updated_at: "2026-11-20T09:00:00Z",
};

export const MOCK_API_ITEMS: ApiItem[] = [ITEM_CHICKEN, ITEM_FRIES, ITEM_BOX];

export const MOCK_API_BALANCES: InventoryBalance[] = [
  {
    item_id: ITEM_CHICKEN.id,
    location_id: LOC_PREP.id,
    item_name_fa: "فیله مرغ تازه",
    item_name_en: "Fresh Chicken Fillet",
    unit: "kg",
    min_threshold: 25,
    warn_threshold: 40,
    target_stock: 100,
    current_stock: 18,
    stock_status: "LOW_STOCK",
    last_movement_at: "2026-11-24T11:30:00Z",
  },
  {
    item_id: ITEM_FRIES.id,
    location_id: LOC_FREEZER.id,
    item_name_fa: "سیب‌زمینی خلال منجمد",
    item_name_en: "Frozen French Fries",
    unit: "kg",
    min_threshold: 30,
    warn_threshold: 50,
    target_stock: 150,
    current_stock: 85,
    stock_status: "NORMAL",
    last_movement_at: "2026-11-23T14:00:00Z",
  },
];

export const MOCK_API_MOVEMENTS: StockMovement[] = [
  {
    id: "44444444-4444-4444-8444-444444444401",
    item_id: ITEM_CHICKEN.id,
    location_id: LOC_PREP.id,
    movement_type: "INBOUND",
    quantity: 30,
    operator_id: MOCK_USER_SUBJECT,
    operator_name: "علیرضای جعفرتاش",
    notes: "تحویل صبح کشتارگاه",
    created_at: "2026-11-24T08:15:00Z",
  },
  {
    id: "44444444-4444-4444-8444-444444444402",
    item_id: ITEM_CHICKEN.id,
    location_id: LOC_PREP.id,
    movement_type: "CONSUME",
    quantity: 12,
    operator_id: MOCK_USER_SUBJECT,
    operator_name: "علیرضای جعفرتاش",
    notes: "سرویس ناهار",
    created_at: "2026-11-24T11:30:00Z",
  },
];

const DEFAULT_FIELD_TOGGLES: ExpenseCategory["field_toggles"] = {
  counterparty: "optional",
  person: "optional",
  site: "optional",
  item_lines: "optional",
  attachment: "optional",
  period: "optional",
};

const EXP_CAT_INGREDIENTS: ExpenseCategory = {
  id: "55555555-5555-4555-8555-555555555501",
  parent_id: null,
  depth: 1,
  nature: "cost_of_sales",
  slug: "ingredients",
  name_fa: "مواد اولیه",
  name_en: "Ingredients",
  standard_category_code: "ingredients",
  field_toggles: DEFAULT_FIELD_TOGGLES,
  sort_order: 1,
  is_active: true,
};

const EXP_CAT_PACKAGING: ExpenseCategory = {
  id: "55555555-5555-4555-8555-555555555502",
  parent_id: null,
  depth: 1,
  nature: "cost_of_sales",
  slug: "packaging",
  name_fa: "بسته‌بندی",
  name_en: "Packaging",
  standard_category_code: "packaging",
  field_toggles: DEFAULT_FIELD_TOGGLES,
  sort_order: 2,
  is_active: true,
};

const EXP_CAT_UTILITIES: ExpenseCategory = {
  id: "55555555-5555-4555-8555-555555555503",
  parent_id: null,
  depth: 1,
  nature: "operating",
  slug: "utilities",
  name_fa: "قبوض و نگهداری",
  name_en: "Utilities & Upkeep",
  standard_category_code: "utilities",
  field_toggles: DEFAULT_FIELD_TOGGLES,
  sort_order: 3,
  is_active: true,
};

export const MOCK_EXPENSE_CATEGORIES: ExpenseCategory[] = [
  EXP_CAT_INGREDIENTS,
  EXP_CAT_PACKAGING,
  EXP_CAT_UTILITIES,
];

const ACCOUNT_MELLAT: Account = {
  id: "66666666-6666-4666-8666-666666666601",
  holder_name: "علیرضا جعفرتاش",
  holder_subject: MOCK_USER_SUBJECT,
  bank_name: "بانک ملت",
  account_ref: "6104337812345678",
  is_active: true,
  created_at: "2026-10-01T08:00:00Z",
  updated_at: "2026-10-01T08:00:00Z",
};

const ACCOUNT_SAMAN: Account = {
  id: "66666666-6666-4666-8666-666666666602",
  holder_name: "حساب جاری فرایتو",
  holder_subject: null,
  bank_name: "بانک سامان",
  account_ref: "6219861098765432",
  is_active: true,
  created_at: "2026-10-01T08:00:00Z",
  updated_at: "2026-10-01T08:00:00Z",
};

export const MOCK_ACCOUNTS: Account[] = [ACCOUNT_MELLAT, ACCOUNT_SAMAN];

const PROVIDER_BAHAR: Provider = {
  id: "77777777-7777-4777-8777-777777777701",
  name: "پخش پروتئین بهار",
  description: "تامین روزانه مرغ و گوشت",
  phone: "09123456789",
  is_active: true,
  created_at: "2026-10-01T08:00:00Z",
  updated_at: "2026-10-01T08:00:00Z",
};

const PROVIDER_SEPEHR: Provider = {
  id: "77777777-7777-4777-8777-777777777702",
  name: "چاپ و بسته‌بندی سپهر",
  description: "جعبه و پاکت بیرون‌بر",
  phone: "02188776655",
  is_active: true,
  created_at: "2026-10-01T08:00:00Z",
  updated_at: "2026-10-01T08:00:00Z",
};

export const MOCK_PROVIDERS: Provider[] = [PROVIDER_BAHAR, PROVIDER_SEPEHR];

const API_PAYMENT_1: ApiExpensePayment = {
  id: "88888888-8888-4888-8888-888888888801",
  expense_id: "99999999-9999-4999-8999-999999999902",
  entered_amount: "4500000",
  amount_minor_units: "45000000",
  paid_at: "2026-11-22T10:00:00Z",
  recorded_at: "2026-11-22T10:05:00Z",
  method: "transfer",
  reference: "TRX-88412",
  note: "پیش‌پرداخت فاکتور",
  recorded_by_subject: MOCK_USER_SUBJECT,
  recorded_by_name: "علیرضای جعفرتاش",
  voided_at: null,
  voided_by_subject: null,
  void_reason: null,
};

const API_EXPENSE_UNPAID: ApiExpense = {
  id: "99999999-9999-4999-8999-999999999901",
  version: 1,
  title: "خرید روزانه فیله مرغ",
  category_id: EXP_CAT_INGREDIENTS.id,
  category_name_fa: "مواد اولیه",
  category_name_en: "Ingredients",
  currency_code: "IRR",
  currency_label: "تومان",
  denomination: "toman",
  entered_amount: "12500000",
  amount_minor_units: "125000000",
  due_on: "2026-11-28",
  account_id: null,
  account_name: null,
  provider_id: PROVIDER_BAHAR.id,
  provider_name: PROVIDER_BAHAR.name,
  paid_entered_amount: "0",
  paid_minor_units: "0",
  remaining_entered_amount: "12500000",
  remaining_minor_units: "125000000",
  status: "unpaid",
  is_overdue: false,
  payments: [],
  notes: "تحویل ۵۰ کیلوگرم فیله گرم",
  purchase_at: "2026-11-25T12:00:00Z",
  uploader_subject: MOCK_USER_SUBJECT,
  uploader_name: "علیرضای جعفرتاش",
  original_filename: null,
  media_type: null,
  file_size: null,
  attachment_count: 0,
  has_receipt: false,
  created_at: "2026-11-25T12:00:00Z",
};

const API_EXPENSE_PARTIAL: ApiExpense = {
  id: "99999999-9999-4999-8999-999999999902",
  version: 2,
  title: "سفارش کارتن بیرون‌بر",
  category_id: EXP_CAT_PACKAGING.id,
  category_name_fa: "بسته‌بندی",
  category_name_en: "Packaging",
  currency_code: "IRR",
  currency_label: "تومان",
  denomination: "toman",
  entered_amount: "10000000",
  amount_minor_units: "100000000",
  due_on: "2026-11-20",
  account_id: ACCOUNT_MELLAT.id,
  account_name: "علیرضا جعفرتاش — بانک ملت",
  provider_id: PROVIDER_SEPEHR.id,
  provider_name: PROVIDER_SEPEHR.name,
  paid_entered_amount: "4500000",
  paid_minor_units: "45000000",
  remaining_entered_amount: "5500000",
  remaining_minor_units: "55000000",
  status: "partial",
  is_overdue: true,
  payments: [API_PAYMENT_1],
  notes: "۲۰۰۰ عدد کارتن چاپ‌دار",
  purchase_at: "2026-11-18T12:00:00Z",
  uploader_subject: MOCK_USER_SUBJECT,
  uploader_name: "علیرضای جعفرتاش",
  original_filename: null,
  media_type: null,
  file_size: null,
  attachment_count: 0,
  has_receipt: false,
  created_at: "2026-11-18T12:00:00Z",
};

const API_EXPENSE_PAID: ApiExpense = {
  id: "99999999-9999-4999-8999-999999999903",
  version: 1,
  title: "قبض برق شعبه مرکزی",
  category_id: EXP_CAT_UTILITIES.id,
  category_name_fa: "قبوض و نگهداری",
  category_name_en: "Utilities & Upkeep",
  currency_code: "IRR",
  currency_label: "تومان",
  denomination: "toman",
  entered_amount: "3200000",
  amount_minor_units: "32000000",
  due_on: null,
  account_id: ACCOUNT_SAMAN.id,
  account_name: "حساب جاری فرایتو — بانک سامان",
  provider_id: null,
  provider_name: null,
  paid_entered_amount: "3200000",
  paid_minor_units: "32000000",
  remaining_entered_amount: "0",
  remaining_minor_units: "0",
  status: "paid",
  is_overdue: false,
  payments: [
    {
      ...API_PAYMENT_1,
      id: "88888888-8888-4888-8888-888888888802",
      expense_id: "99999999-9999-4999-8999-999999999903",
      entered_amount: "3200000",
      amount_minor_units: "32000000",
      method: "card",
    },
  ],
  purchase_at: "2026-11-15T12:00:00Z",
  uploader_subject: MOCK_USER_SUBJECT,
  uploader_name: "علیرضای جعفرتاش",
  original_filename: null,
  media_type: null,
  file_size: null,
  attachment_count: 0,
  has_receipt: false,
  created_at: "2026-11-15T12:00:00Z",
};

export const MOCK_API_EXPENSES: ApiExpense[] = [
  API_EXPENSE_UNPAID,
  API_EXPENSE_PARTIAL,
  API_EXPENSE_PAID,
];

export const MOCK_UI_PAYMENT: ExpensePayment = {
  id: API_PAYMENT_1.id,
  amount: 4_500_000,
  paidAt: API_PAYMENT_1.paid_at,
  recordedAt: API_PAYMENT_1.recorded_at,
  method: "transfer",
  reference: "TRX-88412",
  note: "پیش‌پرداخت فاکتور",
  recordedByName: "علیرضای جعفرتاش",
};

export const EXPENSE_UNPAID: Expense = {
  id: API_EXPENSE_UNPAID.id,
  version: 1,
  title: "خرید روزانه فیله مرغ",
  categoryId: EXP_CAT_INGREDIENTS.id,
  categoryNameFA: "مواد اولیه",
  categoryNameEN: "Ingredients",
  amount: 12_500_000,
  paid: 0,
  remaining: 12_500_000,
  status: "unpaid",
  isOverdue: false,
  dueOn: "2026-11-28",
  providerId: PROVIDER_BAHAR.id,
  providerName: PROVIDER_BAHAR.name,
  payments: [],
  notes: "تحویل ۵۰ کیلوگرم فیله گرم",
  purchaseAt: "2026-11-25T12:00:00Z",
  uploaderSubject: MOCK_USER_SUBJECT,
  uploaderName: "علیرضای جعفرتاش",
  createdAt: "2026-11-25T12:00:00Z",
};

export const EXPENSE_PARTIAL: Expense = {
  id: API_EXPENSE_PARTIAL.id,
  version: 2,
  title: "سفارش کارتن بیرون‌بر",
  categoryId: EXP_CAT_PACKAGING.id,
  categoryNameFA: "بسته‌بندی",
  categoryNameEN: "Packaging",
  amount: 10_000_000,
  paid: 4_500_000,
  remaining: 5_500_000,
  status: "partial",
  isOverdue: true,
  dueOn: "2026-11-20",
  accountId: ACCOUNT_MELLAT.id,
  accountName: "علیرضا جعفرتاش — بانک ملت",
  providerId: PROVIDER_SEPEHR.id,
  providerName: PROVIDER_SEPEHR.name,
  payments: [MOCK_UI_PAYMENT],
  notes: "۲۰۰۰ عدد کارتن چاپ‌دار",
  purchaseAt: "2026-11-18T12:00:00Z",
  uploaderSubject: MOCK_USER_SUBJECT,
  uploaderName: "علیرضای جعفرتاش",
  createdAt: "2026-11-18T12:00:00Z",
};

export const EXPENSE_PAID: Expense = {
  id: API_EXPENSE_PAID.id,
  version: 1,
  title: "قبض برق شعبه مرکزی",
  categoryId: EXP_CAT_UTILITIES.id,
  categoryNameFA: "قبوض و نگهداری",
  categoryNameEN: "Utilities & Upkeep",
  amount: 3_200_000,
  paid: 3_200_000,
  remaining: 0,
  status: "paid",
  isOverdue: false,
  accountId: ACCOUNT_SAMAN.id,
  accountName: "حساب جاری فرایتو — بانک سامان",
  payments: [{ ...MOCK_UI_PAYMENT, id: "p-paid", amount: 3_200_000 }],
  purchaseAt: "2026-11-15T12:00:00Z",
  uploaderSubject: MOCK_USER_SUBJECT,
  uploaderName: "علیرضای جعفرتاش",
  createdAt: "2026-11-15T12:00:00Z",
};

export const MOCK_UI_EXPENSES: Expense[] = [
  EXPENSE_UNPAID,
  EXPENSE_PARTIAL,
  EXPENSE_PAID,
];

export const MOCK_UI_ITEMS: Item[] = [
  {
    id: ITEM_CHICKEN.id,
    name: { fa: "فیله مرغ تازه", en: "Fresh Chicken Fillet" },
    categoryId: CAT_INV_INGREDIENTS.id,
    unit: "kg",
    condition: "fridge",
    glyph: "🍗",
    color: "sage",
    active: true,
    minStock: 25,
    stock: 18,
    stockStatus: "LOW_STOCK",
  },
  {
    id: ITEM_FRIES.id,
    name: { fa: "سیب‌زمینی خلال منجمد", en: "Frozen French Fries" },
    categoryId: CAT_INV_INGREDIENTS.id,
    unit: "kg",
    condition: "freezer",
    glyph: "🍟",
    color: "gold",
    active: true,
    minStock: 30,
    stock: 85,
    stockStatus: "NORMAL",
  },
  {
    id: ITEM_BOX.id,
    name: { fa: "جعبه سوخاری دو نفره", en: "Two-Person Fried Box" },
    categoryId: CAT_INV_PACKAGING.id,
    unit: "pack",
    condition: "ambient",
    glyph: "📦",
    color: "blue",
    active: true,
    minStock: 20,
    stock: 0,
    stockStatus: "OUT_OF_STOCK",
  },
];

export const MOCK_UI_LOCATIONS: NamedEntity[] = [
  {
    id: LOC_FREEZER.id,
    name: { fa: "سردخانه مرکزی", en: "Central Freezer" },
    active: true,
    type: "freezer",
    itemCount: 14,
  },
  {
    id: LOC_PREP.id,
    name: { fa: "آشپزخانه آماده‌سازی", en: "Prep Kitchen" },
    active: true,
    type: "fridge",
    itemCount: 9,
  },
  {
    id: LOC_DRY.id,
    name: { fa: "انبار خشک", en: "Dry Pantry" },
    active: true,
    type: "ambient",
    itemCount: 19,
  },
];

export const MOCK_UI_STORE: Store = {
  balancesVisible: true,
  canManageCatalog: true,
  reasons: [
    {
      id: "spoiled",
      name: { fa: "فاسد شده", en: "Spoiled" },
      active: true,
      type: "waste",
    },
    {
      id: "damaged",
      name: { fa: "آسیب دیده", en: "Damaged" },
      active: true,
      type: "waste",
    },
    {
      id: "other",
      name: { fa: "سایر", en: "Other" },
      active: true,
      type: "waste",
      isOther: true,
    },
  ],
  users: [MOCK_UI_USER],
};

export const MOCK_PEOPLE_STATE: PeopleState = {
  schemaVersion: 1,
  employees: [
    {
      id: "emp-1",
      subject: MOCK_USER_SUBJECT,
      name: "Sara Mohammadi",
      nameFa: "سارا محمدی",
      position: "Shift Lead",
      positionFa: "سرپرست شیفت",
      level: 3,
      active: true,
      baseWageToman: 18_000_000,
      allowances: {
        food: 1_200_000,
        housing: 1_500_000,
        seniority: 500_000,
        overtime: 600_000,
        night: 0,
        holiday: 0,
        child: 0,
        marriage: 0,
      },
      deductions: {
        insurance: 1_400_000,
        other: 250_000,
      },
    },
    {
      id: "emp-2",
      name: "Reza Karimi",
      nameFa: "رضا کریمی",
      position: "Line Cook",
      positionFa: "آشپز خط",
      level: 2,
      active: true,
      baseWageToman: 14_500_000,
      allowances: {
        food: 1_200_000,
        housing: 1_200_000,
        seniority: 0,
        overtime: 400_000,
        night: 0,
        holiday: 0,
        child: 0,
        marriage: 0,
      },
      deductions: {
        insurance: 1_100_000,
        other: 0,
      },
    },
  ],
  categories: [
    {
      id: "kpi-1",
      labelEn: "Cleanliness",
      labelFa: "بهداشت و نظافت",
      maxBonusToman: 2_000_000,
      metrics: [
        {
          id: "m-1",
          labelEn: "Prep station score",
          labelFa: "نمره آماده‌سازی",
        },
      ],
    },
  ],
  evaluations: [],
};

export const MOCK_MEMBERS: Member[] = [
  {
    subject: MOCK_USER_SUBJECT,
    display_name: "علیرضای جعفرتاش",
    phone: "+989123456789",
    email: "alireza@fryto.ir",
    tier: "owner",
    status: "active",
    joined_at: "2026-10-01T08:00:00Z",
    roles: [{ key: "owner", name: "مالک" }],
  },
  {
    subject: "usr-story-staff-2",
    display_name: "سارا محمدی",
    phone: "+989121112233",
    tier: "member",
    status: "active",
    joined_at: "2026-10-05T08:00:00Z",
    roles: [{ key: "supervisor", name: "سرپرست" }],
  },
];

export const MOCK_INVITES: MemberInvite[] = [
  {
    id: "inv-1",
    phone: "+989128887766",
    tier: "member",
    role: "staff",
    status: "pending",
    created_at: "2026-11-24T10:00:00Z",
    expires_at: "2026-12-01T10:00:00Z",
  },
];

export const MOCK_IAM_PERMISSIONS: IamPermission[] = ALL_PERMISSIONS.map(
  (key) => ({
    key,
    module: key.split(".")[0] || key,
    title_fa: key,
    title_en: key,
    description: key,
    description_fa: key,
    description_en: key,
    risk: "low",
    scopes: ["org"],
    implies: [],
    privileged: false,
  }),
);

export const MOCK_IAM_ROLES: IamRole[] = [
  { key: "owner", name: "مالک", system: true, permissions: ALL_PERMISSIONS },
  {
    key: "supervisor",
    name: "سرپرست",
    system: true,
    permissions: [
      "inventory.receive",
      "inventory.transfer",
      "inventory.consume",
      "inventory.waste",
      "inventory.adjust",
      "inventory.balance.read",
      "inventory.movements.read",
    ],
  },
];

export const MOCK_IAM_ASSIGNMENTS: IamAssignment[] = [
  { id: "asg-1", subject: MOCK_USER_SUBJECT, role: "owner" },
  { id: "asg-2", subject: "usr-story-staff-2", role: "supervisor" },
];

export const MOCK_MODULES: ModuleEntry[] = [
  {
    key: "inventory",
    name_fa: "انبارداری",
    name_en: "Inventory",
    description_fa: "مدیریت کالاها، موجودی و جابه‌جایی‌ها",
    description_en: "Items, stock balances, and movements",
    icon: "box",
    state: "enabled",
    request: null,
  },
  {
    key: "finance",
    name_fa: "مالی و خرید",
    name_en: "Finance & Expenses",
    description_fa: "ثبت خریدها، پرداخت‌ها و تامین‌کنندگان",
    description_en: "Expenses, payments, and providers",
    icon: "receipt",
    state: "enabled",
    request: null,
  },
  {
    key: "people",
    name_fa: "منابع انسانی",
    name_en: "People",
    description_fa: "پرسنل، حقوق و ارزیابی عملکرد",
    description_en: "Staff, payroll, and KPIs",
    icon: "people",
    state: "enabled",
    request: null,
  },
];

export const MOCK_FRYTO_SVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64" fill="none"><rect width="64" height="64" rx="16" fill="#b82132"/><path d="M20 44V20h22v6H27v4h12v6H27v8h-7Z" fill="#fff"/></svg>`;
