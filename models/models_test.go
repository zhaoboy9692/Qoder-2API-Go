package models

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestResolveModelByName(t *testing.T) {
	name, key, err := ResolveModel("Qwen3.7-Max", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if name != "Qwen3.7-Max" || key != "qmodel_latest" {
		t.Errorf("got (%s, %s), want (Qwen3.7-Max, qmodel_latest)", name, key)
	}
}

func TestResolveModelByDefault(t *testing.T) {
	name, key, err := ResolveModel("", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if name != "Qwen3.7-Max" || key != "qmodel_latest" {
		t.Errorf("got (%s, %s), want (Qwen3.7-Max, qmodel_latest)", name, key)
	}
}

func TestResolveModelRejectsUnknown(t *testing.T) {
	_, _, err := ResolveModel("unknown-model", nil)
	if err == nil {
		t.Fatal("expected error for unknown model")
	}
}

func TestModelsPayloadExposesAllModels(t *testing.T) {
	payload := ModelsPayload(nil)
	data, _ := payload["data"].([]map[string]interface{})
	if len(data) == 0 {
		t.Fatal("expected non-empty model list")
	}
	ids := map[string]bool{}
	for _, m := range data {
		id, _ := m["id"].(string)
		ids[id] = true
		if m["owned_by"] != "qoder" {
			t.Errorf("model %s has wrong owned_by: %v", id, m["owned_by"])
		}
	}
	if !ids["Qwen3.7-Max"] {
		t.Error("Qwen3.7-Max not in payload")
	}
	if !ids["Qwen3.7-Plus"] {
		t.Error("Qwen3.7-Plus not in payload")
	}
}

func TestExtractCatalog(t *testing.T) {
	raw := map[string]interface{}{
		"chat": []interface{}{
			map[string]interface{}{"key": "a", "display_name": "ModelA", "enable": true, "is_vl": true},
			map[string]interface{}{"key": "b", "display_name": "ModelB", "enable": true, "is_vl": false},
			map[string]interface{}{"key": "auto", "display_name": "Auto", "enable": true, "is_vl": true},
		},
	}
	cat := ExtractCatalog(raw)
	if cat == nil {
		t.Fatal("expected non-nil catalog")
	}
	if !cat.VisionModels["ModelA"] {
		t.Error("ModelA should support vision")
	}
	if cat.VisionModels["ModelB"] {
		t.Error("ModelB should not support vision")
	}
	if _, ok := cat.ModelMap["Auto"]; ok {
		t.Error("auto should be skipped")
	}
}

// The gateway scopes some models to a single scene: QoDuck (lmodel) ships only
// in "app" while every long-standing model also appears in "chat". Reading
// just one scene silently dropped it, so /v1/models hid it and ResolveModel
// rejected it. Entries must now be merged across scenes, with the primary
// scene's metadata winning when a key appears in both.
func TestExtractCatalogMergesScenes(t *testing.T) {
	raw := map[string]interface{}{
		"chat": []interface{}{
			map[string]interface{}{"key": "qmodel_latest", "display_name": "Qwen3.7-Max", "enable": true, "max_output_tokens": 32000},
		},
		"app": []interface{}{
			map[string]interface{}{"key": "qmodel_latest", "display_name": "Qwen3.7-Max", "enable": true, "max_output_tokens": 8000},
			map[string]interface{}{"key": "lmodel", "display_name": "QoDuck", "enable": true, "is_vl": true},
			map[string]interface{}{"key": "auto", "display_name": "Auto", "enable": true},
		},
	}
	cat := ExtractCatalog(raw)
	if cat == nil {
		t.Fatal("expected non-nil catalog")
	}
	if cat.ModelMap["QoDuck"] != "lmodel" {
		t.Error("QoDuck from the app scene should be in the catalog")
	}
	if !cat.VisionModels["QoDuck"] {
		t.Error("QoDuck should support vision")
	}
	if _, ok := cat.ModelMap["Auto"]; ok {
		t.Error("auto should be skipped in every scene")
	}
	// chat comes first, so its cap survives the app duplicate.
	if got := cat.MaxOutputTokens("qmodel_latest"); got != 32000 {
		t.Errorf("MaxOutputTokens(qmodel_latest) = %d, want 32000 from the chat scene", got)
	}
}

// A response with no known scene is unusable: the caller must fall back.
func TestExtractCatalogUnknownScenes(t *testing.T) {
	if cat := ExtractCatalog(map[string]interface{}{"byok_teams": []interface{}{}}); cat != nil {
		t.Errorf("expected nil catalog for unrelated scenes, got %d models", len(cat.ModelMap))
	}
	if cat := ExtractCatalog(map[string]interface{}{}); cat != nil {
		t.Error("expected nil catalog for an empty response")
	}
}

func TestDefaultCatalogVisionModels(t *testing.T) {
	cat := DefaultCatalog()
	if cat.VisionModels["MiniMax-M2.7"] {
		t.Error("MiniMax-M2.7 should not support vision")
	}
	if !cat.VisionModels["Qwen3.7-Plus"] {
		t.Error("Qwen3.7-Plus should support vision")
	}
}

// --- Regression tests for review fixes ---

// When the preferred default key is absent from a dynamic catalog, the
// fallback must prefer cheap tiers over flagship models (dictionary order
// used to pick whatever came first, potentially the most expensive model).
func TestFallbackDefaultPrefersCheapTier(t *testing.T) {
	raw := map[string]interface{}{
		"chat": []interface{}{
			map[string]interface{}{"key": "k1", "display_name": "Zeta-Max-Ultra", "enable": true},
			map[string]interface{}{"key": "k2", "display_name": "Alpha-Flash", "enable": true},
		},
	}
	cat := ExtractCatalog(raw)
	if cat.DefaultName != "Alpha-Flash" {
		t.Errorf("expected cheap-tier Alpha-Flash as default, got %q", cat.DefaultName)
	}
	// Cost preference is tier first, then name for determinism.
	raw2 := map[string]interface{}{
		"chat": []interface{}{
			map[string]interface{}{"key": "k1", "display_name": "B-Lite"},
			map[string]interface{}{"key": "k2", "display_name": "A-Lite"},
		},
	}
	if got := ExtractCatalog(raw2).DefaultName; got != "A-Lite" {
		t.Errorf("expected deterministic A-Lite, got %q", got)
	}
}

// --- Per-model reasoning metadata parsing (efforts / supports_disabled) ---

func TestExtractCatalogParsesModelCaps(t *testing.T) {
	raw := map[string]interface{}{
		"chat": []interface{}{
			// Reasoning model with an explicit cap.
			map[string]interface{}{"key": "a", "display_name": "ModelA", "enable": true,
				"is_reasoning": true, "max_output_tokens": 8000},
			// Non-reasoning model; cap arrives as a numeric string.
			map[string]interface{}{"key": "b", "display_name": "ModelB", "enable": true,
				"is_reasoning": false, "max_output_tokens": "6000"},
			// No flags at all: is_reasoning defaults to true (thinking stays on
			// whenever the gateway has not demonstrably disabled it, matching the
			// pre-catalog behaviour), cap to the fallback.
			map[string]interface{}{"key": "c", "display_name": "ModelC", "enable": true},
			// Unusable cap must fall back, not leak a zero that would truncate output.
			map[string]interface{}{"key": "d", "display_name": "ModelD", "enable": true,
				"is_reasoning": true, "max_output_tokens": 0},
		},
	}
	cat := ExtractCatalog(raw)
	if cat == nil {
		t.Fatal("expected non-nil catalog")
	}

	a := cat.Caps["a"]
	if a == nil {
		t.Fatal("ModelA caps missing")
	}
	if !a.IsReasoning {
		t.Error("ModelA is_reasoning should be true")
	}
	if a.MaxOutputTokens != 8000 {
		t.Errorf("ModelA max_output_tokens = %d, want 8000", a.MaxOutputTokens)
	}

	b := cat.Caps["b"]
	if b == nil {
		t.Fatal("ModelB caps missing")
	}
	if b.IsReasoning {
		t.Error("ModelB is_reasoning should be false")
	}
	if b.MaxOutputTokens != 6000 {
		t.Errorf("ModelB max_output_tokens = %d, want 6000 (parsed from string)", b.MaxOutputTokens)
	}

	c := cat.Caps["c"]
	if c == nil {
		t.Fatal("ModelC caps missing")
	}
	if !c.IsReasoning {
		t.Error("ModelC is_reasoning should default to true for a flagless entry (preserve always-on behaviour)")
	}
	if c.MaxOutputTokens != DefaultMaxOutputTokens {
		t.Errorf("ModelC max_output_tokens = %d, want %d", c.MaxOutputTokens, DefaultMaxOutputTokens)
	}

	if got := cat.MaxOutputTokens("d"); got != DefaultMaxOutputTokens {
		t.Errorf("MaxOutputTokens(d) = %d, want %d for an unusable cap", got, DefaultMaxOutputTokens)
	}
	if got := cat.MaxOutputTokens("missing"); got != DefaultMaxOutputTokens {
		t.Errorf("MaxOutputTokens(missing) = %d, want %d", got, DefaultMaxOutputTokens)
	}
	if got := cat.ReasoningDefault("a"); !got {
		t.Error("ReasoningDefault(a) = false, want true")
	}
	if got := cat.ReasoningDefault("b"); got {
		t.Error("ReasoningDefault(b) = true, want false (explicit is_reasoning=false)")
	}
	if got := cat.ReasoningDefault("c"); !got {
		t.Error("ReasoningDefault(c) = false, want true (flagless entry keeps thinking on)")
	}
	// A model absent from caps must not silently lose thinking either; the
	// bridge only reaches this branch when the dynamic catalog is unavailable.
	if got := cat.ReasoningDefault("missing"); !got {
		t.Error("ReasoningDefault(missing) = false, want true (preserve always-on fallback)")
	}
}

func TestDefaultCatalogCapsFallBack(t *testing.T) {
	cat := DefaultCatalog()
	if cat.Caps != nil {
		t.Errorf("fallback catalog must not claim per-model caps, got %v", cat.Caps)
	}
	if got := cat.MaxOutputTokens(PreferredDefaultKey); got != DefaultMaxOutputTokens {
		t.Errorf("MaxOutputTokens = %d, want %d", got, DefaultMaxOutputTokens)
	}
	if got := cat.ReasoningDefault(PreferredDefaultKey); !got {
		t.Error("ReasoningDefault = false, want true when the catalog carries no caps")
	}
}

// The thinking capability must be resolved the way the official client does:
// a present thinking_config.enabled block wins over the top-level flag, then
// is_reasoning, then true. The live catalog contradicts the top-level flag
// for dfmodel / kmodel_latest (is_reasoning=false next to a fully populated
// enabled block) and reading the flag first silently switched their thinking
// off on every request. Entries below mirror the real model/list shapes.
func TestExtractCatalogReasoningCapabilityPrecedence(t *testing.T) {
	efforts := func() map[string]interface{} {
		return map[string]interface{}{"low": map[string]interface{}{}, "high": map[string]interface{}{}}
	}

	cases := []struct {
		name  string
		entry map[string]interface{}
		want  bool
	}{
		{"dfmodel: enabled+disabled nested block beats is_reasoning=false (the §16 regression)",
			map[string]interface{}{"is_reasoning": false,
				"thinking_config": map[string]interface{}{"enabled": map[string]interface{}{"efforts": efforts()}, "disabled": map[string]interface{}{}}},
			true},
		{"kmodel_latest: enabled-only nested block beats is_reasoning=false",
			map[string]interface{}{"is_reasoning": false,
				"thinking_config": map[string]interface{}{"enabled": map[string]interface{}{"efforts": efforts()}}},
			true},
		{"gmodel/gfmodel shape: enabled only, flag true",
			map[string]interface{}{"is_reasoning": true,
				"thinking_config": map[string]interface{}{"enabled": map[string]interface{}{"efforts": efforts()}}},
			true},
		{"qmodel_38max shape: enabled+disabled, flag true",
			map[string]interface{}{"is_reasoning": true,
				"thinking_config": map[string]interface{}{"enabled": map[string]interface{}{"efforts": efforts()}, "disabled": map[string]interface{}{}}},
			true},
		{"kmodel shape: enabled only, flag true",
			map[string]interface{}{"is_reasoning": true,
				"thinking_config": map[string]interface{}{"enabled": map[string]interface{}{"efforts": efforts()}}},
			true},
		{"enabled block present but explicitly null cannot think",
			map[string]interface{}{"is_reasoning": true,
				"thinking_config": map[string]interface{}{"enabled": nil}},
			false},
		{"thinking_config explicitly null falls through to the flag (true)",
			map[string]interface{}{"is_reasoning": true, "thinking_config": nil},
			true},
		{"thinking_config null falls through to the flag (false)",
			map[string]interface{}{"is_reasoning": false, "thinking_config": nil},
			false},
		{"mmodel shape: no thinking_config, flag false",
			map[string]interface{}{"is_reasoning": false},
			false},
		{"q37fmodel shape: no thinking_config, flag true",
			map[string]interface{}{"is_reasoning": true},
			true},
		{"is_reasoning as the string \"false\" is coerced",
			map[string]interface{}{"is_reasoning": "false"},
			false},
		// A malformed (non-object, non-null) thinking_config has an unknown
		// shape: trusting the contradictory top-level flag could silently
		// disable thinking for an entry that advertises it.
		{"thinking_config as a string keeps thinking on despite is_reasoning=false",
			map[string]interface{}{"is_reasoning": false, "thinking_config": "yes"},
			true},
		{"thinking_config as an array keeps thinking on despite is_reasoning=false",
			map[string]interface{}{"is_reasoning": false, "thinking_config": []interface{}{}},
			true},
		{"thinking_config as a number keeps thinking on despite is_reasoning=false",
			map[string]interface{}{"is_reasoning": false, "thinking_config": float64(1)},
			true},
		{"no flags at all keeps thinking on",
			map[string]interface{}{},
			true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			entry := map[string]interface{}{"key": "k", "display_name": "M", "enable": true}
			for k, v := range tc.entry {
				entry[k] = v
			}
			cat := ExtractCatalog(map[string]interface{}{"chat": []interface{}{entry}})
			if cat == nil {
				t.Fatal("expected non-nil catalog")
			}
			caps := cat.Caps["k"]
			if caps == nil {
				t.Fatal("caps entry missing")
			}
			if caps.IsReasoning != tc.want {
				t.Errorf("Caps.IsReasoning = %t, want %t", caps.IsReasoning, tc.want)
			}
			if got := cat.ReasoningDefault("k"); got != tc.want {
				t.Errorf("ReasoningDefault = %t, want %t", got, tc.want)
			}
		})
	}
}

// The hand-written fixtures above cover the structural branches, but a parser
// that only passes them can still be wrong about the live payload (that is
// exactly what made the original flat-field parser pass while production
// rejected every tier). When the captured real dump is present locally it is
// replayed here, so a schema drift shows up as a test failure rather than a
// live 400. probe/ is gitignored, so the test skips when it is absent — CI must
// not depend on it.
func TestExtractCatalogAgainstCapturedRealDump(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "probe", "catalog_local.json"))
	if err != nil {
		t.Skipf("captured catalog dump unavailable: %v", err)
	}
	var doc map[string]interface{}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("dump is not valid JSON: %v", err)
	}
	cat := ExtractCatalog(doc)
	if cat == nil {
		t.Fatal("the captured dump produced no catalog")
	}

	// Every entry must resolve a reasoning decision; none may be silently absent
	// from both tables (that absence is what left the tier check inert).
	if len(cat.Caps) == 0 {
		t.Fatal("no capability entries were parsed from the real dump")
	}
	// ModelMap is display_name -> key, so the keys are its values.
	for display, key := range cat.ModelMap {
		if _, ok := cat.Caps[key]; !ok {
			t.Errorf("model %q (%s) has no capability entry", display, key)
		}
	}

	// The specific models the review found regressed. dfmodel / kmodel_latest
	// ship is_reasoning=false alongside a populated thinking_config.enabled, and
	// the nested block is what actually lets the model think.
	for _, tc := range []struct {
		key  string
		want bool
	}{
		{"dfmodel", true},
		{"kmodel_latest", true},
		{"mmodel", false}, // no enabled block and is_reasoning=false
	} {
		if got := cat.ReasoningDefault(tc.key); got != tc.want {
			t.Errorf("ReasoningDefault(%q) = %v, want %v", tc.key, got, tc.want)
		}
	}

}

// enterpriseRaw is a model/list response shaped like the one observed on
// 2026-12-11 for a Teams account in an organization: the system scenes, plus
// an organization scene that mixes names of its own with names the system
// scenes already use.
func enterpriseRaw(systemNames ...string) map[string]interface{} {
	chat := make([]interface{}, 0, len(systemNames))
	for _, name := range systemNames {
		chat = append(chat, map[string]interface{}{
			"key": "sys-" + name, "display_name": name, "enable": true, "source": "system",
		})
	}
	return map[string]interface{}{
		"chat": chat,
		"byok_enterprise": []interface{}{
			map[string]interface{}{"key": "mode-ultra", "display_name": "旗舰（Ultra）", "enable": true, "source": "organization", "is_vl": true},
			map[string]interface{}{"key": "mode-qwen4", "display_name": "Qwen4-Max", "enable": true, "source": "organization", "is_vl": true},
			map[string]interface{}{"key": "mode-off", "display_name": "已停用的模式", "enable": false, "source": "organization"},
			map[string]interface{}{"key": "", "display_name": "没有 key", "enable": true, "source": "organization"},
		},
	}
}

// An organization entry whose name is free is listed as-is; one that collides
// with a system model is listed under the prefix, and the system entry keeps
// its own name and key.
func TestExtractCatalogMergesEnterpriseScene(t *testing.T) {
	cat := ExtractCatalog(enterpriseRaw("Qwen4-Max", "GLM-5.4"))
	if cat == nil {
		t.Fatal("expected non-nil catalog")
	}
	want := map[string]string{
		"Qwen4-Max":    "sys-Qwen4-Max",
		"GLM-5.4":      "sys-GLM-5.4",
		"旗舰（Ultra）":    "mode-ultra",
		"企业/Qwen4-Max": "mode-qwen4",
	}
	for name, key := range want {
		if got := cat.GetKey(name); got != key {
			t.Errorf("GetKey(%q) = %q, want %q", name, got, key)
		}
	}
	for _, name := range []string{"企业/GLM-5.4", "已停用的模式", "没有 key"} {
		if got := cat.GetKey(name); got != "" {
			t.Errorf("GetKey(%q) = %q, want it absent", name, got)
		}
	}
	if _, duplicated := cat.ModelMap["企业/旗舰（Ultra）"]; duplicated {
		t.Error("non-colliding organization entry must not be listed twice in ModelMap")
	}
	if got := cat.GetKey("企业/旗舰（Ultra）"); got != "mode-ultra" {
		t.Errorf("GetKey(\"企业/旗舰（Ultra）\") = %q, want alias mode-ultra", got)
	}
	if !cat.VisionModels["旗舰（Ultra）"] || !cat.VisionModels["企业/Qwen4-Max"] {
		t.Error("organization entries should keep their is_vl flag")
	}
}

// The point of the feature: once the system model is retired upstream, the
// organization entry takes over the bare name, so existing callers keep
// working without any client-side change — AND callers that already pinned
// "企业/Qwen4-Max" in downstream routers (new-api) keep resolving instead of
// breaking with HTTP 400 on retirement day.
func TestExtractCatalogEnterpriseTakesOverRetiredSystemModel(t *testing.T) {
	cat := ExtractCatalog(enterpriseRaw("GLM-5.4"))
	if got := cat.GetKey("Qwen4-Max"); got != "mode-qwen4" {
		t.Errorf("GetKey(\"Qwen4-Max\") = %q, want the organization key mode-qwen4", got)
	}
	if _, prefixed := cat.ModelMap["企业/Qwen4-Max"]; prefixed {
		t.Error("the prefixed name should not be listed in ModelMap when the bare name is free")
	}
	if got := cat.GetKey("企业/Qwen4-Max"); got != "mode-qwen4" {
		t.Errorf("GetKey(\"企业/Qwen4-Max\") = %q, want alias mode-qwen4 to survive retirement", got)
	}
	if !cat.VisionModels["Qwen4-Max"] || !cat.VisionModels["企业/Qwen4-Max"] {
		t.Error("both bare and prefixed alias should preserve is_vl after takeover")
	}
}

// A request must echo the entry's source. System models keep answering
// "system" exactly as before the catalog distinguished sources, including when
// no caps entry exists at all.
func TestModelSource(t *testing.T) {
	cat := ExtractCatalog(enterpriseRaw("Qwen4-Max"))
	cases := []struct{ key, want string }{
		{"sys-Qwen4-Max", "system"},
		{"mode-qwen4", "organization"},
		{"mode-ultra", "organization"},
		{"not-in-catalog", "system"},
	}
	for _, tc := range cases {
		if got := cat.ModelSource(tc.key); got != tc.want {
			t.Errorf("ModelSource(%q) = %q, want %q", tc.key, got, tc.want)
		}
	}
	if got := DefaultCatalog().ModelSource("qmodel_latest"); got != "system" {
		t.Errorf("fallback catalog ModelSource = %q, want system", got)
	}
}

// An account without an organization scene, or with an empty one, must resolve
// exactly as before.
func TestExtractCatalogWithoutEnterpriseScene(t *testing.T) {
	before := ExtractCatalog(enterpriseRaw("Qwen4-Max"))
	delete(before.ModelMap, "企业/Qwen4-Max")
	plain := enterpriseRaw("Qwen4-Max")
	delete(plain, "byok_enterprise")
	after := ExtractCatalog(plain)
	if len(after.ModelMap) != 1 || after.GetKey("Qwen4-Max") != "sys-Qwen4-Max" {
		t.Errorf("catalog without an organization scene changed: %v", after.ModelMap)
	}
	empty := enterpriseRaw("Qwen4-Max")
	empty["byok_enterprise"] = []interface{}{}
	if cat := ExtractCatalog(empty); len(cat.ModelMap) != 1 {
		t.Errorf("an empty organization scene added models: %v", cat.ModelMap)
	}
}

// When an organization disables or retires ALL non-enterprise (chat/app) models
// so members can only use byok_enterprise, the catalog must remain usable and
// serve purely from the organization entries instead of returning nil and
// falling back to retired built-in system keys.
func TestExtractCatalogEnterpriseSceneTakesOverWhenSystemScenesEmpty(t *testing.T) {
	cat := ExtractCatalog(enterpriseRaw())
	if cat == nil {
		t.Fatal("expected usable catalog when only byok_enterprise has enabled models")
	}
	if got := cat.GetKey("Qwen4-Max"); got != "mode-qwen4" {
		t.Errorf("GetKey(\"Qwen4-Max\") = %q, want mode-qwen4", got)
	}
	if got := cat.GetKey("企业/Qwen4-Max"); got != "mode-qwen4" {
		t.Errorf("GetKey(\"企业/Qwen4-Max\") = %q, want mode-qwen4", got)
	}
	if got := cat.GetKey("旗舰（Ultra）"); got != "mode-ultra" {
		t.Errorf("GetKey(\"旗舰（Ultra）\") = %q, want mode-ultra", got)
	}
	if cat.DefaultName == "" || cat.ModelSource(cat.GetKey(cat.DefaultName)) != "organization" {
		t.Errorf("default model = %q, want an organization model", cat.DefaultName)
	}
}
