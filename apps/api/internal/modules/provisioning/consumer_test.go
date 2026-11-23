package provisioning

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	messagebus "github.com/manovaspace/orbit-kit/messagebus"
)

type fakeEventStore struct {
	provisioned    []uuid.UUID
	provisionCalls []provisionCall
	slugCalls      []slugCall
	provisionErr   error

	// calls records every lifecycle write in arrival order. err is returned by
	// every write when set; the other fields are the answers the writes give.
	calls    []stateCall
	err      error
	applied  bool
	scoped   int64
	granted  bool
	revoked  bool
	kept     string
	orgFound bool
}

// stateCall is one lifecycle write the consumer asked the store to apply.
type stateCall struct {
	method    string
	orgID     uuid.UUID
	subject   string
	status    string
	tier      string
	previous  string
	grantRole bool
	at        time.Time
}

type provisionCall struct {
	orgID uuid.UUID
	name  string
	slug  string
}

type slugCall struct {
	orgID uuid.UUID
	slug  string
}

func (f *fakeEventStore) ProvisionOrg(_ context.Context, orgID uuid.UUID) error {
	return f.ProvisionOrgWithMetadata(context.Background(), orgID, "", "")
}

func (f *fakeEventStore) ProvisionOrgWithMetadata(_ context.Context, orgID uuid.UUID, name, slug string) error {
	if f.provisionErr != nil {
		return f.provisionErr
	}
	f.provisioned = append(f.provisioned, orgID)
	f.provisionCalls = append(f.provisionCalls, provisionCall{orgID: orgID, name: name, slug: slug})
	return nil
}

func (f *fakeEventStore) UpdateOrgSlug(_ context.Context, orgID uuid.UUID, slug string) error {
	if f.err != nil {
		return f.err
	}
	f.slugCalls = append(f.slugCalls, slugCall{orgID: orgID, slug: slug})
	return nil
}

func (f *fakeEventStore) record(call stateCall) error {
	f.calls = append(f.calls, call)
	return f.err
}

func (f *fakeEventStore) SetMembershipSuspended(_ context.Context, orgID uuid.UUID, subject string, at time.Time) (bool, error) {
	if err := f.record(stateCall{method: "suspend", orgID: orgID, subject: subject, at: at}); err != nil {
		return false, err
	}
	return f.applied, nil
}

func (f *fakeEventStore) SetMembershipReactivated(_ context.Context, orgID uuid.UUID, subject string, at time.Time) (bool, error) {
	if err := f.record(stateCall{method: "reactivate", orgID: orgID, subject: subject, at: at}); err != nil {
		return false, err
	}
	return f.applied, nil
}

func (f *fakeEventStore) RemoveMembership(_ context.Context, orgID uuid.UUID, subject string, at time.Time) (MembershipRemoval, error) {
	if err := f.record(stateCall{method: "remove", orgID: orgID, subject: subject, at: at}); err != nil {
		return MembershipRemoval{}, err
	}
	return MembershipRemoval{Applied: f.applied, Scoped: f.scoped}, nil
}

func (f *fakeEventStore) AddMembership(_ context.Context, orgID uuid.UUID, subject, tier string, grantRole bool, at time.Time) (MembershipAdded, error) {
	if err := f.record(stateCall{method: "add", orgID: orgID, subject: subject, tier: tier, grantRole: grantRole, at: at}); err != nil {
		return MembershipAdded{}, err
	}
	return MembershipAdded{Applied: f.applied, Granted: f.granted}, nil
}

func (f *fakeEventStore) ChangeMembershipTier(_ context.Context, orgID uuid.UUID, subject, tier, previous string, at time.Time) (TierChange, error) {
	if err := f.record(stateCall{method: "tier", orgID: orgID, subject: subject, tier: tier, previous: previous, at: at}); err != nil {
		return TierChange{}, err
	}
	return TierChange{Applied: f.applied, Granted: f.granted, Revoked: f.revoked, KeptRole: f.kept}, nil
}

func (f *fakeEventStore) SetOrgStatus(_ context.Context, orgID uuid.UUID, status string, at time.Time) (OrgStatusChange, error) {
	if err := f.record(stateCall{method: "org", orgID: orgID, status: status, at: at}); err != nil {
		return OrgStatusChange{}, err
	}
	return OrgStatusChange{Found: f.orgFound, Applied: f.applied}, nil
}

func (f *fakeEventStore) SetAccountStatus(_ context.Context, subject, status string, at time.Time) (bool, error) {
	if err := f.record(stateCall{method: "account", subject: subject, status: status, at: at}); err != nil {
		return false, err
	}
	return f.applied, nil
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func testEnvelope(t *testing.T, subject string, payload any) messagebus.Envelope {
	t.Helper()
	data, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	return messagebus.Envelope{
		ID:            uuid.NewString(),
		Type:          subject,
		Timestamp:     time.Now().UTC(),
		CorrelationID: uuid.NewString(),
		Payload:       data,
		Metadata:      map[string]string{"version": "1"},
	}
}

func TestOrgCreatedProvisionsTheOrganization(t *testing.T) {
	store := &fakeEventStore{}
	consumer := NewConsumer(nil, store, testLogger())
	orgID := uuid.New()

	env := testEnvelope(t, SubjectOrgCreated, orgCreatedPayload{OrgID: orgID.String(), Name: "Cafe"})
	if err := consumer.handleOrgCreated(context.Background(), env); err != nil {
		t.Fatal(err)
	}
	if len(store.provisioned) != 1 || store.provisioned[0] != orgID {
		t.Fatalf("provisioned = %v, want [%s]", store.provisioned, orgID)
	}
}

func TestEnvelopeIDIsHandledOnce(t *testing.T) {
	store := &fakeEventStore{}
	consumer := NewConsumer(nil, store, testLogger())
	env := testEnvelope(t, SubjectOrgCreated, orgCreatedPayload{OrgID: uuid.NewString(), Name: "Cafe"})
	handle := consumer.idempotent(consumer.handleOrgCreated)

	for i := 0; i < 2; i++ {
		if err := handle(context.Background(), env); err != nil {
			t.Fatal(err)
		}
	}
	if len(store.provisioned) != 1 {
		t.Fatalf("provisioned %d times, want one", len(store.provisioned))
	}
}

func withVersion(env messagebus.Envelope, version string) messagebus.Envelope {
	metadata := make(map[string]string, len(env.Metadata)+1)
	for key, value := range env.Metadata {
		metadata[key] = value
	}
	metadata["version"] = version
	env.Metadata = metadata
	return env
}

func TestOrgCreatedPersistsNameAndSlug(t *testing.T) {
	store := &fakeEventStore{}
	consumer := NewConsumer(nil, store, testLogger())
	orgID := uuid.New()
	env := testEnvelope(t, SubjectOrgCreated, orgCreatedPayload{
		OrgID: orgID.String(),
		Name:  "Test Organization",
		Slug:  "test-org",
	})
	if err := consumer.handleOrgCreated(context.Background(), env); err != nil {
		t.Fatal(err)
	}
	if len(store.provisionCalls) != 1 {
		t.Fatalf("provision calls count = %d, want 1", len(store.provisionCalls))
	}
	call := store.provisionCalls[0]
	if call.orgID != orgID || call.name != "Test Organization" || call.slug != "test-org" {
		t.Fatalf("call = %+v, want org=%s name='Test Organization' slug='test-org'", call, orgID)
	}
}

func TestOrgCreatedWithNoNameAndNoSlugIsDropped(t *testing.T) {
	store := &fakeEventStore{}
	consumer := NewConsumer(nil, store, testLogger())
	env := testEnvelope(t, SubjectOrgCreated, orgCreatedPayload{OrgID: uuid.NewString()})
	if err := consumer.handleOrgCreated(context.Background(), env); err != nil {
		t.Fatal(err)
	}
	if len(store.provisionCalls) != 0 {
		t.Fatalf("provision calls = %+v, want none", store.provisionCalls)
	}
}

func TestOrgCreatedWithOnlyANameIsProvisioned(t *testing.T) {
	store := &fakeEventStore{}
	consumer := NewConsumer(nil, store, testLogger())
	orgID := uuid.New()
	env := testEnvelope(t, SubjectOrgCreated, orgCreatedPayload{OrgID: orgID.String(), Name: "Cafe"})
	if err := consumer.handleOrgCreated(context.Background(), env); err != nil {
		t.Fatal(err)
	}
	if len(store.provisionCalls) != 1 {
		t.Fatalf("provision calls count = %d, want 1", len(store.provisionCalls))
	}
	call := store.provisionCalls[0]
	if call.orgID != orgID || call.name != "Cafe" || call.slug != "" {
		t.Fatalf("call = %+v, want org=%s name='Cafe' slug=''", call, orgID)
	}
}

func TestOrgSlugChangedUpdatesOnlyTheSlug(t *testing.T) {
	store := &fakeEventStore{}
	consumer := NewConsumer(nil, store, testLogger())
	orgID := uuid.New()
	env := testEnvelope(t, SubjectOrgSlugChanged, orgSlugChangedPayload{
		OrgID:        orgID.String(),
		Slug:         "  new-slug  ",
		PreviousSlug: "old-slug",
		ActorID:      "staff-1",
	})
	if err := consumer.handleOrgSlugChanged(context.Background(), env); err != nil {
		t.Fatal(err)
	}
	if len(store.slugCalls) != 1 {
		t.Fatalf("slug calls count = %d, want 1", len(store.slugCalls))
	}
	call := store.slugCalls[0]
	if call.orgID != orgID || call.slug != "new-slug" {
		t.Fatalf("call = %+v, want org=%s slug='new-slug'", call, orgID)
	}
	// The payload carries no name, so the name is never written.
	if len(store.provisionCalls) != 0 {
		t.Fatalf("provision calls = %d, want none", len(store.provisionCalls))
	}
}

func TestOrgSlugChangedWithAnEmptySlugIsAcknowledged(t *testing.T) {
	store := &fakeEventStore{}
	consumer := NewConsumer(nil, store, testLogger())
	env := testEnvelope(t, SubjectOrgSlugChanged, orgSlugChangedPayload{
		OrgID: uuid.NewString(),
		Slug:  "   ",
	})
	if err := consumer.handleOrgSlugChanged(context.Background(), env); err != nil {
		t.Fatalf("empty slug returned an error: %v", err)
	}
	if len(store.slugCalls) != 0 {
		t.Fatalf("empty slug reached the store: %+v", store.slugCalls)
	}
}

func TestOrgSlugChangedWithAnInvalidOrgIDIsAcknowledged(t *testing.T) {
	store := &fakeEventStore{}
	consumer := NewConsumer(nil, store, testLogger())
	env := testEnvelope(t, SubjectOrgSlugChanged, orgSlugChangedPayload{
		OrgID: "not-a-uuid",
		Slug:  "new-slug",
	})
	if err := consumer.handleOrgSlugChanged(context.Background(), env); err != nil {
		t.Fatalf("invalid org id returned an error: %v", err)
	}
	if len(store.slugCalls) != 0 {
		t.Fatalf("invalid org id reached the store: %+v", store.slugCalls)
	}
}

func TestOrgSlugChangedStoreErrorIsReturned(t *testing.T) {
	store := &fakeEventStore{err: errors.New("database unavailable")}
	consumer := NewConsumer(nil, store, testLogger())
	env := testEnvelope(t, SubjectOrgSlugChanged, orgSlugChangedPayload{
		OrgID: uuid.NewString(),
		Slug:  "new-slug",
	})
	if err := consumer.handleOrgSlugChanged(context.Background(), env); err == nil {
		t.Fatal("store failure was acknowledged instead of retried")
	}
}

func TestMembershipAddedSetsTheTierAndAsksForTheGrant(t *testing.T) {
	store := &fakeEventStore{applied: true, granted: true}
	consumer := NewConsumer(nil, store, testLogger())
	orgID := uuid.New()
	at := time.Date(2026, 11, 20, 9, 0, 0, 0, time.UTC)

	env := testEnvelope(t, SubjectMembershipAdded, membershipPayload{
		OrgID: orgID.String(), UserID: "creator", Status: "active", Role: "owner",
		OccurredAt: at.Format(time.RFC3339),
	})
	if err := consumer.handleMembershipAdded(context.Background(), env); err != nil {
		t.Fatal(err)
	}
	want := stateCall{method: "add", orgID: orgID, subject: "creator", tier: "owner", grantRole: true, at: at}
	if len(store.calls) != 1 || store.calls[0] != want {
		t.Fatalf("calls = %+v, want one %+v", store.calls, want)
	}
}

func TestMembershipAddedWithAnInactiveStatusDoesNotAskForAGrant(t *testing.T) {
	for _, payload := range []membershipPayload{
		{UserID: "invited-owner", Status: "invited", Role: "owner"},
		{UserID: "suspended-admin", Status: "suspended", Role: "admin"},
	} {
		store := &fakeEventStore{applied: true, granted: true}
		consumer := NewConsumer(nil, store, testLogger())
		payload.OrgID = uuid.NewString()
		if err := consumer.handleMembershipAdded(context.Background(), testEnvelope(t, SubjectMembershipAdded, payload)); err != nil {
			t.Fatal(err)
		}
		if len(store.calls) != 1 || store.calls[0].grantRole {
			t.Fatalf("%+v: calls = %+v, want one write without a grant", payload, store.calls)
		}
	}
}

func TestLegacyMembershipAddedWritesStatusWithoutATier(t *testing.T) {
	store := &fakeEventStore{applied: true}
	consumer := NewConsumer(nil, store, testLogger())
	env := testEnvelope(t, SubjectMembershipAdded, membershipPayload{OrgID: uuid.NewString(), UserID: "legacy", Status: "active"})
	if err := consumer.handleMembershipAdded(context.Background(), env); err != nil {
		t.Fatal(err)
	}
	if len(store.calls) != 1 || store.calls[0].tier != "" || !store.calls[0].grantRole {
		t.Fatalf("calls = %+v, want one status write with no tier", store.calls)
	}
}

func TestMembershipAddedWithAnUnknownTierIsAcknowledged(t *testing.T) {
	store := &fakeEventStore{}
	consumer := NewConsumer(nil, store, testLogger())
	env := testEnvelope(t, SubjectMembershipAdded, membershipPayload{OrgID: uuid.NewString(), UserID: "x", Status: "active", Role: "superuser"})
	if err := consumer.handleMembershipAdded(context.Background(), env); err != nil {
		t.Fatalf("unknown tier returned an error: %v", err)
	}
	if len(store.calls) != 0 {
		t.Fatalf("unknown tier wrote state: %+v", store.calls)
	}
}

// TestMembershipRemovedCallsTheRemovalWithItsOccurredAt proves the removal
// carries the event's occurred_at, which the store orders by.
func TestMembershipRemovedCallsTheRemovalWithItsOccurredAt(t *testing.T) {
	store := &fakeEventStore{applied: true, scoped: 2}
	consumer := NewConsumer(nil, store, testLogger())
	orgID := uuid.New()
	at := time.Date(2026, 11, 21, 8, 30, 0, 0, time.UTC)
	env := testEnvelope(t, SubjectMembershipRemoved, membershipPayload{
		OrgID: orgID.String(), UserID: "orbit-user", Status: "removed", OccurredAt: at.Format(time.RFC3339Nano),
	})
	if err := consumer.handleMembershipRemoved(context.Background(), env); err != nil {
		t.Fatal(err)
	}
	want := stateCall{method: "remove", orgID: orgID, subject: "orbit-user", at: at}
	if len(store.calls) != 1 || store.calls[0] != want {
		t.Fatalf("calls = %+v, want one %+v", store.calls, want)
	}
}

// TestMembershipSuspendedOnlySetsTheState proves a suspension never reaches the
// removal path: the roles stay and the gate refuses the person instead.
func TestMembershipSuspendedOnlySetsTheState(t *testing.T) {
	store := &fakeEventStore{applied: true}
	consumer := NewConsumer(nil, store, testLogger())
	orgID := uuid.New()
	env := testEnvelope(t, SubjectMembershipSuspended, membershipPayload{OrgID: orgID.String(), UserID: "orbit-user", Status: "suspended"})
	if err := consumer.handleMembershipSuspended(context.Background(), env); err != nil {
		t.Fatal(err)
	}
	if len(store.calls) != 1 || store.calls[0].method != "suspend" || store.calls[0].orgID != orgID {
		t.Fatalf("calls = %+v, want one suspend write for the payload's organization", store.calls)
	}
}

func TestMembershipReactivatedSetsTheState(t *testing.T) {
	store := &fakeEventStore{applied: true}
	consumer := NewConsumer(nil, store, testLogger())
	orgID := uuid.New()
	env := testEnvelope(t, SubjectMembershipReactivated, membershipPayload{OrgID: orgID.String(), UserID: "orbit-user", Status: "active", Role: "member"})
	if err := consumer.handleMembershipReactivated(context.Background(), env); err != nil {
		t.Fatal(err)
	}
	if len(store.calls) != 1 || store.calls[0].method != "reactivate" || store.calls[0].orgID != orgID {
		t.Fatalf("calls = %+v, want one reactivate write", store.calls)
	}
}

func TestMembershipRoleChangedPassesBothTiers(t *testing.T) {
	store := &fakeEventStore{applied: true, granted: true, revoked: true}
	consumer := NewConsumer(nil, store, testLogger())
	orgID := uuid.New()
	env := testEnvelope(t, SubjectMembershipRoleChanged, membershipPayload{
		OrgID: orgID.String(), UserID: "promoted", Role: "owner", PreviousRole: "admin", ActorID: "owner-1",
	})
	if err := consumer.handleMembershipRoleChanged(context.Background(), env); err != nil {
		t.Fatal(err)
	}
	if len(store.calls) != 1 || store.calls[0].method != "tier" || store.calls[0].tier != "owner" || store.calls[0].previous != "admin" {
		t.Fatalf("calls = %+v, want one tier change admin to owner", store.calls)
	}
}

func TestMembershipRoleChangedWithAnUnknownTierIsAcknowledged(t *testing.T) {
	for _, payload := range []membershipPayload{
		{UserID: "u", Role: ""},
		{UserID: "u", Role: "owner", PreviousRole: "boss"},
		{UserID: "", Role: "owner"},
	} {
		store := &fakeEventStore{}
		consumer := NewConsumer(nil, store, testLogger())
		payload.OrgID = uuid.NewString()
		if err := consumer.handleMembershipRoleChanged(context.Background(), testEnvelope(t, SubjectMembershipRoleChanged, payload)); err != nil {
			t.Fatalf("%+v returned an error: %v", payload, err)
		}
		if len(store.calls) != 0 {
			t.Fatalf("%+v wrote state: %+v", payload, store.calls)
		}
	}
}

func TestOrgSuspensionAndReactivationSetTheOrganizationStatus(t *testing.T) {
	orgID := uuid.New()
	for _, test := range []struct {
		subject string
		handle  func(*Consumer, context.Context, messagebus.Envelope) error
		status  string
	}{
		{SubjectOrgSuspended, (*Consumer).handleOrgSuspended, "suspended"},
		{SubjectOrgReactivated, (*Consumer).handleOrgReactivated, "active"},
	} {
		store := &fakeEventStore{applied: true, orgFound: true}
		consumer := NewConsumer(nil, store, testLogger())
		env := testEnvelope(t, test.subject, orgStatusPayload{OrgID: orgID.String(), StaffSubject: "staff-1", Reason: "test"})
		if err := test.handle(consumer, context.Background(), env); err != nil {
			t.Fatal(err)
		}
		if len(store.calls) != 1 || store.calls[0].method != "org" || store.calls[0].status != test.status || store.calls[0].orgID != orgID {
			t.Fatalf("%s calls = %+v, want one %s status write", test.subject, store.calls, test.status)
		}
	}
}

// TestUnknownOrganizationStatusIsAcknowledged proves an event for an organization
// Falak has not provisioned is logged and acknowledged, not retried.
func TestUnknownOrganizationStatusIsAcknowledged(t *testing.T) {
	store := &fakeEventStore{orgFound: false}
	consumer := NewConsumer(nil, store, testLogger())
	env := testEnvelope(t, SubjectOrgSuspended, orgStatusPayload{OrgID: uuid.NewString()})
	if err := consumer.handleOrgSuspended(context.Background(), env); err != nil {
		t.Fatalf("unknown organization returned an error: %v", err)
	}
	if len(store.calls) != 1 {
		t.Fatalf("calls = %+v, want the status write attempted once", store.calls)
	}
}

func TestUserDisabledAndEnabledSetTheAccountStatus(t *testing.T) {
	for _, test := range []struct {
		subject string
		handle  func(*Consumer, context.Context, messagebus.Envelope) error
		status  string
	}{
		{SubjectUserDisabled, (*Consumer).handleUserDisabled, "disabled"},
		{SubjectUserEnabled, (*Consumer).handleUserEnabled, "active"},
	} {
		store := &fakeEventStore{applied: true}
		consumer := NewConsumer(nil, store, testLogger())
		env := testEnvelope(t, test.subject, userStatusPayload{UserID: " person-1 ", StaffSubject: "staff-1", Reason: "test"})
		if err := test.handle(consumer, context.Background(), env); err != nil {
			t.Fatal(err)
		}
		if len(store.calls) != 1 || store.calls[0].method != "account" || store.calls[0].subject != "person-1" || store.calls[0].status != test.status {
			t.Fatalf("%s calls = %+v, want one %s write for person-1", test.subject, store.calls, test.status)
		}
	}
}

// TestOccurredAtFallsBackToTheEnvelope proves a missing or unparseable
// occurred_at takes the envelope time, and an envelope without one takes now.
func TestOccurredAtFallsBackToTheEnvelope(t *testing.T) {
	envTime := time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)
	env := messagebus.Envelope{Timestamp: envTime}
	if got := eventTime("2026-11-02T08:00:00Z", env); !got.Equal(time.Date(2026, 11, 2, 8, 0, 0, 0, time.UTC)) {
		t.Fatalf("parsed occurred_at = %v", got)
	}
	if got := eventTime("not a time", env); !got.Equal(envTime) {
		t.Fatalf("unparseable occurred_at = %v, want the envelope time", got)
	}
	if got := eventTime("", messagebus.Envelope{}); time.Since(got) > time.Minute || got.IsZero() {
		t.Fatalf("no time anywhere = %v, want now", got)
	}
}

// TestMalformedLifecycleEventsAreAcknowledged proves a payload the consumer can
// never understand is dropped instead of being retried forever.
func TestMalformedLifecycleEventsAreAcknowledged(t *testing.T) {
	orgID := uuid.New()
	cases := []struct {
		name   string
		handle func(*Consumer, context.Context, messagebus.Envelope) error
		env    func() messagebus.Envelope
	}{
		{"membership suspended without user id", (*Consumer).handleMembershipSuspended, func() messagebus.Envelope {
			return testEnvelope(t, SubjectMembershipSuspended, membershipPayload{OrgID: orgID.String()})
		}},
		{"membership reactivated invalid org id", (*Consumer).handleMembershipReactivated, func() messagebus.Envelope {
			return testEnvelope(t, SubjectMembershipReactivated, membershipPayload{OrgID: "bad", UserID: "u"})
		}},
		{"membership reactivated invalid json", (*Consumer).handleMembershipReactivated, func() messagebus.Envelope {
			return messagebus.Envelope{ID: uuid.NewString(), Type: SubjectMembershipReactivated, Payload: json.RawMessage(`{`), Metadata: map[string]string{"version": "1"}}
		}},
		{"role changed without role", (*Consumer).handleMembershipRoleChanged, func() messagebus.Envelope {
			return testEnvelope(t, SubjectMembershipRoleChanged, membershipPayload{OrgID: orgID.String(), UserID: "u"})
		}},
		{"role changed unsupported version", (*Consumer).handleMembershipRoleChanged, func() messagebus.Envelope {
			return withVersion(testEnvelope(t, SubjectMembershipRoleChanged, membershipPayload{OrgID: orgID.String(), UserID: "u", Role: "admin"}), "2")
		}},
		{"org suspended invalid org id", (*Consumer).handleOrgSuspended, func() messagebus.Envelope {
			return testEnvelope(t, SubjectOrgSuspended, orgStatusPayload{OrgID: "not-a-uuid"})
		}},
		{"org reactivated invalid json", (*Consumer).handleOrgReactivated, func() messagebus.Envelope {
			return messagebus.Envelope{ID: uuid.NewString(), Type: SubjectOrgReactivated, Payload: json.RawMessage(`[`), Metadata: map[string]string{"version": "1"}}
		}},
		{"user disabled without user id", (*Consumer).handleUserDisabled, func() messagebus.Envelope {
			return testEnvelope(t, SubjectUserDisabled, userStatusPayload{StaffSubject: "staff-1"})
		}},
		{"user enabled invalid json", (*Consumer).handleUserEnabled, func() messagebus.Envelope {
			return messagebus.Envelope{ID: uuid.NewString(), Type: SubjectUserEnabled, Payload: json.RawMessage(`{`), Metadata: map[string]string{"version": "1"}}
		}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			store := &fakeEventStore{}
			consumer := NewConsumer(nil, store, testLogger())
			if err := test.handle(consumer, context.Background(), test.env()); err != nil {
				t.Fatalf("malformed event returned an error: %v", err)
			}
			if len(store.calls) != 0 {
				t.Fatalf("malformed event changed state: %+v", store.calls)
			}
		})
	}
}

// TestDatabaseErrorsAreReturnedForRetry proves every lifecycle handler returns a
// store failure, so the transport redelivers the event.
func TestDatabaseErrorsAreReturnedForRetry(t *testing.T) {
	orgID := uuid.New()
	cases := []struct {
		name   string
		handle func(*Consumer, context.Context, messagebus.Envelope) error
		env    messagebus.Envelope
	}{
		{"added", (*Consumer).handleMembershipAdded, testEnvelope(t, SubjectMembershipAdded, membershipPayload{OrgID: orgID.String(), UserID: "u", Status: "active", Role: "owner"})},
		{"removed", (*Consumer).handleMembershipRemoved, testEnvelope(t, SubjectMembershipRemoved, membershipPayload{OrgID: orgID.String(), UserID: "u"})},
		{"suspended", (*Consumer).handleMembershipSuspended, testEnvelope(t, SubjectMembershipSuspended, membershipPayload{OrgID: orgID.String(), UserID: "u"})},
		{"reactivated", (*Consumer).handleMembershipReactivated, testEnvelope(t, SubjectMembershipReactivated, membershipPayload{OrgID: orgID.String(), UserID: "u"})},
		{"role changed", (*Consumer).handleMembershipRoleChanged, testEnvelope(t, SubjectMembershipRoleChanged, membershipPayload{OrgID: orgID.String(), UserID: "u", Role: "admin"})},
		{"org suspended", (*Consumer).handleOrgSuspended, testEnvelope(t, SubjectOrgSuspended, orgStatusPayload{OrgID: orgID.String()})},
		{"user disabled", (*Consumer).handleUserDisabled, testEnvelope(t, SubjectUserDisabled, userStatusPayload{UserID: "u"})},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			store := &fakeEventStore{err: errors.New("database unavailable")}
			if err := test.handle(NewConsumer(nil, store, testLogger()), context.Background(), test.env); err == nil {
				t.Fatal("store failure was acknowledged instead of retried")
			}
		})
	}
}
