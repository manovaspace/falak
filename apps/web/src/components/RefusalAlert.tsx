"use client";

import type { RoleAssignmentScope } from "@falak/core/api/generated";
import { Alert, AlertDescription, Button } from "@manovaspace/ui";
import { useState } from "react";
import { useI18n } from "../lib/i18n";
import {
  canRequestAccess,
  formatFixableBySentence,
  refusalReasonKey,
} from "../lib/refusal";
import { refusalFromError } from "../shared/errors";
import { RequestAccessDialog } from "./RequestAccessDialog";

export function RefusalAlert({
  error,
  reason: reasonProp,
  missingPermission: missingProp,
  fixableBy: fixableProp,
  scope,
}: {
  error?: unknown;
  reason?: string;
  missingPermission?: string;
  fixableBy?: readonly string[];
  scope?: RoleAssignmentScope;
}) {
  const { t } = useI18n();
  const [dialogOpen, setDialogOpen] = useState(false);

  const fromErr = error ? refusalFromError(error) : null;
  const reason = reasonProp ?? fromErr?.reason ?? "forbidden";
  const missingPermission = missingProp ?? fromErr?.missingPermission;
  const fixableBy = fixableProp ?? fromErr?.fixableBy;

  const reasonSentence = t(refusalReasonKey(reason));
  const fixableSentence = formatFixableBySentence(
    fixableBy,
    t,
    t("accessOrSeparator"),
  );
  const showRequestAction = canRequestAccess(reason, missingPermission);

  return (
    <>
      <Alert variant="destructive">
        <AlertDescription>
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div className="space-y-1">
              <p className="m-0 font-medium">{reasonSentence}</p>
              {fixableSentence && (
                <p className="m-0 text-xs opacity-90">{fixableSentence}</p>
              )}
            </div>
            {showRequestAction && missingPermission && (
              <Button
                type="button"
                variant="outline"
                size="touch"
                onClick={() => setDialogOpen(true)}
              >
                {t("accessRequestAction")}
              </Button>
            )}
          </div>
        </AlertDescription>
      </Alert>

      {missingPermission && (
        <RequestAccessDialog
          open={dialogOpen}
          permission={missingPermission}
          scope={scope}
          onClose={() => setDialogOpen(false)}
        />
      )}
    </>
  );
}
