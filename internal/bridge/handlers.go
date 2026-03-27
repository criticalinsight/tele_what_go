package bridge

import (
	"context"
	"fmt"
	"os"

	"encoding/json"
	"tele_what_go/internal/config"
	"tele_what_go/internal/safety"
	"time"

	"github.com/gotd/td/tg"
)

func (b *Bridge) onTelegramMessage(msg *tg.Message) {
	if msg == nil { return }

	go func() {
		// 1. Identification
		b.mu.RLock()
		enabled, routes := b.Cfg.Get()
		b.mu.RUnlock()
		if !enabled { return }

		sourceID := b.Materializer.GetSourceID(msg)
		if sourceID == "" { return }

		// Handle Admin Commands (Pure identification)
		if p, ok := msg.PeerID.(*tg.PeerUser); ok {
			if msg.Message != "" && msg.Message[0] == '/' {
				b.handleAdminCommand(p.UserID, msg.Message)
				return
			}
		}

		matchedRoutes := b.Router.MatchRoutes(routes, "telegram", sourceID)
		if len(matchedRoutes) == 0 { return }
		selectedRoute := b.Router.SelectRoute(matchedRoutes)

		// 2. Materialization (Fetch Media & Normalize)
		env, tempFiles, err := b.Materializer.MaterializeTelegram(b.ctx, msg)
		if err != nil {
			b.logInfo("Materialize failed: %v", err)
			return
		}
		defer func() {
			for _, f := range tempFiles { _ = os.Remove(f) }
			for _, f := range env.VideoChunks { _ = os.Remove(f) }
		}()

		b.logInfo("Incoming [%s]: %s (Source: %s, Selected: %s)", env.SourceName, env.Text, env.SourceID, selectedRoute.TargetJID)
		b.Bus.Emit("stat_msg", nil)

		// 3. Transformation (AI, Link Prefills, Style)
		if b.Transformer != nil {
			txt, mBuf, mMime, mType, model, err := b.Transformer.TransformMessage(b.ctx, selectedRoute, env.Text, env.MediaType, env.MediaBuf, env.MediaMime)
			if err == nil {
				if txt == "FILTER_MESSAGE" {
					b.logInfo("[%s] AI Filtered message.", env.SourceID)
					return
				}
				env.Text = txt
				if len(mBuf) > 0 {
					env.MediaBuf, env.MediaMime, env.MediaType = mBuf, mMime, mType
				}
				env.AIModel = model
				if model != "none" { b.logInfo("[%s] AI Enhanced using %s", env.SourceID, model) }
			}
		}

		// 4. Dispatch (Send to Destination)
		err = b.Dispatcher.Dispatch(b.ctx, env, selectedRoute)

		// Update State (Snapshot - Phase 5 State Purity)
		snippet := env.Text
		if len(snippet) > 40 { snippet = snippet[:37] + "..." }
		b.Bus.Emit("fwd_item", map[string]interface{}{
			"type":      env.MediaType,
			"snippet":   snippet,
			"timestamp": time.Now().Format("15:04:05"),
		})
		b.Bus.Emit("stat_msg", 1) // Increment message counter

		if err != nil {
			b.logInfo("Relay failed: %v. Attempting Failover...", err)
			for _, alt := range matchedRoutes {
				if alt.TargetJID == selectedRoute.TargetJID { continue }
				if ferr := b.Dispatcher.Dispatch(b.ctx, env, alt); ferr == nil {
					b.logInfo("Failover successful to %s", alt.TargetJID)
					break
				}
			}
		}
	}()
}

func (b *Bridge) handleAdminCommand(userID int64, cmd string) {
	b.logInfo("Admin Command [%d]: %s", userID, cmd)
	reply := ""
	switch cmd {
	case "/stats":
		stats := b.Safety.GetStats()
		reply = fmt.Sprintf("📊 *Bridge Stats*\n- Today: %v/%v\n- Cooldown: %v\n- Sleep: %v", stats["status_today"], stats["status_limit"], stats["cooldown"], stats["sleep_mode"])
	case "/pause":
		b.Cfg.Update(false, nil, "", "", false)
		reply = "⏸️ Paused."
	case "/resume":
		b.Cfg.Update(true, nil, "", "", false)
		reply = "▶️ Resumed."
	case "/logout_wa":
		go func() {
			err := b.LogoutWA("default")
			if err != nil {
				_ = b.TG.SendMessage(context.Background(), userID, fmt.Sprintf("❌ Logout failed: %v", err))
			} else {
				_ = b.TG.SendMessage(context.Background(), userID, "✅ WhatsApp logged out. Please check the UI for a new QR code.")
			}
		}()
		return
	default:
		reply = "❓ Unknown command."
	}
	if reply != "" { _ = b.TG.SendMessage(context.Background(), userID, reply) }
}

func (b *Bridge) onWhatsAppEvent(alias string, evt interface{}) {
	// Future feedback handlers
}

func (b *Bridge) setupUIHandlers() {
	b.UI.OnEvent = func(typ string, payload string) {
		switch typ {
		case "get_config":
			enabled, routes := b.Cfg.Get()
			aiEnabled, aiKey, aiModel := b.Cfg.GetAI()
			safety := b.Cfg.GetSafety()
			b.UI.Broadcast("config", map[string]interface{}{
				"enabled":        enabled,
				"routes":         routes,
				"ai_enabled":     aiEnabled,
				"gemini_api_key": aiKey,
				"ai_model":       aiModel,
				"safety":         safety,
			})

		case "manual_config":
			var data struct {
				Enabled      bool           `json:"enabled"`
				Routes       []config.Route `json:"routes"`
				AIEnabled    bool           `json:"ai_enabled"`
				GeminiKey    string         `json:"gemini_api_key"`
				AIModel      string         `json:"ai_model"`
			}
			if err := json.Unmarshal([]byte(payload), &data); err == nil {
				b.mu.Lock()
				b.Cfg.Update(data.Enabled, data.Routes, data.GeminiKey, data.AIModel, data.AIEnabled)
				_ = b.Cfg.Save()
				b.mu.Unlock()
				b.logInfo("Configuration saved and applied.")
			}

		case "update_safety":
			var s safety.SafetyConfig
			if err := json.Unmarshal([]byte(payload), &s); err == nil {
				b.Cfg.UpdateSafety(s)
				b.Safety.UpdateConfig(s)
				_ = b.Cfg.Save()
				b.logInfo("Safety settings updated.")
			}

		case "wa_pair_request":
			phone := payload
			alias := "default"
			if client, ok := b.WAMap[alias]; ok {
				go func() {
					code, err := client.PairPhone(phone)
					if err != nil {
						b.UI.Broadcast("wa_error", err.Error())
					} else {
						b.UI.Broadcast("wa_pair_code", code)
					}
				}()
			}

		case "wa_logout":
			alias := payload
			if alias == "" {
				alias = "default"
			}
			go func() {
				err := b.LogoutWA(alias)
				if err != nil {
					b.UI.Broadcast("wa_error", err.Error())
				} else {
					b.logInfo("WhatsApp [%s] logged out via UI.", alias)
				}
			}()

		case "get_tg_dialogs":
			go func() {
				if b.TG != nil {
					dialogs, err := b.TG.GetDialogs(b.ctx)
					if err == nil {
						b.UI.Broadcast("tg_dialogs", dialogs)
					}
				}
			}()

		case "get_wa_chats":
			go func() {
				results := make(map[string]interface{})
				for alias, client := range b.WAMap {
					chats, _ := client.GetChats()
					results[alias] = chats
				}
				b.UI.Broadcast("wa_chats", results)
			}()

		// Telegram Auth Proxies
		case "tg_phone":
			b.auth.PhoneChan <- payload
		case "tg_code":
			b.auth.CodeChan <- payload
		case "tg_password":
			b.auth.PassChan <- payload
		}
	}
}
