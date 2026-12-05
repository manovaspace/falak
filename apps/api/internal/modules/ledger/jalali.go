package ledger

import (
	"time"

	"github.com/manovaspace/falak/apps/api/internal/platform/jalali"
)

// JalaliMonth is a Jalali (Solar Hijri) year and month, the key of a fiscal
// period (money doc section 21 and 22; ADR-088). The conversion lives in
// internal/platform/jalali, the one implementation shared with the people module.
type JalaliMonth struct {
	Year  int
	Month int
}

// JalaliMonthOf returns the Jalali month that holds the Tehran civil date of at.
// The instant is converted to Tehran time before the date is read, so an instant
// just after Tehran midnight that is still the previous UTC date lands in the
// Tehran day.
func JalaliMonthOf(at time.Time) JalaliMonth {
	m := jalali.MonthOf(at)
	return JalaliMonth{Year: m.Year, Month: m.Month}
}

// gregorianToJalali converts a Gregorian civil date to a Jalali civil date. It
// delegates to the platform package; the ledger test checks its day boundaries.
func gregorianToJalali(gy, gm, gd int) (int, int, int) {
	return jalali.GregorianToJalali(gy, gm, gd)
}
