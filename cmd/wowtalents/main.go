// Command wowtalents builds AFKed's static WoW (Retail) talent data from
// Blizzard's official Game Data API (CI only, never on players' PCs;
// ADR-0023). Blizzard Developer API terms: data refreshed at least every
// 30 days (weekly here), Blizzard credited as the source, personal use in
// the app, no use in advertising.
//
//	BLIZZARD_CLIENT_ID / BLIZZARD_CLIENT_SECRET (GitHub secrets)
//	go run ./cmd/wowtalents -probe -out probe.md   (structure report)
//	go run ./cmd/wowtalents -out site/public/data/wow-talents.json
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"
)

var client = &http.Client{Timeout: 30 * time.Second}

func main() {
	probe := flag.Bool("probe", false, "write a structure report instead of the data file")
	nsProbe := flag.Bool("probe-ns", false, "report which namespaces have talent data (Forever / Classic)")
	out := flag.String("out", "wow-talents.json", "output file")
	region := flag.String("region", "us", "API region")
	edition := flag.String("edition", "", `"" = Retail, "forever" = WoW Forever`)
	itemsFrom := flag.String("items", "", "write item data (stats, icons) for the gear IDs in this wow-builds.json instead of talents")
	flag.Parse()
	// Trim: values pasted into GitHub secrets often carry a trailing newline.
	id, secret := strings.TrimSpace(os.Getenv("BLIZZARD_CLIENT_ID")), strings.TrimSpace(os.Getenv("BLIZZARD_CLIENT_SECRET"))
	if id == "" || secret == "" {
		fail(fmt.Errorf("BLIZZARD_CLIENT_ID / BLIZZARD_CLIENT_SECRET not set"))
	}
	tok, err := token(id, secret)
	if err != nil {
		fail(err)
	}
	if *nsProbe {
		probeNamespaces(tok, *region)
		return
	}
	api := fmt.Sprintf("https://%s.api.blizzard.com", *region)
	ns := "static-" + *region
	if *edition != "" {
		ns = "static-" + *edition + "-" + *region
	}
	get := func(path string, v any) error {
		u := path
		if !strings.HasPrefix(u, "http") {
			u = api + path
		}
		add := func(k, v string) {
			if !strings.Contains(u, k+"=") {
				sep := "?"
				if strings.Contains(u, "?") {
					sep = "&"
				}
				u += sep + k + "=" + v
			}
		}
		add("namespace", ns)
		add("locale", "en_US")
		b, err := withRetry(func() (int, []byte, error) {
			req, _ := http.NewRequest("GET", u, nil)
			req.Header.Set("Authorization", "Bearer "+tok)
			resp, err := client.Do(req)
			if err != nil {
				return 0, nil, err
			}
			defer resp.Body.Close()
			body, _ := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
			return resp.StatusCode, body, nil
		}, time.Sleep)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		time.Sleep(60 * time.Millisecond) // far under 36,000/hour
		return json.Unmarshal(b, v)
	}
	if *itemsFrom != "" {
		// Items and the journal the edition's namespace lacks are tried in
		// Classic's (most WoW Forever loot is Classic's); each says which.
		fallback := []string{"static-classic1x-" + *region, "static-classic-" + *region}
		if err := writeItems(get, *itemsFrom, *edition, *out, fallback); err != nil {
			fail(err)
		}
		return
	}
	var index map[string]any
	if err := get("/data/wow/talent-tree/index", &index); err != nil {
		fail(err)
	}
	if *probe {
		var md strings.Builder
		md.WriteString("# Blizzard talent-tree API probe\n\n## index keys\n\n")
		keys(&md, index, 0)
		// One spec tree in full (keys and a sample).
		if specs, ok := index["spec_talent_trees"].([]any); ok && len(specs) > 0 {
			first := specs[0].(map[string]any)
			href := first["key"].(map[string]any)["href"].(string)
			var tree map[string]any
			if err := get(href, &tree); err != nil {
				fmt.Fprintf(&md, "\nerror: %v\n", err)
			} else {
				md.WriteString("\n## first spec tree: " + fmt.Sprint(first["name"]) + "\n\n")
				keys(&md, tree, 0)
				j, _ := json.MarshalIndent(tree, "", " ")
				s := string(j)
				if len(s) > 12000 {
					s = s[:12000]
				}
				md.WriteString("\n```json\n" + s + "\n```\n")
			}
			fmt.Fprintf(&md, "\n%d spec trees in the index\n", len(specs))
			if cts, ok := index["class_talent_trees"].([]any); ok && len(cts) > 0 {
				var ct map[string]any
				if err := get(cts[0].(map[string]any)["key"].(map[string]any)["href"].(string), &ct); err == nil {
					md.WriteString("\n## first class tree\n\n")
					keys(&md, ct, 0)
				}
			}
		}
		write(*out, md.String())
		return
	}
	if *edition == "forever" {
		fd, err := buildForever(index, get)
		if err != nil {
			fail(err)
		}
		b, _ := json.Marshal(fd)
		write(*out, string(b))
		return
	}
	data, err := build(index, get)
	if err != nil {
		fail(err)
	}
	b, _ := json.Marshal(data)
	write(*out, string(b))
	fmt.Fprintf(os.Stderr, "wowtalents: %d specs, %d nodes, %d bytes\n", len(data.Specs), len(data.Nodes), len(b))
}

func keys(md *strings.Builder, v any, depth int) {
	if depth > 4 {
		return
	}
	switch x := v.(type) {
	case map[string]any:
		ks := make([]string, 0, len(x))
		for k := range x {
			ks = append(ks, k)
		}
		sort.Strings(ks)
		for _, k := range ks {
			fmt.Fprintf(md, "%s- %s (%T)\n", strings.Repeat("  ", depth), k, x[k])
			keys(md, x[k], depth+1)
		}
	case []any:
		if len(x) > 0 {
			fmt.Fprintf(md, "%s- [%d items] first:\n", strings.Repeat("  ", depth), len(x))
			keys(md, x[0], depth+1)
		}
	}
}

func token(id, secret string) (string, error) {
	req, _ := http.NewRequest("POST", "https://oauth.battle.net/token", strings.NewReader(url.Values{"grant_type": {"client_credentials"}}.Encode()))
	req.SetBasicAuth(id, secret)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var t struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&t); err != nil || t.AccessToken == "" {
		return "", fmt.Errorf("token: HTTP %d", resp.StatusCode)
	}
	return t.AccessToken, nil
}

func write(p, s string) {
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "wowtalents:", err)
	os.Exit(1)
}

// probeNamespaces: which static namespaces answer which talent endpoints
// (status and top-level keys only; no data is printed or stored).
func probeNamespaces(tok, region string) {
	nss := []string{"static-forever-" + region, "static-classic1x-" + region, "static-classic-" + region, "static-" + region}
	paths := []string{"/data/wow/talent/index", "/data/wow/talent-tree/index", "/data/wow/talent/130437", "/data/wow/talent/141297", "/data/wow/playable-class/index", "/data/wow/playable-specialization/index", "/data/wow/spell/130437"}
	for _, ns := range nss {
		for _, p := range paths {
			u := fmt.Sprintf("https://%s.api.blizzard.com%s?namespace=%s&locale=en_US", region, p, ns)
			req, _ := http.NewRequest("GET", u, nil)
			req.Header.Set("Authorization", "Bearer "+tok)
			resp, err := client.Do(req)
			if err != nil {
				fmt.Printf("%s %s: %v\n", ns, p, err)
				continue
			}
			b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
			resp.Body.Close()
			var m map[string]any
			json.Unmarshal(b, &m)
			var ks []string
			for k, v := range m {
				switch x := v.(type) {
				case []any:
					ks = append(ks, fmt.Sprintf("%s[%d]", k, len(x)))
				case string:
					if k == "name" || k == "description" {
						if len(x) > 60 {
							x = x[:60]
						}
						ks = append(ks, k+"="+x)
					} else {
						ks = append(ks, k)
					}
				default:
					ks = append(ks, k)
				}
			}
			sort.Strings(ks)
			fmt.Printf("%s %s: HTTP %d %s\n", ns, p, resp.StatusCode, strings.Join(ks, " "))
			time.Sleep(80 * time.Millisecond)
		}
	}
}
