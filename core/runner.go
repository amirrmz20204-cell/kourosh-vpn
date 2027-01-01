package kourosh

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"sync"

	"github.com/xtls/xray-core/core"
	"github.com/xtls/xray-core/infra/conf/serial"
	_ "github.com/xtls/xray-core/main/distro/all"
)

var (
	runMu     sync.Mutex
	active    *core.Instance
	activeCfg string
)

// PrivateCIDRs go direct so local networks keep working through the VPN.
var PrivateCIDRs = []string{
	"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "127.0.0.0/8",
	"169.254.0.0/16", "100.64.0.0/10", "224.0.0.0/4", "::1/128", "fc00::/7", "fe80::/10",
}

// BuildFullConfig wraps one primary outbound into a complete xray config with
// local SOCKS5 + HTTP inbounds (for tun2socks / system proxy), direct fallback
// for private networks, and optional internal DNS from the port-53 scan.
func BuildFullConfig(outbounds []map[string]any, socksPort, httpPort int, dnsServer string) map[string]any {
	all := make([]any, 0, len(outbounds)+1)
	for _, o := range outbounds {
		all = append(all, o)
	}
	all = append(all, map[string]any{"tag": "direct", "protocol": "freedom", "settings": map[string]any{"domainStrategy": "UseIPv4"}})

	inbounds := []any{
		map[string]any{
			"tag": "socks-in", "listen": "127.0.0.1", "port": socksPort, "protocol": "socks",
			"settings": map[string]any{"auth": "noauth", "udp": true, "userLevel": 0},
			"sniffing": map[string]any{"enabled": true, "destOverride": []any{"http", "tls", "quic"}, "routeOnly": true},
		},
		map[string]any{
			"tag": "http-in", "listen": "127.0.0.1", "port": httpPort, "protocol": "http",
			"settings": map[string]any{"userLevel": 0},
			"sniffing": map[string]any{"enabled": true, "destOverride": []any{"http", "tls", "quic"}, "routeOnly": true},
		},
	}
	rules := []any{
		map[string]any{"type": "field", "ip": PrivateCIDRs, "outboundTag": "direct"},
	}
	cfg := map[string]any{
		"log":       map[string]any{"loglevel": "warning"},
		"inbounds":  inbounds,
		"outbounds": all,
		"routing":   map[string]any{"domainStrategy": "AsIs", "rules": rules},
	}
	if dnsServer != "" {
		cfg["dns"] = map[string]any{"servers": []any{dnsServer}, "tag": "dns-internal"}
	}
	return cfg
}

// ValidateConfig parses a config JSON with xray-core (without starting it).
func ValidateConfig(cfgJSON string) error {
	_, err := serial.LoadJSONConfig(bytes.NewReader([]byte(cfgJSON)))
	return err
}

// StartXray parses and starts an xray instance. Any previous instance is stopped.
func StartXray(cfgJSON string) error {
	runMu.Lock()
	defer runMu.Unlock()
	if active != nil {
		active.Close()
		active = nil
	}
	parsed, err := serial.LoadJSONConfig(bytes.NewReader([]byte(cfgJSON)))
	if err != nil {
		return fmt.Errorf("xray config: %w", err)
	}
	inst, err := core.New(parsed)
	if err != nil {
		return fmt.Errorf("xray init: %w", err)
	}
	if err := inst.Start(); err != nil {
		return fmt.Errorf("xray start: %w", err)
	}
	active = inst
	activeCfg = cfgJSON
	return nil
}

// StopXray stops the running xray instance, if any.
func StopXray() {
	runMu.Lock()
	defer runMu.Unlock()
	if active != nil {
		active.Close()
		active = nil
	}
	activeCfg = ""
}

// Running reports whether xray is currently active.
func Running() bool {
	runMu.Lock()
	defer runMu.Unlock()
	return active != nil
}

// FreePort asks the OS for a free local TCP port.
func FreePort() int {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

// ErrNoSystemProxy is returned when system proxy control is unavailable.
var ErrNoSystemProxy = errors.New("system proxy is not supported on this platform")

// MarshalConfig returns the JSON for a config map.
func MarshalConfig(cfg map[string]any) string {
	b, _ := json.Marshal(cfg)
	return string(b)
}
