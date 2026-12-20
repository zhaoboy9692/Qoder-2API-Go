// Package models provides model catalog resolution with dynamic loading and fallback.
package models

import (
	"sort"
	"strconv"
	"strings"
)

// enableFlag coerces a model entry's "enable" field to a bool. Missing or
// unrecognised values are treated as enabled, matching the prior default.
func enableFlag(v interface{}) bool {
	switch x := v.(type) {
	case bool:
		return x
	case string:
		return !(x == "false" || x == "0" || x == "False" || x == "FALSE")
	case float64:
		return x != 0
	case nil:
		return true
	default:
		return true
	}
}

// DefaultModelMap is the built-in fallback map (display_name -> qoder internal key).
// Matches catalog-v7 (2026-09-22) chat scene. Only used when dynamic fetch fails.
// Notable vs v6: Qwen3.8-Flash (qfmodel) added; DeepSeek-V4-Flash renamed to
// DeepSeek-Flash (same key dfmodel); Kimi-K2.7-Code -> Kimi-K3 (kmodel_latest,
// K2.8-Preview keeps kmodel); GLM-5.3-Flash (gfmodel) and Qwen3.7-Flash
// (q37fmodel) added; Qwen3.6-Flash (q36fmodel) retired.
var DefaultModelMap = map[string]string{
	"Qwen3.8-Max":       "qmodel_38max",
	"Qwen3.8-Flash":     "qfmodel",
	"Qwen3.7-Max":       "qmodel_latest",
	"Qwen3.7-Plus":      "qmodel",
	"Qwen3.7-Flash":     "q37fmodel",
	"DeepSeek-V4-Pro":   "dmodel",
	"DeepSeek-Flash":    "dfmodel",
	"GLM-5.3":           "gmodel",
	"GLM-5.3-Flash":     "gfmodel",
	"GLM-5.2":           "gm51model",
	"Kimi-K3":           "kmodel_latest",
	"Kimi-K2.8-Preview": "kmodel",
	"MiniMax-M2.7":      "mmodel",
}

// DefaultVisionModels mirrors the gateway's is_vl metadata for the fallback
// catalog (display_name). NOTE: the gateway's is_vl flags have proven
// unreliable — do not treat this as an authoritative capability matrix.
var DefaultVisionModels = map[string]bool{
	"Qwen3.8-Max":        true,
	"Qwen3.8-Flash":      true,
	"Qwen3.7-Max":        true,
	"Qwen3.7-Plus":       true,
	"Qwen3.7-Flash":      true,
	"DeepSeek-V4-Pro":    true,
	"DeepSeek-Flash":     true,
	"GLM-5.3":            true,
	"GLM-5.3-Flash":      true,
	"GLM-5.2":            true,
	"Kimi-K3":            true,
	"Kimi-K2.8-Preview":  true,
	"MiniMax-M3.1-Flash": true,
}

// PreferredDefaultKey is the default model key when model param is None/empty.
const PreferredDefaultKey = "qmodel_latest"

// DefaultScene is the primary catalog scene to extract.
const DefaultScene = "chat"

// CatalogScenes lists every scene whose entries are merged into the catalog, in
// precedence order. Reading only "chat" silently dropped models the gateway
// exposes exclusively in another scene (QoDuck / lmodel ships only in "app"),
// which made them unusable rather than merely hidden. "chat" stays first so a
// key present in several scenes keeps the chat entry's metadata.
var CatalogScenes = []string{DefaultScene, "app"}

// EnterpriseScene is the scene holding the models an organization configures for
// its members (the client's "企业专属" tab). It is merged separately from
// CatalogScenes because its entries carry a different source and must not
// displace, or be displaced by, the system models of the same display name.
const EnterpriseScene = "byok_enterprise"

// TeamScene holds team-level BYOK models (source "byokTeams"). They are not
// part of the CLI's normal model picker, so they are exposed under a separate
// prefix to keep their display names distinct from system/enterprise models.
const TeamScene = "byok_teams"

// TeamPrefix marks the catalog name of a team BYOK model.
const TeamPrefix = "团队/"

// EnterpriseSource is the source the gateway reports for organization models.
// A request must send it back: with the hard-coded "system" the gateway does
// not route to the organization model but silently answers with a default one
// at zero credits (observed 2026-12-11 against DeepSeek-V4-Pro: "system"
// answered "Alibaba Group", "organization" answered "DeepSeek").
const EnterpriseSource = "organization"

// EnterprisePrefix marks the catalog name of an organization model whose
// display name collides with a system model, so both stay addressable. It is
// deliberately not one of route.go's region prefixes.
const EnterprisePrefix = "企业/"

// DefaultMaxOutputTokens is the completion-token cap the official client falls
// back to whenever a catalog entry carries no usable max_output_tokens. It
// mirrors the client's LS() coercion, which returns 32000 for any value that is
// not a positive safe integer.
const DefaultMaxOutputTokens = 32000

// ModelCatalog holds display_name → qoder key mapping and capability metadata.
type ModelCatalog struct {
	ModelMap     map[string]string // display_name -> key
	VisionModels map[string]bool   // display_name set
	DefaultName  string            // used when model param is empty

	// EnterpriseAliases maps "企业/<display_name>" → key for every enabled
	// organization entry, even when its bare display_name did not collide with
	// a system model (e.g. after the system counterpart is retired). Keeping
	// these out of ModelMap avoids duplicate entries in /v1/models while
	// ensuring downstream channels configured with "企业/xxx" do not break
	// with HTTP 400 the day the system model goes offline.
	EnterpriseAliases map[string]string

	// Caps carries the per-model limits the official client reads from the
	// catalog before building a gateway request, keyed by the qoder internal
	// key. A missing entry means the catalog was unavailable, and callers fall
	// back to their own defaults.
	Caps map[string]*ModelCaps
}

// ModelCaps mirrors the limits of a model/list entry that the official client
// resolves in oJI before assembling the request body.
type ModelCaps struct {
	// IsReasoning reports whether this model can think. It is resolved with
	// the official client's precedence: a present thinking_config.enabled
	// block wins (the efforts block is what actually lets the model think),
	// then the top-level is_reasoning flag; an entry carrying neither is
	// treated as capable, preserving the bridge's always-on behaviour.
	IsReasoning bool
	// MaxOutputTokens is the default completion cap, already normalized to
	// DefaultMaxOutputTokens when the catalog value was absent or unusable.
	MaxOutputTokens int
	// Source is the value the request must echo back for the gateway to route
	// to this model: "system" for catalog models, "organization" for the
	// organization scene. Empty means system.
	Source string
}

// reasoningCapability resolves a catalog entry's thinking capability with the
// official client's precedence:
//
//  1. thinking_config present as an object: the entry can think iff its
//     "enabled" block is present and non-null (the efforts block inside it is
//     what actually lets the model think). The live gateway contradicts the
//     top-level flag here (dfmodel / kmodel_latest ship is_reasoning=false
//     alongside a fully populated enabled block), so the nested block wins.
//  2. thinking_config present but malformed (not an object, not null): the shape
//     is unknown, so fall back to true. Trusting the top-level flag here could
//     silently disable thinking for an entry that demonstrably advertises it.
//  3. Otherwise the top-level is_reasoning flag, truthy-coerced.
//  4. Otherwise true, preserving the always-on behaviour the bridge had
//     before it consulted the catalog at all.
func reasoningCapability(m map[string]interface{}) bool {
	if tc, ok := m["thinking_config"]; ok {
		if tcMap, isMap := tc.(map[string]interface{}); isMap {
			enabled, present := tcMap["enabled"]
			return present && enabled != nil
		}
		if tc != nil {
			// Unrecognised shape: treat it as "cannot rule thinking out".
			return true
		}
		// Explicit null: fall through to the flag.
	}
	if v, present := m["is_reasoning"]; present {
		return enableFlag(v)
	}
	return true
}

// positiveInt parses a catalog numeric field that may arrive as a JSON number
// or a numeric string, mirroring the official client's LS() coercion.
func positiveInt(v interface{}) (int, bool) {
	switch x := v.(type) {
	case float64:
		if n := int(x); float64(n) == x && n > 0 {
			return n, true
		}
	case int:
		if x > 0 {
			return x, true
		}
	case string:
		if n, err := strconv.Atoi(strings.TrimSpace(x)); err == nil && n > 0 {
			return n, true
		}
	}
	return 0, false
}

// Keys returns sorted display names for deterministic output.
func (c *ModelCatalog) Keys() []string {
	keys := make([]string, 0, len(c.ModelMap))
	for k := range c.ModelMap {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// GetKey returns the qoder key for a display_name (or an "企业/<name>"
// organization alias), or "" if not found.
func (c *ModelCatalog) GetKey(displayName string) string {
	if key := c.ModelMap[displayName]; key != "" {
		return key
	}
	if c.EnterpriseAliases != nil {
		return c.EnterpriseAliases[displayName]
	}
	return ""
}

// MaxOutputTokens returns the gateway's default completion cap for a qoder key,
// falling back to DefaultMaxOutputTokens when the catalog carries no entry.
func (c *ModelCatalog) MaxOutputTokens(qoderKey string) int {
	if caps, ok := c.Caps[qoderKey]; ok && caps.MaxOutputTokens > 0 {
		return caps.MaxOutputTokens
	}
	return DefaultMaxOutputTokens
}

// ReasoningDefault reports whether a model can think, using the capability
// resolved by reasoningCapability when the catalog carries an entry for the
// key. A catalog with no caps entry for the key reports true, the same
// fallback reasoningCapability uses for a flagless entry: thinking stays on
// whenever the gateway has not demonstrably disabled it.
func (c *ModelCatalog) ReasoningDefault(qoderKey string) bool {
	if caps, ok := c.Caps[qoderKey]; ok {
		return caps.IsReasoning
	}
	return true
}

// ModelSource returns the source the request must send for a qoder key. It is
// "system" unless the key comes from the organization scene, which is also what
// callers sent before the catalog distinguished sources.
func (c *ModelCatalog) ModelSource(qoderKey string) string {
	if caps, ok := c.Caps[qoderKey]; ok && caps.Source != "" {
		return caps.Source
	}
	return "system"
}

// DefaultCatalog returns the built-in fallback catalog.
func DefaultCatalog() *ModelCatalog {
	modelMap := make(map[string]string, len(DefaultModelMap))
	for k, v := range DefaultModelMap {
		modelMap[k] = v
	}
	vision := make(map[string]bool, len(DefaultVisionModels))
	for k, v := range DefaultVisionModels {
		vision[k] = v
	}
	return &ModelCatalog{
		ModelMap:     modelMap,
		VisionModels: vision,
		DefaultName:  nameForKey(modelMap, PreferredDefaultKey),
	}
}

// rawModelEntry / rawCatalogResponse were removed: catalog parsing walks
// the dynamic map form directly (ExtractCatalog), so the typed structs were
// dead code.

// ExtractCatalog parses a model/list response into a ModelCatalog.
// Returns nil if the format doesn't match (caller should fall back).
func ExtractCatalog(raw map[string]interface{}) *ModelCatalog {
	if raw == nil {
		return nil
	}
	modelMap := map[string]string{}
	aliases := map[string]string{}
	vision := map[string]bool{}
	caps := map[string]*ModelCaps{}
	for _, scene := range CatalogScenes {
		sceneList, ok := raw[scene].([]interface{})
		if !ok {
			continue
		}
		mergeSceneEntries(sceneList, modelMap, vision, caps)
	}
	// Merge organization models before checking for an empty catalog: when an
	// enterprise disables or retires all non-enterprise (chat/app) models so
	// members can ONLY use byok_enterprise, the organization entries must take
	// over the catalog instead of returning nil and falling back to stale
	// built-in system keys. Responses with only unrelated scenes (e.g.
	// byok_teams) still yield an empty modelMap and return nil below.
	if orgList, ok := raw[EnterpriseScene].([]interface{}); ok {
		mergeEnterpriseEntries(orgList, modelMap, aliases, vision, caps)
	}
	// Team-level BYOK entries are not offered by the normal CLI picker. Keep
	// them addressable under 团队/… so a team account can test/use them without
	// colliding with system/enterprise display names.
	if teamList, ok := raw[TeamScene].([]interface{}); ok {
		mergeTeamEntries(teamList, modelMap, vision, caps)
	}
	if len(modelMap) == 0 {
		return nil
	}
	return &ModelCatalog{
		ModelMap:          modelMap,
		EnterpriseAliases: aliases,
		VisionModels:      vision,
		Caps:              caps,
		DefaultName:       nameForKey(modelMap, PreferredDefaultKey),
	}
}

// mergeTeamEntries keeps team BYOK entries under TeamPrefix. The gateway needs
// the entry's real key and the explicit source (byokTeams); using the wrong
// source makes it answer with a default system model. Team entries are not
// allowed to displace a system/enterprise display name.
func mergeTeamEntries(sceneList []interface{}, modelMap map[string]string, vision map[string]bool, caps map[string]*ModelCaps) {
	for _, item := range sceneList {
		m, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		if v, has := m["enable"]; has && !enableFlag(v) {
			continue
		}
		key, _ := m["key"].(string)
		rawName, _ := m["display_name"].(string)
		if key == "" || rawName == "" || key == "auto" {
			continue
		}
		name := TeamPrefix + rawName
		if _, seen := modelMap[name]; seen {
			// Two team BYOK entries can share a display name; keep both
			// addressable with a stable key suffix rather than dropping one.
			suffix := key
			if len(suffix) > 6 {
				suffix = suffix[len(suffix)-6:]
			}
			name = TeamPrefix + rawName + " #" + suffix
			if _, still := modelMap[name]; still {
				continue
			}
		}
		modelMap[name] = key
		if isVL, ok := m["is_vl"].(bool); ok && isVL {
			vision[name] = true
		}
		maxOut, ok := positiveInt(m["max_output_tokens"])
		if !ok {
			maxOut = DefaultMaxOutputTokens
		}
		src, _ := m["source"].(string)
		src = strings.TrimSpace(src)
		if src == "" {
			src = "byokTeams"
		}
		caps[key] = &ModelCaps{
			IsReasoning:     reasoningCapability(m),
			MaxOutputTokens: maxOut,
			Source:          src,
		}
	}
}

// mergeEnterpriseEntries folds the organization scene into the accumulated
// tables. An entry whose display name is free is listed as-is (旗舰（Ultra）, or
// Qwen4-Max once the system counterpart is retired); one that collides with a
// live system model is listed under EnterprisePrefix (企业/Qwen4-Max). In both
// cases, EnterprisePrefix+rawName is also recorded in aliases so callers that
// explicitly pinned "企业/Qwen4-Max" keep working after the system model is
// retired.
func mergeEnterpriseEntries(sceneList []interface{}, modelMap, aliases map[string]string, vision map[string]bool, caps map[string]*ModelCaps) {
	for _, item := range sceneList {
		m, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		enableVal, hasEnable := m["enable"]
		if hasEnable && !enableFlag(enableVal) {
			continue
		}
		key, _ := m["key"].(string)
		rawName, _ := m["display_name"].(string)
		if key == "" || rawName == "" || key == "auto" {
			continue
		}
		prefixed := EnterprisePrefix + rawName
		if _, seen := aliases[prefixed]; !seen {
			aliases[prefixed] = key
		}
		name := rawName
		if _, seen := modelMap[name]; seen {
			name = prefixed
		}
		if _, seen := modelMap[name]; seen {
			continue
		}
		modelMap[name] = key
		if isVL, ok := m["is_vl"].(bool); ok && isVL {
			vision[name] = true
			vision[prefixed] = true
		}
		maxOut, ok := positiveInt(m["max_output_tokens"])
		if !ok {
			maxOut = DefaultMaxOutputTokens
		}
		src, _ := m["source"].(string)
		src = strings.TrimSpace(src)
		if src == "" {
			src = EnterpriseSource
		}
		if _, exists := caps[key]; !exists {
			caps[key] = &ModelCaps{
				IsReasoning:     reasoningCapability(m),
				MaxOutputTokens: maxOut,
				Source:          src,
			}
		}
	}
}

// mergeSceneEntries folds one scene's entries into the accumulated tables.
// Entries already contributed by an earlier scene win, so the primary scene's
// metadata is authoritative.
func mergeSceneEntries(sceneList []interface{}, modelMap map[string]string, vision map[string]bool, caps map[string]*ModelCaps) {
	for _, item := range sceneList {
		m, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		// enable defaults to true if missing; coerce common non-bool shapes.
		enableVal, hasEnable := m["enable"]
		if hasEnable && !enableFlag(enableVal) {
			continue
		}
		key, _ := m["key"].(string)
		name, _ := m["display_name"].(string)
		if key == "" || name == "" || key == "auto" {
			continue
		}
		if _, seen := modelMap[name]; seen {
			continue
		}
		modelMap[name] = key
		if isVL, ok := m["is_vl"].(bool); ok && isVL {
			vision[name] = true
		}
		maxOut, ok := positiveInt(m["max_output_tokens"])
		if !ok {
			maxOut = DefaultMaxOutputTokens
		}
		src, _ := m["source"].(string)
		caps[key] = &ModelCaps{
			IsReasoning:     reasoningCapability(m),
			MaxOutputTokens: maxOut,
			Source:          strings.TrimSpace(src),
		}
	}
}

// ResolveModel resolves a model name to (display_name, qoder_key).
// If model is empty, uses the catalog default. Returns error if not found.
func ResolveModel(model string, catalog *ModelCatalog) (string, string, error) {
	if catalog == nil {
		catalog = DefaultCatalog()
	}
	if model != "" {
		key := catalog.GetKey(model)
		if key == "" {
			supported := ""
			for i, k := range catalog.Keys() {
				if i > 0 {
					supported += ", "
				}
				supported += k
			}
			return "", "", &UnsupportedModelError{Model: model, Supported: supported}
		}
		return model, key, nil
	}
	name := catalog.DefaultName
	if name == "" {
		for k := range catalog.ModelMap {
			name = k
			break
		}
	}
	return name, catalog.ModelMap[name], nil
}

// ModelsPayload constructs the OpenAI /v1/models response.
func ModelsPayload(catalog *ModelCatalog) map[string]interface{} {
	if catalog == nil {
		catalog = DefaultCatalog()
	}
	data := make([]map[string]interface{}, 0, len(catalog.ModelMap))
	for _, name := range catalog.Keys() {
		data = append(data, map[string]interface{}{
			"id":       name,
			"object":   "model",
			"created":  0,
			"owned_by": "qoder",
		})
	}
	return map[string]interface{}{
		"object": "list",
		"data":   data,
	}
}

// UnsupportedModelError is returned when a model name is not in the catalog.
type UnsupportedModelError struct {
	Model     string
	Supported string
}

func (e *UnsupportedModelError) Error() string {
	return "Unsupported model '" + e.Model + "'. Supported: " + e.Supported
}

// nameForKey reverse-looks-up the display_name for a given qoder key,
// falling back to a cost-aware default when the key is absent.
func nameForKey(modelMap map[string]string, key string) string {
	for name, k := range modelMap {
		if k == key {
			return name
		}
	}
	return fallbackDefaultName(modelMap)
}

// fallbackDefaultName picks a default model name when the preferred key is
// absent from the dynamic catalog. It prefers cheaper tiers (flash/lite/plus
// variants) over flagship "max" models so a missing default never silently
// routes every request to the most expensive model.
func fallbackDefaultName(modelMap map[string]string) string {
	keys := make([]string, 0, len(modelMap))
	for k := range modelMap {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, want := range []string{"flash", "lite", "plus"} {
		for _, k := range keys {
			if strings.Contains(strings.ToLower(k), want) {
				return k
			}
		}
	}
	if len(keys) > 0 {
		return keys[0]
	}
	return ""
}
