"use client";

import type { Employee } from "@falak/people";
import { Button, DecimalInput, Field, Input } from "@manovaspace/ui";
import Icon from "../../components/Icon";
import type { useI18n } from "../../lib/i18n";
import type { useSavedNotice } from "../../shared/saved-notice";
import EmployeeAccountField from "./EmployeeAccountField";
import { numberValue } from "./model/number-value";
import { localeTag } from "./people-provider";

type Translate = ReturnType<typeof useI18n>["t"];

export function EmployeeProfileSection({
  draft,
  editDraft,
  setDraft,
  setDirty,
  saveEmployee,
  saved,
  locale,
  t,
}: {
  draft: Employee;
  editDraft: (next: Employee) => void;
  setDraft: (next: Employee) => void;
  setDirty: (dirty: boolean) => void;
  saveEmployee: (employee: Employee) => void;
  saved: ReturnType<typeof useSavedNotice>;
  locale: ReturnType<typeof useI18n>["locale"];
  t: Translate;
}) {
  const moneyInput = (
    label: string,
    value: number,
    onChange: (value: number) => void,
    id: string,
  ) => (
    <Field label={label} htmlFor={id}>
      <DecimalInput
        id={id}
        integer
        min="0"
        value={String(value)}
        locale={localeTag(locale)}
        onValueChange={(next) => onChange(numberValue(next))}
      />
    </Field>
  );
  return (
    <section className="space-y-5 rounded-xl border border-border bg-card p-4">
      <header className="space-y-0.5">
        <h2 className="text-sm font-semibold text-foreground">
          {t("peopleProfile")}
        </h2>
        <p className="text-xs text-muted-foreground">
          {t("peopleAllowances")} · {t("peopleInsurance")}
        </p>
      </header>
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <Field label={t("peopleName")} htmlFor="employee-name" required>
          <Input
            id="employee-name"
            size="touch"
            value={draft.name}
            onChange={(event) =>
              editDraft({ ...draft, name: event.target.value })
            }
          />
        </Field>
        <EmployeeAccountField
          subject={draft.subject}
          onChange={(subject) => {
            const { subject: _previous, ...rest } = draft;
            editDraft(subject ? { ...rest, subject } : rest);
          }}
        />
        <Field label={t("peopleNameFa")} htmlFor="employee-name-fa">
          <Input
            id="employee-name-fa"
            size="touch"
            value={draft.nameFa}
            dir="rtl"
            onChange={(event) =>
              editDraft({ ...draft, nameFa: event.target.value })
            }
          />
        </Field>
        <Field label={t("peopleJobPosition")} htmlFor="employee-position">
          <Input
            id="employee-position"
            size="touch"
            value={draft.position}
            onChange={(event) =>
              editDraft({ ...draft, position: event.target.value })
            }
          />
        </Field>
        <Field label={t("peopleJobPositionFa")} htmlFor="employee-position-fa">
          <Input
            id="employee-position-fa"
            size="touch"
            value={draft.positionFa}
            dir="rtl"
            onChange={(event) =>
              editDraft({ ...draft, positionFa: event.target.value })
            }
          />
        </Field>
        <Field label={t("peopleJobLevel")} htmlFor="employee-level">
          <DecimalInput
            id="employee-level"
            integer
            min="1"
            value={String(draft.level)}
            locale={localeTag(locale)}
            onValueChange={(next) =>
              editDraft({
                ...draft,
                level: Math.max(1, numberValue(next)),
              })
            }
          />
        </Field>
        {moneyInput(
          t("peopleBaseWage"),
          draft.baseWageToman,
          (value) => editDraft({ ...draft, baseWageToman: value }),
          "base-wage",
        )}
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
            moneyInput(
              t(message),
              draft.allowances[key],
              (value) =>
                editDraft({
                  ...draft,
                  allowances: { ...draft.allowances, [key]: value },
                }),
              `allowance-${key}`,
            ),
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
            draft.deductions.insurance,
            (value) =>
              editDraft({
                ...draft,
                deductions: { ...draft.deductions, insurance: value },
              }),
            "insurance",
          )}
          {moneyInput(
            t("peopleOtherDeductions"),
            draft.deductions.other,
            (value) =>
              editDraft({
                ...draft,
                deductions: { ...draft.deductions, other: value },
              }),
            "other-deductions",
          )}
        </div>
      </div>
      <div className="flex flex-wrap items-center justify-between gap-3 border-t border-border pt-4">
        <Button
          type="button"
          variant="outline"
          onClick={() => {
            const next = { ...draft, active: !draft.active };
            setDraft(next);
            setDirty(false);
            saveEmployee(next);
            saved.show(next.active ? t("peopleSaved") : t("peopleDeactivated"));
          }}
        >
          {draft.active ? t("commonDeactivate") : t("peopleReactivate")}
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
          <Button
            type="button"
            disabled={!draft.name.trim()}
            onClick={() => {
              saveEmployee(draft);
              setDirty(false);
              saved.show(t("peopleSaved"));
            }}
          >
            {t("commonSave")}
          </Button>
        </div>
      </div>
    </section>
  );
}
