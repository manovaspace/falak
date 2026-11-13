"use client";

import type { ReceiptCategory } from "@falak/core/api/generated";
import { updateReceiptCategory } from "@falak/core/api/generated";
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
  RECEIPT_CATEGORIES_QUERY_KEY,
  useReceiptCategoriesAdmin,
} from "../../lib/data/receipt-categories";
import { type MessageKey, useI18n } from "../../lib/i18n";
import Icon from "../Icon";
import { ReceiptCategoryDialog } from "./ReceiptCategoryDialog";

export default function ReceiptCategoriesPage() {
  const { t, locale } = useI18n();
  const qc = useQueryClient();
  const { data: categories = [], isLoading } = useReceiptCategoriesAdmin();
  const [dialogOpen, setDialogOpen] = useState(false);
  const [editing, setEditing] = useState<ReceiptCategory | undefined>();
  const [actionError, setActionError] = useState<MessageKey | null>(null);

  async function toggleActive(cat: ReceiptCategory) {
    setActionError(null);
    try {
      await updateReceiptCategory({
        path: { id: cat.id },
        body: { is_active: !cat.is_active },
        throwOnError: true,
      });
      await Promise.all([
        qc.invalidateQueries({ queryKey: RECEIPT_CATEGORIES_QUERY_KEY }),
        qc.invalidateQueries({
          queryKey: [...RECEIPT_CATEGORIES_QUERY_KEY, "all"],
        }),
      ]);
    } catch {
      setActionError("errorGeneric");
    }
  }

  return (
    <div className="mx-auto max-w-3xl space-y-4">
      <div className="flex items-center justify-between">
        <h2 className="text-lg font-semibold text-foreground">
          {t("receiptCategories")}
        </h2>
        <Button
          size="sm"
          onClick={() => {
            setEditing(undefined);
            setDialogOpen(true);
          }}
        >
          <Icon name="plus" className="size-4" />
          {t("addReceiptCategory")}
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
              {t("receiptCategoriesEmpty")}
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
                      aria-label={t("editReceiptCategory")}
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

      <ReceiptCategoryDialog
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
