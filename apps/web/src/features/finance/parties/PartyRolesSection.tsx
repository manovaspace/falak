import type { Party, PartyRole } from "@falak/core/api/generated";
import {
  Button,
  Field,
  FieldMessage,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import { OptionalWheelDatePicker } from "../../../components/OptionalWheelDatePicker";
import { PARTY_ROLE_LABEL_KEYS, PARTY_ROLES } from "../../../lib/party-rules";
import { formatDateTime } from "../../../shared/format-date";
import type { PartyDetailSheetState } from "./use-party-detail-sheet";

/** The party's roles, with the add-role form and the remove action. */
export function PartyRolesSection({
  sheet,
  party,
}: {
  sheet: PartyDetailSheetState;
  party: Party;
}) {
  const {
    t,
    locale,
    canWrite,
    addingRole,
    setAddingRole,
    existingRoles,
    roleValue,
    setRoleValue,
    roleSince,
    setRoleSince,
    roleUntil,
    setRoleUntil,
    roleErrorKey,
    setRoleErrorKey,
    addRole,
    removeRole,
    submitRole,
    setConfirmRemoveRole,
  } = sheet;
  return (
    <section className="flex flex-col gap-3 rounded-xl border border-border p-3">
      <div className="flex items-center justify-between gap-2">
        <h3 className="m-0 text-sm font-semibold text-foreground">
          {t("partyRolesTitle")}
        </h3>
        {canWrite && !addingRole && (
          <Button
            type="button"
            variant="outline"
            size="touch"
            onClick={() => {
              const nextAvailable =
                PARTY_ROLES.find((r) => !existingRoles.has(r)) ?? "staff";
              setRoleValue(nextAvailable);
              setRoleErrorKey(null);
              setAddingRole(true);
            }}
          >
            {t("partyAddRole")}
          </Button>
        )}
      </div>

      {(party.roles ?? []).length === 0 ? (
        <p className="m-0 text-xs text-muted-foreground">
          {t("partyRolesEmpty")}
        </p>
      ) : (
        <div className="flex flex-col gap-2">
          {(party.roles ?? []).map((item) => (
            <div
              key={item.id}
              className="flex min-w-0 items-center justify-between gap-2 rounded-lg bg-muted/40 p-2.5"
            >
              <div className="flex min-w-0 flex-col gap-0.5">
                <span className="text-sm font-medium text-foreground">
                  {t(PARTY_ROLE_LABEL_KEYS[item.role])}
                </span>
                {(item.since || item.until) && (
                  <span className="text-xs text-muted-foreground">
                    {[
                      item.since
                        ? formatDateTime(item.since, locale, {
                            time: false,
                            short: true,
                          })
                        : "",
                      item.until
                        ? formatDateTime(item.until, locale, {
                            time: false,
                            short: true,
                          })
                        : "",
                    ]
                      .filter(Boolean)
                      .join(" — ")}
                  </span>
                )}
              </div>
              {canWrite && (
                <Button
                  type="button"
                  variant="ghost"
                  size="touch"
                  disabled={removeRole.isPending}
                  onClick={() => setConfirmRemoveRole(item.role)}
                >
                  {t("partyRemoveRole")}
                </Button>
              )}
            </div>
          ))}
        </div>
      )}

      {canWrite && addingRole && (
        <div className="flex flex-col gap-3 rounded-lg border border-border p-3">
          <Field label={t("partyRolesTitle")} htmlFor="party-role-select">
            <Select
              value={roleValue}
              onValueChange={(value) => setRoleValue(value as PartyRole)}
            >
              <SelectTrigger
                id="party-role-select"
                size="touch"
                className="w-full"
              >
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {PARTY_ROLES.map((r) => (
                  <SelectItem key={r} value={r}>
                    {t(PARTY_ROLE_LABEL_KEYS[r])}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </Field>
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <Field label={t("partyRoleSince")}>
              <OptionalWheelDatePicker
                value={roleSince}
                onChange={setRoleSince}
                placeholder={t("partyRoleSince")}
                className="max-lg:min-h-11 max-lg:[&_button]:min-h-11"
              />
            </Field>
            <Field label={t("partyRoleUntil")}>
              <OptionalWheelDatePicker
                value={roleUntil}
                onChange={setRoleUntil}
                placeholder={t("partyRoleUntil")}
                className="max-lg:min-h-11 max-lg:[&_button]:min-h-11"
              />
            </Field>
          </div>
          {roleErrorKey && (
            <FieldMessage variant="error" role="alert">
              {t(roleErrorKey)}
            </FieldMessage>
          )}
          <div className="flex flex-wrap gap-2">
            <Button
              type="button"
              variant="secondary"
              size="touch"
              onClick={() => {
                setAddingRole(false);
                setRoleErrorKey(null);
              }}
            >
              {t("cancel")}
            </Button>
            <Button
              type="button"
              size="touch"
              disabled={addRole.isPending}
              onClick={() => void submitRole()}
            >
              {t("save")}
            </Button>
          </div>
        </div>
      )}
    </section>
  );
}
