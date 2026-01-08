package bridge

import (
	"context"
	"fmt"
	"sync"
	"time"

	"tele_what_go/internal/ai"
	"tele_what_go/internal/config"
	"tele_what_go/internal/db"
	"tele_what_go/internal/safety"
	"tele_what_go/internal/server"
	myTelegram "tele_what_go/internal/telegram"
	"tele_what_go/internal/whatsapp"

	"github.com/gotd/td/tg"
)

type Config struct {
	TGAppID       int
	TGAppHash     string
	WADatabase    string
	UseLastMsg    bool
	SafetyEnabled bool
}

type msgState struct {
	msg         *tg.Message
	rawText     string
	mediaBuf    []byte
	mimetype    string
	fwdType     string
	fileName    string
	videoChunks []string
}

type Bridge struct {
	Config Config

	// Components
	TG     *myTelegram.Client
	WAMap  map[string]*whatsapp.Client // Alias -> Client
	UI     *server.Server
	Safety *safety.SafetyManager
	Cfg    *config.Config
	AI     *ai.Client

	// State
	tgPhoneChan  chan string
	tgCodeChan   chan string
	tgPassChan   chan string
	channelNames sync.Map
	DB           *db.Database

	cancel context.CancelFunc
	mu     sync.RWMutex

	lastMsg *msgState
	logs    []string
}

func New(cfg Config) *Bridge {
	loadedCfg, _ := config.Load() // Ignore error, uses default if missing
	return &Bridge{
		Config:      cfg,
		Safety:      safety.NewEstablishedAccountConfig(),
		Cfg:         loadedCfg,
		tgPhoneChan: make(chan string),
		tgCodeChan:  make(chan string),
		tgPassChan:  make(chan string),
		WAMap:       make(map[string]*whatsapp.Client),
	}
}

func (b *Bridge) logInfo(format string, v ...interface{}) {
	msg := fmt.Sprintf(format, v...)
	if b.UI != nil {
		b.UI.Broadcast("log", msg)
	}
	b.mu.Lock()
	b.logs = append(b.logs, fmt.Sprintf("[%s] %s", time.Now().Format("15:04:05"), msg))
	if len(b.logs) > 50 {
		b.logs = b.logs[1:]
	}
	b.mu.Unlock()
}

func (b *Bridge) Start(ctx context.Context) error {
	ctx, b.cancel = context.WithCancel(ctx)

	// 1. Init UI Server
	b.UI = server.New()
	go b.UI.Start(":8082")
	b.setupUIHandlers()

	// 1.5 Init Database
	database, err := db.Connect("tele_what.db")
	if err != nil {
		b.logInfo("Database Error: %v", err)
	} else {
		b.DB = database
		b.logInfo("SQLite Database Connected.")

		// Rule Migration: Check if config.json has routes and DB is empty
		dbRoutes, _ := b.DB.GetRoutes()
		_, cfgRoutes := b.Cfg.Get()
		if len(dbRoutes) == 0 && len(cfgRoutes) > 0 {
			b.logInfo("Migrating %d rules from config.json to SQLite...", len(cfgRoutes))
			var ruleMaps []map[string]interface{}
			for _, r := range cfgRoutes {
				sourceID := fmt.Sprintf("%d", r.SourceID) // Convert legacy int64
				ruleMaps = append(ruleMaps, map[string]interface{}{
					"source_type":      "telegram", // Legacy were always TG
					"target_type":      "whatsapp", // Legacy were always WA
					"source_id":        sourceID,
					"target_jid":       r.TargetJID,
					"rewrite_style":    r.RewriteStyle,
					"weight":           r.Weight,
					"translation_lang": r.TranslationLang,
					"enable_filtering": r.EnableFiltering,
					"custom_prompt":    r.CustomPrompt,
					"text_prompt":      r.CustomPrompt, // Hybrid legacy
					"image_prompt":     "",
					"video_prompt":     "",
					"mirror_image":     r.MirrorImage,
					"voice_synthesis":  r.VoiceSynthesis,
					"account_alias":    r.AccountAlias,
					"delay_seconds":    r.DelaySeconds,
					"specific_model":   "",
				})
			}
			if err := b.DB.SaveRoutes(ruleMaps); err == nil {
				// Clear Cfg routes to signify migration done
				b.Cfg.Update(b.Cfg.Enabled, nil, b.Cfg.GeminiAPIKey, b.Cfg.AIModel, b.Cfg.AIEnabled)
				_ = b.Cfg.Save()
				b.logInfo("Rule migration complete.")
			}
		}

		// Update Cache
		dbRoutes, _ = b.DB.GetRoutes()
		var finalRoutes []config.Route
		for _, r := range dbRoutes {
			finalRoutes = append(finalRoutes, config.Route{
				SourceType:      r["source_type"].(string),
				TargetType:      r["target_type"].(string),
				SourceID:        r["source_id"].(string),
				TargetJID:       r["target_jid"].(string),
				RewriteStyle:    r["rewrite_style"].(string),
				Weight:          r["weight"].(int),
				TranslationLang: r["translation_lang"].(string),
				EnableFiltering: r["enable_filtering"].(bool),
				CustomPrompt:    r["custom_prompt"].(string),
				TextPrompt:      r["text_prompt"].(string),
				ImagePrompt:     r["image_prompt"].(string),
				VideoPrompt:     r["video_prompt"].(string),
				MirrorImage:     r["mirror_image"].(bool),
				VoiceSynthesis:  r["voice_synthesis"].(bool),
				AccountAlias:    r["account_alias"].(string),
				DelaySeconds:    r["delay_seconds"].(int),
				SpecificModel:   r["specific_model"].(string),
			})
		}
		b.Cfg.Update(b.Cfg.Enabled, finalRoutes, b.Cfg.GeminiAPIKey, b.Cfg.AIModel, b.Cfg.AIEnabled)
	}

	// 2. Init Config
	enabled, routes := b.Cfg.Get()
	b.logInfo("Config Ready: Enabled=%v, Active Rules=%d", enabled, len(routes))

	aiEnabled, aiKey, _ := b.Cfg.GetAI()
	if aiEnabled && aiKey != "" {
		b.AI = ai.New(aiKey, "")
		b.logInfo("AI Intelligent Model Router Enabled (Priority: Flash 3 -> Pro 2.5 -> Flash 2.5)")
	}

	// 3. Init WhatsApp Accounts
	_, _, accounts := b.Cfg.GetMulti() // Need to add GetMulti or just use Get
	if len(accounts) == 0 && b.Config.WADatabase != "" {
		// Fallback for legacy single account
		accounts = []config.WAAccount{{Alias: "default", DBFile: b.Config.WADatabase}}
	}

	for _, acc := range accounts {
		alias := acc.Alias
		client, _ := whatsapp.NewClient(acc.DBFile, func(code string) {
			b.UI.Broadcast("wa_pair_code", map[string]string{"alias": alias, "code": code})
		})

		// WA Handlers
		client.AddEventHandler(func(evt interface{}) {
			b.onWhatsAppEvent(alias, evt)
		})

		if err := client.Connect(); err != nil {
			b.logInfo("WA [%s] Connect Error: %v", alias, err)
		} else {
			b.logInfo("WhatsApp [%s] Connected.", alias)
		}
		b.WAMap[alias] = client
	}

	// 4. Init Telegram
	authCB := myTelegram.AuthCallbacks{
		GetPhone: func() string {
			b.UI.Broadcast("tg_prompt", "phone")
			return <-b.tgPhoneChan
		},
		GetCode: func() string {
			b.UI.Broadcast("tg_prompt", "code")
			return <-b.tgCodeChan
		},
		GetPassword: func() string {
			b.UI.Broadcast("tg_prompt", "password")
			return <-b.tgPassChan
		},
	}

	b.TG = myTelegram.NewClient(b.Config.TGAppID, b.Config.TGAppHash, authCB)

	// 5. Safety Persistence
	b.Safety.UpdateConfig(b.Cfg.GetSafety())
	b.Safety.Load()
	b.logInfo("Safety State & Config Loaded.")

	// Periodic Save
	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				b.Safety.Save()
			}
		}
	}()

	// 6. Start Janitor (Clean >24h old files every 1h)
	b.startJanitor(ctx, 1*time.Hour, 24*time.Hour)

	// Start Telegram
	if err := b.TG.Start(ctx, b.onTelegramMessage, nil); err != nil {
		return fmt.Errorf("telegram start error: %w", err)
	}

	return nil
}

func (b *Bridge) Stop() {
	if b.cancel != nil {
		b.cancel()
	}
	for alias, client := range b.WAMap {
		client.Disconnect()
		b.logInfo("Disconnected WA: %s", alias)
	}
	if b.Safety != nil {
		b.Safety.Save()
	}
}
