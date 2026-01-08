# tele_what_go/run.ps1
$env:Path = [System.Environment]::GetEnvironmentVariable("Path", "Machine") + ";" + [System.Environment]::GetEnvironmentVariable("Path", "User")

Write-Host "Updating dependencies..."
go mod tidy

Write-Host "Starting Bridge (cmd/telewhat)..."
go run cmd/telewhat/main.go
