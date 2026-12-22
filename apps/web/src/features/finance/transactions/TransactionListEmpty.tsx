"use client";

import { Button } from "@manovaspace/ui";
import { useI18n } from "../../../lib/i18n";
import type { ListEmptyState } from "../../../lib/list";

/** Empty and filtered-empty copy for the transactions directory. */
export function useTransactionEmptyStates(
  clearFilters: () => void,
  retry: () => void,
  canWrite = false,
): ListEmptyState {
  const { t } = useI18n();

  return {
    none: (
      <div className="flex flex-col items-center gap-1 px-4 py-8 text-center">
        <p className="m-0 text-sm font-semibold text-foreground">
          {t("transactionsNoneYet")}
        </p>
        {canWrite ? (
          <p className="m-0 text-sm text-muted-foreground">
            {t("noTransactionsHint")}
          </p>
        ) : (
          <p className="m-0 text-sm text-muted-foreground">
            {t("noTransactionsHintReadOnly")}
          </p>
        )}
      </div>
    ),
    noMatch: (
      <div className="flex flex-col items-center gap-3 px-4 py-8 text-center">
        <p className="m-0 text-sm font-semibold text-foreground">
          {t("noTransactionsFound")}
        </p>
        <Button
          type="button"
          variant="outline"
          size="sm"
          onClick={clearFilters}
        >
          {t("clearAllFilters")}
        </Button>
      </div>
    ),
    pageEmpty: (
      <div className="flex flex-col items-center gap-3 px-4 py-8 text-center">
        <p className="m-0 text-sm font-semibold text-foreground">
          {t("transactionsPageEmpty")}
        </p>
        <Button type="button" variant="outline" size="sm" onClick={retry}>
          {t("retry")}
        </Button>
      </div>
    ),
  };
}
