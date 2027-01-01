package hscontrol

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"sync/atomic"
	"testing"
	"time"

	"github.com/blackhiden/headscale/hscontrol/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"tailscale.com/tailcfg"
	"tailscale.com/types/key"
)

func TestComputeHMAC(t *testing.T) {
	payload := []byte(`{"event_type":"node_up","timestamp":"2026-09-30T00:00:00Z"}`)
	secret := "test-secret"

	signature := computeHMAC(payload, secret)

	// Verify signature is a valid hex string
	assert.Len(t, signature, 64) // SHA256 produces 64 hex chars
	assert.Regexp(t, "^[0-9a-f]{64}$", signature)

	// Verify signature is deterministic
	signature2 := computeHMAC(payload, secret)
	assert.Equal(t, signature, signature2)

	// Verify different payloads produce different signatures
	differentPayload := []byte(`{"event_type":"node_down","timestamp":"2026-09-30T00:00:00Z"}`)
	differentSignature := computeHMAC(differentPayload, secret)
	assert.NotEqual(t, signature, differentSignature)
}

func TestWebhookDispatcher_SendWebhook(t *testing.T) {
	// Create a test HTTP server to receive webhook
	receivedPayload := ""
	receivedHeaders := http.Header{}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST", r.Method)
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		assert.Equal(t, "Headscale-Webhook/1.0", r.Header.Get("User-Agent"))

		// Store headers for verification
		receivedHeaders = r.Header.Clone()

		// Read body
		buf := make([]byte, 1024)
		n, _ := r.Body.Read(buf)
		receivedPayload = string(buf[:n])

		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	// Create webhook with secret
	eventsJSON, err := json.Marshal([]string{"node_up"})
	require.NoError(t, err)

	webhook := &types.Webhook{
		ID:             1,
		Name:           "test-webhook",
		URL:            server.URL,
		Events:         string(eventsJSON),
		Secret:         "test-secret",
		Enabled:        true,
		TimeoutSeconds: 5,
	}

	dispatcher := &WebhookDispatcher{}

	// Prepare payload
	payload := types.WebhookPayload{
		EventType: types.WebhookEventNodeUp,
		Timestamp: time.Now().UTC(),
		Data: types.NodeEventData{
			NodeID:   123,
			NodeName: "test-node",
			UserName: "test-user",
		},
	}

	payloadJSON, err := json.Marshal(payload)
	require.NoError(t, err)

	// Send webhook
	dispatcher.sendWebhook(webhook, payloadJSON, types.WebhookEventNodeUp)

	// Verify payload was received
	assert.NotEmpty(t, receivedPayload)

	// Verify signature was sent
	signature := receivedHeaders.Get("X-Headscale-Signature")
	assert.NotEmpty(t, signature)

	// Verify signature is correct
	expectedSignature := computeHMAC(payloadJSON, "test-secret")
	assert.Equal(t, expectedSignature, signature)

	// Verify payload content
	var receivedWebhookPayload types.WebhookPayload

	err = json.Unmarshal([]byte(receivedPayload), &receivedWebhookPayload)
	require.NoError(t, err)
	assert.Equal(t, types.WebhookEventNodeUp, receivedWebhookPayload.EventType)
}

func TestWebhookEventType_IsValid(t *testing.T) {
	tests := []struct {
		name  string
		event types.WebhookEventType
		valid bool
	}{
		{"node_up is valid", types.WebhookEventNodeUp, true},
		{"node_down is valid", types.WebhookEventNodeDown, true},
		{"health_check_fail is valid", types.WebhookEventHealthCheckFail, true},
		{"alert_firing is valid", types.WebhookEventAlertFiring, true},
		{"node_registered is valid", types.WebhookEventNodeRegistered, true},
		{"node_approved is valid", types.WebhookEventNodeApproved, true},
		{"node_expired is valid", types.WebhookEventNodeExpired, true},
		{"node_deleted is valid", types.WebhookEventNodeDeleted, true},
		{"route_pending is valid", types.WebhookEventRoutePending, true},
		{"route_approved is valid", types.WebhookEventRouteApproved, true},
		{"user_disabled is valid", types.WebhookEventUserDisabled, true},
		{"invalid event", types.WebhookEventType("invalid"), false},
		{"empty event", types.WebhookEventType(""), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.valid, tt.event.IsValid())
		})
	}
}

func TestAllWebhookEventTypes(t *testing.T) {
	events := types.AllWebhookEventTypes()

	assert.Len(t, events, 11)
	assert.Contains(t, events, types.WebhookEventNodeUp)
	assert.Contains(t, events, types.WebhookEventNodeDown)
	assert.Contains(t, events, types.WebhookEventHealthCheckFail)
	assert.Contains(t, events, types.WebhookEventAlertFiring)
	assert.Contains(t, events, types.WebhookEventNodeRegistered)
	assert.Contains(t, events, types.WebhookEventNodeApproved)
	assert.Contains(t, events, types.WebhookEventNodeExpired)
	assert.Contains(t, events, types.WebhookEventNodeDeleted)
	assert.Contains(t, events, types.WebhookEventRoutePending)
	assert.Contains(t, events, types.WebhookEventRouteApproved)
	assert.Contains(t, events, types.WebhookEventUserDisabled)
}

func TestWebhookDispatcher_RetriesTransientFailures(t *testing.T) {
	var attempts atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if attempts.Add(1) < 3 {
			w.WriteHeader(http.StatusInternalServerError)

			return
		}

		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	webhook := &types.Webhook{
		ID:             1,
		Name:           "retry-webhook",
		URL:            server.URL,
		Enabled:        true,
		TimeoutSeconds: 5,
	}

	dispatcher := &WebhookDispatcher{retryBaseDelay: time.Millisecond}
	dispatcher.sendWebhook(
		webhook,
		[]byte(`{"event_type":"node_up"}`),
		types.WebhookEventNodeUp,
	)

	assert.Equal(t, int32(3), attempts.Load())
}

func TestWebhookDispatcher_DoesNotRetryClientErrors(t *testing.T) {
	var attempts atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts.Add(1)
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer server.Close()

	webhook := &types.Webhook{
		ID:             1,
		Name:           "bad-request-webhook",
		URL:            server.URL,
		Enabled:        true,
		TimeoutSeconds: 5,
	}

	dispatcher := &WebhookDispatcher{retryBaseDelay: time.Millisecond}
	dispatcher.sendWebhook(
		webhook,
		[]byte(`{"event_type":"node_up"}`),
		types.WebhookEventNodeUp,
	)

	assert.Equal(t, int32(1), attempts.Load())
}

func TestLifecycleWebhookEvents(t *testing.T) {
	app := createTestApp(t)
	app.state.SetDeviceApprovalForTesting(true)

	type event struct {
		eventType types.WebhookEventType
		data      any
	}

	events := make(chan event, 32)
	app.state.SetWebhookHook(func(eventType types.WebhookEventType, data any) {
		events <- event{eventType, data}
	})

	expectEvent := func(want types.WebhookEventType) any {
		t.Helper()

		select {
		case got := <-events:
			require.Equal(t, want, got.eventType)

			return got.data
		case <-time.After(5 * time.Second):
			t.Fatalf("timed out waiting for %s", want)

			return nil
		}
	}

	user := app.state.CreateUserForTest("alice")
	pak, err := app.state.CreatePreAuthKey(user.TypedID(), false, false, nil, nil)
	require.NoError(t, err)

	machineKey := key.NewMachine()
	nodeKey := key.NewNode()

	_, err = app.handleRegisterWithAuthKey(tailcfg.RegisterRequest{
		Auth:     &tailcfg.RegisterResponseAuth{AuthKey: pak.Key},
		NodeKey:  nodeKey.Public(),
		Hostinfo: &tailcfg.Hostinfo{Hostname: "node-a"},
	}, machineKey.Public())
	require.NoError(t, err)

	node, ok := app.state.GetNodeByNodeKey(nodeKey.Public())
	require.True(t, ok)

	registered, ok := expectEvent(types.WebhookEventNodeRegistered).(types.NodeEventData)
	require.True(t, ok)
	assert.Equal(t, node.ID().Uint64(), registered.NodeID)
	assert.Equal(t, "alice", registered.UserName)

	_, _, err = app.state.SetNodeApproval(node.ID(), "", true)
	require.NoError(t, err)

	approved, ok := expectEvent(types.WebhookEventNodeApproved).(types.NodeEventData)
	require.True(t, ok)
	assert.Equal(t, node.ID().Uint64(), approved.NodeID)

	route := netip.MustParsePrefix("10.0.0.0/24")

	_, err = app.state.UpdateNodeFromMapRequest(node.ID(), tailcfg.MapRequest{
		NodeKey:  node.NodeKey(),
		DiscoKey: node.DiscoKey(),
		Hostinfo: &tailcfg.Hostinfo{
			Hostname:    "node-a",
			RoutableIPs: []netip.Prefix{route},
		},
	})
	require.NoError(t, err)

	pending, ok := expectEvent(types.WebhookEventRoutePending).(types.RouteEventData)
	require.True(t, ok)
	assert.Equal(t, route.String(), pending.Route)
	assert.False(t, pending.IsExit)

	_, _, err = app.state.SetApprovedRoutes(node.ID(), []netip.Prefix{route})
	require.NoError(t, err)

	routeApproved, ok := expectEvent(types.WebhookEventRouteApproved).(types.RouteEventData)
	require.True(t, ok)
	assert.Equal(t, route.String(), routeApproved.Route)

	_, _, err = app.state.ExpireNodeAt(node.ID(), time.Now())
	require.NoError(t, err)

	expired, ok := expectEvent(types.WebhookEventNodeExpired).(types.NodeEventData)
	require.True(t, ok)
	assert.Equal(t, node.ID().Uint64(), expired.NodeID)

	node, ok = app.state.GetNodeByID(node.ID())
	require.True(t, ok)

	_, err = app.state.DeleteNode(node)
	require.NoError(t, err)

	deleted, ok := expectEvent(types.WebhookEventNodeDeleted).(types.NodeEventData)
	require.True(t, ok)
	assert.Equal(t, node.ID().Uint64(), deleted.NodeID)

	_, _, err = app.state.SetUserDisabled(types.UserID(user.ID), true)
	require.NoError(t, err)

	disabled, ok := expectEvent(types.WebhookEventUserDisabled).(types.UserEventData)
	require.True(t, ok)
	assert.Equal(t, uint64(user.ID), disabled.UserID)
	assert.Equal(t, "alice", disabled.UserName)
}
