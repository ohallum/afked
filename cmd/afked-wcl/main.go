// Command afked-wcl talks to the Warcraft Logs v2 public API (client
// credentials; WCL_CLIENT_ID / WCL_CLIENT_SECRET from CI secrets only).
// -probe dumps what the API returns, to design the talent-build job.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

var client = &http.Client{Timeout: 40 * time.Second}

func token(host string) (string, error) {
	id, sec := os.Getenv("WCL_CLIENT_ID"), os.Getenv("WCL_CLIENT_SECRET")
	if id == "" || sec == "" {
		return "", fmt.Errorf("WCL_CLIENT_ID / WCL_CLIENT_SECRET not set")
	}
	req, _ := http.NewRequest("POST", "https://"+host+"/oauth/token", strings.NewReader(url.Values{"grant_type": {"client_credentials"}}.Encode()))
	req.SetBasicAuth(id, sec)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	var t struct {
		AccessToken string `json:"access_token"`
	}
	if resp.StatusCode != 200 || json.Unmarshal(b, &t) != nil || t.AccessToken == "" {
		return "", fmt.Errorf("token %s: HTTP %d %s", host, resp.StatusCode, trunc(string(b), 200))
	}
	return t.AccessToken, nil
}

func gql(host, tok, q string, vars map[string]any) ([]byte, error) {
	body, _ := json.Marshal(map[string]any{"query": q, "variables": vars})
	req, _ := http.NewRequest("POST", "https://"+host+"/api/v2/client", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return b, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return b, nil
}

func trunc(s string, n int) string {
	if len(s) > n {
		return s[:n] + "…"
	}
	return s
}

func main() {
	probe := flag.Bool("probe", false, "dump API shapes")
	out := flag.String("out", "wcl-probe.md", "report file")
	flag.Parse()
	if !*probe {
		fmt.Println("only -probe for now")
		return
	}
	var r strings.Builder
	for _, host := range []string{"www.warcraftlogs.com", "classic.warcraftlogs.com", "fresh.warcraftlogs.com", "vanilla.warcraftlogs.com", "sod.warcraftlogs.com"} {
		fmt.Fprintf(&r, "\n## %s\n", host)
		tok, err := token("www.warcraftlogs.com")
		if err != nil {
			fmt.Fprintf(&r, "token: %v\n", err)
			break
		}
		b, err := gql(host, tok, `{ rateLimitData { limitPerHour pointsSpentThisHour } worldData { expansions { id name zones { id name frozen encounters { id name } } } } }`, nil)
		fmt.Fprintf(&r, "zones (err %v):\n```\n%s\n```\n", err, trunc(string(b), 3500))
		// One encounter's rankings for a common spec: what fields come back?
		var z struct {
			Data struct {
				WorldData struct {
					Expansions []struct {
						Name  string
						Zones []struct {
							ID, Name   any
							Frozen     bool
							Encounters []struct {
								ID   int
								Name string
							}
						}
					}
				}
			}
		}
		json.Unmarshal(b, &z)
		enc := 0
		for i := len(z.Data.WorldData.Expansions) - 1; i >= 0 && enc == 0; i-- {
			for _, zn := range z.Data.WorldData.Expansions[i].Zones {
				if !zn.Frozen && len(zn.Encounters) > 0 {
					enc = zn.Encounters[0].ID
					fmt.Fprintf(&r, "sample encounter %d (%s / %v)\n", enc, zn.Encounters[0].Name, zn.Name)
					break
				}
			}
		}
		if enc == 0 {
			continue
		}
		b, err = gql(host, tok, `query($e:Int!){ worldData { encounter(id:$e) { name characterRankings(className:"Mage", specName:"Frost", metric: dps, page:1) } } }`, map[string]any{"e": enc})
		fmt.Fprintf(&r, "rankings (err %v):\n```\n%s\n```\n", err, trunc(string(b), 6000))
	}
	os.WriteFile(*out, []byte(r.String()), 0o644)
	fmt.Print(r.String()[:min(len(r.String()), 2000)])
}
