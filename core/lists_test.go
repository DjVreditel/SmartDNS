package core

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

func TestListFormats(t *testing.T) {
	text := `[Adblock Plus 2.0]
! comment
0.0.0.0 hosts.example
127.0.0.1 localhost
plain.example
www.only.example
*.wild.example
||adblock.example^
||important.example^$important
||third.example^$third-party
||off.example^$badfilter
@@||allowed.example^
example.com##.banner
/^ads[0-9]+\./
`
	want := []string{"hosts.example", "plain.example", "www.only.example", "wild.example", "adblock.example", "important.example"}
	if got := ParseHosts(text); !slices.Equal(got, want) {
		t.Fatal(got)
	}
}

func TestListFromALinkIsRefreshed(t *testing.T) {
	var asked atomic.Int32
	body := "ads.example\n"
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		if body == "" {
			http.NotFound(w, r)
			return
		}
		w.Write([]byte(body))
	}))
	defer server.Close()
	saved := listClient
	listClient = server.Client()
	defer func() { listClient = saved }()

	e := siteWorld(t, &siteServer{})
	link := server.URL + "/ads.txt"
	if err := e.SetSettings(Settings{Rules: []Rule{{ID: "ads", Name: "Ads", Action: Block, URL: link, File: link}}}); err != nil {
		t.Fatal(err)
	}
	e.refreshLists(t.Context())
	e.refreshLists(t.Context())
	rule := e.Settings().Rules[0]
	if asked.Load() != 1 || rule.FileCount != 1 || rule.Updated == 0 {
		t.Fatal(asked.Load(), rule)
	}
	if got, _ := e.pick("cdn.ads.example"); got.ID != "ads" {
		t.Fatal(got)
	}

	body = ""
	e.mu.Lock()
	e.cfg.Settings.Rules[0].Updated = time.Now().Add(-48 * time.Hour).UnixMilli()
	e.mu.Unlock()
	e.refreshLists(t.Context())
	e.refreshLists(t.Context())
	if asked.Load() != 2 || e.Settings().Rules[0].FileCount != 1 {
		t.Fatal(asked.Load(), e.Settings().Rules[0])
	}
}

func TestListUpdateModes(t *testing.T) {
	var asked atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		w.Write([]byte("ads.example\n"))
	}))
	defer server.Close()
	saved := listClient
	listClient = server.Client()
	defer func() { listClient = saved }()

	e := siteWorld(t, &siteServer{})
	link := server.URL + "/ads.txt"
	for _, mode := range []ListUpdate{ListsOff, ListsOnLaunch} {
		rules := []Rule{{ID: "ads", Name: "Ads", Action: Block, URL: link, File: link}}
		if err := e.SetSettings(Settings{Rules: rules, ListUpdate: mode}); err != nil {
			t.Fatal(err)
		}
		e.refreshLists(t.Context())
		if asked.Load() != 0 {
			t.Fatal(mode, asked.Load())
		}
	}
	e.RefreshLists()
	e.refreshLists(t.Context())
	e.RefreshLists()
	e.refreshLists(t.Context())
	if asked.Load() != 1 || e.Settings().Rules[0].FileCount != 1 {
		t.Fatal(asked.Load(), e.Settings().Rules[0])
	}
	if err := e.SetSettings(Settings{ListUpdate: "5m"}); err == nil {
		t.Fatal("an unknown period is accepted")
	}
}
