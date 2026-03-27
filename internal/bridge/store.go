package bridge

import (
	"context"
	"tele_what_go/internal/config"
	"tele_what_go/internal/db"
)

// RuleStore abstracts the persistence and retrieval of forwarding rules.
// It decouples the Bridge logic from the underlying SQLite schema.
type RuleStore struct {
	Bridge *Bridge
	DB     *db.Database
	Path   string
}

func (s *RuleStore) Start(ctx context.Context) error {
	database, err := db.Connect(s.Path)
	if err != nil {
		return err
	}
	s.DB = database
	s.Bridge.DB = database // For backward compatibility temporarily
	return nil
}

func (s *RuleStore) Stop() {
	if s.DB != nil {
		_ = s.DB.Close()
	}
}

func (s *RuleStore) LoadRules() ([]config.Route, error) {
	dbRoutes, err := s.DB.GetRoutes()
	if err != nil {
		return nil, err
	}
	var routes []config.Route
	for _, r := range dbRoutes {
		routes = append(routes, config.Route{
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
	return routes, nil
}

func (s *RuleStore) SaveRules(routes []config.Route) error {
	var ruleMaps []map[string]interface{}
	for _, r := range routes {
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
	return s.DB.SaveRoutes(ruleMaps)
}
