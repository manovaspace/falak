"use client";

import type { ExpenseCategory } from "@falak/core/api/generated";
import { Button } from "@manovaspace/ui";
import { useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";
import {
  EXPENSE_CATEGORIES_QUERY_KEY,
  isCategoryConflict,
  saveExpenseCategory,
} from "../../lib/data/expense-categories";
import type { MessageKey } from "../../lib/i18n";
import { useI18n } from "../../lib/i18n";
import { LoadingSpinner } from "../loading/LoadingSpinner";
import ResponsiveSheet from "../Sheet";
import { TextField } from "../ui";

export function ExpenseCategoryDialog({
  category,
  open,
  onClose,
}: {
  category?: ExpenseCategory;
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
      await saveExpenseCategory({
        id: category?.id,
        name_fa: nameFA.trim(),
        name_en: nameEN.trim(),
      });
      await qc.invalidateQueries({ queryKey: EXPENSE_CATEGORIES_QUERY_KEY });
      await qc.invalidateQueries({
        queryKey: [...EXPENSE_CATEGORIES_QUERY_KEY, "all"],
      });
      onClose();
    } catch (err) {
      if (isCategoryConflict(err)) {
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
      variant="full"
      open={open}
      onClose={onClose}
      title={isEditing ? t("editExpenseCategory") : t("addExpenseCategory")}
      footer={
        <>
          <Button
            type="button"
            variant="secondary"
            onClick={onClose}
            disabled={saving}
          >
            {t("cancel")}
          </Button>
          <Button
            type="submit"
            form="expense-category-form"
            disabled={saving || !nameFA.trim() || !nameEN.trim()}
          >
            {saving ? <LoadingSpinner size="sm" tone="inverse" /> : t("save")}
          </Button>
        </>
      }
    >
      <form
        id="expense-category-form"
        onSubmit={(e) => {
          e.preventDefault();
          handleSave();
        }}
        className="flex flex-col gap-4"
      >
        <TextField
          label={t("expenseCategoryNameFA")}
          value={nameFA}
          onChange={(e) => setNameFA(e.target.value)}
          dir="rtl"
          required
        />
        <TextField
          label={t("expenseCategoryNameEN")}
          value={nameEN}
          onChange={(e) => setNameEN(e.target.value)}
          required
        />
        {error && (
          <p role="alert" className="text-sm text-destructive">
            {t(error)}
          </p>
        )}
      </form>
    </ResponsiveSheet>
  );
}
