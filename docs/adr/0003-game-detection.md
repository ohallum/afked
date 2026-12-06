# ADR-0003: Game detection strategy

Status: Accepted (2026-12-06)

## Decision
Poll every 2 s (one Toolhelp snapshot + one HKCU registry read). Recognise a game, in order:
1. **Steam running flag** — `HKCU\Software\Valve\Steam\RunningAppID` (written by Steam itself).
2. **Install-directory match** — a process's image path is inside a Steam library app folder (`libraryfolders.vdf` + `appmanifest_*.acf`) or an Epic install (`*.item` manifests). This auto-supports every installed Steam/Epic game with no curation.
3. **Curated exe names** — for launchers without readable libraries (Riot, Battle.net, Minecraft, standalone).

Ignore lists (catalog) exclude helpers (crash handlers, anti-cheat services, redistributables, launchers) and Steam tools (Wallpaper Engine, SteamVR, runtimes, Proton).

A start or stop must persist for two consecutive polls. Image paths are looked up once per new PID. Libraries are rescanned every 15 min, or immediately (max once/min) when an unknown process appears under `steamapps/common`.

## Alternatives rejected
- WMI process events: COM-heavy, higher idle cost in practice, more failure modes.
- ETW / kernel callbacks / hooks: excessive privilege; anti-cheat risk.
- Window-title matching: brittle and localised.

## Consequences
Zero-configuration for Steam and Epic libraries. Non-Steam/Epic games need catalog entries (exe names should be verified against real installs).
