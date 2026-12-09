"use client";

import type { Party } from "@falak/core/api/generated";
import { Input, SegmentedControl } from "@manovaspace/ui";
import { Textarea } from "@manovaspace/ui/experimental";
import { useEffect } from "react";
import { useWatch } from "react-hook-form";
import {
  CapabilityFormField,
  FormControlField,
  FormRootError,
} from "../../../components/forms";
import { fieldModes, payloadWithoutUnwritable } from "../../../lib/form-fields";
import { useI18n } from "../../../lib/i18n";
import { formatPartySensitiveValue } from "../../../lib/party-rules";
import { useCapabilities } from "../../../shared/capabilities";
import { useZodForm } from "../../../shared/forms";
import {
  PARTY_CAPABILITY_FIELDS,
  type PartyFormFields,
  type PartyFormValues,
  partyFormDefaults,
  partyFormSchema,
  toPartyInput,
} from "../model/party-form";

export type { PartyFormValues } from "../model/party-form";

export type PartyFormProps = {
  formId: string;
  idPrefix: string;
  initial?: Party;
  canReadSensitive: boolean;
  pending: boolean;
  onSubmit: (input: PartyFormValues) => Promise<void>;
  onCanSaveChange?: (canSave: boolean) => void;
};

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
  const { manifest } = useCapabilities();
  const modes = fieldModes(manifest, PARTY_CAPABILITY_FIELDS);
  const nationalCodeMode = modes.national_code ?? "editable";
  const effectiveCanReadSensitive =
    canReadSensitive && nationalCodeMode !== "masked";
  const { form, submit } = useZodForm(partyFormSchema, {
    defaultValues: partyFormDefaults(initial, effectiveCanReadSensitive),
    reValidateMode: "onSubmit",
  });
  const values = useWatch({ control: form.control }) as PartyFormFields;
  const canSave = partyFormSchema.safeParse(values).success;

  useEffect(() => {
    onCanSaveChange?.(canSave);
  }, [canSave, onCanSaveChange]);

  const save = submit(
    async (fields) => {
      try {
        const rawPayload = toPartyInput(fields, {
          canReadSensitive: effectiveCanReadSensitive,
          initialNationalCode: initial?.national_code,
        });
        const payload = payloadWithoutUnwritable(
          rawPayload,
          PARTY_CAPABILITY_FIELDS,
          manifest,
        ) as PartyFormValues;
        await onSubmit(payload);
      } catch {
        form.setError("root", { type: "server", message: "partySaveFailed" });
      }
    },
    (errors) => {
      form.setError("root", {
        type: "validation",
        message: errors.displayName?.message,
      });
    },
  );

  const maskedHint = initial?.national_code
    ? localizeDigits(formatPartySensitiveValue(initial.national_code, false))
    : undefined;
  const readonlyNationalCode = initial?.national_code
    ? localizeDigits(initial.national_code)
    : undefined;

  return (
    <form
      id={formId}
      onSubmit={(event) => {
        event.preventDefault();
        if (pending) return;
        void save(event);
      }}
      className="flex flex-col gap-4"
      noValidate
    >
      <FormControlField
        control={form.control}
        name="kind"
        label={t("partyKindLabel")}
      >
        {(field) => (
          <SegmentedControl
            aria-label={t("partyKindLabel")}
            size="lg"
            value={field.value}
            onChange={field.onChange}
            options={[
              { value: "person", label: t("partyKindPerson") },
              { value: "organization", label: t("partyKindOrganization") },
            ]}
          />
        )}
      </FormControlField>

      <FormControlField
        control={form.control}
        name="displayName"
        label={t("partyDisplayName")}
        htmlFor={`${idPrefix}-display-name`}
        required
      >
        {(field) => (
          <Input
            id={`${idPrefix}-display-name`}
            type="text"
            size="touch"
            ref={field.ref}
            value={field.value}
            onChange={field.onChange}
            onBlur={field.onBlur}
            required
          />
        )}
      </FormControlField>

      {values.kind === "person" ? (
        <>
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <FormControlField
              control={form.control}
              name="firstName"
              label={t("partyFirstName")}
              htmlFor={`${idPrefix}-first-name`}
            >
              {(field) => (
                <Input
                  id={`${idPrefix}-first-name`}
                  type="text"
                  size="touch"
                  value={field.value}
                  onChange={field.onChange}
                  onBlur={field.onBlur}
                />
              )}
            </FormControlField>
            <FormControlField
              control={form.control}
              name="lastName"
              label={t("partyLastName")}
              htmlFor={`${idPrefix}-last-name`}
            >
              {(field) => (
                <Input
                  id={`${idPrefix}-last-name`}
                  type="text"
                  size="touch"
                  value={field.value}
                  onChange={field.onChange}
                  onBlur={field.onBlur}
                />
              )}
            </FormControlField>
          </div>
          <CapabilityFormField
            mode={nationalCodeMode}
            control={form.control}
            name="nationalCode"
            label={t("partyNationalCode")}
            htmlFor={`${idPrefix}-national-code`}
            dir="ltr"
            maskedValue={maskedHint}
            readonlyValue={readonlyNationalCode}
          >
            {(field) => (
              <Input
                id={`${idPrefix}-national-code`}
                type="text"
                size="touch"
                dir="ltr"
                inputMode="numeric"
                placeholder={maskedHint}
                value={field.value}
                onChange={field.onChange}
                onBlur={field.onBlur}
              />
            )}
          </CapabilityFormField>
        </>
      ) : (
        <>
          <FormControlField
            control={form.control}
            name="legalName"
            label={t("partyLegalName")}
            htmlFor={`${idPrefix}-legal-name`}
          >
            {(field) => (
              <Input
                id={`${idPrefix}-legal-name`}
                type="text"
                size="touch"
                value={field.value}
                onChange={field.onChange}
                onBlur={field.onBlur}
              />
            )}
          </FormControlField>
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <FormControlField
              control={form.control}
              name="nationalId"
              label={t("partyNationalId")}
              htmlFor={`${idPrefix}-national-id`}
            >
              {(field) => (
                <Input
                  id={`${idPrefix}-national-id`}
                  type="text"
                  size="touch"
                  dir="ltr"
                  inputMode="numeric"
                  value={field.value}
                  onChange={field.onChange}
                  onBlur={field.onBlur}
                />
              )}
            </FormControlField>
            <FormControlField
              control={form.control}
              name="economicCode"
              label={t("partyEconomicCode")}
              htmlFor={`${idPrefix}-economic-code`}
            >
              {(field) => (
                <Input
                  id={`${idPrefix}-economic-code`}
                  type="text"
                  size="touch"
                  dir="ltr"
                  inputMode="numeric"
                  value={field.value}
                  onChange={field.onChange}
                  onBlur={field.onBlur}
                />
              )}
            </FormControlField>
          </div>
        </>
      )}

      <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
        <FormControlField
          control={form.control}
          name="mobile"
          label={t("partyMobile")}
          htmlFor={`${idPrefix}-mobile`}
        >
          {(field) => (
            <Input
              id={`${idPrefix}-mobile`}
              type="tel"
              size="touch"
              dir="ltr"
              inputMode="tel"
              value={field.value}
              onChange={field.onChange}
              onBlur={field.onBlur}
            />
          )}
        </FormControlField>
        <FormControlField
          control={form.control}
          name="email"
          label={t("partyEmail")}
          htmlFor={`${idPrefix}-email`}
        >
          {(field) => (
            <Input
              id={`${idPrefix}-email`}
              type="email"
              size="touch"
              dir="ltr"
              value={field.value}
              onChange={field.onChange}
              onBlur={field.onBlur}
            />
          )}
        </FormControlField>
      </div>

      <FormControlField
        control={form.control}
        name="description"
        label={t("partyDescription")}
        htmlFor={`${idPrefix}-description`}
      >
        {(field) => (
          <Textarea
            id={`${idPrefix}-description`}
            value={field.value}
            onChange={field.onChange}
            onBlur={field.onBlur}
          />
        )}
      </FormControlField>

      <FormRootError control={form.control} />
    </form>
  );
}
