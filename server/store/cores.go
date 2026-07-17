package store

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
)

type PlayerCore struct {
	UniqueID  string `json:"uniqueId"`
	CoreID    int    `json:"coreId"`
	Level     int    `json:"level"`
	Exp       int    `json:"exp"`
	Evolution int    `json:"evolution"`
	Talent    int    `json:"talent"`
	Locked    int    `json:"locked"`
	GetTime   int64  `json:"getTime"`
}

func (s *Store) GetCores(uid int64) ([]PlayerCore, error) {
	rows, err := s.db.Query(
		`SELECT unique_id, core_id, level, exp, evolution, talent, locked, get_time
		 FROM player_cores WHERE uid=?`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PlayerCore
	for rows.Next() {
		var c PlayerCore
		if err := rows.Scan(&c.UniqueID, &c.CoreID, &c.Level, &c.Exp,
			&c.Evolution, &c.Talent, &c.Locked, &c.GetTime); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) AddCore(uid int64, coreID int) (PlayerCore, error) {
	now := time.Now().Unix()
	uniqueID := "co_" + uuid.NewString()[:12]
	c := PlayerCore{UniqueID: uniqueID, CoreID: coreID, Level: 1, Evolution: 1, GetTime: now}
	_, err := s.db.Exec(
		`INSERT INTO player_cores (uid, unique_id, core_id, level, evolution, get_time)
		 VALUES (?, ?, ?, 1, 1, ?)`, uid, uniqueID, coreID, now)
	return c, err
}

func (s *Store) UpdateCore(uid int64, uniqueID string, fields map[string]any) error {
	if len(fields) == 0 {
		return nil
	}
	q := "UPDATE player_cores SET "
	args := []any{}
	i := 0
	for k, v := range fields {
		if i > 0 {
			q += ", "
		}
		q += k + " = ?"
		args = append(args, v)
		i++
	}
	q += " WHERE uid = ? AND unique_id = ?"
	args = append(args, uid, uniqueID)
	_, err := s.db.Exec(q, args...)
	return err
}

func (s *Store) DeleteCore(uid int64, uniqueID string) error {
	_, err := s.db.Exec(`DELETE FROM player_cores WHERE uid=? AND unique_id=?`, uid, uniqueID)
	return err
}

func (s *Store) LockCore(uid int64, uniqueID string, locked int) error {
	_, err := s.db.Exec(`UPDATE player_cores SET locked=? WHERE uid=? AND unique_id=?`, locked, uid, uniqueID)
	return err
}

func (s *Store) GetCore(uid int64, uniqueID string) (*PlayerCore, error) {
	var c PlayerCore
	err := s.db.QueryRow(
		`SELECT unique_id, core_id, level, exp, evolution, talent, locked, get_time
		 FROM player_cores WHERE uid=? AND unique_id=?`, uid, uniqueID,
	).Scan(&c.UniqueID, &c.CoreID, &c.Level, &c.Exp, &c.Evolution, &c.Talent, &c.Locked, &c.GetTime)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &c, err
}
