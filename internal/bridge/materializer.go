package bridge

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gotd/td/tg"
)

// Materializer handles the transformation of external SDK events into internal Envelopes.
// It encapsulates the "Effect" of downloading and the "Logic" of parsing media.
type Materializer struct {
	Downloader Downloader
	Bus        EventEmitter
	Resolver   NameResolver
	Processor  VideoProcessor
}

func NewMaterializer(d Downloader, b EventEmitter, r NameResolver, p VideoProcessor) *Materializer {
	return &Materializer{Downloader: d, Bus: b, Resolver: r, Processor: p}
}

func (m *Materializer) GetSourceID(msg *tg.Message) string {
	if p, ok := msg.PeerID.(*tg.PeerChannel); ok {
		return fmt.Sprintf("%d", p.ChannelID)
	} else if p, ok := msg.PeerID.(*tg.PeerUser); ok {
		return fmt.Sprintf("%d", p.UserID)
	}
	return ""
}

func (m *Materializer) MaterializeTelegram(ctx context.Context, msg *tg.Message) (*MessageEnvelope, []string, error) {
	sourceID := ""
	if p, ok := msg.PeerID.(*tg.PeerChannel); ok {
		sourceID = fmt.Sprintf("%d", p.ChannelID)
	} else if p, ok := msg.PeerID.(*tg.PeerUser); ok {
		sourceID = fmt.Sprintf("%d", p.UserID)
	}

	sourceName := m.Resolver.Resolve(0) 
	if sid, err := m.parseID(sourceID); err == nil {
		sourceName = m.Resolver.Resolve(sid)
	}

	env := NewEnvelope(msg, sourceID, sourceName)
	var tempFiles []string

	// 1. Photo Extraction
	if photoMedia, ok := msg.Media.(*tg.MessageMediaPhoto); ok {
		if photo, ok := photoMedia.Photo.(*tg.Photo); ok {
			if largest := getLargestSize(photo.Sizes); largest != nil {
				loc := &tg.InputPhotoFileLocation{ID: photo.ID, AccessHash: photo.AccessHash, FileReference: photo.FileReference, ThumbSize: largest.Type}
				buf := new(bytes.Buffer)
				if err := m.Downloader.Download(ctx, loc, buf); err == nil {
					env.MediaBuf, env.MediaMime, env.MediaType = buf.Bytes(), "image/jpeg", "Photo"
					temp := m.saveTempMedia(env.MediaBuf, "tg", ".jpg", &env.MediaFileName)
					tempFiles = append(tempFiles, temp...)
				}
			}
		}
	} else if docMedia, ok := msg.Media.(*tg.MessageMediaDocument); ok {
		if doc, ok := docMedia.Document.(*tg.Document); ok {
			loc := &tg.InputDocumentFileLocation{ID: doc.ID, AccessHash: doc.AccessHash, FileReference: doc.FileReference}
			buf := new(bytes.Buffer)
			if err := m.Downloader.Download(ctx, loc, buf); err == nil {
				env.MediaBuf, env.MediaMime = buf.Bytes(), doc.MimeType
				isVid := strings.HasPrefix(env.MediaMime, "video/") || env.MediaMime == "image/gif"
				if isVid {
					env.MediaType = "Video"
					ext := ".mp4"
					if env.MediaMime == "image/gif" { ext = ".gif" }
					temp := m.saveTempMedia(env.MediaBuf, "vid", ext, &env.MediaFileName)
					tempFiles = append(tempFiles, temp...)
					
					if env.MediaMime != "image/gif" {
						chunks, _ := m.Processor.SplitVideo(ctx, temp[0])
						env.VideoChunks = chunks
					} else {
						env.VideoChunks = temp
					}
				} else if strings.HasPrefix(env.MediaMime, "audio/") {
					env.MediaType = "Audio"
					temp := m.saveTempMedia(env.MediaBuf, "aud", ".ogg", &env.MediaFileName)
					tempFiles = append(tempFiles, temp...)
				} else {
					env.MediaType = "Document"
					env.MediaFileName = m.getDocFileName(doc.Attributes)
					temp := m.saveTempMedia(env.MediaBuf, "doc", "", &env.MediaFileName)
					tempFiles = append(tempFiles, temp...)
				}
			}
		}
	}

	return env, tempFiles, nil
}

func (m *Materializer) parseID(s string) (int64, error) {
	var i int64
	_, err := fmt.Sscanf(s, "%d", &i)
	return i, err
}

func (m *Materializer) saveTempMedia(buf []byte, prefix, ext string, fNameOut *string) []string {
	fName := fmt.Sprintf("%s_%d%s", prefix, time.Now().UnixNano(), ext)
	if *fNameOut != "" { fName = *fNameOut } else { *fNameOut = fName }
	path := filepath.Join("tmp", fName)
	_ = os.MkdirAll("tmp", 0755)
	if err := os.WriteFile(path, buf, 0644); err == nil {
		m.Bus.Emit("new_media", "/media/"+fName)
		return []string{path}
	}
	return nil
}

func (m *Materializer) getDocFileName(attrs []tg.DocumentAttributeClass) string {
	for _, a := range attrs {
		if fn, ok := a.(*tg.DocumentAttributeFilename); ok { return fn.FileName }
	}
	return fmt.Sprintf("doc_%d", time.Now().UnixNano())
}

func getLargestSize(sizes []tg.PhotoSizeClass) *tg.PhotoSize {
	var largest *tg.PhotoSize
	maxArea := 0
	for _, s := range sizes {
		if sz, ok := s.(*tg.PhotoSize); ok {
			area := sz.W * sz.H
			if area > maxArea {
				maxArea = area
				largest = sz
			}
		}
	}
	return largest
}
