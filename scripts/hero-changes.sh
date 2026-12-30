#!/usr/bin/env bash
# Picks the site hero's screenshots (founder, 2026-12-07: "focus on what has
# changed in the game"; "under overview"). From a capture folder, every
# game whose Overview leads with an official LATEST PATCH card (buffs, nerfs,
# numbers, fixes in AFKed's words) is rendered; the first 10 in priority
# order become site/public/img/hero.json, which cmd/siteexport uses for
# the hero cycle. Games without a fresh official patch are skipped, so the
# hero never falls back to article headlines.
# Usage: scripts/hero-changes.sh <capture-dir> [out-dir]
set -euo pipefail
cap="$1"; out="${2:-site/public/img}"
here="$(cd "$(dirname "$0")" && pwd)"
tmp="$(mktemp -d)"; trap 'rm -rf "$tmp"' EXIT
# priority: capture dir | file slug | display name
games=(
  "riot-lol|league-of-legends|League of Legends"
  "steam-1938090|call-of-duty|Call of Duty"
  "steam-730|counter-strike-2|Counter-Strike 2"
  "riot-valorant|valorant|VALORANT"
  "steam-1245620|elden-ring|Elden Ring"
  "steam-2767030|marvel-rivals|Marvel Rivals"
  "steam-1172470|apex-legends|Apex Legends"
  "steam-570|dota-2|Dota 2"
  "bnet-overwatch2|overwatch-2|Overwatch 2"
  "steam-553850|helldivers-2|Helldivers 2"
  "steam-578080|pubg|PUBG: Battlegrounds"
  "steam-359550|rainbow-six-siege|Rainbow Six Siege"
  "steam-252950|rocket-league|Rocket League"
  "steam-1085660|destiny-2|Destiny 2"
  "steam-230410|warframe|Warframe"
  "steam-381210|dead-by-daylight|Dead by Daylight"
  "ggg-poe2|path-of-exile-2|Path of Exile 2"
  "bnet-diablo4|diablo-iv|Diablo IV"
  "steam-2246340|monster-hunter-wilds|Monster Hunter Wilds"
  "steam-1086940|baldurs-gate-3|Baldur's Gate 3"
  "steam-1623730|palworld|Palworld"
  "steam-2073850|the-finals|THE FINALS"
)
json="["; n=0
for row in "${games[@]}"; do
  IFS='|' read -r dir slug name <<<"$row"
  # The Overview, which leads with a new official patch (v0.24.1).
  svg="$cap/$dir/overview-440.svg"
  # A new patch shows as the LATEST PATCH card or, since the Intelligence
  # 2.0 catch-up, a "New patch" row (debug pass 2026-12-10: only matching
  # the card kept the hero stale for several releases).
  # HERO_FORCE="riot-lol steam-381210": recapture these from the current
  # app even without a fresh balance patch (Head of Marketing R2: the Dec 14
  # captures still showed the old tab names).
  if [[ " ${HERO_FORCE:-} " != *" $dir "* ]]; then
    [ -f "$svg" ] && grep -Eq "LATEST PATCH|New patch|NEW PATCH|Official patch" "$svg" || continue
    # Only patches with real balance changes (buffs/nerfs), never fix-only or
    # announcement posts: the hero sells "what changed".
    grep -Eq "Buffed: |Nerfed: |[0-9]+ (buff|nerf)s?" "$svg" || continue
  fi
  [ -f "$svg" ] || [ -f "$cap/$dir/window-440x750.svg" ] || continue
  # Render the real-size window (bottom bar and Time to Play included).
  win="$cap/$dir/window-440x750.svg"; [ -f "$win" ] || win="$svg"
  # The hero sells "what you missed": never a window that says there is
  # nothing to catch up on, even when forced (HoM R3: Marvel Rivals said
  # "Nothing to catch up on since you last played").
  grep -q "Nothing to catch up on" "$win" && continue
  python3 "$here/blur-svg-images.py" "$win" "$tmp/b.svg"
  rsvg-convert -z 2 "$tmp/b.svg" -o "$tmp/h.png"
  convert "$tmp/h.png" -crop 880x1500+0+0 +repage "$out/afked-$slug-whats-changed.png"
  [ $n -gt 0 ] && json+=","
  json+="{\"name\":\"$name\",\"img\":\"/img/afked-$slug-whats-changed.png\"}"
  n=$((n+1)); [ $n -ge 10 ] && break
done
json+="]"
if [ $n -ge 1 ]; then echo "$json" > "$out/hero.json"; echo "hero: $n games"; else echo "hero: no official patches captured; keeping the current hero.json"; fi
