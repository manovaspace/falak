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
      requiredPermissions: ["people.payroll.read"],
      icon: "home",
      pinned: 1,
    },
    {
      key: "staff",
      path: "/people/staff",
      labelKey: "sectionStaff",
      permission: "people.manage",
      requiredPermissions: ["people.payroll.read"],
      icon: "users",
      pinned: 2,
    },
    {
      key: "payroll",
      path: "/people/payroll",
      labelKey: "sectionPayroll",
      permission: "people.manage",
      requiredPermissions: ["people.payroll.read"],
      icon: "receipt",
      pinned: 3,
    },
    {
      key: "kpi",
      path: "/people/kpi",
      labelKey: "sectionKpi",
      permission: "people.manage",
      requiredPermissions: ["people.payroll.read"],
      icon: "chart",
      pinned: 4,
    },
    {
      key: "workLogs",
      path: "/people/work-logs",
      labelKey: "workLogTitle",
      permission: "people.work_logs.record",
      icon: "receipt",
      pinned: 5,
    },
  ],
};

export default people;
