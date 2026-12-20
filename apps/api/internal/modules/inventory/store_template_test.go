package inventory

import "testing"

func TestRestaurantTemplateIntegrity(t *testing.T) {
	tmpl := RestaurantTemplate()
	if len(tmpl) != 20 {
		t.Fatalf("len(RestaurantTemplate()) = %d, want 20", len(tmpl))
	}
	seen := make(map[string]bool, len(tmpl))
	roots := 0
	for _, cat := range tmpl {
		if cat.Slug == "" || cat.NameFA == "" || cat.NameEN == "" || cat.Icon == "" {
			t.Fatalf("incomplete template category: %+v", cat)
		}
		if seen[cat.Slug] {
			t.Fatalf("duplicate template slug: %q", cat.Slug)
		}
		if cat.ParentSlug == "" {
			roots++
		} else if !seen[cat.ParentSlug] {
			t.Fatalf("category %q references parent %q before it appears", cat.Slug, cat.ParentSlug)
		}
		seen[cat.Slug] = true
	}
	if roots != 2 {
		t.Fatalf("roots = %d, want 2 (food, non_food)", roots)
	}
}
