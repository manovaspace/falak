package main

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/manovaspace/fryto-ops/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/config"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/migrations"
	"github.com/manovaspace/fryto-ops/apps/api/internal/testutil"
)

func TestCommandRoundTrip(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	store := entitlements.NewPostgresStore(db)
	orgID := config.DefaultOrganizationID.String()
	ctx := context.Background()

	var out bytes.Buffer
	if err := runCommand(ctx, store, "disable", orgID, "inventory", &out); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := runCommand(ctx, store, "list", orgID, "inventory", &out); err != nil {
		t.Fatal(err)
	}
	if line := out.String(); !strings.Contains(line, "\tinventory\tfalse") {
		t.Fatalf("list after disable = %q, want one disabled inventory row", line)
	}

	out.Reset()
	if err := runCommand(ctx, store, "enable", orgID, "inventory", &out); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := runCommand(ctx, store, "enable", orgID, "inventory", &out); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := runCommand(ctx, store, "list", orgID, "inventory", &out); err != nil {
		t.Fatal(err)
	}
	if lines := strings.Split(strings.TrimSpace(out.String()), "\n"); len(lines) != 1 || !strings.Contains(lines[0], "\tinventory\ttrue") {
		t.Fatalf("list after enable = %q, want one enabled inventory row", out.String())
	}

	out.Reset()
	if err := runCommand(ctx, store, "list", orgID, "", &out); err != nil {
		t.Fatal(err)
	}
	if lines := strings.Split(strings.TrimSpace(out.String()), "\n"); len(lines) != 2 {
		t.Fatalf("list rows = %d, want one per module: %q", len(lines), out.String())
	}
}

// TestCommandRecordsOperatorActor proves the command names the unix operator in
// the audit row, because the command is not an HTTP request with a subject.
func TestCommandRecordsOperatorActor(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	store := entitlements.NewPostgresStore(db)
	ctx := context.Background()
	orgID := config.DefaultOrganizationID

	var out bytes.Buffer
	if err := runCommand(ctx, store, "disable", orgID.String(), "finance", &out); err != nil {
		t.Fatal(err)
	}
	var actor string
	if err := db.QueryRow(`SELECT actor_subject FROM identity.iam_audit WHERE org_id=$1 AND action='module.disabled' AND target_id='finance'`, orgID).Scan(&actor); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(actor, "operator:") || actor == "operator:" {
		t.Fatalf("module audit actor = %q, want operator:<unix user>", actor)
	}
}

func TestCommandUnknownModuleListsValidModules(t *testing.T) {
	err := runCommand(context.Background(), nil, "enable", config.DefaultOrganizationID.String(), "reports", &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "valid modules: inventory, finance") {
		t.Fatalf("error = %v, want the valid module list", err)
	}
}

func TestCommandRequiresOrganizationAndModule(t *testing.T) {
	if err := runCommand(context.Background(), nil, "enable", "", "inventory", &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "--org") {
		t.Fatalf("missing org error = %v", err)
	}
	if err := runCommand(context.Background(), nil, "disable", config.DefaultOrganizationID.String(), "", &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "--module") {
		t.Fatalf("missing module error = %v", err)
	}
}
