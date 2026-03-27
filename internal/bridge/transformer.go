package bridge

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"tele_what_go/internal/ai"
	"tele_what_go/internal/config"
	"time"
)

var urlRegex = regexp.MustCompile(`https?://[^\s{}()\[\]<>]+`)

// Transformer handles content morphing and enrichment (AI, link previews, etc).
type Transformer struct {
	AI *ai.Client
}

// TransformMessage applies AI optimization and other value transformations to the text.
func (t *Transformer) TransformMessage(ctx context.Context, route config.Route, rawText string, fwdType string, mediaBuf []byte, mimetype string) (string, []byte, string, string, string, error) {
	processedText := rawText
	processedMedia := mediaBuf
	processedMime := mimetype
	processedType := fwdType
	modelUsed := "none"

	// 1. AI Transformation
	if t.AI != nil {
		aiCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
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
			modelHint := route.SpecificModel
			if modelHint != "" {
				instruction = "USE_MODEL:" + modelHint + " " + instruction
			}

			var smart string
			var err error

			if (fwdType == "Video" || fwdType == "Audio") && len(mediaBuf) > 0 {
				smart, modelUsed, err = t.AI.TranscribeMedia(aiCtx, mediaBuf, mimetype, instruction)
			} else {
				smart, modelUsed, err = t.AI.OptimizeCaption(aiCtx, instruction+" Content: "+rawText)
			}

			if err == nil {
				if strings.Contains(smart, "FILTER_MESSAGE") {
					return "FILTER_MESSAGE", nil, "", "filtered", modelUsed, nil
				}
				processedText = smart
			}
		}
	}

	// 2. Link Summarization (If text contains links and no media yet)
	if len(processedMedia) == 0 && urlRegex.MatchString(processedText) {
		summary, img, mime := t.SummarizeLinks(ctx, processedText)
		if summary != "" {
			processedText += summary
		}
		if len(img) > 0 {
			processedMedia, processedMime, processedType = img, mime, "Photo (Link Preview)"
		}
	}

	// 3. Mirror/Synthesis (If requested and no media yet)
	if len(processedMedia) == 0 {
		if route.MirrorImage {
			img, mime, err := t.mirrorWithImage(ctx, processedText)
			if err == nil {
				processedMedia, processedMime, processedType = img, mime, "Photo (Mirror)"
			}
		} else if route.VoiceSynthesis {
			audio, mime, err := t.synthesizeSpeech(ctx, processedText)
			if err == nil {
				processedMedia, processedMime, processedType = audio, mime, "Audio (Voice)"
			}
		}
	}

	return processedText, processedMedia, processedMime, processedType, modelUsed, nil
}

func (t *Transformer) SummarizeLinks(ctx context.Context, text string) (string, []byte, string) {
	urls := urlRegex.FindAllString(text, 2)
	if len(urls) == 0 || t.AI == nil { return "", nil, "" }

	var summarizations []string
	var imgData []byte
	var imgMime string

	for _, u := range urls {
		summary, img, mime, err := t.fetchAndSummarize(ctx, u)
		if err == nil {
			if summary != "" { summarizations = append(summarizations, fmt.Sprintf("\n🔗 %s: %s", u, summary)) }
			if img != nil && imgData == nil { imgData, imgMime = img, mime }
		}
	}

	if len(summarizations) > 0 { return "\n" + strings.Join(summarizations, "\n"), imgData, imgMime }
	return "", imgData, imgMime
}

func (t *Transformer) fetchAndSummarize(ctx context.Context, url string) (string, []byte, string, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) TeleWhat/1.0")

	resp, err := client.Do(req)
	if err != nil { return "", nil, "", err }
	defer resp.Body.Close()
	if resp.StatusCode != 200 { return "", nil, "", fmt.Errorf("status %d", resp.StatusCode) }

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 10240))
	content := string(body)

	title := ""
	if matches := regexp.MustCompile(`(?i)<title>(.*?)</title>`).FindStringSubmatch(content); len(matches) > 1 { title = matches[1] }
	desc := ""
	if matches := regexp.MustCompile(`(?i)<meta\s+name=["']description["']\s+content=["'](.*?)["']`).FindStringSubmatch(content); len(matches) > 1 { desc = matches[1] }
	if title == "" && desc == "" { return "", nil, "", fmt.Errorf("no metadata") }

	imgUrl := ""
	if matches := regexp.MustCompile(`(?i)<meta\s+property=["']og:image["']\s+content=["'](.*?)["']`).FindStringSubmatch(content); len(matches) > 1 { imgUrl = matches[1] }
	var imgBuf []byte
	var imgMime string
	if imgUrl != "" {
		imgReq, _ := http.NewRequestWithContext(ctx, "GET", imgUrl, nil)
		imgReq.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) TeleWhat/1.0")
		if imgResp, err := client.Do(imgReq); err == nil {
			defer imgResp.Body.Close()
			if imgResp.StatusCode == 200 {
				imgBuf, _ = io.ReadAll(io.LimitReader(imgResp.Body, 1024*1024*2))
				imgMime = imgResp.Header.Get("Content-Type")
			}
		}
	}

	prompt := fmt.Sprintf("Summarize this webpage in 1 sentence for a link preview. Title: %s. Description: %s", title, desc)
	summary, _, err := t.AI.OptimizeCaption(ctx, prompt)
	return summary, imgBuf, imgMime, err
}

func (t *Transformer) mirrorWithImage(ctx context.Context, text string) ([]byte, string, error) {
	prompt, _, err := t.AI.GenerateImagePrompt(ctx, text)
	if err != nil { return nil, "", err }

	imgUrl := fmt.Sprintf("https://pollinations.ai/p/%s?width=1024&height=1024&seed=%d&model=flux", 
		strings.ReplaceAll(prompt, " ", "%20"), time.Now().Unix())

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(imgUrl)
	if err != nil { return nil, "", err }
	defer resp.Body.Close()

	if resp.StatusCode != 200 { return nil, "", fmt.Errorf("image service returned %d", resp.StatusCode) }
	buf, err := io.ReadAll(resp.Body)
	return buf, "image/jpeg", err
}

func (t *Transformer) synthesizeSpeech(_ context.Context, _ string) ([]byte, string, error) {
	return nil, "", fmt.Errorf("TTS service not configured")
}
