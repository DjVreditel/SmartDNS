package main

import (
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"smartdns-client/core"
)

func TestOpenSiteNamesTheBrokenStage(t *testing.T) {
	good := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusForbidden) }))
	defer good.Close()
	trusted := func() *http.Transport { return good.Client().Transport.(*http.Transport).Clone() }
	closed, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	closed.Close()
	for _, c := range []struct {
		name, address, server string
		transport             *http.Transport
		want                  Opened
	}{
		{"answers", good.URL, "127.0.0.1", trusted(), Opened{Status: 403, IP: "127.0.0.1", ViaServer: true}},
		{"not through the server", good.URL, "192.0.2.1", trusted(), Opened{Status: 403, IP: "127.0.0.1"}},
		{"wrong certificate", good.URL, "127.0.0.1", &http.Transport{}, Opened{Stage: stageTLS}},
		{"nobody listens", "https://localhost:" + portOf(closed), "", &http.Transport{}, Opened{Stage: stageConnect}},
		{"no address", "https://nowhere.invalid", "", &http.Transport{}, Opened{Stage: stageDNS}},
	} {
		got, err := openSite(t.Context(), c.address, c.server, c.transport)
		got.MS = 0
		if err != nil || got != c.want {
			t.Errorf("%s: %+v, want %+v, %v", c.name, got, c.want, err)
		}
	}
}

func portOf(l net.Listener) string {
	_, port, _ := net.SplitHostPort(l.Addr().String())
	return port
}

func TestTryOpenStaysHomeWhileTheInternetIsClosed(t *testing.T) {
	got, err := tryOpen(t.Context(), "chat.example", core.State{On: true, Mode: core.Lock, Health: core.Down})
	if err != nil || got.Stage != stageClosed {
		t.Fatal(got, err)
	}
	if _, err := tryOpen(t.Context(), "не сайт", core.State{}); err == nil {
		t.Fatal("a bad address was accepted")
	}
}
