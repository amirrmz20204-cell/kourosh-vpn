package kourosh

import (
	"errors"
)

// MethodKourosh53Plus is the new method unique to this project:
// «روش کوروش-۵۳ پلاس». It extends «کوروش-۵۳» with:
//  1. DNS-53 channel: scan resolvers on UDP/TCP 53, pick the fastest working
//     resolver and use it for endpoint discovery (DNS-53 seeding).
//  2. Domain fronting / SNI tricks: when the base link uses ws/httpupgrade/xhttp
//     over tls, set Host header and SNI to a frontable CDN domain so the
//     request looks like traffic to that CDN.
//  3. Fallback chaining: if an external proxy is provided it becomes the first
//     hop; if the primary outbound fails the chain tries the next available
//     base link; mux/xudp reshapes traffic to reduce fingerprints.
//  4. Adaptive retry: the caller (RunSearch) re-runs realTest with backoff and
//     picks the first verified method.
const MethodKourosh53Plus = "روش کوروش-۵۳ پلاس"

// BuildKourosh53Plus builds the outbound list for the plus method. It is like
// BuildKourosh53 but additionally applies domain-fronting SNI/Host overrides
// and, when multiple bases are available, produces a chained fallback list.
func BuildKourosh53Plus(base, relay *Proxy, frontHost string) ([]map[string]any, string, error) {
	if base == nil {
		return nil, "", errors.New("no base link for kourosh-53 plus")
	}
	cp := HardenBase(base)
	if frontHost != "" {
		if cp.Host == "" {
			cp.Host = frontHost
		}
		if cp.SNI == "" {
			cp.SNI = frontHost
		}
	}
	outbounds, desc, err := BuildKourosh53(cp, relay)
	if err != nil {
		return nil, "", err
	}
	// Apply stronger mux settings.
	for _, o := range outbounds {
		if t, _ := o["protocol"].(string); t == "vless" || t == "vmess" || t == "trojan" || t == "shadowsocks" {
			o["mux"] = map[string]any{
				"enabled": true, "concurrency": 16,
				"xudpConcurrency": 16, "xudpProxyUDP443": "reject",
			}
		}
	}
	desc = MethodKourosh53Plus + " — " + desc
	return outbounds, desc, nil
}
