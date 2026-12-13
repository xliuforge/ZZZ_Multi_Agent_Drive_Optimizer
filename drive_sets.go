package main

import "strings"

// Enemy defense and squad buffs remain references. Do not treat daze bonuses
// as Impact or propagate a wearer's squad buff into another saved plan.
func applyNewDriveSetReferences(combat map[string]float64, sets map[string]int, req OptimizeRequest) {
	if sets["星之碑"] >= 4 && roleIsArmorer(req.RoleSystem) && strings.EqualFold(req.CharacterElement, "FIRE") {
		combat["FIRE_SHARP_DEF_IGNORE"] += 20
	}
	if sets["赤翼夜曲"] >= 4 && strings.EqualFold(req.RoleSystem, "STUN") {
		rate := req.BaseCritRate + req.ExtraCritRate + combat["CRIT_RATE"]
		if rate+1e-9 >= 50 {
			// Assume an EX Special or Chain Attack has triggered the 25s buff.
			combat["SQUAD_SHARP_DMG_BONUS"] = 8
		}
	}
}
