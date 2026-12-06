import type {
  CategoryNature,
  CoreFieldMode,
  CoreFieldToggleKey,
} from "../../../lib/data/expense-categories";
import { STANDARD_CATEGORY_CODES } from "../../../lib/data/expense-categories";
import type { MessageKey } from "../../../lib/i18n";

export const CATEGORY_NATURE_LABEL_KEYS: Record<CategoryNature, MessageKey> = {
  sales: "categoryNatureSales",
  cost_of_sales: "categoryNatureCostOfSales",
  staff: "categoryNatureStaff",
  operating: "categoryNatureOperating",
  other_income: "categoryNatureOtherIncome",
  tax: "categoryNatureTax",
  assets: "categoryNatureAssets",
  owner: "categoryNatureOwner",
  financing: "categoryNatureFinancing",
  held_for_others: "categoryNatureHeldForOthers",
};

export const CORE_FIELD_TOGGLE_LABEL_KEYS: Record<
  CoreFieldToggleKey,
  MessageKey
> = {
  counterparty: "categoryToggleCounterparty",
  person: "categoryTogglePerson",
  site: "categoryToggleSite",
  item_lines: "categoryToggleItemLines",
  attachment: "categoryToggleAttachment",
  period: "categoryTogglePeriod",
};

export const CORE_FIELD_MODE_LABEL_KEYS: Record<CoreFieldMode, MessageKey> = {
  required: "toggleRequired",
  optional: "toggleOptional",
  hidden: "toggleHidden",
};

const STANDARD_CATEGORY_MAP = new Map(
  STANDARD_CATEGORY_CODES.map((item) => [item.code, item]),
);

export function standardCategoryLabelKey(
  code: string | null | undefined,
): MessageKey | undefined {
  if (!code) return undefined;
  return STANDARD_CATEGORY_MAP.get(code)?.labelKey;
}
