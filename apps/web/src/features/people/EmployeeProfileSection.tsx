"use client";

import type { Employee } from "@falak/people";
import { Button, DecimalInput, Input } from "@manovaspace/ui";
import { useEffect, useRef } from "react";
import type { FieldPath } from "react-hook-form";
import { useWatch } from "react-hook-form";
import { FormControlField } from "../../components/forms";
import Icon from "../../components/Icon";
import { shouldAdoptEmployee } from "../../lib/employee-draft";
import type { useI18n } from "../../lib/i18n";
import { useZodForm } from "../../shared/forms";
import type { useSavedNotice } from "../../shared/saved-notice";
import EmployeeAccountField from "./EmployeeAccountField";
import {
  type EmployeeProfileFields,
  employeeProfileDefaults,
  employeeProfileSchema,
  toEmployeeRecord,
} from "./model/employee-form";
import { numberValue } from "./model/number-value";
import { localeTag } from "./people-provider";

type Translate = ReturnType<typeof useI18n>["t"];

export function EmployeeProfileSection({
  employee,
  saveEmployee,
  saved,
  locale,
  t,
}: {
  employee: Employee;
  saveEmployee: (employee: Employee) => void;
  saved: ReturnType<typeof useSavedNotice>;
  locale: ReturnType<typeof useI18n>["locale"];
  t: Translate;
}) {
  const { form, submit } = useZodForm(employeeProfileSchema, {
    defaultValues: employeeProfileDefaults(employee),
    reValidateMode: "onSubmit",
  });
  const lastIdRef = useRef<string | undefined>(employee.id);
  const watchedName = useWatch({ control: form.control, name: "name" }) ?? "";

  useEffect(() => {
    if (
      shouldAdoptEmployee({
        dirty: form.formState.isDirty,
        draftId: lastIdRef.current,
        incomingId: employee.id,
      })
    ) {
      form.reset(employeeProfileDefaults(employee));
      lastIdRef.current = employee.id;
    }
  }, [employee, form, form.formState.isDirty]);

  const onSave = submit((fields) => {
    const next = toEmployeeRecord(employee, fields);
    saveEmployee(next);
    form.reset(fields);
    saved.show(t("peopleSaved"));
  });

  const moneyInput = (
    label: string,
    name: FieldPath<EmployeeProfileFields>,
    id: string,
  ) => (
    <FormControlField
      control={form.control}
      name={name}
      label={label}
      htmlFor={id}
    >
      {(field) => (
        <DecimalInput
          id={id}
          integer
          min="0"
          value={String(field.value ?? 0)}
          locale={localeTag(locale)}
          onValueChange={(next) => {
            field.onChange(numberValue(next));
            saved.clear();
          }}
        />
      )}
    </FormControlField>
  );

  return (
    <form
      onSubmit={(event) => {
        event.preventDefault();
        void onSave(event);
      }}
      noValidate
      className="space-y-5 rounded-xl border border-border bg-card p-4"
    >
      <header className="space-y-0.5">
        <h2 className="text-sm font-semibold text-foreground">
          {t("peopleProfile")}
        </h2>
        <p className="text-xs text-muted-foreground">
          {t("peopleAllowances")} · {t("peopleInsurance")}
        </p>
      </header>
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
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
                saved.clear();
              }}
              onBlur={field.onBlur}
            />
          )}
        </FormControlField>
        <FormControlField control={form.control} name="subject">
          {(field) => (
            <EmployeeAccountField
              subject={field.value}
              onChange={(subject) => {
                field.onChange(subject);
                saved.clear();
              }}
            />
          )}
        </FormControlField>
        <FormControlField
          control={form.control}
          name="nameFa"
          label={t("peopleNameFa")}
          htmlFor="employee-name-fa"
        >
          {(field) => (
            <Input
              id="employee-name-fa"
              size="touch"
              ref={field.ref}
              value={field.value}
              dir="rtl"
              onChange={(event) => {
                field.onChange(event);
                saved.clear();
              }}
              onBlur={field.onBlur}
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
                saved.clear();
              }}
              onBlur={field.onBlur}
            />
          )}
        </FormControlField>
        <FormControlField
          control={form.control}
          name="positionFa"
          label={t("peopleJobPositionFa")}
          htmlFor="employee-position-fa"
        >
          {(field) => (
            <Input
              id="employee-position-fa"
              size="touch"
              ref={field.ref}
              value={field.value}
              dir="rtl"
              onChange={(event) => {
                field.onChange(event);
                saved.clear();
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
              value={String(field.value)}
              locale={localeTag(locale)}
              onValueChange={(next) => {
                field.onChange(Math.max(1, numberValue(next)));
                saved.clear();
              }}
            />
          )}
        </FormControlField>
        {moneyInput(t("peopleBaseWage"), "baseWageToman", "base-wage")}
      </div>
      <div className="space-y-3 border-t border-border pt-4">
        <h3 className="text-sm font-semibold text-foreground">
          {t("peopleAllowances")}
        </h3>
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          {(
            [
              ["food", "peopleAllowanceFood"],
              ["housing", "peopleAllowanceHousing"],
              ["seniority", "peopleAllowanceSeniority"],
              ["overtime", "peopleAllowanceOvertime"],
              ["night", "peopleAllowanceNight"],
              ["holiday", "peopleAllowanceHoliday"],
              ["child", "peopleAllowanceChild"],
              ["marriage", "peopleAllowanceMarriage"],
            ] as const
          ).map(([key, message]) =>
            moneyInput(t(message), `allowances.${key}`, `allowance-${key}`),
          )}
        </div>
      </div>
      <div className="space-y-3 border-t border-border pt-4">
        <h3 className="text-sm font-semibold text-foreground">
          {t("peopleDeductions")}
        </h3>
        <div className="grid gap-4 sm:grid-cols-2">
          {moneyInput(
            t("peopleInsurance"),
            "deductions.insurance",
            "insurance",
          )}
          {moneyInput(
            t("peopleOtherDeductions"),
            "deductions.other",
            "other-deductions",
          )}
        </div>
      </div>
      <div className="flex flex-wrap items-center justify-between gap-3 border-t border-border pt-4">
        <Button
          type="button"
          variant="outline"
          onClick={() => {
            const next = {
              ...toEmployeeRecord(employee, form.getValues()),
              active: !employee.active,
            };
            form.reset(employeeProfileDefaults(next));
            saveEmployee(next);
            saved.show(next.active ? t("peopleSaved") : t("peopleDeactivated"));
          }}
        >
          {employee.active ? t("commonDeactivate") : t("peopleReactivate")}
        </Button>
        <div className="flex flex-wrap items-center gap-3">
          <p
            role="status"
            aria-live="polite"
            className="text-xs font-medium text-success-ink"
          >
            {saved.notice ? (
              <span className="inline-flex items-center gap-1.5">
                <Icon name="check" className="size-4" />
                {saved.notice.message}
              </span>
            ) : null}
          </p>
          <Button type="submit" disabled={!watchedName.trim()}>
            {t("commonSave")}
          </Button>
        </div>
      </div>
    </form>
  );
}
