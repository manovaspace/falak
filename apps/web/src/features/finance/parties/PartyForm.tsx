"use client";

import type {
  CreatePartyInput,
  Party,
  PartyKind,
} from "@falak/core/api/generated";
import { Field, FieldMessage, Input, SegmentedControl } from "@manovaspace/ui";
import { Textarea } from "@manovaspace/ui/experimental";
import { type FormEvent, useEffect, useState } from "react";
import { type MessageKey, useI18n } from "../../../lib/i18n";
import {
  formatPartySensitiveValue,
  validatePartyInput,
} from "../../../lib/party-rules";

export type PartyFormValues = Omit<
  CreatePartyInput,
  "is_active" | "roles" | "payment_details" | "engagements"
>;

export type PartyFormProps = {
  formId: string;
  idPrefix: string;
  initial?: Party;
  canReadSensitive: boolean;
  pending: boolean;
  onSubmit: (input: PartyFormValues) => Promise<void>;
  onCanSaveChange?: (canSave: boolean) => void;
};

function optionalTrimmed(value: string): string | undefined {
  const trimmed = value.trim();
  return trimmed ? trimmed : undefined;
}

/**
 * Create/edit form for a party directory entry. Avoids pre-filling masked
 * national_code strings when the caller lacks `parties.sensitive.read`.
 */
export function PartyForm({
  formId,
  idPrefix,
  initial,
  canReadSensitive,
  pending,
  onSubmit,
  onCanSaveChange,
}: PartyFormProps) {
  const { t, localizeDigits } = useI18n();
  const [kind, setKind] = useState<PartyKind>(initial?.kind ?? "person");
  const [displayName, setDisplayName] = useState(initial?.display_name ?? "");
  const [firstName, setFirstName] = useState(initial?.first_name ?? "");
  const [lastName, setLastName] = useState(initial?.last_name ?? "");
  const [nationalCode, setNationalCode] = useState(
    canReadSensitive ? (initial?.national_code ?? "") : "",
  );
  const [legalName, setLegalName] = useState(initial?.legal_name ?? "");
  const [nationalId, setNationalId] = useState(initial?.national_id ?? "");
  const [economicCode, setEconomicCode] = useState(
    initial?.economic_code ?? "",
  );
  const [mobile, setMobile] = useState(initial?.mobile ?? "");
  const [email, setEmail] = useState(initial?.email ?? "");
  const [description, setDescription] = useState(initial?.description ?? "");
  const [errorKey, setErrorKey] = useState<MessageKey | null>(null);

  const canSave = displayName.trim().length > 0;

  useEffect(() => {
    onCanSaveChange?.(canSave);
  }, [canSave, onCanSaveChange]);

  const handleSubmit = async (event: FormEvent) => {
    event.preventDefault();
    if (pending) return;
    const errors = validatePartyInput({ kind, displayName });
    if (errors.displayName) {
      setErrorKey(errors.displayName);
      return;
    }
    setErrorKey(null);
    const maskedPlaceholder =
      !canReadSensitive && initial?.national_code
        ? formatPartySensitiveValue(initial.national_code, false)
        : undefined;
    const nextNationalCode = optionalTrimmed(nationalCode);
    const keepUnchangedSensitive =
      !canReadSensitive && maskedPlaceholder && !nextNationalCode;

    try {
      await onSubmit({
        kind,
        display_name: displayName.trim(),
        ...(kind === "person"
          ? {
              first_name: optionalTrimmed(firstName),
              last_name: optionalTrimmed(lastName),
              ...(!keepUnchangedSensitive
                ? { national_code: nextNationalCode }
                : {}),
            }
          : {
              legal_name: optionalTrimmed(legalName),
              national_id: optionalTrimmed(nationalId),
              economic_code: optionalTrimmed(economicCode),
            }),
        mobile: optionalTrimmed(mobile),
        email: optionalTrimmed(email),
        description: optionalTrimmed(description),
      });
    } catch {
      setErrorKey("partySaveFailed");
    }
  };

  const maskedHint =
    !canReadSensitive && initial?.national_code
      ? localizeDigits(formatPartySensitiveValue(initial.national_code, false))
      : undefined;

  return (
    <form
      id={formId}
      onSubmit={(event) => void handleSubmit(event)}
      className="flex flex-col gap-4"
      noValidate
    >
      <Field label={t("partyKindLabel")}>
        <SegmentedControl
          aria-label={t("partyKindLabel")}
          size="lg"
          value={kind}
          onChange={(value) => setKind(value as PartyKind)}
          options={[
            { value: "person", label: t("partyKindPerson") },
            { value: "organization", label: t("partyKindOrganization") },
          ]}
        />
      </Field>

      <Field
        label={t("partyDisplayName")}
        htmlFor={`${idPrefix}-display-name`}
        required
      >
        <Input
          id={`${idPrefix}-display-name`}
          type="text"
          size="touch"
          value={displayName}
          onChange={(event) => setDisplayName(event.target.value)}
          required
        />
      </Field>

      {kind === "person" ? (
        <>
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <Field
              label={t("partyFirstName")}
              htmlFor={`${idPrefix}-first-name`}
            >
              <Input
                id={`${idPrefix}-first-name`}
                type="text"
                size="touch"
                value={firstName}
                onChange={(event) => setFirstName(event.target.value)}
              />
            </Field>
            <Field label={t("partyLastName")} htmlFor={`${idPrefix}-last-name`}>
              <Input
                id={`${idPrefix}-last-name`}
                type="text"
                size="touch"
                value={lastName}
                onChange={(event) => setLastName(event.target.value)}
              />
            </Field>
          </div>
          <Field
            label={t("partyNationalCode")}
            htmlFor={`${idPrefix}-national-code`}
          >
            <Input
              id={`${idPrefix}-national-code`}
              type="text"
              size="touch"
              dir="ltr"
              inputMode="numeric"
              placeholder={maskedHint}
              value={nationalCode}
              onChange={(event) => setNationalCode(event.target.value)}
            />
          </Field>
        </>
      ) : (
        <>
          <Field label={t("partyLegalName")} htmlFor={`${idPrefix}-legal-name`}>
            <Input
              id={`${idPrefix}-legal-name`}
              type="text"
              size="touch"
              value={legalName}
              onChange={(event) => setLegalName(event.target.value)}
            />
          </Field>
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <Field
              label={t("partyNationalId")}
              htmlFor={`${idPrefix}-national-id`}
            >
              <Input
                id={`${idPrefix}-national-id`}
                type="text"
                size="touch"
                dir="ltr"
                inputMode="numeric"
                value={nationalId}
                onChange={(event) => setNationalId(event.target.value)}
              />
            </Field>
            <Field
              label={t("partyEconomicCode")}
              htmlFor={`${idPrefix}-economic-code`}
            >
              <Input
                id={`${idPrefix}-economic-code`}
                type="text"
                size="touch"
                dir="ltr"
                inputMode="numeric"
                value={economicCode}
                onChange={(event) => setEconomicCode(event.target.value)}
              />
            </Field>
          </div>
        </>
      )}

      <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
        <Field label={t("partyMobile")} htmlFor={`${idPrefix}-mobile`}>
          <Input
            id={`${idPrefix}-mobile`}
            type="tel"
            size="touch"
            dir="ltr"
            inputMode="tel"
            value={mobile}
            onChange={(event) => setMobile(event.target.value)}
          />
        </Field>
        <Field label={t("partyEmail")} htmlFor={`${idPrefix}-email`}>
          <Input
            id={`${idPrefix}-email`}
            type="email"
            size="touch"
            dir="ltr"
            value={email}
            onChange={(event) => setEmail(event.target.value)}
          />
        </Field>
      </div>

      <Field label={t("partyDescription")} htmlFor={`${idPrefix}-description`}>
        <Textarea
          id={`${idPrefix}-description`}
          value={description}
          onChange={(event) => setDescription(event.target.value)}
        />
      </Field>

      {errorKey && (
        <FieldMessage variant="error" role="alert">
          {t(errorKey)}
        </FieldMessage>
      )}
    </form>
  );
}
