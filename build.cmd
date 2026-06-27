@echo off
setlocal
cd /d "%~dp0"
go run github.com/wailsapp/wails/v2/cmd/wails@latest build
