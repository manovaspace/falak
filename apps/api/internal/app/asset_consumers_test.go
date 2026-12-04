package app

import (
	"context"
	"log/slog"
	"slices"
	"testing"

	"github.com/manovaspace/falak/apps/api/internal/modules/assets"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	messagebus "github.com/manovaspace/orbit-kit/messagebus"
)

// recordingBus is a messagebus.Bus that only records which subjects were subscribed.
type recordingBus struct {
	subjects []string
}

func (b *recordingBus) Publish(context.Context, string, messagebus.Envelope) error { return nil }

func (b *recordingBus) Subscribe(_ context.Context, subject string, _ messagebus.Handler) error {
	b.subjects = append(b.subjects, subject)
	return nil
}

func (b *recordingBus) Request(context.Context, string, messagebus.Envelope) (*messagebus.Envelope, error) {
	return nil, nil
}

func (b *recordingBus) Close() error { return nil }

// TestSubscribeAssetConsumersByMode pins which process modes subscribe the asset
// bill consumers. The demo serves finance bill routes from cmd/all over inproc, so
// the NATS-connected expenses process must own the asset-line subjects too.
func TestSubscribeAssetConsumersByMode(t *testing.T) {
	assetLines := []string{assets.SubjectAssetLinePosted, assets.SubjectAssetLineVoided}
	tests := []struct {
		mode    Mode
		want    []string
		notWant []string
	}{
		{mode: ModeAll, want: append(slices.Clone(assetLines), expenses.SubjectAssetDisposed)},
		{mode: ModeExpenses, want: append(slices.Clone(assetLines), expenses.SubjectAssetDisposed)},
		{mode: ModeInventory, notWant: assetLines},
		{mode: ModeIdentity, notWant: assetLines},
	}
	for _, tt := range tests {
		t.Run(string(tt.mode), func(t *testing.T) {
			bus := &recordingBus{}
			if err := subscribeAssetConsumers(context.Background(), bus, tt.mode, nil, nil, slog.Default()); err != nil {
				t.Fatalf("subscribeAssetConsumers: %v", err)
			}
			for _, subject := range tt.want {
				if !slices.Contains(bus.subjects, subject) {
					t.Errorf("mode %s: subjects %v, want %s subscribed", tt.mode, bus.subjects, subject)
				}
			}
			for _, subject := range tt.notWant {
				if slices.Contains(bus.subjects, subject) {
					t.Errorf("mode %s: subjects %v, want %s not subscribed", tt.mode, bus.subjects, subject)
				}
			}
		})
	}
}
