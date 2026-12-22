import type { CategoryNature, TransactionCategory } from "./categories";

/** Normal entry direction ("in" | "out") for a closed nature. */
export function normalDirectionForNature(nature: CategoryNature): "in" | "out" {
  switch (nature) {
    case "sales":
    case "other_income":
    case "held_for_others":
      return "in";
    case "cost_of_sales":
    case "staff":
    case "operating":
    case "tax":
    case "assets":
    case "owner":
    case "financing":
      return "out";
  }
}

/** Normal entry direction ("in" | "out") for one category, accounting for owner contributions. */
export function normalDirectionForCategory(
  category: Pick<TransactionCategory, "nature" | "standard_category_code">,
): "in" | "out" {
  if (category.standard_category_code === "owner_contribution") return "in";
  return normalDirectionForNature(category.nature);
}

/**
 * Whether a category appears by default for the chosen entry direction.
 * Custom `owner` categories (without a fixed standard code) allow both `in`
 * and `out`, matching `ledger/chart.go` (`OtherAllowed: true`).
 */
export function categoryMatchesDirection(
  category: Pick<TransactionCategory, "nature" | "standard_category_code">,
  direction: "in" | "out",
): boolean {
  if (category.nature === "owner" && !category.standard_category_code) {
    return true;
  }
  return normalDirectionForCategory(category) === direction;
}
