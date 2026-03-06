package main

import (
	"flag"
	"log"
	"strings"

	"github.com/miekg/dns"
)

// 1. Pre-configured "Owned" Domains
var ownedDomains = map[string]string{
	"my-app.local.":  "1.2.3.4",
	"dev.internal.":  "192.168.1.10",
	"service.cloud.": "10.0.0.50",
}

const upstreamDNS = "8.8.8.8:53"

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
			// 3. Let System/Public DNS "take over" (Forwarding)
			log.Printf("[ ] Forwarding to Upstream: %s", target)
			c := new(dns.Client)
			in, _, err := c.Exchange(r, upstreamDNS)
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
	flag.Parse()

	dns.HandleFunc(".", handleDNSRequest)

	server := &dns.Server{Addr: ":" + *port, Net: "udp"}
	log.Printf("Go DNS Gateway starting on %s...", server.Addr)
	
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Failed to start server: %s", err.Error())
	}
}
