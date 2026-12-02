package engine

import (
	"context"
	"encoding/json"
	"os"
	"sync/atomic"
	"path/filepath"
	"testing"
	"time"

	waE2E "go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/proto/waCompanionReg"
	"go.mau.fi/whatsmeow/proto/waWa6"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"
)

func TestNewClientCreatesPersistentSessionStore(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sessions", "redx.db")
	client, err := NewClient(context.Background(), path, nil)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	defer func() {
		if err := client.Close(); err != nil {
			t.Errorf("Close() error = %v", err)
		}
	}()

	status := client.Status()
	if status.Connected {
		t.Fatal("new client unexpectedly connected")
	}
	if status.LoggedIn {
		t.Fatal("new client unexpectedly logged in")
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("session database was not created: %v", err)
	}
}

func TestNewClientRejectsEmptyDatabasePath(t *testing.T) {
	if _, err := NewClient(context.Background(), " ", nil); err == nil {
		t.Fatal("NewClient() accepted an empty database path")
	}
}

func TestREDXCompanionProfileUsesAndroidPhoneIdentity(t *testing.T) {
	configureREDXCompanionProfile()

	if got := store.DeviceProps.GetPlatformType(); got != waCompanionReg.DeviceProps_ANDROID_PHONE {
		t.Fatalf("platform type = %v, want Android phone", got)
	}
	if got := store.DeviceProps.GetOs(); got != "Chrome" {
		t.Fatalf("companion OS = %q, want Chrome", got)
	}
	if got := store.BaseClientPayload.UserAgent.GetPlatform(); got != waWa6.ClientPayload_UserAgent_ANDROID {
		t.Fatalf("client platform = %v, want Android", got)
	}
	if store.BaseClientPayload.WebInfo != nil {
		t.Fatal("Android companion profile must not send desktop WebInfo")
	}
	if got := store.DeviceProps.GetVersion().GetPrimary(); got != 10 {
		t.Fatalf("companion version primary = %d, want 10", got)
	}
}

func TestIncomingViewOnceFlagsAreForwarded(t *testing.T) {
	var got Event
	client := &Client{
		onEvent: func(evt Event) {
			got = evt
		},
	}
	client.handleWhatsmeowEvent(&events.Message{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{
				Chat: types.NewJID("923001234567", types.DefaultUserServer),
			},
			ID: "REDX-VIEWONCE-TEST",
			Timestamp: time.Now(),
		},
		Message: &waE2E.Message{Conversation: proto.String("fixture")},
		IsViewOnce: true,
		IsViewOnceV2: true,
		IsViewOnceV2Extension: true,
	})

	if got.Name != "messages.upsert" {
		t.Fatalf("event name = %q, want messages.upsert", got.Name)
	}
	var payload struct {
		Messages []struct {
			ViewOnce bool `json:"viewOnce"`
			ViewOnceV2 bool `json:"viewOnceV2"`
			ViewOnceV2Extension bool `json:"viewOnceV2Extension"`
		} `json:"messages"`
	}
	if err := json.Unmarshal(got.Data, &payload); err != nil {
		t.Fatalf("decode event payload: %v", err)
	}
	if len(payload.Messages) != 1 {
		t.Fatalf("message count = %d, want 1", len(payload.Messages))
	}
	message := payload.Messages[0]
	if !message.ViewOnce || !message.ViewOnceV2 || !message.ViewOnceV2Extension {
		t.Fatalf("View Once flags were not all preserved: %+v", message)
	}
}


func TestEventWorkerPreservesOrderAndDrainsOnShutdown(t *testing.T) {
	received := make(chan string, 3)
	client := &Client{
		onEvent: func(evt Event) { received <- evt.Name },
		eventQueue: make(chan Event, 64),
		eventDone: make(chan struct{}),
		workerDone: make(chan struct{}),
	}
	go client.runEventWorker()

	client.eventQueue <- Event{Name: "first"}
	client.eventQueue <- Event{Name: "second"}
	client.eventQueue <- Event{Name: "third"}
	close(client.eventDone)

	select {
	case <-client.workerDone:
	case <-time.After(2 * time.Second):
		t.Fatal("event worker did not stop")
	}

	want := []string{"first", "second", "third"}
	for _, expected := range want {
		select {
		case got := <-received:
			if got != expected {
				t.Fatalf("event order = %q, want %q", got, expected)
			}
		default:
			t.Fatalf("event %q was not delivered before shutdown", expected)
		}
	}
}


func BenchmarkEventQueueDispatch(b *testing.B) {
	client := &Client{
		onEvent: func(Event) {},
		eventQueue: make(chan Event, 64),
		eventDone: make(chan struct{}),
		workerDone: make(chan struct{}),
	}
	go client.runEventWorker()
	event := Event{Name: "benchmark", Data: json.RawMessage(`{"ok":true}`)}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		client.eventQueue <- event
	}
	b.StopTimer()
	close(client.eventDone)
	<-client.workerDone
}


func TestNewClientUsesBoundedEventQueue(t *testing.T) {
	client, err := NewClient(context.Background(), filepath.Join(t.TempDir(), "bounded.db"), nil)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	defer client.Close()

	if got := cap(client.eventQueue); got != eventQueueCapacity {
		t.Fatalf("event queue capacity = %d, want 64", got)
	}
}


func TestCloseWaitsForBlockedEventProducerAndDrainsQueue(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	var delivered atomic.Int32
	client := &Client{
		onEvent: func(Event) {
			if delivered.Add(1) == 1 {
				close(entered)
				<-release
			}
		},
		eventQueue: make(chan Event, eventQueueCapacity),
		eventDone: make(chan struct{}),
		workerDone: make(chan struct{}),
	}
	go client.runEventWorker()

	client.emit("first", map[string]bool{"ok": true})
	select {
	case <-entered:
	case <-time.After(2 * time.Second):
		t.Fatal("event worker did not start delivery")
	}
	for i := 0; i < eventQueueCapacity; i++ {
		client.emit("queued", i)
	}

	// Register a producer under the same gate used by emit(), then block it on
	// the full queue. Close must wait for it before telling the worker to drain.
	client.eventMu.Lock()
	client.eventWG.Add(1)
	client.eventMu.Unlock()
	producerDone := make(chan struct{})
	go func() {
		defer close(producerDone)
		defer client.eventWG.Done()
		client.eventQueue <- Event{Name: "last"}
	}()

	closeDone := make(chan error, 1)
	go func() { closeDone <- client.Close() }()
	close(release)

	select {
	case err := <-closeDone:
		if err != nil {
			t.Fatalf("Close() error = %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Close() deadlocked with a blocked event producer")
	}
	<-producerDone
	if got := delivered.Load(); got != eventQueueCapacity+2 {
		t.Fatalf("delivered events = %d, want %d", got, eventQueueCapacity+2)
	}
}

func TestQRSignalMarksPairingHandshakeReady(t *testing.T) {
	ready := make(chan struct{})
	client := &Client{qrReady: ready}
	client.handleWhatsmeowEvent(&events.QR{Codes: []string{"test-qr"}})
	select {
	case <-ready:
	case <-time.After(time.Second):
		t.Fatal("QR event did not release pairing readiness")
	}
}

func TestKeepAliveEnablesWhatsmeowRecovery(t *testing.T) {
	client, err := NewClient(context.Background(), filepath.Join(t.TempDir(), "keepalive.db"), nil)
	if err != nil { t.Fatalf("NewClient() error = %v", err) }
	defer client.Close()
	if err = client.KeepAlive(); err != nil { t.Fatalf("KeepAlive() error = %v", err) }
	if !client.client.EnableAutoReconnect { t.Fatal("KeepAlive did not enable native reconnect") }
}
