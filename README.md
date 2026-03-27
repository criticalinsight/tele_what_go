# TeleWhat Bridge

A powerful, native Go bridge that connects Telegram channels to WhatsApp Status updates with AI-powered content processing.

![Dashboard](https://img.shields.io/badge/Dashboard-localhost:8082-blue)
![Go Version](https://img.shields.io/badge/Go-1.25+-00ADD8)
![License](https://img.shields.io/badge/License-MIT-green)

## ✨ Features

- **🔗 MTProto Integration**: Direct Telegram connection without bot tokens.
- **📱 Native WhatsApp**: QR/Phone pairing with multi-account support.
- **📦 Single-Binary Portability**: All UI assets are embedded using Go's `embed` package. No external `web/` folder required.
- **🤖 Gemini 3.1 Intelligence**: Optimized with `gemini-3.1-flash-lite` for luxury social strategy.
- **💎 Premium Bento UI**: Glassmorphism 2.0 dashboard with real-time WebSocket logs.
- **🏗️ Simple Architecture**: De-complected design using isolated Router and Transformer components.
- **🎬 Pro Video Handling**: Auto-splits long videos into 90s status segments.
- **🛡️ Safety First**: Advanced rate limiting, daily caps, and anti-ban jitter.
- **💾 Tuned Persistence**: SQLite with WAL mode for zero-latency status processing.

## 🚀 Quick Start

### Prerequisites

- Go 1.25+ (for compilation) or the compiled `telewhat.exe`.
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
   go run ./cmd/telewhat
   ```

4. Open dashboard: [http://localhost:8082](http://localhost:8082)

## 🏗️ Architecture

```
tele_what_go/
├── cmd/telewhat/       # Application entry point
├── internal/
│   ├── bridge/         # De-complected message pipeline (Materializer/Dispatcher)
│   ├── db/             # Persistence Layer (RuleStore)
│   ├── server/         # WebSocket dashboard (Embedded UI)
│   └── ...             # AI & Platform SDKs
└── telewhat.exe        # Portable production binary
```

## 📚 Additional Documentation

- [BLUEPRINT.md](BLUEPRINT.md) - Technical architecture deep-dive
- [PRD.md](PRD.md) - Product requirements document

## 📜 License

MIT License - See [LICENSE](LICENSE) for details.

---

Built with ❤️ using Go, gotd/td, and whatsmeow
