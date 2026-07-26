"use client";

import type { Location } from "@fryto/ops-core";

import {
  CLASS_LABELS,
  CLASS_SLUGS,
  CLASS_ZONE,
  type ClassSlug,
  ZONE_LABELS,
  ZONE_SLUGS,
  type ZoneSlug,
} from "@fryto/ops-core";
import { Button } from "@manovaspace/ui";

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
  const kids = childrenOf(locations, loc.zoneSlug, loc.classSlug, loc.id);

  return (
    <li className="space-y-2">
      <div
        className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between"
        style={{ paddingInlineStart: depth * 12 }}
      >
        <div>
          <p
            className="font-medium"
            style={{
              color: loc.active
                ? "var(--fryto-charcoal)"
                : "var(--fryto-steel)",
              textDecoration: loc.active ? undefined : "line-through",
            }}
          >
            {loc.name}
          </p>
          {!loc.active ? (
            <p className="text-xs" style={{ color: "var(--fryto-steel)" }}>
              inactive
            </p>
          ) : null}
        </div>
        <div className="flex flex-wrap gap-2">
          <Button
            type="button"
            size="sm"
            variant="outline"
            onClick={() => onEdit(loc)}
          >
            Edit
          </Button>
          <Button
            type="button"
            size="sm"
            variant="outline"
            onClick={() => onAddChild(loc)}
          >
            Add child
          </Button>
          {loc.active ? (
            <Button
              type="button"
              size="sm"
              variant="outline"
              onClick={() => onDeactivate(loc)}
            >
              Deactivate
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
              {ZONE_LABELS[zone]}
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
                      {CLASS_LABELS[cls]}
                    </h3>
                    <Button
                      type="button"
                      size="sm"
                      variant="outline"
                      onClick={() => onAddUnderClass(zone, cls)}
                    >
                      Add location
                    </Button>
                  </div>
                  {roots.length === 0 ? (
                    <p
                      className="text-sm"
                      style={{ color: "var(--fryto-steel)" }}
                    >
                      No named locations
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
