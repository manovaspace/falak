// Command branding seeds and inspects one organization's display name,
// palette, logo and icon. It is the operator path for Fryto's own branding and
// for any later tenant that is provisioned outside the API.
//
//	go run ./cmd/branding set  --org <uuid> --name "Fryto" --primary "#B82132" \
//	  [--accent "#8D1523"] [--logo ./fryto-logo.svg] [--icon ./fryto-app-icon.svg]
//
// Tenant brand files are not kept in this repository; pass the operator's copies.
//
//	go run ./cmd/branding show --org <uuid>
//
// --logo and --icon read the S3_* variables and upload through the same
// validation the HTTP route uses. Without them the command only writes the
// database row.
package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/branding"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/modules/metering"
	"github.com/manovaspace/falak/apps/api/internal/modules/storageobjects"
	"github.com/manovaspace/falak/apps/api/internal/platform/config"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/storage"
	"github.com/manovaspace/orbit-auth/tenancy"
)

const usage = `usage:
  branding set  --org <uuid> --name <display name> --primary <#RRGGBB> [--accent <#RRGGBB>] [--logo <file>] [--icon <file>]
  branding show --org <uuid>`

// The operator writes this actor into updated_by.
const operatorActor = "cmd/branding"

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
	if command != "set" && command != "show" {
		return fmt.Errorf("unknown command %q; use set or show", command)
	}
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	org := flags.String("org", "", "organization UUID")
	name := flags.String("name", "", "display name")
	primary := flags.String("primary", "", "primary color #RRGGBB")
	accent := flags.String("accent", "", "optional accent color #RRGGBB")
	logo := flags.String("logo", "", "optional logo file")
	icon := flags.String("icon", "", "optional icon file")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	if command == "show" && (*name != "" || *primary != "" || *accent != "" || *logo != "" || *icon != "") {
		return errors.New("show accepts only --org")
	}

	orgID, err := parseOrg(*org)
	if err != nil {
		return err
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
	orgCtx := tenancy.WithOrg(ctx, orgID)

	if command == "show" {
		return show(orgCtx, branding.NewStore(db, nil), out)
	}

	displayName, err := branding.NormalizeDisplayName(*name)
	if err != nil {
		return err
	}
	if displayName == nil {
		return errors.New("--name is required")
	}
	if strings.TrimSpace(*primary) == "" {
		return errors.New("--primary is required")
	}
	var accentPtr *string
	if strings.TrimSpace(*accent) != "" {
		value := *accent
		accentPtr = &value
	}
	palette, err := branding.BuildPalette(*primary, accentPtr)
	if err != nil {
		return err
	}

	var objects storage.ObjectStore
	if *logo != "" || *icon != "" {
		objects, err = objectStoreFromEnv(ctx)
		if err != nil {
			return err
		}
	}
	store := branding.NewStore(db, objects)
	if objects != nil {
		lifecycle := storageobjects.New(db, objects, entitlements.NewPostgresStore(db)).WithMeter(storageMeter{})
		store.WithObjectLifecycle(lifecycle)
	}
	record, err := store.Update(orgCtx, branding.UpdateInput{
		DisplayName:       displayName,
		PrimaryColor:      palette.Primary,
		AccentColor:       palette.Accent,
		PrimaryForeground: palette.PrimaryForeground,
		UpdatedBy:         operatorActor,
	})
	if err != nil {
		return err
	}
	for _, upload := range []struct {
		kind branding.AssetKind
		path string
	}{{branding.AssetLogo, *logo}, {branding.AssetIcon, *icon}} {
		if upload.path == "" {
			continue
		}
		data, err := os.ReadFile(upload.path)
		if err != nil {
			return fmt.Errorf("read %s: %w", upload.path, err)
		}
		record, err = store.PutAsset(orgCtx, upload.kind, data, operatorActor)
		if err != nil {
			return fmt.Errorf("upload %s: %w", upload.path, err)
		}
	}
	return printRecord(out, record)
}

type storageMeter struct{}

func (storageMeter) RecordStorageDeltaTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, objectID string, delta int64, eventID string) error {
	return metering.RecordStorageEventTx(ctx, tx, orgID, objectID, eventID, delta)
}

func (storageMeter) SetStorageBaselineTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, total int64, eventID string) error {
	return metering.SetStorageBaselineTx(ctx, tx, orgID, eventID, total)
}

func show(ctx context.Context, store *branding.Store, out io.Writer) error {
	record, err := store.Get(ctx)
	if err != nil {
		return err
	}
	return printRecord(out, record)
}

func printRecord(out io.Writer, record branding.Record) error {
	displayName := ""
	if record.DisplayName != nil {
		displayName = *record.DisplayName
	}
	primary := ""
	if record.PrimaryColor != nil {
		primary = *record.PrimaryColor
	}
	accent := ""
	if record.AccentColor != nil {
		accent = *record.AccentColor
	}
	foreground := ""
	if record.PrimaryForeground != nil {
		foreground = *record.PrimaryForeground
	}
	logo := "unset"
	if record.LogoKey != nil {
		logo = "set"
	}
	icon := "unset"
	if record.IconKey != nil {
		icon = "set"
	}
	updatedAt := ""
	if !record.UpdatedAt.IsZero() {
		updatedAt = record.UpdatedAt.UTC().Format("2006-01-02T15:04:05Z07:00")
	}
	if _, err := fmt.Fprintf(out, "org_id\t%s\ndisplay_name\t%s\nprimary\t%s\naccent\t%s\nprimary_foreground\t%s\nlogo\t%s\nicon\t%s\nupdated_by\t%s\nupdated_at\t%s\n",
		record.OrgID, displayName, primary, accent, foreground, logo, icon, record.UpdatedBy, updatedAt); err != nil {
		return err
	}
	return nil
}

func parseOrg(raw string) (uuid.UUID, error) {
	if strings.TrimSpace(raw) == "" {
		return uuid.Nil, errors.New("--org is required")
	}
	orgID, err := uuid.Parse(raw)
	if err != nil || orgID == uuid.Nil {
		return uuid.Nil, errors.New("--org must be a UUID")
	}
	return orgID, nil
}

func objectStoreFromEnv(ctx context.Context) (storage.ObjectStore, error) {
	cfg := storage.S3Config{
		Endpoint:        strings.TrimSpace(os.Getenv("S3_ENDPOINT")),
		Region:          strings.TrimSpace(os.Getenv("S3_REGION")),
		Bucket:          strings.TrimSpace(os.Getenv("S3_BUCKET")),
		AccessKeyID:     strings.TrimSpace(os.Getenv("S3_ACCESS_KEY_ID")),
		SecretAccessKey: strings.TrimSpace(os.Getenv("S3_SECRET_ACCESS_KEY")),
	}
	if cfg.Endpoint == "" || cfg.Bucket == "" || cfg.AccessKeyID == "" || cfg.SecretAccessKey == "" {
		return nil, errors.New("S3_ENDPOINT, S3_BUCKET, S3_ACCESS_KEY_ID and S3_SECRET_ACCESS_KEY are required for --logo or --icon")
	}
	objects, err := storage.NewS3Store(ctx, cfg)
	if err != nil {
		return nil, err
	}
	if err := objects.Ping(ctx); err != nil {
		return nil, err
	}
	return objects, nil
}
