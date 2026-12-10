"use client";

import AttentionStrip from "../../components/AttentionStrip";
import Icon from "../../components/Icon";
import ModuleHomeGrid, { ModuleHome } from "../../components/ModuleHomeGrid";
import { visibleSections } from "../../lib/access";
import type { AttentionState } from "../../lib/attention";
import { useI18n } from "../../lib/i18n";
import {
  actionMeta,
  operationsForPermissions,
  operationTitles,
} from "../../lib/operations";
import type { ActionType, User } from "../../lib/store";
import inventory from "../../modules/inventory/manifest";
import type { ModuleSection } from "../../modules/types";
import { useCan } from "../../shared/capabilities";

export type HomePageProps = {
  user: User;
  sections?: readonly ModuleSection[];
  /** «Needs attention» rows above the tiles; the screen computes them. */
  attention?: AttentionState;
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
  user: _user,
  sections,
  attention,
  onAction,
  onViewActivity: _onViewActivity,
  onOpenTransaction: _onOpenTransaction,
}: HomePageProps) {
  const { t } = useI18n();
  const can = useCan();
  const allowedActions = new Set(operationsForPermissions(can));
  const visibleQuickOperations = quickOperations.filter((action) =>
    allowedActions.has(action),
  );

  const moduleSections = sections ?? visibleSections(inventory, can);

  return (
    <ModuleHome
      leading={
        <section className="max-w-3xl space-y-3" aria-label={t("operations")}>
          <div className="grid grid-cols-2 gap-2 sm:grid-cols-4 sm:gap-3">
            {visibleQuickOperations.map((action) => {
              const meta = actionMeta[action];
              return (
                <button
                  type="button"
                  key={action}
                  onClick={() => onAction(action)}
                  title={t(operationTitles[action])}
                  className="flex min-h-11 flex-col items-center justify-center gap-1.5 rounded-xl border border-border bg-card p-3 text-center transition-colors hover:bg-muted/50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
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
          {can("inventory.adjust") && (
            <button
              type="button"
              className="flex min-h-11 w-full items-center gap-4 rounded-xl border border-border bg-card px-5 py-4 text-start shadow-sm transition hover:border-input hover:shadow-md"
              onClick={() => onAction("adjust")}
            >
              <span className="grid size-11 shrink-0 place-items-center rounded-xl bg-tone-slate-soft text-tone-slate">
                <Icon name="adjust" />
              </span>
              <span className="grid min-w-0 flex-1">
                <strong>{t("adjust")}</strong>
                <small className="mt-1 text-xs text-muted-foreground">
                  {t("adjustHint")}
                </small>
              </span>
              <Icon
                name="chevron"
                className="size-4.5 shrink-0 text-muted-foreground rtl:-scale-x-100"
              />
            </button>
          )}
        </section>
      }
    >
      <AttentionStrip
        entries={attention?.entries ?? []}
        loadFailed={attention?.loadFailed}
        onRetry={attention?.retry}
      />
      <ModuleHomeGrid manifest={inventory} sections={moduleSections} />
    </ModuleHome>
  );
}

export { HomePage };
