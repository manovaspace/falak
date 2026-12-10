"use client";

import type { AssetClass } from "@falak/core/api/generated";
import {
  Button,
  Checkbox,
  EmptyState,
  Field,
  FieldMessage,
  Input,
  Label,
  Row,
  RowList,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
  Skeleton,
} from "@manovaspace/ui";
import { useState } from "react";
import Icon from "../../components/Icon";
import { InlineLoadError } from "../../components/InlineLoadError";
import ResponsiveSheet from "../../components/Sheet";
import { ToneBadge } from "../../components/ui";
import { useI18n } from "../../lib/i18n";
import { useCan } from "../../shared/capabilities";
import { apiErrorMessageKey } from "../../shared/errors";
import {
  useAssetClasses,
  useCreateAssetClass,
  useUpdateAssetClass,
} from "./api/assets";
import {
  buildClassInput,
  type ClassFormValues,
  emptyClassForm,
  validateClassForm,
} from "./model/assets";
import { buildClassPatchInput } from "./model/patch";

export function AssetClassesSection() {
  const { t, localizeDigits } = useI18n();
  const can = useCan();
  const canManage = can("assets.classes.manage");
  const [includeInactive, setIncludeInactive] = useState(false);
  const [sheetTarget, setSheetTarget] = useState<AssetClass | "new" | null>(
    null,
  );

  const classesQuery = useAssetClasses(includeInactive, true);

  if (classesQuery.isPending) {
    return (
      <div className="space-y-3" aria-busy="true">
        <div className="flex h-16 w-full">
          <Skeleton className="w-full" />
        </div>
        <div className="flex h-16 w-full">
          <Skeleton className="w-full" />
        </div>
      </div>
    );
  }

  if (classesQuery.isError) {
    return (
      <InlineLoadError
        message={t("assetsClassesLoadError")}
        onRetry={() => void classesQuery.refetch()}
      />
    );
  }

  const classes = classesQuery.data ?? [];

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex items-center gap-2">
          <Checkbox
            id="classes-include-inactive"
            checked={includeInactive}
            onCheckedChange={(v) => setIncludeInactive(v === true)}
          />
          <Label htmlFor="classes-include-inactive">
            {t("assetsClassesShowInactive")}
          </Label>
        </div>
        {canManage && (
          <Button
            type="button"
            size="touch"
            onClick={() => setSheetTarget("new")}
          >
            <Icon name="plus" className="size-4" />
            <span>{t("assetsClassesNewAction")}</span>
          </Button>
        )}
      </div>

      {classes.length === 0 ? (
        <EmptyState
          icon={<Icon name="tag" className="size-7" />}
          title={t("assetsClassesEmptyTitle")}
          description={t("assetsClassesEmptyHint")}
          action={
            canManage ? (
              <Button
                type="button"
                size="touch"
                onClick={() => setSheetTarget("new")}
              >
                {t("assetsClassesNewAction")}
              </Button>
            ) : undefined
          }
        />
      ) : (
        <RowList variant="inset">
          {classes.map((cls) => (
            <Row
              key={cls.id}
              onPress={canManage ? () => setSheetTarget(cls) : undefined}
              chevron={canManage}
              trailing={
                <ToneBadge tone={cls.is_active ? "success" : "neutral"}>
                  {t(
                    cls.is_active ? "assetsClassActive" : "assetsClassInactive",
                  )}
                </ToneBadge>
              }
            >
              <div className="flex min-w-0 flex-col gap-1 py-1 text-start">
                <span className="font-semibold text-foreground">
                  {cls.name}
                </span>
                <div className="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
                  <span>
                    {t(
                      cls.depreciation_method === "straight_line"
                        ? "assetsClassDepreciationStraightLine"
                        : "assetsClassDepreciationNone",
                    )}
                  </span>
                  {cls.useful_life_months != null && (
                    <>
                      <span>·</span>
                      <span>
                        {t("assetsClassUsefulLife")}:{" "}
                        {localizeDigits(String(cls.useful_life_months))}
                      </span>
                    </>
                  )}
                  {cls.residual_percent != null && (
                    <>
                      <span>·</span>
                      <span>
                        {localizeDigits(String(cls.residual_percent))}%
                      </span>
                    </>
                  )}
                  {cls.service_interval_days != null && (
                    <>
                      <span>·</span>
                      <span>
                        {t("assetsClassServiceInterval")}:{" "}
                        {localizeDigits(String(cls.service_interval_days))}
                      </span>
                    </>
                  )}
                </div>
              </div>
            </Row>
          ))}
        </RowList>
      )}

      {sheetTarget !== null && (
        <AssetClassSheet
          editing={sheetTarget === "new" ? null : sheetTarget}
          onClose={() => setSheetTarget(null)}
        />
      )}
    </div>
  );
}

function AssetClassSheet({
  editing,
  onClose,
}: {
  editing: AssetClass | null;
  onClose: () => void;
}) {
  const { t } = useI18n();
  const [form, setForm] = useState<ClassFormValues>(() =>
    emptyClassForm(editing),
  );
  const [attempted, setAttempted] = useState(false);
  const [saveError, setSaveError] = useState<string | null>(null);
  const create = useCreateAssetClass();
  const update = useUpdateAssetClass();
  const pending = create.isPending || update.isPending;
  const errors = validateClassForm(form);

  const errText = (field: keyof ClassFormValues) =>
    attempted && errors[field] ? t(errors[field]) : null;

  const submit = () => {
    setAttempted(true);
    if (Object.keys(errors).length > 0 || pending) return;
    setSaveError(null);
    if (editing) {
      update.mutate(
        { id: editing.id, body: buildClassPatchInput(form) },
        {
          onSuccess: onClose,
          onError: (err) => setSaveError(t(apiErrorMessageKey(err))),
        },
      );
    } else {
      create.mutate(buildClassInput(form), {
        onSuccess: onClose,
        onError: (err) => setSaveError(t(apiErrorMessageKey(err))),
      });
    }
  };

  return (
    <ResponsiveSheet
      variant="full"
      title={t(editing ? "assetsClassesEditTitle" : "assetsClassesCreateTitle")}
      onClose={onClose}
      footer={
        <>
          <Button
            type="button"
            variant="outline"
            size="touch"
            onClick={onClose}
          >
            {t("cancel")}
          </Button>
          <Button
            type="button"
            size="touch"
            disabled={pending}
            onClick={submit}
          >
            {t("assetsSaveConfirm")}
          </Button>
        </>
      }
    >
      <div className="flex flex-col gap-4">
        {saveError && (
          <p role="alert" className="m-0 text-sm text-destructive">
            {saveError}
          </p>
        )}
        <Field label={t("assetsClassName")} htmlFor="class-name" required>
          <Input
            id="class-name"
            maxLength={120}
            value={form.name}
            onChange={(e) => setForm({ ...form, name: e.target.value })}
          />
          {errText("name") && (
            <FieldMessage variant="error">{errText("name")}</FieldMessage>
          )}
        </Field>

        <Field label={t("assetsClassDepreciation")} htmlFor="class-depr">
          <Select
            value={form.depreciationMethod}
            onValueChange={(val) =>
              setForm({
                ...form,
                depreciationMethod: val as "none" | "straight_line",
              })
            }
          >
            <SelectTrigger id="class-depr">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="none">
                {t("assetsClassDepreciationNone")}
              </SelectItem>
              <SelectItem value="straight_line">
                {t("assetsClassDepreciationStraightLine")}
              </SelectItem>
            </SelectContent>
          </Select>
        </Field>

        <div className="grid grid-cols-1 gap-3.5 sm:grid-cols-3">
          <Field label={t("assetsClassUsefulLife")} htmlFor="class-life">
            <Input
              id="class-life"
              dir="ltr"
              inputMode="numeric"
              value={form.usefulLifeMonths}
              onChange={(e) =>
                setForm({ ...form, usefulLifeMonths: e.target.value })
              }
            />
            {errText("usefulLifeMonths") && (
              <FieldMessage variant="error">
                {errText("usefulLifeMonths")}
              </FieldMessage>
            )}
          </Field>

          <Field
            label={t("assetsClassResidualPercent")}
            htmlFor="class-residual"
          >
            <Input
              id="class-residual"
              dir="ltr"
              inputMode="numeric"
              value={form.residualPercent}
              onChange={(e) =>
                setForm({ ...form, residualPercent: e.target.value })
              }
            />
            {errText("residualPercent") && (
              <FieldMessage variant="error">
                {errText("residualPercent")}
              </FieldMessage>
            )}
          </Field>

          <Field
            label={t("assetsClassServiceInterval")}
            htmlFor="class-service"
          >
            <Input
              id="class-service"
              dir="ltr"
              inputMode="numeric"
              value={form.serviceIntervalDays}
              onChange={(e) =>
                setForm({ ...form, serviceIntervalDays: e.target.value })
              }
            />
            {errText("serviceIntervalDays") && (
              <FieldMessage variant="error">
                {errText("serviceIntervalDays")}
              </FieldMessage>
            )}
          </Field>
        </div>

        <div className="flex items-center gap-2 pt-1">
          <Checkbox
            id="class-active"
            checked={form.isActive}
            onCheckedChange={(v) => setForm({ ...form, isActive: v === true })}
          />
          <Label htmlFor="class-active">{t("assetsClassActive")}</Label>
        </div>
      </div>
    </ResponsiveSheet>
  );
}
