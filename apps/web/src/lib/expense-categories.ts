export type ExpenseCategory = {
  id: string;
  slug: string;
  name: {
    fa: string;
    en: string;
  };
  sortOrder: number;
};

// Ids match the expense_categories rows seeded by the API migrations.
export const EXPENSE_CATEGORIES: ExpenseCategory[] = [
  {
    id: "c1111111-1111-1111-1111-111111111111",
    slug: "ingredients",
    name: { fa: "مواد اولیه", en: "Ingredients" },
    sortOrder: 1,
  },
  {
    id: "c2222222-2222-2222-2222-222222222222",
    slug: "produce",
    name: { fa: "میوه و سبزیجات", en: "Produce" },
    sortOrder: 2,
  },
  {
    id: "c3333333-3333-3333-3333-333333333333",
    slug: "packaging",
    name: { fa: "بسته‌بندی", en: "Packaging" },
    sortOrder: 3,
  },
  {
    id: "c4444444-4444-4444-4444-444444444444",
    slug: "equipment",
    name: { fa: "تجهیزات", en: "Equipment" },
    sortOrder: 4,
  },
  {
    id: "c5555555-5555-5555-5555-555555555555",
    slug: "utilities",
    name: { fa: "خدمات و قبوض", en: "Utilities" },
    sortOrder: 5,
  },
  {
    id: "c6666666-6666-6666-6666-666666666666",
    slug: "other",
    name: { fa: "سایر", en: "Other" },
    sortOrder: 6,
  },
];

export function expenseCategoryId(slug: string): string {
  const category = EXPENSE_CATEGORIES.find((entry) => entry.slug === slug);
  if (!category) throw new Error(`Unknown expense category: ${slug}`);
  return category.id;
}
