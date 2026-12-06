# AFKed

**You Were AFK. We Weren't.** Your automatic gaming briefing for Windows. [AFKed.ai](https://afked.ai)

Install once. Just play. Launch a game and **While You Were AFK...** appears top-right with what you missed. Scroll, hit **Time to Play**, and get back to gaming. It closes on its own when the game exits.

- Free forever. No mandatory account. Runs entirely on your PC.
- Never touches your games: no injection, no memory reading, no automation.
- ~7 MB, no browser engine, no runtime to install.

## Try it (prototype)
1. Download `AFKed.exe`, put it somewhere permanent (e.g. `%LOCALAPPDATA%\Programs\AFKed\`), double-click.
   _Unsigned prototype: Windows SmartScreen may ask you to confirm ("More info → Run anyway")._
2. A purple icon appears in the system tray. Right-click it → **Preview a sample briefing**.
3. Launch any Steam or Epic game. Your briefing appears top-right.

Tray menu: show briefing · preview · start with Windows · unmute games · open data folder · quit.
Remove from startup: `AFKed.exe --uninstall`. Data lives in `%LOCALAPPDATA%\AFKed`.

## Develop
```bash
go test -race ./...                       # platform-neutral tests (any OS)
./scripts/build.sh                        # dist/AFKed.exe (cross-compiles from any OS)
go run ./cmd/afked-preview -out docs/design  # render overlay design to SVG
```
Requires Go 1.24+. No third-party modules.

## Docs
[Architecture](docs/ARCHITECTURE.md) · [ADRs](docs/adr/) · [Requirements](docs/REQUIREMENTS.md) · [Sources](docs/SOURCES.md) · [Testing](docs/TESTING.md) · [Progress](docs/PROGRESS.md) · [Brand (governing)](docs/spec/brand-afked.md) · [Earlier positioning spec](docs/spec/brand-positioning.md)
