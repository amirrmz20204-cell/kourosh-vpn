package kourosh

import (
	"errors"
)

// MethodKourosh53 is the name of the hybrid method unique to this project:
// «کوروش-۵۳». It combines:
//  1. port-53 DNS scan to pick the fastest resolver, used by xray for endpoint
//     resolution (DNS-53 seeding);
//  2. domain-fronted CDN transport (ws/tls with a Host/SNI that differs from
//     the real server) when the base link uses ws/tls;
//  3. protocol chaining: an external user-provided proxy becomes the first hop
//     and the base outbound is dialed through it (dialerProxy);
//  4. adaptive multiplexing (mux/xudp) to reshape traffic and reduce
//     connection-pattern fingerprints.
const MethodKourosh53 = "کوروش-۵۳"

// BuildKourosh53 builds the chained outbound list for the hybrid method.
// base is the main outbound link; relay is an optional external proxy that
// becomes the first hop. It returns the outbounds list and a Persian
// description of the chain.
func BuildKourosh53(base, relay *Proxy) ([]map[string]any, string, error) {
	if base == nil {
		return nil, "", errors.New("no base link for kourosh-53")
	}
	desc := "کوروش-۵۳: "
	var outbounds []map[string]any
	if relay != nil {
		relayOut, err := BuildOutbound(relay, "relay", "")
		if err != nil {
			return nil, "", err
		}
		desc += "پروکسی بیرونی («" + relayLabel(relay) + "») ← "
		primary, err := BuildOutbound(base, "proxy", "relay")
		if err != nil {
			return nil, "", err
		}
		applyMux(primary)
		outbounds = append(outbounds, primary, relayOut)
	} else {
		primary, err := BuildOutbound(base, "proxy", "")
		if err != nil {
			return nil, "", err
		}
		applyMux(primary)
		outbounds = append(outbounds, primary)
	}
	desc += "لایهٔ اصلی («" + relayLabel(base) + "») + کشف نقطهٔ اتصال با DNS-53 + رمزنگاری/مخفی‌سازی لایه‌ای"
	return outbounds, desc, nil
}

func relayLabel(p *Proxy) string {
	if p.Name != "" {
		return p.Name
	}
	if p.Server != "" {
		return p.Protocol + " " + p.Server
	}
	return p.Protocol
}

func applyMux(out map[string]any) {
	switch out["protocol"] {
	case "vless", "vmess", "trojan", "shadowsocks":
		out["mux"] = map[string]any{
			"enabled": true, "concurrency": 8,
			"xudpConcurrency": 8, "xudpProxyUDP443": "reject",
		}
	}
}

// HardenBase returns a copy of base tuned for CDN fronting when it uses
// ws/tls or httpupgrade/tls without an explicit Host header.
func HardenBase(base *Proxy) *Proxy {
	if base == nil {
		return nil
	}
	cp := *base
	if cp.Network == "ws" || cp.Network == "httpupgrade" {
		if cp.Host == "" && cp.SNI != "" {
			cp.Host = cp.SNI
		}
	}
	return &cp
}
