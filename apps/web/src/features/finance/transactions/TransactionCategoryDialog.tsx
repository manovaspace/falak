"use client";

import { Button } from "@manovaspace/ui";
import { useState } from "react";
import ResponsiveSheet from "../../../components/Sheet";
import { useI18n } from "../../../lib/i18n";
import { useCreateTransactionCategory } from "../api/categories";
import type {
  CategoryFormValues,
  TransactionCategory,
} from "../model/categories";
import { CategoryForm } from "./CategoryForm";

const CREATE_FORM_ID = "transaction-category-form";

export function TransactionCategoryDialog({
  open,
  categories,
  onClose,
  onCreated,
}: {
  open: boolean;
  categories?: readonly TransactionCategory[];
  onClose: () => void;
  onCreated?: (created: TransactionCategory) => void;
}) {
  const { t } = useI18n();
  const create = useCreateTransactionCategory();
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
      title={t("addTransactionCategory")}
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
            form="transaction-category-form"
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
