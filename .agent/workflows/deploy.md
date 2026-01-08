---
description: How to deploy the Go implementation of TeleWhat Bridge
---

# Deployment Workflow (Go)

1. **Build Binary**:
   ```bash
   go build -o telewhat.exe ./cmd/telewhat/main.go
   ```
2. **Package**: Include `telewhat.exe`, `web/`, `bin/ffmpeg.exe`, and `config.json`.
3. **Run**: Execute `telewhat.exe` on the production server.
