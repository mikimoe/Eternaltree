package battle
import (
	"encoding/json"
	"fmt"
	"math/rand"

	"eternaltree-ps/config"
)

type BattleUnit struct {
	ID      int    `json:"id"`
	Side    int    `json:"side"`
	CharID  int    `json:"charId"`
	Level   int    `json:"level"`
	MaxHP   int    `json:"maxHp"`
	HP      int    `json:"hp"`
	ATK     int    `json:"atk"`
	DEF     int    `json:"def"`
	Element int    `json:"element"`
	Burst   int    `json:"burst"`
	Alive   bool   `json:"alive"`
	Buffs   []Buff `json:"buffs"`
}

type Buff struct {
	ID     int    `json:"id"`
	Type   int    `json:"type"`
	Value  int    `json:"value"`
	Turns  int    `json:"turns"`
	Source string `json:"source"`
}

type BattleEvent struct {
	Type     string `json:"type"`
	SourceID int    `json:"sourceId"`
	TargetID int    `json:"targetId"`
	Value    int    `json:"value"`
	Element  int    `json:"element"`
}

type BattleSession struct {
	RaidType string        `json:"raidType"`
	RaidID   int           `json:"raidId"`
	Stage    int           `json:"stage"`
	Turn     int           `json:"turn"`
	Units    []BattleUnit  `json:"units"`
	Wave     int           `json:"wave"`
	MaxWave  int           `json:"maxWave"`
	State    string        `json:"state"`
	Log      []BattleEvent `json:"log"`
}

const maxLogSize = 50

func NewBattleSession(t *config.Tables, raidType string, raidID, stage int, party []PartyMember) (*BattleSession, error) {
	s := &BattleSession{
		RaidType: raidType,
		RaidID:   raidID,
		Stage:    stage,
		Wave:     1,
		MaxWave:  1,
		State:    "ongoing",
	}
	nextID := 1
	for _, m := range party {
		cs := LoadCharStats(t, m.CharID, m.Level)
		if cs == nil {
			cs = &CharStats{CharID: m.CharID, Level: m.Level, MaxHP: 1000, ATK: 100, DEF: 30}
		}
		s.Units = append(s.Units, BattleUnit{
			ID:      nextID,
			Side:    0,
			CharID:  m.CharID,
			Level:   m.Level,
			MaxHP:   cs.MaxHP,
			HP:      cs.MaxHP,
			ATK:     cs.ATK,
			DEF:     cs.DEF,
			Element: cs.Element,
			Burst:   0,
			Alive:   true,
		})
		nextID++
	}
	sc := LoadStageConfig(t, stage)
	if sc == nil {
		sc = &StageConfig{StageID: stage, BossID: 800001, MonsterIDs: []int{800001}}
	}
	for _, mid := range sc.MonsterIDs {
		if mid <= 0 {
			continue
		}
		ms := LoadMonsterStats(t, mid)
		if ms == nil {
			ms = &MonsterStats{MonsterID: mid, MaxHP: 5000, ATK: 200, DEF: 50}
		}
		s.Units = append(s.Units, BattleUnit{
			ID:      nextID,
			Side:    1,
			CharID:  mid,
			Level:   1,
			MaxHP:   ms.MaxHP,
			HP:      ms.MaxHP,
			ATK:     ms.ATK,
			DEF:     ms.DEF,
			Element: ms.Element,
			Burst:   0,
			Alive:   true,
		})
		nextID++
	}
	return s, nil
}

func (s *BattleSession) unit(idx int) *BattleUnit {
	if idx < 0 || idx >= len(s.Units) {
		return nil
	}
	return &s.Units[idx]
}

func (s *BattleSession) NormalAttack(srcIdx, tgtIdx int) []BattleEvent {
	src := s.unit(srcIdx)
	tgt := s.unit(tgtIdx)
	if src == nil || tgt == nil || !src.Alive || !tgt.Alive {
		return nil
	}
	dmg := CalcDamage(src, tgt, SkillMultNormal)
	tgt.HP -= dmg
	if tgt.HP <= 0 {
		tgt.HP = 0
		tgt.Alive = false
	}
	src.Burst += 10
	if src.Burst > 100 {
		src.Burst = 100
	}
	ev := []BattleEvent{
		{Type: "damage", SourceID: src.ID, TargetID: tgt.ID, Value: dmg, Element: src.Element},
	}
	if !tgt.Alive {
		ev = append(ev, BattleEvent{Type: "death", SourceID: src.ID, TargetID: tgt.ID})
	}
	s.Turn++
	s.appendEnemyCounter(ev)
	s.TickBuffs()
	s.Log = appendLog(s.Log, ev)
	return ev
}

func (s *BattleSession) UseSkill(srcIdx, tgtIdx, skillID int) []BattleEvent {
	src := s.unit(srcIdx)
	tgt := s.unit(tgtIdx)
	if src == nil || tgt == nil || !src.Alive || !tgt.Alive {
		return nil
	}
	dmg := CalcDamage(src, tgt, SkillMultSkill)
	tgt.HP -= dmg
	if tgt.HP <= 0 {
		tgt.HP = 0
		tgt.Alive = false
	}
	src.Burst += 20
	if src.Burst > 100 {
		src.Burst = 100
	}
	if rand.Float64() < 0.3 {
		src.Buffs = append(src.Buffs, Buff{ID: skillID, Type: BuffATKUp, Value: 20, Turns: 2, Source: "skill"})
	}
	ev := []BattleEvent{
		{Type: "skill", SourceID: src.ID, TargetID: tgt.ID, Value: dmg, Element: src.Element},
	}
	if !tgt.Alive {
		ev = append(ev, BattleEvent{Type: "death", SourceID: src.ID, TargetID: tgt.ID})
	}
	s.Turn++
	s.appendEnemyCounter(ev)
	s.TickBuffs()
	s.Log = appendLog(s.Log, ev)
	return ev
}

func (s *BattleSession) UseBurst(srcIdx, tgtIdx int) []BattleEvent {
	src := s.unit(srcIdx)
	tgt := s.unit(tgtIdx)
	if src == nil || tgt == nil || !src.Alive || !tgt.Alive || src.Burst < 100 {
		return nil
	}
	src.Burst = 0
	dmg := CalcDamage(src, tgt, SkillMultBurst)
	tgt.HP -= dmg
	if tgt.HP <= 0 {
		tgt.HP = 0
		tgt.Alive = false
	}
	ev := []BattleEvent{
		{Type: "burst", SourceID: src.ID, TargetID: tgt.ID, Value: dmg, Element: src.Element},
	}
	if !tgt.Alive {
		ev = append(ev, BattleEvent{Type: "death", SourceID: src.ID, TargetID: tgt.ID})
	}
	s.Turn++
	s.appendEnemyCounter(ev)
	s.TickBuffs()
	s.Log = appendLog(s.Log, ev)
	return ev
}

func (s *BattleSession) UseLBSkill(srcIdx, tgtIdx int) []BattleEvent {
	src := s.unit(srcIdx)
	tgt := s.unit(tgtIdx)
	if src == nil || tgt == nil || !src.Alive || !tgt.Alive {
		return nil
	}
	dmg := CalcDamage(src, tgt, SkillMultLB)
	tgt.HP -= dmg
	if tgt.HP <= 0 {
		tgt.HP = 0
		tgt.Alive = false
	}
	src.Burst += 15
	if src.Burst > 100 {
		src.Burst = 100
	}
	ev := []BattleEvent{
		{Type: "lbSkill", SourceID: src.ID, TargetID: tgt.ID, Value: dmg, Element: src.Element},
	}
	if !tgt.Alive {
		ev = append(ev, BattleEvent{Type: "death", SourceID: src.ID, TargetID: tgt.ID})
	}
	s.Turn++
	s.appendEnemyCounter(ev)
	s.TickBuffs()
	s.Log = appendLog(s.Log, ev)
	return ev
}

func (s *BattleSession) CallSummon(srcIdx, tgtIdx, summonID int) []BattleEvent {
	src := s.unit(srcIdx)
	tgt := s.unit(tgtIdx)
	if src == nil || tgt == nil || !tgt.Alive {
		return nil
	}
	dmg := CalcDamage(src, tgt, SkillMultSummon)
	tgt.HP -= dmg
	if tgt.HP <= 0 {
		tgt.HP = 0
		tgt.Alive = false
	}
	ev := []BattleEvent{
		{Type: "summon", SourceID: src.ID, TargetID: tgt.ID, Value: dmg, Element: src.Element},
	}
	if !tgt.Alive {
		ev = append(ev, BattleEvent{Type: "death", SourceID: src.ID, TargetID: tgt.ID})
	}
	s.Log = appendLog(s.Log, ev)
	return ev
}

func (s *BattleSession) UseRaidItem(itemID, tgtIdx int) []BattleEvent {
	tgt := s.unit(tgtIdx)
	if tgt == nil {
		return nil
	}
	heal := tgt.MaxHP / 5
	tgt.HP += heal
	if tgt.HP > tgt.MaxHP {
		tgt.HP = tgt.MaxHP
	}
	if !tgt.Alive && tgt.HP > 0 {
		tgt.Alive = true
	}
	ev := []BattleEvent{
		{Type: "item", SourceID: 0, TargetID: tgt.ID, Value: heal, Element: 0},
	}
	s.Log = appendLog(s.Log, ev)
	return ev
}

func (s *BattleSession) appendEnemyCounter(ev []BattleEvent) []BattleEvent {
	for i := range s.Units {
		u := &s.Units[i]
		if u.Side != 1 || !u.Alive {
			continue
		}
		firstAlive := -1
		for j := range s.Units {
			if s.Units[j].Side == 0 && s.Units[j].Alive {
				firstAlive = j
				break
			}
		}
		if firstAlive < 0 {
			break
		}
		tgt := &s.Units[firstAlive]
		dmg := CalcDamage(u, tgt, SkillMultNormal)
		tgt.HP -= dmg
		if tgt.HP <= 0 {
			tgt.HP = 0
			tgt.Alive = false
			ev = append(ev, BattleEvent{Type: "death", SourceID: u.ID, TargetID: tgt.ID})
		}
		ev = append(ev, BattleEvent{Type: "damage", SourceID: u.ID, TargetID: tgt.ID, Value: dmg, Element: u.Element})
		break
	}
	return ev
}

func (s *BattleSession) TickBuffs() {
	for i := range s.Units {
		u := &s.Units[i]
		if !u.Alive {
			continue
		}
		for j := len(u.Buffs) - 1; j >= 0; j-- {
			b := &u.Buffs[j]
			switch b.Type {
			case BuffDOT:
				u.HP -= b.Value
				if u.HP <= 0 {
					u.HP = 0
					u.Alive = false
				}
			case BuffHOT:
				u.HP += b.Value
				if u.HP > u.MaxHP {
					u.HP = u.MaxHP
				}
			}
			b.Turns--
			if b.Turns <= 0 {
				u.Buffs = append(u.Buffs[:j], u.Buffs[j+1:]...)
			}
		}
	}
}

func (s *BattleSession) CheckWin() bool {
	if s.Wave < s.MaxWave {
		return false
	}
	for i := range s.Units {
		if s.Units[i].Side == 1 && s.Units[i].Alive {
			return false
		}
	}
	s.State = "won"
	return true
}

func (s *BattleSession) CheckLose() bool {
	for i := range s.Units {
		if s.Units[i].Side == 0 && s.Units[i].Alive {
			return false
		}
	}
	s.State = "lost"
	return true
}

func (s *BattleSession) Retreat() {
	s.State = "retreated"
}

func (s *BattleSession) Serialize() (string, error) {
	b, err := json.Marshal(s)
	if err != nil {
		return "", fmt.Errorf("serialize battle: %w", err)
	}
	return string(b), nil
}

func DeserializeBattleSession(state string) (*BattleSession, error) {
	if state == "" || state == "{}" {
		return nil, fmt.Errorf("empty state")
	}
	var s BattleSession
	if err := json.Unmarshal([]byte(state), &s); err != nil {
		return nil, fmt.Errorf("deserialize battle: %w", err)
	}
	return &s, nil
}

func (s *BattleSession) PlayerUnits() []BattleUnit {
	var out []BattleUnit
	for _, u := range s.Units {
		if u.Side == 0 {
			out = append(out, u)
		}
	}
	return out
}

func (s *BattleSession) EnemyUnits() []BattleUnit {
	var out []BattleUnit
	for _, u := range s.Units {
		if u.Side == 1 {
			out = append(out, u)
		}
	}
	return out
}

func (s *BattleSession) Snapshot() map[string]any {
	units := make([]map[string]any, 0, len(s.Units))
	for _, u := range s.Units {
		units = append(units, map[string]any{
			"id":      uint(u.ID),
			"side":    uint(u.Side),
			"charId":  uint(u.CharID),
			"level":   uint(u.Level),
			"maxHp":   uint(u.MaxHP),
			"hp":      uint(u.HP),
			"atk":     uint(u.ATK),
			"def":     uint(u.DEF),
			"element": uint(u.Element),
			"burst":   uint(u.Burst),
			"alive":   u.Alive,
		})
	}
	return map[string]any{
		"raidType": s.RaidType,
		"raidId":   uint(s.RaidID),
		"stage":    uint(s.Stage),
		"turn":     uint(s.Turn),
		"wave":     uint(s.Wave),
		"maxWave":  uint(s.MaxWave),
		"state":    s.State,
		"units":    units,
	}
}

func appendLog(log []BattleEvent, ev []BattleEvent) []BattleEvent {
	log = append(log, ev...)
	if len(log) > maxLogSize {
		log = log[len(log)-maxLogSize:]
	}
	return log
}
