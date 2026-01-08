# TeleWhat Bridge | Technical Blueprint

This document provides a deep-dive into the architecture and operational logic of the TeleWhat bridge (Go implementation).

## 🏗️ Architecture Overview

The bridge follows a modular structure to ensure thread safety, scalability, and ease of extension.

### Core Components
1. **Telegram Client (`internal/telegram`)**: Wraps `gotd/td` to handle MTProto connection, QR/Phone login, and media downloading. Properly initializes API requests with required fields (e.g., `OffsetPeer` for dialog fetching).
2. **WhatsApp Client (`internal/whatsapp`)**: Wraps `whatsmeow` to manage Signal protocol sessions, media uploading, and message delivery.
3. **Bridge Engine (`internal/bridge`)**: The orchestrator that handles the message pipeline, AI integration, and routing rules.
4. **Safety Middleware (`internal/safety`)**: A governor that enforces rate limits and humanization logic (circadian rhythms, jitter, tokens).
5. **UI Server (`internal/server`)**: A high-performance WebSocket server powering the real-time dashboard.
6. **Persistence Layer (`internal/db`)**: SQLite-backed storage for forwarding history and session metadata.

---

## 🚀 Message Pipeline

```mermaid
graph LR
    A[Telegram Message] --> B{Bridge Engine}
    B --> C[AI Intelligence]
    C --> D[Safety Governor]
    D --> E[WhatsApp Forward]
```

1. **Detection**: `onTelegramMessage` filters incoming messages by configured `SourceID`.
2. **Media Download**: Media (Photos, Videos, Audio, Docs) are downloaded into memory and mirrored to `./tmp` for the UI gallery.
3. **AI Intelligence**: 
    - **Filtering**: Drop spam/ads.
    - **Translation**: Translate to target language.
    - **Optimization**: Rewrite specific to the route's `RewriteStyle`.
4. **Load Balancing**: If multiple routes match, pick one target based on `Weight`.
5. **Failover**: If transmission fails, automatically retry using the next available route in the pool.
6. **Persistence**: The transaction is logged to SQLite for searchability.

---

## 🤖 AI Prompt Engineering

The bridge uses Google Gemini with automatic model fallback (gemini-2.5-flash → gemini-2.5-pro → gemini-1.5-flash).

### 📝 Transcription (Audio/Video)
**Prompt**: `Please transcribe this audio. Return only the transcription text.`
- **Context**: Used for Voice Notes. The resulting text is sent as a status caption or companion message.

### 🎬 Summarization (Video)
**Prompt**: `Please provide a short caption/summary of this video. Keep it engaging for WhatsApp Status.`

### 🧠 Content Intelligence (Text)
Combined instructions are sent depending on route settings:
- **Filtering**: `If this post contains spam, advertisements, or is irrelevant to a general audience, return the exact word 'FILTER_MESSAGE'.`
- **Translation**: `Translate the content to [Lang].`
- **Style**: `Rewrite in a [Style] style for WhatsApp Status.`

---

## 🛡️ Safety & Anti-Ban

- **Circadian Rhythm**: The bridge simulates human "sleep" hours, pausing status updates during late-night periods.
- **Token Bucket**: Rate limits DM forwarding to prevent account flagging.
- **Cooldown**: Automated cooling periods if high error rates are detected (e.g., WhatsApp server-side throttling).
- **Janitor**: Automatically purges temporary media files after 24 hours to maintain disk health.

---

## 📊 Persistence Schema

**Table: `forwarding_history`**
- `id`: PK Autoincrement
- `type`: Enum (Text, Photo, Video, Audio, Document)
- `timestamp`: UTC DateTime
- `snippet`: Content preview or AI transcription
- **Search**: Backed by indexing for high-speed UI retrieval.
