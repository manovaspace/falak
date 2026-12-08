"use client";

import AttentionStrip from "../../components/AttentionStrip";
import ModuleHomeGrid, { ModuleHome } from "../../components/ModuleHomeGrid";
import { useI18n } from "../../lib/i18n";
import people from "../../modules/people/manifest";
import { useAttention } from "../attention";
import { useCanManagePeople } from "./people-provider";

export function PeopleHomePage() {
  const canManagePeople = useCanManagePeople();
  const attention = useAttention("people");
  const { t } = useI18n();

  if (!canManagePeople) {
    return (
      <p className="mx-auto max-w-3xl rounded-lg border border-border bg-card p-4 text-sm text-muted-foreground">
        {t("peopleStaffDenied")}
      </p>
    );
  }

  return (
    <ModuleHome>
      <AttentionStrip
        entries={attention.entries}
        loadFailed={attention.loadFailed}
        onRetry={attention.retry}
      />
      <ModuleHomeGrid manifest={people} />
    </ModuleHome>
  );
}
