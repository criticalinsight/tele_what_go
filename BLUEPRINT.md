# TeleWhat Bridge | Technical Blueprint

This document provides a deep-dive into the architecture and operational logic of the TeleWhat bridge (Go implementation).

## 🏗️ Architecture Overview

The bridge follows a modular structure to ensure thread safety, scalability, and ease of extension.

### Core Components
### Core Components
1. **Supervisor** (`supervisor.go`): Lifecycle manager for all services (UI, DB, WA, TG).
2. **RuleStore** (`store.go`): Persistence abstraction decoupling logic from SQLite schema.
3. **Materializer** (`materializer.go`): Handles media resolution and metadata extraction.
4. **Dispatcher** (`dispatcher.go`): Pure transport for target message delivery.
5. **Transformer** (`transformer.go`): AI content enrichment (Gemini-driven).
6. **Router** (`router.go`): Logic for route matching and weighted load balancing.
7. **EventBus** (`events.go`): Thread-safe telemetry and logging publisher.
8. **UI Server** (`internal/server`): WebSocket dashboard for real-time monitoring.

---

## 🚀 Message Pipeline

```mermaid
graph LR
    A[Telegram] --> B[Router / Match]
    B --> C[Fetcher / Media]
    C --> D[Transformer / AI]
    D --> E[Relayer / Relay]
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

## 🧠 Advanced Architecture (Hickey Principles)

### 1. Functional Dependency Injection
Instead of components "reaching into" the global `Bridge` struct, the system uses narrow interfaces defined in `interfaces.go`. 
- **The Materializer** only knows about a `Downloader` and a `VideoProcessor`. 
- **The Dispatcher** only knows about a `MessengerRegistry`.
This ensures that the core logic is 100% decoupled from its execution environment (SDKs, Database, UI).

### 2. State Purity & Event-Driven UI
The system treats **Identity** as separate from **State**. 
- The `Bridge` struct is an **Identity** (an orchestrator) but carries almost zero mutable **State**.
- Telemetry (Last Message, Message Count, Status) is never "read" from the bridge. Instead, it is "emitted" as a series of **Values** via the `EventBus`.
- The UI is a pure consumer of these values, ensuring that the system logic remains "Simple" and free from representational braiding.

### 3. Open Data Model
The `MessageEnvelope` is not a fixed schema. By utilizing a generic `Metadata map[string]interface{}`, any component (like the Transformer) can attach arbitrary data (AI analysis, source tags, processing metrics) without modifying the core system definition.

---

## 📊 Persistence Schema

**Table: `forwarding_history`**
- `id`: PK Autoincrement
- `type`: Enum (Text, Photo, Video, Audio, Document)
- `timestamp`: UTC DateTime
- `snippet`: Content preview or AI transcription
- **Search**: Backed by indexing for high-speed UI retrieval.
