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
	builds := flag.String("builds", "", "write class builds JSON to this file")
	preraidOnly := flag.String("preraid", "", "rebuild only the Forever pre-raid snapshot in this builds file, from the committed samples (no network)")
	out := flag.String("out", "wcl-probe.md", "report file")
	flag.Parse()
	if *preraidOnly != "" {
		if err := writePreRaid(*preraidOnly); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if *builds != "" {
		if err := runBuilds(*builds); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if !*probe {
		fmt.Println("use -probe or -builds")
		return
	}
	var r strings.Builder
	tok, err := token("www.warcraftlogs.com")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	// 1) Can any API host read a WoW Forever report (code from archon.gg)?
	for _, host := range []string{"www.warcraftlogs.com", "classic.warcraftlogs.com", "fresh.warcraftlogs.com", "vanilla.warcraftlogs.com", "sod.warcraftlogs.com", "forever.warcraftlogs.com"} {
		for _, tokHost := range []string{"www.warcraftlogs.com", host} {
			t2, err := token(tokHost)
			if err != nil {
				fmt.Fprintf(&r, "\n%s token via %s: %v\n", host, tokHost, err)
				continue
			}
			b, err := gql(host, t2, `{ reportData { report(code:"VC2bKmJvL4RNQza1") { title zone { id name } fights(fightIDs:[7]) { id name } } } }`, nil)
			fmt.Fprintf(&r, "\n## %s (token %s) err %v\n```\n%s\n```\n", host, tokHost, err, trunc(string(b), 600))
			if tokHost == host {
				break
			}
		}
	}
	if os.Getenv("WCL_ONLY_FOREVER") == "3" {
		r.Reset()
		b, err := gql("www.warcraftlogs.com", tok, `{ worldData { expansion(id:3001) { id name zones { id name frozen difficulties { id name sizes } partitions { id name default } encounters { id name } } } } }`, nil)
		fmt.Fprintf(&r, "## Forever expansion zones (err %v)\n```\n%s\n```\n", err, trunc(string(b), 8000))
		var x struct {
			Data struct {
				WorldData struct {
					Expansion struct {
						Zones []struct {
							ID         int
							Name       string
							Encounters []struct {
								ID   int
								Name string
							}
						}
					}
				}
			}
		}
		json.Unmarshal(b, &x)
		for _, z := range x.Data.WorldData.Expansion.Zones {
			if len(z.Encounters) == 0 {
				continue
			}
			e := z.Encounters[len(z.Encounters)-1]
			for _, q := range []string{
				`query($e:Int!){ worldData { encounter(id:$e) { characterRankings(className:"Priest", page:1) } } }`,
				`query($e:Int!){ worldData { encounter(id:$e) { characterRankings(className:"Priest", metric: playerscore, page:1) } } }`,
			} {
				b2, err := gql("www.warcraftlogs.com", tok, q, map[string]any{"e": e.ID})
				fmt.Fprintf(&r, "\nzone %d %s / %s (%d): err %v %s\n", z.ID, z.Name, e.Name, e.ID, err, trunc(string(b2), 400))
			}
		}
		b, err = gql("www.warcraftlogs.com", tok, `{ worldData { zone(id:3000) { id name } encounter(id:10255) { name zone { id name } characterRankings(className:"Priest", metric: playerscore, page:1) } } }`, nil)
		fmt.Fprintf(&r, "\n## UBRS playerscore (err %v)\n%s\n", err, trunc(string(b), 600))
		os.WriteFile(*out, []byte(r.String()), 0o644)
		return
	}
	if os.Getenv("WCL_ONLY_FOREVER") == "2" {
		r.Reset()
		q := `{ reportData { report(code:"VC2bKmJvL4RNQza1") { title zone { id name expansion { id name } } fights(fightIDs:[7]) { id name encounterID kill } playerDetails(fightIDs:[7], includeCombatantInfo:true) } } }`
		b, err := gql("www.warcraftlogs.com", tok, q, nil)
		fmt.Fprintf(&r, "## forever report + playerDetails (err %v)\n```\n%s\n```\n", err, trunc(string(b), 9000))
		for _, host := range []string{"www.warcraftlogs.com", "vanilla.warcraftlogs.com", "classic.warcraftlogs.com"} {
			b, err = gql(host, tok, `{ worldData { zone(id:3000) { id name frozen expansion { id name } partitions { id name compactName default } encounters { id name } } } }`, nil)
			fmt.Fprintf(&r, "\n## zone 3000 on %s (err %v)\n```\n%s\n```\n", host, err, trunc(string(b), 2500))
		}
		b, err = gql("vanilla.warcraftlogs.com", tok, `{ worldData { expansions { id name zones { id name frozen partitions { id name compactName } } } } }`, nil)
		fmt.Fprintf(&r, "\n## vanilla expansions+partitions (err %v)\n```\n%s\n```\n", err, trunc(string(b), 6000))
		os.WriteFile(*out, []byte(r.String()), 0o644)
		fmt.Print(trunc(r.String(), 1500))
		return
	}
	if os.Getenv("WCL_ONLY_FOREVER") != "" {
		os.WriteFile(*out, []byte(r.String()), 0o644)
		fmt.Print(r.String())
		return
	}
	// 2) Talent data for one top retail Frost Mage fight.
	b, _ := gql("www.warcraftlogs.com", tok, `{ worldData { encounter(id: 12993) { characterRankings(className:"Mage", specName:"Frost", metric: dps, page:1) } } }`, nil)
	var rk struct {
		Data struct {
			WorldData struct {
				Encounter struct {
					CharacterRankings struct {
						Rankings []struct {
							Name   string
							Report struct {
								Code    string
								FightID int
							}
						}
					}
				}
			}
		}
	}
	json.Unmarshal(b, &rk)
	if rs := rk.Data.WorldData.Encounter.CharacterRankings.Rankings; len(rs) > 0 {
		x := rs[1]
		b, err := gql("www.warcraftlogs.com", tok, `query($c:String!,$f:[Int]!){ reportData { report(code:$c) { playerDetails(fightIDs:$f, includeCombatantInfo:true) } } }`, map[string]any{"c": x.Report.Code, "f": []int{x.Report.FightID}})
		s := string(b)
		k := strings.Index(s, x.Name)
		if k < 0 {
			k = 0
		}
		fmt.Fprintf(&r, "\n## playerDetails for %s (err %v)\n```\n%s\n```\n", x.Name, err, trunc(s[k:], 7000))
		b, err = gql("www.warcraftlogs.com", tok, `query($c:String!,$f:[Int]!){ reportData { report(code:$c) { events(fightIDs:$f, dataType: CombatantInfo, limit: 2) { data } } } }`, map[string]any{"c": x.Report.Code, "f": []int{x.Report.FightID}})
		fmt.Fprintf(&r, "\n## CombatantInfo events (err %v)\n```\n%s\n```\n", err, trunc(string(b), 5000))
	}
	b, err = gql("www.warcraftlogs.com", tok, `{ rateLimitData { pointsSpentThisHour } gameData { ability(id: 190356) { id name icon } } }`, nil)
	fmt.Fprintf(&r, "\n## ability lookup (err %v)\n```\n%s\n```\n", err, trunc(string(b), 400))
	os.WriteFile(*out, []byte(r.String()), 0o644)
	fmt.Print(r.String()[:min(len(r.String()), 2000)])
}
