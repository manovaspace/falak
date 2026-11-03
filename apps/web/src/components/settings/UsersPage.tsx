"use client";

import type { RoleAssignment } from "@fryto/ops-core/api/generated";
import {
  Button,
  EntityBrowser,
  FieldMessage,
  Input,
  Label,
  Select,
  SelectableOptionCard,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@manovaspace/ui";
import { useQuery } from "@tanstack/react-query";
import { type FormEvent, useMemo, useState } from "react";
import { opsApi } from "../../lib/api";
import { usePermissions } from "../../lib/auth";
import { countLabel } from "../../lib/count-label";
import {
  isAdminRole,
  useAccounts,
  useUpdateAccountName,
} from "../../lib/data/accounts";
import {
  type AssignmentScopeChoice,
  assignmentInput,
  type IamRole,
  iamErrorKey,
  roleName,
  scopeValidationKey,
  useCreateIamAssignment,
  useDeleteIamAssignment,
  useIamAssignments,
  useIamRoles,
} from "../../lib/data/iam";
import { inventoryKeys } from "../../lib/data/inventory";
import { displayName } from "../../lib/display-name";
import { formatNumber } from "../../lib/format";
import { useI18n } from "../../lib/i18n";
import { normalizeSearchText } from "../../lib/search-text";
import AdaptiveEntityTable from "../AdaptiveEntityTable";
import { useDialog } from "../Dialog";
import { InlineLoadError } from "../InlineLoadError";
import ListToolbar from "../ListToolbar";
import NotAllowed from "../NotAllowed";
import ResponsiveSheet from "../Sheet";
import { ClocheEmptyState, ToneBadge } from "../ui";

type LocationOption = { id: string; name: Record<"fa" | "en", string> };

/** Location names for the scope picker; the picker still works while it loads. */
function useLocationOptions(enabled: boolean) {
  const query = useQuery({
    queryKey: [...inventoryKeys.locations, "scope-options"],
    queryFn: () => opsApi.listLocations({ page: 1, page_size: 100 }),
    enabled,
  });
  const locations: LocationOption[] = (query.data?.items ?? []).map(
    (location) => ({
      id: location.id,
      name: { fa: location.name_fa, en: location.name_en },
    }),
  );
  return { locations, isPending: query.isPending, isError: query.isError };
}

function ScopePicker({
  value,
  onChange,
  locations,
  locale,
}: {
  value: AssignmentScopeChoice;
  onChange: (next: AssignmentScopeChoice) => void;
  locations: readonly LocationOption[];
  locale: "fa" | "en";
}) {
  const { t } = useI18n();
  const locationId = value.kind === "location" ? value.locationId : "";
  // Switching back to a location keeps the last pick instead of clearing it.
  const [lastLocation, setLastLocation] = useState(locationId);
  return (
    <fieldset className="m-0 grid gap-2 border-0 p-0">
      <legend className="mb-1 p-0 text-xs font-semibold text-foreground">
        {t("iamAssignmentScope")}
      </legend>
      <div className="grid gap-2 sm:grid-cols-2">
        <SelectableOptionCard
          name="iam-scope"
          value="organization"
          selected={value.kind === "organization"}
          onSelect={() => onChange({ kind: "organization" })}
          label={t("iamAssignmentScopeOrg")}
        />
        <SelectableOptionCard
          name="iam-scope"
          value="location"
          selected={value.kind === "location"}
          onSelect={() =>
            onChange({ kind: "location", locationId: lastLocation })
          }
          label={t("iamAssignmentScopeLocation")}
        />
      </div>
      {value.kind === "location" && (
        <div className="grid gap-1.5">
          <Label htmlFor="iam-scope-location-select">
            {t("iamAssignmentLocation")}
          </Label>
          <Select
            value={locationId || undefined}
            onValueChange={(next: string) => {
              setLastLocation(next);
              onChange({ kind: "location", locationId: next });
            }}
          >
            <SelectTrigger
              id="iam-scope-location-select"
              className="h-11 rounded-lg border-border bg-card text-sm text-foreground"
            >
              <SelectValue
                placeholder={t("iamAssignmentLocationPlaceholder")}
              />
            </SelectTrigger>
            <SelectContent className="max-h-60">
              {locations.map((location) => (
                <SelectItem key={location.id} value={location.id}>
                  {location.name[locale]}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
      )}
    </fieldset>
  );
}

function AccountAccessSheet({
  account,
  roles,
  locations,
  onClose,
}: {
  account: RoleAssignment;
  roles: readonly IamRole[];
  locations: readonly LocationOption[];
  onClose: () => void;
}) {
  const { locale, t } = useI18n();
  const permissions = usePermissions();
  const { confirm } = useDialog();
  const canReadRoles = permissions.has("iam.roles.read");
  const canAssign = permissions.has("iam.assignments.manage");
  const canManageAdmins = permissions.has("users.admins.manage");
  const assignments = useIamAssignments(account.subject, canReadRoles);
  const rename = useUpdateAccountName();
  const createAssignment = useCreateIamAssignment();
  const deleteAssignment = useDeleteIamAssignment();
  const [name, setName] = useState(account.display_name ?? "");
  const [nameError, setNameError] = useState<string | null>(null);
  const [roleKey, setRoleKey] = useState("");
  const [scope, setScope] = useState<AssignmentScopeChoice>({
    kind: "organization",
  });
  const [grantError, setGrantError] = useState<string | null>(null);
  const [grantSaved, setGrantSaved] = useState(false);
  const locked =
    !canManageAdmins && account.roles.some((role) => isAdminRole(role));
  const named = displayName(account.display_name)[locale];
  const locationName = (id: string) =>
    locations.find((location) => location.id === id)?.name[locale] ?? id;

  const saveName = async (event: FormEvent) => {
    event.preventDefault();
    const trimmed = name.trim();
    if (!trimmed) {
      setNameError(t("profileNameRequired"));
      return;
    }
    setNameError(null);
    try {
      await rename.mutateAsync({ subject: account.subject, name: trimmed });
    } catch (cause) {
      setNameError(t(iamErrorKey(cause)));
    }
  };

  const grant = async (event: FormEvent) => {
    event.preventDefault();
    setGrantSaved(false);
    if (!roleKey) {
      setGrantError(t("iamAssignmentRoleRequired"));
      return;
    }
    const scopeError = scopeValidationKey(scope);
    if (scopeError) {
      setGrantError(t(scopeError));
      return;
    }
    const input = assignmentInput(account.subject, roleKey, scope);
    if (!input) {
      setGrantError(t("iamAssignmentRoleRequired"));
      return;
    }
    setGrantError(null);
    try {
      await createAssignment.mutateAsync(input);
      setRoleKey("");
      setScope({ kind: "organization" });
      setGrantSaved(true);
    } catch (cause) {
      setGrantError(t(iamErrorKey(cause)));
    }
  };

  const revoke = async (id: string, label: string) => {
    setGrantSaved(false);
    const confirmed = await confirm({
      title: t("iamAssignmentRevokeTitle"),
      body: `${label} — ${t("iamAssignmentRevokeBody")}`,
      confirmLabel: t("iamAssignmentRevoke"),
      tone: "danger",
    });
    if (!confirmed) return;
    try {
      await deleteAssignment.mutateAsync(id);
      setGrantError(null);
    } catch (cause) {
      setGrantError(t(iamErrorKey(cause)));
    }
  };

  return (
    <ResponsiveSheet
      variant="full"
      title={named}
      subtitle={account.subject}
      onClose={onClose}
    >
      <div className="grid gap-6">
        <form onSubmit={saveName} className="grid gap-3">
          <div className="grid gap-1.5">
            <Label htmlFor="iam-account-name">{t("iamUserName")}</Label>
            <Input
              id="iam-account-name"
              value={name}
              maxLength={120}
              disabled={locked}
              placeholder={t("profileNamePlaceholder")}
              aria-invalid={nameError ? true : undefined}
              onChange={(event) => {
                setName(event.target.value);
                setNameError(null);
              }}
            />
            {nameError && <FieldMessage>{nameError}</FieldMessage>}
          </div>
          <div className="flex flex-wrap gap-2">
            <Button
              type="submit"
              className="touch-target"
              disabled={locked || rename.isPending}
            >
              {t("iamUserNameSave")}
            </Button>
            <Button
              type="button"
              variant="secondary"
              className="touch-target"
              onClick={onClose}
            >
              {t("cancel")}
            </Button>
          </div>
          {locked && (
            <p className="m-0 text-xs text-muted-foreground">
              {t("accountRoleForbidden")}
            </p>
          )}
        </form>

        <section aria-labelledby="iam-grants" className="grid gap-3">
          <div className="grid gap-1">
            <h3 id="iam-grants" className="m-0 text-sm font-bold">
              {t("iamAssignments")}
            </h3>
            <p className="m-0 text-xs text-muted-foreground">
              {t("iamAssignmentsHint")}
            </p>
          </div>

          {!canReadRoles ? (
            <FieldMessage appearance="callout" variant="info">
              {t("iamAssignmentNeedsRoles")}
            </FieldMessage>
          ) : assignments.isPending ? (
            <p className="m-0 text-sm text-muted-foreground">{t("loading")}</p>
          ) : assignments.isError ? (
            <InlineLoadError
              message={t("iamAssignmentsLoadFailed")}
              onRetry={() => void assignments.refetch()}
            />
          ) : (assignments.data ?? []).length === 0 ? (
            <ClocheEmptyState title={t("iamAssignmentsEmpty")} />
          ) : (
            <ul className="m-0 grid list-none gap-2 p-0">
              {(assignments.data ?? []).map((entry) => {
                const label = roleName(roles, entry.role);
                const scopeLabel = entry.scope
                  ? `${t("iamAssignmentScopeLocation")}: ${locationName(entry.scope.id)}`
                  : t("iamAssignmentScopeOrg");
                return (
                  <li
                    key={entry.id}
                    className="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-border bg-card p-3"
                  >
                    <div className="grid gap-1">
                      <strong className="text-sm">{label}</strong>
                      <span className="text-xs text-muted-foreground">
                        {scopeLabel}
                      </span>
                    </div>
                    <Button
                      type="button"
                      variant="outline"
                      className="touch-target px-3 text-xs text-destructive"
                      disabled={!canAssign || deleteAssignment.isPending}
                      onClick={() => void revoke(entry.id, label)}
                    >
                      {t("iamAssignmentRevoke")}
                    </Button>
                  </li>
                );
              })}
            </ul>
          )}

          {canAssign && canReadRoles && (
            <form
              onSubmit={grant}
              className="grid gap-3 rounded-xl border border-border p-3"
            >
              <h4 className="m-0 text-xs font-bold text-foreground">
                {t("iamAssignmentAdd")}
              </h4>
              <div className="grid gap-1.5">
                <Label htmlFor="iam-assignment-role">
                  {t("iamAssignmentRole")}
                </Label>
                <Select
                  value={roleKey || undefined}
                  onValueChange={(next: string) => {
                    setRoleKey(next);
                    setGrantError(null);
                    setGrantSaved(false);
                  }}
                >
                  <SelectTrigger
                    id="iam-assignment-role"
                    className="h-11 rounded-lg border-border bg-card text-sm text-foreground"
                  >
                    <SelectValue placeholder={t("iamAssignmentChooseRole")} />
                  </SelectTrigger>
                  <SelectContent className="max-h-60">
                    {roles.map((role) => (
                      <SelectItem key={role.key} value={role.key}>
                        {role.name}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
              <ScopePicker
                value={scope}
                onChange={(next) => {
                  setScope(next);
                  setGrantError(null);
                  setGrantSaved(false);
                }}
                locations={locations}
                locale={locale}
              />
              {grantError && (
                <FieldMessage appearance="callout" icon={false}>
                  {grantError}
                </FieldMessage>
              )}
              {grantSaved && (
                <FieldMessage variant="success">
                  {t("iamAssignmentAdded")}
                </FieldMessage>
              )}
              <Button
                type="submit"
                className="touch-target justify-self-start"
                disabled={createAssignment.isPending}
              >
                {t("iamAssignmentAdd")}
              </Button>
            </form>
          )}

          {!canAssign && (
            <FieldMessage appearance="callout" variant="info">
              {t("iamAssignmentNoAccess")}
            </FieldMessage>
          )}
        </section>
      </div>
    </ResponsiveSheet>
  );
}

/** Settings → Users: accounts, their roles, and the scope each grant applies to. */
export function UsersPage() {
  const { locale, t } = useI18n();
  const permissions = usePermissions();
  const canRead = permissions.has("users.staff.manage");
  const canReadRoles = permissions.has("iam.roles.read");
  const accounts = useAccounts(canRead);
  const roles = useIamRoles(canReadRoles);
  const locations = useLocationOptions(canReadRoles);
  const [query, setQuery] = useState("");
  const [editing, setEditing] = useState<RoleAssignment | null>(null);

  const normalizedQuery = normalizeSearchText(query);
  const items = useMemo(() => {
    const all = accounts.data?.items ?? [];
    if (!normalizedQuery) return all;
    return all.filter((account) =>
      normalizeSearchText(
        `${account.display_name ?? ""} ${account.subject}`,
      ).includes(normalizedQuery),
    );
  }, [accounts.data, normalizedQuery]);

  if (!canRead) return <NotAllowed />;

  const countText = `${formatNumber(items.length, locale)} ${countLabel(
    "row",
    items.length,
    t,
  )}`;

  const tableState = {
    isLoading: accounts.isPending,
    isError: accounts.isError,
    isEmpty: items.length === 0,
    hasActiveFilters: Boolean(normalizedQuery),
    loadErrorMessage: t("iamUsersLoadFailed"),
    emptyMessage: t("iamUsersEmpty"),
    emptyFilteredMessage: t("iamUsersNoMatch"),
    clearFiltersLabel: t("clearFilter"),
    onClearFilters: () => setQuery(""),
    emptyContent: <ClocheEmptyState title={t("iamUsersEmpty")} />,
    loadingRows: 4,
  };

  return (
    <div className="page !pt-1 !pb-4">
      <EntityBrowser
        className="space-y-3 !py-0 sm:!py-1 max-w-6xl"
        title={t("iamUsersTitle")}
        description={`${t("iamUsersHint")} · ${countText}`}
        toolbar={
          <ListToolbar
            id="iam-users"
            search={{
              value: query,
              onChange: setQuery,
              placeholder: t("iamUserSearchPlaceholder"),
            }}
          />
        }
      >
        <AdaptiveEntityTable
          colSpan={3}
          state={tableState}
          header={
            <TableHeader>
              <TableRow className="border-b border-border bg-muted/30">
                <TableHead className="px-4 py-2.5 text-xs font-semibold text-muted-foreground">
                  {t("iamUserName")}
                </TableHead>
                <TableHead className="px-4 py-2.5 text-xs font-semibold text-muted-foreground">
                  {t("iamBaseRoles")}
                </TableHead>
                <TableHead className="px-4 py-2.5 text-end text-xs font-semibold text-muted-foreground">
                  {t("status")}
                </TableHead>
              </TableRow>
            </TableHeader>
          }
          mobile={
            <ul className="m-0 grid list-none divide-y divide-border p-0">
              {items.map((account) => {
                const named = displayName(account.display_name)[locale];
                return (
                  <li key={account.subject} className="grid gap-2 p-4">
                    <div className="min-w-0">
                      <strong className="block truncate">{named}</strong>
                      <span
                        dir="ltr"
                        className="block truncate text-[11px] text-muted-foreground"
                      >
                        {account.subject}
                      </span>
                    </div>
                    <div className="flex flex-wrap items-center justify-between gap-2">
                      <div className="flex flex-wrap items-center gap-1.5">
                        {account.roles.length === 0 ? (
                          <ToneBadge tone="warning">
                            {t("accountAwaitingRole")}
                          </ToneBadge>
                        ) : (
                          account.roles.map((role) => (
                            <ToneBadge key={role}>{t(role)}</ToneBadge>
                          ))
                        )}
                      </div>
                      <Button
                        type="button"
                        variant="secondary"
                        className="touch-target px-3 text-xs"
                        onClick={() => setEditing(account)}
                      >
                        {t("iamUserManage")}
                      </Button>
                    </div>
                  </li>
                );
              })}
            </ul>
          }
        >
          {items.map((account) => {
            const named = displayName(account.display_name)[locale];
            return (
              <TableRow
                key={account.subject}
                className="border-b border-border last:border-b-0"
              >
                <TableCell className="px-4 py-3">
                  <strong className="block truncate text-sm">{named}</strong>
                  <span
                    dir="ltr"
                    className="block truncate text-[11px] text-muted-foreground"
                  >
                    {account.subject}
                  </span>
                </TableCell>
                <TableCell className="px-4 py-3">
                  <div className="flex flex-wrap items-center gap-1.5">
                    {account.roles.length === 0 ? (
                      <ToneBadge tone="warning">
                        {t("accountAwaitingRole")}
                      </ToneBadge>
                    ) : (
                      account.roles.map((role) => (
                        <ToneBadge key={role}>{t(role)}</ToneBadge>
                      ))
                    )}
                  </div>
                </TableCell>
                <TableCell className="px-4 py-3 text-end">
                  <Button
                    type="button"
                    variant="secondary"
                    className="touch-target px-3 text-xs"
                    onClick={() => setEditing(account)}
                  >
                    {t("iamUserManage")}
                  </Button>
                </TableCell>
              </TableRow>
            );
          })}
        </AdaptiveEntityTable>
      </EntityBrowser>

      {editing && (
        <AccountAccessSheet
          key={editing.subject}
          account={editing}
          roles={roles.data ?? []}
          locations={locations.locations}
          onClose={() => setEditing(null)}
        />
      )}
    </div>
  );
}

export default UsersPage;
