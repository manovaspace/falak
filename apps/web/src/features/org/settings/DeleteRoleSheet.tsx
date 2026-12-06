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
import { useState } from "react";
import ResponsiveSheet from "../../../components/Sheet";
import { useI18n } from "../../../lib/i18n";
import { systemRoleLabelKey } from "../../../lib/members";
import { useDeleteIamRole } from "../api/iam";
import { iamErrorKey } from "../model/iam";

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
  const [needsMove, setNeedsMove] = useState(false);
  const [moveTo, setMoveTo] = useState("");
  const [error, setError] = useState<string | null>(null);

  const confirmDelete = async () => {
    setError(null);
    if (needsMove && !moveTo) {
      setError(t("iamRoleMoveRequired"));
      return;
    }
    try {
      await deleteRole.mutateAsync({
        key: role.key,
        moveTo: needsMove ? moveTo : undefined,
      });
      onClose();
    } catch (cause) {
      if (!needsMove && apiErrorCode(cause) === "role_in_use") {
        setNeedsMove(true);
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
        {error && <FieldMessage appearance="callout">{error}</FieldMessage>}
      </div>
    </ResponsiveSheet>
  );
}
