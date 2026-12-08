"use client";

import type {
  HandoverItemRef,
  Member,
  OffboardingChecklist,
} from "@falak/core/api/generated";
import {
  Alert,
  AlertDescription,
  Button,
  Card,
  CardContent,
  CardHeader,
  CardTitle,
  Checkbox,
  Combobox,
  type ComboboxOption,
  Field,
  Skeleton,
} from "@manovaspace/ui";
import { Textarea } from "@manovaspace/ui/experimental";
import { useMemo, useState } from "react";
import { InlineLoadError } from "../../../components/InlineLoadError";
import ResponsiveSheet from "../../../components/Sheet";
import { useI18n } from "../../../lib/i18n";
import { memberDisplayName } from "../../../lib/members";
import {
  useHandoverMemberOffboarding,
  useMemberOffboarding,
  useMemberScan,
} from "../api/members";
import { OffboardingChecklistCards } from "./OffboardingChecklistCards";

export type OffboardingIntent = "suspend" | "remove" | "inspect";

function itemKey(kind: HandoverItemRef["kind"], id: string) {
  return `${kind}:${id}`;
}

export function OffboardingSheet({
  member,
  intent,
  initialChecklist,
  onProceed,
  onClose,
}: {
  member: Member;
  intent: OffboardingIntent;
  initialChecklist?: OffboardingChecklist;
  onProceed: (intent: "suspend" | "remove") => void;
  onClose: () => void;
}) {
  const { t, locale, localizeDigits } = useI18n();
  const checklistQuery = useMemberOffboarding(member.subject, initialChecklist);
  const handover = useHandoverMemberOffboarding(member.subject);
  const activeMembersQuery = useMemberScan("");

  // "Select all" is unchecked by default (M3 answer 10).
  const [selected, setSelected] = useState<Set<string>>(() => new Set());
  const [toSubject, setToSubject] = useState("");
  const [reason, setReason] = useState("");
  const [handoverError, setHandoverError] = useState<string | null>(null);
  const [handoverNotice, setHandoverNotice] = useState<string | null>(null);

  const checklist = checklistQuery.data;
  const displayName = memberDisplayName(member, locale);

  const allItems = useMemo<HandoverItemRef[]>(() => {
    if (!checklist) return [];
    return [
      ...checklist.petty_cash_accounts.map((a) => ({
        kind: "petty_cash" as const,
        id: a.id,
      })),
      ...checklist.drafts.map((d) => ({ kind: "draft" as const, id: d.id })),
      ...checklist.discrepancies.map((d) => ({
        kind: "discrepancy" as const,
        id: d.id,
      })),
      ...checklist.cheques.map((c) => ({ kind: "cheque" as const, id: c.id })),
      ...checklist.assets.map((a) => ({ kind: "asset" as const, id: a.id })),
    ];
  }, [checklist]);

  const targetOptions = useMemo<ComboboxOption[]>(() => {
    const members = activeMembersQuery.data ?? [];
    return members
      .filter((m) => m.status === "active" && m.subject !== member.subject)
      .map((m) => ({
        value: m.subject,
        label: memberDisplayName(m, locale),
        description: m.phone || m.email || undefined,
      }));
  }, [activeMembersQuery.data, member.subject, locale]);

  function toggleItem(ref: HandoverItemRef, checked: boolean) {
    const key = itemKey(ref.kind, ref.id);
    setSelected((prev) => {
      const next = new Set(prev);
      if (checked) next.add(key);
      else next.delete(key);
      return next;
    });
  }

  function toggleAll(checked: boolean) {
    if (!checked) {
      setSelected(new Set());
      return;
    }
    setSelected(new Set(allItems.map((i) => itemKey(i.kind, i.id))));
  }

  async function handleHandover() {
    if (!toSubject || selected.size === 0) return;
    setHandoverError(null);
    setHandoverNotice(null);
    const items = allItems.filter((i) => selected.has(itemKey(i.kind, i.id)));
    try {
      await handover.mutateAsync({
        to_subject: toSubject,
        reason: reason.trim() || undefined,
        items,
      });
      setSelected(new Set());
      setReason("");
      setHandoverNotice(t("offboardingHandoverSuccess"));
    } catch {
      setHandoverError(t("listLoadFailed"));
    }
  }

  const totalOpen = checklist?.total_open ?? 0;
  const allChecked =
    allItems.length > 0 &&
    allItems.every((i) => selected.has(itemKey(i.kind, i.id)));

  const subtitle = checklist
    ? t("offboardingSubtitleCount").replace(
        "{count}",
        localizeDigits(String(totalOpen)),
      )
    : undefined;

  return (
    <ResponsiveSheet
      variant="full"
      title={t("offboardingTitle").replace("{name}", displayName)}
      subtitle={subtitle}
      onClose={onClose}
      footer={
        <div className="flex w-full items-center justify-between gap-2">
          <Button type="button" variant="outline" onClick={onClose}>
            {t("close")}
          </Button>
          {intent !== "inspect" && (
            <Button
              type="button"
              variant="destructive"
              onClick={() => onProceed(intent)}
            >
              {intent === "suspend"
                ? t("offboardingProceedSuspend")
                : t("offboardingProceedRemove")}
            </Button>
          )}
        </div>
      }
    >
      {checklistQuery.isLoading ? (
        <div className="space-y-3">
          {["o1", "o2", "o3"].map((id) => (
            <div key={id} className="h-20 w-full">
              <Skeleton className="w-full" />
            </div>
          ))}
        </div>
      ) : checklistQuery.isError || !checklist ? (
        <InlineLoadError
          message={t("listLoadFailed")}
          onRetry={() => void checklistQuery.refetch()}
        />
      ) : totalOpen === 0 ? (
        <Alert>
          <AlertDescription>{t("offboardingNoOpenItems")}</AlertDescription>
        </Alert>
      ) : (
        <div className="space-y-4">
          <Alert>
            <AlertDescription>{t("offboardingWarningBanner")}</AlertDescription>
          </Alert>

          {handoverNotice && (
            <Alert>
              <AlertDescription>{handoverNotice}</AlertDescription>
            </Alert>
          )}
          {handoverError && (
            <Alert variant="destructive">
              <AlertDescription>{handoverError}</AlertDescription>
            </Alert>
          )}

          <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
            <div className="space-y-3">
              <label
                htmlFor="offboarding-select-all"
                className="flex items-center gap-2 text-sm font-medium"
              >
                <Checkbox
                  id="offboarding-select-all"
                  checked={allChecked}
                  onCheckedChange={(v) => toggleAll(v === true)}
                />
                <span>{t("offboardingSelectAll")}</span>
              </label>

              <OffboardingChecklistCards
                checklist={checklist}
                selected={selected}
                onToggleItem={toggleItem}
                t={t}
                localizeDigits={localizeDigits}
              />
            </div>

            <Card>
              <CardHeader>
                <CardTitle>
                  <span className="text-base">
                    {t("offboardingHandoverCardTitle")}
                  </span>
                </CardTitle>
              </CardHeader>
              <CardContent>
                <div className="space-y-4">
                  <Field label={t("offboardingHandoverTo")}>
                    <Combobox
                      trigger="button"
                      aria-label={t("offboardingHandoverTo")}
                      placeholder={t("offboardingHandoverPickMember")}
                      searchPlaceholder={t("search")}
                      emptyText={t("membersEmpty")}
                      options={targetOptions}
                      value={toSubject}
                      onChange={setToSubject}
                      locale={locale === "fa" ? "fa-IR" : "en-US"}
                    />
                  </Field>

                  <Field label={t("offboardingHandoverReason")}>
                    <Textarea
                      value={reason}
                      onChange={(e) => setReason(e.target.value)}
                      rows={3}
                    />
                  </Field>

                  <Button
                    type="button"
                    className="w-full"
                    disabled={
                      !toSubject || selected.size === 0 || handover.isPending
                    }
                    onClick={() => void handleHandover()}
                  >
                    {t("offboardingHandoverSubmit")}
                  </Button>
                </div>
              </CardContent>
            </Card>
          </div>
        </div>
      )}
    </ResponsiveSheet>
  );
}
