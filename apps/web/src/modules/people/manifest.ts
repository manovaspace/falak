import type { ModuleManifest } from "../types";

const people: ModuleManifest = {
  key: "people",
  entitlement: "people",
  icon: "users",
  labelKey: "orgModulePeople",
  descriptionKey: "modulePeopleDescription",
  basePath: "/people",
  sections: [
    {
      key: "overview",
      path: "/people",
      labelKey: "overview",
      permission: "people.manage",
    },
    {
      key: "staff",
      path: "/people/staff",
      labelKey: "sectionStaff",
      permission: "people.manage",
    },
    {
      key: "payroll",
      path: "/people/payroll",
      labelKey: "sectionPayroll",
      permission: "people.manage",
    },
    {
      key: "kpi",
      path: "/people/kpi",
      labelKey: "sectionKpi",
      permission: "people.manage",
    },
  ],
};

export default people;
