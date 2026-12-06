package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"
)

// defaultTrayTitle is the tray title before the gateway answers, and the
// fallback for every branding read failure: an unreadable setting must render
// the default title, never an empty one.
const defaultTrayTitle = "9RouterX"

// trayBranding carries the settings the tray renders: the title and, when a
// valid trayIcon was fetched, its bytes. Icon is nil unless a download
// succeeded, so callers fall back to the embedded trayIcon.
type trayBranding struct {
	Title string
	Icon  []byte
}

// Bounds for the startup branding read: tight enough that a dead or hung
// gateway cannot stall tray start, generous enough for a local gateway.
const (
	brandingTimeout    = 3 * time.Second
	maxTrayIconBytes   = 1 << 20
	maxBrandingBodyLen = 64 << 10
)

func defaultBranding() trayBranding {
	return trayBranding{Title: defaultTrayTitle}
}

// loadTrayBranding reads trayAppName and trayIcon from the gateway's settings
// row, once, at startup.
//
// Every failure path — missing port, unreachable gateway, non-200, bad JSON,
// empty or wrong-typed fields — returns defaults with no icon. Branding must
// never fail or meaningfully delay tray start.
func loadTrayBranding(port int) trayBranding {
	if port <= 0 {
		return defaultBranding()
	}
	base := fmt.Sprintf("http://127.0.0.1:%d", port)
	return loadTrayBrandingFrom(&http.Client{Timeout: brandingTimeout}, base)
}

func loadTrayBrandingFrom(client *http.Client, base string) trayBranding {
	branding := defaultBranding()
	if client == nil {
		client = &http.Client{Timeout: brandingTimeout}
	}
	resp, err := client.Get(base + "/api/settings")
	if err != nil {
		return branding
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return branding
	}
	var settings map[string]any
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxBrandingBodyLen)).Decode(&settings); err != nil {
		return branding
	}
	if name, ok := settings["trayAppName"].(string); ok && strings.TrimSpace(name) != "" {
		branding.Title = strings.TrimSpace(name)
	}
	iconRaw, _ := settings["trayIcon"].(string)
	if iconURL, ok := resolveTrayIconURL(base, iconRaw); ok {
		branding.Icon = downloadTrayIcon(client, iconURL)
	}
	return branding
}

// resolveTrayIconURL accepts only a local /uploads/... path (resolved against
// the loopback gateway base) or an https:// URL without userinfo. Everything
// else — http, protocol-relative, relative or traversal paths — is rejected
// so a setting value can never steer the tray at an arbitrary local service.
func resolveTrayIconURL(base, raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", false
	}
	if strings.HasPrefix(raw, "/uploads/") {
		if strings.Contains(raw, "..") || strings.Contains(raw, `\`) || strings.ContainsAny(raw, "?#") || path.Clean(raw) != raw {
			return "", false
		}
		return strings.TrimSuffix(base, "/") + raw, true
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil {
		return "", false
	}
	return raw, true
}

func downloadTrayIcon(client *http.Client, iconURL string) []byte {
	if client == nil {
		client = &http.Client{Timeout: brandingTimeout}
	}
	// Follow redirects only from an https icon to the same host over https:
	// a redirect is the one path where a vetted icon URL could otherwise
	// steer the tray at an arbitrary scheme or internal host.
	c := *client
	c.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) == 0 {
			return http.ErrUseLastResponse
		}
		first := via[0].URL
		if first.Scheme != "https" || req.URL.Scheme != "https" || req.URL.Host != first.Host || req.URL.User != nil {
			return http.ErrUseLastResponse
		}
		return nil
	}
	resp, err := c.Get(iconURL)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, maxTrayIconBytes+1))
	if err != nil || len(b) == 0 || len(b) > maxTrayIconBytes {
		return nil
	}
	return b
}
