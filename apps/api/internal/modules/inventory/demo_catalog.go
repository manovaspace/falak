package inventory

// demoItem is one catalog row of the development seed. Fields in order: SKU,
// category slug, Persian name, unit (kg, l, each, pack), storage
// requirement (ambient, fridge, icebox), min/warn/target thresholds, daily kitchen
// use at the main restaurant, and the logo slug from apps/web/public/items
// (empty when no logo fits).
type demoItem struct {
	sku, category, nameFA, unit, storage string
	min, warn, target, daily             float64
	logo                                 string
}

// demoCatalog models the stock of a large multi-site restaurant (Fryto): fried
// chicken and fries, grill and burgers, Persian sides, bakery, dry store, bars
// and the packaging, cleaning and office supplies that keep the kitchen open.
// The first five rows are the SKUs an earlier seed inserted; they keep their
// names and thresholds so re-running the seed does not change them.
var demoCatalog = []demoItem{
	// Protein
	{"RAW-CHK-01", "protein", "فیله مرغ مرینیت شده", "kg", "fridge", 10, 20, 50, 6, "chicken"},
	{"PRO-CHK-WHL", "protein", "مرغ کامل", "kg", "fridge", 15, 30, 80, 9, "chicken"},
	{"PRO-CHK-THG", "protein", "ران مرغ بدون استخوان", "kg", "fridge", 20, 40, 120, 12, "chicken"},
	{"PRO-CHK-WNG", "protein", "بال مرغ", "kg", "fridge", 15, 30, 90, 10, "chicken"},
	{"PRO-CHK-DRM", "protein", "ساق مرغ", "kg", "fridge", 12, 25, 60, 5, "chicken"},
	{"PRO-CHK-MIN", "protein", "مرغ چرخ‌کرده", "kg", "fridge", 8, 15, 30, 4, "chicken"},
	{"PRO-CHK-LIV", "protein", "جگر مرغ", "kg", "fridge", 3, 6, 12, 1, "chicken"},
	{"PRO-CHK-TND", "protein", "تندر مرغ", "kg", "icebox", 15, 30, 90, 10, "chicken"},
	{"PRO-NUG-CHK", "protein", "ناگت مرغ", "kg", "icebox", 15, 30, 90, 9, "chicken"},
	{"PRO-SCH-CHK", "protein", "شنیتسل مرغ", "kg", "icebox", 10, 20, 50, 5, "chicken"},
	{"PRO-BEF-GRD", "protein", "گوشت چرخ‌کرده گوساله ۸۰/۲۰", "kg", "fridge", 15, 30, 80, 8, "beef"},
	{"PRO-BEF-STK", "protein", "استیک گوساله", "kg", "fridge", 10, 20, 40, 3, "beef"},
	{"PRO-BEF-PST", "protein", "پاستیرمی گوساله", "kg", "fridge", 5, 10, 25, 3, "beef"},
	{"PRO-BEF-BCN", "protein", "بیکن گوساله", "kg", "fridge", 4, 8, 20, 2, "bacon"},
	{"PRO-LMB-SHD", "protein", "شانه گوسفند", "kg", "icebox", 10, 20, 50, 4, "meat"},
	{"PRO-LMB-GRD", "protein", "گوشت چرخ‌کرده گوسفندی", "kg", "icebox", 8, 15, 30, 3, "beef"},
	{"PRO-SAU-BEF", "protein", "سوسیس گوساله", "kg", "icebox", 6, 12, 30, 3, "sausage"},
	{"PRO-SAU-CHK", "protein", "سوسیس مرغ", "kg", "icebox", 6, 12, 25, 3, "chicken"},

	// Seafood
	{"SEA-SHR-JMB", "seafood", "میگو جامبو", "kg", "icebox", 5, 10, 25, 2, "shrimp"},
	{"SEA-FSH-TIL", "seafood", "فیله ماهی تیلاپیا", "kg", "icebox", 6, 12, 30, 3, "fish"},
	{"SEA-FSH-SAL", "seafood", "فیله ماهی سالمون", "kg", "icebox", 4, 8, 15, 1.5, "fish"},
	{"SEA-SQD-RNG", "seafood", "حلقه کالاماری", "kg", "icebox", 4, 8, 20, 2, "squid"},
	{"SEA-TUN-CAN", "seafood", "تن ماهی در روغن", "each", "ambient", 24, 48, 120, 10, "fish"},

	// Dairy & eggs
	{"DAI-EGG-30", "dairy_eggs", "تخم‌مرغ (بسته ۳۰ عددی)", "pack", "fridge", 10, 20, 60, 6, "egg"},
	{"DAI-MLK-FUL", "dairy_eggs", "شیر پرچرب", "l", "fridge", 40, 80, 200, 25, "milk"},
	{"DAI-CRM-HVY", "dairy_eggs", "خامه پرچرب", "l", "fridge", 8, 15, 40, 4, "milk"},
	{"DAI-BTR-UNS", "dairy_eggs", "کره بدون نمک", "kg", "fridge", 8, 15, 40, 3, "butter"},
	{"DAI-CHS-CHD", "dairy_eggs", "پنیر چدار", "kg", "fridge", 10, 20, 50, 4, "cheese"},
	{"DAI-CHS-MOZ", "dairy_eggs", "پنیر موزارلا رنده‌شده", "kg", "fridge", 15, 30, 80, 9, "cheese"},
	{"DAI-CHS-FET", "dairy_eggs", "پنیر فتا", "kg", "fridge", 6, 12, 30, 3, "cheese"},
	{"DAI-CHS-LGH", "dairy_eggs", "پنیر لیقوان", "kg", "fridge", 3, 6, 15, 1, "cheese"},
	{"DAI-YOG-PLN", "dairy_eggs", "ماست پرچرب", "kg", "fridge", 15, 30, 80, 8, "yogurt"},
	{"DAI-CRM-SOR", "dairy_eggs", "خامه ترش", "kg", "fridge", 4, 8, 20, 2, "milk"},
	{"DAI-ICE-VAN", "dairy_eggs", "بستنی وانیلی", "l", "icebox", 5, 10, 25, 2, "ice"},

	// Produce
	{"PRD-POT-01", "produce", "سیب‌زمینی تازه بلژیکی", "kg", "ambient", 20, 40, 100, 15, "potato"},
	{"PRD-POT-RUS", "produce", "سیب‌زمینی راسته فرای", "kg", "ambient", 200, 400, 1000, 120, "potato"},
	{"PRD-POT-SWT", "produce", "سیب‌زمینی شیرین", "kg", "ambient", 30, 60, 150, 15, "sweet-potato"},
	{"PRD-FRY-CRN", "produce", "سیب‌زمینی سرخ‌کردنی منجمد (کراینکل)", "kg", "icebox", 150, 300, 800, 90, "fries"},
	{"PRD-FRY-WDG", "produce", "ویج سیب‌زمینی منجمد", "kg", "icebox", 60, 120, 300, 30, "fries"},
	{"PRD-FRY-SWT", "produce", "فری سیب‌زمینی شیرین منجمد", "kg", "icebox", 30, 60, 150, 14, "fries"},
	{"PRD-ONI-YLW", "produce", "پیاز زرد", "kg", "ambient", 60, 120, 300, 35, "onion"},
	{"PRD-ONI-RED", "produce", "پیاز قرمز", "kg", "ambient", 15, 30, 60, 6, "onion"},
	{"PRD-TOM-RIP", "produce", "گوجه‌فرنگی", "kg", "fridge", 20, 40, 100, 20, "tomato"},
	{"PRD-CUC-PER", "produce", "خیار", "kg", "fridge", 10, 20, 50, 8, "pickle"},
	{"PRD-LET-ICE", "produce", "کاهو یخی", "each", "fridge", 20, 40, 80, 14, "lettuce"},
	{"PRD-CAB-GRN", "produce", "کلم سبز", "kg", "fridge", 15, 30, 60, 8, "lettuce"},
	{"PRD-LEM-FRS", "produce", "لیمو ترش", "kg", "fridge", 8, 15, 40, 6, "lemon"},
	{"PRD-JAL-FRS", "produce", "فلفل جالاپنو", "kg", "fridge", 3, 6, 15, 1.5, "chili"},
	{"PRD-HRB-PAR", "produce", "جعفری", "kg", "fridge", 2, 4, 10, 1.5, "herb"},
	{"PRD-HRB-CIL", "produce", "گشنیز", "kg", "fridge", 2, 4, 10, 1.5, "herb"},
	{"PRD-HRB-MNT", "produce", "نعنا تازه", "kg", "fridge", 1, 2, 6, 0.8, "herb"},
	{"PRD-GRC-BLB", "produce", "سیر", "kg", "ambient", 10, 20, 40, 4, "garlic"},
	{"PRD-MSH-BTN", "produce", "قارچ دکمه‌ای", "kg", "fridge", 8, 15, 40, 5, "mushroom"},
	{"PRD-PEP-BEL", "produce", "فلفل دلمه‌ای", "kg", "fridge", 6, 12, 30, 4, "bell-pepper"},
	{"PRD-APL-GRN", "produce", "سیب سبز", "kg", "fridge", 10, 20, 50, 4, "apple"},
	{"PRD-ORG-FRS", "produce", "پرتقال", "kg", "fridge", 20, 40, 100, 12, "orange"},
	{"PRD-BAN-FRS", "produce", "موز", "kg", "ambient", 10, 20, 40, 5, "banana"},
	{"PRD-CRN-SWT", "produce", "ذرت شیرین منجمد", "kg", "icebox", 6, 12, 30, 3, "corn"},
	{"PRD-PKL-CUC", "produce", "خیار شور", "kg", "ambient", 10, 20, 60, 6, "pickle"},

	// Bakery
	{"BAK-BUN-BRI", "bakery", "نان همبرگر بریوش", "each", "ambient", 150, 300, 800, 90, "burger"},
	{"BAK-BUN-SUB", "bakery", "نان ساندویچی", "each", "ambient", 80, 160, 400, 45, "bread"},
	{"BAK-LAV-PCK", "bakery", "نان لواش", "pack", "ambient", 20, 40, 100, 12, "bread"},
	{"BAK-BRB-EAC", "bakery", "نان بربری", "each", "ambient", 60, 120, 300, 35, "bread"},
	{"BAK-TRT-FLR", "bakery", "تورتیلا", "pack", "ambient", 15, 30, 80, 8, "flatbread"},

	// Dry goods
	{"DRY-FLR-ALL", "dry_goods", "آرد سفید", "kg", "ambient", 50, 100, 300, 30, "flour"},
	{"DRY-FLR-RCE", "dry_goods", "آرد برنج", "kg", "ambient", 20, 40, 100, 10, "flour"},
	{"DRY-STR-CRN", "dry_goods", "نشاسته ذرت", "kg", "ambient", 15, 30, 80, 7, "flour"},
	{"DRY-CRM-PNK", "dry_goods", "پودر نان سوخاری پانکو", "kg", "ambient", 25, 50, 120, 12, "bread"},
	{"DRY-RIC-TAR", "dry_goods", "برنج طارم هاشمی", "kg", "ambient", 200, 400, 1000, 80, "rice"},
	{"DRY-RIC-BAS", "dry_goods", "برنج باسماتی", "kg", "ambient", 50, 100, 250, 20, "rice"},
	{"DRY-CHK-PEA", "dry_goods", "نخود", "kg", "ambient", 15, 30, 60, 4, "beans"},
	{"DRY-LEN-RED", "dry_goods", "عدس قرمز", "kg", "ambient", 15, 30, 60, 4, "beans"},
	{"DRY-BEN-RED", "dry_goods", "لوبیا قرمز", "kg", "ambient", 10, 20, 40, 3, "beans"},
	{"DRY-SUG-WHT", "dry_goods", "شکر سفید", "kg", "ambient", 40, 80, 200, 15, "sugar"},
	{"DRY-SLT-FIN", "dry_goods", "نمک تصفیه", "kg", "ambient", 15, 30, 60, 4, "salt"},
	{"DRY-HNY-NAT", "dry_goods", "عسل طبیعی", "kg", "ambient", 3, 6, 15, 1, "honey"},
	{"DRY-SES-HUL", "dry_goods", "کنجد", "kg", "ambient", 3, 6, 15, 1, "sesame"},
	{"DRY-PST-KRN", "dry_goods", "مغز پسته", "kg", "ambient", 3, 6, 15, 0.8, "nuts"},
	{"DRY-WAL-HLF", "dry_goods", "گردو", "kg", "ambient", 2, 4, 10, 0.6, "nuts"},
	{"DRY-BKG-PWD", "dry_goods", "بیکینگ پودر", "kg", "ambient", 2, 4, 10, 0.5, "flour"},
	{"DRY-YST-INS", "dry_goods", "مخمر خشک فوری", "kg", "ambient", 1, 2, 6, 0.4, "bread"},
	{"DRY-NDL-SPG", "dry_goods", "اسپاگتی", "kg", "ambient", 15, 30, 80, 6, "pasta"},

	// Oils & fats
	{"OIL-SUN-FRY", "oils_fats", "روغن سرخ‌کردنی آفتابگردان", "l", "ambient", 150, 300, 800, 90, "oil"},
	{"OIL-CAN-CNL", "oils_fats", "روغن کانولا", "l", "ambient", 30, 60, 150, 10, "oil"},
	{"OIL-OLV-EXV", "oils_fats", "روغن زیتون فرا بکر", "l", "ambient", 15, 30, 60, 3, "oil"},
	{"OIL-SHR-VEG", "oils_fats", "روغن جامد", "kg", "ambient", 20, 40, 100, 6, "oil"},
	{"OIL-GHE-BTR", "oils_fats", "روغن کره (گی)", "kg", "ambient", 5, 10, 25, 2, "butter"},

	// Sauces & condiments
	{"SAU-FRY-01", "sauces_condiments", "سس مخصوص فرایتو", "kg", "fridge", 4, 8, 20, 3, "sauce"},
	{"SAU-MAY-HVY", "sauces_condiments", "مایونز", "kg", "fridge", 25, 50, 120, 12, "sauce"},
	{"SAU-KCP-TMT", "sauces_condiments", "سس کچاپ", "kg", "ambient", 25, 50, 120, 10, "sauce"},
	{"SAU-MST-DJN", "sauces_condiments", "خردل دیژون", "kg", "fridge", 3, 6, 15, 1, "sauce"},
	{"SAU-BBQ-SMK", "sauces_condiments", "سس باربیکیو دودی", "kg", "ambient", 15, 30, 70, 6, "sauce"},
	{"SAU-GRL-SIR", "sauces_condiments", "سس سیر", "kg", "fridge", 8, 15, 40, 6, "garlic"},
	{"SAU-HOT-CHL", "sauces_condiments", "سس تند", "kg", "fridge", 4, 8, 20, 2, "chili"},
	{"SAU-SWT-CHL", "sauces_condiments", "سس چیلی شیرین", "kg", "ambient", 5, 10, 25, 2, "sauce"},
	{"SAU-TAM-PST", "sauces_condiments", "رب تمر هندی", "kg", "ambient", 3, 6, 15, 0.8, "sauce"},
	{"SAU-POM-MOL", "sauces_condiments", "رب انار", "kg", "ambient", 4, 8, 20, 1, "sauce"},
	{"SAU-SOY-LGT", "sauces_condiments", "سس سویا", "l", "ambient", 5, 10, 25, 1.5, "sauce"},
	{"SAU-WOR-SHR", "sauces_condiments", "سس ورچسترشایر", "l", "ambient", 2, 4, 10, 0.5, "sauce"},
	{"SAU-RNC-DRS", "sauces_condiments", "سس رنچ", "kg", "fridge", 8, 15, 40, 4, "sauce"},
	{"SAU-CSR-DRS", "sauces_condiments", "سس سزار", "kg", "fridge", 6, 12, 30, 3, "sauce"},
	{"SAU-TOM-PST", "sauces_condiments", "رب گوجه‌فرنگی", "kg", "ambient", 20, 40, 100, 8, "tomato"},
	{"SAU-VIN-WHT", "sauces_condiments", "سرکه سفید", "l", "ambient", 10, 20, 50, 4, "bottle"},

	// Spices
	{"SPC-PEP-BLK", "spices", "فلفل سیاه پودری", "kg", "ambient", 1, 2, 5, 0.2, "spice"},
	{"SPC-SUM-GRD", "spices", "سماق", "kg", "ambient", 2, 4, 10, 0.6, "spice"},
	{"SPC-TRM-GRD", "spices", "زردچوبه", "kg", "ambient", 1, 2, 6, 0.3, "spice"},
	{"SPC-CUM-GRD", "spices", "زیره سبز پودری", "kg", "ambient", 1, 2, 5, 0.3, "spice"},
	{"SPC-PAP-SMK", "spices", "پاپریکا دودی", "kg", "ambient", 1, 2, 5, 0.3, "spice"},
	{"SPC-CAY-GRD", "spices", "فلفل کایین", "kg", "ambient", 1, 2, 4, 0.2, "chili"},
	{"SPC-CHL-FLK", "spices", "فلفل قرمز پولکی", "kg", "ambient", 1, 2, 4, 0.2, "chili"},
	{"SPC-GRC-PWD", "spices", "پودر سیر", "kg", "ambient", 2, 4, 10, 0.6, "garlic"},
	{"SPC-ONI-PWD", "spices", "پودر پیاز", "kg", "ambient", 2, 4, 10, 0.5, "onion"},
	{"SPC-OREG-DRY", "spices", "اورگانو خشک", "kg", "ambient", 1, 2, 4, 0.2, "spice"},
	{"SPC-LIM-DRY", "spices", "لیمو عمانی", "kg", "ambient", 1, 2, 4, 0.2, "lemon"},
	{"SPC-CRD-GRN", "spices", "هل سبز", "kg", "ambient", 0.5, 1, 2, 0.1, "spice"},
	{"SPC-SAF-THR", "spices", "زعفران سرگل", "kg", "ambient", 0.2, 0.4, 1, 0.02, "spice"},
	{"SPC-CIN-GRD", "spices", "دارچین پودری", "kg", "ambient", 0.5, 1, 3, 0.1, "spice"},
	{"SPC-KEB-MIX", "spices", "ادویه کباب", "kg", "ambient", 2, 4, 10, 0.6, "spice"},
	{"SPC-FRY-SIG", "spices", "ادویه اختصاصی فرایتو", "kg", "ambient", 10, 20, 60, 5, "spice"},

	// Beverages
	{"BEV-COL-01", "beverages", "نوشابه قوطی کوکاکولا", "pack", "ambient", 15, 30, 60, 12, "soda"},
	{"BEV-SDA-LMN", "beverages", "نوشابه لیمویی قوطی", "pack", "ambient", 10, 20, 60, 8, "soda"},
	{"BEV-SDA-ORG", "beverages", "نوشابه پرتقالی قوطی", "pack", "ambient", 6, 12, 40, 4, "soda"},
	{"BEV-ENR-CAN", "beverages", "نوشیدنی انرژی‌زا", "pack", "ambient", 4, 8, 24, 2, "soda"},
	{"BEV-DOO-BTL", "beverages", "دوغ ۱ لیتری", "each", "fridge", 40, 80, 200, 25, "milk"},
	{"BEV-WAT-500", "beverages", "آب معدنی ۵۰۰ میلی‌لیتری", "pack", "ambient", 30, 60, 200, 35, "water"},
	{"BEV-WAT-SPK", "beverages", "آب گازدار ۳۳۰ میلی‌لیتری", "pack", "ambient", 6, 12, 40, 4, "water"},
	{"BEV-JCE-ORG", "beverages", "آب پرتقال ۱ لیتری", "l", "fridge", 10, 20, 50, 6, "juice"},
	{"BEV-JCE-APL", "beverages", "آب سیب ۱ لیتری", "l", "fridge", 6, 12, 30, 3, "juice"},
	{"BEV-SYR-LMN", "beverages", "شربت لیموناد", "l", "ambient", 8, 16, 40, 3, "lemon"},
	{"BEV-SYR-ROS", "beverages", "شربت گل‌محمدی", "l", "ambient", 3, 6, 15, 1, "sauce"},
	{"BEV-MLK-OAT", "beverages", "شیر جو ۱ لیتری", "l", "ambient", 10, 20, 50, 4, "milk"},
	{"BEV-COF-ARB", "beverages", "دانه قهوه عربیکا", "kg", "ambient", 5, 10, 25, 1.5, "coffee"},
	{"BEV-TEA-BLK", "beverages", "چای سیاه", "kg", "ambient", 3, 6, 15, 0.8, "tea"},

	// Packaging
	{"PKG-BOX-L", "packaging", "جعبه سیب‌زمینی بزرگ", "each", "ambient", 100, 200, 500, 80, "fry-box"},
	{"PKG-BOX-M", "packaging", "جعبه سیب‌زمینی متوسط", "each", "ambient", 100, 200, 500, 70, "fry-box"},
	{"PKG-BOX-S", "packaging", "جعبه سیب‌زمینی کوچک", "each", "ambient", 100, 200, 500, 60, "fry-box"},
	{"PKG-BUR-CLM", "packaging", "جعبه همبرگر", "each", "ambient", 80, 160, 400, 50, "burger"},
	{"PKG-BOX-CHK", "packaging", "جعبه مرغ سرخ‌شده ۶ تکه", "each", "ambient", 60, 120, 300, 40, "chicken"},
	{"PKG-BAG-PAP", "packaging", "کیسه کاغذی", "each", "ambient", 100, 200, 500, 60, "bag"},
	{"PKG-CUP-DRK", "packaging", "لیوان نوشیدنی ۵۰۰ میلی‌لیتری", "each", "ambient", 150, 300, 800, 110, "soda"},
	{"PKG-LID-DRK", "packaging", "درب لیوان", "each", "ambient", 150, 300, 800, 110, "soda"},
	{"PKG-TRY-CRD", "packaging", "سینی کارتنی", "each", "ambient", 80, 160, 400, 50, "box"},
	{"PKG-CUP-SAU", "packaging", "ظرف سس ۳۰ میلی‌لیتری", "each", "ambient", 200, 400, 1000, 150, "sauce"},
	{"PKG-FOL-ROL", "packaging", "فویل آلومینیومی", "each", "ambient", 6, 12, 30, 1, "roll"},
	{"PKG-PAP-GRS", "packaging", "کاغذ روغنی", "pack", "ambient", 6, 12, 30, 2, "paper"},
	{"PKG-STR-PAP", "packaging", "نی کاغذی", "pack", "ambient", 6, 12, 30, 2, "soda"},
	{"PKG-CTL-SET", "packaging", "ست قاشق و چنگال یک‌بارمصرف", "pack", "ambient", 10, 20, 60, 6, "cutlery"},
	{"PKG-NAP-PAP", "packaging", "دستمال کاغذی", "pack", "ambient", 15, 30, 80, 10, "roll"},
	{"PKG-BAG-DLV", "packaging", "کیسه تحویل سفارش", "each", "ambient", 50, 100, 250, 25, "bag"},
	{"PKG-LBL-PRP", "packaging", "برچسب آماده‌سازی", "pack", "ambient", 3, 6, 15, 1, "label"},

	// Disposables
	{"DSP-GLV-NTM", "disposables", "دستکش نیتریل سایز متوسط", "pack", "ambient", 10, 20, 60, 5, "gloves"},
	{"DSP-GLV-NTL", "disposables", "دستکش نیتریل سایز بزرگ", "pack", "ambient", 10, 20, 60, 5, "gloves"},
	{"DSP-APR-DSP", "disposables", "پیش‌بند یک‌بارمصرف", "pack", "ambient", 4, 8, 20, 2, "apron"},
	{"DSP-HNT-NET", "disposables", "تور موی", "pack", "ambient", 4, 8, 20, 2, "cap"},
	{"DSP-FLT-PAP", "disposables", "کاغذ فیلتر سرخ‌کن", "pack", "ambient", 6, 12, 30, 3, "paper"},
	{"DSP-TWL-KIT", "disposables", "حوله کاغذی آشپزخانه", "each", "ambient", 20, 40, 100, 12, "roll"},
	{"DSP-BIN-100", "disposables", "کیسه زباله ۱۰۰ لیتری", "pack", "ambient", 6, 12, 30, 3, "trash"},

	// Cleaning chemicals
	{"CLN-DSH-LIQ", "cleaning_chemicals", "مایع ظرفشویی", "l", "ambient", 10, 20, 50, 4, "bottle"},
	{"CLN-DSH-MCH", "cleaning_chemicals", "پودر ماشین ظرفشویی", "kg", "ambient", 8, 15, 40, 3, "soap"},
	{"CLN-SAN-QAC", "cleaning_chemicals", "ضدعفونی‌کننده سطوح", "l", "ambient", 8, 15, 40, 3, "bottle"},
	{"CLN-DEG-ALK", "cleaning_chemicals", "چربی‌بر قوی", "l", "ambient", 8, 15, 40, 3, "bottle"},
	{"CLN-FRY-DGR", "cleaning_chemicals", "پاک‌کننده سرخ‌کن", "kg", "ambient", 5, 10, 25, 2, "bottle"},
	{"CLN-FLR-CLN", "cleaning_chemicals", "مایع کف‌شویی", "l", "ambient", 10, 20, 50, 4, "bottle"},
	{"CLN-GLS-CLN", "cleaning_chemicals", "شیشه‌پاک‌کن", "l", "ambient", 4, 8, 20, 1.5, "bottle"},
	{"CLN-HND-SOP", "cleaning_chemicals", "مایع دست", "l", "ambient", 10, 20, 50, 5, "soap"},
	{"CLN-BLC-SOD", "cleaning_chemicals", "سفیدکننده", "l", "ambient", 8, 16, 40, 3, "bottle"},
	{"CLN-DRN-OPN", "cleaning_chemicals", "بازکننده فاضلاب", "kg", "ambient", 3, 6, 15, 0.5, "bottle"},
	{"CLN-SCR-PAD", "cleaning_chemicals", "اسکاچ", "pack", "ambient", 4, 8, 20, 2, "sponge"},
	{"CLN-MFB-CLT", "cleaning_chemicals", "پارچه میکروفیبر", "pack", "ambient", 2, 4, 10, 1, "sponge"},

	// Smallwares
	{"SML-TNG-SS", "smallwares", "انبر استیل", "each", "ambient", 6, 12, 30, 1, "cutlery"},
	{"SML-SPT-SLT", "smallwares", "کفگیر سوراخ‌دار", "each", "ambient", 4, 8, 20, 0.5, "pan"},
	{"SML-LDL-SS", "smallwares", "ملاقه استیل", "each", "ambient", 4, 8, 20, 0.5, "spoon"},
	{"SML-CBD-POL", "smallwares", "تخته برش پلاستیکی", "each", "ambient", 6, 12, 30, 0.5, "knife"},
	{"SML-KNF-CHF", "smallwares", "چاقو سرآشپز", "each", "ambient", 4, 8, 20, 0.3, "knife"},
	{"SML-KNF-PRG", "smallwares", "چاقو میوه‌خوری", "each", "ambient", 4, 8, 20, 0.3, "knife"},
	{"SML-THM-DIG", "smallwares", "دماسنج دیجیتال", "each", "ambient", 4, 8, 15, 0.1, "thermometer"},
	{"SML-SCL-DIG", "smallwares", "ترازوی دیجیتال", "each", "ambient", 2, 4, 6, 0.05, "scale"},
	{"SML-PAN-GN1", "smallwares", "ظرف استیل گاسترونورم ۱/۱", "each", "ambient", 8, 16, 40, 1, "dish"},
	{"SML-PAN-GN2", "smallwares", "ظرف استیل گاسترونورم ۱/۲", "each", "ambient", 8, 16, 40, 1, "dish"},
	{"SML-FRY-BSK", "smallwares", "سبد سرخ‌کن", "each", "ambient", 6, 12, 30, 0.5, "basket"},
	{"SML-SCP-POR", "smallwares", "پیمانه پرس", "each", "ambient", 6, 12, 30, 0.5, "spoon"},
	{"SML-BTL-SQZ", "smallwares", "بطری سس‌پاش", "each", "ambient", 20, 40, 100, 6, "bottle"},

	// Equipment spares
	{"EQP-FLT-HOD", "equipment", "فیلتر هود", "each", "ambient", 2, 4, 8, 0.05, "tool"},
	{"EQP-BLB-LED", "equipment", "لامپ فریزر", "each", "ambient", 2, 4, 8, 0.05, "bulb"},
	{"EQP-GSK-DOR", "equipment", "لاستیک درب سردخانه", "each", "ambient", 1, 2, 4, 0.02, "tool"},
	{"EQP-GAS-REG", "equipment", "رگلاتور گاز", "each", "ambient", 1, 2, 4, 0.02, "gas"},
	{"EQP-GAS-HSE", "equipment", "شلنگ گاز", "each", "ambient", 2, 4, 6, 0.05, "gas"},

	// Uniforms
	{"UNI-JKT-CHF", "uniforms", "کت سرآشپزی", "each", "ambient", 10, 20, 40, 0.3, "apron"},
	{"UNI-APR-CTN", "uniforms", "پیش‌بند پارچه‌ای", "each", "ambient", 10, 20, 40, 0.4, "apron"},
	{"UNI-CAP-CHF", "uniforms", "کلاه سرآشپزی", "each", "ambient", 6, 12, 25, 0.2, "cap"},
	{"UNI-TEE-STF", "uniforms", "تی‌شرت پرسنل", "each", "ambient", 10, 20, 40, 0.3, "shirt"},
	{"UNI-SHO-SAF", "uniforms", "کفش ایمنی", "each", "ambient", 2, 4, 8, 0.05, "shoe"},

	// Office
	{"OFF-PAP-A4", "office", "کاغذ کپی", "pack", "ambient", 3, 6, 15, 0.5, "paper"},
	{"OFF-RCP-THM", "office", "رول کاغذ حرارتی پوز ۸۰ میلی‌متری", "each", "ambient", 30, 60, 150, 12, "roll"},
	{"OFF-PEN-BLU", "office", "خودکار آبی", "pack", "ambient", 2, 4, 10, 0.3, "pen"},
	{"OFF-LBL-THM", "office", "رول برچسب حرارتی", "each", "ambient", 10, 20, 40, 3, "label"},
	{"OTH-BAT-AAA", "other", "باتری قلمی", "pack", "ambient", 2, 4, 10, 0.2, "battery"},
}

// demoColors gives each category its card colour, so the catalog does not need
// a colour per row.
var demoColors = map[string]string{
	"protein":            "rose",
	"seafood":            "blue",
	"dairy_eggs":         "sand",
	"produce":            "sage",
	"bakery":             "gold",
	"dry_goods":          "sand",
	"oils_fats":          "gold",
	"sauces_condiments":  "clay",
	"spices":             "clay",
	"beverages":          "blue",
	"packaging":          "sand",
	"disposables":        "sand",
	"cleaning_chemicals": "blue",
	"smallwares":         "sage",
	"equipment":          "gold",
	"uniforms":           "sage",
	"office":             "sand",
	"other":              "sand",
}
