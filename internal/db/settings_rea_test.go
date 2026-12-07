// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package db

import "testing"

func TestParseSettingsReaAllow(t *testing.T) {
	t.Run("defaults to false when absent", func(t *testing.T) {
		s, ok := parseSettings(`{}`)
		if !ok {
			t.Fatal("parseSettings reported not-ok for empty object")
		}
		if s.ReaAllowEnabled {
			t.Fatal("default ReaAllowEnabled = true, want false")
		}
	})

	t.Run("parses explicit true", func(t *testing.T) {
		s, ok := parseSettings(`{"reaAllowEnabled":true}`)
		if !ok {
			t.Fatal("parseSettings reported not-ok for reaAllowEnabled:true")
		}
		if !s.ReaAllowEnabled {
			t.Fatal("ReaAllowEnabled = false, want true after parse of {\"reaAllowEnabled\":true}")
		}
	})

	t.Run("parses explicit false", func(t *testing.T) {
		s, ok := parseSettings(`{"reaAllowEnabled":false}`)
		if !ok {
			t.Fatal("parseSettings reported not-ok for reaAllowEnabled:false")
		}
		if s.ReaAllowEnabled {
			t.Fatal("ReaAllowEnabled = true, want false after parse of {\"reaAllowEnabled\":false}")
		}
	})

	t.Run("defaults constructor leaves it false", func(t *testing.T) {
		if DefaultSettings().ReaAllowEnabled {
			t.Fatal("DefaultSettings().ReaAllowEnabled = true, want false")
		}
	})
}
