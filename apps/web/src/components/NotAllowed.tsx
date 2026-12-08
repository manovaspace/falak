"use client";

import { Button } from "@manovaspace/ui";
import Link from "next/link";
import { useState } from "react";
import { useI18n } from "../lib/i18n";
import {
  canRequestAccess,
  formatFixableBySentence,
  refusalReasonKey,
} from "../lib/refusal";
import { GateScreen } from "./GateScreen";
import Icon from "./Icon";
import { RequestAccessDialog } from "./RequestAccessDialog";

/** Shared denial screen when the access manifest blocks a route. */
export function NotAllowed({
  reason,
  missingPermission,
  fixableBy,
}: {
  reason?: string;
  missingPermission?: string;
  fixableBy?: readonly string[];
} = {}) {
  const { t } = useI18n();
  const [requestOpen, setRequestOpen] = useState(false);

  const title = reason ? t(refusalReasonKey(reason)) : t("noAccess");
  const fixable = formatFixableBySentence(fixableBy, t, t("accessOrSeparator"));
  const description = fixable ?? t("noAccessHint");
  const showRequest = canRequestAccess(reason, missingPermission);

  return (
    <section
      role="alert"
      aria-labelledby="not-allowed-title"
      className="flex min-h-96 w-full flex-col justify-center"
    >
      <GateScreen
        icon={<Icon name="lock" className="size-7" />}
        titleId="not-allowed-title"
        title={title}
        description={description}
        actions={
          <div className="flex w-full flex-col gap-2">
            {showRequest && missingPermission && (
              <Button
                type="button"
                size="touch"
                className="w-full"
                onClick={() => setRequestOpen(true)}
              >
                {t("accessRequestAction")}
              </Button>
            )}
            <Button asChild variant="secondary" size="touch" className="w-full">
              <Link href="/">{t("returnHome")}</Link>
            </Button>
          </div>
        }
      />
      {missingPermission && (
        <RequestAccessDialog
          open={requestOpen}
          permission={missingPermission}
          onClose={() => setRequestOpen(false)}
        />
      )}
    </section>
  );
}

export default NotAllowed;
