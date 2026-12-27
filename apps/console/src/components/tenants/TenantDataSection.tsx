"use client";

import {
  Alert,
  AlertDescription,
  Badge,
  Button,
  Card,
  CardContent,
  Input,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { useI18n } from "../../lib/i18n";
import {
  getStaffTenantDataStatus,
  resetAndSeedStaffTenantData,
  resetStaffTenantData,
  seedStaffTenantData,
  type TenantDataResult,
} from "../../lib/tenant-data";

interface TenantDataSectionProps {
  orgID: string;
}

export function TenantDataSection({ orgID }: TenantDataSectionProps) {
  const { t, localizeDigits } = useI18n();
  const queryClient = useQueryClient();

  const [profile, setProfile] = useState("restaurant");
  const [offsetDays, setOffsetDays] = useState("0");
  const [primarySiteName, setPrimarySiteName] = useState("");
  const [secondarySiteName, setSecondarySiteName] = useState("");
  const [reason, setReason] = useState("");
  const [confirm, setConfirm] = useState("");
  const [stepUpToken, setStepUpToken] = useState("");
  const [lastResult, setLastResult] = useState<TenantDataResult | null>(null);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  const { data: status } = useQuery({
    queryKey: ["staff", "tenant", orgID, "data-status"],
    queryFn: () => getStaffTenantDataStatus(orgID),
  });

  const payload = () => ({
    confirm: confirm.trim(),
    reason: reason.trim(),
    offset_days: Number.parseInt(offsetDays, 10) || 0,
    profile,
    primary_site_name: primarySiteName.trim() || undefined,
    secondary_site_name: secondarySiteName.trim() || undefined,
    stepUpToken: stepUpToken.trim() || undefined,
  });

  const runMutation = useMutation({
    mutationFn: async (kind: "reset" | "seed" | "reset-and-seed") => {
      setErrorMsg(null);
      if (kind === "reset") return resetStaffTenantData(orgID, payload());
      if (kind === "seed") return seedStaffTenantData(orgID, payload());
      return resetAndSeedStaffTenantData(orgID, payload());
    },
    onSuccess: (res) => {
      setLastResult(res);
      setConfirm("");
      void queryClient.invalidateQueries({
        queryKey: ["staff", "tenant", orgID],
      });
    },
    onError: (err: Error) => {
      setErrorMsg(err.message || t("staff_write_failed"));
    },
  });

  const canConfirmReset = confirm.trim() === "RESET";

  return (
    <Card className="border-border bg-card">
      <CardContent className="flex flex-col gap-4 p-6">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div>
            <h2 className="text-base font-bold text-foreground">
              {t("tenant_data_title")}
            </h2>
            <p className="mt-1 text-xs text-muted-foreground">
              {t("tenant_data_desc")}
            </p>
          </div>
          {status && (
            <div className="flex flex-wrap items-center gap-2">
              <Badge variant="outline">
                {t("tenant_data_env_label")} {status.environment || "dev"}
              </Badge>
              {status.requires_step_up && (
                <Badge variant={status.has_mfa ? "success" : "danger"}>
                  {status.has_mfa
                    ? t("tenant_data_mfa_ok")
                    : t("tenant_data_mfa_required")}
                </Badge>
              )}
            </div>
          )}
        </div>

        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <div className="flex flex-col gap-1.5">
            <label
              htmlFor="console-td-profile"
              className="text-xs font-medium text-foreground"
            >
              {t("tenant_data_profile")}
            </label>
            <Select value={profile} onValueChange={setProfile}>
              <SelectTrigger id="console-td-profile" className="min-h-11">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="restaurant">
                  {t("tenant_data_profile_restaurant")}
                </SelectItem>
                <SelectItem value="generic">
                  {t("tenant_data_profile_generic")}
                </SelectItem>
              </SelectContent>
            </Select>
          </div>

          <div className="flex flex-col gap-1.5">
            <label
              htmlFor="console-td-offset"
              className="text-xs font-medium text-foreground"
            >
              {t("tenant_data_offset_days")}
            </label>
            <Input
              id="console-td-offset"
              type="number"
              className="min-h-11"
              value={offsetDays}
              onChange={(e) => setOffsetDays(e.target.value)}
            />
          </div>

          <div className="flex flex-col gap-1.5">
            <label
              htmlFor="console-td-primary"
              className="text-xs font-medium text-foreground"
            >
              {t("tenant_data_primary_site")}
            </label>
            <Input
              id="console-td-primary"
              className="min-h-11"
              value={primarySiteName}
              onChange={(e) => setPrimarySiteName(e.target.value)}
            />
          </div>

          <div className="flex flex-col gap-1.5">
            <label
              htmlFor="console-td-secondary"
              className="text-xs font-medium text-foreground"
            >
              {t("tenant_data_secondary_site")}
            </label>
            <Input
              id="console-td-secondary"
              className="min-h-11"
              value={secondarySiteName}
              onChange={(e) => setSecondarySiteName(e.target.value)}
            />
          </div>

          <div className="flex flex-col gap-1.5">
            <label
              htmlFor="console-td-reason"
              className="text-xs font-medium text-foreground"
            >
              {t("tenant_data_reason")}
            </label>
            <Input
              id="console-td-reason"
              className="min-h-11"
              value={reason}
              onChange={(e) => setReason(e.target.value)}
            />
          </div>

          <div className="flex flex-col gap-1.5">
            <label
              htmlFor="console-td-confirm"
              className="text-xs font-medium text-foreground"
            >
              {t("tenant_data_confirm")}
            </label>
            <Input
              id="console-td-confirm"
              className="min-h-11"
              placeholder="RESET"
              value={confirm}
              onChange={(e) => setConfirm(e.target.value)}
            />
          </div>
        </div>

        {status?.requires_step_up && !status.has_mfa && (
          <div className="flex flex-col gap-1.5">
            <label
              htmlFor="console-td-stepup"
              className="text-xs font-medium text-foreground"
            >
              {t("tenant_data_stepup_token")}
            </label>
            <Input
              id="console-td-stepup"
              className="min-h-11"
              value={stepUpToken}
              onChange={(e) => setStepUpToken(e.target.value)}
            />
          </div>
        )}

        {errorMsg && (
          <Alert variant="destructive">
            <AlertDescription>{errorMsg}</AlertDescription>
          </Alert>
        )}

        {lastResult && (
          <Alert variant="success">
            <AlertDescription>
              {t("tenant_data_success")} ({lastResult.action}
              {lastResult.anchor_date
                ? ` · ${localizeDigits(lastResult.anchor_date)}`
                : ""}
              )
            </AlertDescription>
          </Alert>
        )}

        <div className="flex flex-wrap gap-3 pt-2">
          <Button
            variant="outline"
            className="min-h-11"
            disabled={runMutation.isPending}
            onClick={() => runMutation.mutate("seed")}
          >
            {t("tenant_data_seed_btn")}
          </Button>
          <Button
            variant="destructive"
            className="min-h-11"
            disabled={runMutation.isPending || !canConfirmReset}
            onClick={() => runMutation.mutate("reset")}
          >
            {t("tenant_data_reset_btn")}
          </Button>
          <Button
            variant="destructive"
            className="min-h-11"
            disabled={runMutation.isPending || !canConfirmReset}
            onClick={() => runMutation.mutate("reset-and-seed")}
          >
            {t("tenant_data_reset_seed_btn")}
          </Button>
        </div>
      </CardContent>
    </Card>
  );
}
