"use client";

import ModuleHomeGrid, { ModuleHome } from "../../components/ModuleHomeGrid";
import org from "../../modules/org/manifest";

/** Organization overview: the section grid for members, roles, access, branding and plan. */
export default function OrgHomePage() {
  return (
    <ModuleHome>
      <ModuleHomeGrid manifest={org} />
    </ModuleHome>
  );
}
