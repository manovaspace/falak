import type { Employee, KpiCategory, PeopleState } from "./types";

export const DEFAULT_CATEGORIES: KpiCategory[] = [
  {
    id: "attendance",
    labelEn: "Attendance & discipline",
    labelFa: "حضور و انضباط",
    maxBonusToman: 2_000_000,
    metrics: [
      { id: "punctuality", labelEn: "Punctuality", labelFa: "عدم تأخیر" },
      { id: "attendance", labelEn: "Attendance", labelFa: "عدم غیبت" },
      {
        id: "leave",
        labelEn: "Scheduled leave",
        labelFa: "مرخصی برنامه‌ریزی‌شده",
      },
      {
        id: "early-arrival",
        labelEn: "Early arrival",
        labelFa: "حضور زودهنگام",
      },
      { id: "handover", labelEn: "Shift handover", labelFa: "تحویل شیفت" },
      { id: "breaks", labelEn: "Break times", labelFa: "رعایت زمان استراحت" },
    ],
  },
  {
    id: "quality",
    labelEn: "Execution quality",
    labelFa: "کیفیت اجرایی",
    maxBonusToman: 3_000_000,
    metrics: [
      {
        id: "preparation",
        labelEn: "Preparation quality",
        labelFa: "کیفیت آماده‌سازی",
      },
      { id: "initiative", labelEn: "Initiative", labelFa: "ابتکار و آمادگی" },
      {
        id: "product",
        labelEn: "Final product quality",
        labelFa: "کیفیت محصول نهایی",
      },
      {
        id: "recipe",
        labelEn: "Recipe adherence",
        labelFa: "پایبندی به دستور پخت",
      },
      {
        id: "customer",
        labelEn: "Customer satisfaction",
        labelFa: "رضایت مشتری",
      },
      { id: "speed", labelEn: "Service speed", labelFa: "سرعت خدمت‌رسانی" },
      {
        id: "cleanliness",
        labelEn: "Station cleanliness",
        labelFa: "تمیزی ایستگاه",
      },
      {
        id: "detail",
        labelEn: "Attention to detail",
        labelFa: "توجه به جزئیات",
      },
    ],
  },
  {
    id: "responsibility",
    labelEn: "Responsibility",
    labelFa: "مسئولیت‌پذیری",
    maxBonusToman: 2_000_000,
    metrics: [
      {
        id: "ownership",
        labelEn: "Taking responsibility",
        labelFa: "پذیرش مسئولیت",
      },
      {
        id: "extra-tasks",
        labelEn: "Extra-shift tasks",
        labelFa: "وظایف اضافه شیفت",
      },
      { id: "crisis", labelEn: "Crisis management", labelFa: "مدیریت بحران" },
      {
        id: "reporting",
        labelEn: "Timely reporting",
        labelFa: "گزارش به‌موقع مشکل",
      },
      {
        id: "follow-up",
        labelEn: "Follow-through",
        labelFa: "پیگیری تا حل مسئله",
      },
    ],
  },
  {
    id: "teamwork",
    labelEn: "Teamwork",
    labelFa: "همکاری تیمی",
    maxBonusToman: 1_000_000,
    metrics: [
      { id: "respect", labelEn: "Respect", labelFa: "احترام" },
      { id: "training", labelEn: "Knowledge sharing", labelFa: "انتقال دانش" },
      { id: "helping", labelEn: "Helping peers", labelFa: "کمک به همکاران" },
      {
        id: "participation",
        labelEn: "Team participation",
        labelFa: "مشارکت تیمی",
      },
      {
        id: "conflict",
        labelEn: "Conflict management",
        labelFa: "مدیریت اختلاف",
      },
    ],
  },
  {
    id: "profitability",
    labelEn: "Profitability & sales",
    labelFa: "سودآوری و فروش",
    maxBonusToman: 1_000_000,
    metrics: [
      {
        id: "station-results",
        labelEn: "Station results",
        labelFa: "عملکرد ایستگاه",
      },
    ],
  },
  {
    id: "learning",
    labelEn: "Learning",
    labelFa: "یادگیری",
    maxBonusToman: 500_000,
    metrics: [
      {
        id: "learning-progress",
        labelEn: "Learning progress",
        labelFa: "پیشرفت یادگیری",
      },
    ],
  },
];

const emptyAllowances = () => ({
  food: 0,
  housing: 0,
  seniority: 0,
  overtime: 0,
  night: 0,
  holiday: 0,
  child: 0,
  marriage: 0,
});

export function createEmployee(
  input: Partial<Employee> & Pick<Employee, "name">,
): Employee {
  return {
    id: input.id ?? `emp-${crypto.randomUUID()}`,
    name: input.name.trim(),
    nameFa: input.nameFa ?? "",
    position: input.position ?? "",
    positionFa: input.positionFa ?? "",
    level: input.level ?? 1,
    baseWageToman: input.baseWageToman ?? 0,
    allowances: { ...emptyAllowances(), ...input.allowances },
    deductions: { insurance: 0, other: 0, ...input.deductions },
    active: input.active ?? true,
  };
}

/**
 * The state a new organization starts from: the standard KPI categories and no
 * employees or evaluations.
 */
export function createInitialPeopleState(): PeopleState {
  return {
    schemaVersion: 1,
    employees: [],
    categories: DEFAULT_CATEGORIES.map((category) => ({
      ...category,
      metrics: category.metrics.map((metric) => ({ ...metric })),
    })),
    evaluations: [],
  };
}
