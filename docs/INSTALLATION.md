# TeleWhat Bridge - Installation Guide

Complete setup instructions for the TeleWhat Bridge.

## 📋 System Requirements

| Requirement | Minimum | Recommended |
|-------------|---------|-------------|
| **OS** | Windows 10, Linux, macOS | Windows 11, Ubuntu 22.04+ |
| **Go** | 1.22+ | 1.23+ |
| **RAM** | 512 MB | 2 GB |
| **Disk** | 500 MB | 2 GB (for media cache) |
| **Network** | Stable internet | Low-latency connection |

## 🔧 Prerequisites

### 1. Install Go

**Windows (PowerShell):**
```powershell
winget install GoLang.Go
```

**Linux:**
```bash
sudo apt update && sudo apt install golang-go
```

**macOS:**
```bash
brew install go
```

Verify installation:
```bash
go version
# Expected: go version go1.22.x ...
```

### 2. Install FFmpeg

Required for video processing and splitting.

**Windows:**
```powershell
# Download and place in bin/ffmpeg.exe
mkdir bin
Invoke-WebRequest -Uri "https://github.com/BtbN/FFmpeg-Builds/releases/download/latest/ffmpeg-master-latest-win64-gpl.zip" -OutFile ffmpeg.zip
Expand-Archive ffmpeg.zip -DestinationPath .
Move-Item ffmpeg-master-latest-win64-gpl/bin/ffmpeg.exe bin/
```

**Linux:**
```bash
sudo apt install ffmpeg
ln -s $(which ffmpeg) bin/ffmpeg
```

**macOS:**
```bash
brew install ffmpeg
ln -s $(which ffmpeg) bin/ffmpeg
```

### 3. Get Telegram API Credentials

1. Visit [my.telegram.org](https://my.telegram.org)
2. Log in with your phone number
3. Navigate to **API Development Tools**
4. Create a new application
5. Copy **App api_id** and **App api_hash**

### 4. Get Gemini API Key (Optional)

For AI features:
1. Visit [Google AI Studio](https://aistudio.google.com/apikey)
2. Create a new API key
3. Copy the key

## 📥 Installation Steps

### Step 1: Clone Repository

```powershell
git clone https://github.com/yourusername/tele_what_go.git
cd tele_what_go
```

### Step 2: Configure Environment

```powershell
# Copy example configuration
copy .env.example .env

# Edit with your credentials
notepad .env
```

Required `.env` contents:
```env
TG_APP_ID=12345678
TG_APP_HASH=abcdef1234567890abcdef1234567890
GEMINI_API_KEY=your_key_here  # Optional
```

### Step 3: Install Dependencies

```powershell
go mod tidy
```

### Step 4: First Run

```powershell
./run.ps1
```

Or manually:
```powershell
go run cmd/telewhat/main.go
```

### Step 5: Open Dashboard

Navigate to [http://localhost:8082](http://localhost:8082)

## 🔐 Authentication

### Telegram Login

1. Go to **Login** tab in dashboard
2. Enter your phone number (with country code)
3. Enter the code sent to your Telegram app
4. If 2FA enabled, enter your password

### WhatsApp Login

**Option A - QR Code:**
1. Click "Show QR Code"
2. Scan with WhatsApp mobile app

**Option B - Phone Pairing:**
1. Enter phone number
2. Get pairing code
3. Enter code in WhatsApp app settings

## 🔄 Updating

```powershell
git pull origin main
go mod tidy
./run.ps1
```

## 🗑️ Uninstalling

```powershell
# Stop the bridge
# Delete the directory
Remove-Item -Recurse -Force tele_what_go

# Remove session files (if stored elsewhere)
Remove-Item telegram.session
Remove-Item tele_what.db
```

## ❓ Common Installation Issues

### "go: command not found"
Add Go to your PATH:
```powershell
$env:Path += ";C:\Program Files\Go\bin"
```

### "ffmpeg: command not found"
Ensure FFmpeg is in `bin/ffmpeg.exe` or system PATH.

### Port 8082 already in use
```powershell
# Find and kill the process
netstat -ano | findstr :8082
taskkill /PID <PID> /F
```

---

Next: [CONFIGURATION.md](CONFIGURATION.md) - Detailed configuration guide
