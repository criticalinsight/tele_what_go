package bridge

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

var urlRegex = regexp.MustCompile(`https?://[^\s{}()\[\]<>]+`)

func (b *Bridge) summarizeLinks(ctx context.Context, text string) (string, []byte, string) {
	urls := urlRegex.FindAllString(text, 2) // Limit to first 2 links
	if len(urls) == 0 {
		return "", nil, ""
	}

	b.mu.RLock()
	aiClient := b.AI
	b.mu.RUnlock()

	if aiClient == nil {
		return "", nil, ""
	}

	var summarizations []string
	var imgData []byte
	var imgMime string

	for _, u := range urls {
		summary, img, mime, err := b.fetchAndSummarize(ctx, u)
		if err == nil {
			if summary != "" {
				summarizations = append(summarizations, fmt.Sprintf("🔗 %s: %s", u, summary))
			}
			if img != nil && imgData == nil {
				imgData = img
				imgMime = mime
			}
		}
	}

	if len(summarizations) > 0 {
		return "\n\n" + strings.Join(summarizations, "\n"), imgData, imgMime
	}
	return "", imgData, imgMime
}

func (b *Bridge) fetchAndSummarize(ctx context.Context, url string) (string, []byte, string, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return "", nil, "", err
	}
	// Add user agent to avoid some blocks
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) TeleWhat/1.0")

	resp, err := client.Do(req)
	if err != nil {
		return "", nil, "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return "", nil, "", fmt.Errorf("status %d", resp.StatusCode)
	}

	// Read first 10KB
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 10240))
	content := string(body)

	// Extract Title (simple regex)
	title := ""
	titleRegex := regexp.MustCompile(`(?i)<title>(.*?)</title>`)
	if matches := titleRegex.FindStringSubmatch(content); len(matches) > 1 {
		title = matches[1]
	}

	// Extract Description
	desc := ""
	descRegex := regexp.MustCompile(`(?i)<meta\s+name=["']description["']\s+content=["'](.*?)["']`)
	if matches := descRegex.FindStringSubmatch(content); len(matches) > 1 {
		desc = matches[1]
	}

	if title == "" && desc == "" {
		return "", nil, "", fmt.Errorf("no metadata")
	}

	// Extract OG Image
	imgUrl := ""
	imgRegex := regexp.MustCompile(`(?i)<meta\s+property=["']og:image["']\s+content=["'](.*?)["']`)
	if matches := imgRegex.FindStringSubmatch(content); len(matches) > 1 {
		imgUrl = matches[1]
	}

	var imgBuf []byte
	var imgMime string
	if imgUrl != "" {
		imgReq, _ := http.NewRequestWithContext(ctx, "GET", imgUrl, nil)
		imgReq.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) TeleWhat/1.0")
		if imgResp, err := client.Do(imgReq); err == nil {
			defer imgResp.Body.Close()
			if imgResp.StatusCode == 200 {
				imgBuf, _ = io.ReadAll(io.LimitReader(imgResp.Body, 1024*1024*2)) // Max 2MB
				imgMime = imgResp.Header.Get("Content-Type")
			}
		}
	}

	// Summarize with AI
	b.mu.RLock()
	aiClient := b.AI
	b.mu.RUnlock()

	if aiClient == nil {
		return title, imgBuf, imgMime, nil
	}

	prompt := fmt.Sprintf("Summarize this webpage in 1 sentence for a link preview. Title: %s. Description: %s", title, desc)
	summary, model, err := aiClient.OptimizeCaption(ctx, prompt)
	if err == nil {
		b.logInfo("Link Summarization successful using model: %s", model)
	}
	return summary, imgBuf, imgMime, err
}
