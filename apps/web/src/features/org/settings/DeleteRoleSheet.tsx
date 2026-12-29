"use client";

import { apiErrorCode } from "@falak/core";
import type { IamRole } from "@falak/core/api/generated";
import {
  Button,
  FieldMessage,
  Label,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import { Textarea } from "@manovaspace/ui/experimental";
import { useMemo, useState } from "react";
import ResponsiveSheet from "../../../components/Sheet";
import { useI18n } from "../../../lib/i18n";
import { systemRoleLabelKey } from "../../../lib/members";
import { useDeleteIamRole, useIamPermissions } from "../api/iam";
import {
  groupPermissions,
  iamErrorKey,
  permissionsRequireAuditReason,
} from "../model/iam";

export function DeleteRoleSheet({
  role,
  replacementRoles,
  onClose,
}: {
  role: IamRole;
  replacementRoles: readonly IamRole[];
  onClose: () => void;
}) {
  const { t } = useI18n();
  const deleteRole = useDeleteIamRole();
  const catalog = useIamPermissions();
  const [needsMove, setNeedsMove] = useState(false);
  const [moveTo, setMoveTo] = useState("");
  const [reason, setReason] = useState("");
  const [serverRequiresReason, setServerRequiresReason] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const allPermissions = useMemo(
    () => groupPermissions(catalog.data ?? []).flatMap((g) => g.permissions),
    [catalog.data],
  );
  const moveTarget = useMemo(
    () => replacementRoles.find((candidate) => candidate.key === moveTo),
    [replacementRoles, moveTo],
  );
  const needsReason =
    serverRequiresReason ||
    permissionsRequireAuditReason(role.permissions, allPermissions) ||
    Boolean(
      needsMove &&
        moveTarget &&
        permissionsRequireAuditReason(moveTarget.permissions, allPermissions),
    );

  const confirmDelete = async () => {
    setError(null);
    if (needsMove && !moveTo) {
      setError(t("iamRoleMoveRequired"));
      return;
    }
    const trimmedReason = reason.trim();
    if (needsReason && !trimmedReason) {
      setError(t("iamRoleReasonRequired"));
      return;
    }
    try {
      await deleteRole.mutateAsync({
        key: role.key,
        moveTo: needsMove ? moveTo : undefined,
        reason: trimmedReason || undefined,
      });
      onClose();
    } catch (cause) {
      const code = apiErrorCode(cause);
      if (!needsMove && code === "role_in_use") {
        setNeedsMove(true);
        return;
      }
      if (code === "reason_required") {
        setServerRequiresReason(true);
        setError(t("iamRoleReasonRequired"));
        return;
      }
      setError(t(iamErrorKey(cause)));
    }
  };

  return (
    <ResponsiveSheet
      variant="bottom"
      title={t("iamRoleDeleteTitle")}
      subtitle={role.name}
      onClose={onClose}
      footer={
        <>
          <Button
            type="button"
            variant="secondary"
            size="touch"
            className="flex-1"
            onClick={onClose}
          >
            {t("cancel")}
          </Button>
          <Button
            type="button"
            variant="destructive"
            size="touch"
            className="flex-2"
            disabled={deleteRole.isPending}
            onClick={() => void confirmDelete()}
          >
            {needsMove ? t("iamRoleMoveAndDelete") : t("iamRoleDelete")}
          </Button>
        </>
      }
    >
      <div className="grid gap-4">
        <p className="m-0 text-sm text-foreground">
          {needsMove ? t("iamRoleInUseMoveHint") : t("iamRoleDeleteBody")}
        </p>
        {needsMove && (
          <div className="grid gap-1.5">
            <Label htmlFor="iam-role-move-to">{t("iamRoleMoveTo")}</Label>
            <Select
              value={moveTo || undefined}
              onValueChange={(next: string) => {
                setMoveTo(next);
                setError(null);
              }}
            >
              <SelectTrigger
                id="iam-role-move-to"
                size="touch"
                className="w-full"
              >
                <SelectValue placeholder={t("iamRoleMoveToPlaceholder")} />
              </SelectTrigger>
              <SelectContent>
                {replacementRoles.map((candidate) => {
                  const labelKey = systemRoleLabelKey(candidate.key);
                  return (
                    <SelectItem key={candidate.key} value={candidate.key}>
                      {labelKey ? t(labelKey) : candidate.name}
                    </SelectItem>
                  );
                })}
              </SelectContent>
            </Select>
          </div>
        )}
        {needsReason && (
          <div className="grid gap-1.5">
            <Label htmlFor="iam-role-delete-reason">{t("iamRoleReason")}</Label>
            <Textarea
              id="iam-role-delete-reason"
              value={reason}
              maxLength={500}
              rows={3}
              placeholder={t("iamRoleReasonPlaceholder")}
              onChange={(event) => {
                setReason(event.target.value);
                setError(null);
              }}
            />
            <p className="m-0 text-xs text-muted-foreground">
              {t("iamRoleReasonHint")}
            </p>
          </div>
        )}
        {error && <FieldMessage appearance="callout">{error}</FieldMessage>}
      </div>
    </ResponsiveSheet>
  );
}
