package bridge

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"tele_what_go/internal/ai"
	"tele_what_go/internal/config"
	"tele_what_go/internal/safety"
	"tele_what_go/internal/whatsapp"

	"github.com/gotd/td/tg"
	"go.mau.fi/whatsmeow"
	waProto "go.mau.fi/whatsmeow/binary/proto"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"
)

func (b *Bridge) setupUIHandlers() {
	b.UI.OnEvent = func(typ string, payload string) {
		switch typ {
		case "manual_post":
			b.logInfo("UI: Manual Status Post: %s", payload)
			b.mu.RLock()
			_, routes := b.Cfg.Get()
			target := "status@broadcast"
			if len(routes) > 0 {
				target = routes[0].TargetJID
			}
			b.mu.RUnlock()

			// Resolve Client (Pick first for manual post)
			var waClient *whatsapp.Client
			b.mu.RLock()
			for _, client := range b.WAMap {
				waClient = client
				break
			}
			b.mu.RUnlock()

			if waClient == nil {
				b.logInfo("Manual Send Failed: No active WA client")
				return
			}

			targetJID, _ := types.ParseJID(target)

			// 1. Safety Enforce for Manual Post
			action := safety.ActionDM
			if target == "status@broadcast" {
				action = safety.ActionStatus
			}
			if err := b.Safety.Enforce(string(action), 0); err != nil {
				b.logInfo("Manual Send Blocked by Safety: %v", err)
				b.UI.Broadcast("log", fmt.Sprintf("Safety Block: %v", err))
				return
			}

			resp, err := waClient.WA.SendMessage(context.Background(), targetJID, &waProto.Message{
				Conversation: proto.String(payload),
			})

			// 2. Track Error
			if err != nil {
				b.Safety.TrackError(500) // Generic error for now
				b.logInfo("Manual Send Failed: %v", err)
				b.UI.Broadcast("log", fmt.Sprintf("Manual Send Failed: %v", err))
			} else {
				b.Safety.TrackError(200) // Success resets error count
				b.logInfo("Manual Send Success: ID %s", resp.ID)
				b.UI.Broadcast("log", "Manual Send Success")
			}

		case "retry_last_msg":
			b.logInfo("UI triggered Retry Last Message...")
			b.mu.RLock()
			last := b.lastMsg
			b.mu.RUnlock()
			if last != nil {
				go b.processRoute(last.msg, config.Route{TargetJID: "status@broadcast"}, last.rawText, last.mediaBuf, last.mimetype, last.fwdType, last.fileName, last.videoChunks)
			} else {
				b.logInfo("No last message to retry.")
			}

		case "get_config":
			b.mu.RLock()
			enabled, routes := b.Cfg.Get()
			aiEnabled, aiKey, aiModel := b.Cfg.GetAI()
			safetyCfg := b.Cfg.GetSafety()
			b.mu.RUnlock()
			b.UI.Broadcast("config", map[string]interface{}{
				"enabled":        enabled,
				"routes":         routes,
				"ai_enabled":     aiEnabled,
				"gemini_api_key": aiKey,
				"ai_model":       aiModel,
				"safety":         safetyCfg,
			})

		case "get_safety_stats":
			b.UI.Broadcast("safety_stats", b.Safety.GetStats())

		case "get_fwd_history":
			if b.DB != nil {
				items, err := b.DB.GetHistory(20)
				if err == nil {
					b.UI.Broadcast("fwd_history", items)
				}
			}

		case "search_fwd_history":
			if b.DB != nil {
				items, err := b.DB.SearchHistory(payload)
				if err == nil {
					b.UI.Broadcast("fwd_history", items) // Reuse same event
				}
			}

		case "manual_config":
			var update struct {
				Enabled   bool           `json:"enabled"`
				Routes    []config.Route `json:"routes"`
				APIKey    string         `json:"gemini_api_key"`
				Model     string         `json:"ai_model"`
				AIEnabled bool           `json:"ai_enabled"`
			}
			if err := json.Unmarshal([]byte(payload), &update); err == nil {
				b.mu.Lock()
				b.Cfg.Update(update.Enabled, update.Routes, update.APIKey, update.Model, update.AIEnabled)
				b.Cfg.Save()

				// Persist routes to DB
				if b.DB != nil {
					var ruleMaps []map[string]interface{}
					for _, r := range update.Routes {
						ruleMaps = append(ruleMaps, map[string]interface{}{
							"source_type":      r.SourceType,
							"target_type":      r.TargetType,
							"source_id":        r.SourceID,
							"target_jid":       r.TargetJID,
							"rewrite_style":    r.RewriteStyle,
							"weight":           r.Weight,
							"translation_lang": r.TranslationLang,
							"enable_filtering": r.EnableFiltering,
							"custom_prompt":    r.CustomPrompt,
							"text_prompt":      r.TextPrompt,
							"image_prompt":     r.ImagePrompt,
							"video_prompt":     r.VideoPrompt,
							"mirror_image":     r.MirrorImage,
							"voice_synthesis":  r.VoiceSynthesis,
							"account_alias":    r.AccountAlias,
							"delay_seconds":    r.DelaySeconds,
							"specific_model":   r.SpecificModel,
						})
					}
					if err := b.DB.SaveRoutes(ruleMaps); err == nil {
						b.logInfo("Bridge: Configuration and Forwarding Rules persisted to DB.")
					} else {
						b.logInfo("Bridge: Failed to persist rules to DB: %v", err)
					}
				}

				// Re-init AI if model/key changed
				if update.AIEnabled && update.APIKey != "" {
					b.AI = ai.New(update.APIKey, update.Model)
				} else {
					b.AI = nil
				}
				b.mu.Unlock()

				b.logInfo("Config updated.")
				b.UI.Broadcast("config", map[string]interface{}{
					"enabled":        update.Enabled,
					"routes":         update.Routes,
					"ai_enabled":     update.AIEnabled,
					"gemini_api_key": update.APIKey,
					"ai_model":       update.Model,
					"safety":         b.Cfg.GetSafety(),
				})
			}

		case "get_tg_dialogs":
			dialogs, err := b.TG.GetDialogs(context.Background())
			if err != nil {
				b.logInfo("TG Discovery Error: %v", err)
				return
			}
			b.UI.Broadcast("tg_dialogs", dialogs)

		case "get_wa_chats":
			allChats := make(map[string][]whatsapp.Chat)
			for alias, client := range b.WAMap {
				chats, err := client.GetChats()
				if err == nil {
					allChats[alias] = chats
				}
			}
			b.UI.Broadcast("wa_chats", allChats)

		case "update_safety":
			var newSafety safety.SafetyConfig
			if err := json.Unmarshal([]byte(payload), &newSafety); err == nil {
				b.mu.Lock()
				b.Safety.UpdateConfig(newSafety)
				b.Cfg.UpdateSafety(newSafety)
				b.Cfg.Save()
				b.mu.Unlock()
				b.logInfo("Safety configuration updated.")
				b.UI.Broadcast("safety_stats", b.Safety.GetStats())
			}

		case "test_sandbox":
			var req struct {
				Instruction string `json:"instruction"`
				Input       string `json:"input"`
			}
			if err := json.Unmarshal([]byte(payload), &req); err == nil {
				b.mu.RLock()
				aiClient := b.AI
				b.mu.RUnlock()

				if aiClient != nil {
					ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
					res, model, err := aiClient.OptimizeCaption(ctx, req.Instruction+" Content: "+req.Input)
					cancel()
					if err == nil {
						b.UI.Broadcast("sandbox_result", fmt.Sprintf("[%s] %s", model, res))
					} else {
						b.UI.Broadcast("sandbox_result", "Error: "+err.Error())
					}
				} else {
					b.UI.Broadcast("sandbox_result", "AI Client not initialized (check API Key)")
				}
			}

		case "wa_pair_request":
			var req struct {
				Alias string `json:"alias"`
				Phone string `json:"phone"`
			}
			if err := json.Unmarshal([]byte(payload), &req); err == nil {
				if client, ok := b.WAMap[req.Alias]; ok {
					code, err := client.PairPhone(req.Phone)
					if err != nil {
						b.logInfo("WA [%s] Pair Error: %v", req.Alias, err)
						b.UI.Broadcast("wa_error", map[string]string{"alias": req.Alias, "error": err.Error()})
					} else {
						b.UI.Broadcast("wa_pair_code", map[string]string{"alias": req.Alias, "code": code})
					}
				}
			}

		case "wa_reset":
			if client, ok := b.WAMap[payload]; ok {
				client.Disconnect()
				b.logInfo("WA [%s] Disconnected.", payload)
			}

		case "tg_phone":
			b.tgPhoneChan <- payload
		case "tg_code":
			b.tgCodeChan <- payload
		case "tg_pass":
			b.tgPassChan <- payload
		}
	}
}

func (b *Bridge) onWhatsAppEvent(alias string, evt interface{}) {
	switch v := evt.(type) {
	case *events.Message:
		b.onWhatsAppMessage(alias, v)
	default:
		b.UI.Broadcast("wa_event", map[string]interface{}{
			"alias": alias,
			"type":  fmt.Sprintf("%T", v),
		})
	}
}

func (b *Bridge) resolveChannelName(id int64) string {
	if name, ok := b.channelNames.Load(id); ok {
		return name.(string)
	}
	return fmt.Sprintf("Channel %d", id)
}

func (b *Bridge) addFwdItem(typ, snippet string) {
	if b.DB != nil {
		_ = b.DB.AddHistory(typ, snippet)
	}

	item := map[string]interface{}{
		"type":      typ,
		"timestamp": time.Now().Format("15:04:05"),
		"snippet":   snippet,
	}
	b.UI.Broadcast("fwd_item", item)
}

func (b *Bridge) onWhatsAppMessage(alias string, evt *events.Message) {
	if evt.Info.IsFromMe {
		return
	}

	b.mu.RLock()
	enabled, routes := b.Cfg.Get()
	b.mu.RUnlock()

	if !enabled {
		return
	}

	sourceJID := evt.Info.Chat.String()
	senderName := evt.Info.PushName
	if senderName == "" {
		senderName = sourceJID
	}

	// Find matching routes
	b.mu.RLock()
	var matchedRoutes []config.Route
	for _, r := range routes {
		if r.SourceType == "whatsapp" && r.SourceID == sourceJID {
			matchedRoutes = append(matchedRoutes, r)
		}
	}
	b.mu.RUnlock()

	if len(matchedRoutes) == 0 {
		return
	}

	rawText := ""
	if evt.Message.GetConversation() != "" {
		rawText = evt.Message.GetConversation()
	} else if evt.Message.GetExtendedTextMessage() != nil {
		rawText = evt.Message.GetExtendedTextMessage().GetText()
	} else if evt.Message.GetImageMessage() != nil {
		rawText = evt.Message.GetImageMessage().GetCaption()
	} else if evt.Message.GetVideoMessage() != nil {
		rawText = evt.Message.GetVideoMessage().GetCaption()
	}

	var selectedRoute config.Route
	if len(matchedRoutes) == 1 {
		selectedRoute = matchedRoutes[0]
	} else {
		totalWeight := 0
		for _, r := range matchedRoutes {
			w := r.Weight
			if w <= 0 {
				w = 1
			}
			totalWeight += w
		}
		r := rand.Intn(totalWeight)
		currWeight := 0
		for _, route := range matchedRoutes {
			w := route.Weight
			if w <= 0 {
				w = 1
			}
			currWeight += w
			if r < currWeight {
				selectedRoute = route
				break
			}
		}
	}

	b.logInfo("Incoming WA [%s]: %s (Source: %s, Selected: %s)", senderName, rawText, sourceJID, selectedRoute.TargetJID)
	b.UI.Broadcast("stat_msg", nil)

	_ = b.processRoute(nil, selectedRoute, rawText, nil, "", "Text", "", nil)
}

func (b *Bridge) sendToTelegram(ctx context.Context, target string, text string, mediaBuf []byte, mimetype, fwdType string) error {
	var targetID int64
	fmt.Sscanf(target, "%d", &targetID)

	if targetID == 0 {
		return fmt.Errorf("invalid telegram target ID: %s", target)
	}

	if len(mediaBuf) > 0 {
		text = "[Media Forwarded] " + text
	}

	return b.TG.SendMessage(ctx, targetID, text)
}

func (b *Bridge) onTelegramMessage(msg *tg.Message) {
	if msg == nil {
		return
	}

	b.mu.RLock()
	enabled, routes := b.Cfg.Get()
	b.mu.RUnlock()

	if !enabled {
		return
	}

	var channelID int64
	if p, ok := msg.PeerID.(*tg.PeerChannel); ok {
		channelID = p.ChannelID
	} else if p, ok := msg.PeerID.(*tg.PeerUser); ok {
		if msg.Message != "" && msg.Message[0] == '/' {
			b.handleAdminCommand(p.UserID, msg.Message)
			return
		}
	}

	chName := b.resolveChannelName(channelID)

	b.mu.RLock()
	var matchedRoutes []config.Route
	sidStr := fmt.Sprintf("%d", channelID)
	for _, r := range routes {
		if r.SourceType == "telegram" && r.SourceID == sidStr {
			matchedRoutes = append(matchedRoutes, r)
		}
	}
	b.mu.RUnlock()

	if len(matchedRoutes) == 0 {
		return
	}

	var selectedRoute config.Route
	if len(matchedRoutes) == 1 {
		selectedRoute = matchedRoutes[0]
	} else {
		totalWeight := 0
		for _, r := range matchedRoutes {
			if r.Weight <= 0 {
				totalWeight += 1
			} else {
				totalWeight += r.Weight
			}
		}

		r := rand.Intn(totalWeight)
		currWeight := 0
		for _, route := range matchedRoutes {
			w := route.Weight
			if w <= 0 {
				w = 1
			}
			currWeight += w
			if r < currWeight {
				selectedRoute = route
				break
			}
		}
	}

	rawText := msg.Message
	b.logInfo("Incoming [%s]: %s (Source: %d, Balancer Picked: %s)", chName, rawText, channelID, selectedRoute.TargetJID)
	b.UI.Broadcast("stat_msg", nil)

	var mediaBuf []byte
	var mediaMimetype string
	var mediaType string
	var mediaFileName string
	var videoChunks []string

	if photoMedia, ok := msg.Media.(*tg.MessageMediaPhoto); ok {
		if photo, ok := photoMedia.Photo.(*tg.Photo); ok {
			var largest *tg.PhotoSize
			for _, size := range photo.Sizes {
				if s, ok := size.(*tg.PhotoSize); ok {
					if largest == nil || s.W > largest.W {
						largest = s
					}
				}
			}
			if largest != nil {
				loc := &tg.InputPhotoFileLocation{
					ID:            photo.ID,
					AccessHash:    photo.AccessHash,
					FileReference: photo.FileReference,
					ThumbSize:     largest.Type,
				}
				buf := new(bytes.Buffer)
				if err := b.TG.Download(context.Background(), loc, buf); err == nil {
					mediaBuf = buf.Bytes()
					mediaMimetype = "image/jpeg"
					mediaType = "Photo"

					fName := fmt.Sprintf("tg_%d.jpg", time.Now().UnixNano())
					tempPath := filepath.Join("tmp", fName)
					_ = os.MkdirAll("tmp", 0755)
					_ = os.WriteFile(tempPath, mediaBuf, 0644)
					b.UI.Broadcast("new_media", "/media/"+fName)
				}
			}
		}
	} else if docMedia, ok := msg.Media.(*tg.MessageMediaDocument); ok {
		if doc, ok := docMedia.Document.(*tg.Document); ok {
			isVid := false
			mime := doc.MimeType
			if strings.HasPrefix(mime, "video/") || mime == "image/gif" {
				isVid = true
			}

			if isVid {
				loc := &tg.InputDocumentFileLocation{
					ID:            doc.ID,
					AccessHash:    doc.AccessHash,
					FileReference: doc.FileReference,
				}
				buf := new(bytes.Buffer)
				if err := b.TG.Download(context.Background(), loc, buf); err == nil {
					mediaBuf = buf.Bytes()
					mediaMimetype = mime
					mediaType = "Video"

					ext := ".mp4"
					if mime == "image/gif" {
						ext = ".gif"
					}
					fName := fmt.Sprintf("vid_%d%s", time.Now().UnixNano(), ext)
					tempPath := filepath.Join("tmp", fName)
					_ = os.MkdirAll("tmp", 0755)
					_ = os.WriteFile(tempPath, mediaBuf, 0644)
					b.UI.Broadcast("new_media", "/media/"+fName)

					if mime != "image/gif" {
						videoChunks, _ = b.splitVideo(tempPath)
					} else {
						videoChunks = []string{tempPath}
					}
				}
			} else if strings.HasPrefix(mime, "audio/") {
				loc := &tg.InputDocumentFileLocation{
					ID:            doc.ID,
					AccessHash:    doc.AccessHash,
					FileReference: doc.FileReference,
				}
				buf := new(bytes.Buffer)
				if err := b.TG.Download(context.Background(), loc, buf); err == nil {
					mediaBuf = buf.Bytes()
					mediaMimetype = mime
					mediaType = "Audio"

					fName := fmt.Sprintf("aud_%d.ogg", time.Now().UnixNano())
					tempPath := filepath.Join("tmp", fName)
					_ = os.MkdirAll("tmp", 0755)
					_ = os.WriteFile(tempPath, mediaBuf, 0644)
					b.UI.Broadcast("new_media", "/media/"+fName)
				}
			} else {
				loc := &tg.InputDocumentFileLocation{
					ID:            doc.ID,
					AccessHash:    doc.AccessHash,
					FileReference: doc.FileReference,
				}
				buf := new(bytes.Buffer)
				if err := b.TG.Download(context.Background(), loc, buf); err == nil {
					mediaBuf = buf.Bytes()
					mediaMimetype = mime
					mediaType = "Document"

					for _, attr := range doc.Attributes {
						if fn, ok := attr.(*tg.DocumentAttributeFilename); ok {
							mediaFileName = fn.FileName
							break
						}
					}
					if mediaFileName == "" {
						mediaFileName = fmt.Sprintf("doc_%d", time.Now().UnixNano())
					}

					tempPath := filepath.Join("tmp", mediaFileName)
					_ = os.MkdirAll("tmp", 0755)
					_ = os.WriteFile(tempPath, mediaBuf, 0644)
					b.UI.Broadcast("new_media", "/media/"+mediaFileName)
				}
			}
		}
	}

	err := b.processRoute(msg, selectedRoute, rawText, mediaBuf, mediaMimetype, mediaType, mediaFileName, videoChunks)

	b.mu.Lock()
	b.lastMsg = &msgState{
		msg:         msg,
		rawText:     rawText,
		mediaBuf:    mediaBuf,
		mimetype:    mediaMimetype,
		fwdType:     mediaType,
		fileName:    mediaFileName,
		videoChunks: videoChunks,
	}
	b.mu.Unlock()

	if err != nil {
		b.logInfo("Selected Route failed: %v. Initiating Failover...", err)
		for _, altRoute := range matchedRoutes {
			if altRoute.TargetJID == selectedRoute.TargetJID {
				continue
			}
			b.logInfo("Trying Failover Target: %s", altRoute.TargetJID)
			if ferr := b.processRoute(msg, altRoute, rawText, mediaBuf, mediaMimetype, mediaType, mediaFileName, videoChunks); ferr == nil {
				b.logInfo("Failover successful to %s", altRoute.TargetJID)
				break
			}
		}
	}
}

func (b *Bridge) processRoute(msg *tg.Message, route config.Route, rawText string, mediaBuf []byte, mimetype, fwdType, fileName string, videoChunks []string) error {
	processedText := rawText

	b.mu.RLock()
	aiClient := b.AI
	b.mu.RUnlock()

	if aiClient != nil {
		aiCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		var promptInstructions []string
		mediaSpecificPrompt := ""
		switch fwdType {
		case "Video":
			mediaSpecificPrompt = route.VideoPrompt
		case "Audio":
			mediaSpecificPrompt = route.VideoPrompt
		case "Photo":
			mediaSpecificPrompt = route.ImagePrompt
		default:
			mediaSpecificPrompt = route.TextPrompt
		}

		if mediaSpecificPrompt != "" {
			promptInstructions = []string{mediaSpecificPrompt}
		} else if route.CustomPrompt != "" {
			promptInstructions = []string{route.CustomPrompt}
		} else {
			if route.EnableFiltering {
				promptInstructions = append(promptInstructions, "If this post contains spam, advertisements, or is irrelevant to a general audience, return the exact word 'FILTER_MESSAGE'.")
			}
			if route.TranslationLang != "" {
				promptInstructions = append(promptInstructions, fmt.Sprintf("Translate the content to %s.", route.TranslationLang))
			}
			if route.RewriteStyle != "" && route.RewriteStyle != "none" {
				promptInstructions = append(promptInstructions, fmt.Sprintf("Rewrite in a %s style for Status/Messaging.", route.RewriteStyle))
			}
		}

		if len(promptInstructions) > 0 {
			instruction := strings.Join(promptInstructions, " ")
			var smart string
			var model string
			var err error

			modelHint := route.SpecificModel
			if modelHint != "" {
				instruction = "USE_MODEL:" + modelHint + " " + instruction
			}

			if (fwdType == "Video" || fwdType == "Audio") && len(mediaBuf) > 0 {
				smart, model, err = aiClient.TranscribeMedia(aiCtx, mediaBuf, mimetype, instruction)
			} else {
				smart, model, err = aiClient.OptimizeCaption(aiCtx, instruction+" Content: "+rawText)
			}

			if err == nil {
				b.logInfo("[%s] AI Transformation successful using model: %s", route.SourceID, model)
				if strings.Contains(smart, "FILTER_MESSAGE") {
					b.logInfo("[%s] AI Filtered message as spam/ad.", route.SourceID)
					return nil
				}
				processedText = smart
			} else {
				b.logInfo("AI Intelligence Error [%s]: %v", route.SourceID, err)
			}
		}
	}

	if len(mediaBuf) == 0 && strings.Contains(processedText, "http") {
		linkSummary, linkImg, linkMime := b.summarizeLinks(context.Background(), processedText)
		if linkSummary != "" {
			processedText += linkSummary
		}
		if linkImg != nil {
			mediaBuf = linkImg
			mimetype = linkMime
			fwdType = "Photo"
			fileName = "link_preview.jpg"
		}
	}

	if route.DelaySeconds > 0 {
		b.logInfo("[%s] Message scheduled: Delaying for %d seconds...", route.SourceID, route.DelaySeconds)
		time.Sleep(time.Duration(route.DelaySeconds) * time.Second)
	}

	if len(mediaBuf) == 0 {
		if route.MirrorImage {
			img, mime, err := b.mirrorWithImage(context.Background(), processedText)
			if err == nil {
				mediaBuf = img
				mimetype = mime
				fwdType = "Photo (Mirror)"
				fileName = "ai_mirror.jpg"
			}
		} else if route.VoiceSynthesis {
			audio, mime, err := b.synthesizeSpeech(context.Background(), processedText)
			if err == nil {
				mediaBuf = audio
				mimetype = mime
				fwdType = "Audio (Voice)"
				fileName = "voice_note.ogg"
			}
		}
	}

	if route.TargetType == "telegram" {
		err := b.sendToTelegram(context.Background(), route.TargetJID, processedText, mediaBuf, mimetype, fwdType)
		if err == nil {
			b.addFwdItem(fwdType, processedText)
		}
		return err
	}

	action := safety.ActionDM
	if route.TargetJID == "status@broadcast" {
		action = safety.ActionStatus
	} else if strings.HasSuffix(route.TargetJID, "@g.us") {
		action = safety.ActionGroup
	}

	if err := b.Safety.Enforce(string(action), int64(len(mediaBuf))); err != nil {
		b.logInfo("[%s] Safety Block: %v", route.SourceID, err)
		return err
	}

	alias := route.AccountAlias
	if alias == "" {
		alias = "default"
	}
	var waClient *whatsapp.Client
	b.mu.RLock()
	waClient, ok := b.WAMap[alias]
	if !ok {
		for _, v := range b.WAMap {
			waClient = v
			break
		}
	}
	b.mu.RUnlock()

	if waClient == nil {
		return fmt.Errorf("no WA client available")
	}

	targetJID, _ := types.ParseJID(route.TargetJID)
	var waMsg *waProto.Message
	finalFwdType := fwdType
	if finalFwdType == "" {
		finalFwdType = "Text"
	}

	if len(mediaBuf) > 0 {
		if err := b.Safety.Enforce(string(safety.ActionMedia), int64(len(mediaBuf))); err == nil {
			if fwdType == "Video" {
				chunks := videoChunks
				if len(chunks) == 0 {
					chunks = []string{filepath.Join("tmp", fmt.Sprintf("vid_%d.mp4", time.Now().UnixNano()))}
					_ = os.WriteFile(chunks[0], mediaBuf, 0644)
				}

				for i, chunkPath := range chunks {
					chunkBuf, _ := os.ReadFile(chunkPath)
					uploaded, err := waClient.WA.Upload(context.Background(), chunkBuf, whatsmeow.MediaVideo)
					if err != nil {
						continue
					}
					caption := processedText
					if len(chunks) > 1 {
						caption = fmt.Sprintf("%s (Part %d/%d)", processedText, i+1, len(chunks))
					}
					waMsg = &waProto.Message{
						VideoMessage: &waProto.VideoMessage{
							Caption:       proto.String(caption),
							Mimetype:      proto.String(mimetype),
							URL:           proto.String(uploaded.URL),
							DirectPath:    proto.String(uploaded.DirectPath),
							MediaKey:      uploaded.MediaKey,
							FileEncSHA256: uploaded.FileEncSHA256,
							FileSHA256:    uploaded.FileSHA256,
							FileLength:    proto.Uint64(uint64(len(chunkBuf))),
						},
					}
					resp, err := waClient.WA.SendMessage(context.Background(), targetJID, waMsg)
					if err != nil {
						b.Safety.TrackError(500)
					} else {
						b.Safety.TrackError(200)
						_ = resp // Avoid unused warning
					}
				}
				b.addFwdItem("Video", processedText)
				return nil
			} else if fwdType == "Audio" || fwdType == "Audio (Voice)" {
				uploaded, err := waClient.WA.Upload(context.Background(), mediaBuf, whatsmeow.MediaAudio)
				if err == nil {
					waMsg = &waProto.Message{
						AudioMessage: &waProto.AudioMessage{
							URL:           proto.String(uploaded.URL),
							DirectPath:    proto.String(uploaded.DirectPath),
							MediaKey:      uploaded.MediaKey,
							Mimetype:      proto.String(mimetype),
							FileEncSHA256: uploaded.FileEncSHA256,
							FileSHA256:    uploaded.FileSHA256,
							FileLength:    proto.Uint64(uint64(len(mediaBuf))),
							PTT:           proto.Bool(true),
						},
					}
					if processedText != "" && processedText != rawText {
						resp, err := waClient.WA.SendMessage(context.Background(), targetJID, &waProto.Message{
							Conversation: proto.String("🎤 Transcription: " + processedText),
						})
						if err != nil {
							b.Safety.TrackError(500)
						} else {
							b.Safety.TrackError(200)
							_ = resp
						}
					}
				}
			} else if fwdType == "Document" {
				uploaded, err := waClient.WA.Upload(context.Background(), mediaBuf, whatsmeow.MediaDocument)
				if err == nil {
					waMsg = &waProto.Message{
						DocumentMessage: &waProto.DocumentMessage{
							Caption:       proto.String(processedText),
							URL:           proto.String(uploaded.URL),
							DirectPath:    proto.String(uploaded.DirectPath),
							MediaKey:      uploaded.MediaKey,
							Mimetype:      proto.String(mimetype),
							FileEncSHA256: uploaded.FileEncSHA256,
							FileSHA256:    uploaded.FileSHA256,
							FileLength:    proto.Uint64(uint64(len(mediaBuf))),
							FileName:      proto.String(fileName),
						},
					}
				}
			} else {
				// Default to Photo
				uploaded, err := waClient.WA.Upload(context.Background(), mediaBuf, whatsmeow.MediaImage)
				if err == nil {
					waMsg = &waProto.Message{
						ImageMessage: &waProto.ImageMessage{
							Caption:       proto.String(processedText),
							URL:           proto.String(uploaded.URL),
							DirectPath:    proto.String(uploaded.DirectPath),
							MediaKey:      uploaded.MediaKey,
							Mimetype:      proto.String(mimetype),
							FileEncSHA256: uploaded.FileEncSHA256,
							FileSHA256:    uploaded.FileSHA256,
							FileLength:    proto.Uint64(uint64(len(mediaBuf))),
						},
					}
				}
			}
		}
	} else if processedText != "" {
		waMsg = &waProto.Message{Conversation: proto.String(processedText)}
	}

	if waMsg != nil {
		resp, err := waClient.WA.SendMessage(context.Background(), targetJID, waMsg)
		if err == nil {
			b.Safety.TrackError(200)
			b.logInfo("Forwarded to %s: %s (ID: %s)", route.TargetJID, finalFwdType, resp.ID)
			b.addFwdItem(finalFwdType, processedText)
			return nil
		}
		b.Safety.TrackError(500)
		return err
	}
	return fmt.Errorf("empty message")
}

func (b *Bridge) mirrorWithImage(ctx context.Context, text string) ([]byte, string, error) {
	b.mu.RLock()
	aiClient := b.AI
	b.mu.RUnlock()
	if aiClient == nil {
		return nil, "", fmt.Errorf("AI not enabled")
	}

	prompt, _, err := aiClient.GenerateImagePrompt(ctx, text)
	if err != nil {
		return nil, "", err
	}

	encodedPrompt := url.QueryEscape(prompt)
	imgUrl := fmt.Sprintf("https://pollinations.ai/p/%s?width=1024&height=1024&seed=%d&model=flux", encodedPrompt, time.Now().Unix())

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(imgUrl)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, "", fmt.Errorf("image service returned %d", resp.StatusCode)
	}

	buf, err := io.ReadAll(resp.Body)
	return buf, "image/jpeg", err
}

func (b *Bridge) synthesizeSpeech(ctx context.Context, text string) ([]byte, string, error) {
	return nil, "", fmt.Errorf("TTS service not configured")
}

func (b *Bridge) handleAdminCommand(userID int64, cmd string) {
	b.logInfo("Admin Command from %d: %s", userID, cmd)
	ctx := context.Background()

	reply := ""
	switch cmd {
	case "/stats":
		stats := b.Safety.GetStats()
		reply = fmt.Sprintf("📊 *Bridge Stats*\n- Status Today: %v/%v\n- DM Tokens: %v\n- Media Hour: %v MB\n- Cooldown: %v\n- Sleep: %v",
			stats["status_today"], stats["status_limit"], stats["dm_tokens"], stats["media_mb_hour"], stats["cooldown"], stats["sleep_mode"])
	case "/pause":
		b.mu.Lock()
		_, routes := b.Cfg.Get()
		aiE, aiK, aiM := b.Cfg.GetAI()
		b.Cfg.Update(false, routes, aiK, aiM, aiE)
		b.Cfg.Save()
		b.mu.Unlock()
		reply = "⏸️ Forwarding paused."
	case "/resume":
		b.mu.Lock()
		_, routes := b.Cfg.Get()
		aiE, aiK, aiM := b.Cfg.GetAI()
		b.Cfg.Update(true, routes, aiK, aiM, aiE)
		b.Cfg.Save()
		b.mu.Unlock()
		reply = "▶️ Forwarding resumed."
	case "/restart_wa":
		for alias, client := range b.WAMap {
			client.Disconnect()
			client.Connect()
			b.logInfo("🔄 WhatsApp [%s] Reconnected.", alias)
		}
		reply = "🔄 All WhatsApp accounts reconnected."
	case "/logs":
		b.mu.RLock()
		snapshot := b.logs
		b.mu.RUnlock()
		if len(snapshot) > 15 {
			snapshot = snapshot[len(snapshot)-15:]
		}
		reply = "📋 *System Logs (Last 15 lines)*\n\n" + strings.Join(snapshot, "\n")
	default:
		reply = "❓ Unknown command. Try /stats, /pause, /resume, /restart_wa"
	}

	if reply != "" {
		_ = b.TG.SendMessage(ctx, userID, reply)
	}
}
