"use client";

import type { Site } from "@falak/core/api/generated";
import {
  Alert,
  AlertDescription,
  Button,
  EmptyState,
  Field,
  Input,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import { WheelDatePicker } from "@manovaspace/ui/experimental";
import { useEffect, useMemo, useState } from "react";
import ResponsiveSheet from "../../../components/Sheet";
import { useI18n } from "../../../lib/i18n";
import { currentJalaliMonthRange } from "../../../lib/people/jalali-period";
import { apiErrorMessageKey } from "../../../shared/errors";
import {
  useHourlyDailyStaffLookup,
  useRecordWorkLog,
  useWorkLogPartyDetail,
} from "../api/work-logs";
import {
  computeMinutes,
  isValidShifts,
  workLogErrorKey,
} from "./model/work-log-helpers";

/** Sheet to record an hourly (minutes) or daily (shifts) work log at a site. */
export function WorkLogRecordSheet({
  open,
  onClose,
  period,
  sites,
  initialSiteId,
}: {
  open: boolean;
  onClose: () => void;
  period: string;
  sites: Site[];
  initialSiteId: string;
}) {
  if (!open) return null;
  return (
    <WorkLogRecordBody
      onClose={onClose}
      period={period}
      sites={sites}
      initialSiteId={initialSiteId}
    />
  );
}

function WorkLogRecordBody({
  onClose,
  period,
  sites,
  initialSiteId,
}: {
  onClose: () => void;
  period: string;
  sites: Site[];
  initialSiteId: string;
}) {
  const { locale, t } = useI18n();
  const [siteId, setSiteId] = useState(
    () => initialSiteId || sites[0]?.id || "",
  );
  const [engagementType, setEngagementType] = useState<"hourly" | "daily">(
    "hourly",
  );
  const [partyId, setPartyId] = useState("");
  const [logDate, setLogDate] = useState(() => currentJalaliMonthRange().from);
  const [hours, setHours] = useState("8");
  const [minutes, setMinutes] = useState("0");
  const [shifts, setShifts] = useState(1);
  const [note, setNote] = useState("");
  const [validationError, setValidationError] = useState<string | null>(null);
  const [submitError, setSubmitError] = useState<string | null>(null);

  const staffLookup = useHourlyDailyStaffLookup(
    siteId,
    engagementType,
    Boolean(siteId),
  );
  const staffItems = staffLookup.data?.items ?? [];

  useEffect(() => {
    if (staffItems.length > 0 && !staffItems.some((p) => p.id === partyId)) {
      setPartyId(staffItems[0]!.id);
    } else if (staffItems.length === 0) {
      setPartyId("");
    }
  }, [staffItems, partyId]);

  const partyDetail = useWorkLogPartyDetail(partyId);

  const engagement = useMemo(() => {
    const list = partyDetail.data?.engagements ?? [];
    return (
      list.find(
        (e) => e.type === engagementType && (!siteId || e.site_id === siteId),
      ) ?? list.find((e) => e.type === engagementType)
    );
  }, [partyDetail.data?.engagements, engagementType, siteId]);

  const recordMutation = useRecordWorkLog(period);

  const handleSubmit = async () => {
    setValidationError(null);
    setSubmitError(null);
    if (!siteId || !partyId || !engagement?.id || !logDate) return;

    if (engagementType === "hourly") {
      const totalMinutes = computeMinutes(hours, minutes);
      if (totalMinutes === null) {
        setValidationError(t("workLogMinutesRange"));
        return;
      }
      try {
        await recordMutation.mutateAsync({
          engagement_id: engagement.id,
          party_id: partyId,
          site_id: siteId,
          log_date: logDate,
          minutes: totalMinutes,
          note: note.trim() ? note.trim() : null,
        });
        onClose();
      } catch (err) {
        const key = workLogErrorKey(err);
        setSubmitError(key ? t(key) : t(apiErrorMessageKey(err)));
      }
    } else {
      if (!isValidShifts(shifts)) {
        setValidationError(t("workLogShiftsRange"));
        return;
      }
      try {
        await recordMutation.mutateAsync({
          engagement_id: engagement.id,
          party_id: partyId,
          site_id: siteId,
          log_date: logDate,
          shifts,
          note: note.trim() ? note.trim() : null,
        });
        onClose();
      } catch (err) {
        const key = workLogErrorKey(err);
        setSubmitError(key ? t(key) : t(apiErrorMessageKey(err)));
      }
    }
  };

  return (
    <ResponsiveSheet open onClose={onClose} title={t("workLogRecord")}>
      <div className="flex flex-col gap-4">
        {submitError && (
          <Alert variant="destructive">
            <AlertDescription>{submitError}</AlertDescription>
          </Alert>
        )}

        {sites.length > 1 && (
          <Field label={t("workLogSite")} htmlFor="worklog-site">
            <Select value={siteId} onValueChange={setSiteId}>
              <SelectTrigger id="worklog-site">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {sites.map((site) => (
                  <SelectItem key={site.id} value={site.id}>
                    {site.name}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </Field>
        )}

        <div className="flex items-center gap-2">
          <Button
            type="button"
            size="touch"
            variant={engagementType === "hourly" ? "default" : "outline"}
            onClick={() => setEngagementType("hourly")}
          >
            {t("workLogHourly")}
          </Button>
          <Button
            type="button"
            size="touch"
            variant={engagementType === "daily" ? "default" : "outline"}
            onClick={() => setEngagementType("daily")}
          >
            {t("workLogDaily")}
          </Button>
        </div>

        {staffLookup.isSuccess && staffItems.length === 0 ? (
          <EmptyState title={t("workLogNoStaffAtSite")} />
        ) : (
          <Field label={t("workLogPerson")} htmlFor="worklog-person">
            <Select value={partyId} onValueChange={setPartyId}>
              <SelectTrigger id="worklog-person">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {staffItems.map((person) => (
                  <SelectItem key={person.id} value={person.id}>
                    {person.name}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </Field>
        )}

        <Field label={t("workLogDate")} htmlFor="worklog-date">
          <WheelDatePicker
            value={logDate}
            onValueChange={setLogDate}
            locale={locale === "fa" ? "fa" : undefined}
            className="w-full"
          />
        </Field>

        {engagementType === "hourly" ? (
          <div className="grid grid-cols-2 gap-3">
            <Field
              label={t("workLogHours")}
              htmlFor="worklog-hours"
              error={validationError ?? undefined}
            >
              <Input
                id="worklog-hours"
                size="touch"
                inputMode="numeric"
                value={hours}
                onChange={(e) => setHours(e.target.value)}
              />
            </Field>
            <Field label={t("workLogMinutes")} htmlFor="worklog-minutes">
              <Input
                id="worklog-minutes"
                size="touch"
                inputMode="numeric"
                value={minutes}
                onChange={(e) => setMinutes(e.target.value)}
              />
            </Field>
          </div>
        ) : (
          <Field
            label={t("workLogShiftsLabel")}
            htmlFor="worklog-shifts"
            error={validationError ?? undefined}
          >
            <div className="flex items-center gap-2">
              <Button
                type="button"
                size="touch"
                variant="outline"
                onClick={() => setShifts((s) => Math.max(1, s - 1))}
              >
                −
              </Button>
              <Input
                id="worklog-shifts"
                size="touch"
                inputMode="numeric"
                value={String(shifts)}
                onChange={(e) => setShifts(Number(e.target.value) || 0)}
              />
              <Button
                type="button"
                size="touch"
                variant="outline"
                onClick={() => setShifts((s) => Math.min(10, s + 1))}
              >
                +
              </Button>
            </div>
          </Field>
        )}

        <Field label={t("workLogNote")} htmlFor="worklog-note">
          <Input
            id="worklog-note"
            size="touch"
            maxLength={500}
            value={note}
            onChange={(e) => setNote(e.target.value)}
          />
        </Field>

        <div className="flex items-center justify-end gap-2 border-t border-border pt-3">
          <Button
            type="button"
            size="touch"
            variant="outline"
            disabled={recordMutation.isPending}
            onClick={onClose}
          >
            {t("cancel")}
          </Button>
          <Button
            type="button"
            size="touch"
            disabled={
              recordMutation.isPending ||
              !siteId ||
              !partyId ||
              !engagement?.id ||
              staffItems.length === 0
            }
            onClick={() => void handleSubmit()}
          >
            {t("workLogSubmit")}
          </Button>
        </div>
      </div>
    </ResponsiveSheet>
  );
}
