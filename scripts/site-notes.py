#!/usr/bin/env python3
"""Adds a release's public patch notes: prepends them to
site/marketing/changelog.json (the /whats-new/ page) and puts them on the
home page card (Main.dc.html), replacing the previous version's lines.
Usage: site-notes.py 0.36.0 "new:Line one" "fix:Line two" ..."""
import datetime, json, sys
v, items = sys.argv[1], sys.argv[2:]
log_p = "site/marketing/changelog.json"
log = json.load(open(log_p))
changes = [{"kind": k, "text": t} for k, t in (i.split(":", 1) for i in items)]
log = [e for e in log if e["version"] != v]
log.insert(0, {"version": v, "date": datetime.date.today().isoformat(), "changes": changes})
json.dump(log, open(log_p, "w"), indent=1, ensure_ascii=False)
open(log_p, "a").write("\n")
p = "site/marketing/project/Main.dc.html"
s = open(p).read()
tag = '<div style="margin-top: 14px; display: flex; flex-direction: column; gap: 8px; font-size: 15px">'
i = s.index(tag) + len(tag)
j = s.index('</div>', i)  # the card ends after its notes (no link: founder, 2026-12-10)
lines = "\n" + "".join(f'<span><b style="color: #34D399">{"✓" if c["kind"] == "fix" else "▲"}</b> {c["text"]}</span>\n' for c in changes)
open(p, "w").write(s[:i] + lines + s[j:])
print(f"v{v}: {len(changes)} notes")
