export const PEOPLE_SCHEMA_VERSION = 2;
export const PEOPLE_STORAGE_KEY = "fryto-ops-people:v1";

export type KpiScore = 0 | 0.5 | 1;

/** Free-form category id (seeded values stay kebab strings). */
export type KpiCategorySlug = string;

export type EmployeeAllowances = {
  foodGoodsToman: number;
  housingToman: number;
  seniorityToman: number;
  overtimeToman: number;
  nightToman: number;
  holidayToman: number;
  childToman: number;
  marriageToman: number;
};

export type Employee = {
  id: string;
  name: string;
  nameFa?: string;
  jobPosition: string;
  jobPositionFa?: string;
  jobLevel: number;
  active: boolean;
  /** Base wage in toman (not the allowance-only "gross" on the sheet). */
  baseWageToman: number;
  insuranceDeductionToman: number;
  allowances: EmployeeAllowances;
};

/** Template used when adding a new employee. */
export type PayDefaults = {
  baseWageToman: number;
  insuranceDeductionToman: number;
  allowances: EmployeeAllowances;
};

export type KpiMetricDef = { id: string; labelEn: string; labelFa: string };

export type KpiCategoryDef = {
  slug: KpiCategorySlug;
  labelEn: string;
  labelFa: string;
  maxBonusToman: number;
  metrics: KpiMetricDef[];
};

export type PeriodEvaluation = {
  id: string;
  employeeId: string;
  periodKey: string;
  /** metricId → score */
  scores: Record<string, KpiScore>;
};

export type PeopleState = {
  schemaVersion: number;
  employees: Employee[];
  /** Counter L1 rubric by default; freely editable in demo. */
  kpiRubric: KpiCategoryDef[];
  evaluations: PeriodEvaluation[];
  /** Defaults applied when creating a new employee. */
  payDefaults: PayDefaults;
  meta: { seededAt: string };
};
