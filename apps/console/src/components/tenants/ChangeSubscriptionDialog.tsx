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
  type StaffTenantModule,
  type StaffUpdateSubscriptionRequest,
  updateStaffTenantSubscription,
} from "../../lib/api";
import { useI18n } from "../../lib/i18n";
import {
  staffReasonError,
  staffRequestError,
  staffWriteErrorKey,
} from "../../lib/staff-errors";

interface ChangeSubscriptionDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  orgID: string;
  currentPlanKey: string;
  currentStatus: string;
  currentEndsAt?: string | null;
  availablePlans: Array<{
    key: string;
    name_fa: string;
    name_en: string;
    modules?: string[];
    active?: boolean;
  }>;
  currentModules?: StaffTenantModule[];
}

export function modulesDisabledOnPlanChange(
  currentModules: Array<{ key: string; state: string }>,
  targetPlanModules: string[],
): string[] {
  const allowed = new Set(targetPlanModules);
  return currentModules
    .filter((m) => m.state === "enabled" && !allowed.has(m.key))
    .map((m) => m.key);
}

export function ChangeSubscriptionDialog({
  open,
  onOpenChange,
  orgID,
  currentPlanKey,
  currentStatus,
  currentEndsAt,
  availablePlans,
  currentModules = [],
}: ChangeSubscriptionDialogProps) {
  const { t, locale } = useI18n();
  const queryClient = useQueryClient();

  const [planKey, setPlanKey] = useState(currentPlanKey);
  const [status, setStatus] = useState(currentStatus);
  const [endsAt, setEndsAt] = useState(
    currentEndsAt ? currentEndsAt.split("T")[0] : "",
  );
  const [reason, setReason] = useState("");
  const [error, setError] = useState("");

  const selectedPlan = availablePlans.find((p) => p.key === planKey);
  const disabledModules =
    planKey !== currentPlanKey && selectedPlan?.modules
      ? modulesDisabledOnPlanChange(currentModules, selectedPlan.modules)
      : [];
  const selectablePlans = availablePlans.filter(
    (p) => p.active !== false || p.key === currentPlanKey,
  );

  const mutation = useMutation({
    mutationFn: async () => {
      const trimmedReason = reason.trim();
      if (trimmedReason.length < 3) {
        throw staffReasonError();
      }

      const res = await updateStaffTenantSubscription({
        path: { id: orgID },
        body: {
          plan_key: planKey,
          // The select offers only the three subscription statuses the spec lists.
          status: status as StaffUpdateSubscriptionRequest["status"],
          ends_at: endsAt ? new Date(endsAt).toISOString() : null,
          reason: trimmedReason,
        },
      });
      if (res.error) {
        throw staffRequestError(res);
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
          {t("change_subscription")}
        </DialogTitle>

        <form onSubmit={handleSubmit} className="flex flex-col gap-4 mt-2">
          {/* Plan Selector */}
          <div className="flex flex-col gap-1.5">
            <Label className="text-xs font-semibold">
              {t("subscription_plan")}
            </Label>
            <select
              value={planKey}
              onChange={(e) => setPlanKey(e.target.value)}
              className="h-9 w-full rounded-md border border-input bg-background px-3 text-sm focus:outline-none focus:ring-1 focus:ring-ring"
            >
              {selectablePlans.map((p) => (
                <option key={p.key} value={p.key}>
                  {locale === "fa" ? p.name_fa : p.name_en} ({p.key})
                </option>
              ))}
            </select>
          </div>

          {disabledModules.length > 0 && (
            <div
              role="alert"
              className="flex flex-col gap-1.5 rounded-md border border-destructive/40 bg-destructive/10 p-3 text-xs"
            >
              <span className="font-semibold text-destructive">
                {t("downgrade_warning_title")}
              </span>
              <span className="text-muted-foreground">
                {t("downgrade_warning_desc")}
              </span>
              <ul className="list-disc ps-4 font-mono text-destructive">
                {disabledModules.map((modKey) => {
                  const mod = currentModules.find((m) => m.key === modKey);
                  return (
                    <li key={modKey}>
                      {mod
                        ? locale === "fa"
                          ? mod.name_fa
                          : mod.name_en
                        : modKey}{" "}
                      ({modKey})
                    </li>
                  );
                })}
              </ul>
            </div>
          )}

          {/* Status Selector */}
          <div className="flex flex-col gap-1.5">
            <Label className="text-xs font-semibold">{t("status_label")}</Label>
            <select
              value={status}
              onChange={(e) => setStatus(e.target.value)}
              className="h-9 w-full rounded-md border border-input bg-background px-3 text-sm focus:outline-none focus:ring-1 focus:ring-ring"
            >
              <option value="active">{t("status_active")}</option>
              <option value="trial">{t("status_trial")}</option>
              <option value="suspended">{t("status_suspended")}</option>
            </select>
          </div>

          {/* Ends At (Expiration) */}
          <div className="flex flex-col gap-1.5">
            <Label className="text-xs font-semibold">
              {t("ends_at_optional")}
            </Label>
            <Input
              type="date"
              value={endsAt}
              onChange={(e) => setEndsAt(e.target.value)}
              className="h-9 text-xs"
            />
          </div>

          {/* Mandatory Reason */}
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="sub-reason" className="text-xs font-semibold">
              {t("reason_label")} <span className="text-destructive">*</span>
            </Label>
            <textarea
              id="sub-reason"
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
              {mutation.isPending ? t("saving_ellipsis") : t("save_changes")}
            </Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
  );
}
