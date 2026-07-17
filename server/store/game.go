package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

const gameSchema = `
CREATE TABLE IF NOT EXISTS player_roles (
    uid INTEGER PRIMARY KEY,
    player_id INTEGER NOT NULL,
    exp INTEGER DEFAULT 0,
    sex INTEGER DEFAULT 0,
    role_name TEXT DEFAULT '',
    current_deck_id INTEGER DEFAULT 2200001,
    gold INTEGER DEFAULT 100000,
    gem INTEGER DEFAULT 10000,
    ap INTEGER DEFAULT 100,
    bp INTEGER DEFAULT 100,
    ap_recover_time INTEGER DEFAULT 0,
    bp_recover_time INTEGER DEFAULT 0,
    current_icon_id INTEGER DEFAULT 0,
    current_head_id INTEGER DEFAULT 0,
    current_title_id INTEGER DEFAULT 0,
    introduction TEXT DEFAULT '',
    rg TEXT DEFAULT '',
    tp INTEGER DEFAULT 0,
    tp_recover_time INTEGER DEFAULT 0,
    legend_rank INTEGER DEFAULT 0,
    legend_rank_exp INTEGER DEFAULT 0,
    role_create_time INTEGER DEFAULT 0,
    op INTEGER DEFAULT 0
);
CREATE TABLE IF NOT EXISTS player_characters (
    uid INTEGER NOT NULL,
    character_id INTEGER NOT NULL,
    level INTEGER DEFAULT 1,
    exp INTEGER DEFAULT 0,
    evolution INTEGER DEFAULT 1,
    get_time INTEGER DEFAULT 0,
    skin_id INTEGER DEFAULT 0,
    stage INTEGER DEFAULT 1,
    trust_level INTEGER DEFAULT 1,
    trust INTEGER DEFAULT 0,
    reward_level INTEGER DEFAULT 0,
    PRIMARY KEY (uid, character_id)
);
CREATE TABLE IF NOT EXISTS player_weapons (
    uid INTEGER NOT NULL,
    unique_id TEXT NOT NULL,
    weapon_id INTEGER NOT NULL,
    level INTEGER DEFAULT 1,
    exp INTEGER DEFAULT 0,
    evolution INTEGER DEFAULT 1,
    skill_level INTEGER DEFAULT 1,
    get_time INTEGER DEFAULT 0,
    PRIMARY KEY (uid, unique_id)
);
CREATE TABLE IF NOT EXISTS player_summons (
    uid INTEGER NOT NULL,
    unique_id TEXT NOT NULL,
    summon_id INTEGER NOT NULL,
    evolution INTEGER DEFAULT 1,
    locked INTEGER DEFAULT 0,
    get_time INTEGER DEFAULT 0,
    talent INTEGER DEFAULT 0,
    PRIMARY KEY (uid, unique_id)
);
CREATE TABLE IF NOT EXISTS player_items (
    uid INTEGER NOT NULL,
    item_id INTEGER NOT NULL,
    count INTEGER DEFAULT 0,
    PRIMARY KEY (uid, item_id)
);
CREATE TABLE IF NOT EXISTS player_decks (
    uid INTEGER NOT NULL,
    deck_id INTEGER NOT NULL,
    main_weapon TEXT DEFAULT '',
    comment TEXT DEFAULT '',
    formation_id INTEGER DEFAULT 2200001,
    talent_id INTEGER DEFAULT 0,
    element INTEGER DEFAULT 0,
    character_ids TEXT DEFAULT '[]',
    skill_ids TEXT DEFAULT '[]',
    core_slots TEXT DEFAULT '[]',
    summon_slots TEXT DEFAULT '[]',
    PRIMARY KEY (uid, deck_id)
);
CREATE TABLE IF NOT EXISTS player_tasks (
    uid INTEGER NOT NULL,
    task_id INTEGER NOT NULL,
    status INTEGER DEFAULT 0,
    progress INTEGER DEFAULT 0,
    take_flag INTEGER DEFAULT 0,
    PRIMARY KEY (uid, task_id)
);
CREATE TABLE IF NOT EXISTS player_signin (
    uid INTEGER PRIMARY KEY,
    day_sign_count INTEGER DEFAULT 0,
    last_sign_time INTEGER DEFAULT 0,
    total_sign_count INTEGER DEFAULT 0
);
CREATE TABLE IF NOT EXISTS player_gacha_records (
    uid INTEGER NOT NULL,
    gacha_id INTEGER NOT NULL,
    char_id INTEGER DEFAULT 0,
    summon_id INTEGER DEFAULT 0,
    time INTEGER NOT NULL,
    PRIMARY KEY (uid, gacha_id, time)
);
CREATE TABLE IF NOT EXISTS player_store_daily (
    uid INTEGER NOT NULL,
    store_id INTEGER NOT NULL,
    bought_count INTEGER DEFAULT 0,
    refresh_time INTEGER DEFAULT 0,
    PRIMARY KEY (uid, store_id)
);
CREATE TABLE IF NOT EXISTS player_store_weekly (
    uid INTEGER NOT NULL,
    store_id INTEGER NOT NULL,
    bought_count INTEGER DEFAULT 0,
    refresh_time INTEGER DEFAULT 0,
    PRIMARY KEY (uid, store_id)
);
CREATE TABLE IF NOT EXISTS player_mails (
    uid INTEGER NOT NULL,
    mail_id INTEGER NOT NULL,
    type INTEGER DEFAULT 0,
    title TEXT DEFAULT '',
    content TEXT DEFAULT '',
    send_time INTEGER DEFAULT 0,
    read_flag INTEGER DEFAULT 0,
    recv_flag INTEGER DEFAULT 0,
    attachments TEXT DEFAULT '[]',
    PRIMARY KEY (uid, mail_id)
);
CREATE TABLE IF NOT EXISTS player_friends (
    uid INTEGER NOT NULL,
    friend_uid INTEGER NOT NULL,
    remark TEXT DEFAULT '',
    add_time INTEGER DEFAULT 0,
    PRIMARY KEY (uid, friend_uid)
);
CREATE TABLE IF NOT EXISTS player_blacklist (
    uid INTEGER NOT NULL,
    target_uid INTEGER NOT NULL,
    add_time INTEGER DEFAULT 0,
    PRIMARY KEY (uid, target_uid)
);
CREATE TABLE IF NOT EXISTS player_expeditions (
    uid INTEGER NOT NULL,
    expedition_id INTEGER NOT NULL,
    start_time INTEGER DEFAULT 0,
    end_time INTEGER DEFAULT 0,
    char_ids TEXT DEFAULT '[]',
    PRIMARY KEY (uid, expedition_id)
);
CREATE TABLE IF NOT EXISTS player_progress (
    uid INTEGER NOT NULL,
    key TEXT NOT NULL,
    value INTEGER DEFAULT 0,
    PRIMARY KEY (uid, key)
);
CREATE TABLE IF NOT EXISTS raid_sessions (
    uid INTEGER PRIMARY KEY,
    raid_type TEXT DEFAULT '',
    raid_id INTEGER DEFAULT 0,
    stage INTEGER DEFAULT 0,
    turn INTEGER DEFAULT 0,
    state TEXT DEFAULT '{}',
    updated INTEGER DEFAULT 0
);
CREATE TABLE IF NOT EXISTS guilds (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    comment TEXT DEFAULT '',
    owner_uid INTEGER NOT NULL,
    auth_type INTEGER DEFAULT 0,
    level INTEGER DEFAULT 1,
    exp INTEGER DEFAULT 0,
    created_at INTEGER DEFAULT 0
);
CREATE TABLE IF NOT EXISTS guild_members (
    guild_id INTEGER NOT NULL,
    uid INTEGER NOT NULL,
    role INTEGER DEFAULT 0,
    join_time INTEGER DEFAULT 0,
    contribution INTEGER DEFAULT 0,
    PRIMARY KEY (guild_id, uid)
);
CREATE TABLE IF NOT EXISTS guild_join_requests (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    guild_id INTEGER NOT NULL,
    uid INTEGER NOT NULL,
    created_at INTEGER DEFAULT 0
);
CREATE TABLE IF NOT EXISTS player_cores (
    uid INTEGER NOT NULL,
    unique_id TEXT NOT NULL,
    core_id INTEGER NOT NULL,
    level INTEGER DEFAULT 1,
    exp INTEGER DEFAULT 0,
    evolution INTEGER DEFAULT 1,
    talent INTEGER DEFAULT 0,
    locked INTEGER DEFAULT 0,
    get_time INTEGER DEFAULT 0,
    PRIMARY KEY (uid, unique_id)
);
CREATE TABLE IF NOT EXISTS player_pledges (
    uid INTEGER NOT NULL,
    character_id INTEGER NOT NULL,
    slot INTEGER DEFAULT 0,
    pledge_id INTEGER DEFAULT 0,
    locked INTEGER DEFAULT 0,
    PRIMARY KEY (uid, character_id, slot)
);
CREATE TABLE IF NOT EXISTS player_friend_requests (
    uid INTEGER NOT NULL,
    target_uid INTEGER NOT NULL,
    message TEXT DEFAULT '',
    created_at INTEGER DEFAULT 0,
    PRIMARY KEY (uid, target_uid)
);
CREATE TABLE IF NOT EXISTS player_manufactures (
    uid INTEGER NOT NULL,
    slot INTEGER NOT NULL,
    recipe_id INTEGER DEFAULT 0,
    start_time INTEGER DEFAULT 0,
    end_time INTEGER DEFAULT 0,
    PRIMARY KEY (uid, slot)
);
CREATE TABLE IF NOT EXISTS player_sp_char_talents (
    uid INTEGER NOT NULL,
    char_id INTEGER NOT NULL,
    talent_id INTEGER NOT NULL,
    enabled INTEGER DEFAULT 1,
    PRIMARY KEY (uid, char_id, talent_id)
);
CREATE TABLE IF NOT EXISTS player_chat_messages (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    from_uid INTEGER NOT NULL,
    to_uid INTEGER NOT NULL,
    content TEXT DEFAULT '',
    created_at INTEGER DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_chat_to_uid ON player_chat_messages (to_uid, created_at);
CREATE INDEX IF NOT EXISTS idx_chat_from_uid ON player_chat_messages (from_uid, created_at);
`

func (s *Store) migrateGame() error {
	if _, err := s.db.Exec(gameSchema); err != nil {
		return err
	}
	return s.migratePlayerRolesColumns()
}

func (s *Store) migratePlayerRolesColumns() error {
	cols := []string{
		"favorite_chars TEXT DEFAULT '[]'",
		"show_type INTEGER DEFAULT 0",
		"show_id INTEGER DEFAULT 0",
		"show_skin INTEGER DEFAULT 0",
	}
	for _, c := range cols {
		colName := c[:strings.IndexByte(c, ' ')]
		var exists int
		err := s.db.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('player_roles') WHERE name=?`, colName).Scan(&exists)
		if err != nil {
			return err
		}
		if exists == 0 {
			if _, err := s.db.Exec(fmt.Sprintf("ALTER TABLE player_roles ADD COLUMN %s", c)); err != nil {
				return fmt.Errorf("alter player_roles add %s: %w", colName, err)
			}
		}
	}
	return nil
}

func (s *Store) GetPlayerRole(uid int64) (*PlayerRole, error) {
	r := &PlayerRole{UID: uid}
	var favChars string
	err := s.db.QueryRow(
		`SELECT player_id, exp, sex, role_name, current_deck_id, gold, gem,
			ap, bp, ap_recover_time, bp_recover_time, current_icon_id,
			current_head_id, current_title_id, introduction, rg, tp,
			tp_recover_time, legend_rank, legend_rank_exp, role_create_time, op,
			favorite_chars, show_type, show_id, show_skin
		 FROM player_roles WHERE uid=?`, uid,
	).Scan(&r.PlayerID, &r.Exp, &r.Sex, &r.RoleName, &r.CurrentDeckID, &r.Gold, &r.Gem,
		&r.AP, &r.BP, &r.APRecoverTime, &r.BPRecoverTime, &r.CurrentIconID,
		&r.CurrentHeadID, &r.CurrentTitleID, &r.Introduction, &r.RG, &r.TP,
		&r.TPRecoverTime, &r.LegendRank, &r.LegendRankExp, &r.RoleCreateTime, &r.Op,
		&favChars, &r.ShowType, &r.ShowID, &r.ShowSkin)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err == nil {
		json.Unmarshal([]byte(favChars), &r.FavoriteChars)
	}
	return r, err
}

func (s *Store) GetCharacters(uid int64) ([]PlayerCharacter, error) {
	rows, err := s.db.Query(
		`SELECT character_id, level, exp, evolution, get_time, skin_id, stage,
			trust_level, trust, reward_level
		 FROM player_characters WHERE uid=? ORDER BY character_id`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PlayerCharacter
	for rows.Next() {
		var c PlayerCharacter
		if err := rows.Scan(&c.CharacterID, &c.Level, &c.Exp, &c.Evolution,
			&c.GetTime, &c.SkinID, &c.Stage, &c.TrustLevel, &c.Trust,
			&c.RewardLevel); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) GetWeapons(uid int64) ([]PlayerWeapon, error) {
	rows, err := s.db.Query(
		`SELECT unique_id, weapon_id, level, exp, evolution, skill_level, get_time
		 FROM player_weapons WHERE uid=?`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PlayerWeapon
	for rows.Next() {
		var w PlayerWeapon
		if err := rows.Scan(&w.UniqueID, &w.WeaponID, &w.Level, &w.Exp,
			&w.Evolution, &w.SkillLevel, &w.GetTime); err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

func (s *Store) GetSummons(uid int64) ([]PlayerSummon, error) {
	rows, err := s.db.Query(
		`SELECT unique_id, summon_id, evolution, locked, get_time, talent
		 FROM player_summons WHERE uid=?`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PlayerSummon
	for rows.Next() {
		var sm PlayerSummon
		if err := rows.Scan(&sm.UniqueID, &sm.SummonID, &sm.Evolution,
			&sm.Locked, &sm.GetTime, &sm.Talent); err != nil {
			return nil, err
		}
		out = append(out, sm)
	}
	return out, rows.Err()
}

func (s *Store) GetItems(uid int64) ([]PlayerItem, error) {
	rows, err := s.db.Query(
		`SELECT item_id, count FROM player_items WHERE uid=? AND count > 0`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PlayerItem
	for rows.Next() {
		var it PlayerItem
		if err := rows.Scan(&it.ItemID, &it.Count); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func (s *Store) GetDecks(uid int64) ([]PlayerDeck, error) {
	rows, err := s.db.Query(
		`SELECT deck_id, main_weapon, comment, formation_id, talent_id, element,
			character_ids, skill_ids, core_slots, summon_slots
		 FROM player_decks WHERE uid=?`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PlayerDeck
	for rows.Next() {
		var d PlayerDeck
		var charIDs, skillIDs, cores, summons string
		if err := rows.Scan(&d.DeckID, &d.MainWeapon, &d.Comment, &d.FormationID,
			&d.TalentID, &d.Element, &charIDs, &skillIDs, &cores, &summons); err != nil {
			return nil, err
		}
		json.Unmarshal([]byte(charIDs), &d.CharacterIDs)
		json.Unmarshal([]byte(skillIDs), &d.SkillIDs)
		json.Unmarshal([]byte(cores), &d.CoreSlots)
		json.Unmarshal([]byte(summons), &d.SummonSlots)
		out = append(out, d)
	}
	return out, rows.Err()
}

type InitConfig struct {
	InitialCharacter int
	InitialSkinID    int
	InitialSummon    int
	DefaultDeckID    int
	DefaultFormation int
	GoldItemID       int
	GemItemID        int
	InitGold         int
	InitGem          int
}

func (s *Store) InitNewPlayer(uid int64, sex int, roleName string, cfg InitConfig) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	now := time.Now().Unix()
	if _, err = tx.Exec(
		`INSERT INTO player_roles (uid, player_id, sex, role_name, role_create_time, rg)
		 VALUES (?, ?, ?, ?, ?, 'newbie')`, uid, uid, sex, roleName, now); err != nil {
		return err
	}

	if _, err = tx.Exec(
		`INSERT OR IGNORE INTO player_characters (uid, character_id, skin_id, get_time)
		 VALUES (?, ?, ?, ?)`, uid, cfg.InitialCharacter, cfg.InitialSkinID, now); err != nil {
		return err
	}

	summonUID := fmt.Sprintf("sm_%s", uuid.NewString()[:12])
	if _, err = tx.Exec(
		`INSERT INTO player_summons (uid, unique_id, summon_id, get_time)
		 VALUES (?, ?, ?, ?)`, uid, summonUID, cfg.InitialSummon, now); err != nil {
		return err
	}

	chars, _ := json.Marshal([]int{cfg.InitialCharacter})
	if _, err = tx.Exec(
		`INSERT INTO player_decks (uid, deck_id, formation_id, character_ids)
		 VALUES (?, ?, ?, ?)`, uid, cfg.DefaultDeckID, cfg.DefaultFormation, string(chars)); err != nil {
		return err
	}

	if _, err = tx.Exec(
		`INSERT INTO player_items (uid, item_id, count) VALUES (?, ?, ?)`,
		uid, cfg.GoldItemID, cfg.InitGold); err != nil {
		return err
	}
	if _, err = tx.Exec(
		`INSERT INTO player_items (uid, item_id, count) VALUES (?, ?, ?)`,
		uid, cfg.GemItemID, cfg.InitGem); err != nil {
		return err
	}

	return tx.Commit()
}
