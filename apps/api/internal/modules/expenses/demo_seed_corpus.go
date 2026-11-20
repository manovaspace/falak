package expenses

import (
	"math"
	"strconv"
	"time"
)

// The report corpus is a deterministic year of demo expenses for the finance
// reports: about 350 expenses over the last twelve months, spread across
// every category, payment method and payment state the screens and charts
// render. Rows are anchored to the Tehran calendar day the seed first runs,
// the same relativity the pinned cases use, so a fresh database always shows a
// full year of recent history.
//
// Every row's key names what it is, so re-running the seed finds its own rows
// and inserts nothing new. Every random choice comes from a per-key generator,
// so building the corpus twice on the same day produces identical rows, and a
// row's values never depend on how other rows were generated.

const (
	demoCorpusWeeks  = 52
	demoCorpusMonths = 12

	// demoInflationMonthly is the monthly price drift applied backwards, so a
	// purchase from six months ago costs less than the same purchase today and
	// monthly report totals trend upward.
	demoInflationMonthly = 1.022
)

// demoBankAccount is one seeded payer account. holder_subject stays unset:
// the accounts belong to the restaurant, not to a system account.
type demoBankAccount struct {
	key    string
	holder string
	bank   string
	ref    string
}

// demoReceiver is one seeded payee (supplier, utility company or landlord).
type demoReceiver struct {
	key         string
	name        string
	description string
	phone       string
}

// demoCorpusBankAccounts returns the restaurant's accounts that transfer
// payments are recorded against.
func demoCorpusBankAccounts() []demoBankAccount {
	return []demoBankAccount{
		{key: "saman-main", holder: "رستوران فریتو", bank: "سامان", ref: "6105-9987-6543-21"},
		{key: "mellat-main", holder: "رستوران فریتو", bank: "ملت", ref: "6104-4455-6677-88"},
		{key: "ceo-personal", holder: "مدیر مجموعه", bank: "ملی", ref: "6037-9911-2233-44"},
	}
}

// demoCorpusReceivers returns the payees the corpus expenses name.
func demoCorpusReceivers() []demoReceiver {
	return []demoReceiver{
		{key: "protein-pasargad", name: "پروتئین پگاه", description: "تأمین‌کننده مرغ و پروتئین", phone: "021-88776655"},
		{key: "bazaar-rooz", name: "میوه‌فروشی بازار روز", description: "میوه و سبزی تازه روزانه", phone: "021-88554433"},
		{key: "novin-pack", name: "بسته‌بندی نوین", description: "جعبه و ملزومات بسته‌بندی", phone: "026-33445566"},
		{key: "electric-co", name: "شرکت توزیع برق استان", description: "قبض برق شعبه مرکزی", phone: "021-55112233"},
		{key: "gas-co", name: "شرکت گاز استان", description: "قبض گاز شعبه مرکزی", phone: "021-55443322"},
		{key: "water-co", name: "شرکت آب و فاضلاب استان", description: "قبض آب و فاضلاب", phone: "021-55667788"},
		{key: "landlord", name: "مالک ملک شعبه مرکزی", description: "اجاره ماهانه ملک", phone: "0912-1234567"},
		{key: "arta-kitchen", name: "تجهیزات آشپزخانه صنعتی آرتا", description: "خرید و سرویس تجهیزات", phone: "021-77998877"},
	}
}

// demoCorpusExpenses builds the full report corpus. The weekly purchases, the
// monthly bills and the pinned specials are three separate schedules, so the
// generator stays readable and each schedule is deterministic on its own.
func demoCorpusExpenses() []demoExpenseCase {
	corpus := make([]demoExpenseCase, 0, 400)
	for w := 0; w < demoCorpusWeeks; w++ {
		demoAppendWeek(&corpus, w)
	}
	demoAppendMonths(&corpus)
	demoAppendPinned(&corpus)
	return corpus
}

// demoAppendWeek appends one week of recurring purchases: chicken, potatoes,
// buns, produce, and on alternating weeks frying oil and packaging.
func demoAppendWeek(corpus *[]demoExpenseCase, w int) {
	base := (demoCorpusWeeks - 1 - w) * 7

	{
		key := "corpus|chicken|" + strconv.Itoa(w)
		rng := demoCorpusRNG(key)
		daysBack := base + 1
		total := rng.toman(6500000, 14000000, daysBack/31)
		c := demoExpenseCase{
			key:         key,
			title:       "خرید مرغ از پروتئین پگاه",
			category:    "ingredients",
			total:       demoToman(total),
			purchaseDay: daysBack,
			hour:        8 + rng.intn(3),
			quantity:    demoQuantity(rng.rangeInt(180, 420), "kg"),
			receiver:    "protein-pasargad",
		}
		demoMaybeNotes(rng, &c)
		demoPlanSupplier(&c, total, rng)
		*corpus = append(*corpus, c)
	}
	{
		key := "corpus|potato|" + strconv.Itoa(w)
		rng := demoCorpusRNG(key)
		daysBack := base + 2
		total := rng.toman(2000000, 5000000, daysBack/31)
		c := demoExpenseCase{
			key:         key,
			title:       "خرید سیب‌زمینی سرخ‌کردنی",
			category:    "produce",
			total:       demoToman(total),
			purchaseDay: daysBack,
			hour:        9 + rng.intn(3),
			quantity:    demoQuantity(rng.rangeInt(150, 400), "kg"),
			receiver:    "bazaar-rooz",
		}
		demoMaybeNotes(rng, &c)
		demoPlanSpot(&c, total, rng)
		*corpus = append(*corpus, c)
	}
	{
		key := "corpus|buns|" + strconv.Itoa(w)
		rng := demoCorpusRNG(key)
		daysBack := base
		total := rng.toman(1500000, 3200000, daysBack/31)
		c := demoExpenseCase{
			key:         key,
			title:       "نان برگر و پنیر چدار",
			category:    "ingredients",
			total:       demoToman(total),
			purchaseDay: daysBack,
			hour:        8 + rng.intn(4),
			quantity:    demoQuantity(rng.rangeInt(25, 60), "pack"),
		}
		demoMaybeNotes(rng, &c)
		demoPlanSpot(&c, total, rng)
		*corpus = append(*corpus, c)
	}
	{
		key := "corpus|produce|" + strconv.Itoa(w)
		rng := demoCorpusRNG(key)
		daysBack := base + 3
		total := rng.toman(2000000, 7000000, daysBack/31)
		c := demoExpenseCase{
			key:         key,
			title:       "خرید میوه و سبزی از بازار روز",
			category:    "produce",
			total:       demoToman(total),
			purchaseDay: daysBack,
			hour:        9 + rng.intn(4),
			receiver:    "bazaar-rooz",
		}
		demoMaybeNotes(rng, &c)
		demoPlanSupplier(&c, total, rng)
		*corpus = append(*corpus, c)
	}
	if rng := demoCorpusRNG("corpus|produce2|" + strconv.Itoa(w)); rng.chance(30) {
		daysBack := base + 4
		total := rng.toman(1200000, 2800000, daysBack/31)
		c := demoExpenseCase{
			key:         "corpus|produce2|" + strconv.Itoa(w),
			title:       "خرید سبزی تازه شاخه ۲",
			category:    "produce",
			total:       demoToman(total),
			purchaseDay: daysBack,
			hour:        10 + rng.intn(4),
			receiver:    "bazaar-rooz",
		}
		demoPlanSpot(&c, total, rng)
		*corpus = append(*corpus, c)
	}
	if w%2 == 0 {
		key := "corpus|oil|" + strconv.Itoa(w)
		rng := demoCorpusRNG(key)
		daysBack := base + 2
		total := rng.toman(3200000, 6000000, daysBack/31)
		c := demoExpenseCase{
			key:         key,
			title:       "روغن آفتابگردان سرخ‌کردنی",
			category:    "ingredients",
			total:       demoToman(total),
			purchaseDay: daysBack,
			hour:        11 + rng.intn(3),
			quantity:    demoQuantity(rng.rangeInt(60, 120), "l"),
		}
		demoMaybeNotes(rng, &c)
		demoPlanSupplier(&c, total, rng)
		*corpus = append(*corpus, c)
	}
	if w%2 == 1 {
		key := "corpus|packaging|" + strconv.Itoa(w)
		rng := demoCorpusRNG(key)
		daysBack := base + 4
		total := rng.toman(4000000, 9000000, daysBack/31)
		c := demoExpenseCase{
			key:         key,
			title:       "بسته‌بندی جعبه و دستمال روغن‌گیر",
			category:    "packaging",
			total:       demoToman(total),
			purchaseDay: daysBack,
			hour:        10 + rng.intn(5),
			quantity:    demoQuantity(rng.rangeInt(10, 25), "pack"),
			receiver:    "novin-pack",
		}
		demoMaybeNotes(rng, &c)
		demoPlanSupplier(&c, total, rng)
		*corpus = append(*corpus, c)
	}
	if w == 6 || w == 20 || w == 34 || w == 47 {
		key := "corpus|hood|" + strconv.Itoa(w)
		rng := demoCorpusRNG(key)
		daysBack := base + 5
		total := rng.toman(5000000, 12000000, daysBack/31)
		c := demoExpenseCase{
			key:         key,
			title:       "تعمیر هود و کولر آشپزخانه",
			category:    "equipment",
			total:       demoToman(total),
			purchaseDay: daysBack,
			hour:        14 + rng.intn(3),
			receiver:    "arta-kitchen",
		}
		demoPlanEquipment(&c, total, rng)
		*corpus = append(*corpus, c)
	}
	if w == 14 || w == 40 {
		key := "corpus|uniform|" + strconv.Itoa(w)
		rng := demoCorpusRNG(key)
		daysBack := base + 6
		total := rng.toman(6000000, 12000000, daysBack/31)
		c := demoExpenseCase{
			key:         key,
			title:       "یونیفرم جدید پرسنل آشپزخانه",
			category:    "other",
			total:       demoToman(total),
			purchaseDay: daysBack,
			hour:        12 + rng.intn(4),
			quantity:    demoQuantity(rng.rangeInt(20, 40), "count"),
		}
		demoPlanEquipment(&c, total, rng)
		*corpus = append(*corpus, c)
	}
}

// demoAppendMonths appends the recurring monthly items: rent, the four
// utilities, cleaning supplies and small repairs, plus an occasional
// fryer service. A month whose bill day has not passed yet contributes
// nothing, exactly like a bill nobody has recorded yet.
func demoAppendMonths(corpus *[]demoExpenseCase) {
	for m := 0; m < demoCorpusMonths; m++ {
		demoAppendRent(corpus, m)
		demoAppendBill(corpus, m, 8, "corpus|electric|", "قبض برق شعبه مرکزی", "electric-co", demoElectricityBand)
		demoAppendBill(corpus, m, 12, "corpus|gas|", "قبض گاز شعبه مرکزی", "gas-co", demoGasBand)
		demoAppendBill(corpus, m, 15, "corpus|water|", "قبض آب و فاضلاب", "water-co", demoWaterBand)
		{
			key := "corpus|internet|" + strconv.Itoa(m)
			rng := demoCorpusRNG(key)
			if daysBack, ok := demoMonthDay(m, 18); ok {
				c := demoExpenseCase{
					key:         key,
					title:       "اینترنت و تلفن ثابت",
					category:    "utilities",
					total:       demoToman(rng.toman(900000, 1200000, m)),
					purchaseDay: daysBack,
					hour:        11 + rng.intn(3),
					uploader:    demoFinanceSubject,
				}
				p := demoPayAt(daysBack, "spot", c.total, "card", 1, "", "")
				p.subject = demoFinanceSubject
				c.payments = append(c.payments, p)
				*corpus = append(*corpus, c)
			}
		}
		{
			key := "corpus|chemicals|" + strconv.Itoa(m)
			rng := demoCorpusRNG(key)
			if daysBack, ok := demoMonthDay(m, 21); ok {
				c := demoExpenseCase{
					key:         key,
					title:       "مواد شوینده و بهداشتی",
					category:    "other",
					total:       demoToman(rng.toman(1500000, 3000000, m)),
					purchaseDay: daysBack,
					hour:        9 + rng.intn(5),
				}
				p := demoPayAt(daysBack, "spot", c.total, "cash", 0, "", "")
				c.payments = append(c.payments, p)
				*corpus = append(*corpus, c)
			}
		}
		{
			key := "corpus|repairs|" + strconv.Itoa(m)
			rng := demoCorpusRNG(key)
			if daysBack, ok := demoMonthDay(m, 26); ok {
				c := demoExpenseCase{
					key:         key,
					title:       "تعمیرات جزئی آشپزخانه",
					category:    "equipment",
					total:       demoToman(rng.toman(300000, 900000, m)),
					purchaseDay: daysBack,
					hour:        10 + rng.intn(6),
				}
				p := demoPayAt(daysBack, "spot", c.total, "cash", 0, "", "")
				c.payments = append(c.payments, p)
				*corpus = append(*corpus, c)
			}
		}
		if m%3 == 1 {
			key := "corpus|fryer-service|" + strconv.Itoa(m)
			rng := demoCorpusRNG(key)
			if daysBack, ok := demoMonthDay(m, 11); ok {
				total := rng.toman(4000000, 9000000, m)
				c := demoExpenseCase{
					key:         key,
					title:       "سرویس دوره‌ای سرخ‌کن شعبه ۲",
					category:    "equipment",
					total:       demoToman(total),
					purchaseDay: daysBack,
					hour:        13 + rng.intn(4),
					receiver:    "arta-kitchen",
				}
				demoPlanEquipment(&c, total, rng)
				*corpus = append(*corpus, c)
			}
		}
	}
}

// demoAppendRent appends one month of the fixed rent, paid by transfer from
// the restaurant's main account a few days after the first of the month.
func demoAppendRent(corpus *[]demoExpenseCase, m int) {
	key := "corpus|rent|" + strconv.Itoa(m)
	rng := demoCorpusRNG(key)
	daysBack, ok := demoMonthDay(m, 3)
	if !ok {
		return
	}
	c := demoExpenseCase{
		key:          key,
		title:        "اجاره ملک شعبه مرکزی",
		category:     "other",
		total:        demoToman(40000000),
		purchaseDay:  daysBack,
		hour:         10,
		dueOffset:    demoDayOffset(2),
		receiver:     "landlord",
		payerAccount: "saman-main",
		uploader:     demoFinanceSubject,
	}
	p := demoPayAt(daysBack, "rent", c.total, "transfer", 1+rng.intn(3), "TRF-RENT-"+strconv.Itoa(m+1), "")
	p.subject = demoFinanceSubject
	c.payments = append(c.payments, p)
	*corpus = append(*corpus, c)
}

// demoAppendBill appends one utility bill whose amount band depends on the
// season of its due month, so the utilities chart shows summer and winter
// peaks. Bills are recorded by the finance subject and are mostly paid on
// time by transfer; about one in ten is paid late in two parts and a few
// stay open past their due date.
func demoAppendBill(corpus *[]demoExpenseCase, m, day int, keyPrefix, title, receiver string, band func(time.Month) (int64, int64)) {
	key := keyPrefix + strconv.Itoa(m)
	rng := demoCorpusRNG(key)
	daysBack, month, ok := demoMonthDayMonth(m, day)
	if !ok {
		return
	}
	low, high := band(month)
	total := rng.toman(low, high, m)
	c := demoExpenseCase{
		key:         key,
		title:       title,
		category:    "utilities",
		total:       demoToman(total),
		purchaseDay: daysBack,
		hour:        9 + rng.intn(3),
		receiver:    receiver,
	}
	demoPlanBill(&c, total, rng, "TRF-"+strconv.Itoa(rng.intn(90)+10))
	*corpus = append(*corpus, c)
}

// demoAppendPinned appends the hand-authored cases that guarantee the rarer
// ledger shapes exist regardless of what the generators roll: cheque and
// card payments, a payment voided in error and paid again, a voided partial
// payment, an expense due today, an installment plan and one payment in the
// "other" method.
func demoAppendPinned(corpus *[]demoExpenseCase) {
	pinned := []demoExpenseCase{
		{
			key:         "corpus|pinned|fridge",
			title:       "خرید یخچال ویترینی نوشیدنی",
			category:    "equipment",
			total:       demoToman(12500000),
			purchaseDay: 35,
			hour:        16,
			dueOffset:   demoDayOffset(30),
			receiver:    "arta-kitchen",
			payments: []demoExpensePayment{
				{key: "cheque", amount: demoToman(6250000), method: "cheque", dayOffset: 34, reference: "CHQ-784512", note: "چک سررسید ۳۰ روزه"},
			},
		},
		{
			key:         "corpus|pinned|spice",
			title:       "خرید ادویه و افزودنی‌ها",
			category:    "ingredients",
			total:       demoToman(3500000),
			purchaseDay: 60,
			hour:        11,
			payments: []demoExpensePayment{
				{key: "wrong-cash", amount: demoToman(3500000), method: "cash", dayOffset: 59,
					voided: true, voidReason: "پرداخت اشتباهی دو بار ثبت شد", voidDayOffset: 56},
				{key: "again", amount: demoToman(3500000), method: "transfer", dayOffset: 55, reference: "TRF-88213"},
			},
		},
		{
			key:         "corpus|pinned|chutney",
			title:       "خرید سس و چاتنی",
			category:    "ingredients",
			total:       demoToman(2800000),
			purchaseDay: 45,
			hour:        10,
			payments: []demoExpensePayment{
				{key: "wrong-cash", amount: demoToman(1000000), method: "cash", dayOffset: 44,
					voided: true, voidReason: "ثبت روی فاکتور اشتباه بود", voidDayOffset: 42},
				{key: "part", amount: demoToman(1500000), method: "cash", dayOffset: 40},
			},
		},
		{
			key:         "corpus|pinned|branch2",
			title:       "خرید هفتگی مواد اولیه شعبه ۲",
			category:    "ingredients",
			total:       demoToman(9000000),
			purchaseDay: 0,
			hour:        9,
			dueOffset:   demoDayOffset(0),
		},
		{
			key:         "corpus|pinned|pos",
			title:       "لوازم جانبی بار",
			category:    "other",
			total:       demoToman(800000),
			purchaseDay: 1,
			hour:        17,
			payments: []demoExpensePayment{
				{key: "card", amount: demoToman(800000), method: "card", dayOffset: 1},
			},
		},
		{
			key:         "corpus|pinned|courier",
			title:       "هزینه رفت‌وآمد و پیک",
			category:    "other",
			total:       demoToman(450000),
			purchaseDay: 2,
			hour:        15,
			payments: []demoExpensePayment{
				{key: "other", amount: demoToman(450000), method: "other", dayOffset: 2},
			},
		},
		{
			key:          "corpus|pinned|campaign-pack",
			title:        "سفارش بسته‌بندی مخصوص کمپین",
			category:     "packaging",
			total:        demoToman(24000000),
			purchaseDay:  80,
			hour:         12,
			dueOffset:    demoDayOffset(35),
			receiver:     "novin-pack",
			payerAccount: "mellat-main",
			payments: []demoExpensePayment{
				{key: "installment-1", amount: demoToman(6000000), method: "transfer", dayOffset: 73, reference: "TRF-CAMP-101"},
				{key: "installment-2", amount: demoToman(6000000), method: "transfer", dayOffset: 66, reference: "TRF-CAMP-102"},
				{key: "installment-3", amount: demoToman(6000000), method: "transfer", dayOffset: 59, reference: "TRF-CAMP-103"},
				{key: "installment-4", amount: demoToman(6000000), method: "transfer", dayOffset: 52, reference: "TRF-CAMP-104"},
			},
		},
		{
			key:          "corpus|pinned|capex-fryer",
			title:        "خرید سرخ‌کن صنعتی جدید شعبه ۲",
			category:     "equipment",
			total:        demoToman(85000000),
			purchaseDay:  150,
			hour:         13,
			dueOffset:    demoDayOffset(90),
			receiver:     "arta-kitchen",
			payerAccount: "saman-main",
			notes:        "خرید به صورت اقساطی با دو پرداخت اول انجام شد",
			payments: []demoExpensePayment{
				{key: "installment-1", amount: demoToman(30000000), method: "transfer", dayOffset: 143, reference: "TRF-CAPEX-01"},
				{key: "installment-2", amount: demoToman(30000000), method: "transfer", dayOffset: 110, reference: "TRF-CAPEX-02"},
			},
		},
		{
			key:         "corpus|pinned|coffee",
			title:       "خرید قهوه و مواد بار",
			category:    "other",
			total:       demoToman(2400000),
			purchaseDay: 10,
			hour:        16,
			payments: []demoExpensePayment{
				{key: "card-1", amount: demoToman(1400000), method: "card", dayOffset: 9},
				{key: "card-2", amount: demoToman(1000000), method: "card", dayOffset: 4},
			},
		},
		{
			key:         "corpus|pinned|van-tyres",
			title:       "تعویض لاستیک وانت بار",
			category:    "other",
			total:       demoToman(4200000),
			purchaseDay: 33,
			hour:        11,
			payments: []demoExpensePayment{
				{key: "transfer", amount: demoToman(4200000), method: "transfer", dayOffset: 32, reference: "TRF-51902"},
			},
		},
	}
	*corpus = append(*corpus, pinned...)
}

// Payment plans. Each plan fills c.payments (and possibly c.dueOffset) from
// the case's own purchase day, so callers only pass the total and the row's
// generator.

// demoPlanSpot pays a small purchase the way a market stall is paid: nearly
// always settled at once, sometimes left partially open with the seller, and
// occasionally put on the account entirely.
func demoPlanSpot(c *demoExpenseCase, total int64, rng *demoRNG) {
	roll := rng.intn(100)
	switch {
	case roll < 87:
		method := "cash"
		if rng.chance(35) {
			method = "card"
		}
		rel := 0
		if rng.chance(40) {
			rel = 1
		}
		c.payments = append(c.payments, demoPayAt(c.purchaseDay, "spot", demoToman(total), method, rel, "", ""))
	case roll < 93:
		first, _ := demoSplit(total, 55+rng.intn(11))
		c.dueOffset = demoDayOffset(5 + rng.intn(6))
		c.payments = append(c.payments, demoPayAt(c.purchaseDay, "part", demoToman(first), "cash", 1, "", ""))
	default:
		c.dueOffset = demoDayOffset(5 + rng.intn(11))
	}
}

// demoPlanSupplier pays like a running supplier account: some purchases are
// settled at once, some are cleared in two payments around a due date, a
// quarter stay partially open, and the rest are put on the account with a due
// date. Older open rows become the corpus's naturally overdue expenses.
func demoPlanSupplier(c *demoExpenseCase, total int64, rng *demoRNG) {
	roll := rng.intn(100)
	switch {
	case roll < 40:
		method := "cash"
		reference := ""
		if rng.chance(40) {
			method = "transfer"
			reference = demoTransferRef(rng)
			c.payerAccount = demoPickAccount(rng)
		}
		c.payments = append(c.payments, demoPayAt(c.purchaseDay, "full", demoToman(total), method, 0, reference, ""))
	case roll < 60:
		first, rest := demoSplit(total, 40+rng.intn(21))
		c.dueOffset = demoDayOffset(10 + rng.intn(11))
		c.payerAccount = demoPickAccount(rng)
		c.payments = append(c.payments,
			demoPayAt(c.purchaseDay, "part-1", demoToman(first), "cash", 1, "", ""),
			demoPayAt(c.purchaseDay, "part-2", demoToman(rest), "transfer", 5+rng.intn(8), demoTransferRef(rng), ""))
	case roll < 80:
		first, rest := demoSplit(total, 40+rng.intn(21))
		c.dueOffset = demoDayOffset(10 + rng.intn(11))
		c.payments = append(c.payments, demoPayAt(c.purchaseDay, "part-1", demoToman(first), "cash", 1, "", ""))
		if rng.chance(40) {
			second := rest / 2 / 10000 * 10000
			if second < 10000 {
				second = 10000
			}
			c.payerAccount = demoPickAccount(rng)
			c.payments = append(c.payments, demoPayAt(c.purchaseDay, "part-2", demoToman(second), "transfer", 5+rng.intn(8), demoTransferRef(rng), ""))
		}
	default:
		c.dueOffset = demoDayOffset(15 + rng.intn(16))
	}
}

// demoPlanBill pays a recorded bill: on time by transfer in most months, late
// in two parts about one month in ten, and not at all in a few.
func demoPlanBill(c *demoExpenseCase, total int64, rng *demoRNG, refPrefix string) {
	c.uploader = demoFinanceSubject
	c.dueOffset = demoDayOffset(10 + rng.intn(8))
	roll := rng.intn(100)
	switch {
	case roll < 85:
		c.payerAccount = demoPickAccount(rng)
		p := demoPayAt(c.purchaseDay, "bill", demoToman(total), "transfer", 3+rng.intn(5), refPrefix, "")
		p.subject = demoFinanceSubject
		c.payments = append(c.payments, p)
	case roll < 95:
		first, rest := demoSplit(total, 50)
		c.payerAccount = demoPickAccount(rng)
		p1 := demoPayAt(c.purchaseDay, "bill-1", demoToman(first), "transfer", 3, refPrefix+"-A", "")
		p1.subject = demoFinanceSubject
		p2 := demoPayAt(c.purchaseDay, "bill-2", demoToman(rest), "transfer", 20+rng.intn(10), refPrefix+"-B", "")
		p2.subject = demoFinanceSubject
		c.payments = append(c.payments, p1, p2)
	}
}

// demoPlanEquipment pays like an equipment vendor: settled by transfer, by
// cheque, or in two parts with a due date.
func demoPlanEquipment(c *demoExpenseCase, total int64, rng *demoRNG) {
	roll := rng.intn(100)
	switch {
	case roll < 40:
		c.payerAccount = demoPickAccount(rng)
		c.payments = append(c.payments, demoPayAt(c.purchaseDay, "full", demoToman(total), "transfer", 1+rng.intn(3), demoTransferRef(rng), ""))
	case roll < 70:
		c.payments = append(c.payments, demoPayAt(c.purchaseDay, "cheque", demoToman(total), "cheque", 1, demoChequeRef(rng), "چک سررسید ۳۰ روزه"))
	default:
		first, rest := demoSplit(total, 40+rng.intn(21))
		c.dueOffset = demoDayOffset(20)
		c.payerAccount = demoPickAccount(rng)
		c.payments = append(c.payments,
			demoPayAt(c.purchaseDay, "part-1", demoToman(first), "transfer", 2, demoTransferRef(rng), ""),
			demoPayAt(c.purchaseDay, "part-2", demoToman(rest), "cheque", 25+rng.intn(15), demoChequeRef(rng), ""))
	}
}

// demoPayAt builds one payment at rel days after the purchase. dayOffset
// counts days before the Tehran today and clamps at zero so no payment lands
// in the future.
func demoPayAt(purchaseDay int, key, amount, method string, rel int, reference, note string) demoExpensePayment {
	return demoExpensePayment{
		key:       key,
		amount:    amount,
		method:    method,
		dayOffset: demoRel(purchaseDay, rel),
		reference: reference,
		note:      note,
	}
}

// demoRel converts a day count relative to the purchase into an absolute
// "days before today" offset, clamped so it never points at a future day.
func demoRel(purchaseDay, rel int) int {
	if rel > purchaseDay {
		return 0
	}
	return purchaseDay - rel
}

// demoMaybeNotes adds one of the running commentary notes to roughly a
// quarter of the rows, so the notes column is populated but not uniform.
func demoMaybeNotes(rng *demoRNG, c *demoExpenseCase) {
	if !rng.chance(25) {
		return
	}
	notes := []string{
		"تسویه نقدی سر محل",
		"تحویل به انبار مرکزی",
		"فاکتور رسمی صادر شد",
		"خرید برای شاخه ۲",
		"هماهنگی تلفنی با تأمین‌کننده",
		"تخفیف خرید عمده گرفته شد",
	}
	c.notes = notes[rng.intn(len(notes))]
}

// demoSplit divides total into two Toman amounts summing back to it exactly,
// with the first part rounded to a clean ten thousand.
func demoSplit(total int64, percent int) (int64, int64) {
	first := total * int64(percent) / 100
	first = first / 10000 * 10000
	return first, total - first
}

// demoPickAccount names the account a transfer was paid from: the main Saman
// account most of the time, the Mellat account otherwise.
func demoPickAccount(rng *demoRNG) string {
	if rng.chance(80) {
		return "saman-main"
	}
	return "mellat-main"
}

// demoTransferRef and demoChequeRef build the reference strings recorded on
// transfer and cheque payments.
func demoTransferRef(rng *demoRNG) string { return "TRF-" + demoDigits(rng) }
func demoChequeRef(rng *demoRNG) string   { return "CHQ-" + demoDigits(rng) }

func demoDigits(rng *demoRNG) string {
	return strconv.Itoa(100000 + rng.intn(900000))
}

// demoQuantity formats a quantity and returns it as a pointer so absent
// quantities stay NULL.
func demoQuantity(value int64, unit string) *string {
	formatted := strconv.FormatInt(value, 10)
	return &formatted
}

// demoToman formats a Toman amount for the entered_amount column.
func demoToman(amount int64) string { return strconv.FormatInt(amount, 10) }

// demoElectricityBand, demoGasBand and demoWaterBand return the seasonal
// Toman ranges of one bill, so the utilities charts show summer and winter
// peaks.
func demoElectricityBand(month time.Month) (int64, int64) {
	switch month {
	case time.June, time.July, time.August:
		return 19000000, 26000000
	case time.December, time.January, time.February:
		return 15000000, 22000000
	default:
		return 8000000, 14000000
	}
}

func demoGasBand(month time.Month) (int64, int64) {
	switch month {
	case time.December, time.January, time.February:
		return 4500000, 7000000
	default:
		return 1000000, 2500000
	}
}

func demoWaterBand(time.Month) (int64, int64) {
	return 800000, 2000000
}

// demoTehranToday returns the current Tehran calendar day at UTC midnight.
// Iran has kept a fixed +03:30 offset since 2022, so shifting the instant
// before truncating to a day needs no time-zone database.
func demoTehranToday() time.Time {
	return time.Now().UTC().Add(3*time.Hour + 30*time.Minute).Truncate(24 * time.Hour)
}

// demoMonthDay resolves the day-of-month of the month m months back into an
// absolute "days before today" offset. It reports false when that day has not
// passed yet this month, exactly like a bill nobody has recorded yet.
func demoMonthDay(m, day int) (int, bool) {
	daysBack, _, ok := demoMonthDayMonth(m, day)
	return daysBack, ok
}

// demoMonthDayMonth is demoMonthDay and also returns the calendar month of
// the resolved day, for seasonal amount bands.
func demoMonthDayMonth(m, day int) (int, time.Month, bool) {
	today := demoTehranToday()
	first := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, -m, 0)
	date := first.AddDate(0, 0, day-1)
	if date.After(today) {
		return 0, 0, false
	}
	return int(today.Sub(date).Hours() / 24), date.Month(), true
}

// demoRNG is a splitmix64 generator seeded from a row key. Its sequence is a
// pure function of the key, so every corpus row is reproducible from its own
// name, independent of the Go version or of the rows around it.
type demoRNG struct{ state uint64 }

// demoCorpusRNG seeds a generator from the FNV-1a hash of the row key.
func demoCorpusRNG(key string) *demoRNG {
	var h uint64 = 14695981039346656037
	for i := 0; i < len(key); i++ {
		h ^= uint64(key[i])
		h *= 1099511628211
	}
	return &demoRNG{state: h}
}

func (r *demoRNG) next() uint64 {
	r.state += 0x9e3779b97f4a7c15
	z := r.state
	z ^= z >> 30
	z *= 0xbf58476d1ce4e5b9
	z ^= z >> 27
	z *= 0x94d049bb133111eb
	return z ^ (z >> 31)
}

func (r *demoRNG) intn(n int) int      { return int(r.next() % uint64(n)) }
func (r *demoRNG) chance(pct int) bool { return r.intn(100) < pct }

func (r *demoRNG) rangeInt(low, high int64) int64 {
	return low + int64(float64(r.next()>>11)/(1<<53)*float64(high-low))
}

// toman draws an amount between low and high, discounts it by the corpus
// inflation for purchases monthsBack months old, and rounds it to a clean
// fifty thousand Toman like a real invoice.
func (r *demoRNG) toman(low, high int64, monthsBack int) int64 {
	amount := r.rangeInt(low, high)
	amount = int64(float64(amount) / math.Pow(demoInflationMonthly, float64(monthsBack)))
	amount = (amount + 25000) / 50000 * 50000
	if amount < 50000 {
		amount = 50000
	}
	return amount
}
