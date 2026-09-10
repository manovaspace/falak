"use client";

import { applyMovement, computeBalances, type Movement } from "@fryto/ops-core";
import { toast } from "@manovaspace/ui";
import { useRouter, useSearchParams } from "next/navigation";
import * as React from "react";
import { useAuth } from "@/components/auth/auth-provider";
import { useLocale } from "@/components/i18n/locale-provider";
import { AppShell } from "@/components/ops/app-shell";
import { useOps } from "@/components/ops/ops-provider";
import {
  ActionHub,
  IntakeWizard,
  TransferWizard,
  UsageWizard,
  WasteWizard,
  type WizardActionType,
} from "@/components/wizard";

function WizardContent() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const actionParam = searchParams.get("action") as WizardActionType | null;

  const { state, ready, setState } = useOps();
  const { session } = useAuth();
  const { t } = useLocale();

  const balances = React.useMemo(() => {
    return computeBalances(state);
  }, [state]);

  const handleSelectAction = (action: WizardActionType) => {
    router.push(`/wizard?action=${action}`);
  };

  const handleCloseWizard = () => {
    router.push("/wizard");
  };

  const handleSuccess = (movement: Movement) => {
    try {
      const next = applyMovement(state, movement);
      setState(next);
      toast({
        title: t("wizard.successRecorded"),
        variant: "success",
      });
      router.push("/wizard");
    } catch (err) {
      toast({
        title: err instanceof Error ? err.message : "Error saving movement",
        variant: "destructive",
      });
    }
  };

  if (!ready) {
    return (
      <div className="flex items-center justify-center py-20">
        <span className="size-8 border-4 border-primary border-t-transparent rounded-full animate-spin" />
      </div>
    );
  }

  const actorRole = session?.role || "staff";
  const actorLabel = session?.label || t("audit.defaultActor");

  return (
    <div className="max-w-4xl mx-auto space-y-6">
      {/* Hub Screen when no action selected */}
      {!actionParam && (
        <div className="space-y-6">
          <ActionHub
            onSelectAction={handleSelectAction}
            operatorName={actorLabel}
            isStaffRole={actorRole === "staff"}
          />

          <div className="p-4 bg-card rounded-2xl border border-border text-xs text-muted-foreground space-y-1">
            <span className="font-bold text-foreground block">
              {t("shell.stats", {
                items: state.items.length,
                locations: state.locations.length,
                movements: state.movements.length,
              })}
            </span>
            <p>{t("wizard.hubSubtitle")}</p>
          </div>
        </div>
      )}

      {/* Action 1: Intake */}
      {actionParam === "intake" && (
        <IntakeWizard
          items={state.items}
          locations={state.locations}
          actorRole={actorRole}
          actorLabel={actorLabel}
          onSuccess={handleSuccess}
          onClose={handleCloseWizard}
        />
      )}

      {/* Action 2: Transfer */}
      {actionParam === "transfer" && (
        <TransferWizard
          items={state.items}
          locations={state.locations}
          balances={balances}
          actorRole={actorRole}
          actorLabel={actorLabel}
          onSuccess={handleSuccess}
          onClose={handleCloseWizard}
        />
      )}

      {/* Action 3: Waste */}
      {actionParam === "waste" && (
        <WasteWizard
          items={state.items}
          locations={state.locations}
          balances={balances}
          actorRole={actorRole}
          actorLabel={actorLabel}
          onSuccess={handleSuccess}
          onClose={handleCloseWizard}
        />
      )}

      {/* Action 4: Usage */}
      {actionParam === "usage" && (
        <UsageWizard
          items={state.items}
          locations={state.locations}
          balances={balances}
          actorRole={actorRole}
          actorLabel={actorLabel}
          onSuccess={handleSuccess}
          onClose={handleCloseWizard}
        />
      )}

      {/* Bottom Back to App */}
      <div className="pt-4 border-t border-border flex justify-center">
        <button
          type="button"
          onClick={() => router.push("/")}
          className="text-xs font-bold text-muted-foreground hover:text-foreground py-2 px-4 rounded-xl hover:bg-accent transition-all"
        >
          ← {t("nav.home")}
        </button>
      </div>
    </div>
  );
}

export default function WizardPage() {
  return (
    <AppShell>
      <React.Suspense
        fallback={
          <div className="flex items-center justify-center min-h-[50vh]">
            <span className="size-8 border-4 border-primary border-t-transparent rounded-full animate-spin" />
          </div>
        }
      >
        <WizardContent />
      </React.Suspense>
    </AppShell>
  );
}
