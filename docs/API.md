# TeleWhat Bridge - WebSocket API

Documentation for the real-time WebSocket API powering the dashboard.

## 🔌 Connection

### Endpoint

```
ws://localhost:8082/ws
```

### Connection Example (JavaScript)

```javascript
const ws = new WebSocket('ws://localhost:8082/ws');

ws.onopen = () => {
  console.log('Connected to TeleWhat Bridge');
};

ws.onmessage = (event) => {
  const data = JSON.parse(event.data);
  console.log('Received:', data.type, data.payload);
};

ws.onerror = (error) => {
  console.error('WebSocket error:', error);
};
```

## 📤 Sending Events

### Event Format

```json
{
  "type": "event_type",
  "payload": "data_or_json_string"
}
```

### Available Commands

#### Get Configuration
```json
{"type": "get_config", "payload": ""}
```

#### Update Configuration
```json
{
  "type": "manual_config",
  "payload": "{\"enabled\":true,\"routes\":[...],\"ai_enabled\":true,\"gemini_api_key\":\"...\",\"ai_model\":\"gemini-2.5-flash\"}"
}
```

#### Get Telegram Dialogs
```json
{"type": "get_tg_dialogs", "payload": ""}
```

#### Get WhatsApp Chats
```json
{"type": "get_wa_chats", "payload": ""}
```

#### Get Safety Stats
```json
{"type": "get_safety_stats", "payload": ""}
```

#### Update Safety Config
```json
{
  "type": "update_safety",
  "payload": "{\"max_tokens\":5,\"daily_limit\":50}"
}
```

#### Get Forwarding History
```json
{"type": "get_fwd_history", "payload": ""}
```

#### Search History
```json
{"type": "search_fwd_history", "payload": "search_term"}
```

#### Manual Post
```json
{"type": "manual_post", "payload": "Message text to post"}
```

#### Retry Last Message
```json
{"type": "retry_last_msg", "payload": ""}
```

#### WhatsApp Phone Pairing
```json
{
  "type": "wa_pair_request",
  "payload": "{\"alias\":\"default\",\"phone\":\"+1234567890\"}"
}
```

#### WhatsApp Reset
```json
{"type": "wa_reset", "payload": "default"}
```

#### Telegram Login (Phone)
```json
{"type": "tg_phone", "payload": "+1234567890"}
```

#### Telegram Login (Code)
```json
{"type": "tg_code", "payload": "12345"}
```

#### Telegram Login (Password)
```json
{"type": "tg_pass", "payload": "your_2fa_password"}
```

#### AI Sandbox Test
```json
{
  "type": "test_sandbox",
  "payload": "{\"instruction\":\"Rewrite casually\",\"input\":\"Hello world\"}"
}
```

## 📥 Receiving Events

### Event Types

#### `log`
System log messages.
```json
{"type": "log", "payload": "System: Connected"}
```

#### `config`
Current configuration.
```json
{
  "type": "config",
  "payload": {
    "enabled": true,
    "routes": [...],
    "ai_enabled": true,
    "gemini_api_key": "***",
    "ai_model": "gemini-2.5-flash",
    "safety": {...}
  }
}
```

#### `tg_dialogs`
Telegram channel/chat list.
```json
{
  "type": "tg_dialogs",
  "payload": [
    {"id": 1234567890, "title": "My Channel", "type": "channel"},
    {"id": 9876543210, "title": "My Group", "type": "chat"}
  ]
}
```

#### `wa_chats`
WhatsApp chats by account.
```json
{
  "type": "wa_chats",
  "payload": {
    "default": [
      {"jid": "1234567890@s.whatsapp.net", "name": "John Doe"},
      {"jid": "1234567890@g.us", "name": "Family Group"}
    ]
  }
}
```

#### `safety_stats`
Current safety statistics.
```json
{
  "type": "safety_stats",
  "payload": {
    "tokens_available": 5,
    "daily_count": 12,
    "daily_limit": 50,
    "in_cooldown": false,
    "is_sleeping": false
  }
}
```

#### `fwd_history`
Forwarding history items.
```json
{
  "type": "fwd_history",
  "payload": [
    {"id": 1, "type": "Photo", "timestamp": "14:30:25", "snippet": "Caption text..."},
    {"id": 2, "type": "Video", "timestamp": "14:28:10", "snippet": "Video summary..."}
  ]
}
```

#### `fwd_item`
New forwarded item (real-time).
```json
{
  "type": "fwd_item",
  "payload": {
    "type": "Text",
    "timestamp": "14:35:00",
    "snippet": "Just forwarded message..."
  }
}
```

#### `new_media`
New media available in gallery.
```json
{"type": "new_media", "payload": "/media/tg_1234567890.jpg"}
```

#### `stat_msg`
Message counter increment.
```json
{"type": "stat_msg", "payload": null}
```

#### `wa_pair_code`
WhatsApp pairing code.
```json
{
  "type": "wa_pair_code",
  "payload": {"alias": "default", "code": "1234-5678"}
}
```

#### `wa_error`
WhatsApp error.
```json
{
  "type": "wa_error",
  "payload": {"alias": "default", "error": "Connection failed"}
}
```

#### `wa_event`
WhatsApp event notification.
```json
{
  "type": "wa_event",
  "payload": {"alias": "default", "type": "*events.Connected"}
}
```

#### `sandbox_result`
AI sandbox test result.
```json
{"type": "sandbox_result", "payload": "[gemini-2.5-flash] Rewritten text..."}
```

## 🔄 Connection State

### Heartbeat

The server sends periodic pings. Respond with pong to maintain connection:

```javascript
ws.onmessage = (event) => {
  if (event.data === 'ping') {
    ws.send('pong');
    return;
  }
  // Handle other messages
};
```

### Reconnection

```javascript
function connect() {
  const ws = new WebSocket('ws://localhost:8082/ws');
  
  ws.onclose = () => {
    console.log('Disconnected, reconnecting...');
    setTimeout(connect, 3000);
  };
}
```

## 📊 HTTP Endpoints

In addition to WebSocket, these HTTP endpoints are available:

| Method | Path | Description |
|--------|------|-------------|
| GET | `/` | Dashboard HTML |
| GET | `/media/:file` | Serve media files |
| GET | `/ws` | WebSocket upgrade |

---

Next: [TROUBLESHOOTING.md](TROUBLESHOOTING.md) - Common issues and solutions
