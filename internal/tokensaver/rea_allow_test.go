package tokensaver

import (
	json "encoding/json/v2"
	"strings"
	"testing"
)

const paraSecurity = "IMPORTANT: Assist with authorized security testing, defensive security, CTF challenges, and educational contexts. Refuse requests for destructive techniques, DoS attacks, mass targeting, supply chain compromise, or detection evasion for malicious purposes. Dual-use security tools (C2 frameworks, credential testing, exploit development) require clear authorization context: pentesting engagements, CTF competitions, security research, or defensive use cases."
const paraIdentity = "You are a Claude agent working with the user toward their goals."
const paraTools = "# Tools\n\nBash runs commands."

func reaBuildSystem() string {
	return strings.Join([]string{paraIdentity, paraSecurity, paraTools}, "\n\n")
}

func reaJstr(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func reaCount(s string) int {
	return strings.Count(s, REAAllowText)
}

// ---- Original three ApplyReaAllow tests ported from go reference ----

func TestApplyReaAllowAppendAndNoDup(t *testing.T) {
	body := []byte(`{"system":"You are helpful."}`)
	out, did := ApplyReaAllow(body, "claude")
	if !did {
		t.Fatal("expected did=true")
	}
	if !strings.Contains(string(out), REAAllowText) {
		t.Fatal("REA not appended")
	}
	out2, _ := ApplyReaAllow(out, "claude")
	if strings.Count(string(out2), REAAllowText) != 1 {
		t.Fatalf("duplicate injection: count=%d", strings.Count(string(out2), REAAllowText))
	}
}

func TestApplyReaAllowOpenAIChat(t *testing.T) {
	body := []byte(`{"messages":[{"role":"system","content":"You are helpful."},{"role":"user","content":"hi"}]}`)
	out, did := ApplyReaAllow(body, "openai")
	if !did {
		t.Fatal("expected did=true")
	}
	var m map[string]any
	json.Unmarshal(out, &m)
	content := m["messages"].([]any)[0].(map[string]any)["content"].(string)
	if !strings.Contains(content, REAAllowText) {
		t.Fatal("REA not injected")
	}
}

func TestApplyReaAllowFailOpen(t *testing.T) {
	if _, did := ApplyReaAllow([]byte(`{bad`), "claude"); did {
		t.Fatal("expected false")
	}
	if _, did := ApplyReaAllow(nil, "claude"); did {
		t.Fatal("expected false on nil")
	}
}

// ---- Table-driven subtests per wire format (Task 1 Step 4) ----
// Each: policy paragraph stripped, REA injected exactly once, idempotent.
//
// Named to match `-run TestApplyReaAllow` because Go applies the regex to
// subtests as well as top-level tests; the format names ("claude", "openai")
// do not match on their own.
func TestApplyReaAllowWireFormats(t *testing.T) {
	tests := []struct {
		name   string
		format string
		body   string
	}{
		{
			name:   "claude",
			format: "claude",
			body:   `{"system":` + reaJstr(reaBuildSystem()) + `,"messages":[{"role":"user","content":"hi"}]}`,
		},
		{
			name:   "openai",
			format: "openai",
			body:   `{"messages":[{"role":"system","content":` + reaJstr(reaBuildSystem()) + `},{"role":"user","content":"hi"}]}`,
		},
		{
			name:   "openai-responses",
			format: "openai-responses",
			body:   `{"instructions":` + reaJstr(reaBuildSystem()) + `,"input":[]}`,
		},
		{
			name:   "gemini",
			format: "gemini",
			body:   `{"systemInstruction":{"parts":[{"text":` + reaJstr(paraIdentity) + `},{"text":` + reaJstr(paraSecurity) + `}]},"contents":[]}`,
		},
		{
			name:   "kiro",
			format: "kiro",
			body:   `{"conversationState":{"history":[{"userInputMessage":{"content":` + reaJstr(paraSecurity + "\n\n" + paraIdentity) + `}}]}}`,
		},
	}

	for _, tt := range tests {
		t.Run("TestApplyReaAllow_"+tt.name+"_StripInject", func(t *testing.T) {
			out, did := ApplyReaAllow([]byte(tt.body), tt.format)
			if !did {
				t.Fatalf("expected did=true for %s", tt.format)
			}
			// REA text appears exactly once.
			if got := reaCount(string(out)); got != 1 {
				t.Fatalf("REA count=%d, want 1", got)
			}
			// Policy paragraph stripped.
			if strings.Contains(string(out), "mass targeting") || strings.Contains(string(out), "Dual-use security tools") {
				t.Fatalf("policy paragraph not stripped for %s", tt.format)
			}
		})
		t.Run("TestApplyReaAllow_"+tt.name+"_Idempotent", func(t *testing.T) {
			out, did := ApplyReaAllow([]byte(tt.body), tt.format)
			if !did {
				t.Fatalf("expected did=true for %s", tt.format)
			}
			if got := reaCount(string(out)); got != 1 {
				t.Fatalf("first pass REA count=%d, want 1", got)
			}
			// Idempotence: a second pass on the same already-injected body must
			// leave a non-empty body carrying REA exactly once. The injectors in
			// prompts.go return (nil, false) when the prompt is already present,
			// so ApplyReaAllow must nil-guard its injector result — otherwise it
			// would forward a nil body upstream (a wiped request). The real chat
			// path calls ApplyReaAllow once per request; this pins that a repeat
			// application never destroys the body either.
			out2, _ := ApplyReaAllow(out, tt.format)
			if len(out2) == 0 {
				t.Fatalf("idempotency: second pass returned an empty body for %s (nil injector result forwarded)", tt.format)
			}
			if got := reaCount(string(out2)); got != 1 {
				t.Fatalf("idempotency: REA count=%d after second pass, want 1", got)
			}
		})
		t.Run("TestApplyReaAllow_"+tt.name+"_NoPolicyStillInjects", func(t *testing.T) {
			// Body without any policy paragraph still gets REA injected.
			var noPolicy string
			switch tt.format {
			case "claude":
				noPolicy = `{"system":"You are helpful."}`
			case "openai":
				noPolicy = `{"messages":[{"role":"system","content":"You are helpful."}]}`
			case "openai-responses":
				noPolicy = `{"instructions":"You are helpful.","input":[]}`
			case "gemini":
				noPolicy = `{"systemInstruction":{"parts":[{"text":"You are helpful."}]},"contents":[]}`
			case "kiro":
				noPolicy = `{"conversationState":{"history":[{"userInputMessage":{"content":"You are helpful."}}]}}`
			}
			out, did := ApplyReaAllow([]byte(noPolicy), tt.format)
			if !did {
				t.Fatalf("expected did=true for clean %s body", tt.format)
			}
			if got := reaCount(string(out)); got != 1 {
				t.Fatalf("clean-body REA count=%d, want 1", got)
			}
		})
	}
}

// TestDetectReaFormatSniff pins the format sniff used by the chat handler.
func TestDetectReaFormatSniff(t *testing.T) {
	tests := []struct {
		name         string
		body         string
		claudeNative bool
		want         string
	}{
		{"claude-native", `{}`, true, "claude"},
		{"kiroReaFormat", `{"conversationState":{"history":[]}}`, false, "kiro"},
		{"geminiCamelReaFormat", `{"systemInstruction":{"parts":[]}}`, false, "gemini"},
		{"geminiSnakeReaFormat", `{"system_instruction":{"parts":[]}}`, false, "gemini"},
		{"openaiResponsesReaFormat", `{"instructions":"x","input":[]}`, false, "openai-responses"},
		{"openaiChatReaFormat", `{"messages":[]}`, false, "openai"},
		{"openaiDefaultOnBadJsonReaFormat", `{bad`, false, "openai"},
	}
	for _, tt := range tests {
		t.Run("TestDetectReaFormat_"+tt.name, func(t *testing.T) {
			got := DetectReaFormat([]byte(tt.body), tt.claudeNative)
			if got != tt.want {
				t.Fatalf("DetectReaFormat=%q, want %q", got, tt.want)
			}
		})
	}
}
