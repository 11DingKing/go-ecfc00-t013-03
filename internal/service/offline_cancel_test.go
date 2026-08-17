package service

import (
	"context"
	"encoding/json"
	"testing"

	"qilianpatrol/internal/domain"
)

// TestOfflineProcessSkipsWorkAfterCancel runs the outbox replay with a context
// that is already cancelled, as happens when the process is shutting down. No
// buffered event may be transmitted; the batch must stay pending so a later
// replay still delivers it exactly once.
func TestOfflineProcessSkipsWorkAfterCancel(t *testing.T) {
	c, _ := testContainer(t, testConfig())

	firePayload, err := json.Marshal(map[string]any{"reporter_id": "o1", "lat": 38.0, "lon": 100.0})
	if err != nil {
		t.Fatal(err)
	}
	if added := c.OfflineSvc.Enqueue([]OfflineEvent{{SeqID: 1, Type: "fire", Payload: firePayload}}); len(added) != 1 {
		t.Fatalf("enqueued %d events, want 1", len(added))
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	c.OfflineSvc.Process(ctx)

	st := c.OfflineSvc.Status()
	if st.Pending != 1 || st.Sent != 0 || st.Failed != 0 {
		t.Fatalf("outbox after a cancelled replay = %+v, want the event still pending", st)
	}
	if n := len(c.Fire.List()); n != 0 {
		t.Fatalf("fires created during a cancelled replay = %d, want 0", n)
	}

	// Once the platform is running again the same buffered event replays.
	c.OfflineSvc.Process(context.Background())
	st = c.OfflineSvc.Status()
	if st.Sent != 1 || st.Pending != 0 || st.Failed != 0 {
		t.Fatalf("outbox after recovery = %+v, want 1 sent", st)
	}
	if n := len(c.Fire.List()); n != 1 {
		t.Fatalf("fires after recovery = %d, want 1", n)
	}

	for _, a := range c.Notifier.(*domain.MemNotifier).Alerts() {
		if a.Kind == domain.AlertOfflineFailure {
			t.Fatalf("a cancelled replay must not raise a takeover alert: %+v", a)
		}
	}
}
