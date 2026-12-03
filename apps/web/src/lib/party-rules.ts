import type {
  CurrentAccountDirection,
  CurrentAccountMovementKind,
  PartyKind,
  PartyPaymentDetailKind,
  PartyRole,
} from "@falak/core/api/generated";
import type { MessageKey } from "./i18n";

export const PARTY_ROLES = [
  "staff",
  "supplier",
  "customer",
  "landlord",
  "owner",
  "courier",
  "authority",
] as const satisfies readonly PartyRole[];

export const PARTY_ROLE_LABEL_KEYS: Record<PartyRole, MessageKey> = {
  staff: "partyRoleStaff",
  supplier: "partyRoleSupplier",
  customer: "partyRoleCustomer",
  landlord: "partyRoleLandlord",
  owner: "partyRoleOwner",
  courier: "partyRoleCourier",
  authority: "partyRoleAuthority",
};

export const PARTY_PAYMENT_DETAIL_KINDS = [
  "card",
  "iban",
  "account",
] as const satisfies readonly PartyPaymentDetailKind[];

export const PARTY_PAYMENT_DETAIL_KIND_LABEL_KEYS: Record<
  PartyPaymentDetailKind,
  MessageKey
> = {
  card: "partyDetailKindCard",
  iban: "partyDetailKindIban",
  account: "partyDetailKindAccount",
};

export const CURRENT_ACCOUNT_DIRECTIONS = [
  "business_owes",
  "party_owes",
  "settled",
] as const satisfies readonly CurrentAccountDirection[];

export function canReadParties(permissions: ReadonlySet<string>): boolean {
  return permissions.has("parties.read");
}

export function canWriteParties(permissions: ReadonlySet<string>): boolean {
  return permissions.has("parties.write");
}

export function canManagePartyPaymentDetails(
  permissions: ReadonlySet<string>,
): boolean {
  return permissions.has("parties.payment_details.manage");
}

export function canReadSensitivePartyFields(
  permissions: ReadonlySet<string>,
): boolean {
  return permissions.has("parties.sensitive.read");
}

export function canLinkPartyMember(permissions: ReadonlySet<string>): boolean {
  return (
    permissions.has("parties.write") && permissions.has("users.staff.manage")
  );
}

export function canInviteParty(permissions: ReadonlySet<string>): boolean {
  return permissions.has("users.staff.manage");
}

export function canReadCurrentAccounts(
  permissions: ReadonlySet<string>,
): boolean {
  return permissions.has("finance.entries.read");
}

export function validatePartyInput(input: {
  kind: PartyKind;
  displayName: string;
}): { displayName?: MessageKey } {
  if (!input.displayName.trim()) {
    return { displayName: "partyNameRequired" };
  }
  return {};
}

export function validatePartyRoleWindow(input: {
  role: PartyRole;
  since?: string;
  until?: string;
}): { until?: MessageKey } {
  const since = input.since?.trim() ?? "";
  const until = input.until?.trim() ?? "";
  if (since && until && until < since) {
    return { until: "partyRoleWindowInvalid" };
  }
  return {};
}

export function validatePartyPaymentDetailInput(input: {
  kind: PartyPaymentDetailKind;
  value: string;
}): { value?: MessageKey } {
  const trimmed = input.value.trim().replace(/\s+/g, "");
  if (!trimmed) {
    return { value: "partyDetailValueRequired" };
  }
  if (input.kind === "card") {
    const digits = trimmed.replace(/\D/g, "");
    if (digits.length < 12) {
      return { value: "partyDetailCardInvalid" };
    }
  }
  if (input.kind === "iban") {
    if (trimmed.length < 10) {
      return { value: "partyDetailIbanInvalid" };
    }
  }
  return {};
}

export function formatPartySensitiveValue(
  value: string | null | undefined,
  canReadSensitive: boolean,
): string {
  const trimmed = value?.trim() ?? "";
  if (!trimmed) return "";
  if (canReadSensitive) return trimmed;
  if (trimmed.startsWith("****")) return trimmed;
  const chars = Array.from(trimmed);
  if (chars.length <= 4) return "****";
  return `****${chars.slice(-4).join("")}`;
}

export function currentAccountBalanceToman(
  minorUnits: string | number | null | undefined,
): number {
  const n = Number(minorUnits ?? 0);
  if (!Number.isFinite(n)) return 0;
  return Math.round(n / 10);
}

export function currentAccountDirectionLabelKey(
  direction: CurrentAccountDirection,
): MessageKey {
  if (direction === "business_owes") return "currentAccountBusinessOwes";
  if (direction === "party_owes") return "currentAccountPartyOwes";
  return "currentAccountSettled";
}

export function currentAccountMovementKindLabelKey(
  kind: CurrentAccountMovementKind,
): MessageKey {
  switch (kind) {
    case "paid_from_personal_account":
      return "currentAccountMovePaidPersonal";
    case "received_into_personal_account":
      return "currentAccountMoveReceivedPersonal";
    case "transfer_from_personal_account":
      return "currentAccountMoveTransferFromPersonal";
    case "transfer_to_personal_account":
      return "currentAccountMoveTransferToPersonal";
    case "personal_account_opening":
      return "currentAccountMovePersonalOpening";
    case "personal_account_adjustment":
      return "currentAccountMovePersonalAdjustment";
    case "owner_or_financing_out":
      return "currentAccountMoveOwnerOut";
    case "owner_or_financing_in":
      return "currentAccountMoveOwnerIn";
  }
}
