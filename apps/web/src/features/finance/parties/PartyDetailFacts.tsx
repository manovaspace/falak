import type { Party } from "@falak/core/api/generated";
import type { ReactNode } from "react";
import { PartyFact } from "../PartyFact";
import type { PartyDetailSheetState } from "./use-party-detail-sheet";

/** The profile facts of the party, with the masked-field hint. */
export function PartyDetailFacts({
  sheet,
  party,
  statusField,
}: {
  sheet: PartyDetailSheetState;
  party: Party;
  statusField?: ReactNode;
}) {
  const {
    t,
    localizeDigits,
    canReadSensitive,
    maskedNationalCode,
    paymentDetails,
  } = sheet;
  return (
    <>
      <div className="grid grid-cols-2 gap-3 text-xs">
        <PartyFact label={t("partyKindLabel")}>
          {party.kind === "organization"
            ? t("partyKindOrganization")
            : t("partyKindPerson")}
        </PartyFact>
        {statusField ?? (
          <PartyFact label={t("status")}>
            {party.is_active ? t("active") : t("inactive")}
          </PartyFact>
        )}
        {(party.first_name || party.last_name) && (
          <PartyFact
            label={`${t("partyFirstName")} / ${t("partyLastName")}`}
            className="col-span-2"
          >
            {[party.first_name, party.last_name].filter(Boolean).join(" ")}
          </PartyFact>
        )}
        {party.mobile && (
          <PartyFact label={t("partyMobile")} ltr>
            {localizeDigits(party.mobile)}
          </PartyFact>
        )}
        {party.email && (
          <PartyFact label={t("partyEmail")} ltr>
            {party.email}
          </PartyFact>
        )}
        {maskedNationalCode && (
          <PartyFact label={t("partyNationalCode")} ltr className="col-span-2">
            {localizeDigits(maskedNationalCode)}
          </PartyFact>
        )}
        {party.legal_name && (
          <PartyFact label={t("partyLegalName")} className="col-span-2">
            {party.legal_name}
          </PartyFact>
        )}
        {party.national_id && (
          <PartyFact label={t("partyNationalId")} ltr>
            {localizeDigits(party.national_id)}
          </PartyFact>
        )}
        {party.economic_code && (
          <PartyFact label={t("partyEconomicCode")} ltr>
            {localizeDigits(party.economic_code)}
          </PartyFact>
        )}
        {party.description && (
          <PartyFact label={t("partyDescription")} className="col-span-2">
            {party.description}
          </PartyFact>
        )}
      </div>
      {!canReadSensitive &&
        (party.national_code || paymentDetails.length > 0) && (
          <p className="m-0 text-xs text-muted-foreground">
            {t("partySensitiveMaskedHint")}
          </p>
        )}
    </>
  );
}
