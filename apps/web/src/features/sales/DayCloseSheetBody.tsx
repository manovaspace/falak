"use client";

import type {
  DayClose,
  PaymentMethodAccount,
  SalesChannel,
  SalesPaymentMethod,
  Site,
} from "@falak/core/api/generated";
import { Skeleton } from "@manovaspace/ui";
import type { MessageKey } from "../../lib/i18n";
import type { PersonOption } from "./api/people";
import DayCloseCashBox from "./DayCloseCashBox";
import DayCloseClosedArtifacts, {
  DayCloseReopenedBanner,
} from "./DayCloseClosedArtifacts";
import DayCloseContextFields from "./DayCloseContextFields";
import DayCloseSalesSection from "./DayCloseSalesSection";
import DayCloseSheetAlert from "./DayCloseSheetAlert";
import DayCloseTips from "./DayCloseTips";
import type { DayCloseDraft } from "./model/day-close-draft";

export function DayCloseSheetSkeleton() {
  return (
    <div className="flex flex-col gap-3" aria-busy="true">
      <div className="flex h-12 w-full overflow-hidden rounded-xl">
        <Skeleton className="w-full" />
      </div>
      <div className="flex h-32 w-full overflow-hidden rounded-xl">
        <Skeleton className="w-full" />
      </div>
      <div className="grid gap-4 md:grid-cols-2">
        <div className="flex h-40 w-full overflow-hidden rounded-xl">
          <Skeleton className="w-full" />
        </div>
        <div className="flex h-40 w-full overflow-hidden rounded-xl">
          <Skeleton className="w-full" />
        </div>
      </div>
    </div>
  );
}

export type DayCloseSheetBodyProps = {
  draft: DayCloseDraft;
  onChange: (next: DayCloseDraft) => void;
  record: DayClose | null;
  sites: Site[];
  cutoff: string | null;
  siteId: string;
  editable: boolean;
  canFixMapping: boolean;
  channels: SalesChannel[];
  paymentMethods: SalesPaymentMethod[];
  mappings: PaymentMethodAccount[];
  people: PersonOption[];
  error: MessageKey | null;
  unmappedTarget: string | null;
  conflict: boolean;
  savedNotice: MessageKey | null;
  onChooseSite: (id: string) => void;
  onReloadConflict: () => void;
  onOpenExisting: () => void;
};

/** Detail form sections inside the day-close sheet. */
export default function DayCloseSheetBody({
  draft,
  onChange,
  record,
  sites,
  cutoff,
  siteId,
  editable,
  canFixMapping,
  channels,
  paymentMethods,
  mappings,
  people,
  error,
  unmappedTarget,
  conflict,
  savedNotice,
  onChooseSite,
  onReloadConflict,
  onOpenExisting,
}: DayCloseSheetBodyProps) {
  return (
    <div className="flex flex-col gap-4">
      {record?.reopen_reason && record.status === "open" && (
        <DayCloseReopenedBanner reason={record.reopen_reason} />
      )}
      <DayCloseSheetAlert
        error={error}
        unmappedTarget={unmappedTarget}
        conflict={conflict}
        canFixMapping={canFixMapping}
        siteId={siteId}
        savedNotice={savedNotice}
        onReloadConflict={onReloadConflict}
        onOpenExisting={onOpenExisting}
      />
      <DayCloseContextFields
        draft={draft}
        record={record}
        sites={sites}
        cutoff={cutoff}
        onChooseSite={onChooseSite}
        onDateChange={(next) => onChange({ ...draft, businessDate: next })}
      />
      <DayCloseSalesSection
        draft={draft}
        onChange={onChange}
        editable={editable}
        channels={channels}
        paymentMethods={paymentMethods}
        mappings={mappings}
        siteId={siteId}
        canFixMapping={canFixMapping}
      />
      <div className="grid gap-4 md:grid-cols-2">
        <DayCloseCashBox
          draft={draft}
          onChange={onChange}
          editable={editable}
          record={record}
        />
        <DayCloseTips
          draft={draft}
          onChange={onChange}
          editable={editable}
          record={record}
          paymentMethods={paymentMethods}
          people={people}
        />
      </div>
      {record?.status === "closed" && (
        <DayCloseClosedArtifacts record={record} />
      )}
    </div>
  );
}
