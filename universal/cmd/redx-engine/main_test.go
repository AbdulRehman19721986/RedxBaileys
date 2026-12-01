package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestCLIProtocolOpenStatusClose(t *testing.T) {
	databasePath := t.TempDir() + "/session.db"
	input := strings.Join([]string{
		fmt.Sprintf(`{"protocolVersion":1,"id":"1","method":"open","session":"test-session","params":{"databasePath":%q}}`, databasePath),
		`{"protocolVersion":1,"id":"2","method":"status","session":"test-session"}`,
		`{"protocolVersion":1,"id":"3","method":"close","session":"test-session"}`,
	}, "\n") + "\n"

	var output bytes.Buffer
	if err := run(strings.NewReader(input), &output); err != nil {
		t.Fatalf("run CLI: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(output.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("expected 3 JSONL responses, got %d: %s", len(lines), output.String())
	}

	var opened, status, closed response
	for i, target := range []*response{&opened, &status, &closed} {
		if err := json.Unmarshal([]byte(lines[i]), target); err != nil {
			t.Fatalf("decode response %d: %v", i+1, err)
		}
		if target.ProtocolVersion != protocolVersion {\n\t\t\tt.Fatalf("response %d protocol version = %d, want %d", i+1, target.ProtocolVersion, protocolVersion)\n\t\t}\n\t\tif target.Type != "response" {
			t.Fatalf("response %d has type %q", i+1, target.Type)
		}
		if target.Error != "" {
			t.Fatalf("response %d returned error: %s", i+1, target.Error)
		}
	}

	if opened.ID != "1" || opened.Session != "test-session" {
		t.Fatalf("unexpected open response: %+v", opened)
	}
	if closed.ID != "3" || closed.Result == nil {
		t.Fatalf("unexpected close response: %+v", closed)
	}

	statusJSON, err := json.Marshal(status.Result)
	if err != nil {
		t.Fatalf("marshal status result: %v", err)
	}
	var statusValue map[string]any
	if err = json.Unmarshal(statusJSON, &statusValue); err != nil {
		t.Fatalf("decode status result: %v", err)
	}
	if statusValue["connected"] != false || statusValue["loggedIn"] != false {
		t.Fatalf("new session should start disconnected and logged out: %s", statusJSON)
	}
}

func TestCLIProtocolReportsMalformedAndInvalidRequests(t *testing.T) {
	input := strings.Join([]string{
		"{not-json",
		`{"protocolVersion":1,"id":"missing-session","method":"status"}`,
		`{"protocolVersion":1,"id":"unknown","session":"s","method":"not-a-method"}`,
	}, "\n") + "\n"

	var output bytes.Buffer
	if err := run(strings.NewReader(input), &output); err != nil {
		t.Fatalf("run CLI: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(output.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("expected 3 error responses, got %d: %s", len(lines), output.String())
	}
	for i, line := range lines {
		var got response
		if err := json.Unmarshal([]byte(line), &got); err != nil {
			t.Fatalf("decode error response %d: %v", i+1, err)
		}
		if got.Type != "response" || got.Error == "" {
			t.Fatalf("expected structured error response %d, got %+v", i+1, got)
		}
	}
	if !strings.Contains(lines[0], "invalid request JSON") {
		t.Fatalf("malformed JSON error was not reported: %s", lines[0])
	}
	if !strings.Contains(lines[1], "session id is required") {
		t.Fatalf("missing session error was not reported: %s", lines[1])
	}
	if !strings.Contains(lines[2], "unknown method") {
		t.Fatalf("unknown method error was not reported: %s", lines[2])
	}
}

func TestCLIRejectsUnsupportedProtocolVersion(t *testing.T) {
	input := `{"protocolVersion":99,"id":"future","session":"s","method":"status"}` + "\n"
	var output bytes.Buffer
	if err := run(strings.NewReader(input), &output); err != nil {
		t.Fatalf("run CLI: %v", err)
	}
	var got response
	if err := json.Unmarshal(bytes.TrimSpace(output.Bytes()), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.ProtocolVersion != protocolVersion {
		t.Fatalf("response protocol version = %d, want %d", got.ProtocolVersion, protocolVersion)
	}
	if !strings.Contains(got.Error, "unsupported protocolVersion 99") {
		t.Fatalf("unexpected version mismatch response: %+v", got)
	}
}
