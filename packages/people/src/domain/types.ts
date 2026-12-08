export type KpiScore = 0 | 0.5 | 1;

export interface EmployeeAllowances {
  food: number;
  housing: number;
  seniority: number;
  overtime: number;
  night: number;
  holiday: number;
  child: number;
  marriage: number;
}

export interface EmployeeDeductions {
  insurance: number;
  other: number;
}

export interface Employee {
  id: string;
  /**
   * The Orbit account of the same person, when they have one. Payroll facts and
   * access facts join on it; a worker who never signs in has none.
   */
  subject?: string;
  name: string;
  nameFa: string;
  position: string;
  positionFa: string;
  /**
   * Job level. Descriptive only: it is shown to people but never enters the
   * pay calculation. Pay depends on base wage, allowances, deductions, KPI
   * scores and the employee's active flag, not on level.
   */
  level: number;
  baseWageToman: number;
  allowances: EmployeeAllowances;
  deductions: EmployeeDeductions;
  active: boolean;
  /** Read-only party link id returned by GET /api/v1/people/state (G1). */
  party_id?: string | null;
  /** Read-only engagement link id returned by GET /api/v1/people/state (G1). */
  engagement_id?: string | null;
}

export interface KpiMetric {
  id: string;
  labelEn: string;
  labelFa: string;
}

export interface KpiCategory {
  id: string;
  labelEn: string;
  labelFa: string;
  maxBonusToman: number;
  metrics: KpiMetric[];
}

export interface EmployeeEvaluation {
  employeeId: string;
  period: string;
  scores: Record<string, KpiScore>;
}

export interface PeopleState {
  schemaVersion: number;
  employees: Employee[];
  categories: KpiCategory[];
  evaluations: EmployeeEvaluation[];
}

/** Non-blocking findings about a calculated pay. Pay is still returned. */
export type PayWarning = "negative_net_pay";

/** `inactive` employees are never paid: every total is 0. */
export type PayStatus = "payable" | "inactive";

export interface PayCalculation {
  status: PayStatus;
  allowanceTotal: number;
  grossTotal: number;
  kpiBonusTotal: number;
  deductionTotal: number;
  netPay: number;
  categories: Array<{
    categoryId: string;
    earnedRatio: number;
    bonusToman: number;
  }>;
  warnings: PayWarning[];
}

export const PEOPLE_SCHEMA_VERSION = 1;
