// Package storageinventory checks source references against private object storage.
package storageinventory

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"path"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/itemlogos"
	"github.com/manovaspace/falak/apps/api/internal/modules/storageobjects"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/storage"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// Reference is metadata supplied by the module that owns a stored object.
type Reference struct {
	Key            string `json:"key"`
	Module         string `json:"module"`
	ResourceType   string `json:"resource_type"`
	ResourceID     string `json:"resource_id"`
	Filename       string `json:"filename"`
	MediaType      string `json:"media_type"`
	RecordedBytes  int64  `json:"recorded_bytes"`
	RecordedSHA256 string `json:"recorded_sha256,omitempty"`
}

// Source reads every retained reference, including removed finance evidence.
type Source interface {
	References(context.Context) ([]Reference, error)
	LogoSlugs(context.Context) ([]string, error)
}

// Registry exposes tenant records without cross-module SQL.
type Registry interface {
	Initialized(context.Context) (bool, error)
	ListObjects(context.Context, uuid.UUID, int32) ([]storageobjects.Object, error)
	ImportTx(context.Context, *sql.Tx, string, storageobjects.Upload) (storageobjects.Ticket, error)
	InitializeTx(context.Context, *sql.Tx, int32) error
}

type Provider interface {
	storage.ObjectStore
	storage.Inspector
	storage.Lister
}

// Object records inspected payload metadata. Differences remain visible in reports.
type Object struct {
	Reference
	Bytes            int64  `json:"bytes"`
	SHA256           string `json:"sha256"`
	StoredMediaType  string `json:"stored_media_type"`
	SizeDiffers      bool   `json:"size_differs"`
	ChecksumDiffers  bool   `json:"checksum_differs"`
	MediaTypeDiffers bool   `json:"media_type_differs"`
}

// RegisteredObject keeps unresolved work and deletion history visible in reports.
type RegisteredObject struct {
	Key      string `json:"key"`
	State    string `json:"state"`
	Bytes    int64  `json:"bytes"`
	Retained bool   `json:"retained"`
}

type Tenant struct {
	RegistryObjects []RegisteredObject `json:"registry_objects"`
	OrgID           uuid.UUID          `json:"org_id"`
	Initialized     bool               `json:"initialized"`
	Objects         []Object           `json:"objects"`
	Bytes           int64              `json:"bytes"`
	Applied         bool               `json:"applied"`
}

type Report struct {
	Tenants     []Tenant `json:"tenants"`
	Blockers    []string `json:"blockers"`
	UnknownKeys []string `json:"unknown_keys"`
}

// Reconciler never changes provider objects. Apply only writes lifecycle records.
type Reconciler struct {
	DB       *sql.DB
	Source   Source
	Registry Registry
	Objects  Provider
	// MaxObjectBytes bounds checksum reads when provider checksums are unavailable.
	MaxObjectBytes int64
}

// Run inventories every tenant before applying any baseline. targets only limits writes.
// orgIDs must include every organization that can own an object in the bucket.
func (r Reconciler) Run(ctx context.Context, orgIDs, targets []uuid.UUID, apply bool) (Report, error) {
	report := Report{}
	if r.Source == nil || r.Registry == nil || r.Objects == nil || len(orgIDs) == 0 {
		return report, errors.New("storage inventory dependencies and organizations are required")
	}
	maxBytes := r.MaxObjectBytes
	if maxBytes <= 0 {
		maxBytes = 64 << 20
	}
	known := map[string]uuid.UUID{}
	sources := map[uuid.UUID][]Reference{}
	registered := map[uuid.UUID]map[string]storageobjects.Object{}
	slugs := map[string][]uuid.UUID{}
	seenOrgs := map[uuid.UUID]bool{}
	for _, id := range orgIDs {
		if id == uuid.Nil || seenOrgs[id] {
			return report, errors.New("organization list contains an invalid or duplicate ID")
		}
		seenOrgs[id] = true
		orgCtx := tenancy.WithOrg(ctx, id)
		refs, err := r.Source.References(orgCtx)
		if err != nil {
			return report, fmt.Errorf("inventory references for %s: %w", id, err)
		}
		sources[id] = refs
		registered[id] = map[string]storageobjects.Object{}
		after := uuid.Nil
		for {
			rows, err := r.Registry.ListObjects(orgCtx, after, 1000)
			if err != nil {
				return report, err
			}
			for _, row := range rows {
				key := row.Ticket.ObjectKey
				if previous, ok := known[key]; ok && previous != id {
					report.Blockers = append(report.Blockers, "registry key has multiple owners: "+key)
				}
				known[key] = id
				registered[id][key] = row
			}
			if len(rows) < 1000 {
				break
			}
			next := rows[len(rows)-1].Ticket.ID
			if next == after {
				return report, errors.New("registry pagination did not advance")
			}
			after = next
		}
		logos, err := r.Source.LogoSlugs(orgCtx)
		if err != nil {
			return report, err
		}
		unique := map[string]bool{}
		for _, slug := range logos {
			if !itemlogos.ValidSlug(slug) {
				report.Blockers = append(report.Blockers, "invalid logo slug: "+slug)
				continue
			}
			if !unique[slug] {
				slugs[slug] = append(slugs[slug], id)
				unique[slug] = true
			}
		}
	}
	// Resolve legacy keys only after ownership is known across every organization.
	for slug, owners := range slugs {
		globalOwners := []uuid.UUID{}
		for _, id := range owners {
			// Registry history prevents a deleted logo from restoring a legacy fallback.
			registryOwnsSlug := false
			for key, row := range registered[id] {
				upload := row.Ticket.Upload
				if upload.SourceModule == "itemlogos" && upload.ResourceID == slug {
					registryOwnsSlug = true
					if row.Retained && row.Ticket.State == "retained" {
						sources[id] = append(sources[id], logoReference(key, slug))
					}
				}
			}
			if registryOwnsSlug {
				continue
			}
			scoped := itemlogos.OrgKey(id, slug)
			_, err := r.Objects.Head(ctx, scoped)
			if err == nil {
				sources[id] = append(sources[id], logoReference(scoped, slug))
				continue
			}
			if !errors.Is(err, storage.ErrNotFound) {
				return report, err
			}
			globalOwners = append(globalOwners, id)
		}
		if len(globalOwners) > 0 {
			key := itemlogos.Key(slug)
			_, err := r.Objects.Head(ctx, key)
			if errors.Is(err, storage.ErrNotFound) {
				for _, id := range globalOwners {
					report.Blockers = append(report.Blockers, fmt.Sprintf("missing logo for %s: %s", id, key))
				}
			} else if err != nil {
				return report, err
			} else if len(owners) != 1 {
				report.Blockers = append(report.Blockers, "shared legacy logo ownership requires resolution: "+key)
			} else {
				sources[globalOwners[0]] = append(sources[globalOwners[0]], logoReference(key, slug))
			}
		}
	}
	for _, id := range orgIDs {
		orgCtx := tenancy.WithOrg(ctx, id)
		initialized, err := r.Registry.Initialized(orgCtx)
		if err != nil {
			return report, err
		}
		tenant := Tenant{OrgID: id, Initialized: initialized, Objects: []Object{}}
		unique := map[string]Reference{}
		for _, ref := range sources[id] {
			if !validReference(ref) {
				report.Blockers = append(report.Blockers, "source reference metadata is invalid: "+ref.Key)
				continue
			}
			if previous, ok := unique[ref.Key]; ok {
				if previous.Module != ref.Module || previous.ResourceType != ref.ResourceType || previous.ResourceID != ref.ResourceID {
					report.Blockers = append(report.Blockers, "object has multiple source references: "+ref.Key)
				}
				continue
			}
			unique[ref.Key] = ref
			if owner, ok := known[ref.Key]; ok && owner != id {
				report.Blockers = append(report.Blockers, "object has multiple tenant owners: "+ref.Key)
				continue
			}
			known[ref.Key] = id
			object, err := r.inspect(orgCtx, ref, maxBytes)
			if errors.Is(err, storage.ErrNotFound) {
				report.Blockers = append(report.Blockers, "missing referenced object: "+ref.Key)
				continue
			}
			if err != nil {
				report.Blockers = append(report.Blockers, fmt.Sprintf("inspect %s: %v", ref.Key, err))
				continue
			}
			if object.SizeDiffers || object.ChecksumDiffers || object.MediaTypeDiffers {
				report.Blockers = append(report.Blockers, "source metadata differs from stored payload: "+ref.Key)
			}
			if row, ok := registered[id][ref.Key]; ok {
				if row.Ticket.State != "retained" || !row.Retained || row.Ticket.Upload.SizeBytes != object.Bytes || row.Ticket.Upload.SHA256 != object.SHA256 || row.Ticket.Upload.SourceModule != ref.Module || row.Ticket.Upload.ResourceType != ref.ResourceType || row.Ticket.Upload.ResourceID != ref.ResourceID {
					report.Blockers = append(report.Blockers, "registry and retained source differ: "+ref.Key)
				}
			} else if initialized {
				report.Blockers = append(report.Blockers, "initialized tenant has an unregistered reference: "+ref.Key)
			}
			if object.Bytes > int64(^uint64(0)>>1)-tenant.Bytes {
				return report, errors.New("storage inventory byte total exceeds bigint")
			}
			tenant.Bytes += object.Bytes
			tenant.Objects = append(tenant.Objects, object)
		}
		for key, row := range registered[id] {
			tenant.RegistryObjects = append(tenant.RegistryObjects, RegisteredObject{Key: key, State: row.Ticket.State, Bytes: row.Ticket.Upload.SizeBytes, Retained: row.Retained})
			if row.Ticket.State == "retained" {
				if _, ok := unique[key]; !ok {
					report.Blockers = append(report.Blockers, "retained registry object has no source reference: "+key)
				}
			}
		}
		sort.Slice(tenant.RegistryObjects, func(i, j int) bool { return tenant.RegistryObjects[i].Key < tenant.RegistryObjects[j].Key })
		sort.Slice(tenant.Objects, func(i, j int) bool { return tenant.Objects[i].Key < tenant.Objects[j].Key })
		report.Tenants = append(report.Tenants, tenant)
	}
	cursor := ""
	cursors := map[string]bool{}
	for {
		page, err := r.Objects.List(ctx, "", cursor, 1000)
		if err != nil {
			return report, err
		}
		for _, object := range page.Objects {
			owner, ok := known[object.Key]
			if !ok {
				report.UnknownKeys = append(report.UnknownKeys, object.Key)
			} else if row, registeredKey := registered[owner][object.Key]; registeredKey && row.Ticket.State == "deleted" {
				report.Blockers = append(report.Blockers, "deleted registry object is still present: "+object.Key)
			}
		}
		if page.NextCursor == "" {
			break
		}
		if page.NextCursor == cursor || cursors[page.NextCursor] {
			return report, errors.New("provider pagination did not advance")
		}
		cursor = page.NextCursor
		cursors[cursor] = true
	}
	sort.Strings(report.UnknownKeys)
	if len(report.UnknownKeys) > 0 {
		report.Blockers = append(report.Blockers, "unidentified bucket objects require ownership review")
	}
	sort.Strings(report.Blockers)
	if !apply || len(report.Blockers) > 0 {
		return report, nil
	}
	if r.DB == nil {
		return report, errors.New("apply requires a database")
	}
	selected := map[uuid.UUID]bool{}
	for _, id := range targets {
		if !seenOrgs[id] {
			return report, errors.New("target organization is outside the inventory")
		}
		selected[id] = true
	}
	for index := range report.Tenants {
		tenant := &report.Tenants[index]
		if len(selected) > 0 && !selected[tenant.OrgID] {
			continue
		}
		if tenant.Initialized {
			continue
		}
		if err := r.apply(ctx, *tenant, registered[tenant.OrgID]); err != nil {
			return report, err
		}
		tenant.Applied = true
	}
	return report, nil
}

func validReference(ref Reference) bool {
	for _, v := range []struct {
		value string
		limit int
	}{{ref.Key, 1024}, {ref.Module, 80}, {ref.ResourceType, 80}, {ref.ResourceID, 200}} {
		if !utf8.ValidString(v.value) || strings.TrimSpace(v.value) == "" || strings.ContainsRune(v.value, 0) || utf8.RuneCountInString(v.value) > v.limit {
			return false
		}
	}
	filename := ref.Filename
	if filename == "" {
		filename = path.Base(ref.Key)
	}
	if !utf8.ValidString(filename) || strings.ContainsRune(filename, 0) || utf8.RuneCountInString(filename) > 255 {
		return false
	}
	if ref.RecordedBytes < 0 || (ref.RecordedSHA256 != "" && len(ref.RecordedSHA256) != 64) {
		return false
	}
	return true
}

func logoReference(key, slug string) Reference {
	return Reference{Key: key, Module: "itemlogos", ResourceType: "logo", ResourceID: slug, Filename: slug + ".svg", MediaType: "image/svg+xml"}
}

func (r Reconciler) inspect(ctx context.Context, ref Reference, maxBytes int64) (Object, error) {
	info, err := r.Objects.Head(ctx, ref.Key)
	if err != nil {
		return Object{}, err
	}
	if info.SizeBytes <= 0 || info.SizeBytes > maxBytes {
		return Object{}, errors.New("object exceeds the configured inspection byte limit or is empty")
	}
	digest := info.SHA256
	if raw, err := hex.DecodeString(digest); err != nil || len(raw) != sha256.Size || digest != hex.EncodeToString(raw) {
		digest = ""
	}
	if digest == "" {
		body, err := r.Objects.Get(ctx, ref.Key)
		if err != nil {
			return Object{}, err
		}
		hash := sha256.New()
		n, readErr := io.Copy(hash, io.LimitReader(body, info.SizeBytes+1))
		closeErr := body.Close()
		if err := errors.Join(readErr, closeErr); err != nil {
			return Object{}, err
		}
		if n != info.SizeBytes {
			return Object{}, errors.New("object size changed during checksum inspection")
		}
		digest = hex.EncodeToString(hash.Sum(nil))
	}
	media := info.MediaType
	if media == "" {
		media = ref.MediaType
	}
	if media == "" {
		media = "application/octet-stream"
	}
	return Object{Reference: ref, Bytes: info.SizeBytes, SHA256: digest, StoredMediaType: media, SizeDiffers: ref.RecordedBytes > 0 && ref.RecordedBytes != info.SizeBytes, ChecksumDiffers: ref.RecordedSHA256 != "" && ref.RecordedSHA256 != digest, MediaTypeDiffers: ref.MediaType != "" && info.MediaType != "" && ref.MediaType != info.MediaType}, nil
}

func (r Reconciler) apply(ctx context.Context, tenant Tenant, registered map[string]storageobjects.Object) error {
	ctx = tenancy.WithOrg(ctx, tenant.OrgID)
	tx, err := database.BeginTx(ctx, r.DB, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	for _, object := range tenant.Objects {
		// Preserved retained rows (for example item-logo uploads created through
		// the managed API) already own their key and were verified above.
		if _, ok := registered[object.Key]; ok {
			continue
		}
		filename := object.Filename
		if filename == "" {
			filename = path.Base(object.Key)
		}
		fingerprint := sha256.Sum256([]byte("legacy\x00" + object.Key + "\x00" + object.SHA256))
		op := sha256.Sum256([]byte(object.Key))
		_, err := r.Registry.ImportTx(ctx, tx, object.Key, storageobjects.Upload{OperationID: "legacy:" + hex.EncodeToString(op[:]), InputFingerprint: hex.EncodeToString(fingerprint[:]), SourceModule: object.Module, ResourceType: object.ResourceType, ResourceID: object.ResourceID, Filename: filename, MediaType: object.StoredMediaType, SizeBytes: object.Bytes, SHA256: object.SHA256})
		if err != nil {
			return err
		}
	}
	if err := r.Registry.InitializeTx(ctx, tx, 1); err != nil {
		return err
	}
	return tx.Commit()
}
