#!/usr/bin/env python3
"""Adds a release's public patch notes: prepends them to
site/marketing/changelog.json (the /whats-new/ page) and puts them on the
home page's patch notes (Main.dc.html), replacing the previous version's lines and number.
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
p = "site/marketing/project/Main.dc.html"
s = open(p).read()
sec = s.index('<section id="patch-notes"')
i = s.index("<ul>", sec) + len("<ul>")
j = s.index("</ul>", i)
lines = "\n" + "".join(f'<li>{c["text"]}</li>\n' for c in changes)
s = s[:i] + lines + s[j:]
s = re.sub(r'(<div class="ver"><span>)Version [0-9.]+(</span>)', r'\g<1>Version ' + v + r'\g<2>', s, count=1)
open(p, "w").write(s)
print(f"v{v}: {len(changes)} notes")
