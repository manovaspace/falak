// Copy for the errors area: the keys its screens and helpers use. fa and en stay in step.
export const errors = {
  fa: {
    moduleNotInPlanError:
      "این ماژول در طرح سازمان نیست. برای افزودنش درخواست ارتقا بدهید.",
    actionConflict:
      "این تغییر با اطلاعات فعلی جور نیست؛ داده‌ها را تازه کنین و دوباره امتحان کنین.",
    actionInvalid: "اطلاعات پذیرفته نشد؛ ورودی‌ها را بررسی کنین.",
    entryCoreFieldHidden: "این فیلد برای دسته‌بندی انتخاب‌شده غیرفعال است.",
    entryHasActivePaymentsError:
      "این ثبت پرداخت فعال دارد؛ ابتدا پرداخت‌ها را ابطال کنید.",
    entryVoidedError: "این ثبت باطل شده و قابل تغییر نیست.",
    entryPeriodClosedError: "دوره مالی این تاریخ بسته شده است.",
    entryOwnerPartyRequiredError:
      "برای دسته‌بندی مالک و شرکا، انتخاب شخص با نقش مالک الزامی است.",
    opsErrorTitle: "خطایی در نمایش این بخش رخ داد",
    opsErrorDesc:
      "در پردازش اطلاعات مشکلی پیش آمده است. می‌توانید دوباره تلاش کنید یا به صفحه اصلی بازگردید.",
    errorDigest: "کد رهگیری",
  },
  en: {
    moduleNotInPlanError:
      "This module is not in the organization's plan. Request an upgrade to add it.",
    actionConflict:
      "That change conflicts with the current data. Refresh and try again.",
    actionInvalid:
      "Those details were rejected. Check the fields and try again.",
    entryCoreFieldHidden: "This field is disabled for the selected category.",
    entryHasActivePaymentsError:
      "This entry has active payments; void its payments first.",
    entryVoidedError: "This entry is voided and cannot be changed.",
    entryPeriodClosedError: "The accounting period for this date is closed.",
    entryOwnerPartyRequiredError:
      "Owner categories require selecting a party with the owner role.",
    opsErrorTitle: "Something went wrong in this section",
    opsErrorDesc:
      "Something went wrong while processing information. You can try again or go back to the home page.",
    errorDigest: "Tracking code",
  },
} as const;
