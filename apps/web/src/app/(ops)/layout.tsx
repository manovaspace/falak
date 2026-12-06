import type { ReactNode } from "react";
import OpsFrame from "../../shell/OpsFrame";

/** The ops shell. The client frame (session guard, providers, shell) lives in shell/OpsFrame. */
export default function OpsLayout({ children }: { children: ReactNode }) {
  return <OpsFrame>{children}</OpsFrame>;
}
