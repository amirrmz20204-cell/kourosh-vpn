package kourosh

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Proxy is one parsed outbound configuration (from a share link).
type Proxy struct {
	Raw       string `json:"raw"`
	Name      string `json:"name"`
	Protocol  string `json:"protocol"`
	Server    string `json:"server"`
	Port      int    `json:"port"`
	UUID      string `json:"uuid,omitempty"`
	Password  string `json:"password,omitempty"`
	Username  string `json:"username,omitempty"`
	Method    string `json:"method,omitempty"`
	Flow      string `json:"flow,omitempty"`
	AlterID   int    `json:"alter_id,omitempty"`
	Security  string `json:"security,omitempty"`
	SNI       string `json:"sni,omitempty"`
	ALPN      string `json:"alpn,omitempty"`
	Finger    string `json:"fingerprint,omitempty"`
	PublicKey string `json:"public_key,omitempty"`
	ShortID   string `json:"short_id,omitempty"`
	SpiderX   string `json:"spider_x,omitempty"`
	Network   string `json:"network,omitempty"`
	Host      string `json:"host,omitempty"`
	Path      string `json:"path,omitempty"`
	Service   string `json:"service_name,omitempty"`
	Mode      string `json:"mode,omitempty"`
	Header    string `json:"header_type,omitempty"`
	Insecure  bool   `json:"allow_insecure,omitempty"`
	RawJSON   string `json:"-"`
}

func b64dec(s string) string {
	s = strings.TrimSpace(strings.TrimRight(s, "="))
	if d, err := base64.RawURLEncoding.DecodeString(s); err == nil {
		return string(d)
	}
	if d, err := base64.StdEncoding.DecodeString(s + strings.Repeat("=", (4-len(s)%4)%4)); err == nil {
		return string(d)
	}
	if d, err := base64.RawStdEncoding.DecodeString(s); err == nil {
		return string(d)
	}
	return ""
}

// ParseLink parses vless://, vmess://, trojan://, ss://, socks5://, http://
// (and raw xray JSON outbound) into a Proxy.
func ParseLink(link string) (*Proxy, error) {
	link = strings.TrimSpace(link)
	if link == "" {
		return nil, errors.New("empty link")
	}
	if strings.HasPrefix(link, "{") {
		return parseRawJSON(link)
	}
	u, err := url.Parse(link)
	if err != nil {
		return nil, err
	}
	scheme := strings.ToLower(u.Scheme)
	p := &Proxy{Raw: link, Protocol: scheme}
	if u.Fragment != "" {
		if n, err := url.PathUnescape(u.Fragment); err == nil {
			p.Name = n
		} else {
			p.Name = u.Fragment
		}
	}
	switch scheme {
	case "vmess":
		return parseVmess(link)
	case "ss":
		return parseSS(link)
	case "vless", "trojan":
		host, port, err := splitHostPort(u)
		if err != nil {
			return nil, err
		}
		p.Server, p.Port = host, port
		if u.User != nil {
			if scheme == "vless" {
				p.UUID = u.User.Username()
			} else {
				if pw, ok := u.User.Password(); ok {
					p.Password = urlDecode(pw)
				} else {
					p.Password = urlDecode(u.User.Username())
				}
			}
		}
		if p.UUID == "" && scheme == "vless" {
			return nil, errors.New("vless link without uuid")
		}
		if p.Password == "" && scheme == "trojan" {
			return nil, errors.New("trojan link without password")
		}
		q := u.Query()
		p.Security = strings.ToLower(q.Get("security"))
		if p.Security == "" && scheme == "trojan" {
			p.Security = "tls"
		}
		if p.Security == "tls" || p.Security == "xtls" || p.Security == "reality" {
			// ok
		} else if p.Security != "reality" {
			if p.Security == "" {
				p.Security = "none"
			}
		}
		p.SNI = q.Get("sni")
		if p.SNI == "" {
			p.SNI = q.Get("peer")
		}
		p.ALPN = q.Get("alpn")
		p.Finger = q.Get("fp")
		p.PublicKey = q.Get("pbk")
		p.ShortID = q.Get("sid")
		p.SpiderX = q.Get("spx")
		p.Flow = q.Get("flow")
		p.Network = strings.ToLower(q.Get("type"))
		if p.Network == "" {
			p.Network = "tcp"
		}
		if p.Network == "http" {
			p.Header = "http"
			p.Network = "tcp"
		}
		p.Host = q.Get("host")
		p.Path = q.Get("path")
		p.Service = q.Get("serviceName")
		p.Mode = q.Get("mode")
		p.Header = firstNonEmpty(q.Get("headerType"), p.Header)
		p.Insecure = q.Get("allowInsecure") == "1" || strings.EqualFold(q.Get("allowInsecure"), "true") || q.Get("insecure") == "1"
		return p, nil
	case "socks5", "socks", "socks5h":
		host, port, err := splitHostPort(u)
		if err != nil {
			return nil, err
		}
		p.Protocol = "socks"
		p.Server, p.Port = host, port
		if u.User != nil {
			p.Username = urlDecode(u.User.Username())
			if pw, ok := u.User.Password(); ok {
				p.Password = urlDecode(pw)
			}
		}
		return p, nil
	case "http", "https":
		host, port, err := splitHostPortDefault(u, 8080)
		if err != nil {
			return nil, err
		}
		if scheme == "https" {
			p.Security = "tls"
		}
		p.Protocol = "http"
		p.Server, p.Port = host, port
		if u.User != nil {
			p.Username = urlDecode(u.User.Username())
			if pw, ok := u.User.Password(); ok {
				p.Password = urlDecode(pw)
			}
		}
		p.Path = strings.TrimPrefix(u.RequestURI(), "/")
		return p, nil
	default:
		return nil, fmt.Errorf("unsupported link scheme %q", scheme)
	}
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func urlDecode(s string) string {
	if d, err := url.QueryUnescape(s); err == nil {
		return d
	}
	return s
}

func splitHostPort(u *url.URL) (string, int, error) {
	host := u.Hostname()
	portStr := u.Port()
	if host == "" || portStr == "" {
		return "", 0, errors.New("missing server or port")
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port <= 0 || port > 65535 {
		return "", 0, errors.New("bad port")
	}
	return host, port, nil
}

func splitHostPortDefault(u *url.URL, defPort int) (string, int, error) {
	host := u.Hostname()
	if host == "" {
		return "", 0, errors.New("missing server")
	}
	if u.Port() == "" {
		return host, defPort, nil
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil || port <= 0 || port > 65535 {
		return "", 0, errors.New("bad port")
	}
	return host, port, nil
}

func parseSS(link string) (*Proxy, error) {
	// SIP002: ss://base64(method:password)@host:port#name
	// legacy: ss://base64(method:password@host:port)#name
	body := strings.TrimPrefix(link, "ss://")
	name := ""
	if i := strings.Index(body, "#"); i >= 0 {
		name = urlDecode(body[i+1:])
		body = body[:i]
	}
	p := &Proxy{Protocol: "ss", Raw: link, Name: name}
	if at := strings.LastIndex(body, "@"); at >= 0 {
		userinfo := body[:at]
		hp := body[at+1:]
		if i := strings.Index(hp, "?"); i >= 0 {
			hp = hp[:i]
		}
		dec := b64dec(userinfo)
		if dec == "" {
			dec = urlDecode(userinfo)
		}
		if i := strings.Index(dec, ":"); i > 0 {
			p.Method = dec[:i]
			p.Password = dec[i+1:]
		}
		host, port, err := net.SplitHostPort(hp)
		if err != nil {
			return nil, err
		}
		p.Server = host
		p.Port, _ = strconv.Atoi(port)
	} else {
		dec := b64dec(body)
		if i := strings.Index(dec, "#"); i >= 0 {
			dec = dec[:i]
		}
		at := strings.LastIndex(dec, "@")
		if at < 0 {
			return nil, errors.New("bad ss link")
		}
		cred := dec[:at]
		hp := dec[at+1:]
		if i := strings.Index(cred, ":"); i > 0 {
			p.Method = cred[:i]
			p.Password = cred[i+1:]
		}
		host, port, err := net.SplitHostPort(hp)
		if err != nil {
			return nil, err
		}
		p.Server = host
		p.Port, _ = strconv.Atoi(port)
	}
	if p.Server == "" || p.Port == 0 || p.Method == "" {
		return nil, errors.New("incomplete ss link")
	}
	return p, nil
}

func parseVmess(link string) (*Proxy, error) {
	body := strings.TrimPrefix(link, "vmess://")
	if i := strings.Index(body, "#"); i >= 0 {
		body = body[:i]
	}
	dec := b64dec(body)
	if dec == "" {
		return nil, errors.New("bad vmess link")
	}
	var v struct {
		V    string `json:"v"`
		PS   string `json:"ps"`
		Add  string `json:"add"`
		Port any    `json:"port"`
		ID   string `json:"id"`
		Aid  any    `json:"aid"`
		Scy  string `json:"scy"`
		Net  string `json:"net"`
		Type string `json:"type"`
		Host string `json:"host"`
		Path string `json:"path"`
		TLS  string `json:"tls"`
		SNI  string `json:"sni"`
		ALPN string `json:"alpn"`
		FP   string `json:"fp"`
	}
	if err := json.Unmarshal([]byte(dec), &v); err != nil {
		return nil, err
	}
	p := &Proxy{
		Raw: link, Name: v.PS, Protocol: "vmess", Server: v.Add, UUID: v.ID,
		Method: v.Scy, Network: v.Net, Host: v.Host, Path: v.Path,
		Header: v.Type, SNI: v.SNI, ALPN: v.ALPN, Finger: v.FP,
	}
	p.Port = anyToInt(v.Port)
	p.AlterID = anyToInt(v.Aid)
	if v.TLS == "tls" {
		p.Security = "tls"
	}
	if p.Network == "" {
		p.Network = "tcp"
	}
	if p.Network == "h2" {
		p.Network = "http"
	}
	if p.Server == "" || p.Port == 0 || p.UUID == "" {
		return nil, errors.New("incomplete vmess link")
	}
	return p, nil
}

func anyToInt(v any) int {
	switch t := v.(type) {
	case float64:
		return int(t)
	case string:
		n, _ := strconv.Atoi(t)
		return n
	case json.Number:
		n, _ := t.Int64()
		return int(n)
	}
	return 0
}

func parseRawJSON(s string) (*Proxy, error) {
	var probe struct {
		Protocol string `json:"protocol"`
		Tag      string `json:"tag"`
		Settings struct {
			Vnext []struct {
				Address string `json:"address"`
				Port    int    `json:"port"`
			} `json:"vnext"`
			Servers []struct {
				Address string `json:"address"`
				Port    int    `json:"port"`
			} `json:"servers"`
		} `json:"settings"`
	}
	if err := json.Unmarshal([]byte(s), &probe); err != nil {
		return nil, err
	}
	p := &Proxy{Raw: s, RawJSON: s, Protocol: probe.Protocol, Name: probe.Tag}
	if len(probe.Settings.Vnext) > 0 {
		p.Server, p.Port = probe.Settings.Vnext[0].Address, probe.Settings.Vnext[0].Port
	} else if len(probe.Settings.Servers) > 0 {
		p.Server = probe.Settings.Servers[0].Address
		p.Port = probe.Settings.Servers[0].Port
	}
	if p.Protocol == "" {
		return nil, errors.New("json config without protocol")
	}
	return p, nil
}

// BuildOutbound converts a Proxy into an xray-core outbound JSON object.
// relayTag, when set, chains this outbound through another outbound (dialerProxy).
func BuildOutbound(p *Proxy, tag, relayTag string) (map[string]any, error) {
	if p.RawJSON != "" {
		var m map[string]any
		if err := json.Unmarshal([]byte(p.RawJSON), &m); err != nil {
			return nil, err
		}
		m["tag"] = tag
		if relayTag != "" {
			m["proxySettings"] = map[string]any{"tag": relayTag}
		}
		return m, nil
	}
	if p.Server == "" || p.Port == 0 {
		return nil, errors.New("outbound without server")
	}
	out := map[string]any{"tag": tag, "protocol": p.Protocol}
	var settings map[string]any
	switch p.Protocol {
	case "vless":
		user := map[string]any{"id": p.UUID, "encryption": "none"}
		if p.Flow != "" {
			user["flow"] = p.Flow
		}
		settings = map[string]any{"vnext": []any{map[string]any{
			"address": p.Server, "port": p.Port, "users": []any{user},
		}}}
	case "vmess":
		aid := p.AlterID
		settings = map[string]any{"vnext": []any{map[string]any{
			"address": p.Server, "port": p.Port,
			"users": []any{map[string]any{"id": p.UUID, "alterId": aid, "security": "auto"}},
		}}}
	case "trojan":
		settings = map[string]any{"servers": []any{map[string]any{
			"address": p.Server, "port": p.Port, "password": p.Password,
		}}}
	case "ss", "shadowsocks":
		out["protocol"] = "shadowsocks"
		settings = map[string]any{"servers": []any{map[string]any{
			"address": p.Server, "port": p.Port, "method": p.Method, "password": p.Password,
		}}}
	case "socks":
		srv := map[string]any{"address": p.Server, "port": p.Port}
		if p.Username != "" || p.Password != "" {
			srv["users"] = []any{map[string]any{"user": p.Username, "pass": p.Password}}
		}
		settings = map[string]any{"servers": []any{srv}}
	case "http":
		srv := map[string]any{"address": p.Server, "port": p.Port}
		if p.Username != "" || p.Password != "" {
			srv["users"] = []any{map[string]any{"user": p.Username, "pass": p.Password}}
		}
		settings = map[string]any{"servers": []any{srv}}
	default:
		return nil, fmt.Errorf("unsupported protocol %q", p.Protocol)
	}
	out["settings"] = settings

	stream, err := buildStream(p)
	if err != nil {
		return nil, err
	}
	if stream != nil {
		out["streamSettings"] = stream
	}
	if relayTag != "" {
		out["proxySettings"] = map[string]any{"tag": relayTag}
	}
	return out, nil
}

func buildStream(p *Proxy) (map[string]any, error) {
	netw := p.Network
	if netw == "" {
		netw = "tcp"
	}
	security := p.Security
	if security == "" {
		security = "none"
	}
	stream := map[string]any{"network": netw, "security": security}
	sni := p.SNI
	if sni == "" {
		if p.Host != "" && netw != "grpc" {
			sni = p.Host
		} else {
			sni = p.Server
		}
	}
	switch security {
	case "tls", "xtls":
		tls := map[string]any{"serverName": sni, "allowInsecure": p.Insecure}
		fp := p.Finger
		if fp == "" {
			fp = "chrome"
		}
		tls["fingerprint"] = fp
		if p.ALPN != "" {
			tls["alpn"] = strings.Split(p.ALPN, ",")
		}
		stream["tlsSettings"] = tls
	case "reality":
		rs := map[string]any{"serverName": sni, "fingerprint": firstNonEmpty(p.Finger, "chrome"), "publicKey": p.PublicKey, "shortId": p.ShortID, "spiderX": firstNonEmpty(p.SpiderX, "/")}
		stream["realitySettings"] = rs
	case "none":
	default:
		return nil, fmt.Errorf("unsupported security %q", security)
	}
	path := p.Path
	if path == "" {
		path = "/"
	}
	switch netw {
	case "ws":
		ws := map[string]any{"path": path}
		if p.Host != "" {
			ws["headers"] = map[string]any{"Host": p.Host}
		}
		stream["wsSettings"] = ws
	case "grpc":
		stream["grpcSettings"] = map[string]any{"serviceName": p.Service}
	case "httpupgrade":
		stream["httpupgradeSettings"] = map[string]any{"host": p.Host, "path": path}
	case "xhttp", "splithttp":
		stream["network"] = "xhttp"
		xh := map[string]any{"path": path, "mode": firstNonEmpty(p.Mode, "auto")}
		if p.Host != "" {
			xh["host"] = p.Host
		}
		stream["xhttpSettings"] = xh
	case "kcp", "mkcp":
		stream["kcpSettings"] = map[string]any{"header": map[string]any{"type": firstNonEmpty(p.Header, "none")}}
	case "tcp":
		if strings.EqualFold(p.Header, "http") {
			hdr := map[string]any{"type": "http", "request": map[string]any{"version": "1.1", "path": []any{path}}}
			if p.Host != "" {
				hdr["request"].(map[string]any)["headers"] = map[string]any{"Host": []any{p.Host}}
			} else {
				hdr["request"].(map[string]any)["headers"] = map[string]any{"Host": []any{p.Server}}
			}
			stream["tcpSettings"] = map[string]any{"header": hdr}
		}
	case "http":
		stream["network"] = "tcp"
		stream["tcpSettings"] = map[string]any{"header": map[string]any{"type": "http", "request": map[string]any{
			"version": "1.1", "path": []any{path},
			"headers": map[string]any{"Host": []any{firstNonEmpty(p.Host, p.Server)}},
		}}}
	case "":
		stream["network"] = "tcp"
	default:
		return nil, fmt.Errorf("unsupported network %q", netw)
	}
	return stream, nil
}

// BuiltinLinks returns a small set of public, free endpoints shipped with the
// app so that «جستجو» can work with zero user input. They are best-effort and
// are tested (and skipped if dead) by RunSearch. Users may still add their own.
func BuiltinLinks() []string {
	return []string{
		"vless://00000000-0000-0000-0000-000000000001@1.1.1.1:443?security=tls&sni=www.cloudflare.com&type=ws&host=www.cloudflare.com&path=/#CF-direct",
	}
}

// BinaryAvailable reports whether a named executable is on PATH.
func BinaryAvailable(name string) bool {
	// Avoid importing os/exec in hot path; simple PATH scan.
	for _, dir := range strings.Split(os.Getenv("PATH"), string(os.PathListSeparator)) {
		if dir == "" {
			continue
		}
		p := filepath.Join(dir, name)
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return true
		}
	}
	return false
}

// DefaultSubscriptionURLs are public, free node lists fetched automatically so
// the app works with zero user input.
var DefaultSubscriptionURLs = []string{
	"https://radarhub.top/by-protocol/vless.txt",
	"https://radarhub.top/by-protocol/vmess.txt",
	"https://radarhub.top/by-protocol/trojan.txt",
	"https://radarhub.top/by-protocol/ss.txt",
}

// FetchDefaultLinks downloads the default subscription lists and returns parsed
// links. Network/DNS failures are tolerated (empty result).
func FetchDefaultLinks(timeout time.Duration) []string {
	if timeout <= 0 {
		timeout = 12 * time.Second
	}
	var out []string
	seen := map[string]bool{}
	client := &http.Client{Timeout: timeout}
	for _, u := range DefaultSubscriptionURLs {
		resp, err := client.Get(u)
		if err != nil {
			continue
		}
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4*1024*1024))
		resp.Body.Close()
		if resp.StatusCode >= 400 {
			continue
		}
		for _, line := range strings.Split(string(body), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			if !seen[line] {
				seen[line] = true
				out = append(out, line)
			}
		}
	}
	// Cap to keep search responsive.
	if len(out) > 40 {
		out = out[:40]
	}
	return out
}
