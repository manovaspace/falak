package expenses

import (
	"strconv"
	"time"

	"github.com/google/uuid"
)

// DemoReferenceDate is the fixed Asia/Tehran calendar day anchoring every
// relative date and rate quote in the shared Fryto fixture (no wall clock).
var DemoReferenceDate = time.Date(2026, 11, 1, 0, 0, 0, 0, demoTehranLocation)

var demoTehranLocation = time.FixedZone("Asia/Tehran", 3*3600+30*60)

// DemoSites holds the two Fryto site IDs passed by the caller from structure.
type DemoSites struct {
	QarenID  uuid.UUID
	SalmanID uuid.UUID
}

// FrytoSubject is one display-name subject written via identity.
type FrytoSubject struct {
	Subject string
	Name    string
}

// FrytoPartyRoleSpec is one role granted to a seeded party.
type FrytoPartyRoleSpec struct {
	Role  PartyRole
	Since *string
	Until *string
}

// FrytoPaymentDetailSpec is one immutable payment destination for a seeded party.
type FrytoPaymentDetailSpec struct {
	ID         uuid.UUID
	Kind       string
	Value      string
	BankCode   *string
	HolderName *string
	IsDefault  bool
}

// FrytoEngagementSpec is one site-scoped or org-scoped engagement for a party.
type FrytoEngagementSpec struct {
	SiteID   *uuid.UUID
	Type     string
	Label    *string
	Position *string
	StartsOn *string
}

// FrytoPartySpec is one seeded party (supplier, staff, owner, courier, landlord, authority).
type FrytoPartySpec struct {
	ID             uuid.UUID
	Key            string
	Kind           string
	DisplayName    string
	FirstName      *string
	LastName       *string
	NationalCode   *string
	Mobile         *string
	Description    *string
	Roles          []FrytoPartyRoleSpec
	PaymentDetails []FrytoPaymentDetailSpec
	Engagements    []FrytoEngagementSpec
}

// FrytoProviderSpec is one expense provider reference row. The provider shares
// the supplier party ID so providers and parties stay one directory entry.
type FrytoProviderSpec struct {
	ID          uuid.UUID
	Key         string
	Name        string
	Description *string
	Phone       *string
}

// FrytoRateQuoteSpec is one platform manual rate quote in rates.rate_quotes.
type FrytoRateQuoteSpec struct {
	UnitCode  string
	RateInIRR string
	QuotedAt  time.Time
	Actor     string
	Reason    string
}

// FrytoCategorySpec is one category derived from the restaurant template.
type FrytoCategorySpec struct {
	ID           uuid.UUID
	Slug         string
	ParentSlug   string
	Depth        int
	Nature       CategoryNature
	NameFA       string
	NameEN       string
	StandardCode string
	Toggles      CoreFieldToggles
	SortOrder    int
}

// FrytoMoneyAccountSpec is one typed money account across Qaren and Salman.
type FrytoMoneyAccountSpec struct {
	ID            uuid.UUID
	Key           string
	Kind          MoneyAccountKind
	Label         string
	Notes         *string
	SiteID        *uuid.UUID
	HolderPartyID *uuid.UUID
	BankCode      *string
	BankName      *string
	AccountNumber *string
	IBAN          *string
	CardNumber    *string
	IsTipBox      bool
}

// FrytoAttachmentSpec is one captioned attachment metadata row on an entry.
type FrytoAttachmentSpec struct {
	ID               uuid.UUID
	Key              string
	Kind             string
	Caption          string
	ObjectKey        string
	OriginalFilename string
	MediaType        string
	SizeBytes        int64
	Position         int
}

// FrytoImmediatePaymentSpec is an immediate payment created alongside an entry.
type FrytoImmediatePaymentSpec struct {
	ID              uuid.UUID
	MoneyAccountKey string
	SiteID          *uuid.UUID
	EnteredAmount   string
	Method          string
	PaidAt          time.Time
	Reference       *string
	Note            *string
	IdempotencyKey  string
	ActorSubject    string
}

// FrytoEntrySpec is one posted or voided entry in the fixture (in, out,
// transfer, or adjustment).
type FrytoEntrySpec struct {
	ID                  uuid.UUID
	Key                 string
	Type                string
	AdjustmentDirection string
	Title               string
	CategorySlug        string
	EnteredAmount       string
	Quantity            *string
	QuantityUnit        string
	Notes               *string
	OccurredAt          time.Time
	PeriodFrom          *time.Time
	PeriodTo            *time.Time
	DueOn               *time.Time
	MoneyAccountKey     string
	ToMoneyAccountKey   string
	ProviderID          *uuid.UUID
	CounterpartyPartyID *uuid.UUID
	PersonPartyID       *uuid.UUID
	SiteID              *uuid.UUID
	UploaderSubject     string
	Attachments         []FrytoAttachmentSpec
	ImmediatePayment    *FrytoImmediatePaymentSpec
	Void                bool
	VoidReason          string
}

// FrytoDraftSpec is one unposted draft entry in the fixture.
type FrytoDraftSpec struct {
	ID                  uuid.UUID
	Key                 string
	Title               string
	CategorySlug        string
	EnteredAmount       string
	Notes               *string
	OccurredAt          time.Time
	DueOn               *time.Time
	MoneyAccountKey     string
	ProviderID          *uuid.UUID
	CounterpartyPartyID *uuid.UUID
	SiteID              uuid.UUID
	UploaderSubject     string
	Step                int
}

// FrytoAllocationSpec allocates part of a payment to an entry.
type FrytoAllocationSpec struct {
	EntryID       uuid.UUID
	EnteredAmount string
}

// FrytoPaymentSpec is one standalone, spread, prepayment, or voided payment.
type FrytoPaymentSpec struct {
	ID                  uuid.UUID
	Key                 string
	Direction           string
	MoneyAccountKey     string
	SiteID              *uuid.UUID
	CounterpartyPartyID *uuid.UUID
	PaymentDetailID     *uuid.UUID
	EnteredAmount       string
	PaidAt              time.Time
	Method              string
	Reference           *string
	Note                *string
	ActorSubject        string
	IdempotencyKey      string
	Allocations         []FrytoAllocationSpec
	Voided              bool
	VoidReason          string
}

// FrytoFixture is the complete deterministic M1 Fryto dataset shared by
// cmd/seed and Go integration tests.
type FrytoFixture struct {
	ReferenceDate time.Time
	Sites         DemoSites
	Subjects      []FrytoSubject
	Categories    []FrytoCategorySpec
	Parties       []FrytoPartySpec
	Providers     []FrytoProviderSpec
	RateQuotes    []FrytoRateQuoteSpec
	MoneyAccounts []FrytoMoneyAccountSpec
	Entries       []FrytoEntrySpec
	Drafts        []FrytoDraftSpec
	Payments      []FrytoPaymentSpec
}

// BuildFrytoFixture constructs the deterministic Fryto M1 fixture spanning
// Qaren (قارن) and Salman (سلمان) sites anchored to DemoReferenceDate.
func BuildFrytoFixture(sites DemoSites) FrytoFixture {
	return BuildFrytoFixtureAt(sites, DemoReferenceDate)
}

// BuildFrytoFixtureAt constructs the deterministic Fryto fixture anchored to
// the provided referenceDate (normalized to Asia/Tehran calendar day).
func BuildFrytoFixtureAt(sites DemoSites, referenceDate time.Time) FrytoFixture {
	return BuildFrytoFixtureWithOptions(uuid.Nil, sites, referenceDate)
}

// BuildFrytoFixtureWithOptions constructs the Fryto fixture scoped to orgID
// (when non-nil) and anchored to anchorDate (normalized to Asia/Tehran calendar day).
func BuildFrytoFixtureWithOptions(orgID uuid.UUID, sites DemoSites, anchorDate time.Time) FrytoFixture {
	if anchorDate.IsZero() {
		anchorDate = DemoReferenceDate
	}
	ref := normalizeTehranDay(anchorDate)
	qaren := sites.QarenID
	salman := sites.SalmanID

	subjects := []FrytoSubject{
		{Subject: demoSeedSubject, Name: demoSeedSubjectName},
		{Subject: demoFinanceSubject, Name: demoFinanceSubjectName},
	}

	categories := buildFrytoCategories()
	parties := buildFrytoParties(qaren, salman)
	partyByKey := make(map[string]FrytoPartySpec, len(parties))
	for _, p := range parties {
		partyByKey[p.Key] = p
	}
	providers := buildFrytoProviders(parties)
	rateQuotes := buildFrytoRateQuotesAt(ref)
	moneyAccounts := buildFrytoMoneyAccounts(qaren, salman, partyByKey)
	entries, drafts, payments := buildFrytoLedgerAt(qaren, salman, partyByKey, ref)
	linkFixtureProviderIDs(providers, entries, drafts)

	fixture := FrytoFixture{
		ReferenceDate: ref,
		Sites:         sites,
		Subjects:      subjects,
		Categories:    categories,
		Parties:       parties,
		Providers:     providers,
		RateQuotes:    rateQuotes,
		MoneyAccounts: moneyAccounts,
		Entries:       entries,
		Drafts:        drafts,
		Payments:      payments,
	}
	if orgID != uuid.Nil {
		scopeFixtureIDs(&fixture, orgID)
	}
	return fixture
}

func normalizeTehranDay(t time.Time) time.Time {
	if t.IsZero() {
		return DemoReferenceDate
	}
	inTehran := t.In(demoTehranLocation)
	return time.Date(inTehran.Year(), inTehran.Month(), inTehran.Day(), 0, 0, 0, 0, demoTehranLocation)
}

func buildFrytoCategories() []FrytoCategorySpec {
	tpl := RestaurantTemplate()
	out := make([]FrytoCategorySpec, 0, len(tpl))
	for _, item := range tpl {
		out = append(out, FrytoCategorySpec{
			ID:           demoSeedID("category", item.Slug),
			Slug:         item.Slug,
			ParentSlug:   item.ParentSlug,
			Depth:        item.Depth,
			Nature:       item.Nature,
			NameFA:       item.NameFA,
			NameEN:       item.NameEN,
			StandardCode: item.StandardCode,
			Toggles:      item.Toggles,
			SortOrder:    item.SortOrder,
		})
	}
	return out
}

func buildFrytoParties(qaren, salman uuid.UUID) []FrytoPartySpec {
	startDate := "2026-03-21"
	return []FrytoPartySpec{
		{
			ID:          demoSeedID("party", "supplier-protein"),
			Key:         "supplier-protein",
			Kind:        "organization",
			DisplayName: "پروتئین پگاه",
			Mobile:      demoStrPtr("+982100000001"),
			Description: demoStrPtr("تأمین‌کننده مرغ و پروتئین"),
			Roles:       []FrytoPartyRoleSpec{{Role: PartyRoleSupplier, Since: &startDate}},
			PaymentDetails: []FrytoPaymentDetailSpec{
				{
					ID:         demoSeedID("party_detail", "supplier-protein", "iban"),
					Kind:       "iban",
					Value:      "IR00 0000 0000 0000 0000 0000 01",
					BankCode:   demoStrPtr("056"),
					HolderName: demoStrPtr("پروتئین پگاه"),
					IsDefault:  true,
				},
				{
					ID:         demoSeedID("party_detail", "supplier-protein", "card"),
					Kind:       "card",
					Value:      "0000-0000-0000-0001",
					BankCode:   demoStrPtr("017"),
					HolderName: demoStrPtr("پروتئین پگاه"),
				},
			},
		},
		{
			ID:          demoSeedID("party", "supplier-bazaar"),
			Key:         "supplier-bazaar",
			Kind:        "organization",
			DisplayName: "میوه‌فروشی بازار روز",
			Mobile:      demoStrPtr("+982100000002"),
			Description: demoStrPtr("میوه و سبزیجات تازه"),
			Roles:       []FrytoPartyRoleSpec{{Role: PartyRoleSupplier, Since: &startDate}},
			PaymentDetails: []FrytoPaymentDetailSpec{
				{
					ID:         demoSeedID("party_detail", "supplier-bazaar", "card"),
					Kind:       "card",
					Value:      "0000-0000-0000-0002",
					BankCode:   demoStrPtr("012"),
					HolderName: demoStrPtr("بازار روز"),
					IsDefault:  true,
				},
			},
		},
		{
			ID:          demoSeedID("party", "supplier-pack"),
			Key:         "supplier-pack",
			Kind:        "organization",
			DisplayName: "بسته‌بندی نوین",
			Mobile:      demoStrPtr("+982600000003"),
			Description: demoStrPtr("جعبه و ملزومات بسته‌بندی"),
			Roles:       []FrytoPartyRoleSpec{{Role: PartyRoleSupplier, Since: &startDate}},
			PaymentDetails: []FrytoPaymentDetailSpec{
				{
					ID:         demoSeedID("party_detail", "supplier-pack", "iban"),
					Kind:       "iban",
					Value:      "IR00 0000 0000 0000 0000 0000 03",
					BankCode:   demoStrPtr("054"),
					HolderName: demoStrPtr("بسته‌بندی نوین"),
					IsDefault:  true,
				},
			},
		},
		{
			ID:          demoSeedID("party", "supplier-arta"),
			Key:         "supplier-arta",
			Kind:        "organization",
			DisplayName: "تجهیزات آشپزخانه صنعتی آرتا",
			Mobile:      demoStrPtr("+982100000004"),
			Description: demoStrPtr("تجهیزات و تعمیرات تخصصی"),
			Roles:       []FrytoPartyRoleSpec{{Role: PartyRoleSupplier, Since: &startDate}},
			PaymentDetails: []FrytoPaymentDetailSpec{
				{
					ID:         demoSeedID("party_detail", "supplier-arta", "iban"),
					Kind:       "iban",
					Value:      "IR00 0000 0000 0000 0000 0000 04",
					BankCode:   demoStrPtr("019"),
					HolderName: demoStrPtr("آرتا تجهیزات"),
					IsDefault:  true,
				},
			},
		},
		{
			ID:          demoSeedID("party", "supplier-utilities"),
			Key:         "supplier-utilities",
			Kind:        "organization",
			DisplayName: "اداره برق و گاز استان",
			Mobile:      demoStrPtr("+982100000005"),
			Description: demoStrPtr("قبوض آب، برق و گاز شعب"),
			Roles:       []FrytoPartyRoleSpec{{Role: PartyRoleSupplier, Since: &startDate}},
			PaymentDetails: []FrytoPaymentDetailSpec{
				{
					ID:         demoSeedID("party_detail", "supplier-utilities", "account"),
					Kind:       "account",
					Value:      "0000-00000005",
					HolderName: demoStrPtr("قبوض خدماتی"),
					IsDefault:  true,
				},
			},
		},
		{
			ID:          demoSeedID("party", "landlord-qaren"),
			Key:         "landlord-qaren",
			Kind:        "person",
			DisplayName: "مالک ملک شعبه قارن",
			Mobile:      demoStrPtr("+989120000006"),
			Description: demoStrPtr("موجر ملک شعبه قارن"),
			Roles:       []FrytoPartyRoleSpec{{Role: PartyRoleLandlord, Since: &startDate}},
			PaymentDetails: []FrytoPaymentDetailSpec{
				{
					ID:         demoSeedID("party_detail", "landlord-qaren", "iban"),
					Kind:       "iban",
					Value:      "IR00 0000 0000 0000 0000 0000 06",
					BankCode:   demoStrPtr("056"),
					HolderName: demoStrPtr("مالک قارن"),
					IsDefault:  true,
				},
			},
		},
		{
			ID:           demoSeedID("party", "owner-ali"),
			Key:          "owner-ali",
			Kind:         "person",
			DisplayName:  "امیرحسین رضایی",
			FirstName:    demoStrPtr("امیرحسین"),
			LastName:     demoStrPtr("رضایی"),
			NationalCode: demoStrPtr("0000000001"),
			Mobile:       demoStrPtr("+989120000007"),
			Description:  demoStrPtr("شریک و مدیر مجموعه فرایتو"),
			Roles:        []FrytoPartyRoleSpec{{Role: PartyRoleOwner, Since: &startDate}},
			PaymentDetails: []FrytoPaymentDetailSpec{
				{
					ID:         demoSeedID("party_detail", "owner-ali", "card"),
					Kind:       "card",
					Value:      "0000-0000-0000-0007",
					BankCode:   demoStrPtr("017"),
					HolderName: demoStrPtr("امیرحسین رضایی"),
					IsDefault:  true,
				},
				{
					ID:         demoSeedID("party_detail", "owner-ali", "iban"),
					Kind:       "iban",
					Value:      "IR00 0000 0000 0000 0000 0000 07",
					BankCode:   demoStrPtr("017"),
					HolderName: demoStrPtr("امیرحسین رضایی"),
				},
			},
			Engagements: []FrytoEngagementSpec{
				{SiteID: &qaren, Type: "partner", Label: demoStrPtr("شریک شعبه قارن"), Position: demoStrPtr("مدیر مجموعه"), StartsOn: &startDate},
			},
		},
		{
			ID:           demoSeedID("party", "owner-sara"),
			Key:          "owner-sara",
			Kind:         "person",
			DisplayName:  "سارا محمدی",
			FirstName:    demoStrPtr("سارا"),
			LastName:     demoStrPtr("محمدی"),
			NationalCode: demoStrPtr("0000000002"),
			Mobile:       demoStrPtr("+989120000008"),
			Description:  demoStrPtr("شریک شعبه سلمان"),
			Roles:        []FrytoPartyRoleSpec{{Role: PartyRoleOwner, Since: &startDate}},
			PaymentDetails: []FrytoPaymentDetailSpec{
				{
					ID:         demoSeedID("party_detail", "owner-sara", "card"),
					Kind:       "card",
					Value:      "0000-0000-0000-0008",
					BankCode:   demoStrPtr("012"),
					HolderName: demoStrPtr("سارا محمدی"),
					IsDefault:  true,
				},
			},
			Engagements: []FrytoEngagementSpec{
				{SiteID: &salman, Type: "partner", Label: demoStrPtr("شریک شعبه سلمان"), Position: demoStrPtr("مدیر شعبه"), StartsOn: &startDate},
			},
		},
		{
			ID:           demoSeedID("party", "staff-mehdi"),
			Key:          "staff-mehdi",
			Kind:         "person",
			DisplayName:  "مهدی کریمی",
			FirstName:    demoStrPtr("مهدی"),
			LastName:     demoStrPtr("کریمی"),
			NationalCode: demoStrPtr("0000000003"),
			Mobile:       demoStrPtr("+989120000009"),
			Description:  demoStrPtr("سرآشپز شعبه قارن"),
			Roles:        []FrytoPartyRoleSpec{{Role: PartyRoleStaff, Since: &startDate}},
			PaymentDetails: []FrytoPaymentDetailSpec{
				{
					ID:         demoSeedID("party_detail", "staff-mehdi", "iban"),
					Kind:       "iban",
					Value:      "IR00 0000 0000 0000 0000 0000 09",
					BankCode:   demoStrPtr("012"),
					HolderName: demoStrPtr("مهدی کریمی"),
					IsDefault:  true,
				},
			},
			Engagements: []FrytoEngagementSpec{
				{SiteID: &qaren, Type: "full_time", Label: demoStrPtr("سرآشپز قارن"), Position: demoStrPtr("سرآشپز"), StartsOn: &startDate},
			},
		},
		{
			ID:           demoSeedID("party", "staff-neda"),
			Key:          "staff-neda",
			Kind:         "person",
			DisplayName:  "ندا حسینی",
			FirstName:    demoStrPtr("ندا"),
			LastName:     demoStrPtr("حسینی"),
			NationalCode: demoStrPtr("0000000004"),
			Mobile:       demoStrPtr("+989120000010"),
			Description:  demoStrPtr("صندوقدار شعبه سلمان"),
			Roles:        []FrytoPartyRoleSpec{{Role: PartyRoleStaff, Since: &startDate}},
			PaymentDetails: []FrytoPaymentDetailSpec{
				{
					ID:         demoSeedID("party_detail", "staff-neda", "card"),
					Kind:       "card",
					Value:      "0000-0000-0000-0010",
					BankCode:   demoStrPtr("056"),
					HolderName: demoStrPtr("ندا حسینی"),
					IsDefault:  true,
				},
			},
			Engagements: []FrytoEngagementSpec{
				{SiteID: &salman, Type: "full_time", Label: demoStrPtr("صندوقدار سلمان"), Position: demoStrPtr("صندوقدار"), StartsOn: &startDate},
			},
		},
		{
			ID:           demoSeedID("party", "courier-reza"),
			Key:          "courier-reza",
			Kind:         "person",
			DisplayName:  "رضا مرادی",
			FirstName:    demoStrPtr("رضا"),
			LastName:     demoStrPtr("مرادی"),
			NationalCode: demoStrPtr("0000000005"),
			Mobile:       demoStrPtr("+989120000011"),
			Description:  demoStrPtr("پیک موتوری شعبه قارن"),
			Roles:        []FrytoPartyRoleSpec{{Role: PartyRoleCourier, Since: &startDate}},
			PaymentDetails: []FrytoPaymentDetailSpec{
				{
					ID:         demoSeedID("party_detail", "courier-reza", "card"),
					Kind:       "card",
					Value:      "0000-0000-0000-0011",
					BankCode:   demoStrPtr("017"),
					HolderName: demoStrPtr("رضا مرادی"),
					IsDefault:  true,
				},
			},
			Engagements: []FrytoEngagementSpec{
				{SiteID: &qaren, Type: "hourly", Label: demoStrPtr("پیک قارن"), Position: demoStrPtr("پیک"), StartsOn: &startDate},
			},
		},
		{
			ID:           demoSeedID("party", "courier-hossein"),
			Key:          "courier-hossein",
			Kind:         "person",
			DisplayName:  "حسین صادقی",
			FirstName:    demoStrPtr("حسین"),
			LastName:     demoStrPtr("صادقی"),
			NationalCode: demoStrPtr("0000000006"),
			Mobile:       demoStrPtr("+989120000012"),
			Description:  demoStrPtr("پیک موتوری شعبه سلمان"),
			Roles:        []FrytoPartyRoleSpec{{Role: PartyRoleCourier, Since: &startDate}},
			PaymentDetails: []FrytoPaymentDetailSpec{
				{
					ID:         demoSeedID("party_detail", "courier-hossein", "card"),
					Kind:       "card",
					Value:      "0000-0000-0000-0012",
					BankCode:   demoStrPtr("012"),
					HolderName: demoStrPtr("حسین صادقی"),
					IsDefault:  true,
				},
			},
			Engagements: []FrytoEngagementSpec{
				{SiteID: &salman, Type: "hourly", Label: demoStrPtr("پیک سلمان"), Position: demoStrPtr("پیک"), StartsOn: &startDate},
			},
		},
		{
			ID:          demoSeedID("party", "authority-tax"),
			Key:         "authority-tax",
			Kind:        "organization",
			DisplayName: "سازمان امور مالیاتی و شهرداری",
			Mobile:      demoStrPtr("+982100000013"),
			Description: demoStrPtr("مالیات و عوارض صنفی"),
			Roles:       []FrytoPartyRoleSpec{{Role: PartyRoleAuthority, Since: &startDate}},
			PaymentDetails: []FrytoPaymentDetailSpec{
				{
					ID:         demoSeedID("party_detail", "authority-tax", "account"),
					Kind:       "account",
					Value:      "0000-00000013",
					HolderName: demoStrPtr("خزانه عوارض"),
					IsDefault:  true,
				},
			},
		},
	}
}

func buildFrytoRateQuotesAt(ref time.Time) []FrytoRateQuoteSpec {
	var quotes []FrytoRateQuoteSpec
	// Earliest quote is 28 days before ref
	// so entries at daysBack=30 produce a missing valuation.
	// Days 27 and 26 are intentionally skipped so an entry at daysBack=26 (14:00)
	// resolves to the daysBack=28 quote (54h old > 24h) and is marked stale.
	appendPair := func(daysBack int, usdRate, goldRate string) {
		at := tehranInstantAt(ref, daysBack, 7, 30)
		quotes = append(quotes,
			FrytoRateQuoteSpec{
				UnitCode:  "USD",
				RateInIRR: usdRate,
				QuotedAt:  at,
				Actor:     demoFinanceSubject,
				Reason:    "نرخ مرجع نمونه فرایتو (دلار)",
			},
			FrytoRateQuoteSpec{
				UnitCode:  "GOLD_18K_GRAM",
				RateInIRR: goldRate,
				QuotedAt:  at,
				Actor:     demoFinanceSubject,
				Reason:    "نرخ مرجع نمونه فرایتو (طلای ۱۸ عیار)",
			},
		)
	}
	appendPair(28, "682000", "42400000")
	for daysBack := 25; daysBack >= 0; daysBack-- {
		rngUSD := demoCorpusRNG("rate|usd|" + strconv.Itoa(daysBack))
		rngGold := demoCorpusRNG("rate|gold|" + strconv.Itoa(daysBack))
		step := int64(25 - daysBack)
		usd := int64(684000) + step*800 + int64(rngUSD.intn(5)*200)
		gold := int64(42600000) + step*70000 + int64(rngGold.intn(6)*25000)
		appendPair(daysBack, strconv.FormatInt(usd, 10), strconv.FormatInt(gold, 10))
	}
	return quotes
}

func buildFrytoProviders(parties []FrytoPartySpec) []FrytoProviderSpec {
	providers := make([]FrytoProviderSpec, 0, len(parties))
	for _, party := range parties {
		isSupplier := false
		for _, role := range party.Roles {
			if role.Role == PartyRoleSupplier {
				isSupplier = true
				break
			}
		}
		if !isSupplier {
			continue
		}
		providers = append(providers, FrytoProviderSpec{
			ID:          party.ID,
			Key:         party.Key,
			Name:        party.DisplayName,
			Description: party.Description,
			Phone:       party.Mobile,
		})
	}
	return providers
}

func linkFixtureProviderIDs(providers []FrytoProviderSpec, entries []FrytoEntrySpec, drafts []FrytoDraftSpec) {
	providerIDs := make(map[uuid.UUID]uuid.UUID, len(providers))
	for _, provider := range providers {
		providerIDs[provider.ID] = provider.ID
	}
	for i := range entries {
		if entries[i].CounterpartyPartyID == nil {
			continue
		}
		if id, ok := providerIDs[*entries[i].CounterpartyPartyID]; ok {
			entries[i].ProviderID = &id
		}
	}
	for i := range drafts {
		if drafts[i].CounterpartyPartyID == nil {
			continue
		}
		if id, ok := providerIDs[*drafts[i].CounterpartyPartyID]; ok {
			drafts[i].ProviderID = &id
		}
	}
}

func buildFrytoMoneyAccounts(qaren, salman uuid.UUID, partyByKey map[string]FrytoPartySpec) []FrytoMoneyAccountSpec {
	ownerAliID := partyByKey["owner-ali"].ID
	ownerSaraID := partyByKey["owner-sara"].ID
	staffMehdiID := partyByKey["staff-mehdi"].ID
	staffNedaID := partyByKey["staff-neda"].ID

	return []FrytoMoneyAccountSpec{
		{
			ID:       demoSeedID("money_account", "cash-qaren"),
			Key:      "cash-qaren",
			Kind:     KindCashBox,
			Label:    "صندوق نقدی قارن",
			SiteID:   &qaren,
			IsTipBox: false,
		},
		{
			ID:       demoSeedID("money_account", "cash-salman"),
			Key:      "cash-salman",
			Kind:     KindCashBox,
			Label:    "صندوق نقدی سلمان",
			SiteID:   &salman,
			IsTipBox: false,
		},
		{
			ID:       demoSeedID("money_account", "tip-qaren"),
			Key:      "tip-qaren",
			Kind:     KindCashBox,
			Label:    "صندوق انعام قارن",
			Notes:    demoStrPtr("انعام نقدی و کارتی پرسنل شعبه قارن"),
			SiteID:   &qaren,
			IsTipBox: true,
		},
		{
			ID:       demoSeedID("money_account", "tip-salman"),
			Key:      "tip-salman",
			Kind:     KindCashBox,
			Label:    "صندوق انعام سلمان",
			Notes:    demoStrPtr("انعام نقدی و کارتی پرسنل شعبه سلمان"),
			SiteID:   &salman,
			IsTipBox: true,
		},
		{
			ID:            demoSeedID("money_account", "petty-qaren"),
			Key:           "petty-qaren",
			Kind:          KindPettyCash,
			Label:         "تنخواه آشپزخانه قارن",
			SiteID:        &qaren,
			HolderPartyID: &staffMehdiID,
		},
		{
			ID:            demoSeedID("money_account", "petty-salman"),
			Key:           "petty-salman",
			Kind:          KindPettyCash,
			Label:         "تنخواه شعبه سلمان",
			SiteID:        &salman,
			HolderPartyID: &staffNedaID,
		},
		{
			ID:            demoSeedID("money_account", "bank-saman"),
			Key:           "bank-saman",
			Kind:          KindBankAccount,
			Label:         "حساب جاری سامان مرکزی",
			BankCode:      demoStrPtr("056"),
			BankName:      demoStrPtr("سامان"),
			AccountNumber: demoStrPtr("0000-00000001"),
			IBAN:          demoStrPtr("IR00 0000 0000 0000 0000 0001 00"),
		},
		{
			ID:         demoSeedID("money_account", "card-mellat"),
			Key:        "card-mellat",
			Kind:       KindBankCard,
			Label:      "کارت خرید ملت فرایتو",
			BankCode:   demoStrPtr("012"),
			BankName:   demoStrPtr("ملت"),
			CardNumber: demoStrPtr("0000-0000-0000-0101"),
		},
		{
			ID:            demoSeedID("money_account", "pos-qaren"),
			Key:           "pos-qaren",
			Kind:          KindPOSTerminal,
			Label:         "کارتخوان پذیرش قارن",
			SiteID:        &qaren,
			BankCode:      demoStrPtr("056"),
			BankName:      demoStrPtr("سامان"),
			AccountNumber: demoStrPtr("TERM-0001"),
		},
		{
			ID:            demoSeedID("money_account", "pos-salman"),
			Key:           "pos-salman",
			Kind:          KindPOSTerminal,
			Label:         "کارتخوان پذیرش سلمان",
			SiteID:        &salman,
			BankCode:      demoStrPtr("012"),
			BankName:      demoStrPtr("ملت"),
			AccountNumber: demoStrPtr("TERM-0002"),
		},
		{
			ID:    demoSeedID("money_account", "market-snappfood"),
			Key:   "market-snappfood",
			Kind:  KindMarketplace,
			Label: "حساب تسویه اسنپ‌فود",
			Notes: demoStrPtr("تسویه سفارش‌های آنلاین"),
		},
		{
			ID:            demoSeedID("money_account", "personal-owner-ali"),
			Key:           "personal-owner-ali",
			Kind:          KindPersonal,
			Label:         "کارت شخصی امیرحسین رضایی",
			HolderPartyID: &ownerAliID,
			BankCode:      demoStrPtr("017"),
			BankName:      demoStrPtr("ملی"),
			CardNumber:    demoStrPtr("0000-0000-0000-0007"),
		},
		{
			ID:            demoSeedID("money_account", "personal-staff-mehdi"),
			Key:           "personal-staff-mehdi",
			Kind:          KindPersonal,
			Label:         "کارت شخصی مهدی کریمی",
			HolderPartyID: &staffMehdiID,
			BankCode:      demoStrPtr("012"),
			BankName:      demoStrPtr("ملت"),
			CardNumber:    demoStrPtr("0000-0000-0000-0009"),
		},
		{
			ID:            demoSeedID("money_account", "personal-owner-sara-pasargad"),
			Key:           "personal-owner-sara-pasargad",
			Kind:          KindPersonal,
			Label:         "کارت شخصی سارا محمدی (پاسارگاد)",
			HolderPartyID: &ownerSaraID,
			BankCode:      demoStrPtr("057"),
			BankName:      demoStrPtr("پاسارگاد"),
			CardNumber:    demoStrPtr("0000-0000-0000-0201"),
		},
		{
			ID:            demoSeedID("money_account", "personal-owner-sara-parsian"),
			Key:           "personal-owner-sara-parsian",
			Kind:          KindPersonal,
			Label:         "کارت شخصی سارا محمدی (پارسیان)",
			HolderPartyID: &ownerSaraID,
			BankCode:      demoStrPtr("054"),
			BankName:      demoStrPtr("پارسیان"),
			CardNumber:    demoStrPtr("0000-0000-0000-0202"),
		},
	}
}

func buildFrytoLedgerAt(qaren, salman uuid.UUID, partyByKey map[string]FrytoPartySpec, ref time.Time) ([]FrytoEntrySpec, []FrytoDraftSpec, []FrytoPaymentSpec) {
	demoTehranInstant := func(daysBack, hour, minute int) time.Time {
		return tehranInstantAt(ref, daysBack, hour, minute)
	}
	demoTehranDate := func(daysOffset int) time.Time {
		return tehranDateAt(ref, daysOffset)
	}
	demoDatePtr := func(daysOffset int) *time.Time {
		t := tehranDateAt(ref, daysOffset)
		return &t
	}
	protein := partyByKey["supplier-protein"]
	bazaar := partyByKey["supplier-bazaar"]
	pack := partyByKey["supplier-pack"]
	arta := partyByKey["supplier-arta"]
	utilities := partyByKey["supplier-utilities"]
	landlord := partyByKey["landlord-qaren"]
	ownerAli := partyByKey["owner-ali"]
	ownerSara := partyByKey["owner-sara"]
	staffMehdi := partyByKey["staff-mehdi"]
	staffNeda := partyByKey["staff-neda"]
	courierReza := partyByKey["courier-reza"]
	courierHossein := partyByKey["courier-hossein"]
	authorityTax := partyByKey["authority-tax"]

	periodOctStart := demoTehranDate(-31) // 2026-10-01
	periodOctEnd := demoTehranDate(-1)    // 2026-10-31

	entries := []FrytoEntrySpec{
		// 1. Missing-valuation entry (occurred_at before earliest quote at daysBack=28).
		{
			ID:                  demoSeedID("entry", "fryto|qaren|chicken-w1"),
			Key:                 "fryto|qaren|chicken-w1",
			Type:                EntryTypeOut,
			Title:               "خرید مرغ گرم قارن (هفته اول)",
			CategorySlug:        "meat-poultry",
			EnteredAmount:       "9500000",
			Quantity:            demoStrPtr("240"),
			QuantityUnit:        "kg",
			Notes:               demoStrPtr("فاکتور قبل از شروع فید نرخ مرجع"),
			OccurredAt:          demoTehranInstant(30, 10, 0),
			MoneyAccountKey:     "bank-saman",
			CounterpartyPartyID: &protein.ID,
			SiteID:              &qaren,
			UploaderSubject:     demoFinanceSubject,
			Attachments: []FrytoAttachmentSpec{
				frytoAtt("fryto|qaren|chicken-w1", "inv", AttachmentKindReceipt, "فاکتور اصلی پروتئین پگاه", "فاکتور-پروتئین-پگاه.jpg", "image/jpeg", 184320, 0),
				frytoAtt("fryto|qaren|chicken-w1", "scale", AttachmentKindOther, "برگه باسکول تحویل سردخانه", "برگه-باسکول.jpg", "image/jpeg", 92160, 1),
			},
			ImmediatePayment: frytoImmPay("fryto|qaren|chicken-w1", "bank-saman", &qaren, "9500000", "bank_transfer", demoTehranInstant(30, 11, 0), demoStrPtr("TRF-1001"), nil, demoFinanceSubject),
		},
		// 2. Stale-valuation entry (daysBack=26 -> 54h after 2026-10-04 quote) + unpaid overdue bill.
		{
			ID:                  demoSeedID("entry", "fryto|salman|chicken-w2"),
			Key:                 "fryto|salman|chicken-w2",
			Type:                EntryTypeOut,
			Title:               "خرید مرغ و فیله سلمان (هفته دوم)",
			CategorySlug:        "meat-poultry",
			EnteredAmount:       "7800000",
			Quantity:            demoStrPtr("195"),
			QuantityUnit:        "kg",
			Notes:               demoStrPtr("ثبت با نرخ قدیمی و سررسید گذشته (بدون رسید)"),
			OccurredAt:          demoTehranInstant(26, 14, 0),
			DueOn:               demoDatePtr(-12), // 2026-10-20 (< 2026-11-01, overdue)
			CounterpartyPartyID: &protein.ID,
			SiteID:              &salman,
			UploaderSubject:     demoSeedSubject,
		},
		// 3. Open bill #1 for spread payment (Qaren, supplier-protein).
		{
			ID:                  demoSeedID("entry", "fryto|qaren|chicken-w3"),
			Key:                 "fryto|qaren|chicken-w3",
			Type:                EntryTypeOut,
			Title:               "خرید مرغ و بال قارن (هفته سوم)",
			CategorySlug:        "meat-poultry",
			EnteredAmount:       "8500000",
			Quantity:            demoStrPtr("215"),
			QuantityUnit:        "kg",
			OccurredAt:          demoTehranInstant(18, 9, 30),
			DueOn:               demoDatePtr(-4),
			CounterpartyPartyID: &protein.ID,
			SiteID:              &qaren,
			UploaderSubject:     demoFinanceSubject,
			Attachments: []FrytoAttachmentSpec{
				frytoAtt("fryto|qaren|chicken-w3", "inv", AttachmentKindReceipt, "فاکتور خرید هفته سوم", "فاکتور-خرید-هفته-سوم.pdf", "application/pdf", 215040, 0),
				frytoAtt("fryto|qaren|chicken-w3", "qc", AttachmentKindOther, "برگه کنترل دما هنگام تحویل", "برگه-کنترل-دما.jpg", "image/jpeg", 78400, 1),
			},
		},
		// 4. Open bill #2 for spread payment (Salman, supplier-protein).
		{
			ID:                  demoSeedID("entry", "fryto|salman|chicken-w4"),
			Key:                 "fryto|salman|chicken-w4",
			Type:                EntryTypeOut,
			Title:               "خرید مرغ و ران سلمان (هفته چهارم)",
			CategorySlug:        "meat-poultry",
			EnteredAmount:       "9200000",
			Quantity:            demoStrPtr("230"),
			QuantityUnit:        "kg",
			OccurredAt:          demoTehranInstant(11, 10, 15),
			DueOn:               demoDatePtr(3),
			CounterpartyPartyID: &protein.ID,
			SiteID:              &salman,
			UploaderSubject:     demoFinanceSubject,
			Attachments: []FrytoAttachmentSpec{
				frytoAtt("fryto|salman|chicken-w4", "inv", AttachmentKindReceipt, "فاکتور پروتئین پگاه شعبه سلمان", "فاکتور-پروتئین-سلمان.jpg", "image/jpeg", 165000, 0),
			},
		},
		// 5. Unpaid future-due bill (Qaren, no receipt).
		{
			ID:                  demoSeedID("entry", "fryto|qaren|chicken-open-future"),
			Key:                 "fryto|qaren|chicken-open-future",
			Type:                EntryTypeOut,
			Title:               "سفارش مرغ آخر ماه قارن",
			CategorySlug:        "meat-poultry",
			EnteredAmount:       "10400000",
			Quantity:            demoStrPtr("260"),
			QuantityUnit:        "kg",
			OccurredAt:          demoTehranInstant(3, 9, 0),
			DueOn:               demoDatePtr(11), // 2026-11-12
			CounterpartyPartyID: &protein.ID,
			SiteID:              &qaren,
			UploaderSubject:     demoSeedSubject,
		},
		// 6. Produce bill partially paid by prepayment payment (Qaren, supplier-bazaar).
		{
			ID:                  demoSeedID("entry", "fryto|qaren|produce-prepay-bill"),
			Key:                 "fryto|qaren|produce-prepay-bill",
			Type:                EntryTypeOut,
			Title:               "خرید سیب‌زمینی و سبزیجات قارن",
			CategorySlug:        "produce",
			EnteredAmount:       "2000000",
			Quantity:            demoStrPtr("120"),
			QuantityUnit:        "kg",
			OccurredAt:          demoTehranInstant(15, 9, 0),
			DueOn:               demoDatePtr(0), // due on reference date
			CounterpartyPartyID: &bazaar.ID,
			SiteID:              &qaren,
			UploaderSubject:     demoSeedSubject,
			Attachments: []FrytoAttachmentSpec{
				frytoAtt("fryto|qaren|produce-prepay-bill", "rec", AttachmentKindReceipt, "رسید بار بازار روز", "رسید-بار-بازار-روز.jpg", "image/jpeg", 112000, 0),
			},
		},
		// 7. Produce bill with voided payment + replacement payment (Salman, supplier-bazaar).
		{
			ID:                  demoSeedID("entry", "fryto|salman|produce-void-case"),
			Key:                 "fryto|salman|produce-void-case",
			Type:                EntryTypeOut,
			Title:               "خرید میوه و سیب‌زمینی سلمان",
			CategorySlug:        "produce",
			EnteredAmount:       "3400000",
			Quantity:            demoStrPtr("180"),
			QuantityUnit:        "kg",
			OccurredAt:          demoTehranInstant(12, 10, 0),
			DueOn:               demoDatePtr(-2),
			CounterpartyPartyID: &bazaar.ID,
			SiteID:              &salman,
			UploaderSubject:     demoSeedSubject,
		},
		// 8. Personal-card purchase by staff-mehdi (Term A current account for staff).
		{
			ID:                  demoSeedID("entry", "fryto|qaren|produce-staff-personal"),
			Key:                 "fryto|qaren|produce-staff-personal",
			Type:                EntryTypeOut,
			Title:               "خرید فوری کاهو و گوجه با کارت شخصی سرآشپز",
			CategorySlug:        "produce",
			EnteredAmount:       "1450000",
			Quantity:            demoStrPtr("45"),
			QuantityUnit:        "kg",
			OccurredAt:          demoTehranInstant(9, 11, 30),
			MoneyAccountKey:     "personal-staff-mehdi",
			CounterpartyPartyID: &bazaar.ID,
			SiteID:              &qaren,
			UploaderSubject:     demoSeedSubject,
			ImmediatePayment:    frytoImmPay("fryto|qaren|produce-staff-personal", "personal-staff-mehdi", &qaren, "1450000", "card_to_card", demoTehranInstant(9, 11, 45), demoStrPtr("C2C-2011"), nil, demoSeedSubject),
		},
		// 9. Personal-card purchase by owner-ali (Term A current account for owner).
		{
			ID:                  demoSeedID("entry", "fryto|qaren|pack-owner-personal"),
			Key:                 "fryto|qaren|pack-owner-personal",
			Type:                EntryTypeOut,
			Title:               "خرید فوری جعبه برگر با کارت شخصی مدیر",
			CategorySlug:        "packaging",
			EnteredAmount:       "4200000",
			Quantity:            demoStrPtr("20"),
			QuantityUnit:        "pack",
			OccurredAt:          demoTehranInstant(14, 15, 0),
			MoneyAccountKey:     "personal-owner-ali",
			CounterpartyPartyID: &pack.ID,
			SiteID:              &qaren,
			UploaderSubject:     demoFinanceSubject,
			Attachments: []FrytoAttachmentSpec{
				frytoAtt("fryto|qaren|pack-owner-personal", "inv", AttachmentKindReceipt, "فاکتور بسته‌بندی نوین", "فاکتور-بسته-بندی-نوین.jpg", "image/jpeg", 142000, 0),
				frytoAtt("fryto|qaren|pack-owner-personal", "c2c", AttachmentKindOther, "رسید انتقال کارت به کارت شخصی", "رسید-کارت-به-کارت.jpg", "image/jpeg", 64000, 1),
			},
			ImmediatePayment: frytoImmPay("fryto|qaren|pack-owner-personal", "personal-owner-ali", &qaren, "4200000", "card_to_card", demoTehranInstant(14, 15, 10), demoStrPtr("C2C-2002"), nil, demoFinanceSubject),
		},
		// 10. Bread & Beverages across Qaren and Salman.
		{
			ID:               demoSeedID("entry", "fryto|qaren|bread-1"),
			Key:              "fryto|qaren|bread-1",
			Type:             EntryTypeOut,
			Title:            "خرید نان برگر تازه قارن",
			CategorySlug:     "bread",
			EnteredAmount:    "2100000",
			Quantity:         demoStrPtr("40"),
			QuantityUnit:     "pack",
			OccurredAt:       demoTehranInstant(20, 8, 30),
			MoneyAccountKey:  "petty-qaren",
			SiteID:           &qaren,
			UploaderSubject:  demoSeedSubject,
			ImmediatePayment: frytoImmPay("fryto|qaren|bread-1", "petty-qaren", &qaren, "2100000", "cash", demoTehranInstant(20, 8, 45), nil, nil, demoSeedSubject),
		},
		{
			ID:               demoSeedID("entry", "fryto|salman|beverages-1"),
			Key:              "fryto|salman|beverages-1",
			Type:             EntryTypeOut,
			Title:            "خرید نوشابه و آب معدنی سلمان",
			CategorySlug:     "beverages",
			EnteredAmount:    "3600000",
			Quantity:         demoStrPtr("60"),
			QuantityUnit:     "pack",
			OccurredAt:       demoTehranInstant(16, 12, 0),
			MoneyAccountKey:  "card-mellat",
			SiteID:           &salman,
			UploaderSubject:  demoSeedSubject,
			ImmediatePayment: frytoImmPay("fryto|salman|beverages-1", "card-mellat", &salman, "3600000", "card_on_pos", demoTehranInstant(16, 12, 15), demoStrPtr("POS-3310"), nil, demoSeedSubject),
		},
		{
			ID:                  demoSeedID("entry", "fryto|salman|packaging-1"),
			Key:                 "fryto|salman|packaging-1",
			Type:                EntryTypeOut,
			Title:               "خرید پاکت بیرون‌بر و دستمال سلمان",
			CategorySlug:        "packaging",
			EnteredAmount:       "4800000",
			Quantity:            demoStrPtr("25"),
			QuantityUnit:        "pack",
			OccurredAt:          demoTehranInstant(7, 13, 0),
			MoneyAccountKey:     "bank-saman",
			CounterpartyPartyID: &pack.ID,
			SiteID:              &salman,
			UploaderSubject:     demoFinanceSubject,
			ImmediatePayment:    frytoImmPay("fryto|salman|packaging-1", "bank-saman", &salman, "4800000", "bank_transfer", demoTehranInstant(7, 13, 30), demoStrPtr("TRF-3320"), nil, demoFinanceSubject),
		},
		// 11. Sales correction (nature: sales, in).
		{
			ID:               demoSeedID("entry", "fryto|qaren|sales-1"),
			Key:              "fryto|qaren|sales-1",
			Type:             EntryTypeIn,
			Title:            "ثبت فروش روزانه کارتخوان قارن",
			CategorySlug:     "sales-correction",
			EnteredAmount:    "48500000",
			OccurredAt:       demoTehranInstant(22, 23, 0),
			MoneyAccountKey:  "pos-qaren",
			SiteID:           &qaren,
			UploaderSubject:  demoFinanceSubject,
			ImmediatePayment: frytoImmPay("fryto|qaren|sales-1", "pos-qaren", &qaren, "48500000", "card_on_pos", demoTehranInstant(22, 23, 5), demoStrPtr("POS-Q-01"), nil, demoFinanceSubject),
		},
		{
			ID:               demoSeedID("entry", "fryto|salman|sales-market"),
			Key:              "fryto|salman|sales-market",
			Type:             EntryTypeIn,
			Title:            "تسویه فروش اسنپ‌فود شعبه سلمان",
			CategorySlug:     "sales-correction",
			EnteredAmount:    "31200000",
			OccurredAt:       demoTehranInstant(8, 16, 0),
			MoneyAccountKey:  "market-snappfood",
			SiteID:           &salman,
			UploaderSubject:  demoFinanceSubject,
			ImmediatePayment: frytoImmPay("fryto|salman|sales-market", "market-snappfood", &salman, "31200000", "marketplace", demoTehranInstant(8, 16, 5), demoStrPtr("SNP-8801"), nil, demoFinanceSubject),
		},
		// 12. Other income (nature: other_income, in, no receipt).
		{
			ID:               demoSeedID("entry", "fryto|qaren|other-income-oil"),
			Key:              "fryto|qaren|other-income-oil",
			Type:             EntryTypeIn,
			Title:            "فروش روغن سوخته و کارتن ضایعاتی قارن",
			CategorySlug:     "other-income",
			EnteredAmount:    "1800000",
			OccurredAt:       demoTehranInstant(6, 17, 0),
			MoneyAccountKey:  "cash-qaren",
			SiteID:           &qaren,
			UploaderSubject:  demoSeedSubject,
			ImmediatePayment: frytoImmPay("fryto|qaren|other-income-oil", "cash-qaren", &qaren, "1800000", "cash", demoTehranInstant(6, 17, 5), nil, nil, demoSeedSubject),
		},
		// 13. Staff salaries & meals (nature: staff, person_party_id required).
		{
			ID:              demoSeedID("entry", "fryto|qaren|salary-mehdi"),
			Key:             "fryto|qaren|salary-mehdi",
			Type:            EntryTypeOut,
			Title:           "حقوق مهرماه سرآشپز قارن",
			CategorySlug:    "salary",
			EnteredAmount:   "22000000",
			OccurredAt:      demoTehranInstant(2, 11, 0),
			PeriodFrom:      &periodOctStart,
			PeriodTo:        &periodOctEnd,
			MoneyAccountKey: "bank-saman",
			PersonPartyID:   &staffMehdi.ID,
			SiteID:          &qaren,
			UploaderSubject: demoFinanceSubject,
			Attachments: []FrytoAttachmentSpec{
				frytoAtt("fryto|qaren|salary-mehdi", "slip", AttachmentKindReceipt, "فیش حقوقی تاییدشده مهرماه", "فیش-حقوقی-مهرماه.pdf", "application/pdf", 128000, 0),
			},
			ImmediatePayment: frytoImmPay("fryto|qaren|salary-mehdi", "bank-saman", &qaren, "22000000", "bank_transfer", demoTehranInstant(2, 11, 15), demoStrPtr("PAY-SAL-01"), nil, demoFinanceSubject),
		},
		{
			ID:               demoSeedID("entry", "fryto|salman|salary-neda"),
			Key:              "fryto|salman|salary-neda",
			Type:             EntryTypeOut,
			Title:            "حقوق مهرماه صندوقدار سلمان",
			CategorySlug:     "salary",
			EnteredAmount:    "16500000",
			OccurredAt:       demoTehranInstant(2, 11, 30),
			PeriodFrom:       &periodOctStart,
			PeriodTo:         &periodOctEnd,
			MoneyAccountKey:  "bank-saman",
			PersonPartyID:    &staffNeda.ID,
			SiteID:           &salman,
			UploaderSubject:  demoFinanceSubject,
			ImmediatePayment: frytoImmPay("fryto|salman|salary-neda", "bank-saman", &salman, "16500000", "bank_transfer", demoTehranInstant(2, 11, 45), demoStrPtr("PAY-SAL-02"), nil, demoFinanceSubject),
		},
		{
			ID:               demoSeedID("entry", "fryto|qaren|staff-meals"),
			Key:              "fryto|qaren|staff-meals",
			Type:             EntryTypeOut,
			Title:            "هزینه غذای پرسنل شیفت شب قارن",
			CategorySlug:     "staff-meals",
			EnteredAmount:    "1200000",
			OccurredAt:       demoTehranInstant(10, 21, 0),
			MoneyAccountKey:  "petty-qaren",
			PersonPartyID:    &staffMehdi.ID,
			SiteID:           &qaren,
			UploaderSubject:  demoSeedSubject,
			ImmediatePayment: frytoImmPay("fryto|qaren|staff-meals", "petty-qaren", &qaren, "1200000", "cash", demoTehranInstant(10, 21, 10), nil, nil, demoSeedSubject),
		},
		// 14. Operating: rent, utilities, logistics (couriers), repairs, cleaning, fees.
		{
			ID:                  demoSeedID("entry", "fryto|qaren|rent-oct"),
			Key:                 "fryto|qaren|rent-oct",
			Type:                EntryTypeOut,
			Title:               "اجاره ماهانه ملک شعبه قارن",
			CategorySlug:        "rent",
			EnteredAmount:       "45000000",
			OccurredAt:          demoTehranInstant(24, 10, 0),
			PeriodFrom:          &periodOctStart,
			PeriodTo:            &periodOctEnd,
			DueOn:               demoDatePtr(-22),
			MoneyAccountKey:     "bank-saman",
			CounterpartyPartyID: &landlord.ID,
			SiteID:              &qaren,
			UploaderSubject:     demoFinanceSubject,
			Attachments: []FrytoAttachmentSpec{
				frytoAtt("fryto|qaren|rent-oct", "trf", AttachmentKindReceipt, "رسید واریز پایا اجاره قارن", "رسید-اجاره-قارن.pdf", "application/pdf", 198000, 0),
				frytoAtt("fryto|qaren|rent-oct", "note", AttachmentKindOther, "توافق‌نامه تمدید قرارداد", "توافق-نامه-تمدید.jpg", "image/jpeg", 145000, 1),
			},
			ImmediatePayment: frytoImmPay("fryto|qaren|rent-oct", "bank-saman", &qaren, "45000000", "bank_transfer", demoTehranInstant(24, 10, 30), demoStrPtr("TRF-RENT-OCT"), nil, demoFinanceSubject),
		},
		{
			ID:                  demoSeedID("entry", "fryto|qaren|electricity"),
			Key:                 "fryto|qaren|electricity",
			Type:                EntryTypeOut,
			Title:               "قبض برق شعبه قارن",
			CategorySlug:        "electricity",
			EnteredAmount:       "8900000",
			OccurredAt:          demoTehranInstant(19, 9, 0),
			PeriodFrom:          &periodOctStart,
			PeriodTo:            &periodOctEnd,
			MoneyAccountKey:     "bank-saman",
			CounterpartyPartyID: &utilities.ID,
			SiteID:              &qaren,
			UploaderSubject:     demoFinanceSubject,
			ImmediatePayment:    frytoImmPay("fryto|qaren|electricity", "bank-saman", &qaren, "8900000", "online_gateway", demoTehranInstant(19, 9, 15), demoStrPtr("GW-ELEC-01"), nil, demoFinanceSubject),
		},
		{
			ID:                  demoSeedID("entry", "fryto|salman|gas"),
			Key:                 "fryto|salman|gas",
			Type:                EntryTypeOut,
			Title:               "قبض گاز شعبه سلمان",
			CategorySlug:        "gas",
			EnteredAmount:       "2400000",
			OccurredAt:          demoTehranInstant(17, 10, 0),
			PeriodFrom:          &periodOctStart,
			PeriodTo:            &periodOctEnd,
			MoneyAccountKey:     "card-mellat",
			CounterpartyPartyID: &utilities.ID,
			SiteID:              &salman,
			UploaderSubject:     demoFinanceSubject,
			ImmediatePayment:    frytoImmPay("fryto|salman|gas", "card-mellat", &salman, "2400000", "online_gateway", demoTehranInstant(17, 10, 10), demoStrPtr("GW-GAS-02"), nil, demoFinanceSubject),
		},
		{
			ID:                  demoSeedID("entry", "fryto|qaren|water"),
			Key:                 "fryto|qaren|water",
			Type:                EntryTypeOut,
			Title:               "قبض آب شعبه قارن",
			CategorySlug:        "water",
			EnteredAmount:       "1350000",
			OccurredAt:          demoTehranInstant(5, 9, 0),
			PeriodFrom:          &periodOctStart,
			PeriodTo:            &periodOctEnd,
			DueOn:               demoDatePtr(0),
			CounterpartyPartyID: &utilities.ID,
			SiteID:              &qaren,
			UploaderSubject:     demoFinanceSubject,
		},
		{
			ID:               demoSeedID("entry", "fryto|qaren|courier-reza"),
			Key:              "fryto|qaren|courier-reza",
			Type:             EntryTypeOut,
			Title:            "کارکرد پیک موتوری قارن",
			CategorySlug:     "logistics",
			EnteredAmount:    "3200000",
			OccurredAt:       demoTehranInstant(4, 19, 0),
			MoneyAccountKey:  "cash-qaren",
			PersonPartyID:    &courierReza.ID,
			SiteID:           &qaren,
			UploaderSubject:  demoSeedSubject,
			ImmediatePayment: frytoImmPay("fryto|qaren|courier-reza", "cash-qaren", &qaren, "3200000", "cash", demoTehranInstant(4, 19, 5), nil, nil, demoSeedSubject),
		},
		{
			ID:               demoSeedID("entry", "fryto|salman|courier-hossein"),
			Key:              "fryto|salman|courier-hossein",
			Type:             EntryTypeOut,
			Title:            "کرایه پیک شعبه سلمان",
			CategorySlug:     "logistics",
			EnteredAmount:    "2750000",
			OccurredAt:       demoTehranInstant(3, 20, 0),
			MoneyAccountKey:  "petty-salman",
			PersonPartyID:    &courierHossein.ID,
			SiteID:           &salman,
			UploaderSubject:  demoSeedSubject,
			ImmediatePayment: frytoImmPay("fryto|salman|courier-hossein", "petty-salman", &salman, "2750000", "wallet", demoTehranInstant(3, 20, 10), demoStrPtr("WLT-402"), nil, demoSeedSubject),
		},
		{
			ID:                  demoSeedID("entry", "fryto|qaren|repairs-hood"),
			Key:                 "fryto|qaren|repairs-hood",
			Type:                EntryTypeOut,
			Title:               "سرویس و تعمیر هود صنعتی قارن",
			CategorySlug:        "repairs-maintenance",
			EnteredAmount:       "6500000",
			OccurredAt:          demoTehranInstant(13, 14, 0),
			MoneyAccountKey:     "bank-saman",
			CounterpartyPartyID: &arta.ID,
			SiteID:              &qaren,
			UploaderSubject:     demoFinanceSubject,
			Attachments: []FrytoAttachmentSpec{
				frytoAtt("fryto|qaren|repairs-hood", "inv", AttachmentKindReceipt, "فاکتور سرویس هود آرتا", "فاکتور-سرویس-هود.jpg", "image/jpeg", 153600, 0),
				frytoAtt("fryto|qaren|repairs-hood", "chk", AttachmentKindOther, "تصویر چک تسویه", "تصویر-چک-تسویه.jpg", "image/jpeg", 104200, 1),
			},
			ImmediatePayment: frytoImmPay("fryto|qaren|repairs-hood", "bank-saman", &qaren, "6500000", "cheque", demoTehranInstant(13, 14, 30), demoStrPtr("CHQ-7701"), demoStrPtr("چک صیادی سررسید ۱۰ روزه"), demoFinanceSubject),
		},
		{
			ID:              demoSeedID("entry", "fryto|salman|cleaning"),
			Key:             "fryto|salman|cleaning",
			Type:            EntryTypeOut,
			Title:           "خرید مواد شوینده و ضدعفونی سلمان",
			CategorySlug:    "cleaning-supplies",
			EnteredAmount:   "1600000",
			OccurredAt:      demoTehranInstant(6, 11, 0),
			MoneyAccountKey: "petty-salman",
			SiteID:          &salman,
			UploaderSubject: demoSeedSubject,
			Attachments: []FrytoAttachmentSpec{
				// Only kind='other' -> still counts as no-receipt for receipt presence checks.
				frytoAtt("fryto|salman|cleaning", "list", AttachmentKindOther, "لیست اقلام خریداری‌شده انبار", "لیست-اقلام-انبار.jpg", "image/jpeg", 51200, 0),
			},
			ImmediatePayment: frytoImmPay("fryto|salman|cleaning", "petty-salman", &salman, "1600000", "cash", demoTehranInstant(6, 11, 15), nil, nil, demoSeedSubject),
		},
		{
			ID:               demoSeedID("entry", "fryto|salman|platform-fee"),
			Key:              "fryto|salman|platform-fee",
			Type:             EntryTypeOut,
			Title:            "کارمزد پلتفرم سفارش آنلاین سلمان",
			CategorySlug:     "bank-platform-fees",
			EnteredAmount:    "950000",
			OccurredAt:       demoTehranInstant(8, 16, 30),
			MoneyAccountKey:  "market-snappfood",
			SiteID:           &salman,
			UploaderSubject:  demoFinanceSubject,
			ImmediatePayment: frytoImmPay("fryto|salman|platform-fee", "market-snappfood", &salman, "950000", "other", demoTehranInstant(8, 16, 35), demoStrPtr("FEE-SNP-08"), nil, demoFinanceSubject),
		},
		// 15. Tax (nature: tax).
		{
			ID:                  demoSeedID("entry", "fryto|qaren|tax-municipal"),
			Key:                 "fryto|qaren|tax-municipal",
			Type:                EntryTypeOut,
			Title:               "عوارض صنفی و پسماند شعبه قارن",
			CategorySlug:        "municipal-levies",
			EnteredAmount:       "4500000",
			OccurredAt:          demoTehranInstant(5, 13, 0),
			PeriodFrom:          &periodOctStart,
			PeriodTo:            &periodOctEnd,
			MoneyAccountKey:     "bank-saman",
			CounterpartyPartyID: &authorityTax.ID,
			SiteID:              &qaren,
			UploaderSubject:     demoFinanceSubject,
			ImmediatePayment:    frytoImmPay("fryto|qaren|tax-municipal", "bank-saman", &qaren, "4500000", "online_gateway", demoTehranInstant(5, 13, 20), demoStrPtr("TAX-401"), nil, demoFinanceSubject),
		},
		// 16. Assets (nature: assets).
		{
			ID:                  demoSeedID("entry", "fryto|salman|asset-fryer"),
			Key:                 "fryto|salman|asset-fryer",
			Type:                EntryTypeOut,
			Title:               "خرید سرخ‌کن رومیزی شعبه سلمان",
			CategorySlug:        "equipment",
			EnteredAmount:       "32000000",
			OccurredAt:          demoTehranInstant(21, 14, 0),
			DueOn:               demoDatePtr(14),
			MoneyAccountKey:     "bank-saman",
			CounterpartyPartyID: &arta.ID,
			SiteID:              &salman,
			UploaderSubject:     demoFinanceSubject,
			Attachments: []FrytoAttachmentSpec{
				frytoAtt("fryto|salman|asset-fryer", "inv", AttachmentKindReceipt, "فاکتور رسمی تجهیزات آرتا", "فاکتور-تجهیزات-آرتا.pdf", "application/pdf", 310000, 0),
				frytoAtt("fryto|salman|asset-fryer", "war", AttachmentKindOther, "برگه گارانتی ۱۸ ماهه", "برگه-گارانتی.pdf", "application/pdf", 142000, 1),
			},
			ImmediatePayment: frytoImmPay("fryto|salman|asset-fryer", "bank-saman", &salman, "18000000", "bank_transfer", demoTehranInstant(21, 14, 20), demoStrPtr("TRF-ASSET-01"), demoStrPtr("پیش‌پرداخت تجهیز"), demoFinanceSubject),
		},
		// 17. Owner entries (nature: owner, party holds active RoleOwner).
		{
			ID:               demoSeedID("entry", "fryto|qaren|owner-withdrawal"),
			Key:              "fryto|qaren|owner-withdrawal",
			Type:             EntryTypeOut,
			Title:            "برداشت علی‌الحساب شریک شعبه قارن",
			CategorySlug:     "owner-withdrawal",
			EnteredAmount:    "15000000",
			OccurredAt:       demoTehranInstant(6, 15, 0),
			MoneyAccountKey:  "bank-saman",
			PersonPartyID:    &ownerAli.ID,
			SiteID:           &qaren,
			UploaderSubject:  demoFinanceSubject,
			ImmediatePayment: frytoImmPay("fryto|qaren|owner-withdrawal", "bank-saman", &qaren, "15000000", "bank_transfer", demoTehranInstant(6, 15, 10), demoStrPtr("TRF-OWN-OUT"), nil, demoFinanceSubject),
		},
		{
			ID:               demoSeedID("entry", "fryto|salman|owner-contribution"),
			Key:              "fryto|salman|owner-contribution",
			Type:             EntryTypeIn,
			Title:            "آورده نقدی شریک برای سرمایه در گردش سلمان",
			CategorySlug:     "owner-contribution",
			EnteredAmount:    "25000000",
			OccurredAt:       demoTehranInstant(23, 10, 0),
			MoneyAccountKey:  "bank-saman",
			PersonPartyID:    &ownerSara.ID,
			SiteID:           &salman,
			UploaderSubject:  demoFinanceSubject,
			ImmediatePayment: frytoImmPay("fryto|salman|owner-contribution", "bank-saman", &salman, "25000000", "bank_transfer", demoTehranInstant(23, 10, 15), demoStrPtr("TRF-OWN-IN"), nil, demoFinanceSubject),
		},
		// 18. Financing (nature: financing).
		{
			ID:               demoSeedID("entry", "fryto|salman|staff-advance"),
			Key:              "fryto|salman|staff-advance",
			Type:             EntryTypeOut,
			Title:            "مساعده وسط ماه صندوقدار سلمان",
			CategorySlug:     "staff-advance",
			EnteredAmount:    "3000000",
			OccurredAt:       demoTehranInstant(10, 12, 0),
			MoneyAccountKey:  "cash-salman",
			PersonPartyID:    &staffNeda.ID,
			SiteID:           &salman,
			UploaderSubject:  demoFinanceSubject,
			ImmediatePayment: frytoImmPay("fryto|salman|staff-advance", "cash-salman", &salman, "3000000", "cash", demoTehranInstant(10, 12, 10), nil, nil, demoFinanceSubject),
		},
		// 19. Held for others (nature: held_for_others — tips received & payout).
		{
			ID:               demoSeedID("entry", "fryto|qaren|tips-in"),
			Key:              "fryto|qaren|tips-in",
			Type:             EntryTypeIn,
			Title:            "جمع‌آوری انعام مشتریان شعبه قارن",
			CategorySlug:     "tips",
			EnteredAmount:    "2600000",
			OccurredAt:       demoTehranInstant(4, 22, 30),
			MoneyAccountKey:  "tip-qaren",
			SiteID:           &qaren,
			UploaderSubject:  demoSeedSubject,
			ImmediatePayment: frytoImmPay("fryto|qaren|tips-in", "tip-qaren", &qaren, "2600000", "cash", demoTehranInstant(4, 22, 35), nil, nil, demoSeedSubject),
		},
		{
			ID:               demoSeedID("entry", "fryto|salman|tips-in"),
			Key:              "fryto|salman|tips-in",
			Type:             EntryTypeIn,
			Title:            "جمع‌آوری انعام مشتریان شعبه سلمان",
			CategorySlug:     "tips",
			EnteredAmount:    "1900000",
			OccurredAt:       demoTehranInstant(3, 22, 30),
			MoneyAccountKey:  "tip-salman",
			SiteID:           &salman,
			UploaderSubject:  demoSeedSubject,
			ImmediatePayment: frytoImmPay("fryto|salman|tips-in", "tip-salman", &salman, "1900000", "cash", demoTehranInstant(3, 22, 35), nil, nil, demoSeedSubject),
		},
		{
			ID:               demoSeedID("entry", "fryto|qaren|tips-payout"),
			Key:              "fryto|qaren|tips-payout",
			Type:             EntryTypeOut,
			Title:            "پرداخت سهم انعام سرآشپز قارن",
			CategorySlug:     "tips",
			EnteredAmount:    "900000",
			OccurredAt:       demoTehranInstant(1, 21, 0),
			MoneyAccountKey:  "tip-qaren",
			PersonPartyID:    &staffMehdi.ID,
			SiteID:           &qaren,
			UploaderSubject:  demoFinanceSubject,
			ImmediatePayment: frytoImmPay("fryto|qaren|tips-payout", "tip-qaren", &qaren, "900000", "cash", demoTehranInstant(1, 21, 5), nil, nil, demoFinanceSubject),
		},
		// 20. Transfers (type = 'transfer', site_id = nil per DB constraint).
		{
			ID:                demoSeedID("entry", "fryto|transfer|pos-qaren-to-saman"),
			Key:               "fryto|transfer|pos-qaren-to-saman",
			Type:              EntryTypeTransfer,
			Title:             "واریز تسویه کارتخوان قارن به حساب سامان",
			EnteredAmount:     "30000000",
			OccurredAt:        demoTehranInstant(21, 9, 0),
			MoneyAccountKey:   "pos-qaren",
			ToMoneyAccountKey: "bank-saman",
			UploaderSubject:   demoFinanceSubject,
		},
		{
			ID:                demoSeedID("entry", "fryto|transfer|cash-salman-to-mellat"),
			Key:               "fryto|transfer|cash-salman-to-mellat",
			Type:              EntryTypeTransfer,
			Title:             "واریز نقدی صندوق سلمان به کارت ملت",
			EnteredAmount:     "8000000",
			OccurredAt:        demoTehranInstant(5, 16, 0),
			MoneyAccountKey:   "cash-salman",
			ToMoneyAccountKey: "card-mellat",
			UploaderSubject:   demoFinanceSubject,
		},
		{
			ID:                demoSeedID("entry", "fryto|transfer|reimburse-owner-ali"),
			Key:               "fryto|transfer|reimburse-owner-ali",
			Type:              EntryTypeTransfer,
			Title:             "تسویه بخشی از هزینه کارت شخصی امیرحسین رضایی",
			EnteredAmount:     "2500000",
			OccurredAt:        demoTehranInstant(11, 14, 0),
			MoneyAccountKey:   "bank-saman",
			ToMoneyAccountKey: "personal-owner-ali",
			UploaderSubject:   demoFinanceSubject,
		},
		{
			ID:                demoSeedID("entry", "fryto|transfer|reimburse-staff-mehdi"),
			Key:               "fryto|transfer|reimburse-staff-mehdi",
			Type:              EntryTypeTransfer,
			Title:             "بازپرداخت بخشی از خرید کارت شخصی مهدی کریمی",
			EnteredAmount:     "500000",
			OccurredAt:        demoTehranInstant(7, 17, 0),
			MoneyAccountKey:   "cash-qaren",
			ToMoneyAccountKey: "personal-staff-mehdi",
			UploaderSubject:   demoFinanceSubject,
		},
		// 21. Entry list row variants (voided, adjustments, long title, overdue partial, 3 attachments, unlabeled/labeled transfers).
		{
			ID:              demoSeedID("entry", "fryto|qaren|void-out"),
			Key:             "fryto|qaren|void-out",
			Type:            EntryTypeOut,
			Title:           "خرید لغوشده لوازم مصرفی قارن",
			CategorySlug:    "packaging",
			EnteredAmount:   "1750000",
			OccurredAt:      demoTehranInstant(8, 11, 0),
			SiteID:          &qaren,
			UploaderSubject: demoFinanceSubject,
			Void:            true,
			VoidReason:      "ثبت تکراری فاکتور",
		},
		{
			ID:              demoSeedID("entry", "fryto|salman|void-in"),
			Key:             "fryto|salman|void-in",
			Type:            EntryTypeIn,
			Title:           "درآمد لغوشده فروش اشتباهی سلمان",
			CategorySlug:    "other-income",
			EnteredAmount:   "1100000",
			OccurredAt:      demoTehranInstant(7, 15, 0),
			SiteID:          &salman,
			UploaderSubject: demoFinanceSubject,
			Void:            true,
			VoidReason:      "ثبت اشتباه مبلغ در صندوق",
		},
		{
			ID:                demoSeedID("entry", "fryto|transfer|void-cash-qaren-to-saman"),
			Key:               "fryto|transfer|void-cash-qaren-to-saman",
			Type:              EntryTypeTransfer,
			Title:             "انتقال لغوشده صندوق قارن به سامان",
			EnteredAmount:     "4000000",
			OccurredAt:        demoTehranInstant(6, 10, 0),
			MoneyAccountKey:   "cash-qaren",
			ToMoneyAccountKey: "bank-saman",
			UploaderSubject:   demoFinanceSubject,
			Void:              true,
			VoidReason:        "انتقال در بانک انجام نشد",
		},
		{
			ID:                  demoSeedID("entry", "fryto|qaren|adj-in"),
			Key:                 "fryto|qaren|adj-in",
			Type:                EntryTypeAdjustment,
			AdjustmentDirection: EntryTypeIn,
			Title:               "تعدیل تطبیق حساب",
			Notes:               demoStrPtr("مغایرت شمارش صندوق قارن (اضافه صندوق)"),
			EnteredAmount:       "350000",
			OccurredAt:          demoTehranInstant(1, 23, 0),
			MoneyAccountKey:     "cash-qaren",
			SiteID:              &qaren,
			UploaderSubject:     demoFinanceSubject,
		},
		{
			ID:                  demoSeedID("entry", "fryto|salman|adj-out"),
			Key:                 "fryto|salman|adj-out",
			Type:                EntryTypeAdjustment,
			AdjustmentDirection: EntryTypeOut,
			Title:               "تعدیل تطبیق حساب",
			Notes:               demoStrPtr("مغایرت شمارش صندوق سلمان (کسری صندوق)"),
			EnteredAmount:       "250000",
			OccurredAt:          demoTehranInstant(1, 23, 15),
			MoneyAccountKey:     "cash-salman",
			SiteID:              &salman,
			UploaderSubject:     demoFinanceSubject,
		},
		{
			ID:               demoSeedID("entry", "fryto|qaren|long-title-out"),
			Key:              "fryto|qaren|long-title-out",
			Type:             EntryTypeOut,
			Title:            "تعمیر و سرویس کامل تجهیزات برودتی و یخچال‌های صنعتی آشپزخانه مرکزی شعبه قارن در هفته چهارم",
			CategorySlug:     "repairs-maintenance",
			EnteredAmount:    "1850000",
			OccurredAt:       demoTehranInstant(4, 14, 0),
			MoneyAccountKey:  "bank-saman",
			SiteID:           &qaren,
			UploaderSubject:  demoFinanceSubject,
			ImmediatePayment: frytoImmPay("fryto|qaren|long-title-out", "bank-saman", &qaren, "1850000", "bank_transfer", demoTehranInstant(4, 14, 10), demoStrPtr("TRF-LONG-01"), nil, demoFinanceSubject),
		},
		{
			ID:                  demoSeedID("entry", "fryto|salman|overdue-partial-out"),
			Key:                 "fryto|salman|overdue-partial-out",
			Type:                EntryTypeOut,
			Title:               "خرید بسته‌بندی و کارتن برگر سلمان (بخشی پرداخت‌شده و سررسید گذشته)",
			CategorySlug:        "packaging",
			EnteredAmount:       "5000000",
			OccurredAt:          demoTehranInstant(15, 11, 0),
			DueOn:               demoDatePtr(-5),
			MoneyAccountKey:     "bank-saman",
			CounterpartyPartyID: &pack.ID,
			SiteID:              &salman,
			UploaderSubject:     demoFinanceSubject,
			ImmediatePayment:    frytoImmPay("fryto|salman|overdue-partial-out", "bank-saman", &salman, "2000000", "bank_transfer", demoTehranInstant(15, 11, 15), demoStrPtr("TRF-PART-01"), nil, demoFinanceSubject),
		},
		{
			ID:              demoSeedID("entry", "fryto|qaren|three-attachments-out"),
			Key:             "fryto|qaren|three-attachments-out",
			Type:            EntryTypeOut,
			Title:           "تعمیر تجهیزات پخت قارن با سه پیوست",
			CategorySlug:    "repairs-maintenance",
			EnteredAmount:   "2900000",
			OccurredAt:      demoTehranInstant(3, 12, 0),
			MoneyAccountKey: "bank-saman",
			SiteID:          &qaren,
			UploaderSubject: demoFinanceSubject,
			Attachments: []FrytoAttachmentSpec{
				frytoAtt("fryto|qaren|three-attachments-out", "inv", AttachmentKindReceipt, "فاکتور اصلی تعمیرکار", "فاکتور-تعمیرکار.pdf", "application/pdf", 180000, 0),
				frytoAtt("fryto|qaren|three-attachments-out", "before", AttachmentKindOther, "عکس قبل از تعمیر", "عکس-قبل-از-تعمیر.jpg", "image/jpeg", 95000, 1),
				frytoAtt("fryto|qaren|three-attachments-out", "after", AttachmentKindOther, "عکس بعد از تعمیر", "عکس-بعد-از-تعمیر.jpg", "image/jpeg", 98000, 2),
			},
			ImmediatePayment: frytoImmPay("fryto|qaren|three-attachments-out", "bank-saman", &qaren, "2900000", "bank_transfer", demoTehranInstant(3, 12, 10), demoStrPtr("TRF-ATT3-01"), nil, demoFinanceSubject),
		},
		{
			ID:                demoSeedID("entry", "fryto|transfer|unlabeled-owner-sara"),
			Key:               "fryto|transfer|unlabeled-owner-sara",
			Type:              EntryTypeTransfer,
			Title:             "انتقال بین کارت‌های شخصی سارا محمدی (پاسارگاد به پارسیان)",
			EnteredAmount:     "1500000",
			OccurredAt:        demoTehranInstant(2, 16, 0),
			MoneyAccountKey:   "personal-owner-sara-pasargad",
			ToMoneyAccountKey: "personal-owner-sara-parsian",
			UploaderSubject:   demoFinanceSubject,
		},
		{
			ID:                demoSeedID("entry", "fryto|transfer|saman-to-petty-qaren"),
			Key:               "fryto|transfer|saman-to-petty-qaren",
			Type:              EntryTypeTransfer,
			Title:             "شارژ تنخواه آشپزخانه قارن از حساب سامان",
			EnteredAmount:     "3000000",
			OccurredAt:        demoTehranInstant(2, 17, 0),
			MoneyAccountKey:   "bank-saman",
			ToMoneyAccountKey: "petty-qaren",
			UploaderSubject:   demoFinanceSubject,
		},
	}

	// Unposted draft at Salman.
	drafts := []FrytoDraftSpec{
		{
			ID:                  demoSeedID("draft", "fryto|salman|draft-repair"),
			Key:                 "fryto|salman|draft-repair",
			Title:               "پیش‌نویس تعمیر یخچال زیرمیز سلمان",
			CategorySlug:        "repairs-maintenance",
			EnteredAmount:       "3800000",
			Notes:               demoStrPtr("در انتظار تایید فاکتور نهایی تکنسین"),
			OccurredAt:          demoTehranInstant(1, 15, 0),
			DueOn:               demoDatePtr(6),
			MoneyAccountKey:     "bank-saman",
			CounterpartyPartyID: &arta.ID,
			SiteID:              salman,
			UploaderSubject:     demoSeedSubject,
			Step:                1,
		},
	}

	// Standalone payments: spread payment across Qaren & Salman bills, prepayment, and voided + replacement payment.
	chickenW3ID := demoSeedID("entry", "fryto|qaren|chicken-w3")
	chickenW4ID := demoSeedID("entry", "fryto|salman|chicken-w4")
	producePrepayBillID := demoSeedID("entry", "fryto|qaren|produce-prepay-bill")
	produceVoidBillID := demoSeedID("entry", "fryto|salman|produce-void-case")

	proteinIBANID := protein.PaymentDetails[0].ID
	bazaarCardID := bazaar.PaymentDetails[0].ID

	payments := []FrytoPaymentSpec{
		// Spread payment: 12,000,000 Toman allocated to Qaren (8,500,000) + Salman (3,500,000).
		{
			ID:                  demoSeedID("payment", "fryto|spread|protein"),
			Key:                 "fryto|spread|protein",
			Direction:           EntryTypeOut,
			MoneyAccountKey:     "bank-saman",
			CounterpartyPartyID: &protein.ID,
			PaymentDetailID:     &proteinIBANID,
			EnteredAmount:       "12000000",
			PaidAt:              demoTehranInstant(9, 14, 0),
			Method:              "bank_transfer",
			Reference:           demoStrPtr("TRF-SPR-901"),
			Note:                demoStrPtr("پرداخت تجمیعی دو فاکتور قارن و سلمان"),
			ActorSubject:        demoFinanceSubject,
			IdempotencyKey:      "seed:fryto|spread|protein",
			Allocations: []FrytoAllocationSpec{
				{EntryID: chickenW3ID, EnteredAmount: "8500000"},
				{EntryID: chickenW4ID, EnteredAmount: "3500000"},
			},
		},
		// Prepayment: 5,000,000 Toman paid to supplier-bazaar with 2,000,000 allocated (3,000,000 unallocated).
		{
			ID:                  demoSeedID("payment", "fryto|prepayment|bazaar"),
			Key:                 "fryto|prepayment|bazaar",
			Direction:           EntryTypeOut,
			MoneyAccountKey:     "bank-saman",
			SiteID:              &qaren,
			CounterpartyPartyID: &bazaar.ID,
			PaymentDetailID:     &bazaarCardID,
			EnteredAmount:       "5000000",
			PaidAt:              demoTehranInstant(13, 11, 0),
			Method:              "card_to_card",
			Reference:           demoStrPtr("C2C-PREP-301"),
			Note:                demoStrPtr("علی‌الحساب بازار روز با مانده پیش‌پرداخت"),
			ActorSubject:        demoFinanceSubject,
			IdempotencyKey:      "seed:fryto|prepayment|bazaar",
			Allocations: []FrytoAllocationSpec{
				{EntryID: producePrepayBillID, EnteredAmount: "2000000"},
			},
		},
		// Voided payment against Salman produce bill.
		{
			ID:                  demoSeedID("payment", "fryto|voided|produce-salman"),
			Key:                 "fryto|voided|produce-salman",
			Direction:           EntryTypeOut,
			MoneyAccountKey:     "cash-salman",
			SiteID:              &salman,
			CounterpartyPartyID: &bazaar.ID,
			EnteredAmount:       "3400000",
			PaidAt:              demoTehranInstant(11, 12, 0),
			Method:              "cash",
			Reference:           demoStrPtr("CSH-ERR-01"),
			Note:                demoStrPtr("ثبت اشتباه از صندوق به جای کارت بانکی"),
			ActorSubject:        demoSeedSubject,
			IdempotencyKey:      "seed:fryto|voided|produce-salman",
			Allocations: []FrytoAllocationSpec{
				{EntryID: produceVoidBillID, EnteredAmount: "3400000"},
			},
			Voided:     true,
			VoidReason: "مبلغ از کارت بانکی پرداخت شده بود نه صندوق نقدی",
		},
		// Replacement partial payment after voiding the erroneous cash payment.
		{
			ID:                  demoSeedID("payment", "fryto|replacement|produce-salman"),
			Key:                 "fryto|replacement|produce-salman",
			Direction:           EntryTypeOut,
			MoneyAccountKey:     "card-mellat",
			SiteID:              &salman,
			CounterpartyPartyID: &bazaar.ID,
			PaymentDetailID:     &bazaarCardID,
			EnteredAmount:       "2000000",
			PaidAt:              demoTehranInstant(10, 15, 0),
			Method:              "card_to_card",
			Reference:           demoStrPtr("C2C-FIX-02"),
			Note:                demoStrPtr("پرداخت اصلاحی از کارت ملت"),
			ActorSubject:        demoFinanceSubject,
			IdempotencyKey:      "seed:fryto|replacement|produce-salman",
			Allocations: []FrytoAllocationSpec{
				{EntryID: produceVoidBillID, EnteredAmount: "2000000"},
			},
		},
	}

	return entries, drafts, payments
}

func frytoAtt(entryKey, suffix, kind, caption, filename, mediaType string, sizeBytes int64, position int) FrytoAttachmentSpec {
	ext := ""
	for i := len(filename) - 1; i >= 0; i-- {
		if filename[i] == '.' {
			ext = filename[i:]
			break
		}
	}
	return FrytoAttachmentSpec{
		ID:               demoSeedID("attachment", entryKey, suffix),
		Key:              entryKey + "|" + suffix,
		Kind:             kind,
		Caption:          caption,
		ObjectKey:        "seed/fryto/" + demoSeedID("att-obj", entryKey, suffix).String() + "-" + suffix + ext,
		OriginalFilename: filename,
		MediaType:        mediaType,
		SizeBytes:        sizeBytes,
		Position:         position,
	}
}

func frytoImmPay(entryKey, accountKey string, siteID *uuid.UUID, entered, method string, paidAt time.Time, ref, note *string, actor string) *FrytoImmediatePaymentSpec {
	return &FrytoImmediatePaymentSpec{
		ID:              demoSeedID("payment", entryKey, "imm"),
		MoneyAccountKey: accountKey,
		SiteID:          siteID,
		EnteredAmount:   entered,
		Method:          method,
		PaidAt:          paidAt,
		Reference:       ref,
		Note:            note,
		IdempotencyKey:  "seed:" + entryKey + "|imm",
		ActorSubject:    actor,
	}
}

func tehranInstantAt(ref time.Time, daysBack, hour, minute int) time.Time {
	day := ref.AddDate(0, 0, -daysBack)
	return time.Date(day.Year(), day.Month(), day.Day(), hour, minute, 0, 0, demoTehranLocation).UTC()
}

func tehranDateAt(ref time.Time, daysOffset int) time.Time {
	d := ref.AddDate(0, 0, daysOffset)
	return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC)
}

func demoStrPtr(s string) *string { return &s }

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

func (r *demoRNG) intn(n int) int { return int(r.next() % uint64(n)) }

func scopeFixtureIDs(f *FrytoFixture, orgID uuid.UUID) {
	remap := func(id uuid.UUID) uuid.UUID {
		if id == uuid.Nil {
			return uuid.Nil
		}
		return uuid.NewSHA1(orgID, id[:])
	}
	remapPtr := func(id *uuid.UUID) {
		if id != nil && *id != uuid.Nil {
			v := remap(*id)
			*id = v
		}
	}
	for i := range f.Categories {
		f.Categories[i].ID = remap(f.Categories[i].ID)
	}
	for i := range f.Parties {
		f.Parties[i].ID = remap(f.Parties[i].ID)
		for j := range f.Parties[i].PaymentDetails {
			f.Parties[i].PaymentDetails[j].ID = remap(f.Parties[i].PaymentDetails[j].ID)
		}
	}
	for i := range f.Providers {
		f.Providers[i].ID = remap(f.Providers[i].ID)
	}
	for i := range f.MoneyAccounts {
		f.MoneyAccounts[i].ID = remap(f.MoneyAccounts[i].ID)
		remapPtr(f.MoneyAccounts[i].HolderPartyID)
	}
	for i := range f.Entries {
		f.Entries[i].ID = remap(f.Entries[i].ID)
		remapPtr(f.Entries[i].ProviderID)
		remapPtr(f.Entries[i].CounterpartyPartyID)
		remapPtr(f.Entries[i].PersonPartyID)
		for j := range f.Entries[i].Attachments {
			f.Entries[i].Attachments[j].ID = remap(f.Entries[i].Attachments[j].ID)
		}
		if f.Entries[i].ImmediatePayment != nil {
			f.Entries[i].ImmediatePayment.ID = remap(f.Entries[i].ImmediatePayment.ID)
		}
	}
	for i := range f.Drafts {
		f.Drafts[i].ID = remap(f.Drafts[i].ID)
		remapPtr(f.Drafts[i].ProviderID)
		remapPtr(f.Drafts[i].CounterpartyPartyID)
	}
	for i := range f.Payments {
		f.Payments[i].ID = remap(f.Payments[i].ID)
		remapPtr(f.Payments[i].CounterpartyPartyID)
		remapPtr(f.Payments[i].PaymentDetailID)
		for j := range f.Payments[i].Allocations {
			f.Payments[i].Allocations[j].EntryID = remap(f.Payments[i].Allocations[j].EntryID)
		}
	}
}
