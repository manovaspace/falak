package migrations

import (
	"io/fs"
	"regexp"
	"strconv"
	"testing"
)

// knownNumberGaps lists the migration numbers that have no file. They are
// explained in apps/api/docs/migrations.md under "Numbering". A file at one of
// these numbers, or a new missing number, fails the test.
var knownNumberGaps = map[int]bool{77: true, 78: true, 79: true, 88: true, 95: true}

var migrationFileName = regexp.MustCompile(`^(\d{5})_[a-z0-9_]+\.sql$`)

func TestMigrationNumbering(t *testing.T) {
	entries, err := fs.ReadDir(files, ".")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[int]string{}
	latest := 0
	for _, entry := range entries {
		match := migrationFileName.FindStringSubmatch(entry.Name())
		if match == nil {
			continue
		}
		number, err := strconv.Atoi(match[1])
		if err != nil {
			t.Fatal(err)
		}
		if other, ok := seen[number]; ok {
			t.Errorf("duplicate migration number %05d: %s and %s", number, other, entry.Name())
		}
		seen[number] = entry.Name()
		if knownNumberGaps[number] {
			t.Errorf("%s takes number %05d, a known gap; a gap is never reused", entry.Name(), number)
		}
		if number > latest {
			latest = number
		}
	}
	for number := 1; number < latest; number++ {
		if _, ok := seen[number]; !ok && !knownNumberGaps[number] {
			t.Errorf("migration number %05d is missing and is not a known gap", number)
		}
	}
}
