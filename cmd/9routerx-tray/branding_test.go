package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func traySettingsPort(t *testing.T, srv *httptest.Server) int {
	t.Helper()
	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatalf("parse test server URL: %v", err)
	}
	port := 0
	if _, err := fmt.Sscanf(u.Port(), "%d", &port); err != nil || port <= 0 {
		t.Fatalf("test server port = %q, want a numeric port", u.Port())
	}
	return port
}

func TestLoadTrayBranding(t *testing.T) {
	tests := []struct {
		name      string
		status    int
		body      string
		iconBody  string
		wantTitle string
		wantIcon  string
	}{
		{
			name:      "branding present",
			body:      `{"trayAppName":"Acme","trayIcon":"/uploads/tray.ico"}`,
			iconBody:  "icon-bytes",
			wantTitle: "Acme",
			wantIcon:  "icon-bytes",
		},
		{
			name:      "title trimmed",
			body:      `{"trayAppName":"  Acme  "}`,
			wantTitle: "Acme",
		},
		{
			name:      "empty strings fall back to defaults",
			body:      `{"trayAppName":"","trayIcon":""}`,
			wantTitle: defaultTrayTitle,
		},
		{
			name:      "missing fields fall back to defaults",
			body:      `{}`,
			wantTitle: defaultTrayTitle,
		},
		{
			name:      "wrong-typed fields fall back to defaults",
			body:      `{"trayAppName":42,"trayIcon":42}`,
			wantTitle: defaultTrayTitle,
		},
		{
			name:      "malformed JSON falls back to defaults",
			body:      `{nope`,
			wantTitle: defaultTrayTitle,
		},
		{
			name:      "non-200 falls back to defaults",
			status:    http.StatusUnauthorized,
			body:      `{"trayAppName":"Acme","trayIcon":"/uploads/tray.ico"}`,
			iconBody:  "icon-bytes",
			wantTitle: defaultTrayTitle,
		},
		{
			name:      "rejected icon scheme keeps title and drops icon",
			body:      `{"trayAppName":"Acme","trayIcon":"http://example.com/tray.ico"}`,
			iconBody:  "icon-bytes",
			wantTitle: "Acme",
		},
		{
			name:      "oversize icon is dropped",
			body:      `{"trayAppName":"Acme","trayIcon":"/uploads/tray.ico"}`,
			iconBody:  strings.Repeat("a", (1<<20)+1),
			wantTitle: "Acme",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status := tt.status
			if status == 0 {
				status = http.StatusOK
			}
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/api/settings" {
					w.WriteHeader(status)
					fmt.Fprint(w, tt.body)
					return
				}
				fmt.Fprint(w, tt.iconBody)
			}))
			t.Cleanup(srv.Close)

			got := loadTrayBranding(traySettingsPort(t, srv))
			if got.Title != tt.wantTitle {
				t.Errorf("loadTrayBranding().Title = %q, want %q", got.Title, tt.wantTitle)
			}
			if string(got.Icon) != tt.wantIcon {
				t.Errorf("loadTrayBranding().Icon = %d bytes, want %d bytes", len(got.Icon), len(tt.wantIcon))
			}
		})
	}
}

func TestLoadTrayBrandingUnreachable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	port := traySettingsPort(t, srv)
	srv.Close()

	tests := []struct {
		name string
		port int
	}{
		{name: "server unreachable", port: port},
		{name: "zero port", port: 0},
		{name: "negative port", port: -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := loadTrayBranding(tt.port)
			if got.Title != defaultTrayTitle {
				t.Errorf("loadTrayBranding(%d).Title = %q, want %q", tt.port, got.Title, defaultTrayTitle)
			}
			if len(got.Icon) != 0 {
				t.Errorf("loadTrayBranding(%d).Icon = %d bytes, want 0", tt.port, len(got.Icon))
			}
		})
	}
}

func TestLoadTrayBrandingFromHTTPSIcon(t *testing.T) {
	var srv *httptest.Server
	srv = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/settings":
			fmt.Fprintf(w, `{"trayAppName":"Acme","trayIcon":%q}`, srv.URL+"/icon.ico")
		case "/icon.ico":
			fmt.Fprint(w, "https-icon-bytes")
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	got := loadTrayBrandingFrom(srv.Client(), srv.URL)
	if got.Title != "Acme" {
		t.Errorf("loadTrayBrandingFrom().Title = %q, want %q", got.Title, "Acme")
	}
	if string(got.Icon) != "https-icon-bytes" {
		t.Errorf("loadTrayBrandingFrom().Icon = %q, want %q", got.Icon, "https-icon-bytes")
	}
}

func TestLoadTrayBrandingIconRedirectRejected(t *testing.T) {
	plain := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "plain-icon-bytes")
	}))
	t.Cleanup(plain.Close)

	var srv *httptest.Server
	srv = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/settings":
			fmt.Fprintf(w, `{"trayAppName":"Acme","trayIcon":%q}`, srv.URL+"/icon.ico")
		case "/icon.ico":
			http.Redirect(w, r, plain.URL+"/icon.ico", http.StatusFound)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	got := loadTrayBrandingFrom(srv.Client(), srv.URL)
	if got.Title != "Acme" {
		t.Errorf("loadTrayBrandingFrom().Title = %q, want %q", got.Title, "Acme")
	}
	if got.Icon != nil {
		t.Errorf("loadTrayBrandingFrom().Icon = %q, want nil (redirect off the https host must not be followed)", got.Icon)
	}
}

func TestResolveTrayIconURL(t *testing.T) {
	const base = "http://127.0.0.1:20128"
	tests := []struct {
		name   string
		base   string
		raw    string
		want   string
		wantOK bool
	}{
		{name: "uploads path resolves on loopback base", base: base, raw: "/uploads/tray.ico", want: "http://127.0.0.1:20128/uploads/tray.ico", wantOK: true},
		{name: "trailing slash base does not double slash", base: base + "/", raw: "/uploads/tray.ico", want: "http://127.0.0.1:20128/uploads/tray.ico", wantOK: true},
		{name: "https allowed", base: base, raw: "https://example.com/tray.ico", want: "https://example.com/tray.ico", wantOK: true},
		{name: "empty rejected", base: base, raw: "", wantOK: false},
		{name: "http rejected", base: base, raw: "http://example.com/tray.ico", wantOK: false},
		{name: "protocol-relative rejected", base: base, raw: "//example.com/tray.ico", wantOK: false},
		{name: "bare relative rejected", base: base, raw: "tray.ico", wantOK: false},
		{name: "non-uploads absolute path rejected", base: base, raw: "/other/tray.ico", wantOK: false},
		{name: "traversal rejected", base: base, raw: "/uploads/../secret", wantOK: false},
		{name: "query on uploads rejected", base: base, raw: "/uploads/tray.ico?x=1", wantOK: false},
		{name: "https without host rejected", base: base, raw: "https://", wantOK: false},
		{name: "https with userinfo rejected", base: base, raw: "https://user:pass@example.com/tray.ico", wantOK: false},
		{name: "javascript scheme rejected", base: base, raw: "javascript:alert(1)", wantOK: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := resolveTrayIconURL(tt.base, tt.raw)
			if ok != tt.wantOK {
				t.Fatalf("resolveTrayIconURL(%q, %q) ok = %v, want %v", tt.base, tt.raw, ok, tt.wantOK)
			}
			if got != tt.want {
				t.Errorf("resolveTrayIconURL(%q, %q) = %q, want %q", tt.base, tt.raw, got, tt.want)
			}
		})
	}
}
