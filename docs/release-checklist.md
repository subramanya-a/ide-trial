# SafeCore Desktop Release Checklist

## Build

- Run `npm.cmd run build` from `app/frontend`
- Run `go test ./...` from `app`
- Run `.\build.cmd` from `app`
- Confirm the packaged binary exists at `app/build/bin/safecore-desktop.exe`

## Startup Validation

- Launch the packaged `.exe`
- Confirm the welcome screen opens before any workspace is loaded
- Confirm `Recent Workspaces`, `Open Workspace`, and `Create Workspace Root` are visible
- Confirm invalid or missing workspace paths show a clear error banner

## Workspace Validation

- Open an existing valid workspace folder
- Confirm `.safecore/workspace.json` exists after first open
- Confirm selecting a file instead of a folder is rejected with a clear message
- Confirm stale recent-workspace entries disappear after refresh or failed reopen

## Editing Flows

- Open a markdown document and verify editor, preview, and save all work
- Confirm `Ctrl+S` saves to disk without creating a Git commit
- Confirm external file changes reload clean files and prompt on dirty files

## Source Control

- Confirm the Source Control view loads branch, changes, diff, and history
- Confirm manual commit works only after files are saved
- Confirm restore returns a file to the last Git state

## Export

- Export the active page to PDF
- Export a page plus child pages to PDF
- Confirm the saved PDF opens successfully in a Windows PDF viewer

## Windows UX

- Confirm `dev.cmd` and `build.cmd` remain the supported local workflows
- Confirm the packaged `.exe` opens without needing PowerShell script execution
- Confirm window sizing, theme switching, and startup picker behavior feel stable
