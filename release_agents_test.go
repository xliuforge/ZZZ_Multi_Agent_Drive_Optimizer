package main

import (
	"math"
	"testing"
)

func TestSunbringerInitialConversionAndFireSharpDamage(t *testing.T) {
	req := OptimizeRequest{CharacterName: "挽昼", CharacterElement: "FIRE", RoleSystem: "ARMORER", Mode: "ARMORER_DEF", BaseDEF: 441, BaseCritRate: 5, BaseCritDmg: 50,
		ExtraStats:       map[string]float64{"BASE_DEF": 446, "DEF_PERCENT": 48, "CRIT_RATE": 28.8, "LACERATION_DMG": 150},
		CombatExtraStats: map[string]float64{"CRIT_RATE": 60, "FIRE_DMG": 20, "FIRE_SHARP_DMG": 10, "DEF_IGNORE": 20}}
	r, ok := evaluateBuild(nil, req, nil)
	if !ok || r.PanelCritRate != 51.3 || r.CritRate != 111.3 {
		t.Fatalf("panel/combat: %+v", r)
	}
	want := round(r.FinalDefense*calcLacerationMultiplier(111.3, 150)*1.3, 3)
	if r.DamageIndex != want {
		t.Fatalf("damage %v want %v", r.DamageIndex, want)
	}
	// Triggered ordinary CD and display-only enemy defense ignore must not feed
	// back into initial crit or the sharp damage proxy.
	req.CombatExtraStats["CRIT_DMG"] = 999
	req.CombatExtraStats["DEF_IGNORE"] = 99
	other, _ := evaluateBuild(nil, req, nil)
	if other.DamageIndex != r.DamageIndex || other.PanelCritRate != r.PanelCritRate {
		t.Fatal("combat CD or ignored enemy stats affected sharp damage")
	}
	req.CharacterName = "其他锋御"
	if claretInitialCritBonus(req, 100) != 0 {
		t.Fatal("conversion leaked to unrelated character")
	}
}

func TestRobinDefenseReadsInitialHPAndCaps(t *testing.T) {
	for _, tc := range []struct{ hp, want float64 }{{15000, 0}, {16000, 0}, {21000, 500}, {26000, 1000}, {40000, 1000}} {
		req := OptimizeRequest{CharacterName: "知更鸟", RoleSystem: "DEFENSE", BaseHP: tc.hp}
		combat := map[string]float64{"HP_PERCENT": 999, "SHIELD_BONUS": 24}
		applyNewAgentCombatBonuses(combat, nil, req, 0)
		if math.Abs(combat["DEF_FLAT"]-tc.want) > 1e-8 || combat["ROBIN_SHIELD_CAP"] != tc.hp*0.12 {
			t.Fatalf("hp %v: %+v", tc.hp, combat)
		}
	}
	req := OptimizeRequest{CharacterName: "知更鸟", RoleSystem: "DEFENSE", BaseHP: 20000}
	combat := map[string]float64{}
	applyNewAgentCombatBonuses(combat, map[string]float64{"HP_PERCENT": 30}, req, 0)
	if combat["DEF_FLAT"] != 1000 {
		t.Fatal("static HP bonus was omitted")
	}
	req.CharacterName = "赛斯"
	combat = map[string]float64{}
	applyNewAgentCombatBonuses(combat, nil, req, 0)
	if len(combat) != 0 {
		t.Fatal("Robin buffs leaked to another agent")
	}
}
