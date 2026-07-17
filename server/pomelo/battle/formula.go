package battle


import "math/rand"

const (
	BuffATKUp   = 1
	BuffDEFUp   = 2
	BuffATKDown = 3
	BuffDEFDown = 4
	BuffDOT     = 5
	BuffHOT     = 6

	SkillMultNormal = 1.0
	SkillMultSkill  = 1.5
	SkillMultBurst  = 3.0
	SkillMultLB     = 2.0
	SkillMultSummon = 1.2
)

func CalcDamage(src, tgt *BattleUnit, skillMult float64) int {
	baseATK := effectiveATK(src)
	baseDEF := effectiveDEF(tgt)
	elemMult := ElementAdvantage(src.Element, tgt.Element)
	raw := float64(baseATK)*skillMult*elemMult - float64(baseDEF)*0.5
	if raw < 1 {
		raw = 1
	}
	variance := 0.9 + rand.Float64()*0.2
	dmg := int(raw * variance)
	if dmg < 1 {
		dmg = 1
	}
	return dmg
}

func effectiveATK(u *BattleUnit) int {
	atk := u.ATK
	mult := 1.0
	for _, b := range u.Buffs {
		switch b.Type {
		case BuffATKUp:
			mult += float64(b.Value) / 100.0
		case BuffATKDown:
			mult -= float64(b.Value) / 100.0
		}
	}
	if mult < 0.1 {
		mult = 0.1
	}
	return int(float64(atk) * mult)
}

func effectiveDEF(u *BattleUnit) int {
	def := u.DEF
	mult := 1.0
	for _, b := range u.Buffs {
		switch b.Type {
		case BuffDEFUp:
			mult += float64(b.Value) / 100.0
		case BuffDEFDown:
			mult -= float64(b.Value) / 100.0
		}
	}
	if mult < 0.1 {
		mult = 0.1
	}
	return int(float64(def) * mult)
}
