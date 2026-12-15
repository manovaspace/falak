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
      key: "overview",
      path: "/org",
      labelKey: "orgTitle",
      icon: "settings",
      permission: null,
    },
    {
      key: "members",
      path: "/org/members",
      labelKey: "sectionMembers",
      icon: "users",
      permission: "iam.roles.read",
      extraPermissions: [
        "iam.members.invite",
        "iam.members.suspend",
        "iam.assignments.manage",
      ],
    },
    {
      key: "mcp",
      path: "/org/mcp",
      labelKey: "sectionMcp",
      icon: "settings",
      permission: "iam.roles.read",
      extraPermissions: ["iam.audit.read"],
    },
    {
      key: "parties",
      path: "/org/parties",
      labelKey: "sectionParties",
      icon: "users",
      permission: "parties.read",
    },
    {
      key: "roles",
      path: "/org/roles",
      labelKey: "sectionRoles",
      icon: "lock",
      permission: "iam.roles.read",
    },
    {
      key: "accessReview",
      path: "/org/access-review",
      labelKey: "sectionAccessReview",
      icon: "eye",
      permission: "iam.review.read",
    },
    {
      key: "audit",
      path: "/org/audit",
      labelKey: "sectionAudit",
      icon: "history",
      permission: "iam.audit.read",
    },
    {
      key: "brand",
      path: "/org/brand",
      labelKey: "brand",
      icon: "swatch",
      permission: "settings.branding.manage",
    },
    {
      key: "plan",
      path: "/org/plan",
      labelKey: "sectionPlan",
      icon: "tag",
      permission: null,
    },
    {
      key: "data",
      path: "/org/data",
      labelKey: "sectionTenantData",
      icon: "settings",
      permission: "system.tenant_data.manage",
    },
  ],
};

export default org;
