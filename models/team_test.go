package models

import "testing"

func TestExtractCatalogExposesTeamBYOKModels(t *testing.T) {
	raw := map[string]interface{}{
		"byok_teams": []interface{}{
			map[string]interface{}{
				"key": "team-key-one-111111", "display_name": "TeamModel",
				"enable": true, "source": "byokTeams", "is_reasoning": true,
			},
			map[string]interface{}{
				"key": "team-key-two-222222", "display_name": "TeamModel",
				"enable": true, "source": "byokTeams", "is_reasoning": true,
			},
			map[string]interface{}{
				"key": "team-key-off-333333", "display_name": "Disabled",
				"enable": false, "source": "byokTeams",
			},
		},
	}
	cat := ExtractCatalog(raw)
	if cat == nil {
		t.Fatal("expected a catalog for a byok_teams-only response")
	}
	if got := cat.GetKey("团队/TeamModel"); got != "team-key-one-111111" {
		t.Errorf("first team model key = %q", got)
	}
	// The duplicate gets the second key's last six chars, not the first.
	if got := cat.GetKey("团队/TeamModel #222222"); got != "team-key-two-222222" {
		t.Errorf("duplicate team model key = %q, want second key", got)
	}
	if got := cat.GetKey("团队/TeamModel #111111"); got != "" {
		t.Errorf("unexpected alias with first key suffix: %q", got)
	}
	if got := cat.GetKey("团队/Disabled"); got != "" {
		t.Errorf("disabled team model exposed as %q", got)
	}
	if got := cat.ModelSource("team-key-one-111111"); got != "byokTeams" {
		t.Errorf("team model source = %q, want byokTeams", got)
	}
}
