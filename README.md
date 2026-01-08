# TeleWhat Bridge

A powerful, native Go bridge that connects Telegram channels to WhatsApp Status updates with AI-powered content processing.

![Dashboard](https://img.shields.io/badge/Dashboard-localhost:8082-blue)
![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8)
![License](https://img.shields.io/badge/License-MIT-green)

## ✨ Features

- **🔗 MTProto Integration**: Direct Telegram connection without bot tokens
- **📱 Native WhatsApp**: QR/Phone pairing via `whatsmeow` library
- **🤖 AI Intelligence**: Google Gemini integration for content filtering, translation, and rewriting
- **🎬 Video Processing**: Auto-splits long videos into 90s segments for WhatsApp Status
- **🛡️ Safety Middleware**: Rate limiting, humanization jitter, and anti-ban protection
- **📊 Real-time Dashboard**: WebSocket-powered UI on port 8082
- **💾 Persistence**: SQLite-backed forwarding history with search

## 🚀 Quick Start

### Prerequisites

- Go 1.22+
- FFmpeg binary (`bin/ffmpeg.exe` for Windows)
- Telegram API credentials (App ID & Hash from [my.telegram.org](https://my.telegram.org))

### Installation

1. Clone and configure:
   ```powershell
   git clone https://github.com/yourusername/tele_what_go.git
   cd tele_what_go
   copy .env.example .env
   ```

2. Edit `.env` with your credentials:
   ```env
   TG_APP_ID=your_app_id
   TG_APP_HASH=your_app_hash
   GEMINI_API_KEY=your_gemini_key  # Optional, for AI features
   ```

3. Run the bridge:
   ```powershell
   ./run.ps1
   ```

4. Open dashboard: [http://localhost:8082](http://localhost:8082)

## 📖 Usage

### Dashboard Tabs

| Tab | Description |
|-----|-------------|
| **Activity Logs** | Real-time message forwarding logs |
| **History** | Searchable forwarding history |
| **Gallery** | Media preview gallery |
| **Configuration** | Routing rules and AI settings |
| **Login** | Telegram & WhatsApp authentication |

### Creating Forwarding Rules

1. Navigate to **Configuration** tab
2. Click **Add Route**
3. Configure:
   - **Source**: Telegram channel ID
   - **Target**: WhatsApp JID (`status@broadcast` for Status)
   - **AI Options**: Rewrite style, translation, filtering
4. Save configuration

## 🏗️ Architecture

```
tele_what_go/
├── cmd/telewhat/       # Application entry point
├── internal/
│   ├── ai/             # Gemini AI integration
│   ├── bridge/         # Core message routing engine
│   ├── config/         # Configuration management
│   ├── db/             # SQLite persistence
│   ├── safety/         # Rate limiting & anti-ban
│   ├── server/         # WebSocket UI server
│   ├── telegram/       # MTProto client wrapper
│   └── whatsapp/       # WhatsApp client wrapper
├── web/                # Dashboard HTML/CSS/JS
└── bin/                # FFmpeg binary
```

## 🤖 AI Features

When Gemini API key is configured:

- **Content Filtering**: Automatically drops spam/ads
- **Translation**: Translate content to any language
- **Style Rewriting**: Adapt tone (casual, professional, engaging)
- **Media Transcription**: Convert audio/video to text captions
- **Link Summarization**: Auto-summarize linked articles

## 🛡️ Safety Features

The bridge includes multiple layers of account protection:

- **Token Bucket**: Rate-limited message sending
- **Circadian Rhythm**: Pause activity during configured sleep hours
- **Humanization Jitter**: Random delays to mimic human behavior
- **Error Tracking**: Auto cooldown on high error rates
- **Daily Limits**: Configurable max messages per day

## 📋 Workflows

### Run the Bridge
```powershell
./run.ps1
```

### Deploy to Production
```powershell
./deploy.ps1
```

### Manual Build
```powershell
go build -o telewhat.exe ./cmd/telewhat
```

## 🔧 Configuration

### Environment Variables

| Variable | Required | Description |
|----------|----------|-------------|
| `TG_APP_ID` | Yes | Telegram App ID |
| `TG_APP_HASH` | Yes | Telegram App Hash |
| `GEMINI_API_KEY` | No | Google Gemini API key for AI features |
| `PORT` | No | Dashboard port (default: 8082) |

### Safety Configuration

Edit via dashboard or `config.json`:

```json
{
  "safety": {
    "max_tokens": 5,
    "refill_interval_min": 60,
    "daily_limit": 50,
    "sleep_start_hour": 23,
    "sleep_end_hour": 7
  }
}
```

## 📚 Additional Documentation

- [BLUEPRINT.md](BLUEPRINT.md) - Technical architecture deep-dive
- [PRD.md](PRD.md) - Product requirements document

## 🐛 Troubleshooting

### "offset_peer is nil" Error
This was fixed in the Telegram client. Ensure you're running the latest version.

### Connection Refused on localhost:8082
Wait for Go compilation to complete (~30-60 seconds on first run).

### WhatsApp QR Not Appearing
1. Check WebSocket connection (WS indicator should be green)
2. Try the phone pairing method instead

## 📜 License

MIT License - See [LICENSE](LICENSE) for details.

---

Built with ❤️ using Go, gotd/td, and whatsmeow
