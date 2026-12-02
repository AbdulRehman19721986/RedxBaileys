package sdk

import (
	"context"
	"path/filepath"
	"testing"
)

func TestNativeSDKOpensPersistentSession(t *testing.T) {
	path := filepath.Join(t.TempDir(), "native-sdk.db")
	client, err := NewClient(context.Background(), Options{DatabasePath: path}, nil)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	defer func() {
		if err := client.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	}()

	status := client.Status()
	if status.Connected || status.LoggedIn {
		t.Fatalf("new session should be disconnected and logged out: %+v", status)
	}
}
