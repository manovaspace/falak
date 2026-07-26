import type {
  Employee,
  KpiCategoryDef,
  PayDefaults,
  PeriodEvaluation,
} from "../../domain/types";

/** Counter L1 KPI rubric (fixed for MVP). */
export const COUNTER_L1_RUBRIC: KpiCategoryDef[] = [
  {
    slug: "attendance",
    labelEn: "Attendance & discipline",
    labelFa: "حضور و انضباط",
    maxBonusToman: 2_000_000,
    metrics: [
      {
        id: "att_punctuality",
        labelEn: "Punctuality",
        labelFa: "عدم تاخیر",
      },
      {
        id: "att_presence",
        labelEn: "Attendance",
        labelFa: "عدم غیبت",
      },
      {
        id: "att_scheduled_leaves",
        labelEn: "Scheduled leaves",
        labelFa: "مرخصی برنامه‌ریزی‌شده",
      },
      {
        id: "att_early_arrival",
        labelEn: "Early arrival",
        labelFa: "حضور زودهنگام",
      },
      {
        id: "att_shift_handover",
        labelEn: "Smooth shift handover",
        labelFa: "تحویل شیفت روان",
      },
      {
        id: "att_break_times",
        labelEn: "Respecting break times",
        labelFa: "رعایت زمان استراحت",
      },
    ],
  },
  {
    slug: "quality",
    labelEn: "Execution quality",
    labelFa: "کیفیت اجرایی",
    maxBonusToman: 3_000_000,
    metrics: [
      {
        id: "qual_preparation",
        labelEn: "Preparation quality",
        labelFa: "کیفیت آماده‌سازی",
      },
      {
        id: "qual_initiative",
        labelEn: "Initiative / readiness",
        labelFa: "ابتکار و آمادگی",
      },
      {
        id: "qual_final_product",
        labelEn: "Final product quality",
        labelFa: "کیفیت محصول نهایی",
      },
      {
        id: "qual_recipe",
        labelEn: "Recipe adherence",
        labelFa: "رعایت دستور پخت",
      },
      {
        id: "qual_customer",
        labelEn: "Customer satisfaction",
        labelFa: "رضایت مشتری",
      },
      {
        id: "qual_speed",
        labelEn: "Speed",
        labelFa: "سرعت",
      },
      {
        id: "qual_cleanliness",
        labelEn: "Desk / counter cleanliness",
        labelFa: "نظافت کانتر",
      },
      {
        id: "qual_detail",
        labelEn: "Attention to detail",
        labelFa: "دقت به جزئیات",
      },
    ],
  },
  {
    slug: "responsibility",
    labelEn: "Responsibility",
    labelFa: "مسئولیت پذیری",
    maxBonusToman: 2_000_000,
    metrics: [
      {
        id: "resp_ownership",
        labelEn: "Taking responsibility",
        labelFa: "پذیرش مسئولیت",
      },
      {
        id: "resp_extra_shift",
        labelEn: "Extra-shift tasks",
        labelFa: "کارهای خارج از شیفت",
      },
      {
        id: "resp_crisis",
        labelEn: "Crisis management",
        labelFa: "مدیریت بحران",
      },
      {
        id: "resp_reporting",
        labelEn: "Timely problem reporting",
        labelFa: "گزارش به‌موقع مشکل",
      },
      {
        id: "resp_followup",
        labelEn: "Follow-up to resolution",
        labelFa: "پیگیری تا حل کامل",
      },
    ],
  },
  {
    slug: "teamwork",
    labelEn: "Teamwork",
    labelFa: "همکاری تیمی",
    maxBonusToman: 1_000_000,
    metrics: [
      {
        id: "team_respect",
        labelEn: "Respect",
        labelFa: "احترام",
      },
      {
        id: "team_training",
        labelEn: "Training / knowledge transfer",
        labelFa: "انتقال دانش",
      },
      {
        id: "team_helping",
        labelEn: "Helping peers",
        labelFa: "کمک به همکاران",
      },
      {
        id: "team_participation",
        labelEn: "Active teamwork participation",
        labelFa: "مشارکت فعال تیمی",
      },
      {
        id: "team_conflict",
        labelEn: "Conflict / tension management",
        labelFa: "مدیریت تنش",
      },
    ],
  },
  {
    slug: "profitability",
    labelEn: "Profitability & sales",
    labelFa: "سودآوری",
    maxBonusToman: 1_000_000,
    metrics: [
      {
        id: "prof_cash_drawer",
        labelEn: "Cash drawer balance & reporting",
        labelFa: "تراز صندوق و گزارش‌گیری",
      },
      {
        id: "prof_waste",
        labelEn: "Waste & ingredient control",
        labelFa: "کنترل ضایعات و مواد",
      },
      {
        id: "prof_upsell",
        labelEn: "Upselling sides / sauces / drinks",
        labelFa: "فروش مکمل‌ها",
      },
    ],
  },
  {
    slug: "learning",
    labelEn: "Learning",
    labelFa: "یادگیری",
    maxBonusToman: 500_000,
    metrics: [
      {
        id: "learning_progress",
        labelEn: "Learning progress",
        labelFa: "پیشرفت یادگیری",
      },
    ],
  },
];

/** Ahmad Salari — Counter Staff L1 fixture matching PRD amounts. */
export const AHMAD_EMPLOYEE: Employee = {
  id: "emp-ahmad-salari",
  name: "Ahmad Salari",
  nameFa: "احمد سالاری",
  jobPosition: "Counter Staff",
  jobPositionFa: "کانتر دار",
  jobLevel: 1,
  active: true,
  // 7_288_050 + 5_700_000 + 5_200_000 − 1_562_500 = 16_625_550
  // (12_988_050 in the handoff is base+allowances, not base alone)
  baseWageToman: 7_288_050,
  insuranceDeductionToman: 1_562_500,
  allowances: {
    foodGoodsToman: 2_200_000,
    housingToman: 3_000_000,
    seniorityToman: 500_000,
    overtimeToman: 0,
    nightToman: 0,
    holidayToman: 0,
    childToman: 0,
    marriageToman: 0,
  },
};

/** Template for new employees (Ahmad pay shape as demo default). */
export const DEFAULT_PAY_DEFAULTS: PayDefaults = {
  baseWageToman: AHMAD_EMPLOYEE.baseWageToman,
  insuranceDeductionToman: AHMAD_EMPLOYEE.insuranceDeductionToman,
  allowances: { ...AHMAD_EMPLOYEE.allowances },
};

/**
 * July 2026 scores → category ratios:
 * attendance 100%, quality 50%, responsibility 30%,
 * teamwork 60%, profitability 50%, learning 0%.
 */
export const AHMAD_EVAL_2026_07: PeriodEvaluation = {
  id: "eval-ahmad-2026-07",
  employeeId: AHMAD_EMPLOYEE.id,
  periodKey: "2026-07",
  scores: {
    // attendance: 6×1 → 100% → 2_000_000
    att_punctuality: 1,
    att_presence: 1,
    att_scheduled_leaves: 1,
    att_early_arrival: 1,
    att_shift_handover: 1,
    att_break_times: 1,
    // quality: 4×1 + 4×0 → 50% → 1_500_000
    qual_preparation: 1,
    qual_initiative: 1,
    qual_final_product: 1,
    qual_recipe: 1,
    qual_customer: 0,
    qual_speed: 0,
    qual_cleanliness: 0,
    qual_detail: 0,
    // responsibility: 3×0.5 + 2×0 → 30% → 600_000
    resp_ownership: 0.5,
    resp_extra_shift: 0.5,
    resp_crisis: 0.5,
    resp_reporting: 0,
    resp_followup: 0,
    // teamwork: 3×1 + 2×0 → 60% → 600_000
    team_respect: 1,
    team_training: 1,
    team_helping: 1,
    team_participation: 0,
    team_conflict: 0,
    // profitability: 1 + 0.5 + 0 → 50% → 500_000
    prof_cash_drawer: 1,
    prof_waste: 0.5,
    prof_upsell: 0,
    // learning: seed 0 so earned bonus 0 (cap exists)
    learning_progress: 0,
  },
};
