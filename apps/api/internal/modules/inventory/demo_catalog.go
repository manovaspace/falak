package inventory

// demoItem is one catalog row of the development seed. Fields in order: SKU,
// category slug, Persian name, English name, unit (kg, l, each, pack), storage
// requirement (ambient, fridge, icebox), min/warn/target thresholds, daily kitchen
// use at the main restaurant, and the logo slug from apps/web/public/items
// (empty when no logo fits).
type demoItem struct {
	sku, category, nameFA, nameEN, unit, storage string
	min, warn, target, daily                     float64
	logo                                         string
}

// demoCatalog models the stock of a large multi-site restaurant (Fryto): fried
// chicken and fries, grill and burgers, Persian sides, bakery, dry store, bars
// and the packaging, cleaning and office supplies that keep the kitchen open.
// The first five rows are the SKUs an earlier seed inserted; they keep their
// names and thresholds so re-running the seed does not change them.
var demoCatalog = []demoItem{
	// Protein
	{"RAW-CHK-01", "protein", "فیله مرغ مرینیت شده", "Marinated Chicken Breast", "kg", "fridge", 10, 20, 50, 6, "chicken"},
	{"PRO-CHK-WHL", "protein", "مرغ کامل", "Whole Chicken", "kg", "fridge", 15, 30, 80, 9, "chicken"},
	{"PRO-CHK-THG", "protein", "ران مرغ بدون استخوان", "Boneless Chicken Thigh", "kg", "fridge", 20, 40, 120, 12, "chicken"},
	{"PRO-CHK-WNG", "protein", "بال مرغ", "Chicken Wings", "kg", "fridge", 15, 30, 90, 10, "chicken"},
	{"PRO-CHK-DRM", "protein", "ساق مرغ", "Chicken Drumsticks", "kg", "fridge", 12, 25, 60, 5, "chicken"},
	{"PRO-CHK-MIN", "protein", "مرغ چرخ‌کرده", "Ground Chicken", "kg", "fridge", 8, 15, 30, 4, "chicken"},
	{"PRO-CHK-LIV", "protein", "جگر مرغ", "Chicken Liver", "kg", "fridge", 3, 6, 12, 1, "chicken"},
	{"PRO-CHK-TND", "protein", "تندر مرغ", "Chicken Tenders", "kg", "icebox", 15, 30, 90, 10, "chicken"},
	{"PRO-NUG-CHK", "protein", "ناگت مرغ", "Chicken Nuggets", "kg", "icebox", 15, 30, 90, 9, "chicken"},
	{"PRO-SCH-CHK", "protein", "شنیتسل مرغ", "Chicken Schnitzel", "kg", "icebox", 10, 20, 50, 5, "chicken"},
	{"PRO-BEF-GRD", "protein", "گوشت چرخ‌کرده گوساله ۸۰/۲۰", "Ground Beef 80/20", "kg", "fridge", 15, 30, 80, 8, "beef"},
	{"PRO-BEF-STK", "protein", "استیک گوساله", "Beef Striploin", "kg", "fridge", 10, 20, 40, 3, "beef"},
	{"PRO-BEF-PST", "protein", "پاستیرمی گوساله", "Beef Pastrami", "kg", "fridge", 5, 10, 25, 3, "beef"},
	{"PRO-BEF-BCN", "protein", "بیکن گوساله", "Beef Bacon", "kg", "fridge", 4, 8, 20, 2, "bacon"},
	{"PRO-LMB-SHD", "protein", "شانه گوسفند", "Lamb Shoulder", "kg", "icebox", 10, 20, 50, 4, "meat"},
	{"PRO-LMB-GRD", "protein", "گوشت چرخ‌کرده گوسفندی", "Ground Lamb", "kg", "icebox", 8, 15, 30, 3, "beef"},
	{"PRO-SAU-BEF", "protein", "سوسیس گوساله", "Beef Sausage", "kg", "icebox", 6, 12, 30, 3, "sausage"},
	{"PRO-SAU-CHK", "protein", "سوسیس مرغ", "Chicken Sausage", "kg", "icebox", 6, 12, 25, 3, "chicken"},

	// Seafood
	{"SEA-SHR-JMB", "seafood", "میگو جامبو", "Jumbo Shrimp", "kg", "icebox", 5, 10, 25, 2, "shrimp"},
	{"SEA-FSH-TIL", "seafood", "فیله ماهی تیلاپیا", "Tilapia Fillet", "kg", "icebox", 6, 12, 30, 3, "fish"},
	{"SEA-FSH-SAL", "seafood", "فیله ماهی سالمون", "Salmon Fillet", "kg", "icebox", 4, 8, 15, 1.5, "fish"},
	{"SEA-SQD-RNG", "seafood", "حلقه کالاماری", "Calamari Rings", "kg", "icebox", 4, 8, 20, 2, "squid"},
	{"SEA-TUN-CAN", "seafood", "تن ماهی در روغن", "Tuna in Oil", "each", "ambient", 24, 48, 120, 10, "fish"},

	// Dairy & eggs
	{"DAI-EGG-30", "dairy_eggs", "تخم‌مرغ (بسته ۳۰ عددی)", "Eggs, tray of 30", "pack", "fridge", 10, 20, 60, 6, "egg"},
	{"DAI-MLK-FUL", "dairy_eggs", "شیر پرچرب", "Full-fat Milk", "l", "fridge", 40, 80, 200, 25, "milk"},
	{"DAI-CRM-HVY", "dairy_eggs", "خامه پرچرب", "Heavy Cream", "l", "fridge", 8, 15, 40, 4, "milk"},
	{"DAI-BTR-UNS", "dairy_eggs", "کره بدون نمک", "Unsalted Butter", "kg", "fridge", 8, 15, 40, 3, "butter"},
	{"DAI-CHS-CHD", "dairy_eggs", "پنیر چدار", "Cheddar Block", "kg", "fridge", 10, 20, 50, 4, "cheese"},
	{"DAI-CHS-MOZ", "dairy_eggs", "پنیر موزارلا رنده‌شده", "Shredded Mozzarella", "kg", "fridge", 15, 30, 80, 9, "cheese"},
	{"DAI-CHS-FET", "dairy_eggs", "پنیر فتا", "Feta Cheese", "kg", "fridge", 6, 12, 30, 3, "cheese"},
	{"DAI-CHS-LGH", "dairy_eggs", "پنیر لیقوان", "Lighvan Cheese", "kg", "fridge", 3, 6, 15, 1, "cheese"},
	{"DAI-YOG-PLN", "dairy_eggs", "ماست پرچرب", "Full-fat Plain Yogurt", "kg", "fridge", 15, 30, 80, 8, "yogurt"},
	{"DAI-CRM-SOR", "dairy_eggs", "خامه ترش", "Sour Cream", "kg", "fridge", 4, 8, 20, 2, "milk"},
	{"DAI-ICE-VAN", "dairy_eggs", "بستنی وانیلی", "Vanilla Ice Cream", "l", "icebox", 5, 10, 25, 2, "ice"},

	// Produce
	{"PRD-POT-01", "produce", "سیب‌زمینی تازه بلژیکی", "Belgian Fresh Potatoes", "kg", "ambient", 20, 40, 100, 15, "potato"},
	{"PRD-POT-RUS", "produce", "سیب‌زمینی راسته فرای", "Russet Potatoes (fry grade)", "kg", "ambient", 200, 400, 1000, 120, "potato"},
	{"PRD-POT-SWT", "produce", "سیب‌زمینی شیرین", "Sweet Potatoes", "kg", "ambient", 30, 60, 150, 15, "sweet-potato"},
	{"PRD-FRY-CRN", "produce", "سیب‌زمینی سرخ‌کردنی منجمد (کراینکل)", "Frozen Crinkle Fries", "kg", "icebox", 150, 300, 800, 90, "fries"},
	{"PRD-FRY-WDG", "produce", "ویج سیب‌زمینی منجمد", "Frozen Potato Wedges", "kg", "icebox", 60, 120, 300, 30, "fries"},
	{"PRD-FRY-SWT", "produce", "فری سیب‌زمینی شیرین منجمد", "Frozen Sweet Potato Fries", "kg", "icebox", 30, 60, 150, 14, "fries"},
	{"PRD-ONI-YLW", "produce", "پیاز زرد", "Yellow Onions", "kg", "ambient", 60, 120, 300, 35, "onion"},
	{"PRD-ONI-RED", "produce", "پیاز قرمز", "Red Onions", "kg", "ambient", 15, 30, 60, 6, "onion"},
	{"PRD-TOM-RIP", "produce", "گوجه‌فرنگی", "Tomatoes", "kg", "fridge", 20, 40, 100, 20, "tomato"},
	{"PRD-CUC-PER", "produce", "خیار", "Cucumbers", "kg", "fridge", 10, 20, 50, 8, "pickle"},
	{"PRD-LET-ICE", "produce", "کاهو یخی", "Iceberg Lettuce", "each", "fridge", 20, 40, 80, 14, "lettuce"},
	{"PRD-CAB-GRN", "produce", "کلم سبز", "Green Cabbage", "kg", "fridge", 15, 30, 60, 8, "lettuce"},
	{"PRD-LEM-FRS", "produce", "لیمو ترش", "Lemons", "kg", "fridge", 8, 15, 40, 6, "lemon"},
	{"PRD-JAL-FRS", "produce", "فلفل جالاپنو", "Fresh Jalapeños", "kg", "fridge", 3, 6, 15, 1.5, "chili"},
	{"PRD-HRB-PAR", "produce", "جعفری", "Fresh Parsley", "kg", "fridge", 2, 4, 10, 1.5, "herb"},
	{"PRD-HRB-CIL", "produce", "گشنیز", "Fresh Cilantro", "kg", "fridge", 2, 4, 10, 1.5, "herb"},
	{"PRD-HRB-MNT", "produce", "نعنا تازه", "Fresh Mint", "kg", "fridge", 1, 2, 6, 0.8, "herb"},
	{"PRD-GRC-BLB", "produce", "سیر", "Garlic Bulbs", "kg", "ambient", 10, 20, 40, 4, "garlic"},
	{"PRD-MSH-BTN", "produce", "قارچ دکمه‌ای", "Button Mushrooms", "kg", "fridge", 8, 15, 40, 5, "mushroom"},
	{"PRD-PEP-BEL", "produce", "فلفل دلمه‌ای", "Bell Peppers", "kg", "fridge", 6, 12, 30, 4, "bell-pepper"},
	{"PRD-APL-GRN", "produce", "سیب سبز", "Green Apples", "kg", "fridge", 10, 20, 50, 4, "apple"},
	{"PRD-ORG-FRS", "produce", "پرتقال", "Oranges", "kg", "fridge", 20, 40, 100, 12, "orange"},
	{"PRD-BAN-FRS", "produce", "موز", "Bananas", "kg", "ambient", 10, 20, 40, 5, "banana"},
	{"PRD-CRN-SWT", "produce", "ذرت شیرین منجمد", "Frozen Sweet Corn", "kg", "icebox", 6, 12, 30, 3, "corn"},
	{"PRD-PKL-CUC", "produce", "خیار شور", "Dill Pickle Spears", "kg", "ambient", 10, 20, 60, 6, "pickle"},

	// Bakery
	{"BAK-BUN-BRI", "bakery", "نان همبرگر بریوش", "Brioche Burger Bun", "each", "ambient", 150, 300, 800, 90, "burger"},
	{"BAK-BUN-SUB", "bakery", "نان ساندویچی", "Sub Roll", "each", "ambient", 80, 160, 400, 45, "bread"},
	{"BAK-LAV-PCK", "bakery", "نان لواش", "Lavash Bread", "pack", "ambient", 20, 40, 100, 12, "bread"},
	{"BAK-BRB-EAC", "bakery", "نان بربری", "Barbari Bread", "each", "ambient", 60, 120, 300, 35, "bread"},
	{"BAK-TRT-FLR", "bakery", "تورتیلا", "Flour Tortilla", "pack", "ambient", 15, 30, 80, 8, "flatbread"},

	// Dry goods
	{"DRY-FLR-ALL", "dry_goods", "آرد سفید", "All-purpose Flour", "kg", "ambient", 50, 100, 300, 30, "flour"},
	{"DRY-FLR-RCE", "dry_goods", "آرد برنج", "Rice Flour", "kg", "ambient", 20, 40, 100, 10, "flour"},
	{"DRY-STR-CRN", "dry_goods", "نشاسته ذرت", "Corn Starch", "kg", "ambient", 15, 30, 80, 7, "flour"},
	{"DRY-CRM-PNK", "dry_goods", "پودر نان سوخاری پانکو", "Panko Breadcrumbs", "kg", "ambient", 25, 50, 120, 12, "bread"},
	{"DRY-RIC-TAR", "dry_goods", "برنج طارم هاشمی", "Hashemi Rice", "kg", "ambient", 200, 400, 1000, 80, "rice"},
	{"DRY-RIC-BAS", "dry_goods", "برنج باسماتی", "Basmati Rice", "kg", "ambient", 50, 100, 250, 20, "rice"},
	{"DRY-CHK-PEA", "dry_goods", "نخود", "Chickpeas", "kg", "ambient", 15, 30, 60, 4, "beans"},
	{"DRY-LEN-RED", "dry_goods", "عدس قرمز", "Red Lentils", "kg", "ambient", 15, 30, 60, 4, "beans"},
	{"DRY-BEN-RED", "dry_goods", "لوبیا قرمز", "Red Kidney Beans", "kg", "ambient", 10, 20, 40, 3, "beans"},
	{"DRY-SUG-WHT", "dry_goods", "شکر سفید", "White Sugar", "kg", "ambient", 40, 80, 200, 15, "sugar"},
	{"DRY-SLT-FIN", "dry_goods", "نمک تصفیه", "Refined Salt", "kg", "ambient", 15, 30, 60, 4, "salt"},
	{"DRY-HNY-NAT", "dry_goods", "عسل طبیعی", "Natural Honey", "kg", "ambient", 3, 6, 15, 1, "honey"},
	{"DRY-SES-HUL", "dry_goods", "کنجد", "Sesame Seeds", "kg", "ambient", 3, 6, 15, 1, "sesame"},
	{"DRY-PST-KRN", "dry_goods", "مغز پسته", "Pistachio Kernels", "kg", "ambient", 3, 6, 15, 0.8, "nuts"},
	{"DRY-WAL-HLF", "dry_goods", "گردو", "Walnut Halves", "kg", "ambient", 2, 4, 10, 0.6, "nuts"},
	{"DRY-BKG-PWD", "dry_goods", "بیکینگ پودر", "Baking Powder", "kg", "ambient", 2, 4, 10, 0.5, "flour"},
	{"DRY-YST-INS", "dry_goods", "مخمر خشک فوری", "Instant Dry Yeast", "kg", "ambient", 1, 2, 6, 0.4, "bread"},
	{"DRY-NDL-SPG", "dry_goods", "اسپاگتی", "Spaghetti", "kg", "ambient", 15, 30, 80, 6, "pasta"},

	// Oils & fats
	{"OIL-SUN-FRY", "oils_fats", "روغن سرخ‌کردنی آفتابگردان", "Sunflower Frying Oil", "l", "ambient", 150, 300, 800, 90, "oil"},
	{"OIL-CAN-CNL", "oils_fats", "روغن کانولا", "Canola Oil", "l", "ambient", 30, 60, 150, 10, "oil"},
	{"OIL-OLV-EXV", "oils_fats", "روغن زیتون فرا بکر", "Extra Virgin Olive Oil", "l", "ambient", 15, 30, 60, 3, "oil"},
	{"OIL-SHR-VEG", "oils_fats", "روغن جامد", "Vegetable Shortening", "kg", "ambient", 20, 40, 100, 6, "oil"},
	{"OIL-GHE-BTR", "oils_fats", "روغن کره (گی)", "Clarified Butter (Ghee)", "kg", "ambient", 5, 10, 25, 2, "butter"},

	// Sauces & condiments
	{"SAU-FRY-01", "sauces_condiments", "سس مخصوص فرایتو", "Special Fryto Sauce", "kg", "fridge", 4, 8, 20, 3, "sauce"},
	{"SAU-MAY-HVY", "sauces_condiments", "مایونز", "Mayonnaise", "kg", "fridge", 25, 50, 120, 12, "sauce"},
	{"SAU-KCP-TMT", "sauces_condiments", "سس کچاپ", "Tomato Ketchup", "kg", "ambient", 25, 50, 120, 10, "sauce"},
	{"SAU-MST-DJN", "sauces_condiments", "خردل دیژون", "Dijon Mustard", "kg", "fridge", 3, 6, 15, 1, "sauce"},
	{"SAU-BBQ-SMK", "sauces_condiments", "سس باربیکیو دودی", "Smoky BBQ Sauce", "kg", "ambient", 15, 30, 70, 6, "sauce"},
	{"SAU-GRL-SIR", "sauces_condiments", "سس سیر", "Garlic Sauce", "kg", "fridge", 8, 15, 40, 6, "garlic"},
	{"SAU-HOT-CHL", "sauces_condiments", "سس تند", "Hot Chili Sauce", "kg", "fridge", 4, 8, 20, 2, "chili"},
	{"SAU-SWT-CHL", "sauces_condiments", "سس چیلی شیرین", "Sweet Chili Sauce", "kg", "ambient", 5, 10, 25, 2, "sauce"},
	{"SAU-TAM-PST", "sauces_condiments", "رب تمر هندی", "Tamarind Paste", "kg", "ambient", 3, 6, 15, 0.8, "sauce"},
	{"SAU-POM-MOL", "sauces_condiments", "رب انار", "Pomegranate Molasses", "kg", "ambient", 4, 8, 20, 1, "sauce"},
	{"SAU-SOY-LGT", "sauces_condiments", "سس سویا", "Light Soy Sauce", "l", "ambient", 5, 10, 25, 1.5, "sauce"},
	{"SAU-WOR-SHR", "sauces_condiments", "سس ورچسترشایر", "Worcestershire Sauce", "l", "ambient", 2, 4, 10, 0.5, "sauce"},
	{"SAU-RNC-DRS", "sauces_condiments", "سس رنچ", "Ranch Dressing", "kg", "fridge", 8, 15, 40, 4, "sauce"},
	{"SAU-CSR-DRS", "sauces_condiments", "سس سزار", "Caesar Dressing", "kg", "fridge", 6, 12, 30, 3, "sauce"},
	{"SAU-TOM-PST", "sauces_condiments", "رب گوجه‌فرنگی", "Tomato Paste", "kg", "ambient", 20, 40, 100, 8, "tomato"},
	{"SAU-VIN-WHT", "sauces_condiments", "سرکه سفید", "White Vinegar", "l", "ambient", 10, 20, 50, 4, "bottle"},

	// Spices
	{"SPC-PEP-BLK", "spices", "فلفل سیاه پودری", "Ground Black Pepper", "kg", "ambient", 1, 2, 5, 0.2, "spice"},
	{"SPC-SUM-GRD", "spices", "سماق", "Ground Sumac", "kg", "ambient", 2, 4, 10, 0.6, "spice"},
	{"SPC-TRM-GRD", "spices", "زردچوبه", "Ground Turmeric", "kg", "ambient", 1, 2, 6, 0.3, "spice"},
	{"SPC-CUM-GRD", "spices", "زیره سبز پودری", "Ground Cumin", "kg", "ambient", 1, 2, 5, 0.3, "spice"},
	{"SPC-PAP-SMK", "spices", "پاپریکا دودی", "Smoked Paprika", "kg", "ambient", 1, 2, 5, 0.3, "spice"},
	{"SPC-CAY-GRD", "spices", "فلفل کایین", "Cayenne Pepper", "kg", "ambient", 1, 2, 4, 0.2, "chili"},
	{"SPC-CHL-FLK", "spices", "فلفل قرمز پولکی", "Chili Flakes", "kg", "ambient", 1, 2, 4, 0.2, "chili"},
	{"SPC-GRC-PWD", "spices", "پودر سیر", "Garlic Powder", "kg", "ambient", 2, 4, 10, 0.6, "garlic"},
	{"SPC-ONI-PWD", "spices", "پودر پیاز", "Onion Powder", "kg", "ambient", 2, 4, 10, 0.5, "onion"},
	{"SPC-OREG-DRY", "spices", "اورگانو خشک", "Dried Oregano", "kg", "ambient", 1, 2, 4, 0.2, "spice"},
	{"SPC-LIM-DRY", "spices", "لیمو عمانی", "Dried Lime", "kg", "ambient", 1, 2, 4, 0.2, "lemon"},
	{"SPC-CRD-GRN", "spices", "هل سبز", "Green Cardamom", "kg", "ambient", 0.5, 1, 2, 0.1, "spice"},
	{"SPC-SAF-THR", "spices", "زعفران سرگل", "Saffron Threads", "kg", "ambient", 0.2, 0.4, 1, 0.02, "spice"},
	{"SPC-CIN-GRD", "spices", "دارچین پودری", "Ground Cinnamon", "kg", "ambient", 0.5, 1, 3, 0.1, "spice"},
	{"SPC-KEB-MIX", "spices", "ادویه کباب", "Kebab Spice Mix", "kg", "ambient", 2, 4, 10, 0.6, "spice"},
	{"SPC-FRY-SIG", "spices", "ادویه اختصاصی فرایتو", "Fryto Signature Spice Blend", "kg", "ambient", 10, 20, 60, 5, "spice"},

	// Beverages
	{"BEV-COL-01", "beverages", "نوشابه قوطی کوکاکولا", "Coca-Cola Can", "pack", "ambient", 15, 30, 60, 12, "soda"},
	{"BEV-SDA-LMN", "beverages", "نوشابه لیمویی قوطی", "Lemon-Lime Soda Can", "pack", "ambient", 10, 20, 60, 8, "soda"},
	{"BEV-SDA-ORG", "beverages", "نوشابه پرتقالی قوطی", "Orange Soda Can", "pack", "ambient", 6, 12, 40, 4, "soda"},
	{"BEV-ENR-CAN", "beverages", "نوشیدنی انرژی‌زا", "Energy Drink Can", "pack", "ambient", 4, 8, 24, 2, "soda"},
	{"BEV-DOO-BTL", "beverages", "دوغ ۱ لیتری", "Doogh 1 L Bottle", "each", "fridge", 40, 80, 200, 25, "milk"},
	{"BEV-WAT-500", "beverages", "آب معدنی ۵۰۰ میلی‌لیتری", "Still Water 500 ml", "pack", "ambient", 30, 60, 200, 35, "water"},
	{"BEV-WAT-SPK", "beverages", "آب گازدار ۳۳۰ میلی‌لیتری", "Sparkling Water 330 ml", "pack", "ambient", 6, 12, 40, 4, "water"},
	{"BEV-JCE-ORG", "beverages", "آب پرتقال ۱ لیتری", "Orange Juice 1 L", "l", "fridge", 10, 20, 50, 6, "juice"},
	{"BEV-JCE-APL", "beverages", "آب سیب ۱ لیتری", "Apple Juice 1 L", "l", "fridge", 6, 12, 30, 3, "juice"},
	{"BEV-SYR-LMN", "beverages", "شربت لیموناد", "Lemonade Syrup", "l", "ambient", 8, 16, 40, 3, "lemon"},
	{"BEV-SYR-ROS", "beverages", "شربت گل‌محمدی", "Rose Syrup", "l", "ambient", 3, 6, 15, 1, "sauce"},
	{"BEV-MLK-OAT", "beverages", "شیر جو ۱ لیتری", "Oat Milk 1 L", "l", "ambient", 10, 20, 50, 4, "milk"},
	{"BEV-COF-ARB", "beverages", "دانه قهوه عربیکا", "Arabica Coffee Beans", "kg", "ambient", 5, 10, 25, 1.5, "coffee"},
	{"BEV-TEA-BLK", "beverages", "چای سیاه", "Black Tea", "kg", "ambient", 3, 6, 15, 0.8, "tea"},

	// Packaging
	{"PKG-BOX-L", "packaging", "جعبه سیب‌زمینی بزرگ", "Large Fry Box", "each", "ambient", 100, 200, 500, 80, "fry-box"},
	{"PKG-BOX-M", "packaging", "جعبه سیب‌زمینی متوسط", "Medium Fry Box", "each", "ambient", 100, 200, 500, 70, "fry-box"},
	{"PKG-BOX-S", "packaging", "جعبه سیب‌زمینی کوچک", "Small Fry Box", "each", "ambient", 100, 200, 500, 60, "fry-box"},
	{"PKG-BUR-CLM", "packaging", "جعبه همبرگر", "Burger Clamshell", "each", "ambient", 80, 160, 400, 50, "burger"},
	{"PKG-BOX-CHK", "packaging", "جعبه مرغ سرخ‌شده ۶ تکه", "Chicken Bucket Box", "each", "ambient", 60, 120, 300, 40, "chicken"},
	{"PKG-BAG-PAP", "packaging", "کیسه کاغذی", "Paper Bag", "each", "ambient", 100, 200, 500, 60, "bag"},
	{"PKG-CUP-DRK", "packaging", "لیوان نوشیدنی ۵۰۰ میلی‌لیتری", "Drink Cup 500 ml", "each", "ambient", 150, 300, 800, 110, "soda"},
	{"PKG-LID-DRK", "packaging", "درب لیوان", "Drink Lid", "each", "ambient", 150, 300, 800, 110, "soda"},
	{"PKG-TRY-CRD", "packaging", "سینی کارتنی", "Cardboard Tray", "each", "ambient", 80, 160, 400, 50, "box"},
	{"PKG-CUP-SAU", "packaging", "ظرف سس ۳۰ میلی‌لیتری", "Sauce Cup 30 ml", "each", "ambient", 200, 400, 1000, 150, "sauce"},
	{"PKG-FOL-ROL", "packaging", "فویل آلومینیومی", "Aluminium Foil Roll", "each", "ambient", 6, 12, 30, 1, "roll"},
	{"PKG-PAP-GRS", "packaging", "کاغذ روغنی", "Greaseproof Paper", "pack", "ambient", 6, 12, 30, 2, "paper"},
	{"PKG-STR-PAP", "packaging", "نی کاغذی", "Paper Straws", "pack", "ambient", 6, 12, 30, 2, "soda"},
	{"PKG-CTL-SET", "packaging", "ست قاشق و چنگال یک‌بارمصرف", "Disposable Cutlery Set", "pack", "ambient", 10, 20, 60, 6, "cutlery"},
	{"PKG-NAP-PAP", "packaging", "دستمال کاغذی", "Paper Napkins", "pack", "ambient", 15, 30, 80, 10, "roll"},
	{"PKG-BAG-DLV", "packaging", "کیسه تحویل سفارش", "Delivery Bag", "each", "ambient", 50, 100, 250, 25, "bag"},
	{"PKG-LBL-PRP", "packaging", "برچسب آماده‌سازی", "Prep Labels", "pack", "ambient", 3, 6, 15, 1, "label"},

	// Disposables
	{"DSP-GLV-NTM", "disposables", "دستکش نیتریل (M)", "Nitrile Gloves (M)", "pack", "ambient", 10, 20, 60, 5, "gloves"},
	{"DSP-GLV-NTL", "disposables", "دستکش نیتریل (L)", "Nitrile Gloves (L)", "pack", "ambient", 10, 20, 60, 5, "gloves"},
	{"DSP-APR-DSP", "disposables", "پیش‌بند یک‌بارمصرف", "Disposable Apron", "pack", "ambient", 4, 8, 20, 2, "apron"},
	{"DSP-HNT-NET", "disposables", "تور موی", "Hair Nets", "pack", "ambient", 4, 8, 20, 2, "cap"},
	{"DSP-FLT-PAP", "disposables", "کاغذ فیلتر سرخ‌کن", "Fryer Filter Paper", "pack", "ambient", 6, 12, 30, 3, "paper"},
	{"DSP-TWL-KIT", "disposables", "حوله کاغذی آشپزخانه", "Kitchen Paper Towel", "each", "ambient", 20, 40, 100, 12, "roll"},
	{"DSP-BIN-100", "disposables", "کیسه زباله ۱۰۰ لیتری", "Trash Bags 100 L", "pack", "ambient", 6, 12, 30, 3, "trash"},

	// Cleaning chemicals
	{"CLN-DSH-LIQ", "cleaning_chemicals", "مایع ظرفشویی", "Dish Liquid", "l", "ambient", 10, 20, 50, 4, "bottle"},
	{"CLN-DSH-MCH", "cleaning_chemicals", "پودر ماشین ظرفشویی", "Dishwasher Detergent", "kg", "ambient", 8, 15, 40, 3, "soap"},
	{"CLN-SAN-QAC", "cleaning_chemicals", "ضدعفونی‌کننده سطوح", "Quat Surface Sanitizer", "l", "ambient", 8, 15, 40, 3, "bottle"},
	{"CLN-DEG-ALK", "cleaning_chemicals", "چربی‌بر قوی", "Alkaline Degreaser", "l", "ambient", 8, 15, 40, 3, "bottle"},
	{"CLN-FRY-DGR", "cleaning_chemicals", "پاک‌کننده سرخ‌کن", "Fryer Cleaner", "kg", "ambient", 5, 10, 25, 2, "bottle"},
	{"CLN-FLR-CLN", "cleaning_chemicals", "مایع کف‌شویی", "Floor Cleaner", "l", "ambient", 10, 20, 50, 4, "bottle"},
	{"CLN-GLS-CLN", "cleaning_chemicals", "شیشه‌پاک‌کن", "Glass Cleaner", "l", "ambient", 4, 8, 20, 1.5, "bottle"},
	{"CLN-HND-SOP", "cleaning_chemicals", "مایع دست", "Hand Soap", "l", "ambient", 10, 20, 50, 5, "soap"},
	{"CLN-BLC-SOD", "cleaning_chemicals", "سفیدکننده", "Bleach", "l", "ambient", 8, 16, 40, 3, "bottle"},
	{"CLN-DRN-OPN", "cleaning_chemicals", "بازکننده فاضلاب", "Drain Opener", "kg", "ambient", 3, 6, 15, 0.5, "bottle"},
	{"CLN-SCR-PAD", "cleaning_chemicals", "اسکاچ", "Scouring Pads", "pack", "ambient", 4, 8, 20, 2, "sponge"},
	{"CLN-MFB-CLT", "cleaning_chemicals", "پارچه میکروفیبر", "Microfiber Cloths", "pack", "ambient", 2, 4, 10, 1, "sponge"},

	// Smallwares
	{"SML-TNG-SS", "smallwares", "انبر استیل", "Stainless Steel Tongs", "each", "ambient", 6, 12, 30, 1, "cutlery"},
	{"SML-SPT-SLT", "smallwares", "کفگیر سوراخ‌دار", "Slotted Spatula", "each", "ambient", 4, 8, 20, 0.5, "pan"},
	{"SML-LDL-SS", "smallwares", "ملاقه استیل", "Steel Ladle", "each", "ambient", 4, 8, 20, 0.5, "spoon"},
	{"SML-CBD-POL", "smallwares", "تخته برش پلاستیکی", "Cutting Board", "each", "ambient", 6, 12, 30, 0.5, "knife"},
	{"SML-KNF-CHF", "smallwares", "چاقو سرآشپز", "Chef's Knife", "each", "ambient", 4, 8, 20, 0.3, "knife"},
	{"SML-KNF-PRG", "smallwares", "چاقو میوه‌خوری", "Paring Knife", "each", "ambient", 4, 8, 20, 0.3, "knife"},
	{"SML-THM-DIG", "smallwares", "دماسنج دیجیتال", "Digital Probe Thermometer", "each", "ambient", 4, 8, 15, 0.1, "thermometer"},
	{"SML-SCL-DIG", "smallwares", "ترازوی دیجیتال", "Digital Scale", "each", "ambient", 2, 4, 6, 0.05, "scale"},
	{"SML-PAN-GN1", "smallwares", "ظرف استیل GN 1/1", "Steel Hotel Pan GN 1/1", "each", "ambient", 8, 16, 40, 1, "dish"},
	{"SML-PAN-GN2", "smallwares", "ظرف استیل GN 1/2", "Steel Hotel Pan GN 1/2", "each", "ambient", 8, 16, 40, 1, "dish"},
	{"SML-FRY-BSK", "smallwares", "سبد سرخ‌کن", "Fryer Basket", "each", "ambient", 6, 12, 30, 0.5, "basket"},
	{"SML-SCP-POR", "smallwares", "پیمانه پرس", "Portion Scoop", "each", "ambient", 6, 12, 30, 0.5, "spoon"},
	{"SML-BTL-SQZ", "smallwares", "بطری سس‌پاش", "Squeeze Bottle", "each", "ambient", 20, 40, 100, 6, "bottle"},

	// Equipment spares
	{"EQP-FLT-HOD", "equipment", "فیلتر هود", "Hood Filter", "each", "ambient", 2, 4, 8, 0.05, "tool"},
	{"EQP-BLB-LED", "equipment", "لامپ فریزر", "Freezer Light Bulb", "each", "ambient", 2, 4, 8, 0.05, "bulb"},
	{"EQP-GSK-DOR", "equipment", "لاستیک درب سردخانه", "Walk-in Door Gasket", "each", "ambient", 1, 2, 4, 0.02, "tool"},
	{"EQP-GAS-REG", "equipment", "رگلاتور گاز", "Gas Regulator", "each", "ambient", 1, 2, 4, 0.02, "gas"},
	{"EQP-GAS-HSE", "equipment", "شلنگ گاز", "Gas Hose", "each", "ambient", 2, 4, 6, 0.05, "gas"},

	// Uniforms
	{"UNI-JKT-CHF", "uniforms", "کت سرآشپزی", "Chef Jacket", "each", "ambient", 10, 20, 40, 0.3, "apron"},
	{"UNI-APR-CTN", "uniforms", "پیش‌بند پارچه‌ای", "Cotton Apron", "each", "ambient", 10, 20, 40, 0.4, "apron"},
	{"UNI-CAP-CHF", "uniforms", "کلاه سرآشپزی", "Chef Cap", "each", "ambient", 6, 12, 25, 0.2, "cap"},
	{"UNI-TEE-STF", "uniforms", "تی‌شرت پرسنل", "Staff T-Shirt", "each", "ambient", 10, 20, 40, 0.3, "shirt"},
	{"UNI-SHO-SAF", "uniforms", "کفش ایمنی", "Safety Shoes", "each", "ambient", 2, 4, 8, 0.05, "shoe"},

	// Office
	{"OFF-PAP-A4", "office", "کاغذ A4", "A4 Copy Paper", "pack", "ambient", 3, 6, 15, 0.5, "paper"},
	{"OFF-RCP-THM", "office", "رول کاغذ حرارتی پوز ۸۰ میلی‌متری", "Thermal Receipt Roll 80 mm", "each", "ambient", 30, 60, 150, 12, "roll"},
	{"OFF-PEN-BLU", "office", "خودکار آبی", "Blue Ballpoint Pens", "pack", "ambient", 2, 4, 10, 0.3, "pen"},
	{"OFF-LBL-THM", "office", "رول برچسب حرارتی", "Thermal Label Roll", "each", "ambient", 10, 20, 40, 3, "label"},
	{"OTH-BAT-AAA", "other", "باتری AAA", "AAA Batteries", "pack", "ambient", 2, 4, 10, 0.2, "battery"},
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
