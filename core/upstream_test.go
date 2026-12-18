package core

import (
	"crypto/tls"
	"crypto/x509"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/miekg/dns"
)

func TestRetryOpensANewConnection(t *testing.T) {
	var asked, opened atomic.Int32
	web := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if asked.Add(1) == 1 {
			<-r.Context().Done()
			return
		}
		serveDoH(w, r)
	}))
	web.EnableHTTP2 = true
	web.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			opened.Add(1)
		}
	}
	web.StartTLS()
	defer web.Close()
	pool := x509.NewCertPool()
	pool.AddCert(web.Certificate())
	link := must(ParseLink("https://" + web.Listener.Addr().String() + "/dns-query/" + token))
	u := newUpstream(link, nil, func() string { return "" }, func(string) {}, &tls.Config{RootCAs: pool})
	defer u.close()

	r, err := u.ask(t.Context(), new(dns.Msg).SetQuestion("example.com.", dns.TypeA))
	if err != nil || len(r.Answer) == 0 {
		t.Fatalf("retry did not answer: %v", err)
	}
	if opened.Load() != 2 {
		t.Fatalf("retry reused the stuck connection: %d connections", opened.Load())
	}
}
