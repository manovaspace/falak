// Package jalali holds the Jalali (Solar Hijri) calendar arithmetic shared by the
// ledger's fiscal periods and the people module's payroll periods. It is pure: no
// database, no module imports, so every module can depend on it.
package jalali

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

// Tehran is Asia/Tehran's UTC offset (+03:30). Iran has not observed daylight saving
// time since 2022, so the fixed offset is exact and needs no tz database at runtime.
var Tehran = time.FixedZone("Asia/Tehran", 3*3600+30*60)

// ErrInvalidDate means a Jalali year, month and day do not name a day of the calendar.
var ErrInvalidDate = errors.New("invalid Jalali date")

// Month is a Jalali year and month: the key of a fiscal period and of a payroll period.
type Month struct {
	Year  int
	Month int
}

// MonthOf returns the Jalali month that holds the Tehran civil date of at. The instant is
// converted to Tehran time before the date is read, so an instant just after Tehran
// midnight that is still the previous UTC date lands in the Tehran day.
func MonthOf(at time.Time) Month {
	y, m, d := at.In(Tehran).Date()
	jy, jm, _ := GregorianToJalali(y, int(m), d)
	return Month{Year: jy, Month: jm}
}

// Key returns the YYYY-MM form of the month, for example 1405-09.
func (m Month) Key() string {
	return fmtKey(m.Year, m.Month)
}

// ParseKey reads a YYYY-MM key. It reports false unless the key is four digits, a dash
// and a month from 01 to 12.
func ParseKey(key string) (Month, bool) {
	if len(key) != 7 || key[4] != '-' {
		return Month{}, false
	}
	year, ok := digits(key[:4])
	if !ok {
		return Month{}, false
	}
	month, ok := digits(key[5:])
	if !ok || month < 1 || month > 12 {
		return Month{}, false
	}
	return Month{Year: year, Month: month}, true
}

// Start returns the first day of the month as a Gregorian civil date (UTC midnight, the
// form the database DATE columns use). The month must be valid, as ParseKey returns it.
func (m Month) Start() time.Time {
	day, err := JalaliToGregorian(m.Year, m.Month, 1)
	if err != nil {
		return time.Time{}
	}
	return day
}

// EndExclusive returns the first day after the month, as a Gregorian civil date. A date
// range [Start, EndExclusive) holds exactly the days of the month.
func (m Month) EndExclusive() time.Time {
	next := Month{Year: m.Year, Month: m.Month + 1}
	if next.Month > 12 {
		next = Month{Year: m.Year + 1, Month: 1}
	}
	return next.Start()
}

// GregorianToJalali converts a Gregorian civil date to a Jalali civil date with the
// 33-year-cycle arithmetic used by the common Solar Hijri converters. It is exact for the
// years a ledger or payroll can hold (checked against the Intl Persian calendar in
// jalali_test.go).
func GregorianToJalali(gy, gm, gd int) (int, int, int) {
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

// JalaliToGregorian converts a Jalali civil date to a Gregorian civil date (UTC midnight).
// It reports ErrInvalidDate when the Jalali date is not a day of the calendar, such as
// month 13 or 30 Mehr.
//
// GregorianToJalali is monotonic over consecutive days, so the Gregorian day is found by
// searching for the first day whose Jalali key reaches the target. A Jalali year starts
// in March of Gregorian year jy+621, so the search window is two Gregorian years wide.
func JalaliToGregorian(jy, jm, jd int) (time.Time, error) {
	if jm < 1 || jm > 12 || jd < 1 || jd > 31 {
		return time.Time{}, ErrInvalidDate
	}
	target := jy*10000 + jm*100 + jd
	start := time.Date(jy+621, time.January, 1, 0, 0, 0, 0, time.UTC)
	offset := sort.Search(800, func(i int) bool {
		y, m, d := start.AddDate(0, 0, i).Date()
		ky, km, kd := GregorianToJalali(y, int(m), d)
		return ky*10000+km*100+kd >= target
	})
	day := start.AddDate(0, 0, offset)
	y, m, d := day.Date()
	ky, km, kd := GregorianToJalali(y, int(m), d)
	if ky != jy || km != jm || kd != jd {
		return time.Time{}, ErrInvalidDate
	}
	return day, nil
}

func fmtKey(year, month int) string {
	return fmt.Sprintf("%04d-%02d", year, month)
}

// FoldDigits converts Persian (۰-۹) and Arabic-Indic (٠-٩) digits to ASCII 0-9.
func FoldDigits(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch {
		case r >= '۰' && r <= '۹':
			b.WriteRune('0' + (r - '۰'))
		case r >= '٠' && r <= '٩':
			b.WriteRune('0' + (r - '٠'))
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Date is a Jalali civil date (year, month 1..12, day 1..31).
type Date struct {
	Year  int
	Month int
	Day   int
}

// Key returns the YYYY-MM-DD form of the Jalali date, for example 1405-09-24.
func (d Date) Key() string {
	return fmt.Sprintf("%04d-%02d-%02d", d.Year, d.Month, d.Day)
}

// Gregorian converts the Jalali date to its Gregorian civil date (UTC midnight).
func (d Date) Gregorian() (time.Time, error) {
	return JalaliToGregorian(d.Year, d.Month, d.Day)
}

// DateOf returns the Jalali civil date of at in Asia/Tehran.
func DateOf(at time.Time) Date {
	y, m, d := at.In(Tehran).Date()
	jy, jm, jd := GregorianToJalali(y, int(m), d)
	return Date{Year: jy, Month: jm, Day: jd}
}

// ParseDateKey reads a Jalali YYYY-MM-DD or YYYY/MM/DD date (accepting Persian
// or Arabic-Indic digits) and validates it against the Solar Hijri calendar.
func ParseDateKey(raw string) (Date, error) {
	norm := strings.ReplaceAll(strings.TrimSpace(FoldDigits(raw)), "/", "-")
	if len(norm) != 10 || norm[4] != '-' || norm[7] != '-' {
		return Date{}, ErrInvalidDate
	}
	y, okY := digits(norm[:4])
	m, okM := digits(norm[5:7])
	d, okD := digits(norm[8:10])
	if !okY || !okM || !okD {
		return Date{}, ErrInvalidDate
	}
	if _, err := JalaliToGregorian(y, m, d); err != nil {
		return Date{}, err
	}
	return Date{Year: y, Month: m, Day: d}, nil
}

// WeekBounds returns the inclusive Saturday-start (شنبه) and Friday-end (جمعه)
// Tehran civil dates for the Iranian week containing at.
func WeekBounds(at time.Time) (from time.Time, to time.Time) {
	local := at.In(Tehran)
	dayStart := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, Tehran)
	// Saturday is 0 days back, Sunday is 1, ..., Friday is 6.
	offset := (int(dayStart.Weekday()) + 1) % 7
	from = dayStart.AddDate(0, 0, -offset)
	to = from.AddDate(0, 0, 6)
	return from, to
}

var monthNamesFA = [13]string{
	"",
	"فروردین", "اردیبهشت", "خرداد",
	"تیر", "مرداد", "شهریور",
	"مهر", "آبان", "آذر",
	"دی", "بهمن", "اسفند",
}

// MonthNameFA returns the Persian name for Jalali month 1..12.
func MonthNameFA(m int) string {
	if m < 1 || m > 12 {
		return ""
	}
	return monthNamesFA[m]
}

// WeekdayNameFA returns the Persian weekday name.
func WeekdayNameFA(w time.Weekday) string {
	switch w {
	case time.Saturday:
		return "شنبه"
	case time.Sunday:
		return "یکشنبه"
	case time.Monday:
		return "دوشنبه"
	case time.Tuesday:
		return "سه‌شنبه"
	case time.Wednesday:
		return "چهارشنبه"
	case time.Thursday:
		return "پنجشنبه"
	case time.Friday:
		return "جمعه"
	default:
		return ""
	}
}

// FormatDateFA formats at as a Persian long date in Asia/Tehran (e.g. "۲۴ آذر ۱۴۰۵").
func FormatDateFA(at time.Time) string {
	d := DateOf(at)
	return fmt.Sprintf("%s %s %s", toPersianDigits(d.Day), MonthNameFA(d.Month), toPersianDigits(d.Year))
}

func toPersianDigits(n int) string {
	s := fmt.Sprintf("%d", n)
	var b strings.Builder
	b.Grow(len(s) * 2)
	for i := 0; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9' {
			b.WriteRune('۰' + rune(s[i]-'0'))
		} else {
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

// digits reads a string of ASCII digits as a number. It reports false for an empty string
// or any other character.
func digits(s string) (int, bool) {
	if s == "" {
		return 0, false
	}
	n := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int(c-'0')
	}
	return n, true
}
