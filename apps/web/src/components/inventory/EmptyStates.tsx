"use client";

import type { MessageKey } from "../../lib/i18n";
import type { ListEmptyState } from "../../lib/list";
import { ClocheEmptyState } from "../ui";

type Translate = (key: MessageKey) => string;

export function inventoryItemsEmptyState(t: Translate): ListEmptyState {
  return {
    none: (
      <ClocheEmptyState
        title={t("noItemsYet")}
        description={t("noItemsYetHint")}
      />
    ),
    noMatch: (
      <ClocheEmptyState
        title={t("noItemsFound")}
        description={t("noItemsFoundHint")}
      />
    ),
    pageEmpty: (
      <ClocheEmptyState
        title={t("noItemsOnPage")}
        description={t("noItemsOnPageHint")}
      />
    ),
  };
}

export function inventoryLocationsEmptyState(t: Translate): ListEmptyState {
  return {
    none: <ClocheEmptyState title={t("noLocationsYet")} />,
    noMatch: <ClocheEmptyState title={t("noLocationsFound")} />,
    pageEmpty: <ClocheEmptyState title={t("noLocationsOnPage")} />,
  };
}
