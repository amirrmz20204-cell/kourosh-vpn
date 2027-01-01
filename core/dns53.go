package kourosh

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"sort"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/dns/dnsmessage"
)

// DNS53Resolvers are public and Iranian DNS resolvers that are commonly
// reachable on UDP/TCP port 53 even when the national network filters most
// foreign traffic. The scanner tests all of them in parallel.
var DNS53Resolvers = []string{
	"178.22.122.100", // Shecan
	"185.51.200.2",   // Radar
	"10.202.10.202",  // 403 (Began)
	"10.202.10.102",  // 403 (Began)
	"185.55.226.26",  // DNSPro
	"185.55.225.25",  // DNSPro
	"217.218.155.155",
	"217.218.127.127",
	"5.202.100.100",
	"91.107.255.255",
	"8.8.8.8",
	"8.8.4.4",
	"1.1.1.1",
	"1.0.0.1",
	"9.9.9.9",
	"149.112.112.112",
	"208.67.222.222",
	"208.67.220.220",
	"4.2.2.4",
	"64.6.64.6",
	"77.88.8.8",
	"78.157.42.100",
}

// DNSResult describes one resolver tested on port 53.
type DNSResult struct {
	Server string   `json:"server"`
	RTTMs  int64    `json:"rtt_ms"`
	TCPMs  int64    `json:"tcp53_ms"`
	OK     bool     `json:"ok"`
	TCPOK  bool     `json:"tcp53_ok"`
	IPs    []string `json:"ips,omitempty"`
	Error  string   `json:"error,omitempty"`
}

func buildAQuery(domain string) ([]byte, uint16) {
	id := uint16(time.Now().UnixNano() & 0xffff)
	msg := dnsmessage.Message{
		Header:    dnsmessage.Header{ID: id, RecursionDesired: true, RecursionAvailable: true},
		Questions: []dnsmessage.Question{{
			Name:  dnsmessage.MustNewName(ensureDot(domain)),
			Type:  dnsmessage.TypeA,
			Class: dnsmessage.ClassINET,
		}},
	}
	b, _ := msg.Pack()
	return b, id
}

func ensureDot(d string) string {
	if strings.HasSuffix(d, ".") {
		return d
	}
	return d + "."
}

func parseA(resp []byte) ([]string, error) {
	var p dnsmessage.Parser
	h, err := p.Start(resp)
	if err != nil {
		return nil, err
	}
	if h.RCode != dnsmessage.RCodeSuccess {
		return nil, fmt.Errorf("dns rcode %v", h.RCode)
	}
	if _, err := p.AllQuestions(); err != nil {
		return nil, err
	}
	var ips []string
	for {
		ah, err := p.AnswerHeader()
		if errors.Is(err, dnsmessage.ErrSectionDone) {
			break
		}
		if err != nil {
			return nil, err
		}
		switch ah.Type {
		case dnsmessage.TypeA:
			r, err := p.AResource()
			if err != nil {
				return nil, err
			}
			ips = append(ips, net.IP(r.A[:]).String())
		case dnsmessage.TypeCNAME:
			if _, err := p.CNAMEResource(); err != nil {
				return nil, err
			}
		default:
			if err := p.SkipAnswer(); err != nil {
				return nil, err
			}
		}
	}
	return ips, nil
}

// queryUDP53 sends one A query to server:53 over UDP and returns RTT + answers.
func queryUDP53(server, domain string, timeout time.Duration) ([]string, time.Duration, error) {
	q, id := buildAQuery(domain)
	c, err := net.DialTimeout("udp", net.JoinHostPort(server, "53"), timeout)
	if err != nil {
		return nil, 0, err
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(timeout))
	start := time.Now()
	if _, err := c.Write(q); err != nil {
		return nil, 0, err
	}
	buf := make([]byte, 1500)
	n, err := c.Read(buf)
	if err != nil {
		return nil, 0, err
	}
	rtt := time.Since(start)
	if n < 12 || binary.BigEndian.Uint16(buf[0:2]) != id {
		return nil, rtt, errors.New("bad dns reply")
	}
	ips, err := parseA(buf[:n])
	return ips, rtt, err
}

// queryTCP53 sends one A query over TCP port 53. TCP/53 is also a base
// transport for DNS tunneling methods.
func queryTCP53(server, domain string, timeout time.Duration) ([]string, time.Duration, error) {
	q, id := buildAQuery(domain)
	start := time.Now()
	c, err := net.DialTimeout("tcp", net.JoinHostPort(server, "53"), timeout)
	if err != nil {
		return nil, 0, err
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(timeout))
	hdr := make([]byte, 2)
	binary.BigEndian.PutUint16(hdr, uint16(len(q)))
	if _, err := c.Write(append(hdr, q...)); err != nil {
		return nil, 0, err
	}
	if _, err := io.ReadFull(c, hdr); err != nil {
		return nil, 0, err
	}
	resp := make([]byte, binary.BigEndian.Uint16(hdr))
	if _, err := io.ReadFull(c, resp); err != nil {
		return nil, 0, err
	}
	rtt := time.Since(start)
	if len(resp) < 12 || binary.BigEndian.Uint16(resp[0:2]) != id {
		return nil, rtt, errors.New("bad dns tcp reply")
	}
	ips, err := parseA(resp)
	return ips, rtt, err
}

// ProbeResolver tests one resolver on UDP/53 and TCP/53 for a domain.
func ProbeResolver(server, domain string, timeout time.Duration) DNSResult {
	res := DNSResult{Server: server}
	ips, rtt, err := queryUDP53(server, domain, timeout)
	if err != nil {
		tips, trtt, terr := queryTCP53(server, domain, timeout)
		if terr == nil {
			res.OK = true
			res.RTTMs = trtt.Milliseconds()
			res.IPs = tips
			res.TCPOK = true
			res.TCPMs = trtt.Milliseconds()
			return res
		}
		res.Error = err.Error()
		return res
	}
	if len(ips) == 0 {
		ips, _, _ = queryTCP53(server, domain, timeout)
	}
	res.OK = true
	res.RTTMs = rtt.Milliseconds()
	res.IPs = ips
	if tips, trtt, terr := queryTCP53(server, domain, timeout); terr == nil && len(tips) > 0 {
		res.TCPOK = true
		res.TCPMs = trtt.Milliseconds()
		if len(res.IPs) == 0 {
			res.IPs = tips
		}
	}
	return res
}

// ScanDNS53 tests every resolver on port 53 in parallel and returns them
// sorted: working resolvers first, then lowest latency.
func ScanDNS53(domain string, timeout time.Duration) []DNSResult {
	if domain == "" {
		domain = "www.aparat.com"
	}
	var (
		mu      sync.Mutex
		wg      sync.WaitGroup
		results []DNSResult
	)
	sem := make(chan struct{}, 16)
	for _, srv := range DNS53Resolvers {
		wg.Add(1)
		go func(srv string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			r := ProbeResolver(srv, domain, timeout)
			mu.Lock()
			results = append(results, r)
			mu.Unlock()
		}(srv)
	}
	wg.Wait()
	sort.SliceStable(results, func(i, j int) bool {
		a, b := results[i], results[j]
		if a.OK != b.OK {
			return a.OK
		}
		return a.RTTMs < b.RTTMs
	})
	return results
}

// ResolveVia resolves a domain to IPv4 addresses using one specific resolver
// on port 53. It tries UDP first, then TCP.
func ResolveVia(server, domain string, timeout time.Duration) ([]string, error) {
	if ip := net.ParseIP(domain); ip != nil {
		return []string{ip.String()}, nil
	}
	if server == "" {
		return nil, errors.New("empty resolver")
	}
	ips, _, err := queryUDP53(server, domain, timeout)
	if err == nil && len(ips) > 0 {
		return ips, nil
	}
	ips, _, err = queryTCP53(server, domain, timeout)
	if err == nil && len(ips) > 0 {
		return ips, nil
	}
	if err != nil {
		return nil, err
	}
	return nil, errors.New("no A records")
}
