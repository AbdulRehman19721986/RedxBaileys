// Package sdk exposes the REDX Go-first WhatsApp engine as a small native Go API.
package sdk

import (
	"context"

	"github.com/AbdulRehman19721986/RedxBaileys/universal/engine"
)

// Event is an engine event delivered to the callback supplied to NewClient.
type Event = engine.Event

// EventHandler receives ordered events from a session.
type EventHandler func(Event)

// Options configures a persistent WhatsApp session.
type Options struct {
	DatabasePath string
}

// Message types are aliases to the native engine request structures.
type MediaKind = engine.MediaKind

const (
	MediaImage = engine.MediaImage
	MediaVideo = engine.MediaVideo
	MediaDocument = engine.MediaDocument
	MediaAudio = engine.MediaAudio
)
type MediaOptions = engine.MediaOptions
type Button = engine.Button
type ButtonOptions = engine.ButtonOptions
type PollOptions = engine.PollOptions
type LocationOptions = engine.LocationOptions
type Contact = engine.Contact

// Status describes the current session connection and login state.
type Status = engine.Status

// Client is a native Go handle to one REDX WhatsApp session.
type Client struct {
	core *engine.Client
}

// NewClient opens or creates a persistent session. The callback is invoked on
// the engine's dedicated event worker, never on the protocol reader callback.
func NewClient(ctx context.Context, options Options, onEvent EventHandler) (*Client, error) {
	core, err := engine.NewClient(ctx, options.DatabasePath, engine.EventHandler(onEvent))
	if err != nil {
		return nil, err
	}
	return &Client{core: core}, nil
}

func (c *Client) Connect() error { return c.core.Connect() }

func (c *Client) KeepAlive() error { return c.core.KeepAlive() }

func (c *Client) PairPhone(ctx context.Context, phone string) (string, error) {
	return c.core.PairPhone(ctx, phone)
}

func (c *Client) SendText(ctx context.Context, jid, text string) (string, error) {
	return c.core.SendText(ctx, jid, text)
}

func (c *Client) SendMedia(ctx context.Context, jid string, options engine.MediaOptions) (string, error) {
	return c.core.SendMedia(ctx, jid, options)
}

func (c *Client) SendButton(ctx context.Context, jid string, options engine.ButtonOptions) (string, error) {
	return c.core.SendButton(ctx, jid, options)
}

func (c *Client) SendPoll(ctx context.Context, jid string, options engine.PollOptions) (string, error) {
	return c.core.SendPoll(ctx, jid, options)
}

func (c *Client) SendLocation(ctx context.Context, jid string, options engine.LocationOptions) (string, error) {
	return c.core.SendLocation(ctx, jid, options)
}

func (c *Client) SendContact(ctx context.Context, jid string, contacts []engine.Contact) (string, error) {
	return c.core.SendContact(ctx, jid, contacts)
}

func (c *Client) Status() Status { return c.core.Status() }

func (c *Client) Disconnect() { c.core.Disconnect() }

func (c *Client) Close() error { return c.core.Close() }
