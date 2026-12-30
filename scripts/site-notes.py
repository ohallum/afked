#!/usr/bin/env python3
"""Adds a release's public patch notes: prepends them to
site/marketing/changelog.json (the /whats-new/ page) and bumps the version
stamps on the home and download pages.
Usage: site-notes.py 0.36.0 "new:Line one" "fix:Line two" ..."""
import datetime, json, re, sys
v, items = sys.argv[1], sys.argv[2:]
log_p = "site/marketing/changelog.json"
log = json.load(open(log_p))
changes = [{"kind": k, "text": t} for k, t in (i.split(":", 1) for i in items)]
log = [e for e in log if e["version"] != v]
log.insert(0, {"version": v, "date": datetime.date.today().isoformat(), "changes": changes})
json.dump(log, open(log_p, "w"), indent=1, ensure_ascii=False)
open(log_p, "a").write("\n")
# The home page no longer lists release notes (R3, 2026-12-30): they live on
# /whats-new/ only. Bump the version stamps on the home and download pages.
for p, pats in (("site/marketing/project/Main.dc.html", [(r'data-site-version="[0-9.]+"', f'data-site-version="{v}"'), (r'Version [0-9.]+ ·', f'Version {v} ·')]),
                ("site/marketing/project/Download.dc.html", [(r'data-site-version="[0-9.]+"', f'data-site-version="{v}"'), (r'VERSION [0-9.]+ ·', f'VERSION {v} ·')])):
    s = open(p).read()
    for a, b in pats:
        s = re.sub(a, b, s, count=1)
    open(p, "w").write(s)
print(f"v{v}: {len(changes)} notes")
