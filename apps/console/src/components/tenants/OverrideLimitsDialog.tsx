"use client";

import {
  Button,
  Dialog,
  DialogContent,
  DialogTitle,
  Input,
  Label,
} from "@manovaspace/ui";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { updateStaffTenantLimits } from "../../lib/api";
import { useI18n } from "../../lib/i18n";

interface OverrideLimitsDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  orgID: string;
  currentOverrides?: {
    seats?: number | null;
    active_items?: number | null;
    expenses_per_month?: number | null;
    storage_bytes?: number | null;
  } | null;
}

export function OverrideLimitsDialog({
  open,
  onOpenChange,
  orgID,
  currentOverrides,
}: OverrideLimitsDialogProps) {
  const { t, locale } = useI18n();
  const queryClient = useQueryClient();

  const [seats, setSeats] = useState(
    currentOverrides?.seats != null ? String(currentOverrides.seats) : "",
  );
  const [activeItems, setActiveItems] = useState(
    currentOverrides?.active_items != null
      ? String(currentOverrides.active_items)
      : "",
  );
  const [expensesPerMonth, setExpensesPerMonth] = useState(
    currentOverrides?.expenses_per_month != null
      ? String(currentOverrides.expenses_per_month)
      : "",
  );
  const [storageBytes, setStorageBytes] = useState(
    currentOverrides?.storage_bytes != null
      ? String(currentOverrides.storage_bytes)
      : "",
  );

  const [reason, setReason] = useState("");
  const [error, setError] = useState("");

  const parseLimit = (val: string): number | null => {
    const trimmed = val.trim();
    if (!trimmed) return null;
    const num = Number.parseInt(trimmed, 10);
    return Number.isNaN(num) || num < 0 ? null : num;
  };

  const mutation = useMutation({
    mutationFn: async () => {
      const trimmedReason = reason.trim();
      if (trimmedReason.length < 3) {
        throw new Error(
          locale === "fa"
            ? "دلیل تغییر الزامی است و باید حداقل ۳ نویسه باشد"
            : "Reason is required and must be at least 3 characters",
        );
      }

      const res = await updateStaffTenantLimits({
        path: { id: orgID },
        body: {
          limits: {
            seats: parseLimit(seats),
            active_items: parseLimit(activeItems),
            expenses_per_month: parseLimit(expensesPerMonth),
            storage_bytes: parseLimit(storageBytes),
          },
          reason: trimmedReason,
        },
      });
      if (res.error) {
        throw new Error(
          (res.error as { message?: string })?.message ||
            "Failed to update limits",
        );
      }
      return res.data;
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["staff", "tenant", orgID] });
      queryClient.invalidateQueries({ queryKey: ["staff", "tenants"] });
      onOpenChange(false);
      setReason("");
      setError("");
    },
    onError: (err: Error) => {
      setError(err.message);
    },
  });

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    setError("");
    mutation.mutate();
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-md">
        <DialogTitle className="text-lg font-bold text-foreground">
          {t("override_limits")}
        </DialogTitle>
        <p className="text-xs text-muted-foreground mt-1">
          برای حذف سقف اختصاصی و بازگشت به پیش‌فرض پلن، کادر مورد نظر را خالی
          بگذارید.
        </p>

        <form onSubmit={handleSubmit} className="flex flex-col gap-4 mt-3">
          {/* Seats */}
          <div className="flex flex-col gap-1.5">
            <Label className="text-xs font-semibold">{t("seats")}</Label>
            <Input
              type="number"
              min="0"
              placeholder={t("unlimited")}
              value={seats}
              onChange={(e) => setSeats(e.target.value)}
              className="h-9 text-xs"
            />
          </div>

          {/* Active Items */}
          <div className="flex flex-col gap-1.5">
            <Label className="text-xs font-semibold">{t("active_items")}</Label>
            <Input
              type="number"
              min="0"
              placeholder={t("unlimited")}
              value={activeItems}
              onChange={(e) => setActiveItems(e.target.value)}
              className="h-9 text-xs"
            />
          </div>

          {/* Expenses Per Month */}
          <div className="flex flex-col gap-1.5">
            <Label className="text-xs font-semibold">
              {t("expenses_per_month")}
            </Label>
            <Input
              type="number"
              min="0"
              placeholder={t("unlimited")}
              value={expensesPerMonth}
              onChange={(e) => setExpensesPerMonth(e.target.value)}
              className="h-9 text-xs"
            />
          </div>

          {/* Storage Bytes */}
          <div className="flex flex-col gap-1.5">
            <Label className="text-xs font-semibold">
              {t("storage_bytes")}
            </Label>
            <Input
              type="number"
              min="0"
              placeholder={t("unlimited")}
              value={storageBytes}
              onChange={(e) => setStorageBytes(e.target.value)}
              className="h-9 text-xs"
            />
          </div>

          {/* Mandatory Reason */}
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="limit-reason" className="text-xs font-semibold">
              {t("reason_label")} <span className="text-destructive">*</span>
            </Label>
            <textarea
              id="limit-reason"
              rows={3}
              value={reason}
              onChange={(e) => {
                setReason(e.target.value);
                setError("");
              }}
              placeholder={t("reason_placeholder")}
              className="w-full rounded-md border border-input bg-background p-2.5 text-xs text-foreground focus:outline-none focus:ring-1 focus:ring-ring"
            />
            {error && <span className="text-xs text-destructive">{error}</span>}
          </div>

          {/* Actions */}
          <div className="flex items-center justify-end gap-2 pt-2 border-t border-border">
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={() => onOpenChange(false)}
            >
              {t("cancel")}
            </Button>
            <Button
              type="submit"
              size="sm"
              disabled={mutation.isPending || reason.trim().length < 3}
            >
              {mutation.isPending ? "در حال ثبت..." : t("save_changes")}
            </Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
  );
}
