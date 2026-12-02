package engine

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	waE2E "go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"
)

type MediaKind string
const (
	MediaImage MediaKind = "image"
	MediaVideo MediaKind = "video"
	MediaDocument MediaKind = "document"
	MediaAudio MediaKind = "audio"
)

type MediaOptions struct {
	Kind MediaKind
	Data []byte
	Path string
	MIMEType string
	FileName string
	Caption string
	PTT bool
	Seconds uint32
}

type Button struct { ID string; Text string }
type ButtonOptions struct { Title, Body, Footer string; Buttons []Button }

type PollOptions struct { Question string; Options []string; SelectableOptions int }

type LocationOptions struct {
	Latitude, Longitude float64
	Name, Address, URL, Comment string
	Live bool
	AccuracyMeters uint32
	SpeedMetersPerSecond float32
}

type Contact struct { DisplayName, Phone, Organization, Email string }

func (c *Client) sendMessage(ctx context.Context, jid string, message *waE2E.Message) (string, error) {
	client, err := c.protocolClient()
	if err != nil { return "", err }
	recipient, err := types.ParseJID(jid)
	if err != nil { return "", fmt.Errorf("invalid recipient JID: %w", err) }
	response, err := client.SendMessage(ctx, recipient, message)
	if err != nil { return "", err }
	return string(response.ID), nil
}

func (c *Client) protocolClient() (*whatsmeow.Client, error) {
	c.mu.RLock(); defer c.mu.RUnlock()
	if c.closed || c.client == nil { return nil, errors.New("REDX engine client is closed") }
	if !c.client.IsLoggedIn() { return nil, errors.New("WhatsApp session is not logged in") }
	return c.client, nil
}

// SendMedia encrypts and uploads bytes using whatsmeow's native media pipeline,
// then sends the resulting protobuf message. Path is optional when Data is set.
func (c *Client) SendMedia(ctx context.Context, jid string, opts MediaOptions) (string, error) {
	client, err := c.protocolClient(); if err != nil { return "", err }
	if len(opts.Data) == 0 && strings.TrimSpace(opts.Path) == "" {
		return "", errors.New("media Data or Path is required")
	}
	var mediaType whatsmeow.MediaType
	switch opts.Kind {
	case MediaImage: mediaType = whatsmeow.MediaImage
	case MediaVideo: mediaType = whatsmeow.MediaVideo
	case MediaDocument: mediaType = whatsmeow.MediaDocument
	case MediaAudio: mediaType = whatsmeow.MediaAudio
	default: return "", fmt.Errorf("unsupported media kind %q", opts.Kind)
	}
	var upload whatsmeow.UploadResponse
	if len(opts.Data) > 0 {
		upload, err = client.Upload(ctx, opts.Data, mediaType)
	} else {
		var file *os.File
		file, err = os.Open(filepath.Clean(opts.Path))
		if err == nil {
			upload, err = client.UploadReader(ctx, file, nil, mediaType)
			_ = file.Close()
		}
	}
	if err != nil { return "", fmt.Errorf("upload media: %w", err) }
	mime := opts.MIMEType
	if mime == "" { switch opts.Kind { case MediaImage: mime="image/jpeg"; case MediaVideo: mime="video/mp4"; case MediaAudio: mime="audio/mpeg"; default: mime="application/octet-stream" } }
	url, directPath := upload.URL, upload.DirectPath
	length := upload.FileLength
	var message *waE2E.Message
	switch opts.Kind {
	case MediaImage:
		message = &waE2E.Message{ImageMessage:&waE2E.ImageMessage{URL:&url, DirectPath:&directPath, MediaKey:upload.MediaKey, FileEncSHA256:upload.FileEncSHA256, FileSHA256:upload.FileSHA256, FileLength:&length, Mimetype:&mime, Caption:optionalString(opts.Caption)}}
	case MediaVideo:
		message = &waE2E.Message{VideoMessage:&waE2E.VideoMessage{URL:&url, DirectPath:&directPath, MediaKey:upload.MediaKey, FileEncSHA256:upload.FileEncSHA256, FileSHA256:upload.FileSHA256, FileLength:&length, Mimetype:&mime, Caption:optionalString(opts.Caption), StreamingSidecar:upload.StreamingSidecar}}
	case MediaAudio:
		message = &waE2E.Message{AudioMessage:&waE2E.AudioMessage{URL:&url, DirectPath:&directPath, MediaKey:upload.MediaKey, FileEncSHA256:upload.FileEncSHA256, FileSHA256:upload.FileSHA256, FileLength:&length, Mimetype:&mime, PTT:proto.Bool(opts.PTT), Seconds:proto.Uint32(opts.Seconds), StreamingSidecar:upload.StreamingSidecar}}
	case MediaDocument:
		name := opts.FileName; if name=="" && opts.Path!="" { name=filepath.Base(opts.Path) }; if name=="" { name="document" }
		message = &waE2E.Message{DocumentMessage:&waE2E.DocumentMessage{URL:&url, DirectPath:&directPath, MediaKey:upload.MediaKey, FileEncSHA256:upload.FileEncSHA256, FileSHA256:upload.FileSHA256, FileLength:&length, Mimetype:&mime, FileName:&name, Caption:optionalString(opts.Caption)}}
	}
	return c.sendMessage(ctx, jid, message)
}

func optionalString(value string) *string { if value=="" { return nil }; return proto.String(value) }

func (c *Client) SendButton(ctx context.Context, jid string, opts ButtonOptions) (string, error) {
	if strings.TrimSpace(opts.Body)=="" { return "", errors.New("button body is required") }
	if len(opts.Buttons)==0 || len(opts.Buttons)>3 { return "", errors.New("WhatsApp legacy buttons require 1 to 3 buttons") }
	buttons:=make([]*waE2E.ButtonsMessage_Button,0,len(opts.Buttons))
	seen:=map[string]bool{}
	for _, b:=range opts.Buttons {
		if strings.TrimSpace(b.ID)=="" || strings.TrimSpace(b.Text)=="" { return "", errors.New("each button requires ID and Text") }
		if seen[b.ID] { return "", fmt.Errorf("duplicate button ID %q",b.ID) }; seen[b.ID]=true
		buttons=append(buttons,&waE2E.ButtonsMessage_Button{ButtonID:proto.String(b.ID), ButtonText:&waE2E.ButtonsMessage_Button_ButtonText{DisplayText:proto.String(b.Text)}, Type:waE2E.ButtonsMessage_Button_RESPONSE.Enum()})
	}
	msg:=&waE2E.Message{ButtonsMessage:&waE2E.ButtonsMessage{ContentText:proto.String(opts.Body), FooterText:optionalString(opts.Footer), Header: &waE2E.ButtonsMessage_Text{Text:opts.Title}, HeaderType:waE2E.ButtonsMessage_TEXT.Enum(), Buttons:buttons}}
	return c.sendMessage(ctx,jid,msg)
}

func (c *Client) SendPoll(ctx context.Context, jid string, opts PollOptions) (string,error) {
	if strings.TrimSpace(opts.Question)=="" { return "",errors.New("poll question is required") }
	if len(opts.Options)<2 || len(opts.Options)>12 { return "",errors.New("poll requires 2 to 12 options") }
	count:=opts.SelectableOptions; if count==0 { count=1 }; if count<1 || count>len(opts.Options) { return "",errors.New("selectableOptions must be between 1 and option count") }
	seen:=map[string]bool{}; choices:=make([]*waE2E.PollCreationMessage_Option,0,len(opts.Options))
	for _, option:=range opts.Options { option=strings.TrimSpace(option); if option=="" || seen[option] { return "",errors.New("poll options must be non-empty and unique") }; seen[option]=true; hash:=sha256.Sum256([]byte(option)); choices=append(choices,&waE2E.PollCreationMessage_Option{OptionName:proto.String(option),OptionHash:proto.String(hex.EncodeToString(hash[:]))}) }
	key:=make([]byte,32); if _,err:=rand.Read(key); err!=nil{return "",err}
	msg:=&waE2E.Message{PollCreationMessage:&waE2E.PollCreationMessage{EncKey:key,Name:proto.String(opts.Question),Options:choices,SelectableOptionsCount:proto.Uint32(uint32(count)),PollContentType:waE2E.PollContentType_TEXT.Enum(),PollType:waE2E.PollType_POLL.Enum()}}
	return c.sendMessage(ctx,jid,msg)
}

func (c *Client) SendLocation(ctx context.Context,jid string,opts LocationOptions)(string,error){
	if opts.Latitude < -90 || opts.Latitude > 90 || opts.Longitude < -180 || opts.Longitude > 180 { return "",errors.New("invalid latitude or longitude") }
	var msg *waE2E.Message
	if opts.Live {
		msg = &waE2E.Message{LiveLocationMessage:&waE2E.LiveLocationMessage{DegreesLatitude:proto.Float64(opts.Latitude),DegreesLongitude:proto.Float64(opts.Longitude),AccuracyInMeters:proto.Uint32(opts.AccuracyMeters),SpeedInMps:proto.Float32(opts.SpeedMetersPerSecond),Caption:optionalString(opts.Comment),SequenceNumber:proto.Int64(0),TimeOffset:proto.Uint32(0)}}
	} else {
		msg = &waE2E.Message{LocationMessage:&waE2E.LocationMessage{DegreesLatitude:proto.Float64(opts.Latitude),DegreesLongitude:proto.Float64(opts.Longitude),Name:optionalString(opts.Name),Address:optionalString(opts.Address),URL:optionalString(opts.URL),Comment:optionalString(opts.Comment),AccuracyInMeters:proto.Uint32(opts.AccuracyMeters),SpeedInMps:proto.Float32(opts.SpeedMetersPerSecond)}}
	}
	return c.sendMessage(ctx,jid,msg)
}

func (c *Client) SendContact(ctx context.Context,jid string,contacts []Contact)(string,error){
	if len(contacts)==0 { return "",errors.New("at least one contact is required") }
	build:=func(contact Contact)(*waE2E.ContactMessage,error){
		name:=strings.TrimSpace(contact.DisplayName); phone:=strings.TrimSpace(contact.Phone)
		if name=="" || phone=="" { return nil,errors.New("each contact requires DisplayName and Phone") }
		var card strings.Builder
		card.WriteString("BEGIN:VCARD\nVERSION:3.0\n"); card.WriteString("FN:"+escapeVCard(name)+"\n")
		card.WriteString("TEL;TYPE=CELL:"+escapeVCard(phone)+"\n")
		if contact.Organization!="" { card.WriteString("ORG:"+escapeVCard(contact.Organization)+"\n") }
		if contact.Email!="" { card.WriteString("EMAIL:"+escapeVCard(contact.Email)+"\n") }
		card.WriteString("END:VCARD")
		return &waE2E.ContactMessage{DisplayName:proto.String(name),Vcard:proto.String(card.String())},nil
	}
	if len(contacts)==1 { one,err:=build(contacts[0]); if err!=nil{return "",err}; return c.sendMessage(ctx,jid,&waE2E.Message{ContactMessage:one}) }
	array:=make([]*waE2E.ContactMessage,0,len(contacts))
	for _, contact:=range contacts { one,err:=build(contact); if err!=nil{return "",err}; array=append(array,one) }
	return c.sendMessage(ctx,jid,&waE2E.Message{ContactsArrayMessage:&waE2E.ContactsArrayMessage{DisplayName:proto.String(fmt.Sprintf("%d contacts",len(array))),Contacts:array}})
}
func escapeVCard(s string) string { s=strings.ReplaceAll(s,"\\","\\\\"); s=strings.ReplaceAll(s,";","\\;"); s=strings.ReplaceAll(s,",","\\,"); s=strings.ReplaceAll(s,"\n","\\n"); return strings.ReplaceAll(s,":","\\:") }
