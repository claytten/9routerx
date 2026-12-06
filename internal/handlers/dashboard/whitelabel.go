package dashboard

import (
	"net/url"
	"strings"
)

// White-label branding keys written by Settings > White-label branding card and
// read by the sidebar / login screen / tray companion.
const (
	appNameSettingKey        = "appName"
	appLogoUrlSettingKey     = "appLogoUrl"
	appDescriptionSettingKey = "appDescription"
	appTaglineSettingKey     = "appTagline"
	loginLogoSettingKey      = "loginLogo"
	trayAppNameSettingKey    = "trayAppName"
	trayIconSettingKey       = "trayIcon"
)

const (
	maxAppNameRunes        = 60
	maxAppLogoURLLen       = 500
	maxAppDescriptionRunes = 200
	maxAppTaglineRunes     = 80
	maxLoginLogoURLLen     = 500
	maxTrayAppNameRunes    = 60
	maxTrayIconURLLen      = 500
)

// normalizeTrimmedRune trims a string payload and caps it at maxRunes runes
// (not bytes). Non-string input reports false so callers clear the setting.
func normalizeTrimmedRune(value any, maxRunes int) (string, bool) {
	s, ok := value.(string)
	if !ok {
		return "", false
	}
	s = strings.TrimSpace(s)
	if r := []rune(s); len(r) > maxRunes {
		s = string(r[:maxRunes])
	}
	return s, true
}

func normalizeAppName(value any) (string, bool) {
	return normalizeTrimmedRune(value, maxAppNameRunes)
}

func normalizeAppDescription(value any) (string, bool) {
	return normalizeTrimmedRune(value, maxAppDescriptionRunes)
}

func normalizeAppTagline(value any) (string, bool) {
	return normalizeTrimmedRune(value, maxAppTaglineRunes)
}

func normalizeTrayAppName(value any) (string, bool) {
	return normalizeTrimmedRune(value, maxTrayAppNameRunes)
}

func normalizeAppLogoUrl(value any) (string, bool) {
	return normalizeAppLogoUrlWithMax(value, maxAppLogoURLLen)
}

func normalizeLoginLogoUrl(value any) (string, bool) {
	return normalizeAppLogoUrlWithMax(value, maxLoginLogoURLLen)
}

func normalizeTrayIconUrl(value any) (string, bool) {
	return normalizeAppLogoUrlWithMax(value, maxTrayIconURLLen)
}

// normalizeAppLogoUrlWithMax accepts only https:// URLs and local absolute paths
// ("/logo.png", not "//host"). Empty clears the logo. Everything else —
// http://, protocol-relative, javascript:, data:, over-cap, unparsable,
// non-string — is rejected.
func normalizeAppLogoUrlWithMax(value any, maxLen int) (string, bool) {
	logo, ok := value.(string)
	if !ok {
		return "", false
	}
	logo = strings.TrimSpace(logo)
	if len(logo) > maxLen {
		return "", false
	}
	if logo == "" {
		return "", true
	}
	parsed, err := url.Parse(logo)
	if err != nil {
		return "", false
	}
	isLocalPath := parsed.Scheme == "" && strings.HasPrefix(logo, "/") && !strings.HasPrefix(logo, "//")
	isHTTPS := parsed.Scheme == "https" && parsed.Host != ""
	if !isHTTPS && !isLocalPath {
		return "", false
	}
	return logo, true
}

type whitelabelField struct {
	key       string
	normalize func(any) (string, bool)
}

var whitelabelFields = []whitelabelField{
	{appNameSettingKey, normalizeAppName},
	{appLogoUrlSettingKey, normalizeAppLogoUrl},
	{appDescriptionSettingKey, normalizeAppDescription},
	{appTaglineSettingKey, normalizeAppTagline},
	{loginLogoSettingKey, normalizeLoginLogoUrl},
	{trayAppNameSettingKey, normalizeTrayAppName},
	{trayIconSettingKey, normalizeTrayIconUrl},
}

// applyWhitelabelUpdate normalizes the branding keys in a settings update.
// Invalid values become explicit nil (not deleted) so the UpdateSettingsRaw
// merge clears any previously stored value.
func applyWhitelabelUpdate(updates map[string]any) {
	for _, f := range whitelabelFields {
		value, ok := updates[f.key]
		if !ok {
			continue
		}
		normalized, valid := f.normalize(value)
		if !valid {
			updates[f.key] = nil
		} else {
			updates[f.key] = normalized
		}
	}
}

// sanitizeWhitelabel re-normalizes stored values for reads, deleting keys
// that are invalid or empty after normalization.
func sanitizeWhitelabel(settings map[string]any) {
	for _, f := range whitelabelFields {
		value, ok := settings[f.key]
		if !ok {
			continue
		}
		normalized, valid := f.normalize(value)
		if !valid || normalized == "" {
			delete(settings, f.key)
		} else {
			settings[f.key] = normalized
		}
	}
}
