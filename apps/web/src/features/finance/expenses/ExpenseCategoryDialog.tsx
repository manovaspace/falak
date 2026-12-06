"use client";

import { Button } from "@manovaspace/ui";
import { useState } from "react";
import ResponsiveSheet from "../../../components/Sheet";
import {
  type CategoryFormValues,
  type ExpenseCategory,
  useCreateExpenseCategory,
} from "../../../lib/data/expense-categories";
import { useI18n } from "../../../lib/i18n";
import { CategoryForm } from "./CategoryForm";

const CREATE_FORM_ID = "expense-category-form";

export function ExpenseCategoryDialog({
  open,
  categories,
  onClose,
  onCreated,
}: {
  open: boolean;
  categories?: readonly ExpenseCategory[];
  onClose: () => void;
  onCreated?: (created: ExpenseCategory) => void;
}) {
  const { t } = useI18n();
  const create = useCreateExpenseCategory();
  const [canSave, setCanSave] = useState(false);

  const handleSubmit = async (values: CategoryFormValues) => {
    const created = await create.mutateAsync(values);
    onClose();
    onCreated?.(created);
  };

  return (
    <ResponsiveSheet
      variant="full"
      open={open}
      onClose={onClose}
      title={t("addExpenseCategory")}
      footer={
        <>
          <Button
            type="button"
            variant="secondary"
            size="touch"
            onClick={onClose}
            disabled={create.isPending}
          >
            {t("cancel")}
          </Button>
          <Button
            type="submit"
            form="expense-category-form"
            size="touch"
            disabled={!canSave || create.isPending}
          >
            {t("save")}
          </Button>
        </>
      }
    >
      <CategoryForm
        formId={CREATE_FORM_ID}
        idPrefix="category-create"
        categories={categories ?? []}
        pending={create.isPending}
        onCanSaveChange={setCanSave}
        onSubmit={handleSubmit}
      />
    </ResponsiveSheet>
  );
}
