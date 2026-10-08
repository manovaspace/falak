"use client";

import {
  CubeIcon,
  iconProps,
  TagIcon,
  ToggleGroup,
  ToggleGroupItem,
} from "@manovaspace/ui";
import Link from "next/link";
import { useState } from "react";
import { CategoryTreeEditor, ItemCatalogEditor } from "@/components/admin";
import { useAuth } from "@/components/auth/auth-provider";
import { useT } from "@/components/i18n/locale-provider";
import { AppShell } from "@/components/ops/app-shell";

export default function CatalogPage() {
  const { canManageCatalog } = useAuth();
  const t = useT();
  const [activeTab, setActiveTab] = useState<"items" | "categories">("items");

  if (!canManageCatalog) {
    return (
      <AppShell>
        <p className="text-foreground">{t("catalog.staffDenied")}</p>
        <Link href="/" className="text-primary underline">
          {t("common.backHome")}
        </Link>
      </AppShell>
    );
  }

  return (
    <AppShell>
      <div className="space-y-4">
        <div className="flex items-center justify-between">
          <h1 className="text-xl font-bold text-foreground">
            {t("nav.catalog")}
          </h1>
        </div>

        {/* Tab Switcher: Items vs Categories */}
        <ToggleGroup
          type="single"
          value={activeTab}
          onValueChange={(val: string) => {
            if (val === "items" || val === "categories") {
              setActiveTab(val);
            }
          }}
          variant="outline"
          className="grid w-full grid-cols-2"
        >
          <ToggleGroupItem
            value="items"
            className="h-10 text-sm font-bold data-[state=on]:bg-primary data-[state=on]:text-primary-foreground flex items-center gap-2"
          >
            <CubeIcon {...iconProps({ size: "sm" })} />
            {t("catalog.tabItems")}
          </ToggleGroupItem>
          <ToggleGroupItem
            value="categories"
            className="h-10 text-sm font-bold data-[state=on]:bg-primary data-[state=on]:text-primary-foreground flex items-center gap-2"
          >
            <TagIcon {...iconProps({ size: "sm" })} />
            {t("catalog.tabCategories")}
          </ToggleGroupItem>
        </ToggleGroup>

        {activeTab === "items" ? <ItemCatalogEditor /> : <CategoryTreeEditor />}
      </div>
    </AppShell>
  );
}
