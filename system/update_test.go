package system

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		version, than string
		want          bool
	}{{"1.2.0", "1.1.9", true}, {"1.10.0", "1.9.0", true}, {"1.2.0", "1.2.0", false}, {"1.1.0", "1.2.0", false}, {"2.0.0", "1.9.9", true}} {
		if newer(c.version, c.than) != c.want {
			t.Error(c)
		}
	}
}

func TestReleaseIsCheckedBeforeUse(t *testing.T) {
	body := strings.Repeat("program", 1000)
	sum := sha256.Sum256([]byte(body))
	sums := hex.EncodeToString(sum[:]) + "  SmartDNS.exe\n"
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest":
			http.Redirect(w, r, "/tag/v9.8.7", http.StatusFound)
		case "/download/v9.8.7/SmartDNS.exe":
			w.Write([]byte(body))
		case "/download/v9.8.7/SmartDNS.exe.sha256":
			w.Write([]byte(sums))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	page, transport := releasePage, http.DefaultTransport
	releasePage, http.DefaultTransport = server.URL, server.Client().Transport
	defer func() { releasePage, http.DefaultTransport = page, transport }()

	if v, err := NewVersion(t.Context(), "1.2.0"); err != nil || v != "9.8.7" {
		t.Fatal(v, err)
	}
	if v, err := NewVersion(t.Context(), "9.8.7"); err != nil || v != "" {
		t.Fatal(v, err)
	}
	file, err := fetchRelease(t.Context(), "9.8.7", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(file); string(data) != body {
		t.Fatal("the file differs")
	}
	body += "!"
	if _, err := fetchRelease(t.Context(), "9.8.7", t.TempDir()); err != errBadFile {
		t.Fatal("a changed file was accepted:", err)
	}
	if _, err := fetchRelease(t.Context(), "1.0.0", t.TempDir()); err != errDownload {
		t.Fatal(err)
	}
}
