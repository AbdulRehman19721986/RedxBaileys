package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	redx "github.com/AbdulRehman19721986/RedxBaileys/universal/sdk"
)

func main() {
	sessionDir := os.Getenv("REDX_SESSION_DIR")
	if sessionDir == "" { sessionDir = "./sessions" }
	client, err := redx.NewClient(context.Background(), redx.Options{
		DatabasePath: filepath.Join(sessionDir, "primary.db"),
	}, func(event redx.Event) { log.Printf("WhatsApp event: %s %s", event.Name, event.Data) })
	if err != nil { log.Fatal(err) }
	defer client.Close()

	// The SQLite session is persistent: after the first successful pairing,
	// restarting this example reuses the stored device credentials.
	if err = client.Connect(); err != nil { log.Fatal(err) }
	if err = client.KeepAlive(); err != nil { log.Fatal(err) }
	log.Printf("session status: %+v", client.Status())

	// Sending is opt-in so running the example cannot accidentally message
	// anyone. Set REDX_TEST_JID to a chat JID to exercise all send methods.
	if jid := strings.TrimSpace(os.Getenv("REDX_TEST_JID")); jid != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		send := func(label string, fn func() (string,error)) {
			id, sendErr := fn()
			if sendErr != nil { log.Printf("%s failed: %v",label,sendErr) } else { log.Printf("%s sent: %s",label,id) }
		}
		send("text",func()(string,error){ return client.SendText(ctx,jid,"REDX native Go SDK test") })
		send("button",func()(string,error){ return client.SendButton(ctx,jid,redx.ButtonOptions{Title:"REDX",Body:"Choose an option",Footer:"Native Go SDK",Buttons:[]redx.Button{{ID:"one",Text:"Option 1"},{ID:"two",Text:"Option 2"}}}) })
		send("poll",func()(string,error){ return client.SendPoll(ctx,jid,redx.PollOptions{Question:"REDX poll test",Options:[]string{"Yes","No"},SelectableOptions:1}) })
		send("location",func()(string,error){ return client.SendLocation(ctx,jid,redx.LocationOptions{Latitude:33.6844,Longitude:73.0479,Name:"Islamabad",Address:"Islamabad, Pakistan"}) })
		send("contact",func()(string,error){ return client.SendContact(ctx,jid,[]redx.Contact{{DisplayName:"REDX Test Contact",Phone:"+923001234567"}}) })
		if mediaPath:=strings.TrimSpace(os.Getenv("REDX_MEDIA_PATH")); mediaPath!="" {
			kind:=redx.MediaDocument
			if strings.HasSuffix(strings.ToLower(mediaPath),".jpg") || strings.HasSuffix(strings.ToLower(mediaPath),".png") { kind=redx.MediaImage
			} else if strings.HasSuffix(strings.ToLower(mediaPath),".mp4") { kind=redx.MediaVideo
			} else if strings.HasSuffix(strings.ToLower(mediaPath),".mp3") { kind=redx.MediaAudio }
			send("media",func()(string,error){ return client.SendMedia(ctx,jid,redx.MediaOptions{Kind:kind,Path:mediaPath,FileName:filepath.Base(mediaPath),Caption:"REDX media test"}) })
		}
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
}
