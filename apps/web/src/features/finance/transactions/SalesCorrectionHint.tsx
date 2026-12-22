"use client";

import { useI18n } from "../../../lib/i18n";
import type { TransactionCategory } from "../model/categories";

export function isSalesCorrectionCategory(
  category: Pick<TransactionCategory, "standard_category_code"> | undefined,
): boolean {
  return category?.standard_category_code === "sales_correction";
}

/**
 * Informational two-line guidance shown under the category field when
 * `sales_correction` is selected in create or edit.
 */
export function SalesCorrectionHint({
  direction,
}: {
  direction: "in" | "out";
}) {
  const { t } = useI18n();

  return (
    <span role="status" aria-live="polite" className="block space-y-0.5">
      <span className="block">
        {t(
          direction === "in"
            ? "salesCorrectionHintIn"
            : "salesCorrectionHintOut",
        )}
      </span>
      <span className="block">{t("salesCorrectionTypingMistakeHint")}</span>
    </span>
  );
}

export function salesCorrectionHintNode(
  category: Pick<TransactionCategory, "standard_category_code"> | undefined,
  direction: "in" | "out",
) {
  return isSalesCorrectionCategory(category) ? (
    <SalesCorrectionHint direction={direction} />
  ) : undefined;
}
