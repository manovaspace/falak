"use client";

import type {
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
import type { MessageKey } from "../../../lib/i18n";

function itemKey(kind: HandoverItemRef["kind"], id: string) {
  return `${kind}:${id}`;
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
        <CardTitle>
          <span className="text-base">{title}</span>
        </CardTitle>
      </CardHeader>
      <CardContent>
        <RowList variant="flush">{children}</RowList>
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
                  <Checkbox
                    checked={selected.has(itemKey(ref.kind, ref.id))}
                    onCheckedChange={(v) => onToggleItem(ref, v === true)}
                    aria-label={acc.label}
                  />
                }
                trailing={
                  <span className="tabular-nums text-sm">
                    {localizeDigits(
                      String(Math.trunc(acc.balance_minor_units / 10)),
                    )}{" "}
                    {acc.currency}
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
                  <Checkbox
                    checked={selected.has(itemKey(ref.kind, ref.id))}
                    onCheckedChange={(v) => onToggleItem(ref, v === true)}
                    aria-label={label}
                  />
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
            return (
              <Row
                key={disc.id}
                leading={
                  <Checkbox
                    checked={selected.has(itemKey(ref.kind, ref.id))}
                    onCheckedChange={(v) => onToggleItem(ref, v === true)}
                    aria-label={disc.kind}
                  />
                }
                trailing={
                  <span className="tabular-nums text-sm">
                    {localizeDigits(disc.difference)} {disc.unit}
                  </span>
                }
              >
                {disc.kind}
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
                  <Checkbox
                    checked={selected.has(itemKey(ref.kind, ref.id))}
                    onCheckedChange={(v) => onToggleItem(ref, v === true)}
                    aria-label={c.id}
                  />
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
                  <Checkbox
                    checked={selected.has(itemKey(ref.kind, ref.id))}
                    onCheckedChange={(v) => onToggleItem(ref, v === true)}
                    aria-label={a.id}
                  />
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
