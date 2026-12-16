package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"io"
	"log"
	"math/big"
	"net"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/miekg/dns"
)

const token = "e2e-token-e2e-token-e2e"

var listed = []string{"example.org", "icanhazip.com"}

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

func main() {
	ip := os.Args[1]
	name := strings.ReplaceAll(ip, ".", "-") + ".nip.io"
	config := &tls.Config{Certificates: []tls.Certificate{certificate(ip, name)}}
	mux := http.NewServeMux()
	mux.HandleFunc("/routes/"+token, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		io.WriteString(w, strings.Join(listed, "\n"))
	})
	mux.HandleFunc("/dns-query/"+token, func(w http.ResponseWriter, r *http.Request) {
		if _, err := os.Stat("/out/revoked"); err == nil {
			http.Error(w, "", http.StatusForbidden)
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
		if slices.ContainsFunc(listed, func(s string) bool { return asked == s || strings.HasSuffix(asked, "."+s) }) {
			if q.Question[0].Qtype == dns.TypeA {
				a.Answer = []dns.RR{&dns.A{Hdr: dns.RR_Header{Name: q.Question[0].Name, Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: 60}, A: net.ParseIP(ip)}}
			}
		} else if real, _, err := new(dns.Client).Exchange(q, "1.1.1.1:53"); err == nil {
			a = real
		}
		data, _ := a.Pack()
		w.Header().Set("Content-Type", "application/dns-message")
		w.Write(data)
	})
	proxy := &http.Server{Addr: ":443", TLSConfig: config, Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "via smart dns") })}
	go proxy.ListenAndServeTLS("", "")
	fmt.Printf("https://%s:8443/dns-query/%s\n", name, token)
	log.Fatal((&http.Server{Addr: ":8443", TLSConfig: config, Handler: mux}).ListenAndServeTLS("", ""))
}
