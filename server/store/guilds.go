package store

import (
	"database/sql"
	"time"
)

type Guild struct {
	ID        int64
	Name      string
	Comment   string
	OwnerUID  int64
	AuthType  int
	Level     int
	Exp       int
	CreatedAt int64
}

type GuildMember struct {
	GuildID      int64
	UID          int64
	Role         int
	JoinTime     int64
	Contribution int
}

type GuildJoinRequest struct {
	ID        int64
	GuildID   int64
	UID       int64
	CreatedAt int64
}

func (s *Store) CreateGuild(name string, comment string, ownerUID int64) (*Guild, error) {
	now := time.Now().Unix()
	res, err := s.db.Exec(
		`INSERT INTO guilds (name, comment, owner_uid, auth_type, level, exp, created_at)
		 VALUES (?, ?, ?, 0, 1, 0, ?)`,
		name, comment, ownerUID, now)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	g := &Guild{
		ID: id, Name: name, Comment: comment, OwnerUID: ownerUID,
		AuthType: 0, Level: 1, Exp: 0, CreatedAt: now,
	}
	_, err = s.db.Exec(
		`INSERT INTO guild_members (guild_id, uid, role, join_time, contribution)
		 VALUES (?, ?, 2, ?, 0)`,
		id, ownerUID, now)
	if err != nil {
		return nil, err
	}
	return g, nil
}

func (s *Store) GetGuild(id int64) (*Guild, error) {
	g := &Guild{}
	err := s.db.QueryRow(
		`SELECT id, name, comment, owner_uid, auth_type, level, exp, created_at
		 FROM guilds WHERE id=?`, id,
	).Scan(&g.ID, &g.Name, &g.Comment, &g.OwnerUID, &g.AuthType, &g.Level, &g.Exp, &g.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return g, err
}

func (s *Store) SearchGuildsByName(name string, limit int) ([]*Guild, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	rows, err := s.db.Query(
		`SELECT id, name, comment, owner_uid, auth_type, level, exp, created_at
		 FROM guilds WHERE name LIKE ? LIMIT ?`,
		"%"+name+"%", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Guild
	for rows.Next() {
		g := &Guild{}
		if err := rows.Scan(&g.ID, &g.Name, &g.Comment, &g.OwnerUID, &g.AuthType, &g.Level, &g.Exp, &g.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

func (s *Store) GetGuildByMember(uid int64) (*Guild, error) {
	var guildID int64
	err := s.db.QueryRow(`SELECT guild_id FROM guild_members WHERE uid=?`, uid).Scan(&guildID)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return s.GetGuild(guildID)
}

func (s *Store) GetGuildMembers(guildID int64) ([]*GuildMember, error) {
	rows, err := s.db.Query(
		`SELECT guild_id, uid, role, join_time, contribution
		 FROM guild_members WHERE guild_id=? ORDER BY role DESC, join_time ASC`, guildID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*GuildMember
	for rows.Next() {
		m := &GuildMember{}
		if err := rows.Scan(&m.GuildID, &m.UID, &m.Role, &m.JoinTime, &m.Contribution); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Store) AddGuildMember(guildID, uid int64, role int) error {
	_, err := s.db.Exec(
		`INSERT OR IGNORE INTO guild_members (guild_id, uid, role, join_time, contribution)
		 VALUES (?, ?, ?, ?, 0)`,
		guildID, uid, role, time.Now().Unix())
	return err
}

func (s *Store) RemoveGuildMember(guildID, uid int64) error {
	_, err := s.db.Exec(`DELETE FROM guild_members WHERE guild_id=? AND uid=?`, guildID, uid)
	return err
}

func (s *Store) UpdateGuildMemberRole(guildID, uid int64, role int) error {
	_, err := s.db.Exec(`UPDATE guild_members SET role=? WHERE guild_id=? AND uid=?`, role, guildID, uid)
	return err
}

func (s *Store) UpdateGuild(id int64, name, comment *string, authType *int) error {
	if name != nil {
		if _, err := s.db.Exec(`UPDATE guilds SET name=? WHERE id=?`, *name, id); err != nil {
			return err
		}
	}
	if comment != nil {
		if _, err := s.db.Exec(`UPDATE guilds SET comment=? WHERE id=?`, *comment, id); err != nil {
			return err
		}
	}
	if authType != nil {
		if _, err := s.db.Exec(`UPDATE guilds SET auth_type=? WHERE id=?`, *authType, id); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) TransferGuildOwner(guildID, newOwnerUID int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE guild_members SET role=1 WHERE guild_id=? AND role=2`, guildID); err != nil {
		tx.Rollback()
		return err
	}
	if _, err := tx.Exec(`UPDATE guild_members SET role=2 WHERE guild_id=? AND uid=?`, guildID, newOwnerUID); err != nil {
		tx.Rollback()
		return err
	}
	if _, err := tx.Exec(`UPDATE guilds SET owner_uid=? WHERE id=?`, newOwnerUID, guildID); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (s *Store) DeleteGuild(id int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM guild_members WHERE guild_id=?`, id); err != nil {
		tx.Rollback()
		return err
	}
	if _, err := tx.Exec(`DELETE FROM guild_join_requests WHERE guild_id=?`, id); err != nil {
		tx.Rollback()
		return err
	}
	if _, err := tx.Exec(`DELETE FROM guilds WHERE id=?`, id); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (s *Store) AddJoinRequest(guildID, uid int64) error {
	_, err := s.db.Exec(
		`INSERT OR IGNORE INTO guild_join_requests (guild_id, uid, created_at) VALUES (?, ?, ?)`,
		guildID, uid, time.Now().Unix())
	return err
}

func (s *Store) GetJoinRequests(guildID int64) ([]*GuildJoinRequest, error) {
	rows, err := s.db.Query(
		`SELECT id, guild_id, uid, created_at FROM guild_join_requests WHERE guild_id=?`, guildID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*GuildJoinRequest
	for rows.Next() {
		r := &GuildJoinRequest{}
		if err := rows.Scan(&r.ID, &r.GuildID, &r.UID, &r.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) RemoveJoinRequest(id int64) error {
	_, err := s.db.Exec(`DELETE FROM guild_join_requests WHERE id=?`, id)
	return err
}

func (s *Store) ClearJoinRequests(guildID int64) error {
	_, err := s.db.Exec(`DELETE FROM guild_join_requests WHERE guild_id=?`, guildID)
	return err
}
