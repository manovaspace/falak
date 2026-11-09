import type { ModuleManifest } from "../types";

const org: ModuleManifest = {
  key: "org",
  entitlement: null,
  icon: "settings",
  labelKey: "orgTitle",
  descriptionKey: "moduleOrgDescription",
  basePath: "/org",
  sections: [
    {
      key: "members",
      path: "/org/members",
      labelKey: "sectionMembers",
      permission: "users.staff.manage",
    },
    {
      key: "roles",
      path: "/org/roles",
      labelKey: "sectionRoles",
      permission: "iam.roles.read",
    },
    {
      key: "audit",
      path: "/org/audit",
      labelKey: "sectionAudit",
      permission: "iam.audit.read",
    },
    {
      key: "brand",
      path: "/org/brand",
      labelKey: "brand",
      permission: "settings.branding.manage",
    },
    {
      key: "plan",
      path: "/org/plan",
      labelKey: "sectionPlan",
      permission: null,
    },
  ],
};

export default org;
