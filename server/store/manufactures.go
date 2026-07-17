package store

import "time"

type PlayerManufacture struct {
	Slot      int    `json:"slot"`
	RecipeID  int    `json:"recipeId"`
	StartTime int64  `json:"startTime"`
	EndTime   int64  `json:"endTime"`
}

func (s *Store) GetManufactures(uid int64) ([]PlayerManufacture, error) {
	rows, err := s.db.Query(
		`SELECT slot, recipe_id, start_time, end_time
		 FROM player_manufactures WHERE uid=?`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PlayerManufacture
	for rows.Next() {
		var m PlayerManufacture
		if err := rows.Scan(&m.Slot, &m.RecipeID, &m.StartTime, &m.EndTime); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Store) StartManufacture(uid int64, slot, recipeID int, durationSec int64) error {
	now := time.Now().Unix()
	_, err := s.db.Exec(
		`INSERT INTO player_manufactures (uid, slot, recipe_id, start_time, end_time)
		 VALUES (?, ?, ?, ?, ?)
		 ON CONFLICT(uid, slot) DO UPDATE SET recipe_id=excluded.recipe_id, start_time=excluded.start_time, end_time=excluded.end_time`,
		uid, slot, recipeID, now, now+durationSec)
	return err
}

func (s *Store) CommitManufacture(uid int64, slot int) (*PlayerManufacture, error) {
	var m PlayerManufacture
	err := s.db.QueryRow(
		`SELECT slot, recipe_id, start_time, end_time
		 FROM player_manufactures WHERE uid=? AND slot=?`, uid, slot,
	).Scan(&m.Slot, &m.RecipeID, &m.StartTime, &m.EndTime)
	if err != nil {
		return nil, err
	}
	_, err = s.db.Exec(`DELETE FROM player_manufactures WHERE uid=? AND slot=?`, uid, slot)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (s *Store) UnlockManufactureSlot(uid int64, slot int) error {
	_, err := s.db.Exec(
		`INSERT OR IGNORE INTO player_manufactures (uid, slot, recipe_id, start_time, end_time)
		 VALUES (?, ?, 0, 0, 0)`, uid, slot)
	return err
}
