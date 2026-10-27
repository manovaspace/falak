import { balanceKey, parseBalanceKey } from "@fryto/ops-core";
import { receiptCategoryId } from "./receipt-categories";
import type {
  ActionType,
  Item,
  Message,
  MovementLine,
  NamedEntity,
  Receipt,
  Store,
  Transaction,
  User,
} from "./store";

// Bump when the demo story changes so browsers drop their stored copy.
export const DEMO_SEED_VERSION = 2;

// Two weeks of a single Fryto branch: deliveries, kitchen prep, service,
// waste, a weekly count, one flagged entry and its correction. Balances are
// derived from this ledger only, so every page reads the same numbers.
const STORY_DAYS = 13;

const users: User[] = [
  {
    id: "u0",
    name: { fa: "توسعه‌دهنده سیستم", en: "System Developer" },
    phone: "09120000000",
    pin: "1111",
    role: "developer",
    active: true,
  },
  {
    id: "u1",
    name: { fa: "سارا احمدی", en: "Sara Ahmadi" },
    phone: "09120000001",
    pin: "1111",
    role: "admin",
    active: true,
  },
  {
    id: "u3",
    name: { fa: "مهدی کریمی", en: "Mehdi Karimi" },
    phone: "09120000003",
    pin: "1111",
    role: "supervisor",
    active: true,
  },
  {
    id: "u2",
    name: { fa: "علی رضایی", en: "Ali Rezaei" },
    phone: "09120000002",
    pin: "1111",
    role: "staff",
    active: true,
  },
  {
    id: "u4",
    name: { fa: "ندا حسینی", en: "Neda Hosseini" },
    phone: "09120000004",
    pin: "1111",
    role: "staff",
    active: true,
  },
  {
    id: "u5",
    name: { fa: "رضا مرادی", en: "Reza Moradi" },
    phone: "09120000005",
    pin: "1111",
    role: "staff",
    active: false,
  },
];

const categories: NamedEntity[] = [
  { id: "c1", name: { fa: "پروتئین", en: "Protein" }, active: true },
  { id: "c2", name: { fa: "مواد اولیه", en: "Ingredients" }, active: true },
  { id: "c5", name: { fa: "میوه و سبزیجات", en: "Produce" }, active: true },
  { id: "c6", name: { fa: "سس و لبنیات", en: "Sauces & dairy" }, active: true },
  { id: "c7", name: { fa: "بسته‌بندی", en: "Packaging" }, active: true },
  { id: "c3", name: { fa: "نظافت", en: "Cleaning" }, active: true },
  { id: "c4", name: { fa: "ملزومات", en: "Supplies" }, active: true },
  { id: "c8", name: { fa: "نوشیدنی", en: "Beverages" }, active: true },
  { id: "c9", name: { fa: "دسر", en: "Desserts" }, active: false },
];

const locations: NamedEntity[] = [
  {
    id: "l1",
    name: { fa: "انبار خشک", en: "Dry store" },
    type: "ambient",
    active: true,
  },
  {
    id: "l3",
    name: { fa: "سردخانه", en: "Cold room" },
    type: "fridge",
    active: true,
  },
  {
    id: "l5",
    name: { fa: "فریزر", en: "Freezer" },
    type: "freezer",
    active: true,
  },
  { id: "l2", name: { fa: "خط آشپزخانه", en: "Kitchen line" }, active: true },
  {
    id: "l4",
    name: { fa: "پیشخوان سالن", en: "Front counter" },
    type: "ambient",
    active: true,
  },
  {
    id: "l6",
    name: { fa: "انبار قدیمی", en: "Old storeroom" },
    type: "ambient",
    active: false,
  },
];

type ItemSeed = Item & { price: number };

// Prices are Toman per unit and only feed the generated receipts.
const itemSeeds: ItemSeed[] = [
  item(
    "i1",
    "سینه مرغ تازه",
    "Fresh chicken breast",
    "c1",
    "kg",
    "fridge",
    "CH",
    "sage",
    15,
    230_000,
  ),
  item(
    "i7",
    "ناگت مرغ منجمد",
    "Frozen chicken nuggets",
    "c1",
    "kg",
    "freezer",
    "NG",
    "sand",
    10,
    310_000,
  ),
  item(
    "i8",
    "برگر گوشت منجمد",
    "Frozen beef patties",
    "c1",
    "each",
    "freezer",
    "BF",
    "clay",
    80,
    95_000,
  ),
  item(
    "i9",
    "سیب‌زمینی خلالی منجمد",
    "Frozen fries",
    "c2",
    "kg",
    "freezer",
    "FF",
    "gold",
    30,
    145_000,
  ),
  item(
    "i6",
    "سیب‌زمینی تازه",
    "Fresh potatoes",
    "c5",
    "kg",
    "ambient",
    "PT",
    "clay",
    30,
    38_000,
  ),
  item(
    "i2",
    "روغن سرخ‌کردنی",
    "Frying oil",
    "c2",
    "liter",
    "ambient",
    "OL",
    "gold",
    20,
    135_000,
  ),
  item(
    "i10",
    "آرد سوخاری",
    "Breading flour",
    "c2",
    "kg",
    "ambient",
    "BR",
    "sand",
    8,
    90_000,
  ),
  item(
    "i3",
    "نان همبرگر",
    "Burger buns",
    "c2",
    "each",
    "ambient",
    "BN",
    "sand",
    80,
    12_000,
  ),
  item(
    "i11",
    "پنیر چدار ورقه‌ای",
    "Cheddar slices",
    "c6",
    "kg",
    "fridge",
    "CD",
    "gold",
    3,
    520_000,
  ),
  item(
    "i12",
    "سس مخصوص فرایتو",
    "Fryto signature sauce",
    "c6",
    "kg",
    "fridge",
    "SC",
    "rose",
    4,
    260_000,
  ),
  item(
    "i13",
    "سس کچاپ تک‌نفره",
    "Ketchup sachets",
    "c6",
    "each",
    "ambient",
    "KT",
    "rose",
    300,
    2_500,
  ),
  item(
    "i14",
    "کاهو",
    "Iceberg lettuce",
    "c5",
    "kg",
    "fridge",
    "LT",
    "sage",
    5,
    70_000,
  ),
  item(
    "i15",
    "گوجه‌فرنگی",
    "Tomatoes",
    "c5",
    "kg",
    "fridge",
    "TM",
    "rose",
    4,
    55_000,
  ),
  item(
    "i16",
    "جعبه سیب‌زمینی بزرگ",
    "Large fry box",
    "c7",
    "each",
    "ambient",
    "FB",
    "clay",
    200,
    6_500,
  ),
  item(
    "i17",
    "پاکت بیرون‌بر",
    "Takeaway bag",
    "c7",
    "each",
    "ambient",
    "TB",
    "sand",
    150,
    4_000,
  ),
  item(
    "i4",
    "مایع ظرفشویی",
    "Dish soap",
    "c3",
    "liter",
    "ambient",
    "DS",
    "blue",
    3,
    85_000,
  ),
  item(
    "i18",
    "چربی‌زدا",
    "Degreaser",
    "c3",
    "liter",
    "ambient",
    "DG",
    "blue",
    2,
    160_000,
  ),
  item(
    "i5",
    "دستمال کاغذی (بسته)",
    "Paper napkins (pack)",
    "c4",
    "each",
    "ambient",
    "NP",
    "rose",
    15,
    45_000,
  ),
  item(
    "i19",
    "نوشابه قوطی",
    "Cola can",
    "c8",
    "each",
    "fridge",
    "CL",
    "blue",
    48,
    28_000,
  ),
  item(
    "i20",
    "آب معدنی",
    "Mineral water",
    "c8",
    "each",
    "ambient",
    "AQ",
    "blue",
    36,
    9_000,
  ),
];

const reasons: NamedEntity[] = [
  {
    id: "w1",
    name: { fa: "فاسد شده", en: "Spoiled" },
    type: "waste",
    active: true,
  },
  {
    id: "w2",
    name: { fa: "آسیب‌دیده", en: "Damaged" },
    type: "waste",
    active: true,
  },
  {
    id: "w3",
    name: { fa: "خطای آماده‌سازی", en: "Preparation loss" },
    type: "waste",
    active: true,
  },
  {
    id: "wo",
    name: { fa: "سایر", en: "Other" },
    type: "waste",
    isOther: true,
    active: true,
  },
  {
    id: "r1",
    name: { fa: "آماده‌سازی غذا", en: "Food preparation" },
    type: "consume",
    active: true,
  },
  {
    id: "r2",
    name: { fa: "سرویس سالن", en: "Front-of-house service" },
    type: "consume",
    active: true,
  },
  {
    id: "r3",
    name: { fa: "نظافت", en: "Cleaning" },
    type: "consume",
    active: true,
  },
  {
    id: "ro",
    name: { fa: "سایر", en: "Other" },
    type: "consume",
    isOther: true,
    active: true,
  },
  {
    id: "a1",
    name: { fa: "شمارش انبارگردانی", en: "Inventory cycle count" },
    type: "adjust",
    active: true,
  },
  {
    id: "a2",
    name: { fa: "ثبت‌نشده در ورود/خروج", en: "Unrecorded movement" },
    type: "adjust",
    active: true,
  },
  {
    id: "a3",
    name: { fa: "افت یا خطای وزن‌کشی", en: "Shrinkage or measurement variance" },
    type: "adjust",
    active: true,
  },
  {
    id: "ao",
    name: { fa: "سایر", en: "Other" },
    type: "adjust",
    isOther: true,
    active: true,
  },
];

type Supplier = { fa: string; title: string; category: string };

const suppliers = {
  poultry: {
    fa: "مرغداری و کشتارگاه صنعتی البرز",
    title: "خرید مرغ و ناگت",
    category: "ingredients",
  },
  frozen: {
    fa: "صنایع غذایی منجمد بهار",
    title: "سیب‌زمینی منجمد و برگر",
    category: "ingredients",
  },
  produce: {
    fa: "میدان مرکزی میوه و تره‌بار",
    title: "سبزیجات تازه",
    category: "produce",
  },
  bakery: {
    fa: "نانوایی صنعتی آرین",
    title: "نان همبرگر",
    category: "ingredients",
  },
  dry: {
    fa: "بازرگانی مواد غذایی پارسا",
    title: "روغن و آرد سوخاری",
    category: "ingredients",
  },
  dairy: {
    fa: "لبنیات و سس رامین",
    title: "سس مخصوص فرایتو",
    category: "ingredients",
  },
  packaging: {
    fa: "چاپ و بسته‌بندی نوین",
    title: "جعبه، پاکت و سس تک‌نفره",
    category: "packaging",
  },
  beverages: {
    fa: "پخش نوشیدنی پارس",
    title: "نوشابه و آب معدنی",
    category: "other",
  },
  cleaning: {
    fa: "پخش مواد شوینده پاکان",
    title: "مواد شوینده و دستمال",
    category: "other",
  },
} satisfies Record<string, Supplier>;

type Draft = [itemId: string, quantity: number];

export function createDemoStore(now: Date = new Date()): Store {
  const random = mulberry32(20261027);
  const balances: Record<string, number> = {};
  const transactions: Transaction[] = [];
  const receipts: Receipt[] = [];
  const unitOf = new Map(itemSeeds.map((seed) => [seed.id, seed.unit]));
  const priceOf = new Map(itemSeeds.map((seed) => [seed.id, seed.price]));

  const vary = (itemId: string, base: number, spread = 0.15) =>
    roundQuantity(
      base * (1 + (random() * 2 - 1) * spread),
      unitOf.get(itemId) ?? "kg",
    );
  const balanceOf = (itemId: string, locationId: string) =>
    balances[balanceKey(itemId, locationId)] ?? 0;
  const apply = (itemId: string, locationId: string, delta: number) => {
    const key = balanceKey(itemId, locationId);
    balances[key] = Math.round(((balances[key] ?? 0) + delta) * 1000) / 1000;
  };
  const record = (
    type: ActionType,
    userId: string,
    createdAt: Date,
    lines: MovementLine[],
    flagged?: boolean,
  ) => {
    if (!lines.length) return;
    for (const line of lines) {
      if (line.from) apply(line.itemId, line.from, -line.quantity);
      if (line.to) apply(line.itemId, line.to, line.quantity);
    }
    transactions.push({
      id: `demo-tx-${String(transactions.length + 1).padStart(3, "0")}`,
      type,
      userId,
      createdAt: createdAt.toISOString(),
      lines,
      ...(flagged ? { flagged } : {}),
    });
  };
  // Outbound lines never exceed stock unless the entry is meant to be flagged.
  const outbound = (
    from: string,
    drafts: Draft[],
    extra: (itemId: string) => Partial<MovementLine>,
    allowNegative = false,
  ) =>
    drafts.flatMap(([itemId, requested]) => {
      const available = balanceOf(itemId, from);
      const quantity = allowNegative
        ? requested
        : roundQuantity(Math.min(requested, available), unitOf.get(itemId)!);
      return quantity > 0 ? [{ itemId, quantity, from, ...extra(itemId) }] : [];
    });

  const receive = (
    at: Date,
    userId: string,
    supplier: Supplier | null,
    drafts: Draft[],
    to: (itemId: string) => string,
    payerId = userId,
  ) => {
    record(
      "receive",
      userId,
      at,
      drafts.map(([itemId, quantity]) => ({
        itemId,
        quantity,
        to: to(itemId),
      })),
    );
    if (!supplier) return;
    const amount = drafts.reduce(
      (sum, [itemId, quantity]) => sum + quantity * (priceOf.get(itemId) ?? 0),
      0,
    );
    receipts.push(
      demoReceipt(receipts.length + 1, {
        title: supplier.title,
        category: supplier.category,
        supplier: supplier.fa,
        amount: Math.round(amount / 1000) * 1000,
        at,
        uploaderSubject: userId,
        payerId,
      }),
    );
  };
  const transfer = (
    at: Date,
    userId: string,
    from: string,
    to: string,
    drafts: Draft[],
  ) =>
    record(
      "transfer",
      userId,
      at,
      outbound(from, drafts, () => ({ to })),
    );
  const consume = (
    at: Date,
    userId: string,
    from: string,
    reasonId: string,
    drafts: Draft[],
    allowNegative = false,
  ) =>
    record(
      "consume",
      userId,
      at,
      outbound(from, drafts, () => ({ reasonId }), allowNegative),
      allowNegative &&
        drafts.some(([itemId, quantity]) => quantity > balanceOf(itemId, from)),
    );
  const waste = (
    at: Date,
    userId: string,
    from: string,
    reasonId: string,
    drafts: Draft[],
    description?: string,
  ) =>
    record(
      "waste",
      userId,
      at,
      outbound(from, drafts, () => ({ reasonId, description })),
    );
  const adjust = (
    at: Date,
    userId: string,
    itemId: string,
    locationId: string,
    actual: number,
    reasonId: string,
  ) => {
    const difference =
      Math.round((actual - balanceOf(itemId, locationId)) * 1000) / 1000;
    if (difference === 0) return;
    record("adjust", userId, at, [
      difference > 0
        ? { itemId, quantity: difference, to: locationId, reasonId }
        : { itemId, quantity: -difference, from: locationId, reasonId },
    ]);
  };

  const at = (daysAgo: number, hours: number, minutes = 0) => {
    const date = new Date(now);
    date.setDate(date.getDate() - daysAgo);
    date.setHours(hours, minutes, 0, 0);
    return date;
  };
  const delivery = (drafts: Draft[]): Draft[] =>
    drafts.map(([itemId, quantity]) => [itemId, vary(itemId, quantity, 0.1)]);
  const minutesAgo = (minutes: number) =>
    new Date(now.getTime() - minutes * 60_000);
  const staffOn = (daysAgo: number) => (daysAgo % 2 === 0 ? "u2" : "u4");
  const storageFor = (itemId: string) => {
    const condition = itemSeeds.find((s) => s.id === itemId)!.condition;
    return condition === "freezer"
      ? "l5"
      : condition === "fridge"
        ? "l3"
        : "l1";
  };

  // Opening stock for the period.
  receive(
    at(STORY_DAYS, 8, 30),
    "u1",
    null,
    [
      ["i1", 40],
      ["i7", 30],
      ["i8", 240],
      ["i9", 90],
      ["i6", 60],
      ["i2", 60],
      ["i10", 25],
      ["i3", 120],
      ["i11", 10],
      ["i12", 12],
      ["i13", 1500],
      ["i14", 8],
      ["i15", 10],
      ["i16", 800],
      ["i17", 600],
      ["i4", 10],
      ["i18", 6],
      ["i5", 40],
      ["i19", 144],
      ["i20", 120],
    ],
    storageFor,
  );

  const prep = (when: (minutes: number) => Date, daysAgo: number) => {
    const userId = staffOn(daysAgo);
    transfer(when(0), userId, "l5", "l2", [
      ["i9", vary("i9", 9)],
      ["i7", vary("i7", 3)],
      ["i8", vary("i8", 32)],
    ]);
    transfer(when(6), userId, "l3", "l2", [
      ["i1", vary("i1", 7)],
      ["i11", vary("i11", 0.9)],
      ["i12", vary("i12", 1.1)],
      ["i14", vary("i14", 0.8)],
      ["i15", vary("i15", 1)],
    ]);
    transfer(when(12), userId, "l1", "l2", [
      ["i6", vary("i6", 7)],
      ["i3", vary("i3", 34)],
      ["i2", vary("i2", 4.5)],
      ["i10", vary("i10", 1.8)],
      ["i16", vary("i16", 90)],
      ["i17", vary("i17", 60)],
      ["i13", vary("i13", 110)],
    ]);
  };
  const service = (when: Date, userId: string, share: number) =>
    consume(
      when,
      userId,
      "l2",
      "r1",
      [
        ["i9", 9 * share],
        ["i7", 3 * share],
        ["i8", 32 * share],
        ["i1", 7 * share],
        ["i11", 0.9 * share],
        ["i12", 1.1 * share],
        ["i14", 0.8 * share],
        ["i15", 1 * share],
        ["i6", 7 * share],
        ["i3", 34 * share],
        ["i2", 4.5 * share],
        ["i10", 1.8 * share],
        ["i16", 90 * share],
        ["i17", 60 * share],
        ["i13", 110 * share],
      ].map(([itemId, quantity]) => [
        itemId as string,
        vary(itemId as string, quantity as number, 0.08),
      ]),
    );

  for (let daysAgo = STORY_DAYS - 1; daysAgo >= 1; daysAgo--) {
    const staff = staffOn(daysAgo);
    prep((offset) => at(daysAgo, 9, 5 + offset), daysAgo);

    if ([11, 8, 5, 2].includes(daysAgo)) {
      receive(
        at(daysAgo, 10, 20),
        "u3",
        suppliers.poultry,
        delivery([
          ["i1", 25],
          ["i7", 12],
        ]),
        storageFor,
        "u1",
      );
    }
    if ([10, 6, 3].includes(daysAgo)) {
      receive(
        at(daysAgo, 11, 0),
        "u1",
        suppliers.frozen,
        delivery([
          ["i9", 40],
          ["i8", 160],
        ]),
        storageFor,
      );
    }
    if ([12, 9, 6, 3].includes(daysAgo)) {
      receive(
        at(daysAgo, 7, 45),
        "u3",
        suppliers.produce,
        delivery([
          ["i6", 20],
          ["i14", 1.5],
          ["i15", 5],
        ]),
        storageFor,
        "u3",
      );
    }
    if (daysAgo % 2 === 0) {
      receive(
        at(daysAgo, 7, 15),
        staff,
        suppliers.bakery,
        delivery([["i3", 60]]),
        storageFor,
        "u1",
      );
    }
    if (daysAgo === 9) {
      receive(
        at(daysAgo, 12, 30),
        "u1",
        suppliers.packaging,
        delivery([
          ["i16", 600],
          ["i17", 400],
          ["i13", 1000],
        ]),
        storageFor,
      );
      receive(
        at(daysAgo, 13, 0),
        "u1",
        suppliers.dry,
        delivery([
          ["i2", 15],
          ["i10", 12],
        ]),
        storageFor,
      );
    }
    if (daysAgo === 7) {
      receive(
        at(daysAgo, 12, 0),
        "u3",
        suppliers.dairy,
        delivery([["i12", 8]]),
        storageFor,
        "u1",
      );
      receive(
        at(daysAgo, 16, 30),
        "u1",
        suppliers.beverages,
        delivery([
          ["i19", 48],
          ["i20", 72],
        ]),
        storageFor,
      );
    }
    if (daysAgo === 8) {
      receive(
        at(daysAgo, 17, 0),
        "u1",
        suppliers.cleaning,
        delivery([
          ["i4", 6],
          ["i18", 4],
          ["i5", 30],
        ]),
        storageFor,
      );
    }

    service(at(daysAgo, 15, 10), staff, 0.5);

    // Front counter restock and service.
    transfer(at(daysAgo, 17, 40), staff, "l3", "l4", [
      ["i19", vary("i19", 16)],
    ]);
    transfer(at(daysAgo, 17, 45), staff, "l1", "l4", [
      ["i20", vary("i20", 10)],
      ["i5", vary("i5", 3)],
    ]);
    consume(at(daysAgo, 23, 5), staff, "l4", "r2", [
      ["i19", vary("i19", 15)],
      ["i20", vary("i20", 9)],
      ["i5", vary("i5", 3)],
    ]);

    if (daysAgo % 3 === 0) {
      consume(at(daysAgo, 23, 30), staff, "l1", "r3", [
        ["i4", vary("i4", 0.8)],
        ["i18", vary("i18", 0.5)],
      ]);
    }

    // Story beats.
    if (daysAgo === 11) {
      waste(at(daysAgo, 8, 50), "u3", "l3", "w1", [["i14", 1.5]]);
    }
    if (daysAgo === 8) {
      waste(at(daysAgo, 20, 15), staff, "l2", "w3", [["i9", 2.2]]);
    }
    if (daysAgo === 7) {
      adjust(
        at(daysAgo, 22, 0),
        "u3",
        "i2",
        "l1",
        balanceOf("i2", "l1") - 1.5,
        "a3",
      );
      adjust(
        at(daysAgo, 22, 10),
        "u3",
        "i6",
        "l1",
        balanceOf("i6", "l1") - 2.4,
        "a3",
      );
      adjust(
        at(daysAgo, 22, 20),
        "u3",
        "i13",
        "l1",
        balanceOf("i13", "l1") + 40,
        "a2",
      );
    }
    if (daysAgo === 5) {
      waste(at(daysAgo, 9, 0), "u3", "l3", "w1", [["i15", 2]]);
    }
    if (daysAgo === 4) {
      waste(at(daysAgo, 14, 0), "u1", "l1", "w2", [["i16", 25]]);
    }
    if (daysAgo === 2) {
      waste(
        at(daysAgo, 8, 30),
        "u3",
        "l3",
        "wo",
        [["i1", 2.5]],
        "در سردخانه شب باز مانده بود / Cold-room door left open overnight",
      );
    }

    if (daysAgo === 1) {
      // Cheddar has run out in storage; the evening shift logs more than the
      // line holds, which is flagged and corrected by this morning's count.
      service(at(daysAgo, 22, 40), staff, 0.45);
      consume(at(daysAgo, 22, 50), staff, "l2", "r1", [["i11", 0.6]], true);
    } else {
      service(at(daysAgo, 22, 40), staff, 0.5);
    }
  }

  // Today, relative to the moment the demo is opened.
  prep((offset) => minutesAgo(250 - offset), 0);
  adjust(minutesAgo(205), "u3", "i11", "l2", 0, "a1");
  receive(
    minutesAgo(160),
    "u1",
    suppliers.produce,
    delivery([
      ["i6", 20],
      ["i14", 1.5],
      ["i15", 4],
    ]),
    storageFor,
  );
  waste(minutesAgo(110), "u4", "l3", "w1", [["i14", 0.6]]);
  service(minutesAgo(40), "u4", 0.35);

  transactions.sort((a, b) => b.createdAt.localeCompare(a.createdAt));
  receipts.push(
    demoReceipt(receipts.length + 1, {
      title: "قبض برق — دوره مهر",
      category: "utilities",
      supplier: "شرکت توزیع برق",
      amount: 4_870_000,
      at: at(6, 11, 0),
      uploaderSubject: "u1",
      payerId: "u1",
    }),
    demoReceipt(receipts.length + 2, {
      title: "سرویس و تعویض المنت سرخ‌کن شماره ۲",
      category: "equipment",
      supplier: "خدمات فنی آشپزخانه صنعتی تهران",
      amount: 6_500_000,
      at: at(4, 16, 30),
      uploaderSubject: "u3",
      payerId: "u1",
    }),
  );
  receipts.sort((a, b) => b.purchaseAt.localeCompare(a.purchaseAt));

  const items: Item[] = itemSeeds.map(({ price: _price, ...seed }) => seed);
  const store: Store = {
    users,
    items,
    categories,
    locations,
    reasons,
    transactions,
    messages: [],
    balances,
    receipts,
  };
  store.messages = demoMessages(store, now);
  return store;
}

function demoMessages(store: Store, now: Date): Message[] {
  const totals = new Map<string, number>();
  for (const [key, value] of Object.entries(store.balances)) {
    const { itemId } = parseBalanceKey(key);
    totals.set(itemId, (totals.get(itemId) ?? 0) + value);
  }
  const attention = store.items.filter(
    (entry) =>
      entry.minStock !== undefined &&
      (totals.get(entry.id) ?? 0) <= entry.minStock,
  );
  const list = (locale: "fa" | "en") =>
    attention
      .map((entry) => entry.name[locale])
      .join(locale === "fa" ? "، " : ", ");
  const ago = (minutes: number) =>
    new Date(now.getTime() - minutes * 60_000).toISOString();

  return [
    {
      id: "demo-msg-1",
      userId: "u1",
      title: { fa: "کالاهای نیازمند سفارش", en: "Items to reorder" },
      body: {
        fa: `موجودی این کالاها به حد سفارش رسیده است: ${list("fa")}.`,
        en: `These items are at or below their reorder level: ${list("en")}.`,
      },
      createdAt: ago(30),
      read: false,
    },
    {
      id: "demo-msg-2",
      userId: "u1",
      title: { fa: "شمارش هفتگی انجام شد", en: "Weekly count completed" },
      body: {
        fa: "مهدی کریمی شمارش انبار خشک را ثبت کرد. اختلاف روغن و سیب‌زمینی در تاریخچه آمده است.",
        en: "Mehdi Karimi logged the dry-store count. Oil and potato variances are in History.",
      },
      createdAt: ago(60 * 24 * 7),
      read: true,
    },
    {
      id: "demo-msg-3",
      userId: "u3",
      title: { fa: "ثبت نیازمند بررسی", en: "Entry needs review" },
      body: {
        fa: "مصرف پنیر چدار دیشب بیشتر از موجودی خط ثبت شد. شمارش امروز آن را اصلاح کرد.",
        en: "Last night's cheddar usage exceeded the line balance. This morning's count corrected it.",
      },
      createdAt: ago(200),
      read: false,
    },
    {
      id: "demo-msg-4",
      userId: "u2",
      title: { fa: "یادآوری شیفت", en: "Shift reminder" },
      body: {
        fa: "قبل از شروع سرویس، انتقال مواد از فریزر و سردخانه به خط آشپزخانه را ثبت کنید.",
        en: "Before service starts, record the freezer and cold-room transfers to the kitchen line.",
      },
      createdAt: ago(60 * 20),
      read: false,
    },
    {
      id: "demo-msg-5",
      userId: "u4",
      title: { fa: "خوش آمدید", en: "Welcome" },
      body: {
        fa: "ورود، انتقال، مصرف و ضایعات را از صفحه‌ی اصلی ثبت کنید.",
        en: "Record receipts, transfers, usage, and waste from the home page.",
      },
      createdAt: ago(60 * 24 * 10),
      read: true,
    },
  ];
}

type ReceiptDraft = {
  title: string;
  category: string;
  supplier: string;
  amount: number;
  at: Date;
  uploaderSubject: string;
  payerId: string;
};

function demoReceipt(sequence: number, draft: ReceiptDraft): Receipt {
  const number = String(sequence).padStart(3, "0");
  const imageData = receiptImage(draft, `FRY-${number}`);
  return {
    id: `demo-rc-${number}`,
    title: draft.title,
    categoryId: receiptCategoryId(draft.category),
    amount: draft.amount,
    notes: draft.supplier,
    purchaseAt: draft.at.toISOString(),
    uploaderSubject: draft.uploaderSubject,
    payerId: draft.payerId,
    originalFilename: `invoice-${number}.svg`,
    mediaType: "image/svg+xml",
    fileSize: imageData.length,
    imageData,
    createdAt: draft.at.toISOString(),
  };
}

function receiptImage(draft: ReceiptDraft, invoiceNo: string): string {
  const date = new Intl.DateTimeFormat("fa-IR-u-ca-persian", {
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
  }).format(draft.at);
  const amount = new Intl.NumberFormat("fa-IR").format(draft.amount);
  const font = 'font-family="Vazirmatn, Tahoma, sans-serif"';
  const titleLines = wrapWords(draft.title, 48).slice(0, 4).map(escapeXml);
  const supplier = escapeXml(draft.supplier);
  const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="600" height="800" viewBox="0 0 600 800">
  <rect width="600" height="800" fill="#f4f4f0"/>
  <rect x="25" y="25" width="550" height="750" rx="12" fill="#ffffff" stroke="#e2e4e8" stroke-width="2"/>
  <text x="300" y="110" text-anchor="middle" ${font} font-size="26" font-weight="bold" fill="#B82132">FRYTO</text>
  <text x="300" y="150" text-anchor="middle" ${font} font-size="16" font-weight="bold" fill="#1A1A1A">فاکتور خرید</text>
  <text x="300" y="178" text-anchor="middle" ${font} font-size="13" fill="#6b7280">${supplier}</text>
  <line x1="55" y1="205" x2="545" y2="205" stroke="#e5e7eb" stroke-width="1.5"/>
  <text x="545" y="235" text-anchor="end" ${font} font-size="12" fill="#6b7280">شماره: <tspan font-weight="bold" fill="#111827">${invoiceNo}</tspan></text>
  <text x="55" y="235" text-anchor="start" ${font} font-size="12" fill="#6b7280">تاریخ: <tspan font-weight="bold" fill="#111827">${date}</tspan></text>
  ${titleLines
    .map(
      (line, index) =>
        `<text x="545" y="${290 + index * 26}" text-anchor="end" direction="rtl" ${font} font-size="14" font-weight="600" fill="#111827">${line}</text>`,
    )
    .join("\n  ")}
  <rect x="55" y="420" width="490" height="70" rx="10" fill="#fef2f2" stroke="#fee2e2"/>
  <text x="525" y="462" text-anchor="end" ${font} font-size="15" font-weight="bold" fill="#991b1b">مبلغ کل:</text>
  <text x="75" y="464" text-anchor="start" ${font} font-size="20" font-weight="bold" fill="#B82132">${amount} تومان</text>
  <line x1="55" y1="700" x2="545" y2="700" stroke="#e5e7eb" stroke-dasharray="4 4"/>
  <text x="300" y="735" text-anchor="middle" ${font} font-size="11" fill="#9ca3af">نمونه‌ی نمایشی · Demo data</text>
</svg>`;
  return `data:image/svg+xml;utf8,${encodeURIComponent(svg)}`;
}

function wrapWords(value: string, width: number): string[] {
  const lines: string[] = [];
  let current = "";
  for (const word of value.split(" ")) {
    if (current && current.length + word.length + 1 > width) {
      lines.push(current);
      current = word;
    } else {
      current = current ? `${current} ${word}` : word;
    }
  }
  if (current) lines.push(current);
  return lines;
}

function escapeXml(value: string): string {
  return value
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;");
}

function roundQuantity(value: number, unit: Item["unit"]): number {
  return unit === "each"
    ? Math.max(0, Math.round(value))
    : Math.max(0, Math.round(value * 10) / 10);
}

function item(
  id: string,
  fa: string,
  en: string,
  categoryId: string,
  unit: Item["unit"],
  condition: Item["condition"],
  glyph: string,
  color: Item["color"],
  minStock: number,
  price: number,
): ItemSeed {
  return {
    id,
    name: { fa, en },
    categoryId,
    unit,
    condition,
    glyph,
    color,
    active: true,
    minStock,
    price,
  };
}

// Small deterministic PRNG so the story is identical on every device.
function mulberry32(seed: number) {
  let state = seed;
  return () => {
    state |= 0;
    state = (state + 0x6d2b79f5) | 0;
    let t = Math.imul(state ^ (state >>> 15), 1 | state);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}
