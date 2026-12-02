package engine

import (
	"context"
	"os"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	waE2E "go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/encoding/protojson"
)

type GroupCreateOptions struct {
	Name string `json:"name"`
	Participants []string `json:"participants"`
	Announcement bool `json:"announcement"`
	Locked bool `json:"locked"`
	Ephemeral bool `json:"ephemeral"`
	DisappearingTimer uint32 `json:"disappearingTimer"`
	JoinApprovalRequired bool `json:"joinApprovalRequired"`
}

func (c *Client) GetGroupInfo(ctx context.Context, jid string) (any, error) {
	client, err := c.protocolClient(); if err != nil { return nil, err }
	group, err := types.ParseJID(jid); if err != nil { return nil, err }
	return client.GetGroupInfo(ctx, group)
}

func (c *Client) GetJoinedGroups(ctx context.Context) (any, error) {
	client, err := c.protocolClient(); if err != nil { return nil, err }
	return client.GetJoinedGroups(ctx)
}

func (c *Client) CreateGroup(ctx context.Context, opts GroupCreateOptions) (any, error) {
	client, err := c.protocolClient(); if err != nil { return nil, err }
	participants := make([]types.JID, 0, len(opts.Participants))
	for _, raw := range opts.Participants { jid, parseErr := types.ParseJID(raw); if parseErr != nil { return nil, fmt.Errorf("invalid participant %q: %w", raw, parseErr) }; participants = append(participants, jid) }
	return client.CreateGroup(ctx, whatsmeow.ReqCreateGroup{Name: opts.Name, Participants: participants, GroupAnnounce: types.GroupAnnounce{IsAnnounce: opts.Announcement}, GroupLocked: types.GroupLocked{IsLocked: opts.Locked}, GroupEphemeral: types.GroupEphemeral{IsEphemeral: opts.Ephemeral, DisappearingTimer: opts.DisappearingTimer}, GroupMembershipApprovalMode: types.GroupMembershipApprovalMode{IsJoinApprovalRequired: opts.JoinApprovalRequired}})
}

func (c *Client) LeaveGroup(ctx context.Context, jid string) error {
	client, err := c.protocolClient(); if err != nil { return err }
	group, err := types.ParseJID(jid); if err != nil { return err }
	return client.LeaveGroup(ctx, group)
}

func (c *Client) UpdateGroupParticipants(ctx context.Context, jid string, participants []string, action whatsmeow.ParticipantChange) (any, error) {
	client, err := c.protocolClient(); if err != nil { return nil, err }
	group, err := types.ParseJID(jid); if err != nil { return nil, err }
	members := make([]types.JID, 0, len(participants))
	for _, raw := range participants { member, parseErr := types.ParseJID(raw); if parseErr != nil { return nil, fmt.Errorf("invalid participant %q: %w", raw, parseErr) }; members = append(members, member) }
	switch action { case whatsmeow.ParticipantChangeAdd, whatsmeow.ParticipantChangeRemove, whatsmeow.ParticipantChangePromote, whatsmeow.ParticipantChangeDemote: default: return nil, fmt.Errorf("unsupported participant action %q", action) }
	return client.UpdateGroupParticipants(ctx, group, members, action)
}

func (c *Client) SetGroupName(ctx context.Context, jid, name string) error {
	client, err := c.protocolClient(); if err != nil { return err }
	group, err := types.ParseJID(jid); if err != nil { return err }
	return client.SetGroupName(ctx, group, name)
}

func (c *Client) SetGroupTopic(ctx context.Context, jid, topic string) error {
	client, err := c.protocolClient(); if err != nil { return err }
	group, err := types.ParseJID(jid); if err != nil { return err }
	return client.SetGroupTopic(ctx, group, "", "", topic)
}

func (c *Client) SendPresence(ctx context.Context, state string) error {
	client, err := c.protocolClient(); if err != nil { return err }
	switch types.Presence(state) { case types.PresenceAvailable, types.PresenceUnavailable: return client.SendPresence(ctx, types.Presence(state)); default: return fmt.Errorf("presence state must be available or unavailable") }
}

func (c *Client) SubscribePresence(ctx context.Context, jid string) error {
	client, err := c.protocolClient(); if err != nil { return err }
	user, err := types.ParseJID(jid); if err != nil { return err }
	return client.SubscribePresence(ctx, user)
}

func (c *Client) SendChatPresence(ctx context.Context, jid, state, media string) error {
	client, err := c.protocolClient(); if err != nil { return err }
	chat, err := types.ParseJID(jid); if err != nil { return err }
	chatState := types.ChatPresence(state)
	chatMedia := types.ChatPresenceMedia(media)
	if chatState != types.ChatPresenceComposing && chatState != types.ChatPresencePaused { return errors.New("chat presence state must be composing or paused") }
	return client.SendChatPresence(ctx, chat, chatState, chatMedia)
}

func (c *Client) MarkRead(ctx context.Context, ids []string, chat, sender string, timestamp int64, receiptType string) error {
	client, err := c.protocolClient(); if err != nil { return err }
	chatJID, err := types.ParseJID(chat); if err != nil { return err }
	var senderJID types.JID
	if sender != "" { senderJID, err = types.ParseJID(sender); if err != nil { return err } }
	messageIDs := make([]types.MessageID, len(ids)); for i, id := range ids { messageIDs[i] = types.MessageID(id) }
	when := time.Now(); if timestamp > 0 { when = time.Unix(timestamp, 0) }
	if receiptType == "" { receiptType = string(types.ReceiptTypeRead) }
	switch types.ReceiptType(receiptType) { case types.ReceiptTypeRead, types.ReceiptTypePlayed: default: return fmt.Errorf("unsupported receipt type %q", receiptType) }
	return client.MarkRead(ctx, messageIDs, when, chatJID, senderJID, types.ReceiptType(receiptType))
}

func (c *Client) DownloadMessage(ctx context.Context, encoded json.RawMessage) (string, error) {
	client, err := c.protocolClient(); if err != nil { return "", err }
	message := &waE2E.Message{}
	if err = protojson.Unmarshal(encoded, message); err != nil { return "", fmt.Errorf("decode message protobuf: %w", err) }
	data, err := client.DownloadAny(ctx, message); if err != nil { return "", err }
	file, err := os.CreateTemp("", "redx-media-download-*")
	if err != nil { return "", fmt.Errorf("create media download temp file: %w", err) }
	path := file.Name()
	if _, err = file.Write(data); err != nil { _ = file.Close(); _ = os.Remove(path); return "", fmt.Errorf("write downloaded media: %w", err) }
	if err = file.Close(); err != nil { _ = os.Remove(path); return "", fmt.Errorf("close downloaded media: %w", err) }
	return path, nil
}
