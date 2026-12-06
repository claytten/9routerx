// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package shared

import (
	"testing"

	"9routerx/proxy/internal/db"
)

func TestTokenSaverReaAllow(t *testing.T) {
	tests := []struct {
		name string
		set  bool
		want bool
	}{
		{"default off", false, false},
		{"toggle on", true, true},
		{"toggle off", false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := NewTokenSaverConfig(false, false, false)
			if got := c.ReaAllowEnabled(); got != false {
				t.Fatalf("default = %v, want false", got)
			}
			c.SetReaAllow(tt.set)
			if got := c.ReaAllowEnabled(); got != tt.want {
				t.Fatalf("after SetReaAllow(%v) = %v, want %v", tt.set, got, tt.want)
			}
		})
	}
}

func TestFromSettingsReaAllow(t *testing.T) {
	c := NewTokenSaverConfig(false, false, false)
	s := &db.SettingsData{}
	s.ReaAllowEnabled = true
	c.UpdateFromSettings(s)
	if !c.ReaAllowEnabled() {
		t.Fatal("UpdateFromSettings did not wire ReaAllowEnabled")
	}
	s.ReaAllowEnabled = false
	c2 := NewTokenSaverConfig(false, false, false)
	c2.UpdateFromSettings(s)
	if c2.ReaAllowEnabled() {
		t.Fatal("UpdateFromSettings turned ReaAllowEnabled on with false input")
	}
}
