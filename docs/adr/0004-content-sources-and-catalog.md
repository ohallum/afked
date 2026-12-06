# ADR-0004: Content sources and catalog updates

Status: Accepted for prototype (2026-12-06); legal review pending before public launch

## Decision
- Sources are pluggable `Fetcher`s. Each must have an entry in `docs/SOURCES.md` showing it is commercially permitted before it can ship.
- **Launch source: Steam News (`ISteamNews/GetNewsForApp`)**, official developer announcements only (`feeds=steam_community_announcements`). Third-party press articles that Steam aggregates are excluded.
- We show title, a short cleaned excerpt (≤ 260 chars), source attribution and a link to the original. No full-text republication.
- Cache-first; background refresh only when the cache is > 20 min old; prefetch ≤ 12 recently played games every ~3 h ± 20% jitter, with 5–30 s between requests.
- The catalog ships embedded. **Future:** daily conditional GET of a signed `catalog.json` from static hosting (GitHub Releases/Pages or a CDN free tier), verified with an embedded Ed25519 public key. This needs a hosting account → founder decision.

## Consequences
Games not on Steam (Valorant, LoL, Fortnite, Minecraft, WoW) are recognised but show an honest "We're not tracking news for this game yet" state until a permitted source is approved for them.
