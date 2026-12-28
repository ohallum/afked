#!/usr/bin/env bash
# Builds the marketing site's screenshots (site/public/img) from a capture
# folder produced by cmd/afked-capture (genuine briefings, live sources,
# the app's own layout engine). Every embedded picture (publisher art,
# creator thumbnails) is blurred: they belong to their owners.
# Usage: scripts/marketing-images.sh <capture-dir> [out-dir]
# Needs: rsvg-convert, ImageMagick (convert), python3.
set -euo pipefail
cap="$1"; out="${2:-site/public/img}"
tmp="$(mktemp -d)"; trap 'rm -rf "$tmp"' EXIT
here="$(cd "$(dirname "$0")" && pwd)"
render() { # svg png
  python3 "$here/blur-svg-images.py" "$1" "$tmp/b.svg"
  rsvg-convert -z 2 "$tmp/b.svg" -o "$2"
}
declare -A hero=(
  [bnet-wow-forever]=wow-forever [steam-1938090]=call-of-duty [riot-lol]=league-of-legends
  [steam-271590]=gta-v [epic-fortnite]=fortnite [steam-730]=counter-strike-2
  [mojang-minecraft]=minecraft [steam-1245620]=elden-ring [steam-252490]=rust [jagex-osrs]=old-school-runescape)
for g in "${!hero[@]}"; do
  src="$cap/$g/window-440x750.svg"; [ -f "$src" ] || src="$cap/$g/overview-440.svg"
  [ -f "$src" ] || { echo "missing $g"; continue; }
  render "$src" "$tmp/h.png"
  convert "$tmp/h.png" -crop 880x1500+0+0 +repage "$out/afked-${hero[$g]}-real-briefing.png"
done
card() { # game kind out
  [ -f "$cap/$1/card-$2.svg" ] && render "$cap/$1/card-$2.svg" "$out/$3" || echo "no $2 card for $1"
}
card riot-lol catch-up afked-league-of-legends-edge.png
card epic-fortnite catch-up afked-fortnite-edge.png
# Call of Duty: Your Next Move when the game has one today, else its
# catch-up (never a card the app no longer shows).
if [ -f "$cap/steam-1938090/card-next-move.svg" ]; then card steam-1938090 next-move afked-call-of-duty-before-you-play.png
else card steam-1938090 catch-up afked-call-of-duty-before-you-play.png; fi
# Events and free rewards (founder, 2026-12-10: no patch notes twice on the
# site): the first shooter with a live events card.
for g in steam-1172470 bnet-overwatch2 steam-2767030 steam-1085660 steam-230410 steam-553850 steam-578080 steam-359550 steam-1938090 epic-fortnite riot-valorant steam-730; do
  if [ -f "$cap/$g/card-events.svg" ]; then render "$cap/$g/card-events.svg" "$out/afked-events.png"; echo "events card: $g"; break; fi
done
vsrc="$cap/bnet-wow-forever/window-videos-760x720.svg"; [ -f "$vsrc" ] || vsrc="$cap/bnet-wow-forever/tab-videos-760.svg"
if [ -f "$vsrc" ]; then
  render "$vsrc" "$tmp/v.png"
  convert "$tmp/v.png" -crop 1520x1440+0+0 +repage "$out/afked-videos-tab.png"
fi
# Call of Duty: its tab row has no Tavern (founder/marketing R1, 2026-12-28;
# WoW Forever can return once v0.95.1 removes the tab).
tsrc="$cap/steam-1938090/window-toolkit-760x720.svg"
if [ -f "$tsrc" ]; then
  render "$tsrc" "$tmp/t.png"
  convert "$tmp/t.png" -crop 1520x1440+0+0 +repage "$out/afked-toolkit.png"
fi
asrc="$cap/bnet-wow-forever/window-arcade-560x980.svg"
if [ -f "$asrc" ]; then
  render "$asrc" "$tmp/a.png"
  cp "$tmp/a.png" "$out/afked-arcade.png"
fi
rsrc="$cap/bnet-wow-forever/window-raid-560x980.svg"
if [ -f "$rsrc" ]; then
  render "$rsrc" "$tmp/r.png"
  cp "$tmp/r.png" "$out/afked-raid.png"
fi
# Adaptive Menus: each game's own tab row, from its 760 px window (header,
# tabs and the top of Discover). WoW joins once The Tavern tab is gone.
declare -A menu=([steam-1938090]=call-of-duty [riot-lol]=league-of-legends [ggg-poe2]=path-of-exile-2 [steam-271590]=gta-v [mojang-minecraft]=minecraft [steam-730]=counter-strike-2)
for g in "${!menu[@]}"; do
  msrc="$cap/$g/window-menu-760x720.svg"
  [ -f "$msrc" ] || { echo "no menu window for $g"; continue; }
  render "$msrc" "$tmp/m.png"
  convert "$tmp/m.png" -crop 1520x760+0+0 +repage "$out/afked-${menu[$g]}-menu.png"
done
"$here/hero-changes.sh" "$cap" "$out" || echo "hero picker failed; hero unchanged"
python3 "$(dirname "$0")/site-graphics.py" "$(dirname "$out")" --webp-only
echo "marketing images written to $out"
