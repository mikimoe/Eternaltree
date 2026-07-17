package battle

import (
	"fmt"
	"strconv"

	"eternaltree-ps/config"
)

const (
	CharTable       = "Character"
	MonsterTable    = "Client_Monster"
	BattleStageTbl  = "Client_BattleStage"

	charFieldElement   = "8"
	charFieldAddAtk    = "5"
	charFieldAddHp     = "6"
	charFieldMinAtk    = "14"
	charFieldMinHp     = "15"
	charFieldSkills    = "3"
	charFieldRarity    = "16"

	monsterFieldHp      = "3"
	monsterFieldElement = "4"

	stageFieldBossId    = "5"
	stageFieldDifficulty = "12"
	stageFieldEnterBp   = "16"
	stageFieldOpenAp    = "44"
	stageFieldExp       = "51"
)

type CharStats struct {
	CharID   int
	Level    int
	MaxHP    int
	ATK      int
	DEF      int
	Element  int
	Rarity   int
	SkillIDs []int
}

type MonsterStats struct {
	MonsterID int
	MaxHP     int
	ATK       int
	DEF       int
	Element   int
}

type StageConfig struct {
	StageID      int
	BossID       int
	Difficulty   int
	EnterBpCost  int
	OpenApCost   int
	ExpReward    int
	MonsterIDs   []int
}

type PartyMember struct {
	CharID  int
	Level   int
	SkinID  int
	WeaponID int
}

func LoadCharStats(t *config.Tables, charID, level int) *CharStats {
	if level < 1 {
		level = 1
	}
	entry := t.GetEntry(CharTable, strconv.Itoa(charID))
	if entry == nil {
		return nil
	}
	minAtk := entryInt(entry, charFieldMinAtk)
	minHp := entryInt(entry, charFieldMinHp)
	addAtk := entryInt(entry, charFieldAddAtk)
	addHp := entryInt(entry, charFieldAddHp)
	maxHP := minHp + addHp*(level-1)
	if maxHP < 1 {
		maxHP = 100
	}
	atk := minAtk + addAtk*(level-1)
	if atk < 1 {
		atk = 10
	}
	return &CharStats{
		CharID:   charID,
		Level:    level,
		MaxHP:    maxHP,
		ATK:      atk,
		DEF:      atk * 3 / 10,
		Element:  entryInt(entry, charFieldElement),
		Rarity:   entryInt(entry, charFieldRarity),
		SkillIDs: entryIntList(entry, charFieldSkills),
	}
}

func LoadMonsterStats(t *config.Tables, monsterID int) *MonsterStats {
	entry := t.GetEntry(MonsterTable, strconv.Itoa(monsterID))
	if entry == nil {
		return nil
	}
	hp := entryInt(entry, monsterFieldHp)
	if hp < 1 {
		hp = 1000
	}
	atk := hp / 10
	if atk < 1 {
		atk = 10
	}
	return &MonsterStats{
		MonsterID: monsterID,
		MaxHP:     hp,
		ATK:       atk,
		DEF:       atk * 3 / 10,
		Element:   entryInt(entry, monsterFieldElement),
	}
}

func LoadStageConfig(t *config.Tables, stageID int) *StageConfig {
	entry := t.GetEntry(BattleStageTbl, strconv.Itoa(stageID))
	if entry == nil {
		return nil
	}
	sc := &StageConfig{
		StageID:     stageID,
		BossID:      entryInt(entry, stageFieldBossId),
		Difficulty:  entryInt(entry, stageFieldDifficulty),
		EnterBpCost: entryInt(entry, stageFieldEnterBp),
		OpenApCost:  entryInt(entry, stageFieldOpenAp),
		ExpReward:   entryInt(entry, stageFieldExp),
	}
	if sc.BossID > 0 {
		sc.MonsterIDs = []int{sc.BossID}
	}
	return sc
}

func ElementAdvantage(attackerElem, defenderElem int) float64 {
	if attackerElem == 0 || defenderElem == 0 {
		return 1.0
	}
	if attackerElem == defenderElem {
		return 1.0
	}
	adv := map[int]int{1: 3, 3: 2, 2: 1, 4: 5, 5: 6, 6: 5}
	if adv[attackerElem] == defenderElem {
		return 1.5
	}
	if adv[defenderElem] == attackerElem {
		return 0.75
	}
	return 1.0
}

func entryInt(m map[string]any, key string) int {
	v, ok := m[key]
	if !ok {
		return 0
	}
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	case string:
		i, _ := strconv.Atoi(n)
		return i
	}
	return 0
}

func entryIntList(m map[string]any, key string) []int {
	v, ok := m[key]
	if !ok {
		return nil
	}
	switch arr := v.(type) {
	case []any:
		out := make([]int, 0, len(arr))
		for _, x := range arr {
			switch n := x.(type) {
			case float64:
				out = append(out, int(n))
			case int:
				out = append(out, n)
			case string:
				i, _ := strconv.Atoi(n)
				if i > 0 {
					out = append(out, i)
				}
			case map[string]any:
				if id := entryInt(n, "1"); id > 0 {
					out = append(out, id)
				}
			}
		}
		return out
	case string:
		if len(arr) == 0 {
			return nil
		}
		var out []int
		for i := 0; i+8 <= len(arr); i += 8 {
			s := arr[i : i+8]
			var u uint64
			if _, err := fmt.Sscanf(s, "%x", &u); err == nil && u > 0 {
				out = append(out, int(u))
			}
		}
		return out
	}
	return nil
}
