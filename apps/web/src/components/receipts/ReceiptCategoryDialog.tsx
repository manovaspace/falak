"use client";

import type { ReceiptCategory } from "@falak/core/api/generated";
import {
  createReceiptCategory,
  updateReceiptCategory,
} from "@falak/core/api/generated";
import { Button, Spinner } from "@manovaspace/ui";
import { useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";
import { RECEIPT_CATEGORIES_QUERY_KEY } from "../../lib/data/receipt-categories";
import type { MessageKey } from "../../lib/i18n";
import { useI18n } from "../../lib/i18n";
import ResponsiveSheet from "../Sheet";
import { TextField } from "../ui";

function isConflictError(err: unknown): boolean {
  if (!err) return false;
  if (typeof err === "object") {
    const e = err as Record<string, unknown>;
    if (e.status === 409 || e.statusCode === 409 || e.status_code === 409) {
      return true;
    }
    if (
      typeof e.message === "string" &&
      /conflict|already exists|duplicate/i.test(e.message)
    ) {
      return true;
    }
  }
  if (
    typeof err === "string" &&
    /conflict|already exists|duplicate/i.test(err)
  ) {
    return true;
  }
  return false;
}

export function ReceiptCategoryDialog({
  category,
  open,
  onClose,
}: {
  category?: ReceiptCategory;
  open: boolean;
  onClose: () => void;
}) {
  const { t } = useI18n();
  const qc = useQueryClient();
  const isEditing = !!category;

  const [nameFA, setNameFA] = useState(category?.name_fa ?? "");
  const [nameEN, setNameEN] = useState(category?.name_en ?? "");
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<MessageKey | null>(null);

  useEffect(() => {
    if (open) {
      setNameFA(category?.name_fa ?? "");
      setNameEN(category?.name_en ?? "");
      setError(null);
    }
  }, [category, open]);

  async function handleSave() {
    if (!nameFA.trim() || !nameEN.trim()) return;
    setSaving(true);
    setError(null);
    try {
      if (isEditing) {
        await updateReceiptCategory({
          path: { id: category.id },
          body: { name_fa: nameFA.trim(), name_en: nameEN.trim() },
          throwOnError: true,
        });
      } else {
        await createReceiptCategory({
          body: { name_fa: nameFA.trim(), name_en: nameEN.trim() },
          throwOnError: true,
        });
      }
      await qc.invalidateQueries({ queryKey: RECEIPT_CATEGORIES_QUERY_KEY });
      await qc.invalidateQueries({
        queryKey: [...RECEIPT_CATEGORIES_QUERY_KEY, "all"],
      });
      onClose();
    } catch (err) {
      if (isConflictError(err)) {
        setError("categoryConflictError");
      } else {
        setError("errorGeneric");
      }
    } finally {
      setSaving(false);
    }
  }

  return (
    <ResponsiveSheet
      open={open}
      onClose={onClose}
      title={isEditing ? t("editReceiptCategory") : t("addReceiptCategory")}
    >
      <form
        onSubmit={(e) => {
          e.preventDefault();
          handleSave();
        }}
        className="flex flex-col gap-4 p-4"
      >
        <TextField
          label={t("receiptCategoryNameFA")}
          value={nameFA}
          onChange={(e) => setNameFA(e.target.value)}
          dir="rtl"
          required
        />
        <TextField
          label={t("receiptCategoryNameEN")}
          value={nameEN}
          onChange={(e) => setNameEN(e.target.value)}
          required
        />
        {error && (
          <p role="alert" className="text-sm text-destructive">
            {t(error)}
          </p>
        )}
        <div className="flex justify-end gap-2">
          <Button
            type="button"
            variant="ghost"
            onClick={onClose}
            disabled={saving}
          >
            {t("cancel")}
          </Button>
          <Button
            type="submit"
            disabled={saving || !nameFA.trim() || !nameEN.trim()}
          >
            {saving ? <Spinner className="size-4" /> : t("save")}
          </Button>
        </div>
      </form>
    </ResponsiveSheet>
  );
}
