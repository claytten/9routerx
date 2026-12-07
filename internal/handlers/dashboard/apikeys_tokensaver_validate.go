// 9RouterX — derived from the work of https://github.com/yanstd888/ — port and modifications by the maintainers — https://t.me/aiclub_id
package dashboard

import (
	json "encoding/json/v2"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Validation for the per-key token saver override (apiKeys.tokenSaver): the
// whole JSON document an operator saves for one key, telling the token saver
// engine which compressors to run and at what level for that key alone. It is
// written by HandleUpdateApiKey and read back by the engine, so a document that
// cannot be interpreted is refused at the write rather than stored and
// discovered the first time a request runs through the key.

// maxTokenSaverBytes bounds the override document. It is returned with every
// /api/keys listing and seeded into the dashboard editor, so an unbounded blob
// would ride along on every call. The engine also parses it per key, so a cap
// keeps that parse bounded.
const maxTokenSaverBytes = 8192

// tokenSaverTools is the closed set of compressors a per-key document may name.
// An unknown tool is refused rather than stored: a typo ("ponytail" →
// "ponytale") would otherwise silently do nothing, and the operator would read
// the key as configured when the engine was ignoring it.
var tokenSaverTools = map[string]func(value any) error{
	"rtk":            tokenSaverObject(tokenSaverRTKFields),
	"caveman":        tokenSaverObject(tokenSaverCavemanFields),
	"ponytail":       tokenSaverObject(tokenSaverPonytailFields),
	"adhd":           tokenSaverObject(tokenSaverADHDFields),
	"antislop":       tokenSaverObject(tokenSaverAntislopFields),
	"systemPrompt":   tokenSaverObject(tokenSaverSystemPromptFields),
	"reaAllow":       tokenSaverObject(tokenSaverReaAllowFields),
	"injectionGuard": tokenSaverObject(tokenSaverInjectionGuardFields),
	// Shared-state tools: they only carry an on/off, so any other field is a
	// misunderstanding of the model and is refused rather than ignored.
	"semanticCache": tokenSaverEnabledOnly,
	"headroom":      tokenSaverEnabledOnly,
}

// Per-tool closed field sets. Each maps an accepted field to the rule its value
// must satisfy; a field outside the set is refused. The levels are the
// vocabularies the global token saver config and the dashboard editor already
// use (web/src/components/TokenSaverView.svelte), so a per-key value is never a
// level the engine would not recognise.
var (
	tokenSaverAntislopFields = map[string]func(any) error{
		"level": tokenSaverEnum("antislop.level", []string{"off", "lite", "full", "ultra"}),
	}
	tokenSaverPonytailFields = map[string]func(any) error{
		"enabled": tokenSaverBool,
		"level":   tokenSaverEnum("ponytail.level", []string{"lite", "full", "ultra"}),
	}
	tokenSaverADHDFields = map[string]func(any) error{
		"enabled": tokenSaverBool,
		"level":   tokenSaverEnum("adhd.level", []string{"lite", "full"}),
	}
	tokenSaverCavemanFields = map[string]func(any) error{
		"enabled":          tokenSaverBool,
		"level":            tokenSaverEnum("caveman.level", []string{"lite", "full", "ultra", "wenyan-lite", "wenyan", "wenyan-ultra"}),
		"autoClarity":      tokenSaverBool,
		"language":         tokenSaverText("caveman.language", 64),
		"inputMode":        tokenSaverBool,
		"preserveKeywords": tokenSaverText("caveman.preserveKeywords", 4096),
	}
	tokenSaverRTKFields = map[string]func(any) error{
		"enabled":      tokenSaverBool,
		"mode":         tokenSaverEnum("rtk.mode", []string{"simple", "smart"}),
		"intensity":    tokenSaverEnum("rtk.intensity", []string{"light", "standard", "aggressive"}),
		"maxLines":     tokenSaverNonNegativeInt("rtk.maxLines", 1_000_000),
		"maxChars":     tokenSaverNonNegativeInt("rtk.maxChars", 1_000_000_000),
		"deduplicate":  tokenSaverBool,
		"categories":   tokenSaverBoolMap("rtk.categories"),
		"filters":      tokenSaverBoolMap("rtk.filters"),
		"rawRetention": tokenSaverEnum("rtk.rawRetention", []string{"never", "failures", "always"}),
	}
	tokenSaverSystemPromptFields = map[string]func(any) error{
		"enabled": tokenSaverBool,
		"prefix":  tokenSaverText("systemPrompt.prefix", 4096),
		"suffix":  tokenSaverText("systemPrompt.suffix", 4096),
	}
	tokenSaverReaAllowFields = map[string]func(any) error{
		"allow": tokenSaverStringArray("reaAllow.allow"),
	}
	tokenSaverInjectionGuardFields = map[string]func(any) error{
		"enabled": tokenSaverBool,
	}
)

// validateTokenSaver accepts the JSON document stored on a key, or returns the
// reason to refuse it. An empty value is a deliberate "inherit the global
// config" and is always accepted. The WHOLE document is validated before the
// caller writes anything, so a refused request leaves the prior value intact.
func validateTokenSaver(doc string) error {
	if doc == "" {
		return nil
	}
	if len(doc) > maxTokenSaverBytes {
		return errValue(fmt.Sprintf("tokenSaver must be at most %d bytes", maxTokenSaverBytes))
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(doc), &parsed); err != nil || parsed == nil {
		// JSON null parses into a nil map without an error; a null override is
		// not a configuration anyone can read back.
		return errValue("tokenSaver must be a JSON object")
	}
	// Sorted so the message names the same tool every attempt; a map's
	// iteration order would otherwise pick a different one each save.
	for _, tool := range slices.Sorted(maps.Keys(parsed)) {
		rule, ok := tokenSaverTools[tool]
		if !ok {
			return errValue(fmt.Sprintf("tokenSaver has unknown tool %q (accepted: %s)",
				tool, strings.Join(slices.Sorted(maps.Keys(tokenSaverTools)), ", ")))
		}
		if err := rule(parsed[tool]); err != nil {
			return errValue(fmt.Sprintf("tokenSaver.%s %s", tool, err))
		}
	}
	return nil
}

// tokenSaverObject requires a tool value to be an object and checks every field
// against that tool's closed set.
func tokenSaverObject(fields map[string]func(any) error) func(any) error {
	return func(value any) error {
		obj, ok := value.(map[string]any)
		if !ok {
			return errValue("must be a JSON object")
		}
		for _, field := range slices.Sorted(maps.Keys(obj)) {
			rule, ok := fields[field]
			if !ok {
				return errValue(fmt.Sprintf("has unknown field %q (accepted: %s)",
					field, strings.Join(slices.Sorted(maps.Keys(fields)), ", ")))
			}
			if err := rule(obj[field]); err != nil {
				return errValue(fmt.Sprintf(".%s %s", field, err))
			}
		}
		return nil
	}
}

// tokenSaverEnabledOnly is the rule for a shared-state tool: the object may
// carry nothing but an `enabled` boolean. Anything else means the operator
// thinks the tool is per-key tunable when the state is global.
func tokenSaverEnabledOnly(value any) error {
	obj, ok := value.(map[string]any)
	if !ok {
		return errValue("must be a JSON object")
	}
	for _, field := range slices.Sorted(maps.Keys(obj)) {
		if field != "enabled" {
			return errValue(fmt.Sprintf("accepts only an \"enabled\" boolean, got unknown field %q", field))
		}
		if _, ok := obj[field].(bool); !ok {
			return errValue(".enabled must be a boolean")
		}
	}
	return nil
}

// tokenSaverEnum requires one of the known vocabulary values.
func tokenSaverEnum(name string, levels []string) func(any) error {
	return func(value any) error {
		s, ok := value.(string)
		if !ok {
			return errValue(fmt.Sprintf("%s must be a string", name))
		}
		if !slices.Contains(levels, s) {
			return errValue(fmt.Sprintf("%s must be one of %s", name, strings.Join(levels, ", ")))
		}
		return nil
	}
}

// tokenSaverBool requires a boolean.
func tokenSaverBool(value any) error {
	if _, ok := value.(bool); !ok {
		return errValue("must be a boolean")
	}
	return nil
}

// tokenSaverNonNegativeInt requires a whole, non-negative count within max. A
// fractional or negative value is refused rather than coerced.
func tokenSaverNonNegativeInt(name string, max int64) func(any) error {
	return func(value any) error {
		n, ok := value.(float64)
		if !ok || n != float64(int64(n)) {
			return errValue(fmt.Sprintf("%s must be a whole number", name))
		}
		if n < 0 || n > float64(max) {
			return errValue(fmt.Sprintf("%s must be between 0 and %d", name, max))
		}
		return nil
	}
}

// tokenSaverText requires a string within maxLen bytes.
func tokenSaverText(name string, maxLen int) func(any) error {
	return func(value any) error {
		s, ok := value.(string)
		if !ok {
			return errValue(fmt.Sprintf("%s must be a string", name))
		}
		if len(s) > maxLen {
			return errValue(fmt.Sprintf("%s must be at most %d characters", name, maxLen))
		}
		return nil
	}
}

// tokenSaverBoolMap requires a JSON object of string to boolean, the shape
// the resolver reads for rtk categories and filters.
func tokenSaverBoolMap(name string) func(any) error {
	return func(value any) error {
		obj, ok := value.(map[string]any)
		if !ok {
			return errValue(fmt.Sprintf("%s must be an object of booleans", name))
		}
		for _, key := range slices.Sorted(maps.Keys(obj)) {
			if _, ok := obj[key].(bool); !ok {
				return errValue(fmt.Sprintf("%s.%s must be a boolean", name, key))
			}
		}
		return nil
	}
}

// tokenSaverStringArray requires an array of strings.
func tokenSaverStringArray(name string) func(any) error {
	return func(value any) error {
		arr, ok := value.([]any)
		if !ok {
			return errValue(fmt.Sprintf("%s must be an array of strings", name))
		}
		for _, v := range arr {
			if _, ok := v.(string); !ok {
				return errValue(fmt.Sprintf("%s must be an array of strings", name))
			}
		}
		return nil
	}
}
