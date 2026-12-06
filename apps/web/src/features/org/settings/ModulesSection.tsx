"use client";

import {
  Badge,
  Button,
  ConfirmDialog,
  Row,
  RowList,
  Skeleton,
} from "@manovaspace/ui";
import { Switch } from "@manovaspace/ui/experimental";
import { type ReactNode, useState } from "react";
import { InlineLoadError } from "../../../components/InlineLoadError";
import { usePermissions } from "../../../lib/auth";
import { type MessageKey, useI18n } from "../../../lib/i18n";
import { apiErrorMessageKey } from "../../../shared/errors";
import {
  useModuleLauncher,
  useRequestModule,
  useSetModuleEnabled,
} from "../api/modules";
import type { ModuleEntry } from "../model/modules";

const STATE_LABEL_KEY = {
  enabled: "moduleStateEnabled",
  available: "moduleStateAvailable",
  not_in_plan: "moduleStateNotInPlan",
} as const satisfies Record<ModuleEntry["state"], MessageKey>;

export type ModuleRowProps = {
  module: ModuleEntry;
  /** True when the caller holds settings.modules.manage. */
  canManage: boolean;
  /** A switch or request for this module is in flight. */
  pending: boolean;
  onSetEnabled: (enabled: boolean) => void;
  onRequest: () => void;
};

/**
 * One module on the plan page: its name, its state and the one action the
 * state allows. An in-plan module gets a switch (turning it off asks first);
 * a module outside the plan gets the upgrade request button, then the sent
 * badge while the request is open. Without the permission the state is
 * read-only.
 */
export function ModuleRow({
  module,
  canManage,
  pending,
  onSetEnabled,
  onRequest,
}: ModuleRowProps) {
  const { locale, t } = useI18n();
  const [confirmingOff, setConfirmingOff] = useState(false);
  const name = locale === "fa" ? module.name_fa : module.name_en;
  const description =
    locale === "fa" ? module.description_fa : module.description_en;
  const inPlan = module.state !== "not_in_plan";

  let action: ReactNode = null;
  if (inPlan && canManage) {
    action = (
      <Switch
        size="touch"
        aria-label={t("moduleToggleLabel").replace("{module}", name)}
        checked={module.state === "enabled"}
        disabled={pending}
        onCheckedChange={(next) => {
          if (next) onSetEnabled(true);
          else setConfirmingOff(true);
        }}
      />
    );
  } else if (!inPlan && module.request) {
    action = (
      <Badge variant="secondary" className="font-normal">
        {t("moduleRequestSent")}
      </Badge>
    );
  } else if (!inPlan && canManage) {
    action = (
      <Button
        type="button"
        variant="secondary"
        className="min-h-11"
        disabled={pending}
        onClick={onRequest}
      >
        {t("moduleRequestUpgrade")}
      </Button>
    );
  }

  return (
    <Row trailing={action}>
      <div className="grid min-w-0 gap-0.5">
        <p className="m-0 text-sm font-medium text-foreground">{name}</p>
        <p className="m-0 text-xs text-muted-foreground">
          {t(STATE_LABEL_KEY[module.state])}
          {description ? ` · ${description}` : ""}
        </p>
      </div>
      {canManage && inPlan ? (
        <ConfirmDialog
          open={confirmingOff}
          onOpenChange={setConfirmingOff}
          title={t("moduleDisableQuestion").replace("{module}", name)}
          description={t("moduleDisableBody")}
          confirmLabel={t("moduleDisableConfirm")}
          cancelLabel={t("cancel")}
          variant="destructive"
          onConfirm={() => {
            setConfirmingOff(false);
            onSetEnabled(false);
          }}
        />
      ) : null}
    </Row>
  );
}

/** The plan page section that lists every module with its state and action. */
export function ModulesSection() {
  const { t } = useI18n();
  const canManage = usePermissions().has("settings.modules.manage");
  const launcher = useModuleLauncher();
  const setEnabled = useSetModuleEnabled();
  const request = useRequestModule();
  const failure = setEnabled.error ?? request.error;

  return (
    <section className="mx-auto grid max-w-2xl gap-3">
      <h2 className="m-0 text-sm font-semibold text-foreground">
        {t("modulesTitle")}
      </h2>

      {launcher.isError ? (
        <InlineLoadError
          message={t("modulesLoadFailed")}
          onRetry={() => void launcher.refetch()}
        />
      ) : launcher.isPending ? (
        <RowList variant="inset" aria-busy="true">
          {[0, 1, 2].map((key) => (
            <Row key={key}>
              <Skeleton className="h-12 w-full" />
            </Row>
          ))}
        </RowList>
      ) : (
        <>
          <RowList variant="inset">
            {launcher.data.modules.map((module) => (
              <ModuleRow
                key={module.key}
                module={module}
                canManage={canManage}
                pending={
                  (setEnabled.isPending &&
                    setEnabled.variables?.key === module.key) ||
                  (request.isPending && request.variables === module.key)
                }
                onSetEnabled={(enabled) =>
                  setEnabled.mutate({ key: module.key, enabled })
                }
                onRequest={() => request.mutate(module.key)}
              />
            ))}
          </RowList>
          {canManage ? null : (
            <p className="m-0 text-xs text-muted-foreground">
              {t("moduleManageNote")}
            </p>
          )}
          {failure ? (
            <p role="alert" className="m-0 text-xs text-destructive">
              {t(apiErrorMessageKey(failure))}
            </p>
          ) : null}
        </>
      )}
    </section>
  );
}
