# PRD: TeleWhat Bridge (Native Go)

## 1. Overview
A high-performance, native Go implementation of the Telegram-to-WhatsApp bridge. It uses MTProto for Telegram and `whatsmeow` for WhatsApp, optimized for AI-driven social strategy and luxury status updates.

## 2. Core Features
- **MTProto Integration**: Direct connection to Telegram servers (no bot tokens).
- **Native WhatsApp**: QR/Pairing code login with multi-account support.
- **Single-Binary Portability**: All UI assets are embedded using Go 1.16+ `embed` package.
- **Service Mesh & Supervisor**: Automated lifecycle management for all modules.
- **SQLite Concurrency**: Tuned with WAL mode and 5s busy timeouts for high-throughput processing.
- **Open Data & "Simple" Architecture**: Based on Rich Hickey's principles, applying a Materializer/Dispatcher pattern with schema-less metadata bags and total functional de-coupling.
- **Gemini 3.1 Intelligence**: Optimized with `gemini-3.1-flash-lite` for luxury social strategy.
- **Video Splitting**: Automatically splits long videos into 90s segments for WhatsApp Status compliance.
- **Safety Governor**: Advanced rate limiting, daily caps, and anti-ban humanization.
- **Premium Bento Dashboard**: Modern, glassmorphism-based UI for real-time monitoring.

## 3. Technical Stack
- **Language**: Go 1.25+ (optimized for concurrency).
- **AI**: Google Gemini (Flash 3.1, Pro/Flash 2.5 failover).
- **Database**: Tuned SQLite (WAL Mode).
- **Media**: FFmpeg (local binary).
- **Architecture**: Decoupled Router and Transformer components for scalability.
