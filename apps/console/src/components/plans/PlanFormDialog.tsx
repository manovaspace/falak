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
import {
  createStaffPlan,
  type StaffPlan,
  updateStaffPlan,
} from "../../lib/api";
import { useI18n } from "../../lib/i18n";
import {
  staffReasonError,
  staffRequestError,
  staffWriteErrorKey,
} from "../../lib/staff-errors";

const ALL_MODULES = ["inventory", "finance", "people"] as const;
type PlanModule = (typeof ALL_MODULES)[number];
const PLAN_KEY_RE = /^[a-z0-9][a-z0-9-]{1,39}$/;

export function parseNullableLimit(raw: string): number | null {
  const trimmed = raw.trim();
  if (trimmed === "") return null;
  const parsed = Number(trimmed);
  if (!Number.isInteger(parsed) || parsed < 0) return Number.NaN;
  return parsed;
}

export function canSubmitPlanForm(input: {
  isEdit: boolean;
  key: string;
  nameFa: string;
  nameEn: string;
  reason: string;
  limits: {
    seats: string;
    activeItems: string;
    expensesPerMonth: string;
    storageBytes: string;
  };
}): boolean {
  if (!input.isEdit && !PLAN_KEY_RE.test(input.key.trim())) return false;
  if (input.nameFa.trim() === "" || input.nameEn.trim() === "") return false;
  if (input.reason.trim().length < 3) return false;
  const parsed = [
    parseNullableLimit(input.limits.seats),
    parseNullableLimit(input.limits.activeItems),
    parseNullableLimit(input.limits.expensesPerMonth),
    parseNullableLimit(input.limits.storageBytes),
  ];
  return parsed.every((v) => v === null || !Number.isNaN(v));
}

interface PlanFormDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  plan?: StaffPlan | null;
}

export function PlanFormDialog({
  open,
  onOpenChange,
  plan,
}: PlanFormDialogProps) {
  const { t } = useI18n();
  const queryClient = useQueryClient();
  const isEdit = Boolean(plan);

  const [key, setKey] = useState(plan?.key ?? "");
  const [nameFa, setNameFa] = useState(plan?.name_fa ?? "");
  const [nameEn, setNameEn] = useState(plan?.name_en ?? "");
  const [modules, setModules] = useState<PlanModule[]>(
    (plan?.modules as PlanModule[] | undefined) ?? [],
  );
  const [seats, setSeats] = useState(
    plan?.limits?.seats != null ? String(plan.limits.seats) : "",
  );
  const [activeItems, setActiveItems] = useState(
    plan?.limits?.active_items != null ? String(plan.limits.active_items) : "",
  );
  const [expensesPerMonth, setExpensesPerMonth] = useState(
    plan?.limits?.expenses_per_month != null
      ? String(plan.limits.expenses_per_month)
      : "",
  );
  const [storageBytes, setStorageBytes] = useState(
    plan?.limits?.storage_bytes != null
      ? String(plan.limits.storage_bytes)
      : "",
  );
  const [reason, setReason] = useState("");
  const [error, setError] = useState("");

  const canSubmit = canSubmitPlanForm({
    isEdit,
    key,
    nameFa,
    nameEn,
    reason,
    limits: { seats, activeItems, expensesPerMonth, storageBytes },
  });

  const toggleModule = (mod: PlanModule) => {
    setModules((prev) =>
      prev.includes(mod) ? prev.filter((m) => m !== mod) : [...prev, mod],
    );
  };

  const mutation = useMutation({
    mutationFn: async () => {
      const trimmedReason = reason.trim();
      if (trimmedReason.length < 3) {
        throw staffReasonError();
      }
      const limits = {
        seats: parseNullableLimit(seats),
        active_items: parseNullableLimit(activeItems),
        expenses_per_month: parseNullableLimit(expensesPerMonth),
        storage_bytes: parseNullableLimit(storageBytes),
      };

      const res = plan
        ? await updateStaffPlan({
            path: { key: plan.key },
            body: {
              name_fa: nameFa.trim(),
              name_en: nameEn.trim(),
              modules,
              limits,
              reason: trimmedReason,
            },
          })
        : await createStaffPlan({
            body: {
              key: key.trim().toLowerCase(),
              name_fa: nameFa.trim(),
              name_en: nameEn.trim(),
              modules,
              limits,
              reason: trimmedReason,
            },
          });

      if (res.error) {
        throw staffRequestError(res);
      }
      return res.data;
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["staff", "plans"] });
      queryClient.invalidateQueries({ queryKey: ["staff", "audit"] });
      onOpenChange(false);
      setReason("");
      setError("");
    },
    onError: (err: unknown) => {
      setError(t(staffWriteErrorKey(err)));
    },
  });

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    setError("");
    mutation.mutate();
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[90dvh] overflow-y-auto p-5 sm:max-w-md">
        <DialogTitle className="text-lg font-bold text-foreground">
          {isEdit ? t("edit_plan") : t("create_plan")}
        </DialogTitle>

        <form onSubmit={handleSubmit} className="mt-3 flex flex-col gap-4">
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="plan-key" className="text-xs font-semibold">
              {t("plan_key_label")}
            </Label>
            <Input
              id="plan-key"
              dir="ltr"
              value={key}
              disabled={isEdit}
              onChange={(e) => setKey(e.target.value)}
              placeholder={t("plan_key_placeholder")}
              className="min-h-11 font-mono text-sm"
            />
            {!isEdit && (
              <span className="text-[11px] text-muted-foreground">
                {t("plan_key_hint")}
              </span>
            )}
          </div>

          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <div className="flex flex-col gap-1.5">
              <Label htmlFor="plan-name-fa" className="text-xs font-semibold">
                {t("plan_name_fa_label")}
              </Label>
              <Input
                id="plan-name-fa"
                value={nameFa}
                onChange={(e) => setNameFa(e.target.value)}
                className="min-h-11 text-sm"
              />
            </div>
            <div className="flex flex-col gap-1.5">
              <Label htmlFor="plan-name-en" className="text-xs font-semibold">
                {t("plan_name_en_label")}
              </Label>
              <Input
                id="plan-name-en"
                dir="ltr"
                value={nameEn}
                onChange={(e) => setNameEn(e.target.value)}
                className="min-h-11 text-sm"
              />
            </div>
          </div>

          <div className="flex flex-col gap-2">
            <span className="text-xs font-semibold text-foreground">
              {t("plans_modules_label")}
            </span>
            <div className="flex flex-wrap gap-2">
              {ALL_MODULES.map((mod) => {
                const checked = modules.includes(mod);
                return (
                  <button
                    key={mod}
                    type="button"
                    onClick={() => toggleModule(mod)}
                    aria-pressed={checked}
                    className={`min-h-11 rounded-md border px-3 text-xs font-medium transition-colors ${
                      checked
                        ? "border-primary bg-primary/10 text-primary"
                        : "border-border bg-background text-muted-foreground hover:text-foreground"
                    }`}
                  >
                    {mod === "inventory"
                      ? t("module_inventory")
                      : mod === "finance"
                        ? t("module_finance")
                        : t("module_people")}
                  </button>
                );
              })}
            </div>
          </div>

          <div className="grid grid-cols-2 gap-3">
            <div className="flex flex-col gap-1.5">
              <Label htmlFor="plan-seats" className="text-xs font-semibold">
                {t("seats")}
              </Label>
              <Input
                id="plan-seats"
                dir="ltr"
                type="number"
                min={0}
                value={seats}
                onChange={(e) => setSeats(e.target.value)}
                placeholder={t("unlimited")}
                className="min-h-11 text-xs"
              />
            </div>
            <div className="flex flex-col gap-1.5">
              <Label htmlFor="plan-items" className="text-xs font-semibold">
                {t("active_items")}
              </Label>
              <Input
                id="plan-items"
                dir="ltr"
                type="number"
                min={0}
                value={activeItems}
                onChange={(e) => setActiveItems(e.target.value)}
                placeholder={t("unlimited")}
                className="min-h-11 text-xs"
              />
            </div>
            <div className="flex flex-col gap-1.5">
              <Label htmlFor="plan-expenses" className="text-xs font-semibold">
                {t("expenses_per_month")}
              </Label>
              <Input
                id="plan-expenses"
                dir="ltr"
                type="number"
                min={0}
                value={expensesPerMonth}
                onChange={(e) => setExpensesPerMonth(e.target.value)}
                placeholder={t("unlimited")}
                className="min-h-11 text-xs"
              />
            </div>
            <div className="flex flex-col gap-1.5">
              <Label htmlFor="plan-storage" className="text-xs font-semibold">
                {t("storage_bytes")}
              </Label>
              <Input
                id="plan-storage"
                dir="ltr"
                type="number"
                min={0}
                value={storageBytes}
                onChange={(e) => setStorageBytes(e.target.value)}
                placeholder={t("unlimited")}
                className="min-h-11 text-xs"
              />
            </div>
          </div>

          <div className="flex flex-col gap-1.5">
            <Label htmlFor="plan-reason" className="text-xs font-semibold">
              {t("reason_label")} <span className="text-destructive">*</span>
            </Label>
            <textarea
              id="plan-reason"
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

          <div className="flex items-center justify-end gap-2 border-t border-border pt-2">
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={() => onOpenChange(false)}
              className="min-h-11"
            >
              {t("cancel")}
            </Button>
            <Button
              type="submit"
              size="sm"
              disabled={mutation.isPending || !canSubmit}
              className="min-h-11"
            >
              {mutation.isPending ? t("saving_ellipsis") : t("save_changes")}
            </Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
  );
}
