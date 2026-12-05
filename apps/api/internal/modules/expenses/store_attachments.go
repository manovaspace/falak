package expenses

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

const attachmentSummaryLateral = ` LEFT JOIN LATERAL (` +
	`SELECT COUNT(*)::int AS attachment_count,` +
	` COALESCE(BOOL_OR(a.kind = 'receipt'), false) AS has_receipt,` +
	` (ARRAY_AGG(a.original_filename ORDER BY a.position ASC, a.created_at ASC, a.id ASC))[1] AS first_filename,` +
	` (ARRAY_AGG(a.media_type ORDER BY a.position ASC, a.created_at ASC, a.id ASC))[1] AS first_media_type,` +
	` (ARRAY_AGG(a.size_bytes ORDER BY a.position ASC, a.created_at ASC, a.id ASC))[1] AS first_size_bytes,` +
	` (ARRAY_AGG(a.object_key ORDER BY a.position ASC, a.created_at ASC, a.id ASC))[1] AS first_object_key` +
	` FROM expenses.attachments a` +
	` WHERE a.org_id=r.org_id AND a.owner_type='entry' AND a.owner_id=r.id AND a.removed_at IS NULL` +
	`) att ON TRUE`

func attachmentFromSQLCRow(
	id uuid.UUID,
	ownerType string,
	ownerID uuid.UUID,
	kind string,
	caption sql.NullString,
	objectKey, originalFilename, mediaType string,
	sizeBytes int64,
	sha256Val sql.NullString,
	position int32,
	createdAt sql.NullTime,
	createdBy string,
) Attachment {
	return Attachment{
		ID:               id.String(),
		OwnerType:        ownerType,
		OwnerID:          ownerID.String(),
		Kind:             kind,
		Caption:          optionalStringPointer(caption),
		OriginalFilename: originalFilename,
		MediaType:        mediaType,
		SizeBytes:        sizeBytes,
		SHA256:           optionalStringPointer(sha256Val),
		Position:         int(position),
		CreatedAt:        createdAt.Time.UTC(),
		CreatedBySubject: createdBy,
		ObjectKey:        objectKey,
	}
}

func normalizeAttachmentOwnerType(ownerType string) string {
	if strings.TrimSpace(ownerType) == "" {
		return AttachmentOwnerEntry
	}
	return ownerType
}

func (s *PostgresStore) CountAttachments(ctx context.Context, ownerType string, ownerID uuid.UUID) (int, error) {
	orgID := tenancy.MustOrg(ctx)
	count, err := s.queries.CountActiveAttachmentsByOwner(ctx, sqlcgen.CountActiveAttachmentsByOwnerParams{
		OrgID:     orgID,
		OwnerType: normalizeAttachmentOwnerType(ownerType),
		OwnerID:   ownerID,
	})
	return int(count), err
}

func (s *PostgresStore) GetAttachment(ctx context.Context, ownerType string, ownerID, attachmentID uuid.UUID) (Attachment, error) {
	orgID := tenancy.MustOrg(ctx)
	row, err := s.queries.GetAttachment(ctx, sqlcgen.GetAttachmentParams{
		OrgID:     orgID,
		OwnerType: normalizeAttachmentOwnerType(ownerType),
		OwnerID:   ownerID,
		ID:        attachmentID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return Attachment{}, ErrAttachmentNotFound
	}
	if err != nil {
		return Attachment{}, err
	}
	return attachmentFromSQLCRow(
		row.ID, row.OwnerType, row.OwnerID, row.Kind, row.Caption,
		row.ObjectKey, row.OriginalFilename, row.MediaType, row.SizeBytes,
		row.Sha256, row.Position, sql.NullTime{Time: row.CreatedAt, Valid: true}, row.CreatedBySubject,
	), nil
}

func (s *PostgresStore) AddAttachment(ctx context.Context, insert AttachmentInsert, draftOnly bool) (Attachment, error) {
	orgID := tenancy.MustOrg(ctx)
	ownerType := normalizeAttachmentOwnerType(insert.OwnerType)
	insert.OwnerType = ownerType
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Attachment{}, err
	}
	defer func() { _ = tx.Rollback() }()

	if err := lockAttachmentOwnerTx(ctx, tx, orgID, ownerType, insert.OwnerID, draftOnly); err != nil {
		return Attachment{}, err
	}
	queries := s.queries.WithTx(tx)
	activeCount, err := queries.CountActiveAttachmentsByOwner(ctx, sqlcgen.CountActiveAttachmentsByOwnerParams{
		OrgID:     orgID,
		OwnerType: insert.OwnerType,
		OwnerID:   insert.OwnerID,
	})
	if err != nil {
		return Attachment{}, err
	}
	if activeCount >= MaxAttachmentsPerOwner {
		return Attachment{}, ErrAttachmentLimitReached
	}
	if s.limits != nil {
		if err := s.limits.AdmitTx(ctx, tx, orgID, planlimits.MeterStorageBytes, insert.SizeBytes, StorageBytesUsage); err != nil {
			return Attachment{}, err
		}
	}
	att, err := insertAttachmentTx(ctx, queries, orgID, insert)
	if err != nil {
		return Attachment{}, err
	}
	if err := tx.Commit(); err != nil {
		return Attachment{}, err
	}
	return att, nil
}

func (s *PostgresStore) UpdateAttachment(ctx context.Context, update AttachmentUpdate, draftOnly bool) (Attachment, error) {
	orgID := tenancy.MustOrg(ctx)
	ownerType := normalizeAttachmentOwnerType(update.OwnerType)
	update.OwnerType = ownerType
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return Attachment{}, err
	}
	defer func() { _ = tx.Rollback() }()

	if err := lockAttachmentOwnerTx(ctx, tx, orgID, ownerType, update.OwnerID, draftOnly); err != nil {
		return Attachment{}, err
	}
	att, err := updateAttachmentTx(ctx, s.queries.WithTx(tx), orgID, update)
	if err != nil {
		return Attachment{}, err
	}
	if err := tx.Commit(); err != nil {
		return Attachment{}, err
	}
	return att, nil
}

// updateAttachmentTx applies the fields the update sets. When it sets none it
// only reads the attachment, so an empty update never writes the row.
func updateAttachmentTx(ctx context.Context, queries *sqlcgen.Queries, orgID uuid.UUID, update AttachmentUpdate) (Attachment, error) {
	if !update.SetCaption && update.Kind == nil && update.Position == nil {
		row, err := queries.GetAttachment(ctx, sqlcgen.GetAttachmentParams{
			OrgID:     orgID,
			OwnerType: update.OwnerType,
			OwnerID:   update.OwnerID,
			ID:        update.ID,
		})
		if errors.Is(err, sql.ErrNoRows) {
			return Attachment{}, ErrAttachmentNotFound
		}
		if err != nil {
			return Attachment{}, err
		}
		return attachmentFromSQLCRow(
			row.ID, row.OwnerType, row.OwnerID, row.Kind, row.Caption,
			row.ObjectKey, row.OriginalFilename, row.MediaType, row.SizeBytes,
			row.Sha256, row.Position, sql.NullTime{Time: row.CreatedAt, Valid: true}, row.CreatedBySubject,
		), nil
	}

	var position sql.NullInt32
	if update.Position != nil {
		position = sql.NullInt32{Int32: int32(*update.Position), Valid: true}
	}
	row, err := queries.UpdateAttachmentFields(ctx, sqlcgen.UpdateAttachmentFieldsParams{
		SetCaption: update.SetCaption,
		Caption:    nullString(update.Caption),
		Kind:       nullString(update.Kind),
		Position:   position,
		OrgID:      orgID,
		OwnerType:  update.OwnerType,
		OwnerID:    update.OwnerID,
		ID:         update.ID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return Attachment{}, ErrAttachmentNotFound
	}
	if err != nil {
		return Attachment{}, err
	}
	return attachmentFromSQLCRow(
		row.ID, row.OwnerType, row.OwnerID, row.Kind, row.Caption,
		row.ObjectKey, row.OriginalFilename, row.MediaType, row.SizeBytes,
		row.Sha256, row.Position, sql.NullTime{Time: row.CreatedAt, Valid: true}, row.CreatedBySubject,
	), nil
}

func (s *PostgresStore) RemoveAttachment(ctx context.Context, ownerType string, ownerID, attachmentID uuid.UUID, actor string, draftOnly bool) (*string, error) {
	orgID := tenancy.MustOrg(ctx)
	ownerType = normalizeAttachmentOwnerType(ownerType)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	if err := lockAttachmentOwnerTx(ctx, tx, orgID, ownerType, ownerID, draftOnly); err != nil {
		return nil, err
	}
	queries := s.queries.WithTx(tx)
	var deletedKey *string
	if draftOnly && ownerType == AttachmentOwnerEntry {
		key, err := queries.HardDeleteAttachment(ctx, sqlcgen.HardDeleteAttachmentParams{
			OrgID:     orgID,
			OwnerType: ownerType,
			OwnerID:   ownerID,
			ID:        attachmentID,
		})
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrAttachmentNotFound
		}
		if err != nil {
			return nil, err
		}
		deletedKey = &key
	} else {
		n, err := queries.SoftRemoveAttachment(ctx, sqlcgen.SoftRemoveAttachmentParams{
			OrgID:            orgID,
			OwnerType:        ownerType,
			OwnerID:          ownerID,
			ID:               attachmentID,
			RemovedBySubject: sql.NullString{String: actor, Valid: true},
		})
		if err != nil {
			return nil, err
		}
		if n == 0 {
			return nil, ErrAttachmentNotFound
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return deletedKey, nil
}

func lockAttachmentOwnerTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, ownerType string, ownerID uuid.UUID, draftOnly bool) error {
	queries := sqlcgen.New(tx)
	if ownerType == AttachmentOwnerCheque {
		_, err := queries.LockChequeStatusForUpdate(ctx, sqlcgen.LockChequeStatusForUpdateParams{
			OrgID: orgID, ID: ownerID,
		})
		if errors.Is(err, sql.ErrNoRows) {
			return ErrChequeNotFound
		}
		return err
	}
	recordStatus, err := queries.LockExpenseRecordStatusForUpdate(ctx, sqlcgen.LockExpenseRecordStatusForUpdateParams{
		OrgID: orgID, ID: ownerID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return ErrExpenseNotFound
	}
	if err != nil {
		return err
	}
	if draftOnly {
		if recordStatus != "draft" {
			return ErrExpenseNotFound
		}
		return nil
	}
	if recordStatus == "draft" {
		return ErrExpenseNotFound
	}
	if recordStatus == "void" {
		return ErrExpenseVoided
	}
	return nil
}

func insertAttachmentTx(ctx context.Context, queries *sqlcgen.Queries, orgID uuid.UUID, in AttachmentInsert) (Attachment, error) {
	if in.ID == uuid.Nil {
		in.ID = uuid.New()
	}
	if in.OwnerType == "" {
		in.OwnerType = AttachmentOwnerEntry
	}
	if in.Kind == "" {
		in.Kind = AttachmentKindReceipt
	}
	row, err := queries.InsertAttachment(ctx, sqlcgen.InsertAttachmentParams{
		ID:               in.ID,
		OrgID:            orgID,
		OwnerType:        in.OwnerType,
		OwnerID:          in.OwnerID,
		Kind:             in.Kind,
		Caption:          nullString(in.Caption),
		ObjectKey:        in.ObjectKey,
		OriginalFilename: in.OriginalFilename,
		MediaType:        in.MediaType,
		SizeBytes:        in.SizeBytes,
		Sha256:           nullString(in.SHA256),
		Position:         int32(in.Position),
		CreatedBySubject: in.CreatedBySubject,
	})
	if err != nil {
		return Attachment{}, err
	}
	return attachmentFromSQLCRow(
		row.ID, row.OwnerType, row.OwnerID, row.Kind, row.Caption,
		row.ObjectKey, row.OriginalFilename, row.MediaType, row.SizeBytes,
		row.Sha256, row.Position, sql.NullTime{Time: row.CreatedAt, Valid: true}, row.CreatedBySubject,
	), nil
}

func loadOwnerAttachments(ctx context.Context, db sqlcgen.DBTX, orgID uuid.UUID, ownerID string) ([]Attachment, error) {
	parsed, err := uuid.Parse(ownerID)
	if err != nil {
		return nil, err
	}
	rows, err := sqlcgen.New(db).ListAttachmentsByOwner(ctx, sqlcgen.ListAttachmentsByOwnerParams{
		OrgID:     orgID,
		OwnerType: AttachmentOwnerEntry,
		OwnerID:   parsed,
	})
	if err != nil {
		return nil, err
	}
	out := make([]Attachment, 0, len(rows))
	for _, row := range rows {
		out = append(out, attachmentFromSQLCRow(
			row.ID, row.OwnerType, row.OwnerID, row.Kind, row.Caption,
			row.ObjectKey, row.OriginalFilename, row.MediaType, row.SizeBytes,
			row.Sha256, row.Position, sql.NullTime{Time: row.CreatedAt, Valid: true}, row.CreatedBySubject,
		))
	}
	return out, nil
}

func loadAttachmentsMap(ctx context.Context, db sqlcgen.DBTX, orgID uuid.UUID, ownerIDs []uuid.UUID) (map[string][]Attachment, error) {
	return loadAttachmentsMapByOwnerType(ctx, db, orgID, AttachmentOwnerEntry, ownerIDs)
}

func loadAttachmentsMapByOwnerType(ctx context.Context, db sqlcgen.DBTX, orgID uuid.UUID, ownerType string, ownerIDs []uuid.UUID) (map[string][]Attachment, error) {
	result := make(map[string][]Attachment, len(ownerIDs))
	if len(ownerIDs) == 0 {
		return result, nil
	}
	csvIDs := make([]string, 0, len(ownerIDs))
	for _, id := range ownerIDs {
		csvIDs = append(csvIDs, id.String())
	}
	rows, err := sqlcgen.New(db).ListAttachmentsByOwners(ctx, sqlcgen.ListAttachmentsByOwnersParams{
		OrgID:       orgID,
		OwnerType:   ownerType,
		OwnerIdsCsv: strings.Join(csvIDs, ","),
	})
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		att := attachmentFromSQLCRow(
			row.ID, row.OwnerType, row.OwnerID, row.Kind, row.Caption,
			row.ObjectKey, row.OriginalFilename, row.MediaType, row.SizeBytes,
			row.Sha256, row.Position, sql.NullTime{Time: row.CreatedAt, Valid: true}, row.CreatedBySubject,
		)
		result[att.OwnerID] = append(result[att.OwnerID], att)
	}
	return result, nil
}

func deleteFirstDraftAttachmentTx(ctx context.Context, tx *sql.Tx, orgID, draftID uuid.UUID) (oldKey sql.NullString, oldSize sql.NullInt64, err error) {
	row, err := sqlcgen.New(tx).DeleteFirstDraftAttachment(ctx, sqlcgen.DeleteFirstDraftAttachmentParams{
		OrgID: orgID, OwnerID: draftID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return sql.NullString{}, sql.NullInt64{}, nil
	}
	if err != nil {
		return sql.NullString{}, sql.NullInt64{}, err
	}
	return sql.NullString{String: row.ObjectKey, Valid: true}, sql.NullInt64{Int64: row.SizeBytes, Valid: true}, nil
}
