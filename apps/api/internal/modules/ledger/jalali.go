package ledger

import "time"

// tehran is Asia/Tehran's UTC offset (+03:30). Iran has not observed daylight
// saving time since 2022, so the fixed offset is exact for every instant the
// ledger records and needs no tz database at runtime.
var tehran = time.FixedZone("Asia/Tehran", 3*3600+30*60)

// JalaliMonth is a Jalali (Solar Hijri) year and month, the key of a fiscal
// period (money doc section 21 and 22; ADR-088).
type JalaliMonth struct {
	Year  int
	Month int
}

// JalaliMonthOf returns the Jalali month that holds the Tehran civil date of at.
// The instant is converted to Tehran time before the date is read, so an instant
// just after Tehran midnight that is still the previous UTC date lands in the
// Tehran day.
func JalaliMonthOf(at time.Time) JalaliMonth {
	y, m, d := at.In(tehran).Date()
	jy, jm, _ := gregorianToJalali(y, int(m), d)
	return JalaliMonth{Year: jy, Month: jm}
}

// gregorianToJalali converts a Gregorian civil date to a Jalali civil date with
// the 33-year-cycle arithmetic used by the common Solar Hijri converters. It is
// exact for the years a ledger can hold (checked against the Intl Persian
// calendar in jalali_test.go).
func gregorianToJalali(gy, gm, gd int) (int, int, int) {
	gdm := [12]int{0, 31, 59, 90, 120, 151, 181, 212, 243, 273, 304, 334}
	gy2 := gy
	if gm > 2 {
		gy2 = gy + 1
	}
	days := 355666 + 365*gy + (gy2+3)/4 - (gy2+99)/100 + (gy2+399)/400 + gd + gdm[gm-1]
	jy := -1595 + 33*(days/12053)
	days %= 12053
	jy += 4 * (days / 1461)
	days %= 1461
	if days > 365 {
		jy += (days - 1) / 365
		days = (days - 1) % 365
	}
	var jm, jd int
	if days < 186 {
		jm = 1 + days/31
		jd = 1 + days%31
	} else {
		jm = 7 + (days-186)/30
		jd = 1 + (days-186)%30
	}
	return jy, jm, jd
}
