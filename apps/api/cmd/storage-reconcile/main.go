// Command storage-reconcile reports object ownership and imports storage baselines.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/metering"
	"github.com/manovaspace/falak/apps/api/internal/modules/provisioning"
	"github.com/manovaspace/falak/apps/api/internal/modules/storageobjects"
	"github.com/manovaspace/falak/apps/api/internal/platform/config"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/storage"
	"github.com/manovaspace/falak/apps/api/internal/storageinventory"
)

type options struct {
	apply    bool
	org      uuid.UUID
	maxBytes int64
	timeout  time.Duration
}

func parse(args []string) (options, error) {
	var o options
	f := flag.NewFlagSet("storage-reconcile", flag.ContinueOnError)
	f.SetOutput(io.Discard)
	f.BoolVar(&o.apply, "apply", false, "import inspected objects and initialize storage")
	org := f.String("org", "", "limit writes to one organization UUID")
	f.Int64Var(&o.maxBytes, "max-object-bytes", 64<<20, "maximum payload size for inspection")
	f.DurationVar(&o.timeout, "timeout", 30*time.Minute, "maximum command duration")
	if err := f.Parse(args); err != nil {
		return o, err
	}
	if f.NArg() != 0 || o.maxBytes < 1 || o.maxBytes >= int64(^uint64(0)>>1) || o.timeout <= 0 {
		return o, errors.New("invalid reconciliation options")
	}
	if *org != "" {
		id, err := uuid.Parse(*org)
		if err != nil || id == uuid.Nil {
			return o, errors.New("-org must be a nonzero UUID")
		}
		o.org = id
	}
	return o, nil
}
func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func run(args []string, out io.Writer) error {
	o, err := parse(args)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), o.timeout)
	defer cancel()
	url, err := config.DatabaseURLFromEnv()
	if err != nil {
		return err
	}
	db, err := database.Open(ctx, url)
	if err != nil {
		return errors.New("storage reconciliation database connection failed")
	}
	defer func() { _ = db.Close() }()
	if err := migrations.EnsureCurrent(db); err != nil {
		return errors.New("database schema is not current; run migrations before reconciliation")
	}
	cfg := storage.S3Config{Endpoint: strings.TrimSpace(os.Getenv("S3_ENDPOINT")), Region: strings.TrimSpace(os.Getenv("S3_REGION")), Bucket: strings.TrimSpace(os.Getenv("S3_BUCKET")), AccessKeyID: strings.TrimSpace(os.Getenv("S3_ACCESS_KEY_ID")), SecretAccessKey: strings.TrimSpace(os.Getenv("S3_SECRET_ACCESS_KEY"))}
	if cfg.Endpoint == "" || cfg.Bucket == "" || cfg.AccessKeyID == "" || cfg.SecretAccessKey == "" {
		return errors.New("S3_ENDPOINT, S3_BUCKET, S3_ACCESS_KEY_ID and S3_SECRET_ACCESS_KEY are required")
	}
	objects, err := storage.NewS3Store(ctx, cfg)
	if err != nil {
		return errors.New("object storage configuration failed")
	}
	if err := objects.Ping(ctx); err != nil {
		return errors.New("object storage bucket is unavailable")
	}
	orgs, err := provisioning.NewStore(db, nil, "").ListOrgIDs(ctx)
	if err != nil {
		return errors.New("organization inventory failed")
	}
	var targets []uuid.UUID
	if o.org != uuid.Nil {
		targets = []uuid.UUID{o.org}
	}
	registry := storageobjects.New(db, objects, nil).WithMeter(storageMeter{})
	report, err := (storageinventory.Reconciler{DB: db, Source: storageinventory.NewModuleSources(db, objects), Registry: registry, Objects: objects, MaxObjectBytes: o.maxBytes}).Run(ctx, orgs, targets, o.apply)
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(out)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(report); err != nil {
		return err
	}
	if len(report.Blockers) > 0 {
		return errors.New("storage reconciliation found blockers; no baseline was applied")
	}
	return nil
}

type storageMeter struct{}

func (storageMeter) RecordStorageDeltaTx(ctx context.Context, tx *sql.Tx, org uuid.UUID, object string, delta int64, event string) error {
	return metering.RecordStorageEventTx(ctx, tx, org, object, event, delta)
}
func (storageMeter) SetStorageBaselineTx(ctx context.Context, tx *sql.Tx, org uuid.UUID, total int64, event string) error {
	return metering.SetStorageBaselineTx(ctx, tx, org, event, total)
}
