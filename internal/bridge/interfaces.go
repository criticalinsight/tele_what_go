package bridge

import (
	"context"
	"io"
	"tele_what_go/internal/whatsapp"

	"github.com/gotd/td/tg"
)

// Downloader abstracts the capability of fetching remote media.
type Downloader interface {
	Download(ctx context.Context, loc tg.InputFileLocationClass, w io.Writer) error
}

// EventEmitter abstracts the capability of logging and broadcasting events.
type EventEmitter interface {
	Log(format string, args ...interface{})
	Emit(typ string, payload interface{})
}

// MessengerRegistry abstracts the management and retrieval of communication clients.
type MessengerRegistry interface {
	GetClient(alias string) (*whatsapp.Client, bool)
}

// VideoProcessor abstracts platform-compliant video transformation.
type VideoProcessor interface {
	SplitVideo(ctx context.Context, path string) ([]string, error)
}

// NameResolver abstracts the look-up of human-readable entity names.
type NameResolver interface {
	Resolve(id int64) string
}
