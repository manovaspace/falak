"use client";

import type { Movement } from "@fryto/ops-core";
import {
  applyMovement,
  computeBalances,
  computeStockAlerts,
  summarizeAlerts,
} from "@fryto/ops-core";
import { toast } from "@manovaspace/ui";
import Link from "next/link";
import { useMemo, useState } from "react";

import { AuditTimeline } from "@/components/audit/audit-timeline";
import { useAuth } from "@/components/auth/auth-provider";
import { useLocale } from "@/components/i18n/locale-provider";
import { InventoryList } from "@/components/inventory/inventory-list";
import {
  type StockMovementPayload,
  StockMovementSheet,
} from "@/components/inventory/stock-movement-sheet";
import { StaffPickerModal } from "@/components/layout/staff-picker-modal";
import { TopHeader } from "@/components/layout/top-header";
import { useOps } from "@/components/ops/ops-provider";
import {
  ActionHub,
  IntakeWizard,
  TransferWizard,
  UsageWizard,
  WasteWizard,
  type WizardActionType,
} from "@/components/wizard";

export default function HomePage() {
  const { state, ready, setState } = useOps();
  const { session } = useAuth();
  const { locale, setLocale, t } = useLocale();

  const isStaffRole = session?.role !== "manager";

  const [activeTab, setActiveTab] = useState<
    "hub" | "inventory" | "audit" | "settings"
  >("hub");
  const [isStaffModalOpen, setIsStaffModalOpen] = useState(false);
  const [isActionSheetOpen, setIsActionSheetOpen] = useState(false);
  const [activeWizard, setActiveWizard] = useState<WizardActionType | null>(
    null,
  );
  const [selectedSheetItemId, setSelectedSheetItemId] = useState<
    string | undefined
  >();

  // Low stock summary
  const alertSummary = useMemo(() => {
    if (!ready) return { critical: 0, approaching: 0 };
    return summarizeAlerts(computeStockAlerts(state));
  }, [ready, state]);

  const lowStockCount = alertSummary.critical + alertSummary.approaching;

  const balances = useMemo(() => {
    return computeBalances(state);
  }, [state]);

  const handleOpenActionSheet = (itemId?: string) => {
    setSelectedSheetItemId(itemId);
    setIsActionSheetOpen(true);
  };

  const handleSelectWizardAction = (action: WizardActionType) => {
    setActiveWizard(action);
  };

  const handleWizardSuccess = (movement: Movement) => {
    try {
      const next = applyMovement(state, movement);
      setState(next);
      setActiveWizard(null);
      toast({
        title: t("wizard.successRecorded"),
        variant: "success",
      });
    } catch (err) {
      toast({
        title: err instanceof Error ? err.message : "Error saving movement",
        variant: "destructive",
      });
    }
  };

  const handleAddMovement = (payload: StockMovementPayload) => {
    const newMovement: Movement = {
      id: `mov-${Date.now()}`,
      type: payload.type,
      itemId: payload.itemId,
      qty: payload.qty,
      fromLocationId: payload.fromLocationId,
      toLocationId: payload.toLocationId,
      source: "manual",
      actorRole: session?.role || "staff",
      actorLabel: session?.label || t("audit.defaultActor"),
      createdAt: new Date().toISOString(),
    };

    try {
      const next = applyMovement(state, newMovement);
      setState(next);
      setIsActionSheetOpen(false);
      toast({
        title: t("wizard.successRecorded"),
        variant: "success",
      });
    } catch {
      setState((prev) => ({
        ...prev,
        movements: [newMovement, ...prev.movements],
      }));
      setIsActionSheetOpen(false);
    }
  };

  const actorRole = session?.role || "staff";
  const actorLabel = session?.label || t("audit.defaultActor");

  return (
    <div className="min-h-screen bg-slate-100 dark:bg-slate-900 text-slate-900 dark:text-slate-100 font-estedad flex justify-center selection:bg-[#B82132] selection:text-white">
      {/* Phone-First Container (max-w-md) */}
      <div className="w-full max-w-md bg-slate-50 dark:bg-slate-950 min-h-screen shadow-2xl border-x border-slate-200 dark:border-slate-800 flex flex-col relative pb-24">
        {/* Top Header */}
        <TopHeader
          lowStockCount={lowStockCount}
          onOpenStaffPicker={() => setIsStaffModalOpen(true)}
          onOpenAlerts={() => setActiveTab("inventory")}
        />

        {/* Main Content Area */}
        <main className="flex-1 p-4 overflow-y-auto">
          {!ready ? (
            <div className="flex flex-col items-center justify-center py-20 space-y-3">
              <div className="w-8 h-8 border-4 border-[#B82132] border-t-transparent rounded-full animate-spin" />
              <p className="text-xs text-slate-400 font-medium">
                {t("common.loading")}
              </p>
            </div>
          ) : (
            <>
              {/* Tab 1: Global Action Hub (2x2 Wizard Entry) */}
              {activeTab === "hub" && (
                <div className="space-y-4 animate-in fade-in duration-200">
                  <ActionHub
                    onSelectAction={handleSelectWizardAction}
                    operatorName={actorLabel}
                    isStaffRole={isStaffRole}
                  />

                  {/* Quick Status / Alerts teaser */}
                  <div className="p-4 bg-white dark:bg-slate-900 rounded-2xl border border-slate-200 dark:border-slate-800 space-y-3 shadow-xs">
                    <div className="flex items-center justify-between">
                      <span className="text-xs font-bold text-slate-500">
                        {t("nav.balance")}
                      </span>
                      <button
                        type="button"
                        onClick={() => setActiveTab("inventory")}
                        className="text-xs font-bold text-[#B82132] hover:underline"
                      >
                        {t("common.all")} →
                      </button>
                    </div>

                    <div className="grid grid-cols-3 gap-2 text-center pt-1">
                      <div className="p-2.5 rounded-xl bg-slate-50 dark:bg-slate-800/60 border border-slate-100 dark:border-slate-800">
                        <span className="text-xs text-slate-400 block">
                          {t("common.active")}
                        </span>
                        <span className="text-sm font-bold font-mono text-slate-800 dark:text-slate-200">
                          {state.items.filter((i) => i.active).length}
                        </span>
                      </div>
                      <div className="p-2.5 rounded-xl bg-slate-50 dark:bg-slate-800/60 border border-slate-100 dark:border-slate-800">
                        <span className="text-xs text-slate-400 block">
                          {t("locations.title")}
                        </span>
                        <span className="text-sm font-bold font-mono text-slate-800 dark:text-slate-200">
                          {state.locations.filter((l) => l.active).length}
                        </span>
                      </div>
                      <div className="p-2.5 rounded-xl bg-slate-50 dark:bg-slate-800/60 border border-slate-100 dark:border-slate-800">
                        <span className="text-xs text-slate-400 block">
                          {t("alerts.critical")}
                        </span>
                        <span
                          className={`text-sm font-bold font-mono ${
                            alertSummary.critical > 0
                              ? "text-red-600 dark:text-red-400"
                              : "text-emerald-600 dark:text-emerald-400"
                          }`}
                        >
                          {alertSummary.critical}
                        </span>
                      </div>
                    </div>
                  </div>
                </div>
              )}

              {/* Tab 2: Inventory Balances */}
              {activeTab === "inventory" && (
                <InventoryList
                  items={state.items}
                  movements={state.movements}
                  onOpenActionSheet={handleOpenActionSheet}
                />
              )}

              {/* Tab 3: Audit Ledger Timeline Stream */}
              {activeTab === "audit" && (
                <AuditTimeline
                  movements={state.movements}
                  items={state.items}
                  locations={state.locations}
                />
              )}

              {/* Tab 4: Settings & Admin shortcuts */}
              {activeTab === "settings" && (
                <div className="space-y-4 animate-in fade-in duration-200">
                  <div className="p-4 bg-white dark:bg-slate-900 rounded-2xl border border-slate-200 dark:border-slate-800 space-y-3 shadow-xs">
                    <h3 className="text-base font-bold flex items-center gap-2">
                      <span>⚙️</span>
                      <span>{t("nav.settings")}</span>
                    </h3>

                    <div className="flex items-center justify-between py-2 border-b border-slate-100 dark:border-slate-800">
                      <div>
                        <span className="text-sm font-bold block">
                          {t("shell.localeLabel")}
                        </span>
                        <span className="text-xs text-slate-400">
                          {locale === "fa"
                            ? t("shell.localeFa")
                            : t("shell.localeEn")}
                        </span>
                      </div>
                      <button
                        type="button"
                        onClick={() => setLocale(locale === "fa" ? "en" : "fa")}
                        className="px-3.5 py-1.5 bg-[#B82132]/10 text-[#B82132] dark:bg-[#B82132]/20 font-bold text-xs rounded-xl border border-[#B82132]/30 hover:bg-[#B82132] hover:text-white transition-all"
                      >
                        {locale === "fa"
                          ? t("shell.switchToEn")
                          : t("shell.switchToFa")}
                      </button>
                    </div>

                    <div className="flex items-center justify-between py-2 border-b border-slate-100 dark:border-slate-800">
                      <div>
                        <span className="text-sm font-bold block">
                          {t("shell.operator")}
                        </span>
                        <span className="text-xs text-slate-400">
                          {actorLabel}
                        </span>
                      </div>
                      <button
                        type="button"
                        onClick={() => setIsStaffModalOpen(true)}
                        className="px-3 py-1.5 bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-300 font-bold text-xs rounded-xl hover:bg-slate-200 dark:hover:bg-slate-700 transition-all"
                      >
                        {t("shell.changeOperator")}
                      </button>
                    </div>

                    {/* Admin Management Links (for Manager role) */}
                    {!isStaffRole && (
                      <div className="pt-2 space-y-2">
                        <span className="text-xs font-bold text-slate-400 block">
                          {t("roles.manager")} Console
                        </span>
                        <div className="grid grid-cols-2 gap-2">
                          <Link
                            href="/locations"
                            className="p-2.5 rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50 dark:bg-slate-800/60 text-xs font-bold flex items-center gap-2 hover:border-[#B82132] transition-colors"
                          >
                            <span>📍</span>
                            <span>{t("locations.title")}</span>
                          </Link>
                          <Link
                            href="/catalog"
                            className="p-2.5 rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50 dark:bg-slate-800/60 text-xs font-bold flex items-center gap-2 hover:border-[#B82132] transition-colors"
                          >
                            <span>📑</span>
                            <span>{t("nav.catalog")}</span>
                          </Link>
                          <Link
                            href="/data"
                            className="p-2.5 rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50 dark:bg-slate-800/60 text-xs font-bold flex items-center gap-2 hover:border-[#B82132] transition-colors"
                          >
                            <span>💾</span>
                            <span>{t("nav.data")}</span>
                          </Link>
                          <Link
                            href="/alerts"
                            className="p-2.5 rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50 dark:bg-slate-800/60 text-xs font-bold flex items-center gap-2 hover:border-[#B82132] transition-colors"
                          >
                            <span>🔔</span>
                            <span>{t("nav.alerts")}</span>
                          </Link>
                        </div>
                      </div>
                    )}
                  </div>

                  <div className="p-4 bg-white dark:bg-slate-900 rounded-2xl border border-slate-200 dark:border-slate-800 space-y-2 text-xs text-slate-500">
                    <p className="font-bold text-slate-800 dark:text-slate-200">
                      {t("login.brand")}
                    </p>
                    <p>
                      {t("shell.stats", {
                        items: state.items.length,
                        locations: state.locations.length,
                        movements: state.movements.length,
                      })}
                    </p>
                  </div>
                </div>
              )}
            </>
          )}
        </main>

        {/* Floating Action Button (FAB) & Bottom Tab Bar */}
        <nav className="fixed bottom-0 left-1/2 -translate-x-1/2 w-full max-w-md bg-white/95 dark:bg-slate-900/95 backdrop-blur-md border-t border-slate-200 dark:border-slate-800 px-3 py-2 flex items-center justify-around z-40 shadow-lg">
          {/* Tab 1: Hub */}
          <button
            type="button"
            onClick={() => setActiveTab("hub")}
            className={`flex flex-col items-center gap-1 text-xs font-bold transition-colors ${
              activeTab === "hub"
                ? "text-[#B82132]"
                : "text-slate-400 hover:text-slate-600 dark:hover:text-slate-300"
            }`}
          >
            <span className="text-lg">⚡</span>
            <span>{t("wizard.hubTitle")}</span>
          </button>

          {/* Tab 2: Inventory */}
          <button
            type="button"
            onClick={() => setActiveTab("inventory")}
            className={`flex flex-col items-center gap-1 text-xs font-bold transition-colors ${
              activeTab === "inventory"
                ? "text-[#B82132]"
                : "text-slate-400 hover:text-slate-600 dark:hover:text-slate-300"
            }`}
          >
            <span className="text-lg">📦</span>
            <span>{t("nav.balance")}</span>
          </button>

          {/* Central Floating Action Button (+) */}
          <button
            type="button"
            onClick={() => {
              if (activeTab !== "hub") {
                setActiveTab("hub");
              } else {
                handleSelectWizardAction("intake");
              }
            }}
            className="w-14 h-14 rounded-full bg-[#B82132] hover:bg-[#9E1B2B] text-white shadow-xl shadow-red-900/30 flex items-center justify-center -mt-7 border-4 border-slate-50 dark:border-slate-950 active:scale-90 hover:scale-105 transition-all z-50 group"
            title={t("header.logMovement")}
          >
            <span className="text-2xl font-bold group-hover:rotate-90 transition-transform duration-200">
              +
            </span>
          </button>

          {/* Tab 3: Audit Ledger */}
          <button
            type="button"
            onClick={() => setActiveTab("audit")}
            className={`flex flex-col items-center gap-1 text-xs font-bold transition-colors ${
              activeTab === "audit"
                ? "text-[#B82132]"
                : "text-slate-400 hover:text-slate-600 dark:hover:text-slate-300"
            }`}
          >
            <span className="text-lg">📜</span>
            <span>{t("nav.audit")}</span>
          </button>

          {/* Tab 4: Settings */}
          <button
            type="button"
            onClick={() => setActiveTab("settings")}
            className={`flex flex-col items-center gap-1 text-xs font-bold transition-colors ${
              activeTab === "settings"
                ? "text-[#B82132]"
                : "text-slate-400 hover:text-slate-600 dark:hover:text-slate-300"
            }`}
          >
            <span className="text-lg">⚙️</span>
            <span>{t("nav.settings")}</span>
          </button>
        </nav>

        {/* Staff Avatar Tap Picker Modal */}
        <StaffPickerModal
          isOpen={isStaffModalOpen}
          onClose={() => setIsStaffModalOpen(false)}
          activeOperatorName={session?.label}
        />

        {/* Stock Action Bottom Sheet Modal (legacy/fallback) */}
        <StockMovementSheet
          isOpen={isActionSheetOpen}
          onClose={() => setIsActionSheetOpen(false)}
          items={state.items}
          locations={state.locations}
          initialItemId={selectedSheetItemId}
          onSubmit={handleAddMovement}
        />

        {/* Action 1: Intake Wizard */}
        {activeWizard === "intake" && (
          <IntakeWizard
            items={state.items}
            locations={state.locations}
            actorRole={actorRole}
            actorLabel={actorLabel}
            onSuccess={handleWizardSuccess}
            onClose={() => setActiveWizard(null)}
          />
        )}

        {/* Action 2: Transfer Wizard */}
        {activeWizard === "transfer" && (
          <TransferWizard
            items={state.items}
            locations={state.locations}
            balances={balances}
            actorRole={actorRole}
            actorLabel={actorLabel}
            onSuccess={handleWizardSuccess}
            onClose={() => setActiveWizard(null)}
          />
        )}

        {/* Action 3: Waste Wizard */}
        {activeWizard === "waste" && (
          <WasteWizard
            items={state.items}
            locations={state.locations}
            balances={balances}
            actorRole={actorRole}
            actorLabel={actorLabel}
            onSuccess={handleWizardSuccess}
            onClose={() => setActiveWizard(null)}
          />
        )}

        {/* Action 4: Usage Wizard */}
        {activeWizard === "usage" && (
          <UsageWizard
            items={state.items}
            locations={state.locations}
            balances={balances}
            actorRole={actorRole}
            actorLabel={actorLabel}
            onSuccess={handleWizardSuccess}
            onClose={() => setActiveWizard(null)}
          />
        )}
      </div>
    </div>
  );
}
