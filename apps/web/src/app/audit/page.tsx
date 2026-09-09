"use client";

import { MOVEMENT_TYPES, type MovementType } from "@fryto/ops-core";
import { useMemo, useState } from "react";
import { TomanAmount } from "@/components/currency";
import { useLocale, useT } from "@/components/i18n/locale-provider";
import { AppShell } from "@/components/ops/app-shell";
import { useOpsChrome } from "@/components/ops/ops-chrome";
import { useOps } from "@/components/ops/ops-provider";
import { displayItemName, type MessageKey } from "@/i18n";

const fieldClass =
  "mt-1 w-full rounded-md border px-3 py-2 text-base outline-none";
const fieldStyle = {
  borderColor: "var(--fryto-steel)",
  color: "var(--fryto-charcoal)",
  background: "var(--fryto-white)",
} as const;

const MOVEMENT_KEYS: Record<MovementType, MessageKey> = {
  receive: "movement.receive",
  intake: "movement.intake",
  transfer: "movement.transfer",
  waste: "movement.waste",
  adjust: "movement.adjust",
  issue: "movement.issue",
  usage: "movement.usage",
};

export default function AuditPage() {
  const { state, ready } = useOps();
  const { filtersOpen } = useOpsChrome();
  const t = useT();
  const { locale } = useLocale();
  const [dateFrom, setDateFrom] = useState("");
  const [dateTo, setDateTo] = useState("");
  const [type, setType] = useState<"" | MovementType>("");
  const [itemId, setItemId] = useState("");
  const [actor, setActor] = useState("");

  const items = useMemo(
    () =>
      [...state.items].sort((a, b) =>
        displayItemName(a, locale).localeCompare(
          displayItemName(b, locale),
          locale,
        ),
      ),
    [state.items, locale],
  );
  const itemName = useMemo(
    () => new Map(state.items.map((i) => [i.id, displayItemName(i, locale)])),
    [state.items, locale],
  );
  const locName = useMemo(
    () => new Map(state.locations.map((l) => [l.id, l.name])),
    [state.locations],
  );

  const filtered = useMemo(() => {
    return [...state.movements]
      .filter((m) => {
        if (type && m.type !== type) return false;
        if (itemId && m.itemId !== itemId) return false;
        if (actor) {
          const q = actor.toLowerCase();
          if (
            !m.actorLabel.toLowerCase().includes(q) &&
            !m.actorRole.toLowerCase().includes(q)
          ) {
            return false;
          }
        }
        if (dateFrom) {
          if (m.createdAt.slice(0, 10) < dateFrom) return false;
        }
        if (dateTo) {
          if (m.createdAt.slice(0, 10) > dateTo) return false;
        }
        return true;
      })
      .sort((a, b) => b.createdAt.localeCompare(a.createdAt));
  }, [state.movements, type, itemId, actor, dateFrom, dateTo]);

  return (
    <AppShell>
      {!ready ? (
        <p style={{ color: "var(--fryto-steel)" }}>{t("common.loading")}</p>
      ) : (
        <>
          {filtersOpen ? (
            <div className="grid gap-3 sm:grid-cols-2">
              <label
                className="block text-sm font-medium"
                style={{ color: "var(--fryto-charcoal)" }}
              >
                {t("audit.fromDate")}
                <input
                  className={fieldClass}
                  style={fieldStyle}
                  type="date"
                  value={dateFrom}
                  onChange={(e) => setDateFrom(e.target.value)}
                />
              </label>
              <label
                className="block text-sm font-medium"
                style={{ color: "var(--fryto-charcoal)" }}
              >
                {t("audit.toDate")}
                <input
                  className={fieldClass}
                  style={fieldStyle}
                  type="date"
                  value={dateTo}
                  onChange={(e) => setDateTo(e.target.value)}
                />
              </label>
              <label
                className="block text-sm font-medium"
                style={{ color: "var(--fryto-charcoal)" }}
              >
                {t("audit.type")}
                <select
                  className={fieldClass}
                  style={fieldStyle}
                  value={type}
                  onChange={(e) => setType(e.target.value as "" | MovementType)}
                >
                  <option value="">{t("common.all")}</option>
                  {MOVEMENT_TYPES.map((mt) => (
                    <option key={mt} value={mt}>
                      {t(MOVEMENT_KEYS[mt])}
                    </option>
                  ))}
                </select>
              </label>
              <label
                className="block text-sm font-medium"
                style={{ color: "var(--fryto-charcoal)" }}
              >
                {t("audit.item")}
                <select
                  className={fieldClass}
                  style={fieldStyle}
                  value={itemId}
                  onChange={(e) => setItemId(e.target.value)}
                >
                  <option value="">{t("common.all")}</option>
                  {items.map((i) => (
                    <option key={i.id} value={i.id}>
                      {displayItemName(i, locale)}
                    </option>
                  ))}
                </select>
              </label>
              <label
                className="block text-sm font-medium sm:col-span-2"
                style={{ color: "var(--fryto-charcoal)" }}
              >
                {t("audit.actor")}
                <input
                  className={fieldClass}
                  style={fieldStyle}
                  value={actor}
                  onChange={(e) => setActor(e.target.value)}
                  placeholder={t("audit.actorPlaceholder")}
                />
              </label>
            </div>
          ) : null}

          {filtered.length === 0 ? (
            <p style={{ color: "var(--fryto-steel)" }}>{t("audit.noMatch")}</p>
          ) : (
            <ul
              className="divide-y"
              style={{ borderColor: "var(--fryto-steel)" }}
            >
              {filtered.map((m) => (
                <li
                  key={m.id}
                  className="space-y-1 py-3"
                  style={{ borderColor: "var(--fryto-steel)" }}
                >
                  <p
                    className="font-medium"
                    style={{ color: "var(--fryto-charcoal)" }}
                  >
                    {t(MOVEMENT_KEYS[m.type])} ·{" "}
                    {itemName.get(m.itemId) ?? m.itemId} ·{" "}
                    {t("audit.qty", { n: m.qty })}
                  </p>
                  <p
                    className="text-sm"
                    style={{ color: "var(--fryto-steel)" }}
                  >
                    {m.fromLocationId
                      ? t("audit.from", {
                          name:
                            locName.get(m.fromLocationId) ?? m.fromLocationId,
                        })
                      : null}
                    {m.fromLocationId && m.toLocationId ? " → " : null}
                    {m.toLocationId
                      ? t("audit.to", {
                          name: locName.get(m.toLocationId) ?? m.toLocationId,
                        })
                      : null}
                    {m.reasonCode ? ` · ${m.reasonCode}` : ""}
                  </p>
                  {m.unitPrice !== undefined || m.lineTotal !== undefined ? (
                    <p
                      className="flex flex-wrap items-center gap-x-2 gap-y-1 text-sm"
                      style={{ color: "var(--fryto-steel)" }}
                    >
                      {m.unitPrice !== undefined ? (
                        <TomanAmount amountToman={m.unitPrice} size="0.85em" />
                      ) : null}
                      {m.lineTotal !== undefined ? (
                        <TomanAmount amountToman={m.lineTotal} size="0.85em" />
                      ) : null}
                    </p>
                  ) : null}
                  <p
                    className="text-xs"
                    style={{ color: "var(--fryto-steel)" }}
                  >
                    {new Date(m.createdAt).toLocaleString()} · {m.actorLabel} (
                    {m.actorRole})
                  </p>
                </li>
              ))}
            </ul>
          )}
        </>
      )}
    </AppShell>
  );
}
