package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"log"
	"math/big"
	"net"
	"net/http"
	"os"
	"path"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/miekg/dns"
)

var tokens = []string{"e2e-token-e2e-token-e2e", "e2e-other-e2e-other-e2e"}

var (
	listed  = []string{"example.org", "icanhazip.com"}
	never   = []string{}
	sources = []string{}
	changed = time.Now().Truncate(time.Second)
	lock    sync.Mutex
)

func present(flag string) bool {
	_, err := os.Stat("/out/" + flag)
	return err == nil
}

func onList(name string) bool {
	lock.Lock()
	defer lock.Unlock()
	return slices.ContainsFunc(listed, func(s string) bool { return name == s || strings.HasSuffix(name, "."+s) })
}

func give(q *dns.Msg, ip string) *dns.Msg {
	a := new(dns.Msg).SetReply(q)
	if q.Question[0].Qtype == dns.TypeA {
		a.Answer = []dns.RR{&dns.A{Hdr: dns.RR_Header{Name: q.Question[0].Name, Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: 5}, A: net.ParseIP(ip)}}
	}
	return a
}

func sites(w http.ResponseWriter, r *http.Request) {
	if present("old-server") {
		http.NotFound(w, r)
		return
	}
	if present("slow") {
		time.Sleep(8 * time.Second)
	}
	if present("frozen") {
		http.Error(w, "", http.StatusBadGateway)
		return
	}
	lock.Lock()
	defer lock.Unlock()
	editor := present("editor")
	if r.Method == http.MethodPost {
		var body struct {
			Action  string
			Domains []string
			URL     string
		}
		if !editor || json.NewDecoder(r.Body).Decode(&body) != nil {
			http.Error(w, "{}", http.StatusForbidden)
			return
		}
		switch body.Action {
		case "addSource":
			sources = append(slices.DeleteFunc(sources, func(s string) bool { return s == body.URL }), body.URL)
		case "delSource":
			sources = slices.DeleteFunc(sources, func(s string) bool { return s == body.URL })
		}
		for _, name := range body.Domains {
			same := func(s string) bool { return s == name }
			listed, never = slices.DeleteFunc(listed, same), slices.DeleteFunc(never, same)
			switch body.Action {
			case "add":
				listed = append(listed, name)
			case "del":
				never = append(never, name)
			}
		}
		changed = time.Now().Truncate(time.Second)
	}
	type rule struct {
		Domain string `json:"domain"`
		Kind   string `json:"kind"`
	}
	rules := []rule{}
	if editor {
		for _, name := range never {
			rules = append(rules, rule{name, "never"})
		}
	}
	w.Header().Set("Content-Type", "application/json")
	shared := []string{}
	if editor {
		shared = sources
	}
	reply := map[string]any{"canEdit": editor, "rules": rules, "sources": shared}
	if present("old-panel") {
		delete(reply, "sources")
	}
	json.NewEncoder(w).Encode(reply)
}

func certificate(ip, name string) tls.Certificate {
	if saved, err := tls.LoadX509KeyPair("/out/ca.crt", "/out/ca.key"); err == nil && saved.Leaf.VerifyHostname(name) == nil {
		return saved
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		log.Fatal(err)
	}
	c := &x509.Certificate{SerialNumber: big.NewInt(time.Now().UnixNano()), Subject: pkix.Name{CommonName: "Smart DNS e2e"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(72 * time.Hour), IsCA: true, BasicConstraintsValid: true,
		KeyUsage: x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames: append([]string{name}, listed...), IPAddresses: []net.IP{net.ParseIP(ip)}}
	der, err := x509.CreateCertificate(rand.Reader, c, c, &key.PublicKey, key)
	if err != nil {
		log.Fatal(err)
	}
	secret, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		log.Fatal(err)
	}
	os.WriteFile("/out/ca.key", pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: secret}), 0o600)
	os.WriteFile("/out/ca.crt", pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o644)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
}

func known(serve http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !slices.Contains(tokens, r.PathValue("token")) {
			http.NotFound(w, r)
			return
		}
		serve(w, r)
	}
}

func main() {
	ip := os.Args[1]
	name := strings.ReplaceAll(ip, ".", "-") + ".nip.io"
	config := &tls.Config{Certificates: []tls.Certificate{certificate(ip, name)}}
	resolv, err := dns.ClientConfigFromFile("/etc/resolv.conf")
	if err != nil {
		log.Fatal(err)
	}
	ask := net.JoinHostPort(resolv.Servers[0], resolv.Port)
	mux := http.NewServeMux()
	mux.HandleFunc("/routes/{token}", known(func(w http.ResponseWriter, r *http.Request) {
		lock.Lock()
		defer lock.Unlock()
		if present("grow") && !slices.Contains(listed, "example.edu") {
			listed, changed = append(listed, "example.edu"), time.Now().Truncate(time.Second)
		}
		w.Header().Set("Content-Type", "text/plain")
		http.ServeContent(w, r, "", changed, strings.NewReader(strings.Join(listed, "\n")))
	}))
	mux.HandleFunc("/sites/{token}", known(sites))
	mux.HandleFunc("/lists/{file}", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("list %s", r.PathValue("file"))
		http.ServeFile(w, r, "/out/lists/"+path.Base(r.PathValue("file")))
	})
	mux.HandleFunc("/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		version, _ := os.ReadFile("/out/release/version")
		http.Redirect(w, r, "/releases/tag/v"+strings.TrimSpace(string(version)), http.StatusFound)
	})
	mux.HandleFunc("/releases/download/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "/out/release/"+path.Base(r.URL.Path))
	})
	mux.HandleFunc("/dns-query/{token}", known(func(w http.ResponseWriter, r *http.Request) {
		if present("revoked") {
			http.Error(w, "", http.StatusForbidden)
			return
		}
		if present("portal") {
			http.Error(w, "", http.StatusBadGateway)
			return
		}
		body, _ := io.ReadAll(r.Body)
		q := new(dns.Msg)
		if q.Unpack(body) != nil || len(q.Question) != 1 {
			http.Error(w, "", http.StatusBadRequest)
			return
		}
		asked := strings.TrimSuffix(strings.ToLower(q.Question[0].Name), ".")
		a := new(dns.Msg).SetReply(q)
		if onList(asked) {
			a = give(q, ip)
		} else if real, _, err := new(dns.Client).Exchange(q, ask); err == nil {
			a = real
		}
		data, _ := a.Pack()
		w.Header().Set("Content-Type", "application/dns-message")
		w.Write(data)
	}))
	proxy := &http.Server{Addr: ":443", TLSConfig: config, Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "via smart dns") })}
	go proxy.ListenAndServeTLS("", "")
	plain := dns.HandlerFunc(func(w dns.ResponseWriter, q *dns.Msg) {
		if present("portal") {
			w.WriteMsg(give(q, ip))
		} else if real, _, err := new(dns.Client).Exchange(q, ask); err == nil {
			w.WriteMsg(real)
		}
	})
	go (&dns.Server{Addr: ":53", Net: "udp", Handler: plain}).ListenAndServe()
	go http.ListenAndServe(":80", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != "login.hotel.example" {
			http.Redirect(w, r, "http://login.hotel.example/", http.StatusFound)
			return
		}
		fmt.Fprint(w, "<h1>Hotel Wi-Fi</h1>")
	}))
	for _, token := range tokens {
		fmt.Printf("https://%s:8443/dns-query/%s\n", name, token)
	}
	log.Fatal((&http.Server{Addr: ":8443", TLSConfig: config, Handler: mux}).ListenAndServeTLS("", ""))
}
