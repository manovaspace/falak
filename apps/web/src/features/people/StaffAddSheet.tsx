"use client";

import { Button, DecimalInput, Input } from "@manovaspace/ui";
import { useWatch } from "react-hook-form";
import { FormControlField } from "../../components/forms";
import ResponsiveSheet from "../../components/Sheet";
import { useI18n } from "../../lib/i18n";
import { useZodForm } from "../../shared/forms";
import {
  staffAddDefaults,
  staffAddSchema,
  toAddEmployeeInput,
} from "./model/staff-form";
import { localeTag } from "./people-provider";

export function StaffAddSheet({
  ready,
  onAdd,
  onClearNotice,
  onClose,
}: {
  ready: boolean;
  onAdd: (input: { name: string; position: string; level: number }) => void;
  onClearNotice: () => void;
  onClose: () => void;
}) {
  const { locale, t } = useI18n();
  const { form, submit } = useZodForm(staffAddSchema, {
    defaultValues: staffAddDefaults(),
    reValidateMode: "onSubmit",
  });
  const watchedName = useWatch({ control: form.control, name: "name" }) ?? "";

  const onSubmit = submit((fields) => {
    if (!ready) return;
    onAdd(toAddEmployeeInput(fields));
    form.reset(staffAddDefaults());
    onClose();
  });

  return (
    <ResponsiveSheet
      variant="full"
      title={t("peopleAddEmployee")}
      onClose={onClose}
      footer={
        <>
          <Button type="button" variant="secondary" onClick={onClose}>
            {t("cancel")}
          </Button>
          <Button
            type="submit"
            form="employee-form"
            disabled={!ready || !watchedName.trim()}
          >
            {t("peopleAddEmployee")}
          </Button>
        </>
      }
    >
      <form
        id="employee-form"
        onSubmit={(event) => {
          event.preventDefault();
          void onSubmit(event);
        }}
        noValidate
        className="grid gap-4"
      >
        <FormControlField
          control={form.control}
          name="name"
          label={t("peopleName")}
          htmlFor="employee-name"
          required
        >
          {(field) => (
            <Input
              id="employee-name"
              size="touch"
              ref={field.ref}
              value={field.value}
              onChange={(event) => {
                field.onChange(event);
                onClearNotice();
              }}
              onBlur={field.onBlur}
              required
            />
          )}
        </FormControlField>
        <FormControlField
          control={form.control}
          name="position"
          label={t("peopleJobPosition")}
          htmlFor="employee-position"
        >
          {(field) => (
            <Input
              id="employee-position"
              size="touch"
              ref={field.ref}
              value={field.value}
              onChange={(event) => {
                field.onChange(event);
                onClearNotice();
              }}
              onBlur={field.onBlur}
            />
          )}
        </FormControlField>
        <FormControlField
          control={form.control}
          name="level"
          label={t("peopleJobLevel")}
          htmlFor="employee-level"
        >
          {(field) => (
            <DecimalInput
              id="employee-level"
              integer
              min="1"
              value={field.value}
              locale={localeTag(locale)}
              onValueChange={(next) => {
                field.onChange(next);
                onClearNotice();
              }}
            />
          )}
        </FormControlField>
      </form>
    </ResponsiveSheet>
  );
}
