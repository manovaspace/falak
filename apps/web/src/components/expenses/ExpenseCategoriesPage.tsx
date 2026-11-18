"use client";

import type { ExpenseCategory } from "@falak/core/api/generated";
import {
  Badge,
  Button,
  RowList,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@manovaspace/ui";
import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import {
  EXPENSE_CATEGORIES_QUERY_KEY,
  setExpenseCategoryActive,
  useExpenseCategoriesAdmin,
} from "../../lib/data/expense-categories";
import { type MessageKey, useI18n } from "../../lib/i18n";
import Icon from "../Icon";
import { ExpenseCategoryDialog } from "./ExpenseCategoryDialog";

export default function ExpenseCategoriesPage() {
  const { t, locale } = useI18n();
  const qc = useQueryClient();
  const { data: categories = [], isLoading } = useExpenseCategoriesAdmin();
  const [dialogOpen, setDialogOpen] = useState(false);
  const [editing, setEditing] = useState<ExpenseCategory | undefined>();
  const [actionError, setActionError] = useState<MessageKey | null>(null);

  async function toggleActive(cat: ExpenseCategory) {
    setActionError(null);
    try {
      await setExpenseCategoryActive(cat.id, !cat.is_active);
      await Promise.all([
        qc.invalidateQueries({ queryKey: EXPENSE_CATEGORIES_QUERY_KEY }),
        qc.invalidateQueries({
          queryKey: [...EXPENSE_CATEGORIES_QUERY_KEY, "all"],
        }),
      ]);
    } catch {
      setActionError("errorGeneric");
    }
  }

  return (
    <div className="mx-auto max-w-3xl space-y-4">
      <div className="flex items-center justify-end">
        <Button
          size="sm"
          onClick={() => {
            setEditing(undefined);
            setDialogOpen(true);
          }}
        >
          <Icon name="plus" className="size-4" />
          {t("addExpenseCategory")}
        </Button>
      </div>

      {actionError && (
        <p role="alert" className="text-sm font-medium text-destructive">
          {t(actionError)}
        </p>
      )}

      <RowList>
        <TableHeader>
          <TableHead>{t("name")}</TableHead>
          <TableHead>{t("status")}</TableHead>
          <TableHead />
        </TableHeader>
        {isLoading ? null : categories.length === 0 ? (
          <TableRow>
            <TableCell
              colSpan={3}
              className="py-8 text-center text-muted-foreground"
            >
              {t("expenseCategoriesEmpty")}
            </TableCell>
          </TableRow>
        ) : (
          categories.map((cat) => {
            const isActive = cat.is_active;
            return (
              <TableRow key={cat.id}>
                <TableCell className="font-medium">
                  {locale === "fa" ? cat.name_fa : cat.name_en}
                </TableCell>
                <TableCell>
                  <Badge
                    variant={isActive ? "default" : "secondary"}
                    className={
                      isActive
                        ? "border-status-success/20 bg-status-success/15 text-[11px] text-success-ink"
                        : "text-[11px]"
                    }
                  >
                    {isActive ? t("active") : t("inactive")}
                  </Badge>
                </TableCell>
                <TableCell className="text-end">
                  <div className="flex items-center justify-end gap-1">
                    <Button
                      variant="ghost"
                      size="sm"
                      aria-label={t("editExpenseCategory")}
                      onClick={() => {
                        setEditing(cat);
                        setDialogOpen(true);
                      }}
                    >
                      <Icon name="edit" className="size-4" />
                    </Button>
                    <Button
                      variant="ghost"
                      size="sm"
                      aria-label={
                        isActive
                          ? t("deactivateCategory")
                          : t("activateCategory")
                      }
                      onClick={() => toggleActive(cat)}
                    >
                      <Icon
                        name={isActive ? "eye-off" : "eye"}
                        className="size-4"
                      />
                    </Button>
                  </div>
                </TableCell>
              </TableRow>
            );
          })
        )}
      </RowList>

      <ExpenseCategoryDialog
        category={editing}
        open={dialogOpen}
        onClose={() => {
          setDialogOpen(false);
          setEditing(undefined);
        }}
      />
    </div>
  );
}
