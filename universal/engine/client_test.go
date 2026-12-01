package engine

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"go.mau.fi/whatsmeow/proto/waCompanionReg"
	"go.mau.fi/whatsmeow/proto/waWa6"
	"go.mau.fi/whatsmeow/store"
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
