---
description: How to set up the Go implementation of TeleWhat Bridge
---

# Setup Workflow (Go)

1. **Verify Go**: `go version` (1.22+).
2. **Install FFmpeg**: Ensure `bin/ffmpeg.exe` exists in the project root.
3. **Download Deps**:
   ```bash
   go mod tidy
   ```
4. **Configuration**: Edit `config.json` with your desired defaults.
