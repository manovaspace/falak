export type OrgSwitchCompletion = {
  switchOrg: (orgId: string) => Promise<boolean>;
  /** Drop every cached payload from the previous organization. */
  clearCache: () => void;
  /** Return to the home screen after the session for the new org is in place. */
  goHome: () => void;
};

/**
 * One organization-switch outcome: adopt the new token first, then drop cached
 * data and navigate home. Nothing is cleared or navigated on failure.
 */
export async function completeOrgSwitch(
  orgId: string,
  actions: OrgSwitchCompletion,
): Promise<boolean> {
  let switched = false;
  try {
    switched = await actions.switchOrg(orgId);
  } catch {
    return false;
  }
  if (!switched) return false;
  actions.clearCache();
  actions.goHome();
  return true;
}
