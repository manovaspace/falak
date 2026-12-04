package inventory

import "testing"

// TestStorageFitsIsTheOneRule pins the storage compatibility rule that the manual
// movement path and the receive ValidateReceive port share: a location without a
// capability takes any item, and otherwise the requirement must match exactly.
func TestStorageFitsIsTheOneRule(t *testing.T) {
	cases := []struct {
		capability, requirement string
		want                    bool
	}{
		{"", "icebox", true},
		{"", "ambient", true},
		{"icebox", "icebox", true},
		{"icebox", "ambient", false},
		{"ambient", "fridge", false},
	}
	for _, c := range cases {
		if got := storageFits(c.capability, c.requirement); got != c.want {
			t.Fatalf("storageFits(%q, %q) = %v, want %v", c.capability, c.requirement, got, c.want)
		}
	}
}
