import type { MessageKey } from "./i18n";

/** Nouns that appear next to a number in list headers and counters. */
export type CountKind =
  | "item"
  | "location"
  | "category"
  | "reason"
  | "transaction"
  | "operation"
  | "row"
  | "icon"
  | "member";

type CountKeys = {
  one: MessageKey;
  many: MessageKey;
};

// Persian uses the singular noun for every count; English switches at one.
const COUNT_KEYS: Record<CountKind, CountKeys> = {
  item: { one: "countItemOne", many: "countItemMany" },
  location: { one: "countLocationOne", many: "countLocationMany" },
  category: { one: "countCategoryOne", many: "countCategoryMany" },
  reason: { one: "countReasonOne", many: "countReasonMany" },
  transaction: { one: "countTransactionOne", many: "countTransactionMany" },
  operation: { one: "countOperationOne", many: "countOperationMany" },
  row: { one: "countRowOne", many: "countRowMany" },
  icon: { one: "countIconOne", many: "countIconMany" },
  member: { one: "countMemberOne", many: "countMemberMany" },
};

/**
 * The noun for a count, without the number. Callers keep formatting the number
 * with their locale-aware formatter so Persian digits stay Persian.
 */
export function countLabel(
  kind: CountKind,
  count: number,
  t: (key: MessageKey) => string,
): string {
  const keys = COUNT_KEYS[kind];
  return t(count === 1 ? keys.one : keys.many);
}
