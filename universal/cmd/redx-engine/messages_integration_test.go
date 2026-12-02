package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/AbdulRehman19721986/RedxBaileys/universal/engine"
	"go.mau.fi/whatsmeow"
)

type fakeSession struct { pairingCode string }
func (fakeSession) Connect() error { return nil }
func (fakeSession) KeepAlive() error { return nil }
func (f *fakeSession) PairPhoneWithCode(_ context.Context, _ string, code string) (string, error) { f.pairingCode = code; return "PAIRCODE", nil }
func (fakeSession) SendText(context.Context, string, string) (string, error) { return "text-id", nil }
func (fakeSession) SendMedia(context.Context, string, engine.MediaOptions) (string, error) { return "media-id", nil }
func (fakeSession) SendButton(context.Context, string, engine.ButtonOptions) (string, error) { return "button-id", nil }
func (fakeSession) SendPoll(context.Context, string, engine.PollOptions) (string, error) { return "poll-id", nil }
func (fakeSession) SendLocation(context.Context, string, engine.LocationOptions) (string, error) { return "location-id", nil }
func (fakeSession) SendContact(context.Context, string, []engine.Contact) (string, error) { return "contact-id", nil }
func (fakeSession) GetGroupInfo(context.Context, string) (any, error) { return nil, nil }
func (fakeSession) GetJoinedGroups(context.Context) (any, error) { return nil, nil }
func (fakeSession) CreateGroup(context.Context, engine.GroupCreateOptions) (any, error) { return nil, nil }
func (fakeSession) LeaveGroup(context.Context, string) error { return nil }
func (fakeSession) UpdateGroupParticipants(context.Context, string, []string, whatsmeow.ParticipantChange) (any, error) { return nil, nil }
func (fakeSession) SetGroupName(context.Context, string, string) error { return nil }
func (fakeSession) SetGroupTopic(context.Context, string, string) error { return nil }
func (fakeSession) SendPresence(context.Context, string) error { return nil }
func (fakeSession) SubscribePresence(context.Context, string) error { return nil }
func (fakeSession) SendChatPresence(context.Context, string, string, string) error { return nil }
func (fakeSession) MarkRead(context.Context, []string, string, string, int64, string) error { return nil }
func (fakeSession) DownloadMessage(context.Context, json.RawMessage) (string, error) { return "", nil }
func (fakeSession) Status() engine.Status { return engine.Status{Connected: true, LoggedIn: true} }
func (fakeSession) Disconnect() {}
func (fakeSession) Close() error { return nil }

func TestCLIProtocolAllSendMethods(t *testing.T) {
	requests := []map[string]any{
		{"protocolVersion": 1, "id": "1", "method": "open", "session": "s", "params": map[string]any{"databasePath": "fake.db"}},
		{"protocolVersion": 1, "id": "1a", "method": "pairPhone", "session": "s", "params": map[string]any{"phone": "+923001234567", "customCode": "REDXMINI"}},
		{"protocolVersion": 1, "id": "2", "method": "status", "session": "s"},
		{"protocolVersion": 1, "id": "2a", "method": "keepAlive", "session": "s"},
		{"protocolVersion": 1, "id": "3", "method": "sendText", "session": "s", "params": map[string]any{"jid": "123@s.whatsapp.net", "text": "hello"}},
		{"protocolVersion": 1, "id": "4", "method": "sendMedia", "session": "s", "params": map[string]any{"jid": "123@s.whatsapp.net", "media": map[string]any{"kind": "image", "mimeType": "image/png"}, "data": "aGVsbG8="}},
		{"protocolVersion": 1, "id": "5", "method": "sendButton", "session": "s", "params": map[string]any{"jid": "123@s.whatsapp.net", "button": map[string]any{"body": "choose", "buttons": []any{map[string]any{"id": "a", "text": "A"}}}}},
		{"protocolVersion": 1, "id": "6", "method": "sendPoll", "session": "s", "params": map[string]any{"jid": "123@s.whatsapp.net", "poll": map[string]any{"question": "choose", "options": []string{"A", "B"}}}},
		{"protocolVersion": 1, "id": "7", "method": "sendLocation", "session": "s", "params": map[string]any{"jid": "123@s.whatsapp.net", "location": map[string]any{"latitude": 33.6, "longitude": 73.0}}},
		{"protocolVersion": 1, "id": "8", "method": "sendContact", "session": "s", "params": map[string]any{"jid": "123@s.whatsapp.net", "contacts": []any{map[string]any{"displayName": "Test", "phone": "+923001234567"}}}},
		{"protocolVersion": 1, "id": "9", "method": "close", "session": "s"},
	}
	var input strings.Builder
	for _, request := range requests {
		line, err := json.Marshal(request)
		if err != nil { t.Fatal(err) }
		input.Write(line)
		input.WriteByte('\n')
	}
	var output strings.Builder
	fake := &fakeSession{}
	factory := func(context.Context, string, engine.EventHandler) (sessionClient, error) { return fake, nil }
	if err := runWithFactory(strings.NewReader(input.String()), &output, factory); err != nil { t.Fatalf("run CLI: %v", err) }
	lines := strings.Split(strings.TrimSpace(output.String()), "\n")
	if len(lines) != len(requests) { t.Fatalf("responses=%d want=%d: %s", len(lines), len(requests), output.String()) }
	want := []string{"", "PAIRCODE", "", "", "text-id", "media-id", "button-id", "poll-id", "location-id", "contact-id", ""}
	for i, line := range lines {
		var got response
		if err := json.Unmarshal([]byte(line), &got); err != nil { t.Fatalf("response %d invalid JSON: %v", i+1, err) }
		if got.Error != "" { t.Fatalf("request %s failed: %s", got.ID, got.Error) }
		if want[i] != "" {
			encoded, err := json.Marshal(got.Result)
			if err != nil { t.Fatal(err) }
			if !strings.Contains(string(encoded), want[i]) { t.Fatalf("request %s result=%s want %s", got.ID, encoded, want[i]) }
		}
	}
}
	if fake.pairingCode != "REDXMINI" { t.Fatalf("pairing code forwarded = %q, want REDXMINI", fake.pairingCode) }
}
