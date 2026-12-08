// Copy for the Cheque Books screen (/finance/cheques/books) and its sheets.
export const chequeBooks = {
  fa: {
    chequeBooksTitle: "دسته چک",
    chequeBooksLink: "دسته‌های چک",
    chequeBooksNew: "ثبت دسته چک",
    chequeBooksEmpty:
      "هنوز دسته چکی ثبت نشده. دسته‌ای را که از بانک گرفته‌اید ثبت کنید.",
    chequeBooksNoMatch: "دسته‌ای با این فیلترها پیدا نشد.",
    chequeBooksClosedNotice:
      "این دسته بسته شده است؛ برگ جدیدی به آن اضافه نمی‌شود. چک‌های موجود بدون تغییر ماندند.",
    chequeBooksFinish: "پایان دسته",
    chequeBooksCancel: "ابطال دسته",
    chequeBooksFinishConfirm:
      "این دسته به عنوان پایان‌یافته ثبت شود؟ {count} برگ آن بدون تغییر می‌مانند.",
    chequeBooksCancelConfirm:
      "این دسته ابطال شود؟ {count} برگ آن بدون تغییر می‌مانند.",
    chequeBooksSerialOverlap:
      "این بازه سریال با دسته‌ای دیگر از همین بانک و سری تداخل دارد.",
    chequeBooksLoadError: "دسته‌های چک بارگذاری نشد. دوباره امتحان کنید.",
    chequeBooksVersionConflict:
      "اطلاعات این دسته تغییر کرده است. صفحه را بازخوانی کنید.",
    chequeBooksStatusActive: "فعال",
    chequeBooksStatusFinished: "پایان‌یافته",
    chequeBooksStatusCancelled: "ابطال‌شده",
    chequeBooksStatusFilter: "وضعیت دسته",
    chequeBooksAccount: "حساب پولی",
    chequeBooksBankCode: "کد بانک",
    chequeBooksSeries: "سری",
    chequeBooksFirstSerial: "سریال شروع",
    chequeBooksLeafCount: "تعداد برگ",
    chequeBooksLastSerialPreview: "تا سریال {serial}",
    chequeBooksSerialRangeCol: "بازه سریال",
    chequeBooksLeavesCol: "برگ‌ها",
    chequeBooksReceivedOn: "تاریخ دریافت",
    chequeBooksBranch: "شعبه بانک (اختیاری)",
    chequeBooksNote: "توضیح (اختیاری)",
    chequeBooksTotalLeavesStat: "کل برگ‌ها",
    chequeBooksLeavesTitle: "برگ‌های دسته چک",
    chequeBooksBankCodeRequired: "کد بانک برای این حساب الزامی است.",
    chequeBooksLeafCountRange: "تعداد برگ باید بین ۱ تا ۱۰۰۰ باشد.",
    chequeBooksFirstSerialMin: "سریال شروع باید حداقل ۱ باشد.",
  },
  en: {
    chequeBooksTitle: "Cheque books",
    chequeBooksLink: "Cheque books",
    chequeBooksNew: "Add cheque book",
    chequeBooksEmpty:
      "No cheque books yet. Add the book you got from the bank.",
    chequeBooksNoMatch: "No cheque books match these filters.",
    chequeBooksClosedNotice:
      "This book is closed. No new leaves can be added. Existing cheques are unchanged.",
    chequeBooksFinish: "Mark as finished",
    chequeBooksCancel: "Cancel book",
    chequeBooksFinishConfirm:
      "Mark this book as finished? Its {count} leaves stay unchanged.",
    chequeBooksCancelConfirm:
      "Cancel this book? Its {count} leaves stay unchanged.",
    chequeBooksSerialOverlap:
      "This serial range overlaps another book from the same bank and series.",
    chequeBooksLoadError: "Cheque books did not load. Try again.",
    chequeBooksVersionConflict:
      "This cheque book was updated elsewhere. Reload to see the latest.",
    chequeBooksStatusActive: "Active",
    chequeBooksStatusFinished: "Finished",
    chequeBooksStatusCancelled: "Cancelled",
    chequeBooksStatusFilter: "Book status",
    chequeBooksAccount: "Money account",
    chequeBooksBankCode: "Bank code",
    chequeBooksSeries: "Series",
    chequeBooksFirstSerial: "First serial",
    chequeBooksLeafCount: "Leaf count",
    chequeBooksLastSerialPreview: "Through serial {serial}",
    chequeBooksSerialRangeCol: "Serial range",
    chequeBooksLeavesCol: "Leaves",
    chequeBooksReceivedOn: "Received on",
    chequeBooksBranch: "Bank branch (optional)",
    chequeBooksNote: "Note (optional)",
    chequeBooksTotalLeavesStat: "Total leaves",
    chequeBooksLeavesTitle: "Cheque book leaves",
    chequeBooksBankCodeRequired: "Bank code is required for this account.",
    chequeBooksLeafCountRange: "Leaf count must be between 1 and 1000.",
    chequeBooksFirstSerialMin: "First serial must be at least 1.",
  },
} as const;
