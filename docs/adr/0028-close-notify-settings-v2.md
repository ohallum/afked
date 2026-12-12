# ADR 0028: close behaviour, the notification gate and settings schema 2

Date: 2026-12-12 · Status: accepted (v0.71.0, P0.7–P0.9)

## Context
v0.70 hid AFKed silently on X with no setting and no hint, called the tray
item "Exit AFKed", let pulses and sounds play over fullscreen games with
no quiet hours or caps, said "No account, no ads" while sponsored picks
were on with no visible toggle, and kept most settings implied by code
(keys tagged omitempty), so a new build could flip a choice silently.

## Decision
- **Close matrix.** `onClose` (X, Alt+F4, taskbar close): tray (default),
  pill, quit. `onTimeToPlay`: pill (default), tray, quit; v0.70's "Close
  AFKed" migrates to tray. Esc with nothing open and "-" always go to the
  small icon and never quit. The hotkey always toggles overlay ⇄ small icon.
  Tray menu: "Quit AFKed". Settings opens with a status row ("AFKed is
  running in the tray · version · Watching for games") and a Quit button.
- **One-time tray hint (N1).** The first time the player's action sends
  AFKed to the tray, a tray balloon says it's still running and how to
  find it. Never over a game (it waits, without being used up); once ever
  (`state.hints.trayMinimizeShownAt`); "Reset tips" clears it; choosing
  the tray in Settings counts as knowing.
- **Notification gate.** Every pulse, teaser and sound passes
  `notify.Decide`: denied over a fullscreen or borderless window in front,
  in Focus Assist / Do Not Disturb / presentation mode, in the player's
  quiet hours (default off, 22:00–08:00, may cross midnight), or past the
  hourly cap (Low 2, Normal 4, No limit; at most one pulse per 10 min).
  Denied means the small icon's count updates and nothing animates or
  plays. The sound plays at most once per 15 min. "Never interrupt a
  fullscreen game" is shown, locked on.
- **Settings schema 2.** `schemaVersion` 2 and every key written
  explicitly (no omitempty), migrated once with a backup first:
  maxHeightPct > 80 → 80, fullscreen reminder on, the new keys at their
  defaults. The handoff's nested v2 shape is **not** adopted: the flat
  keys stay, because an older build reading a reshaped file would lose
  every setting. The same reason as ADR 0027.
- **Sponsored.** A visible "Show sponsored picks" toggle (Privacy & data),
  and the About copy now says they are labeled and can be turned off.

## Not built
- Post-session recap (N5): dropped by the founder (2026-12-12: "We don't need an end of session summary when you exit a game").

## Deferred (reported in the release)
Delivering held-back notifications as one batch
when the gate opens, pause durations in the tray, the Settings search box
and the "Manage games" list.

## Tests
`app:TestTrayHintOnce`, `app:TestNotifyGateSettings`, `notify:TestNotificationGate`,
`store:TestSettingsV2Migration`, `layout:TestPrivacyCopyMatchesSponsorSetting`.
