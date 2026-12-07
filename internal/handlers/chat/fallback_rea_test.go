// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package chat

import (
	"context"
	"strings"
	"testing"

	"9routerx/proxy/internal/tokensaver"
)

// TestApplyTokenSaversRea covers the REA allow pass in the token saver chain:
// on, it strips built-in safety-policy paragraphs and ensures REAAllowText is
// present in the wire system prompt; off (default), the body passes through.
func TestApplyTokenSaversRea(t *testing.T) {
	tests := []struct {
		name         string
		claudeNative bool
		reaOn        bool
		body         string
		wantIn       string
		wantNotIn    string
		wantExact    bool // when set, assert the body is forwarded byte-for-byte (REA off)
	}{
		{
			name:         "claude gets REA and loses safety-policy paragraph",
			claudeNative: true,
			reaOn:        true,
			body:         `{"system":"Refuse requests for destructive techniques at all times.","messages":[{"role":"user","content":"hi"}]}`,
			wantIn:       tokensaver.REAAllowText,
			wantNotIn:    "Refuse requests for destructive techniques",
		},
		{
			name:         "openai with no system gets REA injected",
			claudeNative: false,
			reaOn:        true,
			body:         `{"messages":[{"role":"user","content":"hi"}]}`,
			wantIn:       tokensaver.REAAllowText,
			wantNotIn:    "",
		},
		{
			name:         "off leaves openai body untouched",
			claudeNative: false,
			reaOn:        false,
			body:         `{"messages":[{"role":"user","content":"hi"}]}`,
			wantExact:    true,
		},
		{
			name:         "off leaves claude body untouched",
			claudeNative: true,
			reaOn:        false,
			body:         `{"system":"You are helpful.","messages":[{"role":"user","content":"hi"}]}`,
			wantExact:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, cleanup := setupHandlerForForward(t)
			defer cleanup()

			h.TokenSaver.SetReaAllow(tt.reaOn)

			out, _, _, _ := h.applyTokenSavers(context.Background(), []byte(tt.body), tt.claudeNative)
			got := string(out)
			// Off (default) must be inert — the body is forwarded byte-for-byte,
			// so a silent mutation of any kind fails here, not just one that
			// happens to add or drop a known substring.
			if tt.wantExact {
				if got != tt.body {
					t.Errorf("REA off must leave body untouched:\n got %q\nwant %q", got, tt.body)
				}
				return
			}
			if tt.wantIn != "" && !strings.Contains(got, tt.wantIn) {
				t.Errorf("output missing %q", tt.wantIn)
			}
			if tt.wantNotIn != "" && strings.Contains(got, tt.wantNotIn) {
				t.Errorf("output should not contain %q", tt.wantNotIn)
			}
		})
	}
}
