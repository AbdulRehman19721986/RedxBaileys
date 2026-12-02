package engine

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
	"sync"

	waE2E "go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
	"go.mau.fi/whatsmeow/proto/waCompanionReg"
	"go.mau.fi/whatsmeow/proto/waWa6"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	_ "github.com/mattn/go-sqlite3"
)

const eventQueueCapacity = 64

type Event struct {
	Name string          `json:"name"`
	Data json.RawMessage `json:"data"`
}

type EventHandler func(Event)

type Client struct {
	mu        sync.RWMutex
	container *sqlstore.Container
	client    *whatsmeow.Client
	handlerID uint32
	onEvent   EventHandler
	eventQueue chan Event
	eventDone  chan struct{}
	workerDone chan struct{}
	eventMu sync.Mutex
	eventStopping bool
	eventWG sync.WaitGroup
	qrReady chan struct{}
	qrReadyOnce sync.Once
	reconnectSignal chan struct{}
	reconnectStop chan struct{}
	reconnectWG sync.WaitGroup
	autoReconnect bool
	closed bool
}

type Status struct {
	Connected bool   `json:"connected"`
	LoggedIn  bool   `json:"loggedIn"`
	JID       string `json:"jid,omitempty"`
	LID       string `json:"lid,omitempty"`
}

func NewClient(ctx context.Context, databasePath string, onEvent EventHandler) (*Client, error) {
	if strings.TrimSpace(databasePath) == "" {
		return nil, errors.New("databasePath is required")
	}
	configureREDXCompanionProfile()

	absolutePath, err := filepath.Abs(databasePath)
	if err != nil {
		return nil, fmt.Errorf("resolve session database path: %w", err)
	}
	if err = os.MkdirAll(filepath.Dir(absolutePath), 0o700); err != nil {
		return nil, fmt.Errorf("create session directory: %w", err)
	}

	dsn := "file:" + filepath.ToSlash(absolutePath) + "?_foreign_keys=on&_journal_mode=WAL&_busy_timeout=5000"
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, fmt.Errorf("open WhatsApp session database: %w", err)
	}
	// Each REDX session owns one SQLite file. A single bounded connection avoids
	// an unbounded database/sql pool per session and prevents needless SQLite
	// writer contention. WAL still permits concurrent readers from other tools.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	container := sqlstore.NewWithDB(db, "sqlite3", waLog.Noop)
	if err = container.Upgrade(ctx); err != nil {
		_ = container.Close()
		return nil, fmt.Errorf("upgrade WhatsApp session store: %w", err)
	}

	device, err := container.GetFirstDevice(ctx)
	if err != nil {
		_ = container.Close()
		return nil, fmt.Errorf("load WhatsApp device: %w", err)
	}

	client := whatsmeow.NewClient(device, waLog.Noop)
	client.EnableAutoReconnect = true
	result := &Client{
		container: container,
		client: client,
		onEvent: onEvent,
		eventQueue: make(chan Event, eventQueueCapacity),
		eventDone: make(chan struct{}),
		workerDone: make(chan struct{}),
		qrReady: make(chan struct{}),
	reconnectSignal: make(chan struct{}, 1),
	reconnectStop: make(chan struct{}),
	autoReconnect: true,
	}
	go result.runEventWorker()
	result.reconnectWG.Add(1)
	go result.runReconnectWorker()
	result.handlerID = client.AddEventHandler(result.handleWhatsmeowEvent)
	return result, nil
}

var redxCompanionProfileOnce sync.Once

func configureREDXCompanionProfile() {
	redxCompanionProfileOnce.Do(func() {
		// Match REDX's current Android-phone companion registration profile. WhatsApp
		// fanouts some View Once messages only to Android companions.
		store.DeviceProps.Os = proto.String("Chrome")
		store.DeviceProps.PlatformType = waCompanionReg.DeviceProps_ANDROID_PHONE.Enum()
		store.DeviceProps.Version = &waCompanionReg.DeviceProps_AppVersion{
			Primary: proto.Uint32(10), Secondary: proto.Uint32(15), Tertiary: proto.Uint32(7),
		}
		store.DeviceProps.HistorySyncConfig = &waCompanionReg.DeviceProps_HistorySyncConfig{
			StorageQuotaMb: proto.Uint32(10240),
			InlineInitialPayloadInE2EeMsg: proto.Bool(true),
			SupportCallLogHistory: proto.Bool(false),
			SupportBotUserAgentChatHistory: proto.Bool(true),
			SupportCagReactionsAndPolls: proto.Bool(true),
			SupportBizHostedMsg: proto.Bool(true),
			SupportRecentSyncChunkMessageCountTuning: proto.Bool(true),
			SupportHostedGroupMsg: proto.Bool(true),
			SupportFbidBotChatHistory: proto.Bool(true),
			SupportMessageAssociation: proto.Bool(true),
			SupportGroupHistory: proto.Bool(false),
		}

		store.BaseClientPayload.UserAgent.Platform = waWa6.ClientPayload_UserAgent_ANDROID.Enum()
		store.BaseClientPayload.UserAgent.OsVersion = proto.String("14.4.1")
		store.BaseClientPayload.UserAgent.Device = proto.String("Mac")
		store.BaseClientPayload.UserAgent.OsBuildNumber = proto.String("23E224")
		store.BaseClientPayload.UserAgent.LocaleLanguageIso6391 = proto.String("en")
		store.BaseClientPayload.UserAgent.LocaleCountryIso31661Alpha2 = proto.String("US")
		store.BaseClientPayload.WebInfo = nil
	})
}

func (c *Client) handleWhatsmeowEvent(raw any) {
	if c == nil {
		return
	}
	switch evt := raw.(type) {
	case *events.QR:
		if c.qrReady != nil {
			c.qrReadyOnce.Do(func() { close(c.qrReady) })
		}
		if len(evt.Codes) > 0 {
			c.emit("connection.update", map[string]any{"qr": evt.Codes[0]})
		}
	case *events.Connected:
		c.emit("connection.update", map[string]any{"connection": "open"})
	case *events.PairSuccess:
		c.emit("pair.success", map[string]any{
			"jid": evt.ID.String(), "lid": evt.LID.String(),
			"businessName": evt.BusinessName, "platform": evt.Platform,
		})
	case *events.PairError:
		message := "pairing failed"
		if evt.Error != nil {
			message = evt.Error.Error()
		}
		c.emit("pair.error", map[string]any{"error": message})
	case *events.Disconnected:
		c.emit("connection.update", map[string]any{"connection": "close"})
		c.mu.RLock()
		reconnect := c.autoReconnect && !c.closed && c.client != nil && c.client.IsLoggedIn()
		c.mu.RUnlock()
		if reconnect && c.reconnectSignal != nil { select { case c.reconnectSignal <- struct{}{}: default: } }
	case *events.Receipt:
		c.emit("message-receipt.update", evt)
	case *events.Presence:
		c.emit("presence.update", evt)
	case *events.ChatPresence:
		c.emit("presence.update", evt)
	case *events.GroupInfo:
		c.emit("groups.update", evt)
	case *events.JoinedGroup:
		c.emit("groups.upsert", evt)
	case *events.HistorySync:
		c.emit("messaging-history.set", evt)
	case *events.Message:
		messageJSON, err := protojson.Marshal(evt.Message)
		if err != nil {
			c.emit("engine.error", map[string]any{"error": "encode incoming message: " + err.Error()})
			return
		}
		participant := evt.Info.Sender.String()
		key := map[string]any{
			"remoteJid": evt.Info.Chat.String(),
			"fromMe": evt.Info.IsFromMe,
			"id": evt.Info.ID,
		}
		if participant != "" {
			key["participant"] = participant
		}
		payload, err := json.Marshal(map[string]any{
			"messages": []any{map[string]any{
				"key": key,
				"message": json.RawMessage(messageJSON),
				"pushName": evt.Info.PushName,
				"messageTimestamp": evt.Info.Timestamp.Unix(),
				"viewOnce": evt.IsViewOnce,
				"viewOnceV2": evt.IsViewOnceV2,
				"viewOnceV2Extension": evt.IsViewOnceV2Extension,
			}},
			"type": "notify",
		})
		if err == nil {
			c.emit("messages.upsert", json.RawMessage(payload))
		}
	}
}

// runEventWorker keeps stdout/IPC work off whatsmeow's event callback path.
	// The bounded queue preserves ordering and applies backpressure instead of
	// silently dropping messages when the consumer is slower than the protocol.
func (c *Client) runEventWorker() {
	defer close(c.workerDone)
	for {
		select {
		case evt := <-c.eventQueue:
			c.deliverEvent(evt)
		case <-c.eventDone:
			for {
				select {
				case evt := <-c.eventQueue:
					c.deliverEvent(evt)
				default:
					return
				}
			}
		}
	}
}

func (c *Client) deliverEvent(evt Event) {
	c.mu.RLock()
	handler := c.onEvent
	c.mu.RUnlock()
	if handler != nil {
		handler(evt)
	}
}

func (c *Client) emit(name string, data any) {
	payload, err := json.Marshal(data)
	if err != nil {
		return
	}
	evt := Event{Name: name, Data: payload}
	c.mu.RLock()
	handler := c.onEvent
	closed := c.closed
	queue := c.eventQueue
	c.mu.RUnlock()
	if handler == nil || closed {
		return
	}
	if queue == nil {
		// Keeps small unit fixtures and manually-constructed clients simple.
		handler(evt)
		return
	}

	// Register every producer before it can block on the bounded queue. Close()
	// first prevents new registrations, then waits for existing producers before
	// signalling the worker to drain. This prevents an enqueue racing the final
	// drain and being silently stranded after the worker exits.
	c.eventMu.Lock()
	if c.eventStopping {
		c.eventMu.Unlock()
		return
	}
	c.eventWG.Add(1)
	c.eventMu.Unlock()
	defer c.eventWG.Done()

	c.eventQueue <- evt
}


func (c *Client) runReconnectWorker() {
	defer c.reconnectWG.Done()
	for {
		select {
		case <-c.reconnectStop:
			return
		case <-c.reconnectSignal:
			for {
				timer := time.NewTimer(3 * time.Second)
				select {
				case <-timer.C:
				case <-c.reconnectStop:
					if !timer.Stop() { select { case <-timer.C: default: } }
					return
				}
				c.mu.RLock()
				client, enabled, closed := c.client, c.autoReconnect, c.closed
				c.mu.RUnlock()
				if closed || !enabled { break }
				if client == nil || !client.IsLoggedIn() { break }
				if client.IsConnected() { break }
				if err := client.Connect(); err == nil { break }
				c.emit("connection.update", map[string]any{"connection":"reconnecting","retryInMs":3000})
			}
		}
	}
}

func (c *Client) Connect() error {
	c.mu.Lock()
	c.autoReconnect = true
	c.mu.Unlock()
	c.mu.RLock()
	closed := c.closed
	client := c.client
	c.mu.RUnlock()
	if closed || client == nil {
		return errors.New("REDX engine client is closed")
	}
	client.EnableAutoReconnect = true
	return client.Connect()
}

// KeepAlive enables whatsmeow native websocket ping/pong and automatic recovery.
func (c *Client) KeepAlive() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed || c.client == nil { return errors.New("REDX engine client is closed") }
	c.autoReconnect = true
	c.client.EnableAutoReconnect = true
	return nil
}

func (c *Client) PairPhone(ctx context.Context, phone string) (string, error) {
	return c.PairPhoneWithCode(ctx, phone, "")
}

// PairPhoneWithCode requests a WhatsApp link code, using customCode when supplied.
// An empty customCode retains whatsmeow's secure random-code behavior.
func (c *Client) PairPhoneWithCode(ctx context.Context, phone, customCode string) (string, error) {
	c.mu.RLock()
	client := c.client
	closed := c.closed
	c.mu.RUnlock()
	if closed || client == nil {
		return "", errors.New("REDX engine client is closed")
	}
	if c.qrReady == nil {
		return "", errors.New("REDX pairing readiness channel is unavailable")
	}
	// whatsmeow requires the initial QR event before PairPhone: Connect() alone
	// does not guarantee that the Noise handshake and registration IQ path are ready.
	select {
	case <-c.qrReady:
	case <-ctx.Done():
		return "", fmt.Errorf("wait for WhatsApp pairing readiness: %w", ctx.Err())
	}
	code, err := client.PairPhoneWithCode(ctx, phone, customCode, true, whatsmeow.PairClientAndroid, "Chrome (Android)")
	if err != nil {
		return "", err
	}
	return strings.ReplaceAll(code, "-", ""), nil
}

func (c *Client) SendText(ctx context.Context, jid, message string) (string, error) {
	c.mu.RLock()
	client := c.client
	closed := c.closed
	c.mu.RUnlock()
	if closed || client == nil {
		return "", errors.New("REDX engine client is closed")
	}
	if strings.TrimSpace(message) == "" {
		return "", errors.New("message text is required")
	}
	recipient, err := types.ParseJID(jid)
	if err != nil {
		return "", fmt.Errorf("invalid recipient JID: %w", err)
	}
	response, err := client.SendMessage(ctx, recipient, &waE2E.Message{Conversation: proto.String(message)})
	if err != nil {
		return "", err
	}
	return string(response.ID), nil
}

func (c *Client) Status() Status {
	c.mu.RLock()
	client := c.client
	closed := c.closed
	c.mu.RUnlock()
	if closed || client == nil {
		return Status{}
	}
	status := Status{Connected: client.IsConnected(), LoggedIn: client.IsLoggedIn()}
	if client.Store != nil && client.Store.ID != nil {
		status.JID = client.Store.ID.String()
		status.LID = client.Store.LID.String()
	}
	return status
}

func (c *Client) Disconnect() {
	c.mu.Lock()
	c.autoReconnect = false
	c.mu.Unlock()
	c.mu.RLock()
	client := c.client
	closed := c.closed
	c.mu.RUnlock()
	if !closed && client != nil {
		client.EnableAutoReconnect = false
		client.Disconnect()
	}
}

func (c *Client) Close() error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil
	}
	c.closed = true
	c.autoReconnect = false
	client := c.client
	container := c.container
	handlerID := c.handlerID
	c.mu.Unlock()

	if c.reconnectStop != nil { close(c.reconnectStop) }
	if client != nil {
		client.EnableAutoReconnect = false
		client.RemoveEventHandler(handlerID)
		client.Disconnect()
	}
	c.reconnectWG.Wait()
	if c.eventDone != nil {
		c.eventMu.Lock()
		c.eventStopping = true
		c.eventMu.Unlock()
		// Keep the worker running while existing producers finish queueing.
		// Only after all producers exit do we signal it to drain and stop.
		c.eventWG.Wait()
		close(c.eventDone)
		<-c.workerDone
	}
	if container != nil {
		return container.Close()
	}
	return nil
}

func DatabasePathFromURL(raw string) (string, error) {
	parsed, err := url.Parse(raw)
	if err != nil {
		return "", err
	}
	if parsed.Scheme != "file" {
		return "", errors.New("only file database URLs are supported by this helper")
	}
	return parsed.Path, nil
}
