import type { ReactNode } from "react";
import type { AuthShellProps } from "../AuthShell";

/** The page chrome every invitation step shares. */
export type InviteShell = {
  tenant: AuthShellProps["tenant"];
  footer: ReactNode;
  notice: ReactNode;
};
