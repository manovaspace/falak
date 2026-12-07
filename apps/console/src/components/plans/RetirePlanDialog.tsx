"use client";

import {
  Button,
  Dialog,
  DialogContent,
  DialogTitle,
  Label,
} from "@manovaspace/ui";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { retireStaffPlan, type StaffPlan } from "../../lib/api";
import { useI18n } from "../../lib/i18n";
import {
  staffReasonError,
  staffRequestError,
  staffWriteErrorKey,
} from "../../lib/staff-errors";

interface RetirePlanDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  plan: StaffPlan | null;
}

export function RetirePlanDialog({
  open,
  onOpenChange,
  plan,
}: RetirePlanDialogProps) {
  const { t, locale } = useI18n();
  const queryClient = useQueryClient();

  const [reason, setReason] = useState("");
  const [error, setError] = useState("");

  const mutation = useMutation({
    mutationFn: async () => {
      if (!plan) return;
      const trimmedReason = reason.trim();
      if (trimmedReason.length < 3) {
        throw staffReasonError();
      }
      const res = await retireStaffPlan({
        path: { key: plan.key },
        body: { reason: trimmedReason },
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
          {t("plan_retire_title")}
        </DialogTitle>

        <p className="mt-1 text-xs text-muted-foreground">
          {t("plan_retire_desc")}
        </p>

        {plan && (
          <div className="mt-2 rounded-md border border-border bg-muted/40 px-3 py-2 text-xs">
            <span className="font-bold text-foreground">
              {locale === "fa" ? plan.name_fa : plan.name_en}
            </span>{" "}
            <span className="font-mono text-muted-foreground">
              ({plan.key})
            </span>
          </div>
        )}

        <form onSubmit={handleSubmit} className="mt-3 flex flex-col gap-4">
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="retire-reason" className="text-xs font-semibold">
              {t("reason_label")} <span className="text-destructive">*</span>
            </Label>
            <textarea
              id="retire-reason"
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
              variant="destructive"
              size="sm"
              disabled={mutation.isPending || reason.trim().length < 3}
              className="min-h-11"
            >
              {mutation.isPending ? t("saving_ellipsis") : t("retire_plan")}
            </Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
  );
}
