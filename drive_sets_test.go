package main

import "testing"

func TestNewDriveSetPanelAndUnconditionalCombatBonuses(t *testing.T) {
	panel := map[string]float64{}
	sets := map[string]int{"星之碑": 4, "赤翼夜曲": 4}
	applyTwoPiecePanelBonuses(panel, sets)
	if panel["DEF_PERCENT"] != 16 || panel["ENERGY_REGEN"] != 20 || panel["CRIT_RATE"] != 0 || panel["CRIT_DMG"] != 0 {
		t.Fatalf("panel separation: %+v", panel)
	}
	combat := cloneStatMap(panel)
	applyFourPieceCombatBonuses(combat, sets)
	if combat["CRIT_RATE"] != 12 || combat["CRIT_DMG"] != 30 || combat["DAZE_BONUS"] != 5 || combat["IMPACT"] != 0 {
		t.Fatalf("unconditional bonuses: %+v", combat)
	}
	// Two pieces alone must not grant any four-piece effect.
	combat = map[string]float64{}
	applyFourPieceCombatBonuses(combat, map[string]int{"星之碑": 2, "赤翼夜曲": 2})
	if len(combat) != 0 {
		t.Fatal("two pieces granted four-piece bonuses")
	}
}

func TestBloodwingSquadReferenceThresholdAndRole(t *testing.T) {
	for _, tc := range []struct {
		role string
		rate float64
		want float64
	}{{"STUN", 49.99, 0}, {"STUN", 50, 8}, {"STUN", 120, 8}, {"ATTACK", 100, 0}, {"ARMORER", 100, 0}} {
		req := OptimizeRequest{RoleSystem: tc.role, BaseCritRate: 5, ExtraCritRate: 10}
		combat := map[string]float64{"CRIT_RATE": tc.rate - 15}
		sets := map[string]int{"赤翼夜曲": 4}
		applyFourPieceCombatBonuses(combat, sets)
		applyNewDriveSetReferences(combat, sets, req)
		if combat["SQUAD_SHARP_DMG_BONUS"] != tc.want || combat["CRIT_DMG"] != 30 || combat["DAZE_BONUS"] != 5 {
			t.Fatalf("role %s crit %v: %+v", tc.role, tc.rate, combat)
		}
		if combat["ELEMENT_DMG"] != 0 || combat["FIRE_SHARP_DMG"] != 0 {
			t.Fatal("squad buff silently added to personal damage")
		}
	}
}

func TestNewSetsEvaluationAndFireSharpRestriction(t *testing.T) {
	build := []Disc{testDisc("星之碑", 1, sv("HP_FLAT", 2200)), testDisc("星之碑", 2, sv("ATK_FLAT", 316)), testDisc("星之碑", 3, sv("DEF_FLAT", 184)), testDisc("星之碑", 4, sv("CRIT_RATE", 24))}
	req := OptimizeRequest{CharacterName: "挽昼", RoleSystem: "ARMORER", CharacterElement: "FIRE", BaseDEF: 441, BaseCritRate: 5, BaseCritDmg: 50, ExtraStats: map[string]float64{"LACERATION_DMG": 150}}
	r, ok := evaluateBuild(build, req, nil)
	if !ok || r.Stats["DEF_PERCENT"] != 16 || r.PanelCritRate != 46.5 || r.CritRate != 58.5 || r.CombatStats["FIRE_SHARP_DEF_IGNORE"] != 20 {
		t.Fatalf("star evaluation: %+v", r)
	}
	for _, tc := range []struct{ role, element string }{{"ATTACK", "FIRE"}, {"ARMORER", "ELECTRIC"}} {
		combat := map[string]float64{}
		req.RoleSystem, req.CharacterElement = tc.role, tc.element
		applyNewDriveSetReferences(combat, map[string]int{"星之碑": 4}, req)
		if combat["FIRE_SHARP_DEF_IGNORE"] != 0 {
			t.Fatal("star fire-sharp reference leaked to another damage type")
		}
	}
}

func TestBloodwingUsesTriggeredCritWithoutChangingImpact(t *testing.T) {
	build := []Disc{testDisc("赤翼夜曲", 1, sv("HP_FLAT", 2200)), testDisc("赤翼夜曲", 2, sv("ATK_FLAT", 316)), testDisc("赤翼夜曲", 3, sv("DEF_FLAT", 184)), testDisc("赤翼夜曲", 4, sv("CRIT_DMG", 48))}
	req := OptimizeRequest{RoleSystem: "STUN", BaseCritRate: 5, BaseCritDmg: 50, BaseImpact: 100, BaseEnergyRegen: 1.2,
		ExtraStats: map[string]float64{"CRIT_RATE": 21}, CombatExtraStats: map[string]float64{"CRIT_RATE": 24}}
	r, ok := evaluateBuild(build, req, nil)
	if !ok || r.PanelCritRate != 26 || r.CritRate != 50 || r.PanelImpact != 100 || r.CombatStats["SQUAD_SHARP_DMG_BONUS"] != 8 || r.CombatStats["DAZE_BONUS"] != 5 {
		t.Fatalf("bloodwing evaluation: %+v", r)
	}
	for _, name := range []string{"星之碑", "赤翼夜曲"} {
		actual, raw, corrected := parseOCRSetName([]string{name + "[1]"})
		if actual != name || raw != name || corrected {
			t.Fatalf("OCR did not match %s: %s", name, actual)
		}
	}
}
