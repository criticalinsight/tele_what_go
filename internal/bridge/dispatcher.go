package bridge

import (
	"context"
	"fmt"
	"os"
	"strings"
	"tele_what_go/internal/config"
	"tele_what_go/internal/whatsapp"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"
)

// Dispatcher handles the final delivery of an Envelope to its destination.
// It abstracts SDK-specific delivery requirements (like media uploads).
type Dispatcher struct {
	Registry MessengerRegistry
	Bus      EventEmitter
}

func NewDispatcher(r MessengerRegistry, b EventEmitter) *Dispatcher {
	return &Dispatcher{Registry: r, Bus: b}
}

func (d *Dispatcher) Dispatch(ctx context.Context, env *MessageEnvelope, route config.Route) error {
	// 1. Safety & Policy Checks
	if env.IsFiltered {
		return nil
	}
	
	if route.DelaySeconds > 0 {
		d.Bus.Log("[%s] Postponing delivery by %ds...", route.SourceID, route.DelaySeconds)
		select {
		case <-ctx.Done(): return ctx.Err()
		case <-time.After(time.Duration(route.DelaySeconds) * time.Second):
		}
	}

	// 2. Client Selection
	alias := route.AccountAlias
	if alias == "" { alias = "default" }
	waClient, ok := d.Registry.GetClient(alias)
	if !ok { return fmt.Errorf("no client for alias %s", alias) }

	if waClient == nil { return fmt.Errorf("no WA client") }

	targetJID, _ := types.ParseJID(route.TargetJID)

	// 3. Media Upload & Message Assembly
	if len(env.MediaBuf) > 0 {
		if env.MediaType == "Video" {
			return d.dispatchVideo(ctx, waClient, targetJID, env)
		}
		
		mediaType := whatsmeow.MediaImage
		if strings.Contains(env.MediaType, "Audio") { mediaType = whatsmeow.MediaAudio } else if strings.Contains(env.MediaType, "Document") { mediaType = whatsmeow.MediaDocument }
		
		uploaded, err := waClient.WA.Upload(ctx, env.MediaBuf, mediaType)
		if err != nil { return fmt.Errorf("upload failed: %w", err) }
		
		var waMsg *waE2E.Message
		switch mediaType {
		case whatsmeow.MediaImage:
			waMsg = &waE2E.Message{ImageMessage: &waE2E.ImageMessage{
				Caption: proto.String(env.Text), Mimetype: proto.String(env.MediaMime),
				URL: proto.String(uploaded.URL), DirectPath: proto.String(uploaded.DirectPath),
				MediaKey: uploaded.MediaKey, FileEncSHA256: uploaded.FileEncSHA256, FileSHA256: uploaded.FileSHA256, FileLength: proto.Uint64(uint64(len(env.MediaBuf))),
			}}
		case whatsmeow.MediaAudio:
			waMsg = &waE2E.Message{AudioMessage: &waE2E.AudioMessage{
				Mimetype: proto.String(env.MediaMime), PTT: proto.Bool(true),
				URL: proto.String(uploaded.URL), DirectPath: proto.String(uploaded.DirectPath),
				MediaKey: uploaded.MediaKey, FileEncSHA256: uploaded.FileEncSHA256, FileSHA256: uploaded.FileSHA256, FileLength: proto.Uint64(uint64(len(env.MediaBuf))),
			}}
		case whatsmeow.MediaDocument:
			waMsg = &waE2E.Message{DocumentMessage: &waE2E.DocumentMessage{
				Title: proto.String(env.MediaFileName), FileName: proto.String(env.MediaFileName),
				Mimetype: proto.String(env.MediaMime), Caption: proto.String(env.Text),
				URL: proto.String(uploaded.URL), DirectPath: proto.String(uploaded.DirectPath),
				MediaKey: uploaded.MediaKey, FileEncSHA256: uploaded.FileEncSHA256, FileSHA256: uploaded.FileSHA256, FileLength: proto.Uint64(uint64(len(env.MediaBuf))),
			}}
		}
		_, err = waClient.WA.SendMessage(ctx, targetJID, waMsg)
		return err
	}

	// 4. Text Only
	_, err := waClient.WA.SendMessage(ctx, targetJID, &waE2E.Message{ExtendedTextMessage: &waE2E.ExtendedTextMessage{Text: proto.String(env.Text)}})
	return err
}

func (d *Dispatcher) dispatchVideo(ctx context.Context, waClient *whatsapp.Client, targetJID types.JID, env *MessageEnvelope) error {
	for i, chunkPath := range env.VideoChunks {
		buf, err := os.ReadFile(chunkPath)
		if err != nil { continue }
		uploaded, err := waClient.WA.Upload(ctx, buf, whatsmeow.MediaVideo)
		if err != nil { continue }
		
		caption := env.Text
		if len(env.VideoChunks) > 1 { caption = fmt.Sprintf("%s (Part %d/%d)", env.Text, i+1, len(env.VideoChunks)) }
		
		waMsg := &waE2E.Message{VideoMessage: &waE2E.VideoMessage{
			Caption: proto.String(caption), Mimetype: proto.String(env.MediaMime),
			URL: proto.String(uploaded.URL), DirectPath: proto.String(uploaded.DirectPath),
			MediaKey: uploaded.MediaKey, FileEncSHA256: uploaded.FileEncSHA256, FileSHA256: uploaded.FileSHA256, FileLength: proto.Uint64(uint64(len(buf))),
		}}
		_, _ = waClient.WA.SendMessage(ctx, targetJID, waMsg)
	}
	return nil
}
