package migrations_test

import (
	"testing"

	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/migrations"
	"github.com/manovaspace/fryto-ops/apps/api/internal/testutil"
)

// TestFrytoNormNormalisesSearchText exercises the SQL normalisation function on
// a disposable database. It skips unless FRYTO_TEST_DATABASE_URL points at a
// database whose name ends in _test and FRYTO_TEST_ALLOW_DB_RESET=true.
func TestFrytoNormNormalisesSearchText(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name  string
		query string
	}{
		{
			name:  "arabic yeh matches persian yeh",
			query: `SELECT fryto_norm('علي') = fryto_norm('علی')`,
		},
		{
			name:  "arabic kaf matches persian kaf",
			query: `SELECT fryto_norm('كيك') = fryto_norm('کیک')`,
		},
		{
			name:  "zwnj is ignored",
			query: `SELECT fryto_norm(U&'می\200Cوه') = fryto_norm(U&'میوه')`,
		},
		{
			name:  "tatweel and diacritics are ignored",
			query: `SELECT fryto_norm(U&'م\0640ح\064Eمد') = fryto_norm(U&'محمد')`,
		},
		{
			name:  "persian digits match ascii",
			query: `SELECT fryto_norm('۱۲۳') = '123'`,
		},
		{
			name:  "arabic-indic digits match ascii",
			query: `SELECT fryto_norm('١٢٣') = '123'`,
		},
		{
			name:  "alef madda normalises to bare alef",
			query: `SELECT fryto_norm('آب پرتقال') = 'اب پرتقال'`,
		},
		{
			name:  "bare alef query finds alef madda text",
			query: `SELECT fryto_norm('آب پرتقال') LIKE '%' || fryto_norm('اب پرتقال') || '%'`,
		},
		{
			name:  "similarity finds a typo",
			query: `SELECT similarity(fryto_norm('آب پرتقال'), fryto_norm('آب پرتغال')) > 0.3`,
		},
		{
			name:  "latin diacritics fold to ascii",
			query: `SELECT fryto_norm('Café') = 'cafe'`,
		},
		{
			name:  "whitespace collapses",
			query: `SELECT fryto_norm('  آب   پرتقال  ') = 'اب پرتقال'`,
		},
		{
			name:  "function is immutable",
			query: `SELECT provolatile = 'i' FROM pg_proc WHERE oid = 'fryto_norm(text)'::regprocedure`,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var ok bool
			if err := db.QueryRow(test.query).Scan(&ok); err != nil {
				t.Fatal(err)
			}
			if !ok {
				t.Fatalf("assertion failed: %s", test.query)
			}
		})
	}
}
