"use client";

import {
  Button,
  Combobox,
  type ComboboxOption,
  SegmentedControl,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { useCallback, useMemo, useState } from "react";
import Icon from "../../../components/Icon";
import { NotAllowed } from "../../../components/NotAllowed";
import { useI18n } from "../../../lib/i18n";
import { memberDisplayName } from "../../../lib/members";
import { opsApi } from "../../../shared/api";
import { useCan } from "../../../shared/capabilities";
import {
  useIamMemberReview,
  useIamPermissionReview,
  useIamPermissions,
  useSiteOptions,
} from "../api/iam";
import { useMemberScan } from "../api/members";
import { MemberReviewView } from "./MemberReviewView";
import {
  type AccessReviewMode,
  type AccessReviewUrlState,
  buildReviewSearch,
  reviewStateFromSearch,
  type ScopeFilter,
} from "./model/review-query";
import { PermissionReviewView } from "./PermissionReviewView";

const ALL_SCOPES = "__all__";

function downloadBlob(blob: Blob, filename: string) {
  const url = URL.createObjectURL(blob);
  const anchor = document.createElement("a");
  anchor.href = url;
  anchor.download = filename;
  document.body.append(anchor);
  anchor.click();
  anchor.remove();
  URL.revokeObjectURL(url);
}

export function AccessReviewPage() {
  const can = useCan();
  if (!can("iam.review.read")) {
    return <NotAllowed />;
  }
  return <AccessReviewContent />;
}

function AccessReviewContent() {
  const { t, locale } = useI18n();
  const can = useCan();
  const router = useRouter();
  const pathname = usePathname();
  const searchParams = useSearchParams();
  const state = reviewStateFromSearch(searchParams.toString());
  const [exporting, setExporting] = useState(false);

  const updateState = useCallback(
    (patch: Partial<AccessReviewUrlState>) => {
      const next: AccessReviewUrlState = { ...state, ...patch };
      const qs = buildReviewSearch(next).toString();
      router.replace(qs ? `${pathname}?${qs}` : pathname, { scroll: false });
    },
    [state, pathname, router],
  );

  const permissionsQuery = useIamPermissions(true);
  const membersQuery = useMemberScan(state.mode === "member" ? "" : null);
  const { sites } = useSiteOptions(can("structure.sites.read"));
  const siteNames = useMemo(
    () => new Map(sites.map((s) => [s.id, s.name])),
    [sites],
  );

  const permissionOptions = useMemo<ComboboxOption[]>(() => {
    const groups = permissionsQuery.data ?? [];
    return groups.flatMap((group) =>
      group.permissions.map((perm) => ({
        value: perm.key,
        label: locale === "fa" ? perm.title_fa : perm.title_en,
        description: perm.key,
        group: group.module,
      })),
    );
  }, [permissionsQuery.data, locale]);

  const memberOptions = useMemo<ComboboxOption[]>(() => {
    const members = membersQuery.data ?? [];
    return members.map((m) => ({
      value: m.subject,
      label: memberDisplayName(m, locale),
      description: m.phone || m.email || undefined,
    }));
  }, [membersQuery.data, locale]);

  const permissionReviewQuery = useIamPermissionReview(
    state.permission,
    {
      scope_type: state.scopeType || undefined,
      scope_id: state.scopeId || undefined,
    },
    state.mode === "permission" && Boolean(state.permission),
  );

  const memberReviewQuery = useIamMemberReview(
    state.subject,
    state.mode === "member" && Boolean(state.subject),
  );

  const canExport =
    (state.mode === "permission" && Boolean(state.permission)) ||
    (state.mode === "member" && Boolean(state.subject));

  async function handleExportCsv() {
    if (!canExport) return;
    setExporting(true);
    try {
      if (state.mode === "permission") {
        const blob = await opsApi.exportIamPermissionReviewCsv(
          state.permission,
          {
            scope_type: state.scopeType || undefined,
            scope_id: state.scopeId || undefined,
          },
        );
        downloadBlob(blob, `access-review-${state.permission}.csv`);
      } else {
        const blob = await opsApi.exportIamMemberReviewCsv(state.subject);
        downloadBlob(blob, `access-review-${state.subject}.csv`);
      }
    } finally {
      setExporting(false);
    }
  }

  return (
    <div className="mx-auto max-w-6xl space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <SegmentedControl
          aria-label={t("accessReviewTitle")}
          value={state.mode}
          onChange={(next) => updateState({ mode: next as AccessReviewMode })}
          options={[
            { value: "permission", label: t("accessReviewModePermission") },
            { value: "member", label: t("accessReviewModeMember") },
          ]}
        />

        <Button
          type="button"
          variant="outline"
          size="touch"
          disabled={!canExport || exporting}
          onClick={() => void handleExportCsv()}
        >
          <Icon name="arrowIn" />
          <span>{t("accessReviewExportCsv")}</span>
        </Button>
      </div>

      <div className="flex flex-wrap items-center gap-3">
        {state.mode === "permission" ? (
          <>
            <div className="min-w-64 flex-1">
              <Combobox
                trigger="button"
                aria-label={t("accessReviewPickPermission")}
                placeholder={t("accessReviewPickPermission")}
                searchPlaceholder={t("accessReviewSearchPlaceholder")}
                emptyText={t("accessReviewNoOptionMatch")}
                options={permissionOptions}
                value={state.permission}
                onChange={(next) => updateState({ permission: next })}
                locale={locale === "fa" ? "fa-IR" : "en-US"}
              />
            </div>
            <div className="w-48">
              <Select
                value={state.scopeType || ALL_SCOPES}
                onValueChange={(next) =>
                  updateState({
                    scopeType: (next === ALL_SCOPES ? "" : next) as ScopeFilter,
                    scopeId: next === ALL_SCOPES ? "" : state.scopeId,
                  })
                }
              >
                <SelectTrigger aria-label={t("accessReviewScopeColumn")}>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value={ALL_SCOPES}>
                    {t("accessReviewScopeAll")}
                  </SelectItem>
                  <SelectItem value="org">
                    {t("accessReviewScopeOrg")}
                  </SelectItem>
                  <SelectItem value="site">
                    {t("accessReviewScopeSite")}
                  </SelectItem>
                  <SelectItem value="location">
                    {t("accessReviewScopeLocation")}
                  </SelectItem>
                </SelectContent>
              </Select>
            </div>
          </>
        ) : (
          <div className="min-w-64 flex-1">
            <Combobox
              trigger="button"
              aria-label={t("accessReviewPickMember")}
              placeholder={t("accessReviewPickMember")}
              searchPlaceholder={t("accessReviewSearchPlaceholder")}
              emptyText={t("accessReviewNoOptionMatch")}
              options={memberOptions}
              value={state.subject}
              onChange={(next) => updateState({ subject: next })}
              locale={locale === "fa" ? "fa-IR" : "en-US"}
            />
          </div>
        )}
      </div>

      {state.mode === "permission" ? (
        <PermissionReviewView
          permission={state.permission}
          data={permissionReviewQuery.data}
          isLoading={permissionReviewQuery.isLoading}
          isError={permissionReviewQuery.isError}
          onRetry={() => void permissionReviewQuery.refetch()}
          siteNames={siteNames}
        />
      ) : (
        <MemberReviewView
          subject={state.subject}
          data={memberReviewQuery.data}
          isLoading={memberReviewQuery.isLoading}
          isError={memberReviewQuery.isError}
          onRetry={() => void memberReviewQuery.refetch()}
          siteNames={siteNames}
        />
      )}
    </div>
  );
}
