import { useCallback, useReducer, useRef } from "react";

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

export type OrgSwitchState =
  | { kind: "idle" }
  | { kind: "switching"; orgId: string }
  | { kind: "failed"; orgId: string };

export type OrgSwitchEvent =
  | { type: "start"; orgId: string }
  | { type: "succeeded" }
  | { type: "failed" }
  | { type: "dismiss" };

export const IDLE_ORG_SWITCH: OrgSwitchState = { kind: "idle" };

/**
 * Pure transition table. `start` is ignored while a switch is running,
 * `failed` keeps the organization that was switching, and `dismiss` only
 * clears a failure.
 */
export function reduceOrgSwitch(
  state: OrgSwitchState,
  event: OrgSwitchEvent,
): OrgSwitchState {
  switch (event.type) {
    case "start":
      if (state.kind === "switching") return state;
      return { kind: "switching", orgId: event.orgId };
    case "succeeded":
      return IDLE_ORG_SWITCH;
    case "failed":
      if (state.kind !== "switching") return state;
      return { kind: "failed", orgId: state.orgId };
    case "dismiss":
      return state.kind === "failed" ? IDLE_ORG_SWITCH : state;
  }
}

export type OrgSwitchControls = {
  state: OrgSwitchState;
  /** Resolves true on success; false on failure or when ignored (already switching). */
  switchTo: (orgId: string) => Promise<boolean>;
  dismiss: () => void;
};

/**
 * Organization-switch state for one screen. A synchronous in-flight ref makes
 * two calls in the same tick run `perform` once. `perform` must reject when the
 * switch fails.
 */
export function useOrgSwitch(
  perform: (orgId: string) => Promise<void>,
): OrgSwitchControls {
  const [state, dispatch] = useReducer(reduceOrgSwitch, IDLE_ORG_SWITCH);
  const inFlight = useRef(false);
  const performRef = useRef(perform);
  performRef.current = perform;

  const switchTo = useCallback(async (orgId: string): Promise<boolean> => {
    if (inFlight.current) return false;
    inFlight.current = true;
    dispatch({ type: "start", orgId });
    try {
      await performRef.current(orgId);
      dispatch({ type: "succeeded" });
      return true;
    } catch {
      dispatch({ type: "failed" });
      return false;
    } finally {
      inFlight.current = false;
    }
  }, []);

  const dismiss = useCallback(() => dispatch({ type: "dismiss" }), []);

  return { state, switchTo, dismiss };
}
