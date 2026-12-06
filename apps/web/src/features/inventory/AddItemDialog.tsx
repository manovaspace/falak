"use client";

import { useDialog } from "../../components/Dialog";
import { useI18n } from "../../lib/i18n";
import type { CatalogActions, Store } from "../../lib/store";
import { apiErrorMessageKey } from "../../shared/errors";
import CatalogEntryDialog from "./CatalogEntryDialog";

export function AddItemDialog({
  catalog,
  onClose,
}: {
  // Accepted because InventoryPage passes it; categories load from the server here.
  store?: Store;
  catalog: CatalogActions;
  onClose: () => void;
}) {
  const { t } = useI18n();
  const { confirm } = useDialog();

  return (
    <CatalogEntryDialog
      kind="items"
      onClose={onClose}
      onSave={async (entry) => {
        try {
          await catalog.save(entry, true);
          onClose();
        } catch (error) {
          await confirm({
            title: t("actionFailedTitle"),
            body: t(apiErrorMessageKey(error)),
            confirmLabel: t("close"),
            cancelLabel: "",
            tone: "warning",
          });
        }
      }}
    />
  );
}
