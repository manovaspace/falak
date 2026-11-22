package provisioning

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"sync"

	"github.com/google/uuid"
	messagebus "github.com/manovaspace/orbit-kit/messagebus"
	"github.com/manovaspace/orbit-kit/messagebus/transport"
)

// The Orbit Auth lifecycle subjects this product consumes from the
// catalog. The version travels in envelope metadata.version.
const (
	SubjectOrgCreated          = "auth.org.created"
	SubjectOrgRenamed          = "auth.org.renamed"
	SubjectOrgUpdated          = "auth.org.updated"
	SubjectMembershipAdded     = "auth.membership.added"
	SubjectMembershipRemoved   = "auth.membership.removed"
	SubjectMembershipSuspended = "auth.membership.suspended"

	eventVersion = "1"

	// orbitRoleOwner and orbitStatusActive are the membership.added values that
	// identify an organization's creator.
	orbitRoleOwner    = "owner"
	orbitRoleAdmin    = "admin"
	orbitStatusActive = "active"
	// seenLimit bounds the in-process envelope-id cache. The operations behind
	// every handler are themselves idempotent, so clearing the cache only costs
	// a repeated no-op after a very long run.
	seenLimit = 1024
)

// EventStore is the narrow set of operations the consumer calls. Store
// implements it; tests substitute a fake.
type EventStore interface {
	Provisioner
	AssignmentRemover
	TierRoleGranter
	ProvisionOrgWithMetadata(ctx context.Context, orgID uuid.UUID, name, slug string) error
	UpdateOrgMetadata(ctx context.Context, orgID uuid.UUID, name, slug string) error
}

// Consumer subscribes to the Orbit Auth organization and membership events and
// applies them to Falak. Malformed payloads are logged and acknowledged;
// database errors are returned so the transport retries.
type Consumer struct {
	bus     messagebus.Bus
	store   EventStore
	logger  *slog.Logger
	mu      sync.Mutex
	handled map[string]struct{}
}

// NewConsumer builds a consumer over an already-open bus. The caller owns the
// bus lifetime and closes the consumer during graceful shutdown.
func NewConsumer(bus messagebus.Bus, store EventStore, logger *slog.Logger) *Consumer {
	if logger == nil {
		logger = slog.Default()
	}
	return &Consumer{
		bus:     bus,
		store:   store,
		logger:  logger,
		handled: make(map[string]struct{}),
	}
}

// OpenBus builds the bus named by BUS_TRANSPORT through the shared transport
// factory. The process configuration validates the same variables before this
// call; an in-process deployment does not start the consumer at all.
func OpenBus(ctx context.Context) (messagebus.Bus, error) {
	bus, err := transport.FromEnv(ctx, messagebus.Config{
		Source:  "falak",
		Version: "1",
	})
	if err != nil {
		return nil, fmt.Errorf("open message bus: %w", err)
	}
	return bus, nil
}

// Start subscribes every subject. It returns after the subscriptions are in
// place; delivery runs on the transport's dispatcher until the context or the
// bus is closed.
func (c *Consumer) Start(ctx context.Context) error {
	subscriptions := []struct {
		subject string
		handle  messagebus.Handler
	}{
		{SubjectOrgCreated, c.handleOrgCreated},
		{SubjectOrgRenamed, c.handleOrgUpdated},
		{SubjectOrgUpdated, c.handleOrgUpdated},
		{SubjectMembershipAdded, c.handleMembershipAdded},
		{SubjectMembershipRemoved, c.handleMembershipRemoved},
		{SubjectMembershipSuspended, c.handleMembershipSuspended},
	}
	for _, subscription := range subscriptions {
		if err := c.bus.Subscribe(ctx, subscription.subject, c.idempotent(subscription.handle)); err != nil {
			return fmt.Errorf("subscribe %s: %w", subscription.subject, err)
		}
	}
	return nil
}

// Close stops delivery. It is safe to call when Start was never called.
func (c *Consumer) Close() error {
	if c.bus == nil {
		return nil
	}
	return c.bus.Close()
}

func (c *Consumer) idempotent(handler messagebus.Handler) messagebus.Handler {
	return func(ctx context.Context, env messagebus.Envelope) error {
		if env.ID != "" {
			c.mu.Lock()
			_, handled := c.handled[env.ID]
			c.mu.Unlock()
			if handled {
				c.logger.Debug("skipping already handled provisioning event",
					"subject", env.Type, "envelope_id", env.ID)
				return nil
			}
		}
		if err := handler(ctx, env); err != nil {
			return err
		}
		if env.ID != "" {
			c.mu.Lock()
			if len(c.handled) >= seenLimit {
				c.handled = make(map[string]struct{}, seenLimit)
			}
			c.handled[env.ID] = struct{}{}
			c.mu.Unlock()
		}
		return nil
	}
}

type orgCreatedPayload struct {
	OrgID string `json:"org_id"`
	Name  string `json:"name"`
	Slug  string `json:"slug"`
}

type orgUpdatedPayload struct {
	OrgID string `json:"org_id"`
	Name  string `json:"name"`
	Slug  string `json:"slug"`
}

type membershipPayload struct {
	OrgID  string `json:"org_id"`
	UserID string `json:"user_id"`
	Status string `json:"status"`
	// Role is the Orbit Auth organization administration tier (owner, admin or
	// member). It is not a Falak role. Events from before the tier existed
	// leave it empty.
	Role string `json:"role"`
}

func (c *Consumer) handleOrgCreated(ctx context.Context, env messagebus.Envelope) error {
	payload, ok := decodePayload[orgCreatedPayload](c.logger, env)
	if !ok {
		return nil
	}
	orgID, ok := c.validOrgID(env, payload.OrgID)
	if !ok {
		return nil
	}
	name := strings.TrimSpace(payload.Name)
	slug := strings.TrimSpace(payload.Slug)
	if err := c.store.ProvisionOrgWithMetadata(ctx, orgID, name, slug); err != nil {
		return fmt.Errorf("provision organization %s: %w", orgID, err)
	}
	c.logger.Info("provisioned organization from Orbit Auth",
		"action", "provision_org",
		"org_id", orgID.String(),
		"org_name", name,
		"org_slug", slug,
		"envelope_id", env.ID)
	return nil
}

func (c *Consumer) handleOrgUpdated(ctx context.Context, env messagebus.Envelope) error {
	payload, ok := decodePayload[orgUpdatedPayload](c.logger, env)
	if !ok {
		return nil
	}
	orgID, ok := c.validOrgID(env, payload.OrgID)
	if !ok {
		return nil
	}
	name := strings.TrimSpace(payload.Name)
	slug := strings.TrimSpace(payload.Slug)
	if err := c.store.UpdateOrgMetadata(ctx, orgID, name, slug); err != nil {
		return fmt.Errorf("update organization metadata %s: %w", orgID, err)
	}
	c.logger.Info("updated organization metadata from Orbit Auth",
		"action", "org_updated",
		"org_id", orgID.String(),
		"org_name", name,
		"org_slug", slug,
		"envelope_id", env.ID)
	return nil
}

func (c *Consumer) handleMembershipAdded(ctx context.Context, env messagebus.Envelope) error {
	payload, ok := decodePayload[membershipPayload](c.logger, env)
	if !ok {
		return nil
	}
	orgID, ok := c.validOrgID(env, payload.OrgID)
	if !ok {
		return nil
	}
	subject := strings.TrimSpace(payload.UserID)
	if subject == "" {
		c.logger.Warn("dropping membership.added event without user_id",
			"org_id", orgID.String(), "envelope_id", env.ID)
		return nil
	}
	if (payload.Role == orbitRoleOwner || payload.Role == orbitRoleAdmin) && payload.Status == orbitStatusActive {
		granted, err := c.store.GrantTierRole(ctx, orgID, subject, payload.Role)
		if err != nil {
			return fmt.Errorf("grant the %s role of %s: %w", payload.Role, orgID, err)
		}
		c.logger.Info("Orbit organization membership added",
			"action", "membership_added_"+payload.Role,
			"org_id", orgID.String(),
			"subject", subject,
			"role_granted", granted,
			"envelope_id", env.ID)
		return nil
	}
	c.logger.Info("Orbit membership added; no Falak role assignment is implied",
		"action", "membership_added",
		"org_id", orgID.String(),
		"subject", subject,
		"status", payload.Status,
		"envelope_id", env.ID)
	return nil
}

func (c *Consumer) handleMembershipRemoved(ctx context.Context, env messagebus.Envelope) error {
	return c.removeMembershipAssignments(ctx, env, "membership_removed")
}

func (c *Consumer) handleMembershipSuspended(ctx context.Context, env messagebus.Envelope) error {
	return c.removeMembershipAssignments(ctx, env, "membership_suspended")
}

func (c *Consumer) removeMembershipAssignments(ctx context.Context, env messagebus.Envelope, action string) error {
	payload, ok := decodePayload[membershipPayload](c.logger, env)
	if !ok {
		return nil
	}
	orgID, ok := c.validOrgID(env, payload.OrgID)
	if !ok {
		return nil
	}
	subject := strings.TrimSpace(payload.UserID)
	if subject == "" {
		c.logger.Warn("dropping membership event without user_id",
			"action", action, "org_id", orgID.String(), "envelope_id", env.ID)
		return nil
	}
	removed, err := c.store.RemoveSubjectAssignments(ctx, orgID, subject)
	if err != nil {
		return fmt.Errorf("remove role assignments for %s in %s: %w", subject, orgID, err)
	}
	c.logger.Info("removed Falak role assignments after Orbit membership change",
		"action", action,
		"org_id", orgID.String(),
		"subject", subject,
		"status", payload.Status,
		"scoped_assignments_removed", removed.Scoped,
		"envelope_id", env.ID)
	return nil
}

func (c *Consumer) validOrgID(env messagebus.Envelope, raw string) (uuid.UUID, bool) {
	orgID, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil || orgID == uuid.Nil {
		c.logger.Warn("dropping provisioning event with invalid org_id",
			"subject", env.Type, "org_id", raw, "envelope_id", env.ID)
		return uuid.Nil, false
	}
	return orgID, true
}

// decodePayload checks the event version and decodes the body. A malformed
// event is acknowledged rather than retried: no later attempt can parse it.
func decodePayload[T any](logger *slog.Logger, env messagebus.Envelope) (T, bool) {
	var payload T
	version := strings.TrimSpace(env.Metadata["version"])
	if version != eventVersion {
		logger.Warn("dropping provisioning event with unsupported version",
			"subject", env.Type, "version", version, "envelope_id", env.ID)
		return payload, false
	}
	if err := json.Unmarshal(env.Payload, &payload); err != nil {
		logger.Warn("dropping malformed provisioning event payload",
			"subject", env.Type, "envelope_id", env.ID, "error", err.Error())
		return payload, false
	}
	return payload, true
}
