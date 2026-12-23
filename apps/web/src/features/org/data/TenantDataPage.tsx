"use client";

import {
  Alert,
  AlertDescription,
  Badge,
  Button,
  Card,
  CardContent,
  DataValue,
  Input,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
  Spinner,
} from "@manovaspace/ui";
import { useState } from "react";
import { InlineLoadError } from "../../../components/InlineLoadError";
import { usePermissions } from "../../../lib/auth";
import { useI18n } from "../../../lib/i18n";
import { useShellTitle } from "../../../lib/shell-title";
import {
  type TenantDataResult,
  useTenantDataAction,
  useTenantDataStatus,
} from "../api/tenant-data";

export default function TenantDataPage() {
  const { t } = useI18n();
  useShellTitle(t("sectionTenantData"));
  const permissions = usePermissions();

  const [profile, setProfile] = useState("restaurant");
  const [offsetDays, setOffsetDays] = useState("0");
  const [primarySiteName, setPrimarySiteName] = useState("");
  const [secondarySiteName, setSecondarySiteName] = useState("");
  const [confirm, setConfirm] = useState("");
  const [lastResult, setLastResult] = useState<TenantDataResult | null>(null);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  const canManage = permissions.has("system.tenant_data.manage");
  const {
    data: status,
    isLoading,
    isError,
    refetch,
  } = useTenantDataStatus(canManage);

  const runMutation = useTenantDataAction(
    (res) => {
      setLastResult(res);
      setConfirm("");
    },
    (err) => {
      setErrorMsg(err.message);
    },
  );

  const run = (kind: "reset" | "seed" | "reset-and-seed") => {
    setErrorMsg(null);
    runMutation.mutate({
      kind,
      confirm: confirm.trim(),
      offset_days: Number.parseInt(offsetDays, 10) || 0,
      profile,
      primary_site_name: primarySiteName.trim() || undefined,
      secondary_site_name: secondarySiteName.trim() || undefined,
    });
  };

  if (!canManage) {
    return (
      <Card>
        <CardContent>
          <p className="text-sm text-muted-foreground">
            {t("tenantDataForbidden")}
          </p>
        </CardContent>
      </Card>
    );
  }

  if (isLoading) {
    return (
      <div className="flex items-center justify-center p-12">
        <Spinner />
      </div>
    );
  }

  if (isError || !status) {
    return (
      <div className="mx-auto flex w-full max-w-3xl flex-col gap-6 p-4 sm:p-6">
        <InlineLoadError
          message={t("catalogLoadFailed")}
          onRetry={() => void refetch()}
        />
      </div>
    );
  }

  const allowed = status.allowed_in_env;
  const canConfirmReset = confirm.trim() === "RESET";

  return (
    <div className="mx-auto flex w-full max-w-3xl flex-col gap-6 p-4 sm:p-6">
      <Card>
        <CardContent className="flex flex-col gap-5">
          <div className="flex flex-wrap items-start justify-between gap-2">
            <div>
              <h1 className="text-lg font-bold text-foreground">
                {t("tenantDataTitle")}
              </h1>
              <p className="mt-1 text-sm text-muted-foreground">
                {t("tenantDataDesc")}
              </p>
            </div>
            {status && (
              <Badge variant="outline">
                {t("tenantDataEnvLabel")} {status.environment || "dev"}
              </Badge>
            )}
          </div>

          {!allowed ? (
            <Alert variant="destructive">
              <AlertDescription>{t("tenantDataProdBlocked")}</AlertDescription>
            </Alert>
          ) : (
            <>
              <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <div className="flex flex-col gap-1.5">
                  <label
                    htmlFor="web-td-profile"
                    className="text-xs font-medium text-foreground"
                  >
                    {t("tenantDataProfile")}
                  </label>
                  <Select value={profile} onValueChange={setProfile}>
                    <SelectTrigger id="web-td-profile">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="restaurant">
                        {t("tenantDataProfileRestaurant")}
                      </SelectItem>
                      <SelectItem value="generic">
                        {t("tenantDataProfileGeneric")}
                      </SelectItem>
                    </SelectContent>
                  </Select>
                </div>

                <div className="flex flex-col gap-1.5">
                  <label
                    htmlFor="web-td-offset"
                    className="text-xs font-medium text-foreground"
                  >
                    {t("tenantDataOffsetDays")}
                  </label>
                  <Input
                    id="web-td-offset"
                    type="number"
                    value={offsetDays}
                    onChange={(e) => setOffsetDays(e.target.value)}
                  />
                </div>

                <div className="flex flex-col gap-1.5">
                  <label
                    htmlFor="web-td-primary"
                    className="text-xs font-medium text-foreground"
                  >
                    {t("tenantDataPrimarySite")}
                  </label>
                  <Input
                    id="web-td-primary"
                    value={primarySiteName}
                    onChange={(e) => setPrimarySiteName(e.target.value)}
                  />
                </div>

                <div className="flex flex-col gap-1.5">
                  <label
                    htmlFor="web-td-secondary"
                    className="text-xs font-medium text-foreground"
                  >
                    {t("tenantDataSecondarySite")}
                  </label>
                  <Input
                    id="web-td-secondary"
                    value={secondarySiteName}
                    onChange={(e) => setSecondarySiteName(e.target.value)}
                  />
                </div>
              </div>

              <div className="flex flex-col gap-1.5">
                <label
                  htmlFor="web-td-confirm"
                  className="text-xs font-medium text-foreground"
                >
                  {t("tenantDataConfirm")}
                </label>
                <Input
                  id="web-td-confirm"
                  placeholder="RESET"
                  value={confirm}
                  onChange={(e) => setConfirm(e.target.value)}
                />
              </div>

              {errorMsg && (
                <Alert variant="destructive">
                  <AlertDescription>{errorMsg}</AlertDescription>
                </Alert>
              )}

              {lastResult && (
                <Alert>
                  <AlertDescription>
                    {t("tenantDataSuccess")} ({lastResult.action}
                    {lastResult.anchor_date && (
                      <>
                        {" · "}
                        <DataValue value={lastResult.anchor_date} />
                      </>
                    )}
                    )
                  </AlertDescription>
                </Alert>
              )}

              <div className="flex flex-wrap gap-3 pt-2">
                <Button
                  variant="outline"
                  disabled={runMutation.isPending}
                  onClick={() => run("seed")}
                >
                  {t("tenantDataSeedBtn")}
                </Button>
                <Button
                  variant="destructive"
                  disabled={runMutation.isPending || !canConfirmReset}
                  onClick={() => run("reset")}
                >
                  {t("tenantDataResetBtn")}
                </Button>
                <Button
                  variant="destructive"
                  disabled={runMutation.isPending || !canConfirmReset}
                  onClick={() => run("reset-and-seed")}
                >
                  {t("tenantDataResetSeedBtn")}
                </Button>
              </div>
            </>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
