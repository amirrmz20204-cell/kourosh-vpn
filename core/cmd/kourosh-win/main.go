//go:build windows || linux

// kourosh-win is the Windows client for «کوروش بزرگ». It starts a small local
// control panel (Persian, RTL) in the default browser and controls the xray
// core + Windows system proxy.
package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"kourosh"
)

//go:embed ui.html
var uiHTML []byte

//go:embed logo.png
var uiLogo []byte

type appState struct {
	mu       sync.Mutex
	links    []string
	external string
	country  string
	realTest bool
	lastRes  *kourosh.SearchResult
}

type diskState struct {
	Links    []string `json:"links"`
	External string   `json:"external"`
	Country  string   `json:"country"`
	RealTest bool     `json:"real_test"`
}

func statePath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = "."
	}
	d := filepath.Join(dir, "KouroshVPN")
	_ = os.MkdirAll(d, 0755)
	return filepath.Join(d, "state.json")
}

func (a *appState) load() {
	b, err := os.ReadFile(statePath())
	if err != nil {
		return
	}
	var d diskState
	if json.Unmarshal(b, &d) == nil {
		a.links, a.external, a.country, a.realTest = d.Links, d.External, d.Country, d.RealTest
	}
}

func (a *appState) save() {
	a.mu.Lock()
	defer a.mu.Unlock()
	d := diskState{Links: a.links, External: a.external, Country: a.country, RealTest: a.realTest}
	b, _ := json.MarshalIndent(d, "", "  ")
	_ = os.WriteFile(statePath(), b, 0600)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func main() {
	st := &appState{}
	st.load()
	// If a previous run left the system proxy set, clear it at startup.
	_ = kourosh.SetSystemProxy("")

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(uiHTML)
	})
	mux.HandleFunc("/logo.png", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "max-age=86400")
		_, _ = w.Write(uiLogo)
	})
	mux.HandleFunc("/api/state", func(w http.ResponseWriter, r *http.Request) {
		st.mu.Lock()
		defer st.mu.Unlock()
		var last any
		if st.lastRes != nil {
			last = st.lastRes
		}
		writeJSON(w, 200, map[string]any{
			"links": st.links, "external_proxy": st.external, "country": st.country,
			"real_test": st.realTest, "status": kourosh.DesktopStatus(), "last": last,
		})
	})
	mux.HandleFunc("/api/search", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]string{"error": "POST only"})
			return
		}
		var body struct {
			Links         []string `json:"links"`
			ExternalProxy string   `json:"external_proxy"`
			Country       string   `json:"country"`
			RealTest      *bool    `json:"real_test"`
			TimeoutMs     int      `json:"timeout_ms"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		real := true
		if body.RealTest != nil {
			real = *body.RealTest
		}
		st.mu.Lock()
		st.links, st.external, st.country, st.realTest = body.Links, body.ExternalProxy, body.Country, real
		st.mu.Unlock()
		st.save()
		res := kourosh.RunSearch(kourosh.SearchRequest{
			Links: body.Links, ExternalProxy: body.ExternalProxy, Country: body.Country,
			RealTest: real, TimeoutMs: body.TimeoutMs,
		})
		if res.Best != nil {
			kourosh.SetDesktopCandidate(res.Best)
		}
		writeJSON(w, 200, res)
	})
	mux.HandleFunc("/api/connect", func(w http.ResponseWriter, r *http.Request) {
		if err := kourosh.DesktopConnect(); err != nil {
			writeJSON(w, 200, map[string]any{"ok": false, "error": err.Error(), "status": kourosh.DesktopStatus()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "status": kourosh.DesktopStatus()})
	})
	mux.HandleFunc("/api/disconnect", func(w http.ResponseWriter, r *http.Request) {
		kourosh.DesktopDisconnect()
		writeJSON(w, 200, map[string]any{"ok": true, "status": kourosh.DesktopStatus()})
	})
	mux.HandleFunc("/api/logs", func(w http.ResponseWriter, r *http.Request) {
		st.mu.Lock()
		defer st.mu.Unlock()
		if st.lastRes == nil {
			writeJSON(w, 200, map[string]any{"logs": []string{}})
			return
		}
		writeJSON(w, 200, map[string]any{"logs": st.lastRes.Logs})
	})
	mux.HandleFunc("/api/quit", func(w http.ResponseWriter, r *http.Request) {
		kourosh.DesktopDisconnect()
		writeJSON(w, 200, map[string]any{"ok": true})
		go func() { time.Sleep(300 * time.Millisecond); os.Exit(0) }()
	})

	port := 17890
	for i := 0; i < 20; i++ {
		if l, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port+i)); err == nil {
			l.Close()
			port += i
			break
		}
	}
	url := fmt.Sprintf("http://127.0.0.1:%d/", port)
	_ = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	if err := http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", port), mux); err != nil {
		_ = os.WriteFile(filepath.Join(filepath.Dir(statePath()), "error.log"), []byte(err.Error()), 0644)
	}
}
