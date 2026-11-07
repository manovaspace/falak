// Command entitlements is the operator switch for an organization's modules.
// It is deliberately not an HTTP route: billing will drive the same rows later.
package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/user"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/platform/config"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/iamaudit"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
)

const usage = `usage:
  entitlements enable  --org <uuid> --module <inventory|finance|people>
  entitlements disable --org <uuid> --module <inventory|finance|people>
  entitlements list    [--org <uuid>] [--module <inventory|finance|people>]`

// moduleStore is the part of the Postgres store this command uses.
type moduleStore interface {
	Enable(ctx context.Context, orgID uuid.UUID, module entitlements.Module, actor string) error
	Disable(ctx context.Context, orgID uuid.UUID, module entitlements.Module, actor string) error
	List(ctx context.Context, orgID *uuid.UUID, module *entitlements.Module) ([]entitlements.Record, error)
}

func main() {
	if err := run(context.Background(), os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	command := args[0]
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	org := flags.String("org", "", "organization UUID")
	module := flags.String("module", "", "module name")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	if command != "enable" && command != "disable" && command != "list" {
		return fmt.Errorf("unknown command %q; use enable, disable, or list", command)
	}
	databaseURL, err := config.DatabaseURLFromEnv()
	if err != nil {
		return err
	}
	db, err := database.Open(ctx, databaseURL)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	if err := migrations.EnsureCurrent(db); err != nil {
		return err
	}
	return runCommand(ctx, entitlements.NewPostgresStore(db), command, *org, *module, out)
}

// runCommand is the testable part: validation, the store call and the output.
func runCommand(ctx context.Context, store moduleStore, command, rawOrg, rawModule string, out io.Writer) error {
	switch command {
	case "enable", "disable":
		orgID, err := parseOrg(rawOrg)
		if err != nil {
			return err
		}
		module, err := parseRequiredModule(rawModule)
		if err != nil {
			return err
		}
		if command == "enable" {
			err = store.Enable(ctx, orgID, module, operatorActor())
		} else {
			err = store.Disable(ctx, orgID, module, operatorActor())
		}
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(out, "%s\t%s\t%t\t%s\n", orgID, module, command == "enable", ""); err != nil {
			return err
		}
		return nil

	case "list":
		var orgFilter *uuid.UUID
		if rawOrg != "" {
			orgID, err := parseOrg(rawOrg)
			if err != nil {
				return err
			}
			orgFilter = &orgID
		}
		var moduleFilter *entitlements.Module
		if rawModule != "" {
			module, err := entitlements.ParseModule(rawModule)
			if err != nil {
				return err
			}
			moduleFilter = &module
		}
		records, err := store.List(ctx, orgFilter, moduleFilter)
		if err != nil {
			return err
		}
		for _, record := range records {
			if _, err := fmt.Fprintf(out, "%s\t%s\t%t\t%s\n", record.OrgID, record.Module, record.Enabled, formatValidUntil(record.ValidUntil)); err != nil {
				return err
			}
		}
		return nil

	default:
		return fmt.Errorf("unknown command %q; use enable, disable, or list", command)
	}
}

// operatorActor names the unix operator who ran the command. The audit row is
// the only record of who toggled a module; a missing account is still a named
// actor.
func operatorActor() string {
	name := ""
	if current, err := user.Current(); err == nil {
		name = current.Username
	}
	if name == "" {
		name = os.Getenv("USER")
	}
	if name == "" {
		name = os.Getenv("LOGNAME")
	}
	if name == "" {
		name = "unknown"
	}
	return iamaudit.ActorOperatorPrefix + name
}

func parseOrg(raw string) (uuid.UUID, error) {
	if raw == "" {
		return uuid.Nil, errors.New("--org is required")
	}
	orgID, err := uuid.Parse(raw)
	if err != nil || orgID == uuid.Nil {
		return uuid.Nil, errors.New("--org must be a UUID")
	}
	return orgID, nil
}

func parseRequiredModule(raw string) (entitlements.Module, error) {
	if raw == "" {
		return "", fmt.Errorf("--module is required; valid modules: %s", entitlements.ValidModuleList())
	}
	return entitlements.ParseModule(raw)
}

func formatValidUntil(validUntil sql.NullTime) string {
	if !validUntil.Valid {
		return ""
	}
	return validUntil.Time.UTC().Format(time.RFC3339)
}
