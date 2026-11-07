"use client";

import type { MessageKey } from "../../lib/i18n";
import type { ListEmptyState } from "../../lib/list";
import { EmptyPanel } from "../ui";

type Translate = (key: MessageKey) => string;

export function inventoryItemsEmptyState(t: Translate): ListEmptyState {
  return {
    none: (
      <EmptyPanel title={t("noItemsYet")} description={t("noItemsYetHint")} />
    ),
    noMatch: (
      <EmptyPanel
        title={t("noItemsFound")}
        description={t("noItemsFoundHint")}
      />
    ),
    pageEmpty: (
      <EmptyPanel
        title={t("noItemsOnPage")}
        description={t("noItemsOnPageHint")}
      />
    ),
  };
}

export function inventoryLocationsEmptyState(t: Translate): ListEmptyState {
  return {
    none: <EmptyPanel title={t("noLocationsYet")} />,
    noMatch: <EmptyPanel title={t("noLocationsFound")} />,
    pageEmpty: <EmptyPanel title={t("noLocationsOnPage")} />,
  };
}
