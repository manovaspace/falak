"use client";

import type {
  Cheque,
  ChequeAttachment,
  ChequeEvent,
} from "@falak/core/api/generated";
import { Button, Card, CardContent, DataValue } from "@manovaspace/ui";
import Link from "next/link";
import { type ReactNode, useState } from "react";
import Icon from "../../../components/Icon";
import { PriceValue } from "../../../components/PriceValue";
import { ToneBadge } from "../../../components/ui";
import { formatFileSize } from "../../../lib/file-size";
import { type Locale, type MessageKey, useI18n } from "../../../lib/i18n";
import { minorUnitsToToman } from "../../../lib/payment-rules";
import { useCan } from "../../../shared/capabilities";
import { formatDateTime } from "../../../shared/format-date";
import { saveChequeAttachment } from "./api/cheques";
import { counterpartyName } from "./ChequeRows";
import { formatChequeDate } from "./model/format";
import {
  directionLabelKey,
  STATUS_LABEL_KEYS,
  statusTone,
} from "./model/labels";

/** Props every detail section gets. `events` is undefined while they load. */
export type ChequeSectionProps = {
  cheque: Cheque;
  events: ChequeEvent[] | undefined;
};

/**
 * One section of the cheque sheet. Later cheque screens add their own
 * sections to the list the sheet receives; `when` hides it for a cheque.
 */
export type ChequeDetailSection = {
  id: string;
  Section: (props: ChequeSectionProps) => ReactNode;
  when?: (cheque: Cheque) => boolean;
};

function SectionCard({
  title,
  children,
}: {
  title: MessageKey;
  children: ReactNode;
}) {
  const { t } = useI18n();
  return (
    <Card>
      <CardContent className="flex flex-col gap-3">
        <h3 className="m-0 text-sm font-semibold text-foreground">
          {t(title)}
        </h3>
        {children}
      </CardContent>
    </Card>
  );
}

function Fact({ label, children }: { label: MessageKey; children: ReactNode }) {
  const { t } = useI18n();
  return (
    <div className="flex min-w-0 flex-col gap-0.5">
      <dt className="text-xs text-muted-foreground">{t(label)}</dt>
      <dd className="m-0 min-w-0 break-words text-sm text-foreground">
        {children}
      </dd>
    </div>
  );
}

function intlTag(locale: Locale): string {
  return locale === "fa" ? "fa-IR" : "en-US";
}

/** Facts: direction, serial, bank, account, amount, dates, counterparty and note. */
export function FactsSection({ cheque }: ChequeSectionProps) {
  const { t, locale } = useI18n();
  return (
    <SectionCard title="chequesSheetFacts">
      <dl className="m-0 grid grid-cols-1 gap-3 sm:grid-cols-2">
        <Fact label="chequesFieldDirection">
          {t(directionLabelKey(cheque.direction))}
        </Fact>
        <Fact label="chequesColCounterparty">
          {counterpartyName(cheque) ?? t("chequesNoCounterparty")}
        </Fact>
        <Fact label="chequesFieldSerial">
          <DataValue locale={intlTag(locale)} dir="ltr">
            {cheque.serial}
          </DataValue>
        </Fact>
        <Fact label="chequesFieldBank">
          {cheque.bank_code}
          {cheque.branch ? ` · ${cheque.branch}` : ""}
        </Fact>
        <Fact label="chequesFieldAccount">
          {cheque.money_account_label ?? "—"}
        </Fact>
        <Fact label="chequesFieldAmount">
          <PriceValue
            amount={minorUnitsToToman(cheque.amount_minor_units)}
            locale={locale}
          />
        </Fact>
        <Fact label="chequesFieldIssueDate">
          {formatChequeDate(cheque.issue_date, locale)}
        </Fact>
        <Fact label="chequesFieldDueDate">
          {formatChequeDate(cheque.due_date, locale)}
        </Fact>
        <Fact label="chequesFieldStatus">
          <ToneBadge tone={statusTone(cheque.status)}>
            {t(STATUS_LABEL_KEYS[cheque.status])}
          </ToneBadge>
        </Fact>
        {cheque.note && <Fact label="chequesFieldNote">{cheque.note}</Fact>}
      </dl>
    </SectionCard>
  );
}

/** Sayad: the 16-digit ID and the two read-only ticks that transitions set. */
export function SayadSection({ cheque }: ChequeSectionProps) {
  const { t, locale } = useI18n();
  const tick = (done: boolean, label: MessageKey) => (
    <li className="flex items-center gap-2 text-sm text-foreground">
      <Icon
        name={done ? "check" : "info"}
        className="size-4 shrink-0 text-muted-foreground"
      />
      <span>{t(label)}</span>
      <span className="text-xs text-muted-foreground">
        {t(done ? "chequesTickDone" : "chequesTickPending")}
      </span>
    </li>
  );
  return (
    <SectionCard title="chequesSheetSayad">
      <p className="m-0 text-sm text-foreground">
        <span className="text-xs text-muted-foreground">
          {t("chequesSayadId")}:{" "}
        </span>
        {cheque.sayad_id ? (
          <DataValue locale={intlTag(locale)} dir="ltr">
            {cheque.sayad_id}
          </DataValue>
        ) : (
          "—"
        )}
      </p>
      <ul className="m-0 flex list-none flex-col gap-2 p-0">
        {tick(Boolean(cheque.sayad_registered_at), "chequesSayadRegistered")}
        {tick(Boolean(cheque.sayad_confirmed_at), "chequesSayadConfirmed")}
      </ul>
    </SectionCard>
  );
}

/** Bounce block: only for a bounced cheque. Links the discrepancy when there is one. */
export function BounceSection({ cheque }: ChequeSectionProps) {
  const { locale } = useI18n();
  return (
    <SectionCard title="chequesSheetBounce">
      <dl className="m-0 grid grid-cols-1 gap-3 sm:grid-cols-2">
        {cheque.bounce_reason && (
          <Fact label="chequesBounceReason">{cheque.bounce_reason}</Fact>
        )}
        {cheque.bounced_on && (
          <Fact label="chequesBouncedOn">
            {formatChequeDate(cheque.bounced_on, locale)}
          </Fact>
        )}
        {cheque.follow_up_note && (
          <Fact label="chequesFollowUpNote">{cheque.follow_up_note}</Fact>
        )}
        {cheque.follow_up_on && (
          <Fact label="chequesFollowUpOn">
            {formatChequeDate(cheque.follow_up_on, locale)}
          </Fact>
        )}
      </dl>
      {cheque.discrepancy_id && (
        <BounceDiscrepancyLink id={cheque.discrepancy_id} />
      )}
    </SectionCard>
  );
}

function BounceDiscrepancyLink({ id }: { id: string }) {
  const { t } = useI18n();
  const can = useCan();
  if (!can("discrepancies.read")) return null;
  return (
    <Button asChild variant="ghost" size="touch" className="justify-start">
      <Link href={`/discrepancies?open=${id}`}>
        {t("chequesDiscrepancyLink")}
      </Link>
    </Button>
  );
}

/** Attachments: download only. Add, edit and remove are not in this slice. */
export function AttachmentsSection({ cheque }: ChequeSectionProps) {
  const { t } = useI18n();
  const [failed, setFailed] = useState(false);
  const attachments = cheque.attachments ?? [];
  return (
    <SectionCard title="chequesSheetAttachments">
      {attachments.length === 0 ? (
        <p className="m-0 text-sm text-muted-foreground">
          {t("chequesAttachmentsEmpty")}
        </p>
      ) : (
        <ul className="m-0 flex list-none flex-col gap-2 p-0">
          {attachments.map((attachment) => (
            <AttachmentRow
              key={attachment.id}
              cheque={cheque}
              attachment={attachment}
              onFailed={() => setFailed(true)}
            />
          ))}
        </ul>
      )}
      {failed && (
        <p role="alert" className="m-0 text-sm text-destructive">
          {t("chequesAttachmentFailed")}
        </p>
      )}
    </SectionCard>
  );
}

function AttachmentRow({
  cheque,
  attachment,
  onFailed,
}: {
  cheque: Cheque;
  attachment: ChequeAttachment;
  onFailed: () => void;
}) {
  const { t, locale, localizeDigits } = useI18n();
  return (
    <li className="flex min-w-0 items-center justify-between gap-3">
      <span className="min-w-0 truncate text-sm text-foreground">
        {attachment.caption || attachment.original_filename}
        <span className="ms-2 text-xs text-muted-foreground">
          {formatFileSize(attachment.size_bytes, locale, localizeDigits, t)}
        </span>
      </span>
      <Button
        type="button"
        variant="ghost"
        size="touch"
        className="shrink-0"
        onClick={() => {
          void saveChequeAttachment(cheque, attachment).catch(onFailed);
        }}
      >
        {t("chequesAttachmentDownload")}
      </Button>
    </li>
  );
}

/** History: every event in time order, with the status change and the actor. */
export function TimelineSection({ events }: ChequeSectionProps) {
  const { t, locale } = useI18n();
  if (events === undefined) return null;
  if (events.length === 0) {
    return (
      <SectionCard title="chequesSheetTimeline">
        <p className="m-0 text-sm text-muted-foreground">
          {t("chequesTimelineEmpty")}
        </p>
      </SectionCard>
    );
  }
  return (
    <SectionCard title="chequesSheetTimeline">
      <ol className="m-0 flex list-none flex-col gap-3 p-0">
        {events.map((event) => (
          <li key={event.id} className="flex flex-col gap-0.5">
            <span className="text-sm font-semibold text-foreground">
              {event.from_status
                ? t("chequesEventFrom")
                    .replace("{from}", t(STATUS_LABEL_KEYS[event.from_status]))
                    .replace("{to}", t(STATUS_LABEL_KEYS[event.to_status]))
                : t("chequesEventTo").replace(
                    "{to}",
                    t(STATUS_LABEL_KEYS[event.to_status]),
                  )}
            </span>
            <span className="text-xs text-muted-foreground tabular-nums">
              {formatDateTime(event.occurred_at, locale)} ·{" "}
              {t("chequesEventBy").replace("{actor}", event.actor_name)}
            </span>
          </li>
        ))}
      </ol>
    </SectionCard>
  );
}

/** The sections every register sheet shows, top to bottom. */
export const DEFAULT_CHEQUE_SECTIONS: ChequeDetailSection[] = [
  { id: "facts", Section: FactsSection },
  { id: "sayad", Section: SayadSection },
  {
    id: "bounce",
    Section: BounceSection,
    when: (cheque) => cheque.status === "bounced",
  },
  { id: "attachments", Section: AttachmentsSection },
  { id: "timeline", Section: TimelineSection },
];
