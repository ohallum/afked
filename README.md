# GameIntel

**Less Searching. More Gaming.** Your automatic gaming briefing for Windows.

Install once. Launch a game. A compact briefing appears in the top-right with what happened while you were gone. Click **Caught Up. Let's Play.** and play. It closes on its own when the game exits.

- Free, no account, runs entirely on your PC.
- Never touches your games: no injection, no memory reading, no automation.
- ~7 MB, no browser engine, no runtime to install.

## Try it (prototype)
1. Download `GameIntel.exe`, put it somewhere permanent (e.g. `%LOCALAPPDATA%\Programs\GameIntel\`), double-click.
   _Unsigned prototype: Windows SmartScreen may ask you to confirm ("More info → Run anyway")._
2. A purple icon appears in the system tray. Right-click it → **Preview a sample briefing**.
3. Launch any Steam or Epic game. Your briefing appears top-right.

Tray menu: show briefing · preview · start with Windows · unmute games · open data folder · quit.
Remove from startup: `GameIntel.exe --uninstall`. Data lives in `%LOCALAPPDATA%\GameIntel`.

## Develop
```bash
go test -race ./...                       # platform-neutral tests (any OS)
./scripts/build.sh                        # dist/GameIntel.exe (cross-compiles from any OS)
go run ./cmd/gi-preview -out docs/design  # render overlay design to SVG
```
Requires Go 1.24+. No third-party modules.

## Docs
[Architecture](docs/ARCHITECTURE.md) · [ADRs](docs/adr/) · [Requirements](docs/REQUIREMENTS.md) · [Sources](docs/SOURCES.md) · [Testing](docs/TESTING.md) · [Progress](docs/PROGRESS.md) · [Brand spec](docs/spec/brand-positioning.md)
