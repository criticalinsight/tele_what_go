package bridge

import (
	"context"
	"fmt"
	"io"
	"os"
	"sync"
	"time"

	"tele_what_go/internal/ai"
	"tele_what_go/internal/config"
	"tele_what_go/internal/db"
	"tele_what_go/internal/safety"
	"tele_what_go/internal/server"
	myTelegram "tele_what_go/internal/telegram"
	"tele_what_go/internal/whatsapp"

	"github.com/gotd/td/telegram"
	"github.com/gotd/td/tg"
)

type Config struct {
	TGAppID       int
	TGAppHash     string
	WADatabase    string // Legacy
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
	Config     Config
	Supervisor *Supervisor
	Store      *RuleStore
	Bus        *EventBus
	Safety     *safety.SafetyManager
	Cfg        *config.Config
	
	// Pipeline components
	Materializer *Materializer
	Transformer  *Transformer
	Dispatcher   *Dispatcher
	Router       *Router
	
	// Services
	TG    *myTelegram.Client
	WAMap map[string]*whatsapp.Client
	UI    *server.Server
	AI    *ai.Client
	DB    *db.Database // Deprecated: use Store

	auth AuthSession
	
	channelNames sync.Map
	ctx          context.Context
	cancel       context.CancelFunc
	mu           sync.RWMutex
}

type AuthSession struct {
	PhoneChan chan string
	CodeChan  chan string
	PassChan  chan string
}

func New(cfg Config) *Bridge {
	loadedCfg, _ := config.Load()
	b := &Bridge{
		Config:     cfg,
		Safety:     safety.NewEstablishedAccountConfig(),
		Cfg:        loadedCfg,
		Bus:        NewEventBus(100),
		Supervisor: NewSupervisor(),
		auth: AuthSession{
			PhoneChan: make(chan string),
			CodeChan:  make(chan string),
			PassChan:  make(chan string),
		},
	}
	
	b.Store = &RuleStore{Bridge: b, Path: "tele_what.db"}
	b.Materializer = NewMaterializer(b, b, b, b)
	b.Dispatcher = NewDispatcher(b, b)
	b.Router = &Router{}
	b.Transformer = &Transformer{}
	
	return b
}

// Interface Implementations
func (b *Bridge) Log(format string, args ...interface{}) { b.Bus.Log(format, args...) }
func (b *Bridge) Emit(typ string, payload interface{})   { b.Bus.Emit(typ, payload) }
func (b *Bridge) Resolve(id int64) string                { return b.resolveChannelName(id) }
func (b *Bridge) SplitVideo(ctx context.Context, path string) ([]string, error) { return b.splitVideo(ctx, path) }
func (b *Bridge) Download(ctx context.Context, loc tg.InputFileLocationClass, w io.Writer) error {
	if b.TG == nil { return fmt.Errorf("TG not started") }
	return b.TG.Download(ctx, loc, w)
}
func (b *Bridge) GetClient(alias string) (*whatsapp.Client, bool) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	c, ok := b.WAMap[alias]
	if !ok {
		for _, v := range b.WAMap { return v, true }
	}
	return c, ok
}

func (b *Bridge) logInfo(format string, args ...interface{}) {
	b.Bus.Log(format, args...)
}

func (b *Bridge) Start(ctx context.Context) error {
	b.ctx, b.cancel = context.WithCancel(ctx)
	
	// 1. Initial Services
	b.Supervisor.Add("Store", b.Store)
	
	b.UI = server.New()
	b.UI.Addr = ":8082"
	b.setupUIHandlers()
	b.Supervisor.Add("UI", b.UI)
	
	// 2. Start Store first to load rules
	if err := b.Store.Start(b.ctx); err != nil {
		return err
	}
	
	// Migrate legacy rules if necessary
	b.migrateLegacyRules()
	
	// Load rules into cache
	routes, _ := b.Store.LoadRules()
	b.Cfg.Update(b.Cfg.Enabled, routes, b.Cfg.GeminiAPIKey, b.Cfg.AIModel, b.Cfg.AIEnabled)

	// 3. AI Service
	aiEnabled, aiKey, _ := b.Cfg.GetAI()
	if aiEnabled && aiKey != "" {
		b.AI = ai.New(aiKey, "")
		b.Transformer.AI = b.AI
		b.Bus.Log("AI Service Enabled.")
	}

	// 4. WhatsApp Services
	b.WAMap = make(map[string]*whatsapp.Client)
	_, _, accounts := b.Cfg.GetMulti()
	if len(accounts) == 0 && b.Config.WADatabase != "" {
		accounts = []config.WAAccount{{Alias: "default", DBFile: b.Config.WADatabase}}
	}
	
	for _, acc := range accounts {
		alias := acc.Alias
		client, _ := whatsapp.NewClient(acc.DBFile, func(code string) {
			b.UI.Broadcast("qr", code)
		})
		client.LoginCallback = func() {
			b.UI.Broadcast("wa_auth_success", alias)
		}
		b.WAMap[alias] = client
		b.Supervisor.Add("WA:"+alias, client)
	}

	// 5. Telegram Service
	authCB := myTelegram.AuthCallbacks{
		GetPhone: func() string { b.UI.Broadcast("tg_prompt", "phone"); return <-b.auth.PhoneChan },
		GetCode:  func() string { b.UI.Broadcast("tg_prompt", "code"); return <-b.auth.CodeChan },
		GetPassword: func() string { b.UI.Broadcast("tg_prompt", "password"); return <-b.auth.PassChan },
	}
	b.TG = myTelegram.NewClient(b.Config.TGAppID, b.Config.TGAppHash, authCB)
	b.TG.MessageHandler = b.onTelegramMessage
	b.TG.ReadyHandler = func(ctx context.Context, client *telegram.Client) error {
		b.UI.Broadcast("tg_auth_success", "connected")
		return nil
	}
	b.Supervisor.Add("Telegram", b.TG)

	// 6. Janitor & Workers
	b.Supervisor.Add("Janitor", &Janitor{Bridge: b})
	b.Supervisor.Add("EventConsumer", &EventConsumer{Bridge: b})

	b.Safety.UpdateConfig(b.Cfg.GetSafety())
	b.Safety.Load()
	
	return b.Supervisor.Start(b.ctx)
}

func (b *Bridge) Stop() {
	b.Supervisor.Stop()
	if b.Safety != nil { b.Safety.Save() }
}

func (b *Bridge) resolveChannelName(channelID int64) string {
	if name, ok := b.channelNames.Load(channelID); ok {
		return name.(string)
	}
	return fmt.Sprintf("ID:%d", channelID)
}

func (b *Bridge) migrateLegacyRules() {
	dbRoutes, _ := b.Store.DB.GetRoutes()
	_, cfgRoutes := b.Cfg.Get()
	if len(dbRoutes) == 0 && len(cfgRoutes) > 0 {
		b.Bus.Log("Migrating rules from config.json to SQLite...")
		_ = b.Store.SaveRules(cfgRoutes)
		b.Cfg.Update(b.Cfg.Enabled, nil, b.Cfg.GeminiAPIKey, b.Cfg.AIModel, b.Cfg.AIEnabled)
		_ = b.Cfg.Save()
	}
}

// Internal Services for Supervisor
type Janitor struct { Bridge *Bridge }
func (j *Janitor) Start(ctx context.Context) error { go j.Bridge.startJanitor(ctx, 1*time.Hour, 24*time.Hour); return nil }
func (j *Janitor) Stop() {}

type EventConsumer struct { Bridge *Bridge }
func (e *EventConsumer) Start(ctx context.Context) error { go e.Bridge.consumeEvents(ctx); return nil }
func (e *EventConsumer) Stop() {}

func (b *Bridge) consumeEvents(ctx context.Context) {
	for {
		select {
		case <-ctx.Done(): return
		case evt := <-b.Bus.Events():
			if evt.Type == "log" { fmt.Printf("[%s] %v\n", evt.Timestamp, evt.Payload) }
			if b.UI != nil { b.UI.Broadcast(evt.Type, evt.Payload) }
		}
	}
}

func (b *Bridge) startJanitor(ctx context.Context, interval, maxAge time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done(): return
		case <-ticker.C:
			files, _ := os.ReadDir("tmp")
			for _, f := range files {
				info, err := f.Info()
				if err == nil && time.Since(info.ModTime()) > maxAge {
					_ = os.Remove(fmt.Sprintf("tmp/%s", f.Name()))
				}
			}
		}
	}
}

// LogoutWA handles the runtime session reset for a specific WhatsApp account.
func (b *Bridge) LogoutWA(alias string) error {
	b.mu.Lock()
	client, ok := b.WAMap[alias]
	b.mu.Unlock()

	if !ok {
		return fmt.Errorf("whatsapp client %s not found", alias)
	}

	b.logInfo("Logging out WhatsApp account: %s", alias)
	
	// 1. Disconnect current client
	client.Stop()

	// 2. Clear database tables
	if err := b.Store.DB.ClearWhatsAppSession(); err != nil {
		return fmt.Errorf("failed to clear session in DB: %w", err)
	}

	// 3. Re-create the client to ensure fresh state
	_, _, accounts := b.Cfg.GetMulti()
	var dbFile string
	for _, acc := range accounts {
		if acc.Alias == alias {
			dbFile = acc.DBFile
			break
		}
	}
	if dbFile == "" && alias == "default" {
		dbFile = b.Config.WADatabase
	}

	newClient, err := whatsapp.NewClient(dbFile, func(code string) {
		b.UI.Broadcast("qr", code)
	})
	if err != nil {
		return err
	}
	newClient.LoginCallback = func() {
		b.UI.Broadcast("wa_auth_success", alias)
	}

	b.mu.Lock()
	b.WAMap[alias] = newClient
	b.mu.Unlock()

	// 4. Start the new client (this will trigger QR scan)
	return newClient.Start(b.ctx)
}
