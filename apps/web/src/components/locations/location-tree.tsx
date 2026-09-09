"use client";

import type { Location } from "@fryto/ops-core";

import {
  CLASS_SLUGS,
  CLASS_ZONE,
  type ClassSlug,
  ZONE_SLUGS,
  type ZoneSlug,
} from "@fryto/ops-core";
import { Button } from "@manovaspace/ui";
import { useT } from "@/components/i18n/locale-provider";
import { StorageBadge } from "@/components/wizard/storage-badge";
import type { MessageKey } from "@/i18n";

function childrenOf(
  locations: Location[],
  zone: ZoneSlug,
  cls: ClassSlug,
  parentId: string | null,
): Location[] {
  return locations
    .filter(
      (l) =>
        l.zoneSlug === zone && l.classSlug === cls && l.parentId === parentId,
    )
    .sort((a, b) => a.name.localeCompare(b.name));
}

const ZONE_KEYS: Record<ZoneSlug, MessageKey> = {
  inventory_storage: "zone.inventory_storage",
  active_service: "zone.active_service",
  operational_utility: "zone.operational_utility",
};

const CLASS_KEYS: Record<ClassSlug, MessageKey> = {
  perishable: "class.perishable",
  non_perishable: "class.non_perishable",
  controlled_access: "class.controlled_access",
  cold_line: "class.cold_line",
  hot_line: "class.hot_line",
  foh_station: "class.foh_station",
  chemical_hazardous: "class.chemical_hazardous",
  packaging_paper: "class.packaging_paper",
  hardware_ffe: "class.hardware_ffe",
};

function LocationNode({
  loc,
  depth,
  locations,
  onEdit,
  onDeactivate,
  onAddChild,
}: {
  loc: Location;
  depth: number;
  locations: Location[];
  onEdit: (loc: Location) => void;
  onDeactivate: (loc: Location) => void;
  onAddChild: (parent: Location) => void;
}) {
  const t = useT();
  const kids = childrenOf(locations, loc.zoneSlug, loc.classSlug, loc.id);

  return (
    <li className="space-y-2">
      <div
        className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between py-1.5 px-2 rounded-xl hover:bg-slate-50 dark:hover:bg-slate-800/50 transition-colors"
        style={{ paddingInlineStart: depth * 20 }}
      >
        <div className="flex items-center gap-2 flex-wrap min-w-0">
          {depth > 0 && (
            <span className="text-slate-400 select-none text-xs font-mono">
              ↳
            </span>
          )}
          <p
            className="font-semibold text-sm"
            style={{
              color: loc.active
                ? "var(--fryto-charcoal)"
                : "var(--fryto-steel)",
              textDecoration: loc.active ? undefined : "line-through",
            }}
          >
            {loc.name}
          </p>
          {loc.isFacility && (
            <span className="px-1.5 py-0.5 text-[10px] font-bold rounded-md bg-sky-100 text-sky-800 dark:bg-sky-950 dark:text-sky-300">
              🏢 {t("locations.facility")}
            </span>
          )}
          {loc.storageCapability && (
            <StorageBadge requirement={loc.storageCapability} size="sm" />
          )}
          {!loc.active ? (
            <span className="text-xs text-slate-400">
              ({t("common.inactive")})
            </span>
          ) : null}
        </div>
        <div className="flex flex-wrap gap-2">
          <Button
            type="button"
            size="sm"
            variant="outline"
            onClick={() => onEdit(loc)}
          >
            {t("common.edit")}
          </Button>
          <Button
            type="button"
            size="sm"
            variant="outline"
            onClick={() => onAddChild(loc)}
          >
            {t("common.addChild")}
          </Button>
          {loc.active ? (
            <Button
              type="button"
              size="sm"
              variant="outline"
              onClick={() => onDeactivate(loc)}
            >
              {t("common.deactivate")}
            </Button>
          ) : null}
        </div>
      </div>
      {kids.length > 0 ? (
        <ul className="space-y-2">
          {kids.map((child) => (
            <LocationNode
              key={child.id}
              loc={child}
              depth={depth + 1}
              locations={locations}
              onEdit={onEdit}
              onDeactivate={onDeactivate}
              onAddChild={onAddChild}
            />
          ))}
        </ul>
      ) : null}
    </li>
  );
}

export function LocationTree({
  locations,
  showInactive,
  onEdit,
  onDeactivate,
  onAddUnderClass,
  onAddChild,
}: {
  locations: Location[];
  showInactive: boolean;
  onEdit: (loc: Location) => void;
  onDeactivate: (loc: Location) => void;
  onAddUnderClass: (zone: ZoneSlug, cls: ClassSlug) => void;
  onAddChild: (parent: Location) => void;
}) {
  const t = useT();
  const visible = showInactive ? locations : locations.filter((l) => l.active);

  return (
    <div className="space-y-6">
      {ZONE_SLUGS.map((zone) => {
        const classes = CLASS_SLUGS.filter((c) => CLASS_ZONE[c] === zone);
        return (
          <section key={zone} className="space-y-3">
            <h2
              className="text-base font-semibold"
              style={{ color: "var(--fryto-anabi)" }}
            >
              {t(ZONE_KEYS[zone])}
            </h2>
            {classes.map((cls) => {
              const roots = childrenOf(visible, zone, cls, null);
              return (
                <div
                  key={cls}
                  className="space-y-2 rounded-md border p-3"
                  style={{ borderColor: "var(--fryto-steel)" }}
                >
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <h3
                      className="text-sm font-medium"
                      style={{ color: "var(--fryto-charcoal)" }}
                    >
                      {t(CLASS_KEYS[cls])}
                    </h3>
                    <Button
                      type="button"
                      size="sm"
                      variant="outline"
                      onClick={() => onAddUnderClass(zone, cls)}
                    >
                      {t("locations.addLocation")}
                    </Button>
                  </div>
                  {roots.length === 0 ? (
                    <p
                      className="text-sm"
                      style={{ color: "var(--fryto-steel)" }}
                    >
                      {t("locations.emptyZone")}
                    </p>
                  ) : (
                    <ul className="space-y-2">
                      {roots.map((loc) => (
                        <LocationNode
                          key={loc.id}
                          loc={loc}
                          depth={0}
                          locations={visible}
                          onEdit={onEdit}
                          onDeactivate={onDeactivate}
                          onAddChild={onAddChild}
                        />
                      ))}
                    </ul>
                  )}
                </div>
              );
            })}
          </section>
        );
      })}
    </div>
  );
}
