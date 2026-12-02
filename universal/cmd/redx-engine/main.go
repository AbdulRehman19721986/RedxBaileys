package main

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/AbdulRehman19721986/RedxBaileys/universal/engine"
	"go.mau.fi/whatsmeow"
)

const protocolVersion = 1

type request struct {
	ProtocolVersion int                        `json:"protocolVersion"`
	ID              string                     `json:"id"`
	Method          string                     `json:"method"`
	Session         string                     `json:"session"`
	Params          map[string]json.RawMessage `json:"params"`
}

type response struct {
	ProtocolVersion int    `json:"protocolVersion"`
	Type            string `json:"type"`
	ID              string `json:"id,omitempty"`
	Session         string `json:"session,omitempty"`
	Result          any    `json:"result,omitempty"`
	Error           string `json:"error,omitempty"`
	Event           string `json:"event,omitempty"`
	Data            any    `json:"data,omitempty"`
}

type sessionClient interface {
	Connect() error
	KeepAlive() error
	PairPhoneWithCode(context.Context, string, string) (string, error)
	SendText(context.Context, string, string) (string, error)
	SendMedia(context.Context, string, engine.MediaOptions) (string, error)
	SendButton(context.Context, string, engine.ButtonOptions) (string, error)
	SendPoll(context.Context, string, engine.PollOptions) (string, error)
	SendLocation(context.Context, string, engine.LocationOptions) (string, error)
	SendContact(context.Context, string, []engine.Contact) (string, error)
	GetGroupInfo(context.Context, string) (any, error)
	GetJoinedGroups(context.Context) (any, error)
	CreateGroup(context.Context, engine.GroupCreateOptions) (any, error)
	LeaveGroup(context.Context, string) error
	UpdateGroupParticipants(context.Context, string, []string, whatsmeow.ParticipantChange) (any, error)
	SetGroupName(context.Context, string, string) error
	SetGroupTopic(context.Context, string, string) error
	SendPresence(context.Context, string) error
	SubscribePresence(context.Context, string) error
	SendChatPresence(context.Context, string, string, string) error
	MarkRead(context.Context, []string, string, string, int64, string) error
	DownloadMessage(context.Context, json.RawMessage) (string, error)
	Status() engine.Status
	Disconnect()
	Close() error
}

type clientFactory func(context.Context, string, engine.EventHandler) (sessionClient, error)

type server struct {
	mu        sync.RWMutex
	writeMu   sync.Mutex
	sessions  map[string]sessionClient
	output    io.Writer
	newClient clientFactory
}

func (s *server) write(value response) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	_ = json.NewEncoder(s.output).Encode(value)
}

func (s *server) emit(session string, evt engine.Event) {
	var data any
	if len(evt.Data) > 0 { data = json.RawMessage(evt.Data) }
	s.write(response{ProtocolVersion: protocolVersion, Type: "event", Session: session, Event: evt.Name, Data: data})
}

func decode[T any](params map[string]json.RawMessage, key string) (T, error) {
	var value T
	raw, ok := params[key]
	if !ok { return value, fmt.Errorf("missing parameter %q", key) }
	err := json.Unmarshal(raw, &value)
	return value, err
}

func (s *server) handle(req request) (any, error) {
	if req.ProtocolVersion != protocolVersion { return nil, fmt.Errorf("unsupported protocolVersion %d; supported version is %d", req.ProtocolVersion, protocolVersion) }
	if req.ID == "" { return nil, errors.New("request id is required") }
	if req.Session == "" { return nil, errors.New("session id is required") }

	s.mu.RLock()
	client := s.sessions[req.Session]
	s.mu.RUnlock()

	switch req.Method {
	case "open":
		if client != nil { return map[string]any{"opened": true, "existing": true}, nil }
		databasePath, err := decode[string](req.Params, "databasePath")
		if err != nil { return nil, err }
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		factory := s.newClient
		if factory == nil {
			factory = func(ctx context.Context, path string, handler engine.EventHandler) (sessionClient, error) {
				return engine.NewClient(ctx, path, handler)
			}
		}
		created, err := factory(ctx, filepath.Clean(databasePath), func(evt engine.Event) { s.emit(req.Session, evt) })
		if err != nil { return nil, err }
		s.mu.Lock()
		if existing := s.sessions[req.Session]; existing != nil {
			s.mu.Unlock()
			_ = created.Close()
			return map[string]any{"opened": true, "existing": true}, nil
		}
		s.sessions[req.Session] = created
		s.mu.Unlock()
		return map[string]any{"opened": true}, nil
	case "connect", "keepAlive", "pairPhone", "sendText", "sendMedia", "sendButton", "sendPoll", "sendLocation", "sendContact", "getGroupInfo", "getJoinedGroups", "createGroup", "leaveGroup", "updateGroupParticipants", "setGroupName", "setGroupTopic", "sendPresence", "subscribePresence", "sendChatPresence", "markRead", "downloadMessage", "status", "disconnect", "close":
		if client == nil { return nil, fmt.Errorf("session %q is not open", req.Session) }
		switch req.Method {
		case "connect":
			return map[string]any{"started": true}, client.Connect()
		case "keepAlive":
			if err := client.KeepAlive(); err != nil { return nil, err }
			return map[string]any{"enabled": true}, nil
		case "pairPhone":
			phone, err := decode[string](req.Params, "phone"); if err != nil { return nil, err }
			customCode, _ := decode[string](req.Params, "customCode")
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second); defer cancel()
			return client.PairPhoneWithCode(ctx, phone, customCode)
		case "sendText":
			jid, err := decode[string](req.Params, "jid"); if err != nil { return nil, err }
			message, err := decode[string](req.Params, "text"); if err != nil { return nil, err }
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second); defer cancel()
			return client.SendText(ctx, jid, message)
		case "sendMedia":
			jid, err := decode[string](req.Params, "jid"); if err != nil { return nil, err }
			raw, ok := req.Params["media"]; if !ok { return nil, errors.New("missing parameter \"media\"") }
			var options engine.MediaOptions
			if err = json.Unmarshal(raw, &options); err != nil { return nil, fmt.Errorf("decode media: %w", err) }
			if len(options.Data) == 0 {
				if encodedRaw, ok := req.Params["data"]; ok {
					var encoded string
					if err = json.Unmarshal(encodedRaw, &encoded); err != nil { return nil, err }
					options.Data, err = base64.StdEncoding.DecodeString(encoded)
					if err != nil { return nil, fmt.Errorf("decode media data as base64: %w", err) }
				}
			}
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute); defer cancel()
			return client.SendMedia(ctx, jid, options)
		case "sendButton":
			jid, err := decode[string](req.Params, "jid"); if err != nil { return nil, err }
			var options engine.ButtonOptions
			if err = json.Unmarshal(req.Params["button"], &options); err != nil { return nil, fmt.Errorf("decode button: %w", err) }
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second); defer cancel()
			return client.SendButton(ctx, jid, options)
		case "sendPoll":
			jid, err := decode[string](req.Params, "jid"); if err != nil { return nil, err }
			var options engine.PollOptions
			if err = json.Unmarshal(req.Params["poll"], &options); err != nil { return nil, fmt.Errorf("decode poll: %w", err) }
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second); defer cancel()
			return client.SendPoll(ctx, jid, options)
		case "sendLocation":
			jid, err := decode[string](req.Params, "jid"); if err != nil { return nil, err }
			var options engine.LocationOptions
			if err = json.Unmarshal(req.Params["location"], &options); err != nil { return nil, fmt.Errorf("decode location: %w", err) }
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second); defer cancel()
			return client.SendLocation(ctx, jid, options)
		case "sendContact":
			jid, err := decode[string](req.Params, "jid"); if err != nil { return nil, err }
			var contacts []engine.Contact
			if err = json.Unmarshal(req.Params["contacts"], &contacts); err != nil { return nil, fmt.Errorf("decode contacts: %w", err) }
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second); defer cancel()
			return client.SendContact(ctx, jid, contacts)
		case "getGroupInfo":
			jid, err := decode[string](req.Params, "jid"); if err != nil { return nil, err }
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second); defer cancel()
			return client.GetGroupInfo(ctx, jid)
		case "getJoinedGroups":
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second); defer cancel()
			return client.GetJoinedGroups(ctx)
		case "createGroup":
			var options engine.GroupCreateOptions
			if err := json.Unmarshal(req.Params["group"], &options); err != nil { return nil, fmt.Errorf("decode group: %w", err) }
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second); defer cancel()
			return client.CreateGroup(ctx, options)
		case "leaveGroup":
			jid, err := decode[string](req.Params, "jid"); if err != nil { return nil, err }
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second); defer cancel()
			return map[string]any{"left": true}, client.LeaveGroup(ctx, jid)
		case "updateGroupParticipants":
			jid, err := decode[string](req.Params, "jid"); if err != nil { return nil, err }
			participants, err := decode[[]string](req.Params, "participants"); if err != nil { return nil, err }
			action, err := decode[string](req.Params, "action"); if err != nil { return nil, err }
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second); defer cancel()
			return client.UpdateGroupParticipants(ctx, jid, participants, whatsmeow.ParticipantChange(action))
		case "setGroupName", "setGroupTopic":
			jid, err := decode[string](req.Params, "jid"); if err != nil { return nil, err }
			value, err := decode[string](req.Params, "value"); if err != nil { return nil, err }
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second); defer cancel()
			if req.Method == "setGroupName" { return map[string]any{"updated": true}, client.SetGroupName(ctx, jid, value) }
			return map[string]any{"updated": true}, client.SetGroupTopic(ctx, jid, value)
		case "sendPresence":
			state, err := decode[string](req.Params, "state"); if err != nil { return nil, err }
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second); defer cancel()
			return map[string]any{"sent": true}, client.SendPresence(ctx, state)
		case "subscribePresence":
			jid, err := decode[string](req.Params, "jid"); if err != nil { return nil, err }
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second); defer cancel()
			return map[string]any{"subscribed": true}, client.SubscribePresence(ctx, jid)
		case "sendChatPresence":
			jid, err := decode[string](req.Params, "jid"); if err != nil { return nil, err }
			state, err := decode[string](req.Params, "state"); if err != nil { return nil, err }
			media, _ := decode[string](req.Params, "media")
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second); defer cancel()
			return map[string]any{"sent": true}, client.SendChatPresence(ctx, jid, state, media)
		case "markRead":
			ids, err := decode[[]string](req.Params, "ids"); if err != nil { return nil, err }
			chat, err := decode[string](req.Params, "chat"); if err != nil { return nil, err }
			sender, _ := decode[string](req.Params, "sender")
			timestamp, _ := decode[int64](req.Params, "timestamp")
			receiptType, _ := decode[string](req.Params, "receiptType")
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second); defer cancel()
			return map[string]any{"marked": true}, client.MarkRead(ctx, ids, chat, sender, timestamp, receiptType)
		case "downloadMessage":
			raw, ok := req.Params["message"]; if !ok { return nil, errors.New("missing parameter \"message\"") }
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute); defer cancel()
			return client.DownloadMessage(ctx, raw)
		case "status":
			return client.Status(), nil
		case "disconnect":
			client.Disconnect()
			return map[string]any{"disconnected": true}, nil
		case "close":
			s.mu.Lock()
			delete(s.sessions, req.Session)
			s.mu.Unlock()
			return map[string]any{"closed": true}, client.Close()
		}
	}
	return nil, fmt.Errorf("unknown method %q", req.Method)
}

func run(input io.Reader, output io.Writer) error {
	return runWithFactory(input, output, nil)
}

func runWithFactory(input io.Reader, output io.Writer, factory clientFactory) error {
	s := &server{sessions: make(map[string]sessionClient), output: output, newClient: factory}
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 64*1024), 8*1024*1024)
	for scanner.Scan() {
		var req request
		if err := json.Unmarshal(scanner.Bytes(), &req); err != nil {
			s.write(response{ProtocolVersion: protocolVersion, Type: "response", Error: "invalid request JSON: " + err.Error()})
			continue
		}
		result, err := s.handle(req)
		if err != nil {
			s.write(response{ProtocolVersion: protocolVersion, Type: "response", ID: req.ID, Session: req.Session, Error: err.Error()})
			continue
		}
		s.write(response{ProtocolVersion: protocolVersion, Type: "response", ID: req.ID, Session: req.Session, Result: result})
	}
	s.mu.Lock()
	clients := make([]sessionClient, 0, len(s.sessions))
	for _, client := range s.sessions { clients = append(clients, client) }
	s.sessions = make(map[string]sessionClient)
	s.mu.Unlock()
	for _, client := range clients { _ = client.Close() }
	return scanner.Err()
}

func main() {
	if err := run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "REDX engine CLI:", err)
		os.Exit(1)
	}
}
