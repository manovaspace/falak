package migrations_test

import (
	"testing"

	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
)

// TestSearchNormNormalisesSearchText exercises the SQL normalisation function on
// a disposable database. It skips unless FALAK_TEST_DATABASE_URL points at a
// database whose name ends in _test and FALAK_TEST_ALLOW_DB_RESET=true.
func TestSearchNormNormalisesSearchText(t *testing.T) {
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
			query: `SELECT search_norm('علي') = search_norm('علی')`,
		},
		{
			name:  "arabic kaf matches persian kaf",
			query: `SELECT search_norm('كيك') = search_norm('کیک')`,
		},
		{
			name:  "zwnj is ignored",
			query: `SELECT search_norm(U&'می\200Cوه') = search_norm(U&'میوه')`,
		},
		{
			name:  "tatweel and diacritics are ignored",
			query: `SELECT search_norm(U&'م\0640ح\064Eمد') = search_norm(U&'محمد')`,
		},
		{
			name:  "persian digits match ascii",
			query: `SELECT search_norm('۱۲۳') = '123'`,
		},
		{
			name:  "arabic-indic digits match ascii",
			query: `SELECT search_norm('١٢٣') = '123'`,
		},
		{
			name:  "alef madda normalises to bare alef",
			query: `SELECT search_norm('آب پرتقال') = 'اب پرتقال'`,
		},
		{
			name:  "bare alef query finds alef madda text",
			query: `SELECT search_norm('آب پرتقال') LIKE '%' || search_norm('اب پرتقال') || '%'`,
		},
		{
			name:  "similarity finds a typo",
			query: `SELECT similarity(search_norm('آب پرتقال'), search_norm('آب پرتغال')) > 0.3`,
		},
		{
			name:  "latin diacritics fold to ascii",
			query: `SELECT search_norm('Café') = 'cafe'`,
		},
		{
			name:  "whitespace collapses",
			query: `SELECT search_norm('  آب   پرتقال  ') = 'اب پرتقال'`,
		},
		{
			name:  "function is immutable",
			query: `SELECT provolatile = 'i' FROM pg_proc WHERE oid = 'search_norm(text)'::regprocedure`,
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
