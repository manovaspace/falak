"use client";

import type { Movement } from "@fryto/ops-core";
import {
  applyMovement,
  computeBalances,
  computeStockAlerts,
  summarizeAlerts,
} from "@fryto/ops-core";
import {
  AlertTriangleIcon,
  ArrowsRightLeftIcon,
  Badge,
  BuildingOffice2Icon,
  Button,
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
  CubeIcon,
  DataValue,
  persianizeDigits,
  Spinner,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
  toast,
} from "@manovaspace/ui";
import Link from "next/link";
import { useMemo, useState } from "react";

import { useAuth } from "@/components/auth/auth-provider";
import { useLocale } from "@/components/i18n/locale-provider";
import {
  type StockMovementPayload,
  StockMovementSheet,
} from "@/components/inventory/stock-movement-sheet";
import { StaffPickerModal } from "@/components/layout/staff-picker-modal";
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
import { displayItemName } from "@/i18n";

export default function HomePage() {
  const { state, ready, setState } = useOps();
  const { session } = useAuth();
  const { locale, t } = useLocale();

  const isStaffRole = session?.role !== "manager";
  const actorRole = session?.role || "staff";
  const actorLabel = session?.label || t("audit.defaultActor");

  const [isStaffModalOpen, setIsStaffModalOpen] = useState(false);
  const [isActionSheetOpen, setIsActionSheetOpen] = useState(false);
  const [activeWizard, setActiveWizard] = useState<WizardActionType | null>(
    null,
  );
  const [selectedSheetItemId, _setSelectedSheetItemId] = useState<
    string | undefined
  >();

  // Stock alert summary
  const alertSummary = useMemo(() => {
    if (!ready) return { critical: 0, approaching: 0 };
    return summarizeAlerts(computeStockAlerts(state));
  }, [ready, state]);

  const balances = useMemo(() => {
    return computeBalances(state);
  }, [state]);

  const branchFacility =
    state.locations.find((l) => l.isFacility) || state.locations[0];
  const branchName =
    branchFacility?.name ||
    (locale === "fa" ? "شعبه مرکزی (تهران)" : "Central Branch");

  // KPI calculations
  const activeItemsCount = state.items.filter((i) => i.active).length;
  const activeLocationsCount = state.locations.filter((l) => l.active).length;
  const stockAlertsCount = alertSummary.critical + alertSummary.approaching;
  const movementsCount = state.movements.length;

  const kpis = [
    {
      id: "catalog",
      label: locale === "fa" ? "اقلام فعال کاتالوگ" : "Active Catalog Items",
      count: activeItemsCount,
      subtext: locale === "fa" ? "کالاهای آماده گردش" : "Available in catalog",
      icon: CubeIcon,
      href: "/catalog",
      highlight: false,
    },
    {
      id: "locations",
      label: locale === "fa" ? "محل‌های فعال انبار" : "Active Locations",
      count: activeLocationsCount,
      subtext:
        locale === "fa" ? "ایستگاه‌ها و فضاهای ذخیره" : "Active storage areas",
      icon: BuildingOffice2Icon,
      href: "/locations",
      highlight: false,
    },
    {
      id: "alerts",
      label: locale === "fa" ? "هشدارهای موجودی" : "Stock Alerts",
      count: stockAlertsCount,
      subtext:
        stockAlertsCount > 0
          ? locale === "fa"
            ? `${persianizeDigits(String(alertSummary.critical))} بحرانی · ${persianizeDigits(String(alertSummary.approaching))} نزدیک حد`
            : `${alertSummary.critical} critical · ${alertSummary.approaching} low`
          : locale === "fa"
            ? "سطح موجودی پایدار"
            : "Stock levels optimal",
      icon: AlertTriangleIcon,
      href: "/alerts",
      highlight: stockAlertsCount > 0,
    },
    {
      id: "movements",
      label: locale === "fa" ? "تعداد گردش کالا" : "Movements Count",
      count: movementsCount,
      subtext:
        locale === "fa" ? "ثبت‌های ثبت‌شده در دفتر" : "Total ledger records",
      icon: ArrowsRightLeftIcon,
      href: "/audit",
      highlight: false,
    },
  ];

  // Recent 5 movements
  const recentMovements = useMemo(() => {
    return [...state.movements]
      .sort(
        (a, b) =>
          new Date(b.createdAt).getTime() - new Date(a.createdAt).getTime(),
      )
      .slice(0, 5);
  }, [state.movements]);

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

  const getMovementBadge = (type: string) => {
    const labels: Record<string, string> = {
      receive: t("movement.receive"),
      intake: t("movement.intake"),
      transfer: t("movement.transfer"),
      waste: t("movement.waste"),
      adjust: t("movement.adjust"),
      issue: t("movement.issue"),
      usage: t("movement.usage"),
    };
    const label = labels[type] || type;

    switch (type) {
      case "receive":
      case "intake":
        return (
          <Badge
            variant="outline"
            className="border-emerald-500/30 bg-emerald-500/10 text-emerald-700 dark:text-emerald-300 text-[11px]"
          >
            {label}
          </Badge>
        );
      case "transfer":
        return (
          <Badge
            variant="outline"
            className="border-blue-500/30 bg-blue-500/10 text-blue-700 dark:text-blue-300 text-[11px]"
          >
            {label}
          </Badge>
        );
      case "waste":
        return (
          <Badge
            variant="outline"
            className="border-destructive/30 bg-destructive/10 text-destructive text-[11px]"
          >
            {label}
          </Badge>
        );
      case "usage":
      case "issue":
        return (
          <Badge
            variant="outline"
            className="border-amber-500/30 bg-amber-500/10 text-amber-700 dark:text-amber-300 text-[11px]"
          >
            {label}
          </Badge>
        );
      default:
        return (
          <Badge variant="secondary" className="text-[11px]">
            {label}
          </Badge>
        );
    }
  };

  const formatTimestamp = (isoString: string) => {
    try {
      const d = new Date(isoString);
      const time = d.toLocaleTimeString(locale === "fa" ? "fa-IR" : "en-US", {
        hour: "2-digit",
        minute: "2-digit",
      });
      return locale === "fa" ? persianizeDigits(time) : time;
    } catch {
      return isoString;
    }
  };

  if (!ready) {
    return (
      <AppShell>
        <div className="flex flex-col items-center justify-center py-24 space-y-3">
          <Spinner className="size-8 text-primary" />
          <p className="text-xs text-muted-foreground font-medium">
            {t("common.loading")}
          </p>
        </div>
      </AppShell>
    );
  }

  return (
    <AppShell>
      <div className="space-y-6">
        {/* Title & Context Header */}
        <div className="flex flex-col gap-1 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <h1 className="text-2xl font-bold tracking-tight text-foreground">
              {locale === "fa"
                ? "مرکز عملیات انبار و آشپزخانه"
                : "Operational Dashboard"}
            </h1>
            <p className="text-sm text-muted-foreground">
              {locale === "fa"
                ? "رهگیری بلادرنگ موجودی، گردش کالا و پایش پارهای بحرانی"
                : "Real-time stock ledger, instant kitchen movements, and par monitoring"}
            </p>
          </div>
        </div>

        {/* Store Context Card */}
        <Card>
          <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-3">
            <CardTitle className="text-base font-semibold">
              {locale === "fa"
                ? "اطلاعات شعبه و شیفت کاری"
                : "Store & Shift Context"}
            </CardTitle>
            <Badge
              variant="outline"
              className="border-emerald-500/30 bg-emerald-500/10 text-emerald-700 dark:text-emerald-300 gap-1.5 font-medium"
            >
              <span className="size-1.5 rounded-full bg-emerald-500 animate-pulse" />
              <span>{locale === "fa" ? "شیفت فعال" : "Active Shift"}</span>
            </Badge>
          </CardHeader>
          <CardContent>
            <div className="grid grid-cols-1 sm:grid-cols-3 gap-4 pt-1">
              <div className="flex flex-col gap-1">
                <span className="text-xs text-muted-foreground">
                  {locale === "fa" ? "شعبه فعال" : "Store Branch"}
                </span>
                <span className="text-sm font-semibold text-foreground">
                  {branchName}
                </span>
              </div>
              <div className="flex flex-col gap-1">
                <span className="text-xs text-muted-foreground">
                  {locale === "fa" ? "اپراتور مسئول" : "Active Operator"}
                </span>
                <div className="flex items-center gap-2">
                  <span className="text-sm font-semibold text-foreground">
                    {actorLabel}
                  </span>
                  <Badge
                    variant="secondary"
                    className="text-[10px] px-1.5 py-0.5"
                  >
                    {session?.role === "manager"
                      ? locale === "fa"
                        ? "مدیر"
                        : "Manager"
                      : locale === "fa"
                        ? "کارمند"
                        : "Staff"}
                  </Badge>
                </div>
              </div>
              <div className="flex flex-col gap-1">
                <span className="text-xs text-muted-foreground">
                  {locale === "fa" ? "مدیریت اپراتور" : "Operator Actions"}
                </span>
                <div className="flex items-center justify-between gap-2">
                  <span className="text-xs text-muted-foreground">
                    {session?.role === "manager"
                      ? locale === "fa"
                        ? "دسترسی کامل مدیریتی"
                        : "Full Manager Access"
                      : locale === "fa"
                        ? "دسترسی عملیات استاندارد"
                        : "Standard Staff Access"}
                  </span>
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    className="h-7 text-xs"
                    onClick={() => setIsStaffModalOpen(true)}
                  >
                    {t("shell.changeOperator")}
                  </Button>
                </div>
              </div>
            </div>
          </CardContent>
        </Card>

        {/* 4-Card KPI Metric Grid */}
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          {kpis.map((kpi) => {
            const Icon = kpi.icon;
            return (
              <Card key={kpi.id}>
                <CardHeader className="flex flex-row items-center justify-between pb-2">
                  <CardTitle className="text-sm font-medium text-muted-foreground">
                    {kpi.label}
                  </CardTitle>
                  <Icon className="size-4 text-muted-foreground" />
                </CardHeader>
                <CardContent className="space-y-2">
                  <p className="text-2xl sm:text-3xl font-bold tracking-tight">
                    <DataValue
                      value={
                        locale === "fa"
                          ? persianizeDigits(String(kpi.count))
                          : kpi.count
                      }
                      tabular
                      className={
                        kpi.highlight && kpi.count > 0
                          ? "text-primary font-bold"
                          : undefined
                      }
                    >
                      {locale === "fa"
                        ? persianizeDigits(String(kpi.count))
                        : String(kpi.count)}
                    </DataValue>
                  </p>
                  <div className="flex items-center justify-between pt-1">
                    <span className="text-xs text-muted-foreground">
                      {kpi.subtext}
                    </span>
                    {kpi.href && (
                      <Button
                        asChild
                        variant="ghost"
                        size="sm"
                        className="h-6 px-1.5 text-xs text-muted-foreground hover:text-foreground"
                      >
                        <Link href={kpi.href}>{t("common.all")} →</Link>
                      </Button>
                    )}
                  </div>
                </CardContent>
              </Card>
            );
          })}
        </div>

        {/* Quick Operations Section */}
        <section className="space-y-3">
          <div className="flex items-center justify-between">
            <div>
              <h2 className="text-lg font-bold tracking-tight text-foreground">
                {locale === "fa"
                  ? "عملیات سریع انبار و آشپزخانه"
                  : "Quick Operations"}
              </h2>
              <p className="text-xs text-muted-foreground">
                {t("wizard.hubSubtitle")}
              </p>
            </div>
          </div>
          <ActionHub
            onSelectAction={handleSelectWizardAction}
            isStaffRole={isStaffRole}
            hideHeader
          />
        </section>

        {/* Recent Activity Mini-Table */}
        <Card>
          <CardHeader className="flex flex-row items-center justify-between pb-3">
            <div>
              <CardTitle className="text-base font-semibold">
                {locale === "fa"
                  ? "آخرین فعالیت‌ها و ثبت‌های انبار"
                  : "Recent Activity"}
              </CardTitle>
              <CardDescription className="text-xs text-muted-foreground">
                {locale === "fa"
                  ? "۵ گردش کالای اخیر در سیستم"
                  : "Last 5 movements recorded in ledger"}
              </CardDescription>
            </div>
            <Button asChild variant="outline" size="sm">
              <Link href="/audit">
                {locale === "fa" ? "مشاهده دفتر کامل" : "View Full Audit"} →
              </Link>
            </Button>
          </CardHeader>
          <CardContent className="p-0">
            <div className="overflow-x-auto">
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead className="w-[100px]">
                      {locale === "fa" ? "زمان" : "Time"}
                    </TableHead>
                    <TableHead className="w-[90px]">
                      {locale === "fa" ? "نوع" : "Type"}
                    </TableHead>
                    <TableHead>
                      {locale === "fa" ? "قلم و مقدار" : "Item & Qty"}
                    </TableHead>
                    <TableHead>
                      {locale === "fa" ? "محل" : "Location"}
                    </TableHead>
                    <TableHead className="w-[150px]">
                      {locale === "fa" ? "اپراتور" : "Operator"}
                    </TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {recentMovements.length === 0 ? (
                    <TableRow>
                      <TableCell
                        colSpan={5}
                        className="py-8 text-center text-muted-foreground"
                      >
                        {t("audit.empty")}
                      </TableCell>
                    </TableRow>
                  ) : (
                    recentMovements.map((mov) => {
                      const item = state.items.find((i) => i.id === mov.itemId);
                      const itemName = item
                        ? displayItemName(item, locale)
                        : mov.itemId;
                      const fromLoc = mov.fromLocationId
                        ? state.locations.find(
                            (l) => l.id === mov.fromLocationId,
                          )
                        : undefined;
                      const toLoc = mov.toLocationId
                        ? state.locations.find((l) => l.id === mov.toLocationId)
                        : undefined;

                      let locationText = "—";
                      if (mov.type === "transfer") {
                        locationText = `${fromLoc?.name ?? "—"} → ${toLoc?.name ?? "—"}`;
                      } else if (
                        mov.type === "intake" ||
                        mov.type === "receive"
                      ) {
                        locationText = toLoc?.name ?? "—";
                      } else if (mov.type === "waste" || mov.type === "usage") {
                        locationText = fromLoc?.name ?? "—";
                      } else {
                        locationText = toLoc?.name || fromLoc?.name || "—";
                      }

                      const unitLabel = item
                        ? t(
                            `unit.${item.unit}` as unknown as Parameters<
                              typeof t
                            >[0],
                          ) || item.unit
                        : "";

                      return (
                        <TableRow key={mov.id}>
                          <TableCell className="font-mono text-xs text-muted-foreground">
                            {formatTimestamp(mov.createdAt)}
                          </TableCell>
                          <TableCell>{getMovementBadge(mov.type)}</TableCell>
                          <TableCell className="font-medium text-foreground">
                            {itemName}
                            <span className="ms-1.5 text-xs text-muted-foreground font-mono">
                              (
                              <DataValue tabular>
                                {locale === "fa"
                                  ? persianizeDigits(String(mov.qty))
                                  : String(mov.qty)}
                              </DataValue>{" "}
                              {unitLabel})
                            </span>
                          </TableCell>
                          <TableCell className="text-xs text-muted-foreground">
                            {locationText}
                          </TableCell>
                          <TableCell className="text-xs font-medium text-foreground">
                            {mov.actorLabel ||
                              (mov as { operator_name?: string })
                                .operator_name ||
                              t("audit.defaultActor")}
                          </TableCell>
                        </TableRow>
                      );
                    })
                  )}
                </TableBody>
              </Table>
            </div>
          </CardContent>
        </Card>

        {/* Staff Avatar Tap Picker Modal */}
        <StaffPickerModal
          isOpen={isStaffModalOpen}
          onClose={() => setIsStaffModalOpen(false)}
          activeOperatorName={session?.label}
        />

        {/* Stock Action Bottom Sheet Modal */}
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
    </AppShell>
  );
}
