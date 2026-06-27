SafeCore Desktop must be run and built with Wails commands.

Do not use plain:
  go build

Use one of these instead from this folder:
  go run github.com/wailsapp/wails/v2/cmd/wails@latest dev
  go run github.com/wailsapp/wails/v2/cmd/wails@latest build

Recommended Windows wrappers:
  .\dev.cmd
  .\build.cmd

Optional PowerShell helpers:
  .\dev.ps1
  .\build.ps1

Why:
Wails injects required build tags and packaging behavior that a raw Go build does not provide.
