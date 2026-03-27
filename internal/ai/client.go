package ai

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

var (
	modelPriority = []string{"gemini-3.1-flash-lite", "gemini-2.0-flash", "gemini-1.5-pro", "gemini-1.5-flash"}
)

type Client struct {
	APIKey string
}

func New(apiKey, _ string) *Client {
	return &Client{APIKey: apiKey}
}

func (c *Client) callAI(ctx context.Context, reqBody generateContentRequest, timeout time.Duration) (string, string, error) {
	if c.APIKey == "" {
		return "", "", fmt.Errorf("no api key")
	}

	jsonBody, _ := json.Marshal(reqBody)
	var lastErr error

	for _, model := range modelPriority {
		url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", model, c.APIKey)

		req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonBody))
		if err != nil {
			return "", "", err
		}
		req.Header.Set("Content-Type", "application/json")

		httpClient := &http.Client{Timeout: timeout}
		resp, err := httpClient.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		defer resp.Body.Close()

		if resp.StatusCode != 200 {
			body, _ := io.ReadAll(resp.Body)
			lastErr = fmt.Errorf("model %s error %d: %s", model, resp.StatusCode, string(body))
			continue
		}

		var genResp generateResponse
		if err := json.NewDecoder(resp.Body).Decode(&genResp); err != nil {
			lastErr = err
			continue
		}

		if len(genResp.Candidates) > 0 && len(genResp.Candidates[0].Content.Parts) > 0 {
			return genResp.Candidates[0].Content.Parts[0].Text, model, nil
		}
		lastErr = fmt.Errorf("model %s returned no candidates", model)
	}

	return "", "", lastErr
}

func (c *Client) OptimizeCaption(ctx context.Context, input string) (string, string, error) {
	prompt := "You are a luxury social media strategist. Transcend the original Telegram post into a high-engagement WhatsApp Status. Use a sophisticated, witty, and minimalist tone. Focus on evocative emojis and a premium aesthetic. Mandatory: Keep it under 180 characters. Do not hallucinate. Original Text: " + input

	reqBody := generateContentRequest{
		Contents: []content{{
			Role:  "user",
			Parts: []part{{Text: prompt}},
		}},
		Config: genConfig{MaxTokens: 200, Temp: 0.7},
	}

	res, model, err := c.callAI(ctx, reqBody, 5*time.Second)
	if err != nil {
		return input, "", err
	}
	return res, model, nil
}

func (c *Client) GenerateImagePrompt(ctx context.Context, text string) (string, string, error) {
	prompt := "Create a highly descriptive image generation prompt based on this text for a social media status background. Focus on visual elements, lighting, and mood. The output should be JUST the prompt, no extra text. Text: " + text

	reqBody := generateContentRequest{
		Contents: []content{{
			Role:  "user",
			Parts: []part{{Text: prompt}},
		}},
		Config: genConfig{MaxTokens: 300, Temp: 0.8},
	}

	return c.callAI(ctx, reqBody, 10*time.Second)
}

func (c *Client) TranscribeMedia(ctx context.Context, mediaData []byte, mimeType string, prompt string) (string, string, error) {
	if prompt == "" {
		if strings.HasPrefix(mimeType, "audio/") {
			prompt = "Please transcribe this audio. Return only the transcription text."
		} else if strings.HasPrefix(mimeType, "video/") {
			prompt = "Analyze this video and craft a cinematic, high-impact caption for a WhatsApp Status. The caption should feel exclusive and high-end. Limit to 150 characters with select premium emojis. Tone: Witty/Sophisticated."
		} else {
			prompt = "Describe this media content."
		}
	}

	reqBody := generateContentRequest{
		Contents: []content{{
			Role: "user",
			Parts: []part{
				{Text: prompt},
				{
					InlineData: &inlineData{
						MimeType: mimeType,
						Data:     base64.StdEncoding.EncodeToString(mediaData),
					},
				},
			},
		}},
		Config: genConfig{MaxTokens: 300, Temp: 0.4},
	}

	return c.callAI(ctx, reqBody, 30*time.Second)
}

// Structs for Gemini API
type generateContentRequest struct {
	Contents []content `json:"contents"`
	Config   genConfig `json:"generationConfig,omitempty"`
}

type content struct {
	Role  string `json:"role"`
	Parts []part `json:"parts"`
}

type part struct {
	Text       string      `json:"text,omitempty"`
	InlineData *inlineData `json:"inlineData,omitempty"`
}

type inlineData struct {
	MimeType string `json:"mimeType"`
	Data     string `json:"data"` // Base64
}

type genConfig struct {
	MaxTokens int     `json:"maxOutputTokens"`
	Temp      float64 `json:"temperature"`
}

type generateResponse struct {
	Candidates []candidate `json:"candidates"`
}

type candidate struct {
	Content content `json:"content"`
}
