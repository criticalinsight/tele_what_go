# TeleWhat Bridge - Configuration Guide

Comprehensive guide to configuring the TeleWhat Bridge.

## 📁 Configuration Files

| File | Purpose |
|------|---------|
| `.env` | Environment variables (credentials) |
| `config.json` | Runtime configuration (routes, safety) |
| `telegram.session` | Telegram session persistence |
| `tele_what.db` | SQLite database |

## 🔐 Environment Variables

### Required

```env
# Telegram API Credentials
TG_APP_ID=12345678
TG_APP_HASH=abcdef1234567890abcdef1234567890
```

### Optional

```env
# AI Features
GEMINI_API_KEY=your_gemini_api_key

# Server Configuration
PORT=8082

# Debug Mode
DEBUG=true
```

## 🛤️ Routing Configuration

Routes define how messages flow from Telegram to WhatsApp.

### Route Structure

```json
{
  "source_type": "telegram",
  "source_id": "1234567890",
  "target_type": "whatsapp",
  "target_jid": "status@broadcast",
  "rewrite_style": "engaging",
  "weight": 1,
  "translation_lang": "",
  "enable_filtering": true,
  "custom_prompt": "",
  "text_prompt": "",
  "image_prompt": "",
  "video_prompt": "",
  "mirror_image": false,
  "voice_synthesis": false,
  "account_alias": "default",
  "delay_seconds": 0,
  "specific_model": ""
}
```

### Route Fields Explained

| Field | Type | Description |
|-------|------|-------------|
| `source_type` | string | `telegram` or `whatsapp` |
| `source_id` | string | Channel/Chat ID |
| `target_type` | string | `telegram` or `whatsapp` |
| `target_jid` | string | WhatsApp JID or Telegram ID |
| `rewrite_style` | string | AI rewrite style (see below) |
| `weight` | int | Load balancing weight (1-100) |
| `translation_lang` | string | Target language for translation |
| `enable_filtering` | bool | Filter spam/ads via AI |
| `custom_prompt` | string | Override all AI instructions |
| `text_prompt` | string | AI prompt for text messages |
| `image_prompt` | string | AI prompt for images |
| `video_prompt` | string | AI prompt for videos |
| `mirror_image` | bool | Generate AI image from text |
| `voice_synthesis` | bool | Convert text to voice note |
| `account_alias` | string | WhatsApp account to use |
| `delay_seconds` | int | Delay before forwarding |
| `specific_model` | string | Force specific AI model |

### Rewrite Styles

| Style | Description |
|-------|-------------|
| `none` | No rewriting |
| `engaging` | Make content more engaging |
| `casual` | Casual, friendly tone |
| `professional` | Formal business tone |
| `humorous` | Add humor |
| `concise` | Shorten content |

### Target JID Formats

| Format | Example | Description |
|--------|---------|-------------|
| Status | `status@broadcast` | WhatsApp Status |
| User | `1234567890@s.whatsapp.net` | Direct message |
| Group | `1234567890-1234567890@g.us` | Group chat |

## 🛡️ Safety Configuration

Protect your WhatsApp account from bans.

### Safety Settings

```json
{
  "safety": {
    "max_tokens": 5,
    "refill_interval_min": 60,
    "daily_limit": 50,
    "sleep_start_hour": 23,
    "sleep_end_hour": 7,
    "humanize_jitter_ms": 2000,
    "cooldown_threshold": 3,
    "cooldown_duration_min": 30
  }
}
```

### Safety Fields

| Field | Default | Description |
|-------|---------|-------------|
| `max_tokens` | 5 | Max concurrent operations |
| `refill_interval_min` | 60 | Token refill rate (minutes) |
| `daily_limit` | 50 | Max messages per day |
| `sleep_start_hour` | 23 | Sleep mode start (24h) |
| `sleep_end_hour` | 7 | Sleep mode end (24h) |
| `humanize_jitter_ms` | 2000 | Random delay variance |
| `cooldown_threshold` | 3 | Errors before cooldown |
| `cooldown_duration_min` | 30 | Cooldown duration |

## 🤖 AI Configuration

### Model Selection

The bridge uses automatic fallback:
1. `gemini-2.5-flash` (primary)
2. `gemini-2.5-pro` (fallback)
3. `gemini-1.5-flash` (final fallback)

Override per-route with `specific_model` field.

### Custom Prompts

For full control, use `custom_prompt`:

```json
{
  "custom_prompt": "You are a social media manager. Transform this content into an engaging WhatsApp status. Keep it under 500 characters. Add relevant emojis."
}
```

### Media-Specific Prompts

Different prompts for different media types:

```json
{
  "text_prompt": "Rewrite for social media engagement",
  "image_prompt": "Create a caption for this image",
  "video_prompt": "Summarize this video content"
}
```

## 🔄 Multi-Account Configuration

### Adding WhatsApp Accounts

1. Go to **Login** tab
2. Click **Add Account**
3. Enter alias (e.g., "business", "personal")
4. Complete authentication

### Route to Specific Account

```json
{
  "account_alias": "business",
  "target_jid": "status@broadcast"
}
```

## 📊 Load Balancing

Distribute messages across multiple targets:

```json
[
  {
    "source_id": "crypto_channel",
    "target_jid": "status@broadcast",
    "weight": 70
  },
  {
    "source_id": "crypto_channel",
    "target_jid": "1234567890@g.us",
    "weight": 30
  }
]
```

70% goes to Status, 30% to group.

## 💾 Database Configuration

SQLite database location: `./tele_what.db`

### Database Tables

- `forwarding_history` - Message history
- `routes` - Saved routing rules
- `sessions` - WhatsApp sessions

### Backup Database

```powershell
copy tele_what.db tele_what.db.backup
```

---

Next: [API.md](API.md) - WebSocket API documentation
