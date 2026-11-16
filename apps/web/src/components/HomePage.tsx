"use client";

import { visibleSections } from "../lib/access";
import { usePermissions } from "../lib/auth";
import { useI18n } from "../lib/i18n";
import { actionMeta, operationTitles } from "../lib/operations";
import type { ActionType, Store, User } from "../lib/store";
import inventory from "../modules/inventory/manifest";
import type { ModuleSection } from "../modules/types";
import Icon from "./Icon";
import { useLoadingLabel } from "./loading/LoadingSpinner";
import ModuleHomeGrid from "./ModuleHomeGrid";

export type HomePageProps = {
  /** Accepted for the inventory layout, which still passes it; HomePage never reads it. */
  store?: Store;
  user: User;
  pending?: boolean;
  sections?: readonly ModuleSection[];
  onAction: (action: ActionType) => void;
  onViewActivity?: () => void;
  onOpenTransaction?: (id: string) => void;
};

const quickOperations: Exclude<ActionType, "adjust">[] = [
  "receive",
  "transfer",
  "consume",
  "waste",
];

export default function HomePage({
  user,
  pending = false,
  sections,
  onAction,
  onViewActivity: _onViewActivity,
  onOpenTransaction: _onOpenTransaction,
}: HomePageProps) {
  const { t } = useI18n();
  const loadingLabel = useLoadingLabel();
  const permissions = usePermissions();

  const moduleSections = sections ?? visibleSections(inventory, permissions);

  return (
    <div className="page home-page space-y-6">
      {pending && (
        <span className="sr-only" role="status">
          {loadingLabel}
        </span>
      )}
      <section className="space-y-3" aria-label={t("operations")}>
        <div className="grid grid-cols-4 gap-2 sm:gap-3">
          {quickOperations.map((action) => {
            const meta = actionMeta[action];
            return (
              <button
                type="button"
                key={action}
                disabled={pending}
                onClick={() => onAction(action)}
                title={t(operationTitles[action])}
                className="flex flex-col items-center justify-center gap-1.5 rounded-xl border border-border/60 bg-card p-2 text-center transition-colors hover:bg-muted/50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring min-h-11 touch-target"
              >
                <span className="flex size-9 items-center justify-center rounded-lg bg-primary/10 text-primary">
                  <Icon name={meta.icon} className="size-5" />
                </span>
                <span className="text-xs font-medium text-foreground truncate max-w-full">
                  {t(operationTitles[action])}
                </span>
              </button>
            );
          })}
        </div>
        {user.role !== "staff" && (
          <button
            type="button"
            className="adjust-strip min-h-11 touch-target"
            disabled={pending}
            onClick={() => onAction("adjust")}
          >
            <span className="adjust-strip__icon">
              <Icon name="adjust" />
            </span>
            <span className="adjust-strip__copy">
              <strong>{t("adjust")}</strong>
              <small>{t("adjustHint")}</small>
            </span>
            <Icon name="chevron" className="adjust-strip__arrow" />
          </button>
        )}
      </section>
      <ModuleHomeGrid manifest={inventory} sections={moduleSections} />
    </div>
  );
}

export { HomePage };
