package main

import (
	"flag"
	"log"
	"strings"
	"sync/atomic"
	"time"

	"github.com/miekg/dns"
)

// 1. Pre-configured "Owned" Domains
var ownedDomains = map[string]string{
	"my-app.local.":   "1.2.3.4",
	"dev.internal.":  "192.168.1.10",
	"service.cloud.": "10.0.0.50",
}

// Upstream DNS servers (configurable via flag)
var upstreamServers []string
var upstreamIdx uint32

func selectUpstream() string {
	if len(upstreamServers) == 0 {
		return ""
	}
	idx := atomic.AddUint32(&upstreamIdx, 1)
	return upstreamServers[idx%uint32(len(upstreamServers))]
}

func handleDNSRequest(w dns.ResponseWriter, r *dns.Msg) {
	m := new(dns.Msg)
	m.SetReply(r)
	m.Compress = false

	for _, q := range r.Question {
		target := strings.ToLower(q.Name)

		// 2. Check if it's an "Owned" domain
		if ip, ok := ownedDomains[target]; ok {
			log.Printf("[*] Custom Resolving: %s -> %s", target, ip)
			if q.Qtype == dns.TypeA {
				rr, _ := dns.NewRR(target + " 60 IN A " + ip)
				m.Answer = append(m.Answer, rr)
			}
		} else {
			// 3. Forward to configured upstream DNS server(s)
			upstream := selectUpstream()
			if upstream == "" {
				log.Printf("[!] No upstream DNS servers configured")
				dns.HandleFailed(w, r)
				return
			}
			log.Printf("[ ] Forwarding to Upstream (%s): %s", upstream, target)
			c := new(dns.Client)
			in, _, err := c.Exchange(r, upstream)
			if err != nil {
				log.Printf("[!] Forwarding Error: %v", err)
				dns.HandleFailed(w, r)
				return
			}
			w.WriteMsg(in)
			return
		}
	}
	w.WriteMsg(m)
}

func main() {
	port := flag.String("port", "53", "port to bind the DNS server to")
	upstreamFlag := flag.String("upstream", "8.8.8.8:53", "comma-separated list of upstream DNS servers (host:port)")
	flag.Parse()

	// Parse upstream servers list
	for _, s := range strings.Split(*upstreamFlag, ",") {
		s = strings.TrimSpace(s)
		if s != "" {
			upstreamServers = append(upstreamServers, s)
		}
	}
	if len(upstreamServers) == 0 {
		log.Fatalf("No valid upstream DNS servers provided")
	}

	// Seed random (if needed in future extensions)
	randSeed := time.Now().UnixNano()
	_ = randSeed // placeholder to avoid unused variable warning

	dns.HandleFunc(".", handleDNSRequest)

	server := &dns.Server{Addr: ":" + *port, Net: "udp"}
	log.Printf("Go DNS Gateway starting on %s...", server.Addr)

	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Failed to start server: %s", err.Error())
	}
}
