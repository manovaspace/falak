package config

import "testing"

func TestVercelFromEnv(t *testing.T) {
	t.Setenv("VERCEL_TOKEN", "")
	t.Setenv("VERCEL_PROJECT_ID", "")
	t.Setenv("VERCEL_TEAM_ID", "")
	tok, proj, team, err := VercelFromEnv()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tok != "" || proj != "" || team != "" {
		t.Fatalf("expected empty values, got %q %q %q", tok, proj, team)
	}

	t.Setenv("VERCEL_TOKEN", "tok")
	if _, _, _, err := VercelFromEnv(); err == nil {
		t.Fatal("expected error when only VERCEL_TOKEN is set")
	}

	t.Setenv("VERCEL_PROJECT_ID", "prj_1")
	t.Setenv("VERCEL_TEAM_ID", "team_1")
	tok, proj, team, err = VercelFromEnv()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tok != "tok" || proj != "prj_1" || team != "team_1" {
		t.Fatalf("got %q %q %q, want tok prj_1 team_1", tok, proj, team)
	}
}
