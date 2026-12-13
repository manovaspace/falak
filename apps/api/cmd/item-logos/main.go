// Command item-logos uploads the food and ingredient logo set to the
// environment's object storage. It reads the S3_* variables and the optional
// DEFAULT_ORG_ID from the environment; uploads use the organization prefix.
//
//	go run ./cmd/item-logos sync -dir <folder with <slug>.svg files>
//
// Every file is validated against the style rules before anything is uploaded,
// and each upload is read back and compared.
package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/modules/inventory"
	"github.com/manovaspace/falak/apps/api/internal/modules/itemlogos"
	"github.com/manovaspace/falak/apps/api/internal/modules/storageobjects"
	"github.com/manovaspace/falak/apps/api/internal/platform/config"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/storage"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func main() {
	if len(os.Args) < 2 || os.Args[1] != "sync" {
		fmt.Fprintln(os.Stderr, "usage: item-logos sync -dir <folder>")
		os.Exit(2)
	}
	flags := flag.NewFlagSet("sync", flag.ExitOnError)
	dir := flags.String("dir", "", "folder containing <slug>.svg files")
	_ = flags.Parse(os.Args[2:])
	if *dir == "" {
		log.Fatal("-dir is required")
	}
	orgID, err := config.RequiredOrganizationIDFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	ctx := tenancy.WithOrg(context.Background(), orgID)
	if err := sync(ctx, *dir); err != nil {
		log.Fatal(err)
	}
}

func sync(ctx context.Context, dir string) error {
	logos, err := readLogos(dir)
	if err != nil {
		return err
	}
	objects, bucket, err := objectStoreFromEnv(ctx)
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
	lifecycle := storageobjects.New(db, objects, entitlements.NewPostgresStore(db)).WithMeter(storageMeter{})
	store := itemlogos.NewStore(db, objects, inventory.NewPostgresStore(db, nil), lifecycle)
	for _, logo := range logos {
		if err := store.Put(ctx, logo.slug, logo.data); err != nil {
			return err
		}
		stored, err := store.Open(ctx, logo.slug)
		if err != nil {
			return fmt.Errorf("read back %s: %w", logo.slug, err)
		}
		var got bytes.Buffer
		_, copyErr := got.ReadFrom(stored)
		_ = stored.Close()
		if copyErr != nil || !bytes.Equal(got.Bytes(), logo.data) {
			return fmt.Errorf("read back %s: stored bytes differ from the source", logo.slug)
		}
	}
	log.Printf("uploaded and verified %d item logos in bucket %s under %s", len(logos), bucket, itemlogos.KeyPrefix)
	return nil
}

type logo struct {
	slug string
	data []byte
}

// readLogos validates every file first, so a bad file uploads nothing.
func readLogos(dir string) ([]logo, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read logo folder: %w", err)
	}
	var logos []logo
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".svg") {
			continue
		}
		slug := strings.TrimSuffix(entry.Name(), ".svg")
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", entry.Name(), err)
		}
		if err := itemlogos.ValidateSVG(data); err != nil {
			return nil, fmt.Errorf("%s: %w", entry.Name(), err)
		}
		if !itemlogos.ValidSlug(slug) {
			return nil, fmt.Errorf("%s: file name is not a valid slug", entry.Name())
		}
		logos = append(logos, logo{slug: slug, data: data})
	}
	if len(logos) == 0 {
		return nil, fmt.Errorf("no .svg logos in %s", dir)
	}
	return logos, nil
}

func objectStoreFromEnv(ctx context.Context) (storage.ObjectStore, string, error) {
	cfg := storage.S3Config{
		Endpoint:        strings.TrimSpace(os.Getenv("S3_ENDPOINT")),
		Region:          strings.TrimSpace(os.Getenv("S3_REGION")),
		Bucket:          strings.TrimSpace(os.Getenv("S3_BUCKET")),
		AccessKeyID:     strings.TrimSpace(os.Getenv("S3_ACCESS_KEY_ID")),
		SecretAccessKey: strings.TrimSpace(os.Getenv("S3_SECRET_ACCESS_KEY")),
	}
	if cfg.Endpoint == "" || cfg.Bucket == "" || cfg.AccessKeyID == "" || cfg.SecretAccessKey == "" {
		return nil, "", fmt.Errorf("S3_ENDPOINT, S3_BUCKET, S3_ACCESS_KEY_ID and S3_SECRET_ACCESS_KEY are required")
	}
	objects, err := storage.NewS3Store(ctx, cfg)
	if err != nil {
		return nil, "", err
	}
	if err := objects.Ping(ctx); err != nil {
		return nil, "", err
	}
	return objects, cfg.Bucket, nil
}
