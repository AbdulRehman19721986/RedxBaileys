package engine

import (
	"context"
	"os"
	"path/filepath"
	"testing"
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
