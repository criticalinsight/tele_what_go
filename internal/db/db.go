package db

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

type HistoryItem struct {
	ID        int64  `json:"id"`
	Type      string `json:"type"`
	Timestamp string `json:"timestamp"`
	Snippet   string `json:"snippet"`
}

type Database struct {
	conn *sql.DB
}

func Connect(path string) (*Database, error) {
	// Enable WAL mode and Busy Timeout for concurrency
	dsn := "file:" + path + "?_pragma=foreign_keys(1)&_busy_timeout=5000&_journal_mode=WAL"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}

	// Create tables
	queries := []string{
		`CREATE TABLE IF NOT EXISTS forwarding_history (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			type TEXT,
			timestamp DATETIME DEFAULT CURRENT_TIMESTAMP,
			snippet TEXT
		);`,
		`CREATE TABLE IF NOT EXISTS forward_rules (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			source_type TEXT,
			target_type TEXT,
			source_id TEXT,
			target_jid TEXT,
			rewrite_style TEXT,
			weight INTEGER,
			translation_lang TEXT,
			enable_filtering INTEGER,
			custom_prompt TEXT,
			text_prompt TEXT,
			image_prompt TEXT,
			video_prompt TEXT,
			mirror_image INTEGER,
			voice_synthesis INTEGER,
			account_alias TEXT,
			delay_seconds INTEGER,
			specific_model TEXT
		);`,
	}
	for _, q := range queries {
		if _, err := db.Exec(q); err != nil {
			return nil, err
		}
	}

	return &Database{conn: db}, nil
}

func (d *Database) Close() error {
	if d.conn != nil {
		return d.conn.Close()
	}
	return nil
}

func (d *Database) GetRoutes() ([]map[string]interface{}, error) {
	rows, err := d.conn.Query(`SELECT 
		source_type, target_type, source_id, target_jid, rewrite_style, weight, 
		translation_lang, enable_filtering, custom_prompt, text_prompt, 
		image_prompt, video_prompt, mirror_image, voice_synthesis, 
		account_alias, delay_seconds, specific_model 
	FROM forward_rules`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var routes []map[string]interface{}
	for rows.Next() {
		var r struct {
			SourceType      string
			TargetType      string
			SourceID        string
			TargetJID       string
			RewriteStyle    string
			Weight          int
			TranslationLang string
			EnableFiltering int
			CustomPrompt    string
			TextPrompt      string
			ImagePrompt     string
			VideoPrompt     string
			MirrorImage     int
			VoiceSynthesis  int
			AccountAlias    string
			DelaySeconds    int
			SpecificModel   string
		}
		if err := rows.Scan(
			&r.SourceType, &r.TargetType, &r.SourceID, &r.TargetJID, &r.RewriteStyle, &r.Weight,
			&r.TranslationLang, &r.EnableFiltering, &r.CustomPrompt, &r.TextPrompt,
			&r.ImagePrompt, &r.VideoPrompt, &r.MirrorImage, &r.VoiceSynthesis,
			&r.AccountAlias, &r.DelaySeconds, &r.SpecificModel,
		); err != nil {
			return nil, err
		}
		routes = append(routes, map[string]interface{}{
			"source_type":      r.SourceType,
			"target_type":      r.TargetType,
			"source_id":        r.SourceID,
			"target_jid":       r.TargetJID,
			"rewrite_style":    r.RewriteStyle,
			"weight":           r.Weight,
			"translation_lang": r.TranslationLang,
			"enable_filtering": r.EnableFiltering == 1,
			"custom_prompt":    r.CustomPrompt,
			"text_prompt":      r.TextPrompt,
			"image_prompt":     r.ImagePrompt,
			"video_prompt":     r.VideoPrompt,
			"mirror_image":     r.MirrorImage == 1,
			"voice_synthesis":  r.VoiceSynthesis == 1,
			"account_alias":    r.AccountAlias,
			"delay_seconds":    r.DelaySeconds,
			"specific_model":   r.SpecificModel,
		})
	}
	return routes, nil
}

func (d *Database) SaveRoutes(routes []map[string]interface{}) error {
	tx, err := d.conn.Begin()
	if err != nil {
		return err
	}
	if _, err := tx.Exec("DELETE FROM forward_rules"); err != nil {
		tx.Rollback()
		return err
	}

	for _, r := range routes {
		toInt := func(b interface{}) int {
			if v, ok := b.(bool); ok && v {
				return 1
			}
			return 0
		}

		query := `INSERT INTO forward_rules (
			source_type, target_type, source_id, target_jid, rewrite_style, weight, 
			translation_lang, enable_filtering, custom_prompt, text_prompt, 
			image_prompt, video_prompt, mirror_image, voice_synthesis, 
			account_alias, delay_seconds, specific_model
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

		if _, err := tx.Exec(query,
			r["source_type"], r["target_type"], r["source_id"], r["target_jid"], r["rewrite_style"], r["weight"],
			r["translation_lang"], toInt(r["enable_filtering"]), r["custom_prompt"], r["text_prompt"],
			r["image_prompt"], r["video_prompt"], toInt(r["mirror_image"]), toInt(r["voice_synthesis"]),
			r["account_alias"], r["delay_seconds"], r["specific_model"],
		); err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

func (d *Database) AddHistory(typ, snippet string) error {
	query := `INSERT INTO forwarding_history (type, snippet) VALUES (?, ?)`
	_, err := d.conn.Exec(query, typ, snippet)
	return err
}

func (d *Database) GetHistory(limit int) ([]HistoryItem, error) {
	query := `SELECT id, type, strftime('%H:%M:%S', timestamp), snippet FROM forwarding_history ORDER BY id DESC LIMIT ?`
	rows, err := d.conn.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []HistoryItem
	for rows.Next() {
		var item HistoryItem
		if err := rows.Scan(&item.ID, &item.Type, &item.Timestamp, &item.Snippet); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (d *Database) SearchHistory(q string) ([]HistoryItem, error) {
	query := `SELECT id, type, strftime('%H:%M:%S', timestamp), snippet FROM forwarding_history WHERE snippet LIKE ? ORDER BY id DESC LIMIT 50`
	rows, err := d.conn.Query(query, "%"+q+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []HistoryItem
	for rows.Next() {
		var item HistoryItem
		if err := rows.Scan(&item.ID, &item.Type, &item.Timestamp, &item.Snippet); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

// ClearWhatsAppSession drops all tables starting with whatsmeow_ to reset the session state.
func (d *Database) ClearWhatsAppSession() error {
	rows, err := d.conn.Query("SELECT name FROM sqlite_master WHERE type='table' AND name LIKE 'whatsmeow_%'")
	if err != nil {
		return err
	}
	defer rows.Close()

	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return err
		}
		tables = append(tables, name)
	}

	for _, table := range tables {
		if _, err := d.conn.Exec("DROP TABLE " + table); err != nil {
			return err
		}
	}
	return nil
}
