package config

import (
	"encoding/json"
	"os"
	"sync"
	"tele_what_go/internal/safety"
)

type Route struct {
	SourceType      string `json:"source_type"` // "telegram" | "whatsapp"
	TargetType      string `json:"target_type"` // "telegram" | "whatsapp"
	SourceID        string `json:"source_id"`   // Numeric ID for TG, JID for WA
	TargetJID       string `json:"target_jid"`
	RewriteStyle    string `json:"rewrite_style"`    // "casual", "official", "none"
	Weight          int    `json:"weight"`           // Relative weight for load balancing
	TranslationLang string `json:"translation_lang"` // e.g. "English", "Spanish" or ""
	EnableFiltering bool   `json:"enable_filtering"` // AI-based spam/ad filtering
	CustomPrompt    string `json:"custom_prompt"`    // Global AI prompt fallback
	TextPrompt      string `json:"text_prompt"`      // Prompt specifically for text posts
	ImagePrompt     string `json:"image_prompt"`     // Prompt specifically for images
	VideoPrompt     string `json:"video_prompt"`     // Prompt specifically for videos
	MirrorImage     bool   `json:"mirror_image"`
	VoiceSynthesis  bool   `json:"voice_synthesis"`
	AccountAlias    string `json:"account_alias"`
	DelaySeconds    int    `json:"delay_seconds"`
	SpecificModel   string `json:"specific_model"` // Override global model
}

type WAAccount struct {
	Alias  string `json:"alias"`
	DBFile string `json:"db_file"`
}

type Config struct {
	Enabled      bool                `json:"enabled"`
	Routes       []Route             `json:"routes"`
	Accounts     []WAAccount         `json:"accounts"`
	GeminiAPIKey string              `json:"gemini_api_key"`
	AIEnabled    bool                `json:"ai_enabled"`
	AIModel      string              `json:"ai_model"`
	Safety       safety.SafetyConfig `json:"safety"`
	mu           sync.RWMutex
}

var (
	defaultConfig = Config{
		Enabled: true,
		Routes: []Route{
			{SourceID: "13364403406", TargetJID: "status@broadcast", RewriteStyle: "casual"},
		},
		AIModel: "gemini-1.5-flash",
		Safety: safety.SafetyConfig{
			MaxStatusPerDay:   40,
			MinStatusInterval: 60 * 1e9, // 60s in ns
			DMBurst:           5,
			DMRefillRate:      5 * 1e9, // 5s in ns
			GroupMaxPerMin:    10,
			MaxMediaMBPerHour: 50 * 1024 * 1024,
			EmergencyCoolDown: 30 * 60 * 1e9, // 30m in ns
			StatusSleepStart:  1,
			StatusSleepEnd:    7,
		},
	}
	configPath = "config.json"
)

func Load() (*Config, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			return &defaultConfig, nil
		}
		return nil, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (c *Config) Save() error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(configPath, data, 0644)
}

func (c *Config) Update(enabled bool, routes []Route, apiKey, model string, aiEnabled bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.Enabled = enabled
	c.Routes = routes
	if apiKey != "" {
		c.GeminiAPIKey = apiKey
	}
	if model != "" {
		c.AIModel = model
	}
	c.AIEnabled = aiEnabled
}

func (c *Config) UpdateSafety(s safety.SafetyConfig) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Safety = s
}

func (c *Config) Get() (bool, []Route) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	// Return a copy to prevent concurrent mutation of the underlying array
	routesCopy := make([]Route, len(c.Routes))
	copy(routesCopy, c.Routes)
	return c.Enabled, routesCopy
}

func (c *Config) GetMulti() (bool, []Route, []WAAccount) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	routesCopy := make([]Route, len(c.Routes))
	copy(routesCopy, c.Routes)
	accsCopy := make([]WAAccount, len(c.Accounts))
	copy(accsCopy, c.Accounts)
	return c.Enabled, routesCopy, accsCopy
}

func (c *Config) GetAI() (bool, string, string) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.AIEnabled, c.GeminiAPIKey, c.AIModel
}

func (c *Config) GetSafety() safety.SafetyConfig {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.Safety
}
