# ADR-0003: Game detection strategy

Status: Accepted (2026-12-06)

## Decision (updated 2026-12-06: "any game on the PC")
Poll every 2 s (one Toolhelp snapshot + one HKCU registry read). Recognise a game, in order:
1. **Steam running flag** — `HKCU\Software\Valve\Steam\RunningAppID` (written by Steam itself).
2. **Launcher libraries (install-folder match)** — Steam (`libraryfolders.vdf`, `appmanifest_*.acf`), Epic (`*.item`), GOG (`HKLM\…\GOG.com\Games`), EA app/Origin (`HKLM\…\Electronic Arts`, `EA Games`), Ubisoft Connect (`HKLM\…\Ubisoft\Launcher\Installs`), Rockstar (`HKLM\…\Rockstar Games`), Battle.net and other publishers (Windows uninstall entries filtered by game publisher), Riot (`ProgramData\Riot Games\Metadata\*.product_settings.yaml`), Xbox app/Game Pass (`<drive>:\XboxGames\*\Content\MicrosoftGame.config`). Every installed game from these is supported with no curation. Library reads are refreshed every 15 min.
3. **Curated exe names** — catalog of popular games (League of Legends, VALORANT, Overwatch 2, WoW, Fortnite, Minecraft, Roblox, Genshin…) for launchers without readable libraries.
4. **Windows' own game list** — exe paths Windows Game Bar/Game Mode has recognised (`HKCU\System\GameConfigStore\Children\*\MatchedExeFullPath`).
5. **Engine evidence** — files next to the exe: Unity (`UnityPlayer.dll`, `<exe>_Data`), Unreal (`*-Win64-Shipping.exe`, `Engine`/`Content`), game SDKs (Steamworks, GOG Galaxy, EOS, Bink, FMOD, PhysX, DLSS/FSR/XeSS), or a launcher install folder in the path. Two pieces of evidence = game.
6. **One piece of evidence + fullscreen** — the process owns the foreground window and it is fullscreen (Windows reports a full-screen/D3D app, or the window covers the monitor).

Names for generic detections come from the exe's version resource (ProductName), else the install folder. Games bought outside Steam are mapped to their Steam app by name (catalog aliases, then installed Steam library), so they still get official Steam News.

Ignore lists (catalog) exclude helpers (crash handlers, anti-cheat services, redistributables, launchers) and Steam tools (Wallpaper Engine, SteamVR, runtimes, Proton).

A start or stop must persist for two consecutive polls. Image paths are looked up once per new PID. Libraries are rescanned every 15 min, or immediately (max once/min) when an unknown process appears under `steamapps/common`.

## Alternatives rejected
- WMI process events: COM-heavy, higher idle cost in practice, more failure modes.
- ETW / kernel callbacks / hooks: excessive privilege; anti-cheat risk.
- Window-title matching: brittle and localised.

## False-positive guards
116 known non-game exes ignored (browsers, video players, Discord, OBS, launchers and their helpers, overlays, editors, anti-cheat). Anything under `\Windows\` is never a game. Fullscreen alone never counts. A player can always "Mute this game".

## Consequences
Every major launcher is zero-configuration, and unknown/DRM-free games are recognised by engine evidence. Catalog exe names should still be verified against real installs.
