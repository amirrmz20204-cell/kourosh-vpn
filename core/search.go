package kourosh

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"
)

// SearchRequest is the input for the single «جستجو» action.
type SearchRequest struct {
	Links         []string `json:"links"`
	ExternalProxy string   `json:"external_proxy"`
	Country       string   `json:"country"`
	TimeoutMs     int      `json:"timeout_ms"`
	RealTest      bool     `json:"real_test"`
	TestURL       string   `json:"test_url"`
	DNSDomain     string   `json:"dns_domain"`
}

// Candidate is one tested method/combination.
type Candidate struct {
	Name        string   `json:"name"`
	Kind        string   `json:"kind"`
	Protocol    string   `json:"protocol"`
	Server      string   `json:"server"`
	Port        int      `json:"port"`
	Link        string   `json:"link,omitempty"`
	RelayLink   string   `json:"relay_link,omitempty"`
	Country     string   `json:"country"`
	ResolvedIP  string   `json:"resolved_ip,omitempty"`
	DNSResolver string   `json:"dns_resolver,omitempty"`
	TCPMs       int64    `json:"tcp_ms"`
	Reachable   bool     `json:"reachable"`
	Verified    bool     `json:"verified"`
	ExitIP      string   `json:"exit_ip,omitempty"`
	ExitCountry string   `json:"exit_country,omitempty"`
	RealMs      int64    `json:"real_ms"`
	Score       int      `json:"score"`
	Chain       []string `json:"chain,omitempty"`
	Config      string   `json:"-"`
	Error       string   `json:"error,omitempty"`
}

// SearchResult is the output of «جستجو».
type SearchResult struct {
	Best        *Candidate  `json:"best"`
	Candidates  []Candidate `json:"candidates"`
	DNS         []DNSResult `json:"dns"`
	BestDNS     string      `json:"best_dns"`
	BestDomain  string      `json:"dns_domain"`
	Logs        []string    `json:"logs"`
	ElapsedMs   int64       `json:"elapsed_ms"`
	TotalFound  int         `json:"total_found"`
	Reachable   int         `json:"reachable"`
	VerifiedOK  int         `json:"verified_ok"`
	TestMethod  string      `json:"test_method"`
}

type searchCtx struct {
	mu   sync.Mutex
	logs []string
}

func (s *searchCtx) logf(format string, a ...any) {
	s.mu.Lock()
	s.logs = append(s.logs, fmt.Sprintf(format, a...))
	s.mu.Unlock()
}

func (s *searchCtx) snapshot() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]string, len(s.logs))
	copy(out, s.logs)
	return out
}

// probeTCP measures the TCP connect time to host:port, trying the DNS-53
// resolved IP first so that blocked system DNS does not hide a good endpoint.
func probeTCP(ip, host string, port int, timeout time.Duration) (int64, string, error) {
	targets := []string{}
	if ip != "" {
		targets = append(targets, net.JoinHostPort(ip, fmt.Sprint(port)))
	}
	if host != "" && host != ip {
		targets = append(targets, net.JoinHostPort(host, fmt.Sprint(port)))
	}
	var lastErr error
	for _, t := range targets {
		start := time.Now()
		c, err := net.DialTimeout("tcp", t, timeout)
		if err == nil {
			ms := time.Since(start).Milliseconds()
			c.Close()
			return ms, t, nil
		}
		lastErr = err
	}
	return 0, "", lastErr
}

func countryHint(name, country string) string {
	n := strings.ToLower(name)
	c := strings.ToLower(country)
	known := map[string]string{
		"germany": "DE", "آلمان": "DE", "de": "DE", "🇩🇪": "DE",
		"netherlands": "NL", "هلند": "NL", "🇳🇱": "NL",
		"france": "FR", "فرانسه": "FR", "🇫🇷": "FR",
		"united states": "US", "usa": "US", "america": "US", "آمریکا": "US", "🇺🇸": "US",
		"united kingdom": "GB", "england": "GB", "london": "GB", "انگلیس": "GB", "🇬🇧": "GB",
		"turkey": "TR", "ترکیه": "TR", "🇹🇷": "TR",
		"finland": "FI", "فنلاند": "FI", "🇫🇮": "FI",
		"sweden": "SE", "سوئد": "SE", "🇸🇪": "SE",
		"japan": "JP", "ژاپن": "JP", "🇯🇵": "JP",
		"singapore": "SG", "سنگاپور": "SG", "🇸🇬": "SG",
		"russia": "RU", "روسیه": "RU", "🇷🇺": "RU",
		"iran": "IR", "ایران": "IR", "🇮🇷": "IR",
		"canada": "CA", "کانادا": "CA", "🇨🇦": "CA",
		"austria": "AT", "اتریش": "AT", "🇦🇹": "AT",
		"poland": "PL", "لهستان": "PL", "🇵🇱": "PL",
		"uae": "AE", "emirates": "AE", "امارات": "AE", "🇦🇪": "AE",
		"armenia": "AM", "ارمنستان": "AM", "🇦🇲": "AM",
		"india": "IN", "هند": "IN", "🇮🇳": "IN",
		"spain": "ES", "اسپانیا": "ES", "🇪🇸": "ES",
		"italy": "IT", "ایتالیا": "IT", "🇮🇹": "IT",
		"switzerland": "CH", "سوئیس": "CH", "🇨🇭": "CH",
	}
	for k, v := range known {
		if strings.Contains(n, k) || strings.Contains(c, k) {
			return v
		}
	}
	if strings.Contains(n, "("+strings.ToLower(country)+")") && len(country) == 2 {
		return strings.ToUpper(country)
	}
	return ""
}

// httpGetViaProxy fetches a URL through the local HTTP inbound (port).
func httpGetViaProxy(proxyPort int, rawURL string, timeout time.Duration) (string, error) {
	pu, _ := url.Parse(fmt.Sprintf("http://127.0.0.1:%d", proxyPort))
	tr := &http.Transport{
		Proxy:               http.ProxyURL(pu),
		DisableKeepAlives:   true,
		TLSHandshakeTimeout: timeout,
		DialContext:         (&net.Dialer{Timeout: timeout}).DialContext,
	}
	client := &http.Client{Transport: tr, Timeout: timeout}
	resp, err := client.Get(rawURL)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if err != nil {
		return "", err
	}
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("http %d", resp.StatusCode)
	}
	return strings.TrimSpace(string(b)), nil
}

func lookupExitCountry(ip string, timeout time.Duration) string {
	if ip == "" {
		return ""
	}
	c := &http.Client{Timeout: timeout}
	resp, err := c.Get("http://ip-api.com/json/" + url.QueryEscape(ip) + "?fields=country,countryCode")
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	var v struct {
		Country     string `json:"country"`
		CountryCode string `json:"countryCode"`
	}
	if json.NewDecoder(resp.Body).Decode(&v) != nil {
		return ""
	}
	if v.CountryCode == "" {
		return v.Country
	}
	return v.Country + " (" + v.CountryCode + ")"
}

// realTest starts the candidate config on temporary local ports and verifies
// real internet access through it. It returns latency, exit IP and country.
func realTest(cfg map[string]any, socksPort, httpPort int, testURL string, timeout time.Duration) (int64, string, string, error) {
	cfg["inbounds"] = []any{
		map[string]any{"tag": "socks-in", "listen": "127.0.0.1", "port": socksPort, "protocol": "socks",
			"settings": map[string]any{"auth": "noauth", "udp": true}},
		map[string]any{"tag": "http-in", "listen": "127.0.0.1", "port": httpPort, "protocol": "http",
			"settings": map[string]any{}},
	}
	b, _ := json.Marshal(cfg)
	if err := StartXray(string(b)); err != nil {
		return 0, "", "", err
	}
	defer StopXray()
	if testURL == "" {
		testURL = "https://api.ipify.org"
	}
	// Give the inbound a moment, then measure a real request.
	time.Sleep(250 * time.Millisecond)
	start := time.Now()
	ip, err := httpGetViaProxy(httpPort, testURL, timeout)
	if err != nil {
		return 0, "", "", err
	}
	ms := time.Since(start).Milliseconds()
	country := lookupExitCountry(ip, 4*time.Second)
	return ms, ip, country, nil
}

// RunSearch runs the full «جستجو» pipeline: DNS-53 scan, candidate build,
// chaining, latency probe, real connectivity test and best-combo selection.
func RunSearch(req SearchRequest) SearchResult {
	startTime := time.Now()
	s := &searchCtx{}
	res := SearchResult{Logs: nil, TestMethod: "http-through-tunnel"}
	if req.TimeoutMs <= 0 {
		req.TimeoutMs = 1200
	}
	probeTimeout := time.Duration(req.TimeoutMs) * time.Millisecond
	dnsTimeout := probeTimeout
	if dnsTimeout < 900*time.Millisecond {
		dnsTimeout = 900 * time.Millisecond
	}
	if req.TestURL == "" {
		req.TestURL = "https://api.ipify.org"
	}
	if req.DNSDomain == "" {
		req.DNSDomain = "www.aparat.com"
	}

	s.logf("شروع جستجو: اسکن DNS روی پورت ۵۳ برای «%s» ...", req.DNSDomain)
	dnsResults := ScanDNS53(req.DNSDomain, dnsTimeout)
	bestDNS := ""
	for _, d := range dnsResults {
		if d.OK {
			bestDNS = d.Server
			break
		}
	}
	res.DNS = dnsResults
	res.BestDNS = bestDNS
	res.BestDomain = req.DNSDomain
	okDNS := 0
	for _, d := range dnsResults {
		if d.OK {
			okDNS++
		}
	}
	s.logf("DNS-53: %d از %d ریزالور پاسخ دادند؛ بهترین: %s", okDNS, len(dnsResults), orDash(bestDNS))

	var parsed []*Proxy
	for _, l := range req.Links {
		l = strings.TrimSpace(l)
		if l == "" {
			continue
		}
		p, err := ParseLink(l)
		if err != nil {
			s.logf("لینک نامعتبر نادیده گرفته شد: %v", err)
			continue
		}
		parsed = append(parsed, p)
	}
	var ext *Proxy
	if strings.TrimSpace(req.ExternalProxy) != "" {
		p, err := ParseLink(req.ExternalProxy)
		if err != nil {
			s.logf("پروکسی بیرونی نامعتبر است: %v", err)
		} else {
			ext = p
			s.logf("پروکسی بیرونی پذیرفته شد: %s %s:%d", p.Protocol, p.Server, p.Port)
		}
	}
	if len(parsed) == 0 && ext == nil {
		s.logf("هیچ کانفیگ دستی موجود نیست؛ بارگیری فهرست عمومی endpointها ...")
		for _, l := range FetchDefaultLinks(12 * time.Second) {
			pp, err := ParseLink(l)
			if err != nil {
				continue
			}
			parsed = append(parsed, pp)
		}
		s.logf("فهرست عمومی: %d endpoint بارگیری شد.", len(parsed))
	}
	if len(parsed) == 0 && ext == nil {
		s.logf("هیچ endpoint عمومی در دسترس نبود. جستجوی اتصال مستقیم و DNS-53 انجام می‌شود.")
	}

	// Build candidate list: direct outbounds, external proxy itself, chained
	// combinations and the Kourosh-53 hybrid.
	type built struct {
		cand Candidate
		cfg  map[string]any
	}
	var list []built
	add := func(c Candidate, outbounds []map[string]any, dnsSrv string) {
		cfg := BuildFullConfig(outbounds, 0, 0, dnsSrv)
		c.Config = MarshalConfig(cfg)
		list = append(list, built{cand: c, cfg: cfg})
	}
	mk := func(p *Proxy) Candidate {
		c := Candidate{
			Name: firstNonEmpty(p.Name, p.Protocol+" "+p.Server), Kind: "direct",
			Protocol: p.Protocol, Server: p.Server, Port: p.Port, Link: p.Raw,
			Country: countryHint(p.Name, ""),
		}
		return c
	}
	for _, p := range parsed {
		ob, err := BuildOutbound(p, "proxy", "")
		if err != nil {
			s.logf("ساخت اوتباند ناموفق (%s): %v", relayLabel(p), err)
			continue
		}
		c := mk(p)
		c.Chain = []string{relayLabel(p)}
		c.DNSResolver = bestDNS
		add(c, []map[string]any{ob}, bestDNS)
	}
	if ext != nil {
		ob, err := BuildOutbound(ext, "proxy", "")
		if err == nil {
			c := mk(ext)
			c.Kind = "external"
			c.Chain = []string{"پروکسی بیرونی: " + relayLabel(ext)}
			c.DNSResolver = bestDNS
			add(c, []map[string]any{ob}, bestDNS)
		}
		// Chains: external relay -> each base link.
		for _, p := range parsed {
			relayOut, err1 := BuildOutbound(ext, "relay", "")
			primOut, err2 := BuildOutbound(p, "proxy", "relay")
			if err1 != nil || err2 != nil {
				continue
			}
			c := mk(p)
			c.Kind = "chain"
			c.RelayLink = ext.Raw
			c.Name = "زنجیره: " + relayLabel(ext) + " ← " + relayLabel(p)
			c.Chain = []string{"پروکسی بیرونی: " + relayLabel(ext), relayLabel(p)}
			c.DNSResolver = bestDNS
			add(c, []map[string]any{primOut, relayOut}, bestDNS)
		}
	}
	// Hybrid Kourosh-53 for every base link (with or without external relay).
	for _, p := range parsed {
		hb := HardenBase(p)
		obs, desc, err := BuildKourosh53(hb, ext)
		if err != nil {
			continue
		}
		c := mk(p)
		c.Kind = "kourosh53"
		c.Protocol = "kourosh53"
		c.Name = MethodKourosh53 + " — " + relayLabel(p)
		c.RelayLink = ""
		if ext != nil {
			c.RelayLink = ext.Raw
		}
		c.Chain = []string{desc}
		c.DNSResolver = bestDNS
		add(c, obs, bestDNS)
	}

	// Hybrid Kourosh-53 Plus for every base link.
	for _, p := range parsed {
		hb := HardenBase(p)
		front := ""
		if hb != nil && hb.Host != "" {
			front = hb.Host
		}
		obs, desc, err := BuildKourosh53Plus(hb, ext, front)
		if err != nil {
			continue
		}
		// Validate config before adding.
		cfg := BuildFullConfig(obs, 0, 0, bestDNS)
		if err := ValidateConfig(MarshalConfig(cfg)); err != nil {
			s.logf("کوروش-۵۳ پلاس نامعتبر: %v", err)
			continue
		}
		c := mk(p)
		c.Kind = "kourosh53plus"
		c.Protocol = "kourosh53plus"
		c.Name = MethodKourosh53Plus + " — " + relayLabel(p)
		c.RelayLink = ""
		if ext != nil {
			c.RelayLink = ext.Raw
		}
		c.Chain = []string{desc}
		c.DNSResolver = bestDNS
		add(c, obs, bestDNS)
	}
	// Direct connectivity candidate (no proxy): useful to detect open internet.
	{
		ob := map[string]any{"tag": "proxy", "protocol": "freedom", "settings": map[string]any{"domainStrategy": "UseIPv4"}}
		c := Candidate{Name: "اتصال مستقیم", Kind: "direct", Protocol: "freedom", Chain: []string{"مستقیم (بدون پروکسی)"}, Reachable: true}
		c.DNSResolver = bestDNS
		add(c, []map[string]any{ob}, bestDNS)
	}
	// Tor candidate (zero-config) when tor binary is available.
	if BinaryAvailable("tor") {
		s.logf("باینری tor یافت شد؛ candidate Tor اضافه می‌شود.")
		ob := map[string]any{"tag": "proxy", "protocol": "socks", "settings": map[string]any{"servers": []any{map[string]any{"address": "127.0.0.1", "port": 9050}}}}
		c := Candidate{Name: "Tor (obfs4/meek/snowflake)", Kind: "tor", Protocol: "socks", Server: "127.0.0.1", Port: 9050, Chain: []string{"Tor SOCKS5 (127.0.0.1:9050)"}}
		c.DNSResolver = bestDNS
		add(c, []map[string]any{ob}, bestDNS)
	} else {
		s.logf("باینری tor در PATH نیست؛ candidate Tor رد شد (برای پشتیبانی، tor را bundle کنید).")
	}
	if len(list) == 0 {
		s.logf("هیچ روش قابل ساخت‌ای وجود نداشت.")
		res.Logs = s.snapshot()
		res.ElapsedMs = time.Since(startTime).Milliseconds()
		return res
	}

	// Resolve every candidate server via DNS-53 and probe TCP latency.
	s.logf("حل دامنه و اندازه‌گیری پینگ %d روش با DNS-53 (%s) ...", len(list), orDash(bestDNS))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 12)
	for i := range list {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			defer func() { if r := recover(); r != nil { } }()
			sem <- struct{}{}
			defer func() { <-sem }()
			c := &list[i].cand
			if c.Server == "" {
				return
			}
			ip := ""
			if bestDNS != "" {
				if ips, err := ResolveVia(bestDNS, c.Server, probeTimeout); err == nil && len(ips) > 0 {
					ip = ips[0]
				}
			}
			c.ResolvedIP = ip
			ms, _, err := probeTCP(ip, c.Server, c.Port, probeTimeout)
			if err == nil {
				c.TCPMs = ms
				c.Reachable = true
			} else {
				c.Error = "tcp: " + err.Error()
			}
		}(i)
	}
	wg.Wait()

	// Score by latency, country preference and method preference.
	pref := strings.ToUpper(strings.TrimSpace(req.Country))
	scoreOf := func(c *Candidate) int {
		score := 0
		if c.Reachable {
			score += 1000
		}
		if c.Kind == "kourosh53" {
			score += 80
		}
		if c.Kind == "chain" {
			score += 50
		}
		if c.TCPMs > 0 {
			score -= int(c.TCPMs) / 5
		}
		if pref != "" && pref != "AUTO" {
			if strings.EqualFold(c.Country, pref) {
				score += 400
			}
		}
		return score
	}
	for i := range list {
		list[i].cand.Score = scoreOf(&list[i].cand)
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].cand.Score > list[j].cand.Score })

	// Real end-to-end test of the top reachable candidates.
	maxTests := 5
	if !req.RealTest {
		maxTests = 0
	}
	tested := 0
	for i := range list {
		if tested >= maxTests {
			break
		}
		c := &list[i].cand
		if !c.Reachable {
			continue
		}
		tested++
		socksPort, httpPort := FreePort(), FreePort()
		s.logf("آزمون واقعی اتصال: %s ...", c.Name)
		ms, ip, country, err := realTest(list[i].cfg, socksPort, httpPort, req.TestURL, 7*time.Second)
		if err != nil {
			c.Error = "real: " + err.Error()
			s.logf("ناموفق: %s (%v)", c.Name, err)
			c.Score -= 300
			continue
		}
		c.Verified = true
		c.RealMs = ms
		c.ExitIP = ip
		if country != "" {
			c.ExitCountry = country
			if hint := countryHint(country, ""); hint != "" {
				c.Country = hint
			}
		}
		c.Score += 5000 - int(ms)
		if pref != "" && pref != "AUTO" && strings.Contains(strings.ToUpper(country), pref) {
			c.Score += 2000
		}
		s.logf("موفق: خروج %s (%s) در %d میلی‌ثانیه", orDash(ip), orDash(country), ms)
	}
	// If a real test changed scores, re-sort and pick best.
	if tested > 0 {
		sort.SliceStable(list, func(i, j int) bool {
			a, b := list[i].cand, list[j].cand
			if a.Verified != b.Verified {
				return a.Verified
			}
			return a.Score > b.Score
		})
	}

	res.Candidates = make([]Candidate, 0, len(list))
	for i := range list {
		c := list[i].cand
		res.Candidates = append(res.Candidates, c)
		if c.Reachable {
			res.Reachable++
		}
		if c.Verified {
			res.VerifiedOK++
		}
		if i == 0 {
			cc := c
			res.Best = &cc
		}
	}
	res.TotalFound = len(list)
	res.Logs = s.snapshot()
	res.ElapsedMs = time.Since(startTime).Milliseconds()
	return res
}

func orDash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}
