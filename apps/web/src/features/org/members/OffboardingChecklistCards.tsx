"use client";

import type {
  DiscrepancyKind,
  HandoverItemRef,
  OffboardingChecklist,
} from "@falak/core/api/generated";
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
  Checkbox,
  Row,
  RowList,
} from "@manovaspace/ui";
import Link from "next/link";
import type { MessageKey } from "../../../lib/i18n";
import { minorUnitsToToman } from "../../../lib/payment-rules";
import {
  discrepancyHref,
  discrepancyModuleForKind,
  kindLabelKey,
} from "../../discrepancies";

function itemKey(kind: HandoverItemRef["kind"], id: string) {
  return `${kind}:${id}`;
}

function currencyLabel(
  currency: string,
  t: (key: MessageKey) => string,
): string {
  return (currency.trim().toUpperCase() || "IRR") === "IRR"
    ? t("toman")
    : currency;
}

function ChecklistGroupCard({
  title,
  children,
}: {
  title: string;
  children: React.ReactNode;
}) {
  return (
    <Card>
      <CardHeader>
        <CardTitle>{title}</CardTitle>
      </CardHeader>
      <CardContent>
        <RowList variant="inset">{children}</RowList>
      </CardContent>
    </Card>
  );
}

export function OffboardingChecklistCards({
  checklist,
  selected,
  onToggleItem,
  t,
  localizeDigits,
}: {
  checklist: OffboardingChecklist;
  selected: ReadonlySet<string>;
  onToggleItem: (ref: HandoverItemRef, checked: boolean) => void;
  t: (key: MessageKey) => string;
  localizeDigits: (s: string) => string;
}) {
  return (
    <>
      {checklist.petty_cash_accounts.length > 0 && (
        <ChecklistGroupCard title={t("offboardingPettyCash")}>
          {checklist.petty_cash_accounts.map((acc) => {
            const ref: HandoverItemRef = { kind: "petty_cash", id: acc.id };
            return (
              <Row
                key={acc.id}
                leading={
                  <label
                    htmlFor={`offboarding-${ref.kind}-${ref.id}`}
                    className="flex min-h-11 min-w-11 items-center justify-center"
                  >
                    <Checkbox
                      id={`offboarding-${ref.kind}-${ref.id}`}
                      checked={selected.has(itemKey(ref.kind, ref.id))}
                      onCheckedChange={(v) => onToggleItem(ref, v === true)}
                      aria-label={acc.label}
                    />
                  </label>
                }
                trailing={
                  <span className="tabular-nums text-sm">
                    {localizeDigits(
                      String(minorUnitsToToman(acc.balance_minor_units)),
                    )}{" "}
                    {currencyLabel(acc.currency, t)}
                  </span>
                }
              >
                {acc.label}
              </Row>
            );
          })}
        </ChecklistGroupCard>
      )}

      {checklist.drafts.length > 0 && (
        <ChecklistGroupCard title={t("offboardingDrafts")}>
          {checklist.drafts.map((draft) => {
            const ref: HandoverItemRef = { kind: "draft", id: draft.id };
            const label = draft.title?.trim() || t("offboardingUntitledDraft");
            return (
              <Row
                key={draft.id}
                leading={
                  <label
                    htmlFor={`offboarding-${ref.kind}-${ref.id}`}
                    className="flex min-h-11 min-w-11 items-center justify-center"
                  >
                    <Checkbox
                      id={`offboarding-${ref.kind}-${ref.id}`}
                      checked={selected.has(itemKey(ref.kind, ref.id))}
                      onCheckedChange={(v) => onToggleItem(ref, v === true)}
                      aria-label={label}
                    />
                  </label>
                }
                trailing={
                  draft.entered_amount ? (
                    <span className="tabular-nums text-sm">
                      {localizeDigits(draft.entered_amount)}
                    </span>
                  ) : undefined
                }
              >
                {label}
              </Row>
            );
          })}
        </ChecklistGroupCard>
      )}

      {checklist.discrepancies.length > 0 && (
        <ChecklistGroupCard title={t("offboardingDiscrepancies")}>
          {checklist.discrepancies.map((disc) => {
            const ref: HandoverItemRef = { kind: "discrepancy", id: disc.id };
            const kindLabel = t(kindLabelKey(disc.kind as DiscrepancyKind));
            return (
              <Row
                key={disc.id}
                leading={
                  <label
                    htmlFor={`offboarding-${ref.kind}-${ref.id}`}
                    className="flex min-h-11 min-w-11 items-center justify-center"
                  >
                    <Checkbox
                      id={`offboarding-${ref.kind}-${ref.id}`}
                      checked={selected.has(itemKey(ref.kind, ref.id))}
                      onCheckedChange={(v) => onToggleItem(ref, v === true)}
                      aria-label={kindLabel}
                    />
                  </label>
                }
                trailing={
                  <span className="tabular-nums text-sm">
                    {localizeDigits(disc.difference)} {disc.unit}
                  </span>
                }
              >
                <Link
                  href={discrepancyHref(
                    discrepancyModuleForKind(disc.kind as DiscrepancyKind),
                    disc.id,
                  )}
                  className="text-foreground underline-offset-4 hover:underline"
                >
                  {kindLabel}
                </Link>
              </Row>
            );
          })}
        </ChecklistGroupCard>
      )}

      {checklist.cheques.length > 0 && (
        <ChecklistGroupCard title={t("offboardingCheques")}>
          {checklist.cheques.map((c) => {
            const ref: HandoverItemRef = { kind: "cheque", id: c.id };
            return (
              <Row
                key={c.id}
                leading={
                  <label
                    htmlFor={`offboarding-${ref.kind}-${ref.id}`}
                    className="flex min-h-11 min-w-11 items-center justify-center"
                  >
                    <Checkbox
                      id={`offboarding-${ref.kind}-${ref.id}`}
                      checked={selected.has(itemKey(ref.kind, ref.id))}
                      onCheckedChange={(v) => onToggleItem(ref, v === true)}
                      aria-label={t("offboardingChequeItem").replace(
                        "{id}",
                        c.id,
                      )}
                    />
                  </label>
                }
              >
                {c.id}
              </Row>
            );
          })}
        </ChecklistGroupCard>
      )}

      {checklist.assets.length > 0 && (
        <ChecklistGroupCard title={t("offboardingAssets")}>
          {checklist.assets.map((a) => {
            const ref: HandoverItemRef = { kind: "asset", id: a.id };
            return (
              <Row
                key={a.id}
                leading={
                  <label
                    htmlFor={`offboarding-${ref.kind}-${ref.id}`}
                    className="flex min-h-11 min-w-11 items-center justify-center"
                  >
                    <Checkbox
                      id={`offboarding-${ref.kind}-${ref.id}`}
                      checked={selected.has(itemKey(ref.kind, ref.id))}
                      onCheckedChange={(v) => onToggleItem(ref, v === true)}
                      aria-label={t("offboardingAssetItem").replace(
                        "{id}",
                        a.id,
                      )}
                    />
                  </label>
                }
              >
                {a.id}
              </Row>
            );
          })}
        </ChecklistGroupCard>
      )}
    </>
  );
}
