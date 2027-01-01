package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"kourosh"
)

func main() {
	link := flag.String("link", "", "comma separated share links (vless/vmess/trojan/ss/socks/http)")
	linkFile := flag.String("links-file", "", "file with one share link per line")
	ext := flag.String("proxy", "", "external proxy link to chain")
	country := flag.String("country", "", "preferred exit country code, e.g. DE")
	timeout := flag.Int("timeout", 1500, "probe timeout in ms")
	noReal := flag.Bool("no-real-test", false, "skip real connectivity test")
	domain := flag.String("dns-domain", "", "domain used for DNS-53 scan")
	outFile := flag.String("out", "", "write full result JSON to this file")
	flag.Parse()

	req := kourosh.SearchRequest{ExternalProxy: *ext, Country: *country, TimeoutMs: *timeout, RealTest: !*noReal, DNSDomain: *domain}
	if *link != "" {
		req.Links = append(req.Links, strings.Split(*link, ",")...)
	}
	if *linkFile != "" {
		b, err := os.ReadFile(*linkFile)
		if err != nil {
			fmt.Println("links-file:", err)
			os.Exit(1)
		}
		for _, l := range strings.Split(string(b), "\n") {
			if s := strings.TrimSpace(l); s != "" && !strings.HasPrefix(s, "#") {
				req.Links = append(req.Links, s)
			}
		}
	}
	res := kourosh.RunSearch(req)
	fmt.Printf("elapsed_ms=%d methods=%d reachable=%d verified=%d best_dns=%s\n", res.ElapsedMs, res.TotalFound, res.Reachable, res.VerifiedOK, orDash(res.BestDNS))
	if res.Best != nil {
		fmt.Printf("BEST: %s | kind=%s proto=%s server=%s:%d tcp=%dms verified=%v exit=%s (%s) real=%dms score=%d\n",
			res.Best.Name, res.Best.Kind, res.Best.Protocol, res.Best.Server, res.Best.Port, res.Best.TCPMs, res.Best.Verified, res.Best.ExitIP, res.Best.ExitCountry, res.Best.RealMs, res.Best.Score)
	} else {
		fmt.Println("BEST: none")
	}
	fmt.Println("--- DNS-53 results (top 8) ---")
	for i, d := range res.DNS {
		if i >= 8 {
			break
		}
		fmt.Printf("  %-16s ok=%v udp=%dms tcp53=%dms ips=%v err=%s\n", d.Server, d.OK, d.RTTMs, d.TCPMs, d.IPs, d.Error)
	}
	fmt.Println("--- candidates ---")
	for _, c := range res.Candidates {
		fmt.Printf("  [%s] %s reachable=%v tcp=%dms verified=%v exit=%s score=%d err=%s\n", c.Kind, c.Name, c.Reachable, c.TCPMs, c.Verified, c.ExitCountry, c.Score, c.Error)
	}
	fmt.Println("--- logs ---")
	for _, l := range res.Logs {
		fmt.Println(" ", l)
	}
	if *outFile != "" {
		b, _ := json.MarshalIndent(res, "", "  ")
		_ = os.WriteFile(*outFile, b, 0644)
	}
	if res.Best == nil {
		os.Exit(2)
	}
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
