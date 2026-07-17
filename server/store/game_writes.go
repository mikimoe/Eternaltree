package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type RoleUpdate struct {
	Fields map[string]any
}

func NewRoleUpdate() *RoleUpdate {
	return &RoleUpdate{Fields: make(map[string]any)}
}

func (u *RoleUpdate) Set(field string, value any) *RoleUpdate {
	u.Fields[field] = value
	return u
}

func (u *RoleUpdate) SetFavoriteChars(chars []int) *RoleUpdate {
	b, _ := json.Marshal(chars)
	u.Fields["favorite_chars"] = string(b)
	return u
}

func (s *Store) UpdatePlayerRole(uid int64, u *RoleUpdate) error {
	if len(u.Fields) == 0 {
		return nil
	}
	setParts := make([]string, 0, len(u.Fields))
	args := make([]any, 0, len(u.Fields)+1)
	for k, v := range u.Fields {
		setParts = append(setParts, k+"=?")
		args = append(args, v)
	}
	args = append(args, uid)
	_, err := s.db.Exec(
		fmt.Sprintf("UPDATE player_roles SET %s WHERE uid=?", strings.Join(setParts, ",")),
		args...,
	)
	return err
}

func (s *Store) AddGold(uid int64, delta int) (int, error) {
	return s.addCurrency(uid, "gold", delta)
}

func (s *Store) AddGem(uid int64, delta int) (int, error) {
	return s.addCurrency(uid, "gem", delta)
}

func (s *Store) addCurrency(uid int64, col string, delta int) (int, error) {
	var cur int
	err := s.db.QueryRow(fmt.Sprintf("SELECT %s FROM player_roles WHERE uid=?", col), uid).Scan(&cur)
	if err != nil {
		return 0, err
	}
	cur += delta
	if cur < 0 {
		cur = 0
	}
	_, err = s.db.Exec(fmt.Sprintf("UPDATE player_roles SET %s=? WHERE uid=?", col), cur, uid)
	return cur, err
}

type CharDef struct {
	ID       int
	MaxLevel int
	MaxStage int
	MaxTrust int
	SkinID   int
}

func (s *Store) EnsureAllCharacters(uid int64, defs []CharDef) error {
	now := time.Now().Unix()
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, d := range defs {
		if d.ID == 0 {
			continue
		}
		skinID := d.SkinID
		if skinID == 0 {
			skinID = d.ID
		}
		if _, err := tx.Exec(
			`INSERT INTO player_characters
			 (uid, character_id, level, exp, evolution, get_time, skin_id, stage, trust_level, trust, reward_level)
			 VALUES (?, ?, ?, 0, 3, ?, ?, ?, ?, 0, 0)
			 ON CONFLICT(uid, character_id) DO UPDATE SET
			 level=excluded.level, evolution=excluded.evolution, stage=excluded.stage, trust_level=excluded.trust_level`,
			uid, d.ID, d.MaxLevel, now, skinID, d.MaxStage, d.MaxTrust); err != nil {
			return err
		}
	}
	return tx.Commit()
}

type WeaponDef struct {
	ID       int
	MaxLevel int
	MaxStage int
	MaxSklv  int
}

func (s *Store) EnsureAllWeapons(uid int64, defs []WeaponDef) error {
	now := time.Now().Unix()
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, d := range defs {
		if d.ID == 0 {
			continue
		}
		uniqueID := fmt.Sprintf("wp_%d", d.ID)
		evo := d.MaxStage
		if evo <= 0 {
			evo = 5
		}
		if _, err := tx.Exec(
			`INSERT INTO player_weapons
			 (uid, unique_id, weapon_id, level, exp, evolution, skill_level, get_time)
			 VALUES (?, ?, ?, ?, 0, ?, ?, ?)
			 ON CONFLICT(uid, unique_id) DO UPDATE SET
			 level=excluded.level, evolution=excluded.evolution, skill_level=excluded.skill_level`,
			uid, uniqueID, d.ID, d.MaxLevel, evo, d.MaxSklv, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

type SummonDef struct {
	ID       int
	MaxStage int
}

func (s *Store) EnsureAllSummons(uid int64, defs []SummonDef) error {
	now := time.Now().Unix()
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, d := range defs {
		if d.ID == 0 {
			continue
		}
		uniqueID := fmt.Sprintf("sm_%d", d.ID)
		evo := d.MaxStage
		if evo <= 0 {
			evo = 6
		}
		if _, err := tx.Exec(
			`INSERT INTO player_summons
			 (uid, unique_id, summon_id, evolution, locked, get_time, talent)
			 VALUES (?, ?, ?, ?, 0, ?, ?)
			 ON CONFLICT(uid, unique_id) DO UPDATE SET
			 evolution=excluded.evolution, talent=excluded.talent`,
			uid, uniqueID, d.ID, evo, now, evo); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) EnsureAllItems(uid int64, itemIDs []int, count int) error {
	if count <= 0 {
		count = 9999
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, id := range itemIDs {
		if id == 0 {
			continue
		}
		if _, err := tx.Exec(
			`INSERT INTO player_items (uid, item_id, count) VALUES (?, ?, ?)
			 ON CONFLICT(uid, item_id) DO UPDATE SET count=excluded.count`,
			uid, id, count); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) EnsureAllBattleProgress(uid int64, stageIDs []int) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmt, err := tx.Prepare(
		`INSERT INTO player_progress (uid, key, value) VALUES (?, ?, 1)
		 ON CONFLICT(uid, key) DO UPDATE SET value=1`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, id := range stageIDs {
		if id == 0 {
			continue
		}
		if _, err := stmt.Exec(uid, fmt.Sprintf("clear_%d", id)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) EnsureMaxPlayerLevel(uid int64, exp int, legendRank int, legendRankExp int) error {
	_, err := s.db.Exec(
		`UPDATE player_roles SET exp=?, legend_rank=?, legend_rank_exp=? WHERE uid=?`,
		exp, legendRank, legendRankExp, uid)
	return err
}

func (s *Store) UpsertCharacter(uid int64, charID int, fields map[string]any) error {
	now := time.Now().Unix()
	_, err := s.db.Exec(
		`INSERT OR IGNORE INTO player_characters (uid, character_id, get_time) VALUES (?, ?, ?)`,
		uid, charID, now)
	if err != nil {
		return err
	}
	if len(fields) == 0 {
		return nil
	}
	return s.updateCharacterFields(uid, charID, fields)
}

func (s *Store) UpdateCharacterSkin(uid int64, charID int, skinID int) error {
	_, err := s.db.Exec(
		`UPDATE player_characters SET skin_id=? WHERE uid=? AND character_id=?`,
		skinID, uid, charID)
	return err
}

func (s *Store) UpdateCharacterStage(uid int64, charID int, stage int) error {
	_, err := s.db.Exec(
		`UPDATE player_characters SET stage=? WHERE uid=? AND character_id=?`,
		stage, uid, charID)
	return err
}

func (s *Store) UpdateCharacterTrust(uid int64, charID int, trust int, trustLevel int) error {
	_, err := s.db.Exec(
		`UPDATE player_characters SET trust=?, trust_level=? WHERE uid=? AND character_id=?`,
		trust, trustLevel, uid, charID)
	return err
}

func (s *Store) UpdateCharacterEvolution(uid int64, charID int, evolution int) error {
	_, err := s.db.Exec(
		`UPDATE player_characters SET evolution=? WHERE uid=? AND character_id=?`,
		evolution, uid, charID)
	return err
}

func (s *Store) UpdateCharacterLevel(uid int64, charID int, level int, exp int) error {
	_, err := s.db.Exec(
		`UPDATE player_characters SET level=?, exp=? WHERE uid=? AND character_id=?`,
		level, exp, uid, charID)
	return err
}

func (s *Store) updateCharacterFields(uid int64, charID int, fields map[string]any) error {
	setParts := make([]string, 0, len(fields))
	args := make([]any, 0, len(fields)+2)
	for k, v := range fields {
		setParts = append(setParts, k+"=?")
		args = append(args, v)
	}
	args = append(args, uid, charID)
	_, err := s.db.Exec(
		fmt.Sprintf("UPDATE player_characters SET %s WHERE uid=? AND character_id=?", strings.Join(setParts, ",")),
		args...)
	return err
}

func (s *Store) UpsertWeapon(uid int64, uniqueID string, weaponID int) error {
	now := time.Now().Unix()
	_, err := s.db.Exec(
		`INSERT OR REPLACE INTO player_weapons (uid, unique_id, weapon_id, get_time)
		 VALUES (?, ?, ?, ?)`,
		uid, uniqueID, weaponID, now)
	return err
}

func (s *Store) UpdateWeaponLevel(uid int64, uniqueID string, level int, exp int) error {
	_, err := s.db.Exec(
		`UPDATE player_weapons SET level=?, exp=? WHERE uid=? AND unique_id=?`,
		level, exp, uid, uniqueID)
	return err
}

func (s *Store) UpdateWeaponEvolution(uid int64, uniqueID string, evolution int) error {
	_, err := s.db.Exec(
		`UPDATE player_weapons SET evolution=? WHERE uid=? AND unique_id=?`,
		evolution, uid, uniqueID)
	return err
}

func (s *Store) UpdateWeaponSkillLevel(uid int64, uniqueID string, skillLevel int) error {
	_, err := s.db.Exec(
		`UPDATE player_weapons SET skill_level=? WHERE uid=? AND unique_id=?`,
		skillLevel, uid, uniqueID)
	return err
}

func (s *Store) DeleteWeapon(uid int64, uniqueID string) error {
	_, err := s.db.Exec(`DELETE FROM player_weapons WHERE uid=? AND unique_id=?`, uid, uniqueID)
	return err
}

func (s *Store) UpsertSummon(uid int64, summonID int) (string, error) {
	now := time.Now().Unix()
	uniqueID := fmt.Sprintf("sm_%s", uuid.NewString()[:12])
	_, err := s.db.Exec(
		`INSERT INTO player_summons (uid, unique_id, summon_id, get_time) VALUES (?, ?, ?, ?)`,
		uid, uniqueID, summonID, now)
	return uniqueID, err
}

func (s *Store) UpdateSummonLock(uid int64, uniqueID string, locked int) error {
	_, err := s.db.Exec(
		`UPDATE player_summons SET locked=? WHERE uid=? AND unique_id=?`,
		locked, uid, uniqueID)
	return err
}

func (s *Store) UpdateSummonEvolution(uid int64, uniqueID string, evolution int) error {
	_, err := s.db.Exec(
		`UPDATE player_summons SET evolution=? WHERE uid=? AND unique_id=?`,
		evolution, uid, uniqueID)
	return err
}

func (s *Store) UpdateSummonTalent(uid int64, uniqueID string, talent int) error {
	_, err := s.db.Exec(
		`UPDATE player_summons SET talent=? WHERE uid=? AND unique_id=?`,
		talent, uid, uniqueID)
	return err
}

func (s *Store) DeleteSummon(uid int64, uniqueID string) error {
	_, err := s.db.Exec(`DELETE FROM player_summons WHERE uid=? AND unique_id=?`, uid, uniqueID)
	return err
}

func (s *Store) UpsertItem(uid int64, itemID int, count int) error {
	_, err := s.db.Exec(
		`INSERT INTO player_items (uid, item_id, count) VALUES (?, ?, ?)
		 ON CONFLICT(uid, item_id) DO UPDATE SET count=excluded.count`,
		uid, itemID, count)
	return err
}

func (s *Store) AddItem(uid int64, itemID int, delta int) (int, error) {
	var cur int
	err := s.db.QueryRow(
		`SELECT count FROM player_items WHERE uid=? AND item_id=?`, uid, itemID).Scan(&cur)
	if err == sql.ErrNoRows {
		cur = 0
		err = nil
	}
	if err != nil {
		return 0, err
	}
	cur += delta
	if cur < 0 {
		cur = 0
	}
	_, err = s.db.Exec(
		`INSERT INTO player_items (uid, item_id, count) VALUES (?, ?, ?)
		 ON CONFLICT(uid, item_id) DO UPDATE SET count=excluded.count`,
		uid, itemID, cur)
	return cur, err
}

func (s *Store) DeleteItem(uid int64, itemID int) error {
	_, err := s.db.Exec(`DELETE FROM player_items WHERE uid=? AND item_id=?`, uid, itemID)
	return err
}

func (s *Store) UpsertDeck(uid int64, d PlayerDeck) error {
	chars, _ := json.Marshal(d.CharacterIDs)
	skills, _ := json.Marshal(d.SkillIDs)
	cores, _ := json.Marshal(d.CoreSlots)
	summons, _ := json.Marshal(d.SummonSlots)
	_, err := s.db.Exec(
		`INSERT INTO player_decks (uid, deck_id, main_weapon, comment, formation_id, talent_id, element,
			character_ids, skill_ids, core_slots, summon_slots)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(uid, deck_id) DO UPDATE SET
			main_weapon=excluded.main_weapon, comment=excluded.comment,
			formation_id=excluded.formation_id, talent_id=excluded.talent_id,
			element=excluded.element, character_ids=excluded.character_ids,
			skill_ids=excluded.skill_ids, core_slots=excluded.core_slots,
			summon_slots=excluded.summon_slots`,
		uid, d.DeckID, d.MainWeapon, d.Comment, d.FormationID, d.TalentID, d.Element,
		string(chars), string(skills), string(cores), string(summons))
	return err
}

func (s *Store) DeleteDeck(uid int64, deckID int) error {
	_, err := s.db.Exec(`DELETE FROM player_decks WHERE uid=? AND deck_id=?`, uid, deckID)
	return err
}
