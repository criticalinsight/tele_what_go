# TeleWhat Bridge - Troubleshooting Guide

Solutions to common issues encountered with the TeleWhat Bridge.

## 🔴 Connection Issues

### Dashboard Won't Load (Connection Refused)

**Symptoms:**
- `localhost refused to connect`
- `ERR_CONNECTION_REFUSED`

**Solutions:**

1. **Wait for compilation** - First run takes 30-60 seconds
   ```powershell
   # Check if process is running
   Get-Process | Where-Object {$_.ProcessName -like "*go*"}
   ```

2. **Check port availability**
   ```powershell
   netstat -ano | findstr :8082
   ```

3. **Restart the bridge**
   ```powershell
   # Kill existing process
   taskkill /IM "telewhat.exe" /F
   ./run.ps1
   ```

### WebSocket Disconnecting

**Symptoms:**
- WS indicator flashing red
- Real-time updates not working

**Solutions:**

1. Check browser console for errors
2. Disable browser extensions (ad blockers)
3. Try a different browser
4. Check firewall settings

---

## 📱 Telegram Issues

### "offset_peer is nil" Error

**Symptoms:**
```
TG Discovery Error: unable to encode messages.getDialogs: field offset_peer is nil
```

**Solution:**
This was fixed in the latest version. Update your code:
```powershell
git pull origin main
./run.ps1
```

### Telegram Login Fails

**Symptoms:**
- "phone callback missing"
- "code callback missing"

**Solutions:**

1. Enter phone number with country code: `+1234567890`
2. Wait for code in Telegram app
3. If 2FA enabled, enter password when prompted

### Telegram Session Expired

**Symptoms:**
- `AUTH_KEY_UNREGISTERED`
- `SESSION_REVOKED`

**Solution:**
```powershell
# Delete session file
Remove-Item telegram.session
./run.ps1
# Re-authenticate
```

### Channels Not Appearing

**Symptoms:**
- Empty channel list in Configuration

**Solutions:**

1. Ensure you're a member of the channels
2. Try refreshing (click "Refresh" button)
3. Check Telegram client logs

---

## 📲 WhatsApp Issues

### QR Code Not Showing

**Symptoms:**
- Blank QR code area
- Loading indefinitely

**Solutions:**

1. Use phone pairing instead
2. Check WebSocket connection (WS indicator)
3. Restart the bridge

### WhatsApp Disconnects Frequently

**Symptoms:**
- `connection closed`
- Session expires often

**Solutions:**

1. Keep your phone connected to internet
2. Don't log out from phone
3. Check safety settings (rate limits)

### "No WA client available"

**Symptoms:**
- Forwarding fails
- Error in logs

**Solution:**
```powershell
# Re-authenticate WhatsApp
# Go to Login tab and pair again
```

### Media Upload Fails

**Symptoms:**
- Images/videos not forwarding
- `upload error`

**Solutions:**

1. Check file size (max 16MB for images, 64MB for videos)
2. Verify media format is supported
3. Check disk space in `tmp/` folder

---

## 🤖 AI Issues

### AI Not Processing

**Symptoms:**
- `AI Client not initialized`
- Raw text forwarded without processing

**Solution:**
1. Verify Gemini API key in Configuration
2. Enable AI toggle
3. Save configuration

### AI Rate Limited

**Symptoms:**
- `429 Too Many Requests`
- AI processing failing intermittently

**Solutions:**

1. Wait 60 seconds (rate limit reset)
2. Upgrade Gemini API quota
3. Reduce message frequency

### Wrong AI Model

**Symptoms:**
- Using fallback model unexpectedly

**Solution:**
Set `specific_model` in route configuration to force a model.

---

## 🎬 Media Issues

### Videos Not Splitting

**Symptoms:**
- Long videos failing to forward
- `ffmpeg not found`

**Solutions:**

1. Ensure FFmpeg is in `bin/ffmpeg.exe`
2. Check FFmpeg version:
   ```powershell
   .\bin\ffmpeg.exe -version
   ```

### Media Gallery Empty

**Symptoms:**
- No thumbnails in Gallery tab

**Solutions:**

1. Check `tmp/` folder exists
2. Verify disk space
3. Forward a test media message

### Corrupted Media

**Symptoms:**
- Broken images/videos
- Incomplete downloads

**Solution:**
```powershell
# Clear media cache
Remove-Item tmp\* -Force
```

---

## 🛡️ Safety Issues

### Messages Blocked by Safety

**Symptoms:**
- `Safety Block` in logs
- Messages not forwarding

**Solutions:**

1. Check token availability in Safety Monitor
2. Wait for token refill
3. Adjust safety limits:
   ```json
   {"max_tokens": 10, "daily_limit": 100}
   ```

### Cooldown Activated

**Symptoms:**
- All forwarding stopped
- `in_cooldown: true`

**Solution:**
Wait for cooldown to expire (default 30 minutes), or restart the bridge to reset.

### Sleep Mode Active

**Symptoms:**
- No forwarding during night hours

**Solution:**
Adjust sleep hours in Configuration or disable:
```json
{"sleep_start_hour": 0, "sleep_end_hour": 0}
```

---

## 💾 Database Issues

### Database Locked

**Symptoms:**
- `database is locked`
- Configuration not saving

**Solutions:**

1. Ensure only one instance is running
2. Close any SQLite viewers
3. Restart the bridge

### Corrupted Database

**Symptoms:**
- Application won't start
- SQLite errors

**Solution:**
```powershell
# Backup and reset
Move-Item tele_what.db tele_what.db.corrupt
./run.ps1
# Reconfigure routes
```

---

## 🔧 Performance Issues

### High Memory Usage

**Symptoms:**
- Process using >1GB RAM

**Solutions:**

1. Clear media cache:
   ```powershell
   Remove-Item tmp\* -Force
   ```
2. Reduce history retention
3. Restart periodically

### Slow Forwarding

**Symptoms:**
- Messages delayed significantly

**Solutions:**

1. Check network latency
2. Reduce AI processing (disable if not needed)
3. Check safety rate limits

---

## 📋 Diagnostic Commands

### Check Running Process
```powershell
Get-Process | Where-Object {$_.ProcessName -like "*telewhat*" -or $_.CommandLine -like "*telewhat*"}
```

### Check Port Usage
```powershell
netstat -ano | findstr :8082
```

### Check Logs
```powershell
# Logs are printed to stdout
# Run without ./run.ps1 to see all output
go run cmd/telewhat/main.go
```

### Test Telegram Connection
```powershell
# Check session file
Test-Path telegram.session
Get-Item telegram.session
```

### Test Database
```powershell
# Open with SQLite
sqlite3 tele_what.db ".tables"
```

---

## 🆘 Getting Help

If issues persist:

1. Check GitHub Issues
2. Enable debug mode: `DEBUG=true`
3. Collect logs and report

---

Next: [CONTRIBUTING.md](CONTRIBUTING.md) - How to contribute
