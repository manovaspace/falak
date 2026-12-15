"use client";

import type { Member, OffboardingChecklist } from "@falak/core/api/generated";
import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import type { Locale, MessageKey } from "../../../lib/i18n";
import { memberDisplayName } from "../../../lib/members";
import { memberOffboardingQueryOptions } from "../api/members";
import type { OffboardingIntent } from "./OffboardingSheet";

export function offboardingConfirmOptions(
  member: Member,
  intent: "suspend" | "remove",
  locale: Locale,
  t: (key: MessageKey) => string,
) {
  return intent === "suspend"
    ? {
        title: t("memberSuspendTitle"),
        body: t("memberSuspendBody"),
        confirmLabel: t("memberSuspendConfirm"),
        tone: "warning" as const,
      }
    : {
        title: t("memberRemoveTitle"),
        body: t("memberRemoveBody").replace(
          "{name}",
          memberDisplayName(member, locale),
        ),
        confirmLabel: t("memberRemoveConfirm"),
        tone: "danger" as const,
      };
}

export type OffboardingTarget = {
  member: Member;
  intent: OffboardingIntent;
  initialChecklist?: OffboardingChecklist;
};

export function useOffboardingTarget(
  locale: Locale,
  t: (key: MessageKey) => string,
) {
  const queryClient = useQueryClient();
  const [target, setTarget] = useState<OffboardingTarget | null>(null);

  async function openBeforeDestructive(
    member: Member,
    intent: "suspend" | "remove",
  ): Promise<boolean> {
    try {
      const checklist = await queryClient.fetchQuery(
        memberOffboardingQueryOptions(member.subject),
      );
      if (checklist.total_open > 0) {
        setTarget({ member, intent, initialChecklist: checklist });
        return true;
      }
    } catch {
      // Fall back to direct confirm if offboarding summary is unavailable.
    }
    return false;
  }

  return {
    target,
    openInspect: (member: Member) => setTarget({ member, intent: "inspect" }),
    openBeforeDestructive,
    confirmAndRun: async (
      member: Member,
      intent: "suspend" | "remove",
      confirm: (
        opts: ReturnType<typeof offboardingConfirmOptions>,
      ) => Promise<boolean>,
      run: () => Promise<void>,
    ) => {
      if (await confirm(offboardingConfirmOptions(member, intent, locale, t))) {
        await run();
      }
    },
    close: () => setTarget(null),
  };
}
