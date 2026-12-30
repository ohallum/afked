# AFKed

**Game time is for gaming. Not catching up.** Life nerfed your game time. We buffed it. Built by sweaty no-lifers. For hardcore casuals. Your automatic gaming briefing for Windows. [AFKed.ai](https://afked.ai)

Install once. Just play. Launch a game and **While You Were AFK...** appears top-right with what you missed. Scroll, hit **Time to Play**, and get back to gaming. It closes on its own when the game exits.

- 100% free. No mandatory account. Runs entirely on your PC.
- Never touches your games: no injection, no memory reading, no automation.
- Lightweight and native: no browser engine, no runtime to install.

## Install (prototype)
1. Download `AFKed.exe` and double-click it.
   _Unsigned prototype: Windows SmartScreen may ask you to confirm ("More info → Run anyway")._
2. That's it. AFKed installs itself for your user (no admin), starts with Windows, and sits in the system tray as a purple icon. You'll see "You're set. Just play."
3. Launch any game: Steam, Epic, Battle.net, Riot, EA, Ubisoft, GOG, Rockstar, Xbox/Game Pass, or a DRM-free/indie game. **While You Were AFK...** appears top-right.

Tray menu: show briefing · preview a sample · start with Windows · unmute games · open data folder · quit.
Uninstall: Settings › Apps › AFKed › Uninstall (removes the program, startup entry and local data). `--portable` runs without installing.

## Develop
```bash
go test -race ./...                       # platform-neutral tests (any OS)
./scripts/build.sh                        # dist/AFKed.exe (cross-compiles from any OS)
go run ./cmd/afked-preview -out docs/design  # render overlay design to SVG
```
Requires Go 1.24+. No third-party modules.

## Docs
[Architecture](docs/ARCHITECTURE.md) · [ADRs](docs/adr/) · [Requirements](docs/REQUIREMENTS.md) · [Sources](docs/SOURCES.md) · [Testing](docs/TESTING.md) · [Progress](docs/PROGRESS.md) · [Brand (governing)](docs/spec/brand-afked.md) · [Earlier positioning spec](docs/spec/brand-positioning.md)
