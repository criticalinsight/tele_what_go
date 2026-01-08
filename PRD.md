# PRD: TeleWhat Bridge (Go Native)

## 1. Overview
A lightweight, native Go implementation of the Telegram-to-WhatsApp bridge. It uses MTProto for Telegram and the `whatsmeow` library for WhatsApp, requiring no third-party API keys for basic operation.

## 2. Core Features
- **MTProto Integration**: Direct connection to Telegram servers.
- **Native WhatsApp**: Uses standard QR/Pairing code login.
- **Video Splitting**: Automatically splits long videos into 90s segments using local `ffmpeg`.
- **Safety Middleware**: Built-in rate limiting and humanization jitter to prevent account bans.
- **Dashboard**: Real-time WebSocket-based dashboard on port 8082.

## 3. Technical Stack
- **Language**: Go 1.22+
- **Database**: SQLite (local `tele_what.db`).
- **Media**: Local `ffmpeg` binary in `./bin/ffmpeg.exe`.
