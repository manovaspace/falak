import type { Metadata } from "next";
import { InvitePage } from "../../../components/auth/InvitePage";

// The acceptance page is reached from an invitation link. It is never indexed,
// and no referrer leaves it, so the token in the fragment cannot leak onward.
export const metadata: Metadata = {
  title: "Invitation · Falak",
  robots: { index: false, follow: false },
  referrer: "no-referrer",
};

export default function InviteRoutePage() {
  return <InvitePage />;
}
