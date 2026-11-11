"use client";

import ModuleHomeGrid from "../../../components/ModuleHomeGrid";
import { useCanManagePeople } from "../../../components/people/people-provider";
import { useI18n } from "../../../lib/i18n";
import people from "../../../modules/people/manifest";

export default function PeopleOverviewRoute() {
  const canManagePeople = useCanManagePeople();
  const { t } = useI18n();

  if (!canManagePeople) {
    return (
      <p className="mx-auto max-w-3xl rounded-lg border border-border bg-card p-4 text-sm text-muted-foreground">
        {t("peopleStaffDenied")}
      </p>
    );
  }

  return (
    <div className="mx-auto max-w-5xl">
      <ModuleHomeGrid manifest={people} />
    </div>
  );
}
