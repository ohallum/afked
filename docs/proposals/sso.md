# Proposal: Discord sign-in (required since 2026-12-30)

> **Decision, 2026-12-30 (founder via Head of Marketing):** sign-in is **required** for everyone, Discord only, `identify` scope only, local profile, no email or extra data stored. It replaces the "optional" premise below, which is kept as history. Build after v0.95.2 is cut, before the Microsoft Store submission.

Status: **Awaiting founder decision** (requested 2026-12-06)

## Constraints it must respect
- ~~Optional, never mandatory: AFKed must work fully with no account.~~ Superseded 2026-12-30: required Discord sign-in.
- No backend we pay to scale: no user database, no auth server.
- Privacy by design: nothing about play history leaves the PC unless the player chooses a feature that needs it.

## How it can work at near-zero cost
Desktop OAuth 2.0 **authorization code + PKCE** with a loopback redirect (`http://127.0.0.1:<random port>`), the standard pattern for installed apps. The browser opens the provider's sign-in page; AFKed receives the code locally and stores tokens in Windows Credential Manager (DPAPI-protected). No AFKed server is involved.
- **Google:** supports this flow for desktop clients with `openid email profile`.
- **Discord:** to confirm whether its token exchange works for a public desktop client without a client secret. If it needs a secret, we'd need a tiny token-exchange function, which is the only possible hosted piece (free tier, scales by sign-ins, not usage).

## What sign-in could unlock (pick what matters)
| Feature | Needs sign-in? | Cost/infra |
|---|---|---|
| Show your name/avatar in AFKed | Yes | None |
| "Send this to your squad": share a story to Discord | No (share link / Discord's own share works without login) | None |
| Sync settings & muted games across PCs | Yes (e.g. store in the user's own Google Drive app folder) | None to us; Google may require app verification |
| Friends' games / squad activity | Yes, plus a server to match friends | Breaks zero-infra rule; not recommended now |
| Discord Rich Presence ("Catching up in AFKed") | No (local Discord IPC) | None; arguably off-brand |

## What I need from you
1. Which features above sign-in should unlock (that decides the scopes).
2. Discord Developer and Google Cloud OAuth client registrations under an AFKed account (credentials: only you can create them). Google requires a privacy policy URL and app verification before public launch.
