"use client";

import { Badge, Button, Card, CardContent } from "@manovaspace/ui";
import type { StaffTenantDetail } from "../../lib/api";
import { useI18n } from "../../lib/i18n";
import { Icon } from "../Icon";

interface ToggleModuleTarget {
  key: string;
  name: string;
  state: string;
}

interface TenantModulesSectionProps {
  modules: StaffTenantDetail["modules"];
  onToggleModule: (target: ToggleModuleTarget) => void;
}

function moduleIcon(key: string) {
  switch (key) {
    case "inventory":
      return <Icon name="box" className="size-5" />;
    case "finance":
      return <Icon name="receipt" className="size-5" />;
    case "people":
      return <Icon name="users" className="size-5" />;
    default:
      return <Icon name="box" className="size-5" />;
  }
}

export function TenantModulesSection({
  modules,
  onToggleModule,
}: TenantModulesSectionProps) {
  const { t, locale } = useI18n();

  return (
    <Card className="border-border bg-card">
      <CardContent className="flex flex-col gap-5 p-6">
        <div>
          <h2 className="text-base font-bold text-foreground">
            {t("modules_details")}
          </h2>
          <p className="text-xs text-muted-foreground mt-0.5">
            {t("modules_hint")}
          </p>
        </div>

        <div className="grid grid-cols-1 gap-4 md:grid-cols-3 pt-2">
          {modules?.map((mod) => (
            <div
              key={mod.key}
              className="flex flex-col justify-between rounded-lg border border-border bg-muted/30 p-4"
            >
              <div className="flex flex-col gap-3">
                <div className="flex items-center justify-between">
                  <div className="flex items-center gap-2.5">
                    <div className="flex size-9 items-center justify-center rounded-lg bg-card border border-border text-foreground">
                      {moduleIcon(mod.key)}
                    </div>
                    <span className="font-bold text-foreground text-sm">
                      {locale === "fa" ? mod.name_fa : mod.name_en}
                    </span>
                  </div>
                  <Badge
                    variant={
                      mod.state === "enabled"
                        ? "default"
                        : mod.state === "available"
                          ? "secondary"
                          : "outline"
                    }
                    className="text-[11px]"
                  >
                    {mod.state === "enabled"
                      ? t("state_enabled")
                      : mod.state === "available"
                        ? t("state_available")
                        : t("state_not_in_plan")}
                  </Badge>
                </div>

                <p className="text-xs text-muted-foreground leading-relaxed">
                  {locale === "fa" ? mod.description_fa : mod.description_en}
                </p>
              </div>

              <div className="pt-4 border-t border-border/50 mt-4">
                <Button
                  variant={mod.state === "enabled" ? "destructive" : "outline"}
                  size="sm"
                  disabled={mod.state === "not_in_plan"}
                  onClick={() =>
                    onToggleModule({
                      key: mod.key,
                      name: locale === "fa" ? mod.name_fa : mod.name_en,
                      state: mod.state,
                    })
                  }
                  className="w-full text-xs"
                >
                  {mod.state === "enabled"
                    ? t("disable_module")
                    : t("enable_module")}
                </Button>
              </div>
            </div>
          ))}
        </div>
      </CardContent>
    </Card>
  );
}
