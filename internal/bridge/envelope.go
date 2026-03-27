package bridge

import (
	"github.com/gotd/td/tg"
)

// MessageEnvelope is a value-based data structure representing a message in flight.
// It is "Simple" because it is a plain data structure that doesn't braid with SDK types.
type MessageEnvelope struct {
	Raw         *tg.Message `json:"-"` // Store original for fallback
	SourceID    string      `json:"source_id"`
	SourceName  string      `json:"source_name"`
	Text        string      `json:"text"`
	
	// Media properties
	MediaBuf      []byte   `json:"-"`
	MediaMime     string   `json:"media_mime"`
	MediaType     string   `json:"media_type"`
	MediaFileName string   `json:"media_file_name"`
	VideoChunks   []string `json:"video_chunks,omitempty"`
	
	// Transformation History
	AIModel    string                 `json:"ai_model,omitempty"`
	IsFiltered bool                   `json:"is_filtered"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
}

func NewEnvelope(msg *tg.Message, sourceID, name string) *MessageEnvelope {
	return &MessageEnvelope{
		Raw:        msg,
		SourceID:   sourceID,
		SourceName: name,
		Text:       msg.Message,
		Metadata:   make(map[string]interface{}),
	}
}
