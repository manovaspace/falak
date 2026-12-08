import type { MessageKey } from "./i18n";

export type RefusalInfo = {
  reason?: string;
  missingPermission?: string;
  fixableBy?: readonly string[];
};

export function refusalReasonKey(reason?: string): MessageKey {
  switch (reason) {
    case "scope":
      return "accessReasonScope";
    case "module_not_enabled":
      return "accessReasonModuleNotEnabled";
    case "amount_limit_exceeded":
      return "accessReasonAmountLimit";
    case "period_closed":
      return "accessReasonPeriodClosed";
    default:
      return "accessReasonForbidden";
  }
}

export function canRequestAccess(
  reason?: string,
  missingPermission?: string,
): boolean {
  if (!missingPermission) return false;
  return reason === "forbidden" || reason === "scope";
}

function roleLabelKey(role: string): MessageKey | null {
  switch (role) {
    case "owner":
      return "accessRoleOwner";
    case "admin":
      return "accessRoleAdmin";
    case "site_manager":
      return "accessRoleSiteManager";
    default:
      return null;
  }
}

export function formatFixableBySentence(
  fixableBy: readonly string[] | undefined,
  t: (key: MessageKey) => string,
  separator: string,
): string | null {
  if (!fixableBy || fixableBy.length === 0) return null;
  const labels = fixableBy
    .filter((r) => r !== "developer")
    .map((r) => {
      const key = roleLabelKey(r);
      return key ? t(key) : r;
    });
  if (labels.length === 0) return null;
  return t("accessFixableBy").replace("{roles}", labels.join(separator));
}
