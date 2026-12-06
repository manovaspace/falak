"use client";

import { EmptyState } from "@manovaspace/ui";
import type { MessageKey } from "../../lib/i18n";
import type { ListEmptyState } from "../../lib/list";

type Translate = (key: MessageKey) => string;

export function inventoryItemsEmptyState(
  t: Translate,
  canManageCatalog = false,
): ListEmptyState {
  return {
    none: (
      <EmptyState
        title={t("noItemsYet")}
        description={
          canManageCatalog ? t("noItemsYetHint") : t("noItemsYetHintReadOnly")
        }
      />
    ),
    noMatch: (
      <EmptyState
        title={t("noItemsFound")}
        description={t("noItemsFoundHint")}
      />
    ),
    pageEmpty: (
      <EmptyState
        title={t("noItemsOnPage")}
        description={t("noItemsOnPageHint")}
      />
    ),
  };
}

export function inventoryLocationsEmptyState(t: Translate): ListEmptyState {
  return {
    none: <EmptyState title={t("noLocationsYet")} />,
    noMatch: <EmptyState title={t("noLocationsFound")} />,
    pageEmpty: <EmptyState title={t("noLocationsOnPage")} />,
  };
}
