package provisioning

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	messagebus "github.com/manovaspace/orbit-kit/messagebus"
	"github.com/manovaspace/orbit-kit/messagebus/transport"
)

// The Orbit Auth lifecycle subjects this product consumes from the
// catalog. The version travels in envelope metadata.version.
const (
	SubjectOrgCreated            = "auth.org.created"
	SubjectOrgSlugChanged        = "auth.org.slug_changed"
	SubjectOrgSuspended          = "auth.org.suspended"
	SubjectOrgReactivated        = "auth.org.reactivated"
	SubjectMembershipAdded       = "auth.membership.added"
	SubjectMembershipRemoved     = "auth.membership.removed"
	SubjectMembershipSuspended   = "auth.membership.suspended"
	SubjectMembershipReactivated = "auth.membership.reactivated"
	SubjectMembershipRoleChanged = "auth.membership.role_changed"
	SubjectUserDisabled          = "auth.user.disabled"
	SubjectUserEnabled           = "auth.user.enabled"

	eventVersion = "1"

	// orbitRoleOwner, orbitRoleAdmin and orbitRoleMember are the Orbit
	// organization tiers. orbitStatusActive is the membership status that allows
	// a tier role grant.
	orbitRoleOwner    = "owner"
	orbitRoleAdmin    = "admin"
	orbitRoleMember   = "member"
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
	ProvisionOrgWithMetadata(ctx context.Context, orgID uuid.UUID, name, slug string) error
	UpdateOrgSlug(ctx context.Context, orgID uuid.UUID, slug string) error
	MembershipStateStore
	OrgStatusStore
	AccountStatusStore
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
		{SubjectOrgSlugChanged, c.handleOrgSlugChanged},
		{SubjectOrgSuspended, c.handleOrgSuspended},
		{SubjectOrgReactivated, c.handleOrgReactivated},
		{SubjectMembershipAdded, c.handleMembershipAdded},
		{SubjectMembershipRemoved, c.handleMembershipRemoved},
		{SubjectMembershipSuspended, c.handleMembershipSuspended},
		{SubjectMembershipReactivated, c.handleMembershipReactivated},
		{SubjectMembershipRoleChanged, c.handleMembershipRoleChanged},
		{SubjectUserDisabled, c.handleUserDisabled},
		{SubjectUserEnabled, c.handleUserEnabled},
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

// orgSlugChangedPayload is the auth.org.slug_changed body. Orbit Auth sends no
// display name with it, so the stored name is kept.
type orgSlugChangedPayload struct {
	OrgID        string `json:"org_id"`
	Slug         string `json:"slug"`
	PreviousSlug string `json:"previous_slug"`
	ActorID      string `json:"actor_id"`
}

type membershipPayload struct {
	OrgID  string `json:"org_id"`
	UserID string `json:"user_id"`
	Status string `json:"status"`
	// Role is the Orbit Auth organization administration tier (owner, admin or
	// member). It is not a Falak role. Events from before the tier existed
	// leave it empty.
	Role string `json:"role"`
	// PreviousRole is the tier before a membership.role_changed event.
	PreviousRole string `json:"previous_role"`
	ActorID      string `json:"actor_id"`
	OccurredAt   string `json:"occurred_at"`
}

type orgStatusPayload struct {
	OrgID        string `json:"org_id"`
	StaffSubject string `json:"staff_subject"`
	Reason       string `json:"reason"`
	OccurredAt   string `json:"occurred_at"`
}

type userStatusPayload struct {
	UserID       string `json:"user_id"`
	StaffSubject string `json:"staff_subject"`
	Reason       string `json:"reason"`
	OccurredAt   string `json:"occurred_at"`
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
	if name == "" && slug == "" {
		c.logger.Warn("dropping organization event with no name and no slug",
			"action", "drop_blank_org", "org_id", orgID.String(), "envelope_id", env.ID)
		return nil
	}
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

func (c *Consumer) handleOrgSlugChanged(ctx context.Context, env messagebus.Envelope) error {
	payload, ok := decodePayload[orgSlugChangedPayload](c.logger, env)
	if !ok {
		return nil
	}
	orgID, ok := c.validOrgID(env, payload.OrgID)
	if !ok {
		return nil
	}
	slug := strings.TrimSpace(payload.Slug)
	if slug == "" {
		c.logger.Warn("dropping org.slug_changed event without slug",
			"action", "org_slug_changed", "org_id", orgID.String(), "envelope_id", env.ID)
		return nil
	}
	if err := c.store.UpdateOrgSlug(ctx, orgID, slug); err != nil {
		return fmt.Errorf("update organization slug %s: %w", orgID, err)
	}
	c.logger.Info("updated organization slug from Orbit Auth",
		"action", "org_slug_changed",
		"org_id", orgID.String(),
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
	tier := strings.TrimSpace(payload.Role)
	if tier != "" && !validTier(tier) {
		c.logger.Warn("dropping membership.added event with unknown tier",
			"org_id", orgID.String(), "envelope_id", env.ID)
		return nil
	}
	// The status is active for the state write whatever the event says, and the
	// tier role is granted only for an active event, as before.
	result, err := c.store.AddMembership(ctx, orgID, subject, tier, payload.Status == orbitStatusActive, eventTime(payload.OccurredAt, env))
	if err != nil {
		return fmt.Errorf("record membership added for %s in %s: %w", subject, orgID, err)
	}
	c.logDecision("membership_added", env, orgID, subject, result.Applied, "role_granted", result.Granted)
	return nil
}

func (c *Consumer) handleMembershipRemoved(ctx context.Context, env messagebus.Envelope) error {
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
			"action", "membership_removed", "org_id", orgID.String(), "envelope_id", env.ID)
		return nil
	}
	// A removal that is not newer than the stored status changes nothing, so the
	// assignments of a member who was re-added later are kept.
	removal, err := c.store.RemoveMembership(ctx, orgID, subject, eventTime(payload.OccurredAt, env))
	if err != nil {
		return fmt.Errorf("remove membership of %s in %s: %w", subject, orgID, err)
	}
	if removal.NoOwnerLeft {
		c.logger.Warn("membership removal left the organization without an acting owner",
			"action", "membership_removed", "org_id", orgID.String(), "subject", subject, "envelope_id", env.ID)
	}
	c.logDecision("membership_removed", env, orgID, subject, removal.Applied, "scoped_assignments_removed", removal.Scoped)
	return nil
}

func (c *Consumer) handleMembershipSuspended(ctx context.Context, env messagebus.Envelope) error {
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
		c.logger.Warn("dropping membership.suspended event without user_id",
			"org_id", orgID.String(), "envelope_id", env.ID)
		return nil
	}
	// A suspension keeps the person's Falak roles; the request gate refuses them
	// while the state is suspended.
	applied, err := c.store.SetMembershipSuspended(ctx, orgID, subject, eventTime(payload.OccurredAt, env))
	if err != nil {
		return fmt.Errorf("suspend membership of %s in %s: %w", subject, orgID, err)
	}
	c.logDecision("membership_suspended", env, orgID, subject, applied)
	return nil
}

func (c *Consumer) handleMembershipReactivated(ctx context.Context, env messagebus.Envelope) error {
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
		c.logger.Warn("dropping membership.reactivated event without user_id",
			"org_id", orgID.String(), "envelope_id", env.ID)
		return nil
	}
	applied, err := c.store.SetMembershipReactivated(ctx, orgID, subject, eventTime(payload.OccurredAt, env))
	if err != nil {
		return fmt.Errorf("reactivate membership of %s in %s: %w", subject, orgID, err)
	}
	c.logDecision("membership_reactivated", env, orgID, subject, applied)
	return nil
}

func (c *Consumer) handleMembershipRoleChanged(ctx context.Context, env messagebus.Envelope) error {
	payload, ok := decodePayload[membershipPayload](c.logger, env)
	if !ok {
		return nil
	}
	orgID, ok := c.validOrgID(env, payload.OrgID)
	if !ok {
		return nil
	}
	subject := strings.TrimSpace(payload.UserID)
	tier := strings.TrimSpace(payload.Role)
	previous := strings.TrimSpace(payload.PreviousRole)
	if subject == "" || !validTier(tier) || (previous != "" && !validTier(previous)) {
		c.logger.Warn("dropping membership.role_changed event without a usable user_id, role or previous_role",
			"org_id", orgID.String(), "envelope_id", env.ID)
		return nil
	}
	change, err := c.store.ChangeMembershipTier(ctx, orgID, subject, tier, previous, eventTime(payload.OccurredAt, env))
	if err != nil {
		return fmt.Errorf("change tier of %s in %s: %w", subject, orgID, err)
	}
	if change.KeptRole != "" {
		c.logger.Warn("kept a Falak role after an Orbit tier change: the Falak guard refused its removal",
			"action", "membership_role_changed", "org_id", orgID.String(), "subject", subject,
			"kept_role", change.KeptRole, "reason", change.KeptReason, "envelope_id", env.ID)
	}
	c.logDecision("membership_role_changed", env, orgID, subject, change.Applied,
		"role_granted", change.Granted, "role_revoked", change.Revoked, "tier", tier, "previous_tier", previous)
	return nil
}

func (c *Consumer) handleOrgSuspended(ctx context.Context, env messagebus.Envelope) error {
	return c.setOrgStatus(ctx, env, identity.OrgSuspended, "org_suspended")
}

func (c *Consumer) handleOrgReactivated(ctx context.Context, env messagebus.Envelope) error {
	return c.setOrgStatus(ctx, env, identity.OrgActive, "org_reactivated")
}

func (c *Consumer) setOrgStatus(ctx context.Context, env messagebus.Envelope, status, action string) error {
	payload, ok := decodePayload[orgStatusPayload](c.logger, env)
	if !ok {
		return nil
	}
	orgID, ok := c.validOrgID(env, payload.OrgID)
	if !ok {
		return nil
	}
	change, err := c.store.SetOrgStatus(ctx, orgID, status, eventTime(payload.OccurredAt, env))
	if err != nil {
		return fmt.Errorf("set organization %s status to %s: %w", orgID, status, err)
	}
	if !change.Found {
		// The organization is not provisioned here yet. The event is acknowledged;
		// a later event for it applies once the organization exists.
		c.logger.Warn("organization status event for an unknown organization; acknowledged",
			"action", action, "org_id", orgID.String(), "envelope_id", env.ID)
		return nil
	}
	c.logDecision(action, env, orgID, "", change.Applied, "status", status)
	return nil
}

func (c *Consumer) handleUserDisabled(ctx context.Context, env messagebus.Envelope) error {
	return c.setAccountStatus(ctx, env, identity.AccountDisabled, "user_disabled")
}

func (c *Consumer) handleUserEnabled(ctx context.Context, env messagebus.Envelope) error {
	return c.setAccountStatus(ctx, env, identity.AccountActive, "user_enabled")
}

func (c *Consumer) setAccountStatus(ctx context.Context, env messagebus.Envelope, status, action string) error {
	payload, ok := decodePayload[userStatusPayload](c.logger, env)
	if !ok {
		return nil
	}
	subject := strings.TrimSpace(payload.UserID)
	if subject == "" {
		c.logger.Warn("dropping user event without user_id",
			"action", action, "envelope_id", env.ID)
		return nil
	}
	applied, err := c.store.SetAccountStatus(ctx, subject, status, eventTime(payload.OccurredAt, env))
	if err != nil {
		return fmt.Errorf("set account %s status to %s: %w", subject, status, err)
	}
	c.logDecision(action, env, uuid.Nil, subject, applied, "status", status)
	return nil
}

// logDecision records whether a state event changed the stored state. A stale or
// repeated event is a no-op and logs at debug only.
func (c *Consumer) logDecision(action string, env messagebus.Envelope, orgID uuid.UUID, subject string, applied bool, attrs ...any) {
	args := []any{"action", action, "envelope_id", env.ID, "applied", applied}
	if orgID != uuid.Nil {
		args = append(args, "org_id", orgID.String())
	}
	if subject != "" {
		args = append(args, "subject", subject)
	}
	args = append(args, attrs...)
	if !applied {
		c.logger.Debug("lifecycle event is not newer than the stored state; no change", args...)
		return
	}
	c.logger.Info("applied Orbit lifecycle event", args...)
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

// eventTime is the occurred_at of an event: the moment the change happened in
// Orbit Auth. A missing or unparseable value falls back to the envelope time and
// then to now, so every state write has a time to order it by.
func eventTime(raw string, env messagebus.Envelope) time.Time {
	if parsed, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(raw)); err == nil {
		return parsed.UTC()
	}
	if !env.Timestamp.IsZero() {
		return env.Timestamp.UTC()
	}
	return time.Now().UTC()
}

// validTier reports whether tier is one of the Orbit organization tiers.
func validTier(tier string) bool {
	return tier == orbitRoleOwner || tier == orbitRoleAdmin || tier == orbitRoleMember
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
