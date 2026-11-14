/**
 * The one overlay open on the members page. Exactly one overlay is open at a
 * time: opening any overlay replaces whatever was open, and closing returns
 * the page to the list.
 */
export type MembersOverlay<M> =
  | { kind: "none" }
  | { kind: "invite" }
  | { kind: "actions"; member: M }
  | { kind: "roles"; member: M };

export type MembersOverlayEvent<M> =
  | { type: "openInvite" }
  | { type: "openActions"; member: M }
  | { type: "openRoles"; member: M }
  | { type: "close" };

export function reduceMembersOverlay<M>(
  _state: MembersOverlay<M>,
  event: MembersOverlayEvent<M>,
): MembersOverlay<M> {
  switch (event.type) {
    case "openInvite":
      return { kind: "invite" };
    case "openActions":
      return { kind: "actions", member: event.member };
    case "openRoles":
      return { kind: "roles", member: event.member };
    case "close":
      return { kind: "none" };
  }
}
