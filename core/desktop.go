package kourosh

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"
)

var (
	deskMu    sync.Mutex
	deskCfg   string
	deskSocks int = 10808
	deskHTTP  int = 10809
	deskBest  *Candidate
	deskSince time.Time
)

// SetDesktopCandidate stores the chosen best candidate from «جستجو».
func SetDesktopCandidate(c *Candidate) {
	deskMu.Lock()
	defer deskMu.Unlock()
	deskBest = c
	if c != nil {
		deskCfg = c.Config
	}
}

// DesktopCandidate returns the currently stored best candidate.
func DesktopCandidate() *Candidate {
	deskMu.Lock()
	defer deskMu.Unlock()
	return deskBest
}

// DesktopConfig returns the stored best config JSON.
func DesktopConfig() string {
	deskMu.Lock()
	defer deskMu.Unlock()
	return deskCfg
}

// SetInboundPorts rewrites the socks/http inbound ports in a config JSON.
func SetInboundPorts(cfgJSON string, socksPort, httpPort int) (string, error) {
	var cfg map[string]any
	if err := json.Unmarshal([]byte(cfgJSON), &cfg); err != nil {
		return "", err
	}
	inbounds, _ := cfg["inbounds"].([]any)
	for _, in := range inbounds {
		m, ok := in.(map[string]any)
		if !ok {
			continue
		}
		switch m["protocol"] {
		case "socks":
			m["port"] = socksPort
		case "http":
			m["port"] = httpPort
		}
	}
	b, err := json.Marshal(cfg)
	return string(b), err
}

// DesktopConnect starts xray with the stored best config and sets the Windows
// system proxy to the local HTTP inbound.
func DesktopConnect() error {
	deskMu.Lock()
	cfg := deskCfg
	deskMu.Unlock()
	if cfg == "" {
		return fmt.Errorf("روشی انتخاب نشده است؛ ابتدا «جستجو» را بزنید")
	}
	withPorts, err := SetInboundPorts(cfg, deskSocks, deskHTTP)
	if err != nil {
		return err
	}
	if err := StartXray(withPorts); err != nil {
		return err
	}
	addr := fmt.Sprintf("127.0.0.1:%d", deskHTTP)
	if err := SetSystemProxy(addr); err != nil {
		StopXray()
		return fmt.Errorf("system proxy: %w", err)
	}
	deskMu.Lock()
	deskSince = time.Now()
	deskMu.Unlock()
	return nil
}

// DesktopDisconnect stops xray and clears the system proxy.
func DesktopDisconnect() {
	_ = SetSystemProxy("")
	StopXray()
}

// DesktopStatus reports the desktop connection state.
func DesktopStatus() map[string]any {
	deskMu.Lock()
	defer deskMu.Unlock()
	st := map[string]any{
		"running":    Running(),
		"socks_port": deskSocks,
		"http_port":  deskHTTP,
		"proxy":      fmt.Sprintf("127.0.0.1:%d", deskHTTP),
	}
	if deskBest != nil {
		st["name"] = deskBest.Name
		st["protocol"] = deskBest.Protocol
		st["exit_ip"] = deskBest.ExitIP
		st["exit_country"] = deskBest.ExitCountry
		st["verified"] = deskBest.Verified
		if len(deskBest.Chain) > 0 {
			st["chain"] = strings.Join(deskBest.Chain, " | ")
		}
	}
	if Running() && !deskSince.IsZero() {
		st["uptime_s"] = int(time.Since(deskSince).Seconds())
	}
	return st
}
